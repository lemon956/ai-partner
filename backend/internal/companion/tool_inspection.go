package companion

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Facts are an allow-listed projection, not a replay of tool results. In
// particular, do not propagate arguments, page text, URLs, errors or MCP data.
// 只保留可以核实的执行事实，区分对外的工具名、实际使用的搜索服务和页面来源。
type toolFact struct {
	TurnsAgo int      `json:"turns_ago"`
	At       string   `json:"at,omitempty"`
	Tool     string   `json:"tool"`
	State    string   `json:"state"`
	Source   string   `json:"source,omitempty"`
	Runtime  string   `json:"runtime,omitempty"`
	Hits     *int     `json:"result_count,omitempty"`
	Engines  []string `json:"reported_engines,omitempty"`
	Domains  []string `json:"domains,omitempty"`
	Route    []string `json:"attempts_in_order,omitempty"`
	Page     string   `json:"page,omitempty"`
}

var publicToolName = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,200}$`)
var publicDomain = regexp.MustCompile(`^[a-z0-9.-]{1,96}$`)

// Only recognize engine names, never echo upstream free-form strings.
func reportedEngine(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "bing", "必应":
		return "Bing"
	case "baidu", "百度":
		return "百度"
	case "duckduckgo", "duckduckgo html":
		return "DuckDuckGo"
	case "so360", "360", "360search", "360 搜索":
		return "360 搜索"
	case "google":
		return "Google"
	case "brave", "brave search":
		return "Brave Search"
	case "yahoo":
		return "Yahoo"
	case "yandex":
		return "Yandex"
	case "wikipedia":
		return "Wikipedia"
	case "bing news":
		return "Bing News"
	case "google news":
		return "Google News"
	}
	return ""
}

func searchLabel(source string) string {
	switch source {
	case "searxng":
		return "SearXNG 聚合搜索"
	case "compatible":
		return "通用搜索 API"
	case "tavily":
		return "Tavily 搜索 API"
	}
	if engine, ok := strings.CutPrefix(source, "browser."); ok {
		if label := reportedEngine(engine); label != "" {
			return "浏览器搜索 · " + label
		}
	}
	if strings.HasPrefix(source, "mcp.") && publicToolName.MatchString(source) {
		return "MCP 搜索 · " + source
	}
	return "未记录具体搜索来源"
}

func readLabel(source string) string {
	switch source {
	case "http":
		return "HTTP 直接读取"
	case "browser.local":
		return "本机浏览器"
	case "browser.docker":
		return "Docker 无头浏览器"
	case "browser.remote":
		return "远程浏览器（CDP）"
	}
	return ""
}

func (f *toolFact) addDomain(raw string) {
	if len(f.Domains) >= 4 {
		return
	}
	u, err := url.Parse(raw)
	if err != nil || !webURLAllowed(u) {
		return
	}
	host := strings.ToLower(u.Hostname())
	if publicDomain.MatchString(host) && !containsString(f.Domains, host) {
		f.Domains = append(f.Domains, host)
	}
}

func attemptLabel(step searchAttempt) string {
	outcome := "失败"
	switch step.Outcome {
	case "success":
		outcome = "返回结果"
	case "timeout":
		outcome = "超时"
	case "cancelled":
		outcome = "取消"
	case "empty":
		outcome = "无符合条件的结果"
	case "failed":
		if step.HTTPStatus >= 100 && step.HTTPStatus <= 599 {
			outcome = fmt.Sprintf("HTTP %d", step.HTTPStatus)
		}
	}
	return searchLabel(step.Source) + "（" + outcome + "）"
}

// 按各类工具的结果格式提取运行信息，避免把配置中的首选服务误认为实际命中的服务。
func toolFactFor(run ToolRun) toolFact {
	f := toolFact{Tool: run.Name, State: run.State, At: run.CreatedAt}
	if !publicToolName.MatchString(f.Tool) {
		f.Tool = "外部工具"
	}
	switch run.Name {
	case "search.web":
		var r webSearchResult
		if json.Unmarshal(run.Result, &r) != nil {
			r = webSearchResult{}
		}
		if run.State == "succeeded" {
			f.Source = searchLabel(r.Source)
			f.Runtime = readLabel(r.BrowserRuntime)
			if r.Results != nil {
				count := len(r.Results)
				f.Hits = &count
				for _, hit := range r.Results {
					f.addDomain(hit["url"])
				}
			}
			for _, engine := range r.Upstream {
				if label := reportedEngine(engine); label != "" && len(f.Engines) < 5 {
					f.Engines = append(f.Engines, label)
				}
			}
		}
		if len(r.Trace) > 1 || run.State != "succeeded" {
			for _, step := range r.Trace[:min(len(r.Trace), 3)] {
				f.Route = append(f.Route, attemptLabel(step))
			}
		} else if r.Attempts > 1 && len(r.Trace) == 0 {
			f.Route = []string{fmt.Sprintf("共尝试 %d 次，未记录此前渠道", r.Attempts)}
		}
	case "web.read", "browser.page":
		var p webPage
		if run.State == "succeeded" && json.Unmarshal(run.Result, &p) == nil {
			f.Source = readLabel(p.Source)
			f.addDomain(p.URL)
			f.Page = "打开网页，未提取到正文"
			if strings.TrimSpace(p.Text) != "" {
				f.Page = "提取到网页正文"
				if p.Truncated {
					f.Page = "提取到部分正文"
				}
			}
		}
	}
	return f
}

// Only visible turns within this bot's chat or this particular call. A call
// opener is the one search that has no user message. Never join arbitrary
// orphaned tool runs (including those whose source message was deleted).
// 读取当前对话较早轮次的工具调用，用于回答用户对先前操作来源的追问。
func (s *Store) recentToolFacts(ctx context.Context, conversation string, before int64) []toolFact {
	if conversation == "" || before <= 0 {
		return nil
	}
	rows, err := s.db.QueryContext(ctx, `WITH recent AS (
        SELECT id, conversation_id,role, sequence FROM messages WHERE `+chatScope+`
        AND sequence<$2 AND NOT memory_hidden AND memory_excerpt IS NULL AND status IN ('completed','interrupted')
        AND (role='user' OR (role='assistant' AND turn_user_id IS NULL))
        ORDER BY sequence DESC LIMIT 24
    ), turns AS (
        SELECT *,row_number() OVER (ORDER BY sequence DESC) AS ago FROM recent
    )
    SELECT m.ago,t.name,
        CASE
          WHEN t.state<>'succeeded' THEN t.state
          WHEN t.name IN ('calendar.create','calendar.update','calendar.cancel') THEN
            COALESCE((SELECT d.state FROM device_commands d WHERE d.event_id=t.result->>'id'
              AND d.event_version::text=t.result->>'version' LIMIT 1),'unknown')
          WHEN t.name LIKE 'device.%' AND t.name<>'device.list' THEN COALESCE(t.result->>'status','unknown')
          WHEN t.name='generate_video' THEN COALESCE((SELECT v.state FROM video_generations v WHERE v.task_id=t.result->>'id'),'unknown')
          WHEN t.name LIKE 'mcp.%' THEN
            CASE WHEN t.result->'structuredContent'->>'status' IN ('queued','running','pending','accepted','failed','canceled')
              THEN t.result->'structuredContent'->>'status' ELSE 'responded' END
          ELSE t.state
        END,t.created_at,
        CASE WHEN t.name IN ('search.web','web.read','browser.page') THEN t.result END
    FROM turns m JOIN tool_runs t ON t.conversation_id=m.conversation_id
        AND ((m.role='user' AND t.message_id=m.id)
            OR (m.role='assistant' AND t.message_id IS NULL AND t.idempotency_key='call-opening:'||m.conversation_id))
    ORDER BY m.ago,t.created_at DESC,t.id DESC LIMIT 12`, conversation, before)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var facts []toolFact
	remaining := 3000
	for rows.Next() {
		var ago int
		var run ToolRun
		var result []byte
		var created time.Time
		if rows.Scan(&ago, &run.Name, &run.State, &created, &result) != nil {
			return nil
		}
		run.Result = result
		run.CreatedAt = stamp(created)
		f := toolFactFor(run)
		f.TurnsAgo = ago
		remaining -= len(mustJSON(f)) + 1
		if remaining < 0 {
			break
		}
		facts = append(facts, f)
	}
	if rows.Err() != nil {
		return nil
	}
	return facts
}

const toolEvidenceGuidance = `问到工具或信息来源时，依据 current_tool_usage 和 recent_tool_usage 回答，turns_ago=0 为本轮，1 为上一轮，按用户所指轮次说明。被问如何搜索时先说实际服务或搜索引擎，不要只报 search.web，区分引擎、浏览器运行环境和资料网站。按记录说明切换和读取情况，搜索命中只代表候选摘要，只有成功提取正文的页面才算读过。reported_engines 只是服务报告的上游，未报告时不要猜测。available_tools_now 和 search_order_now 仅是当前可选项，不证明过去用过或现在一定可用。缺少对应记录就直说无法核实。仅按回执说明操作结果。pending、running、claimed、queued 是执行中，opened 仅打开界面，responded 只代表服务响应。不要重新执行尚未完成的操作，也不要让用户自行查询。平时不主动罗列工具。`

// A per-turn snapshot is shared by planning and answering. Reuse the planner's
// actual definitions instead of probing MCP servers again for introspection.
type toolInspection struct {
	recent    []toolFact
	available []string
	order     []string
}

func (s *Server) inspectDefinitions(defs []ToolDefinition, settings ToolSettings, view *toolInspection) {
	for _, d := range defs {
		if d.Name == "search.web" {
			for _, kind := range s.searchOrder(settings.Search, settings.MCP) {
				view.order = append(view.order, searchLabel(searchSource(settings.Search, kind)))
			}
		}
		if len(view.available) < 48 && publicToolName.MatchString(d.Name) && d.Name != "report_missing_media" {
			view.available = append(view.available, d.Name)
		}
	}
}

// Prefer current results over optional history and capabilities. Keep provenance
// even when long web pages have to be omitted from the final answer context.
// 按剩余上下文预算组合本轮结果和近期事实，控制外部工具返回内容的长度。
func (view toolInspection) answerData(runs []ToolRun, notice, request string, budget int) []byte {
	data := map[string]any{"runs": runs, "notice": notice, "current_request": request, "confirmed_actions": toolCompletionReceipt(runs), "calendar_delivery": "system_calendar_only"}
	if len(runs) > 0 {
		facts := make([]toolFact, 0, len(runs))
		for _, run := range runs {
			facts = append(facts, toolFactFor(run))
		}
		data["current_tool_usage"] = facts
	}
	raw := mustJSON(data)
	if len(raw) > budget && len(runs) > 0 {
		brief := []map[string]any{}
		for _, run := range runs {
			brief = append(brief, map[string]any{"id": run.ID, "name": run.Name, "state": run.State, "error": run.Error, "result_stored": true})
		}
		data["runs"] = brief
		raw = mustJSON(data)
	}
	view.addContext(data, budget-len(raw), true)
	return mustJSON(data)
}

func (view toolInspection) addContext(data map[string]any, remaining int, includeTools bool) {
	// Charge JSON key, colon and comma. Optional evidence must not evict
	// the current request, or make full current search results disappear.
	add := func(key string, value any) {
		size := len(key) + 4 + len(mustJSON(value))
		if size <= remaining {
			data[key] = value
			remaining -= size
		}
	}
	if len(view.recent) > 0 {
		// The newest fact gets priority. Drop the oldest ones first.
		size := len("recent_tool_usage") + 6
		n := 0
		for _, fact := range view.recent {
			size += len(mustJSON(fact)) + 1
			if size > remaining {
				break
			}
			n++
		}
		if n > 0 {
			add("recent_tool_usage", view.recent[:n])
		}
	}
	if len(view.order) > 0 {
		add("search_order_now", view.order)
	}
	if includeTools && len(view.available) > 0 {
		add("available_tools_now", view.available)
	}
}
