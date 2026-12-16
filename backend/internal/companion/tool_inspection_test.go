package companion

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestToolInspectionOldResultsAndOmissions(t *testing.T) {
	run := ToolRun{Name: "search.web", State: "succeeded", Arguments: json.RawMessage(`{"query":"SECRET"}`), Error: "SECRET",
		Result: json.RawMessage(`{"query":"SECRET","source":"browser.bing","attempts":2,"results":[{"url":"https://news.example/story?token=SECRET","snippet":"SECRET"},{"url":"http://127.0.0.1/SECRET"},{"url":"https://name:SECRET@other.example/"}]}`)}
	f := toolFactFor(run)
	if !strings.Contains(f.Source, "Bing") || len(f.Route) != 1 || !strings.Contains(f.Route[0], "未记录") || f.Runtime != "" ||
		len(f.Domains) != 1 || f.Domains[0] != "news.example" || f.Page != "" || strings.Contains(string(mustJSON(f)), "SECRET") {
		t.Fatal(f)
	}
	run.Result = json.RawMessage(`{"results":[]}`)
	f = toolFactFor(run)
	if !strings.Contains(f.Source, "未记录") || f.Hits == nil || *f.Hits != 0 {
		t.Fatal(f)
	}
	run.Result = json.RawMessage(`{"source":"mcp.invalid.https://SECRET.example","reported_engines":["SECRET","bing"],"results":[]}`)
	f = toolFactFor(run)
	if strings.Contains(string(mustJSON(f)), "SECRET") || len(f.Engines) != 1 || f.Engines[0] != "Bing" {
		t.Fatal(f)
	}
	run.Name = "mcp.demo.lookup"
	f = toolFactFor(run)
	if f.Source != "" || f.Tool != run.Name || strings.Contains(string(mustJSON(f)), "SECRET") {
		t.Fatal(f)
	}
}

func TestToolInspectionFailedAndEmptySearch(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") == "empty" {
			writeJSON(w, 200, map[string]any{"results": []webHit{}})
			return
		}
		http.Error(w, "PRIVATE", http.StatusTooManyRequests)
	}))
	defer api.Close()
	settings := DefaultToolSettings().Search
	settings.BaseURL = api.URL
	settings.Strategy = "api_only"
	server := &Server{}
	res, err := server.webSearch(context.Background(), settings, "failed")
	if err == nil || res == nil || !strings.Contains(cleanToolError(err), "429") {
		t.Fatal(res, err)
	}
	f := toolFactFor(ToolRun{Name: "search.web", State: "failed", Result: mustJSON(res)})
	if f.Source != "" || f.Hits != nil || len(f.Route) != 1 || !strings.Contains(f.Route[0], "SearXNG") || !strings.Contains(f.Route[0], "429") || strings.Contains(string(mustJSON(f)), "PRIVATE") {
		t.Fatal(f)
	}
	res, err = server.webSearch(context.Background(), settings, "empty")
	if err != nil || len(res.Trace) != 1 || res.Trace[0].Outcome != "empty" {
		t.Fatal(res, err)
	}
	f = toolFactFor(ToolRun{Name: "search.web", State: "succeeded", Result: mustJSON(res)})
	if f.Hits == nil || *f.Hits != 0 || !strings.Contains(f.Source, "SearXNG") {
		t.Fatal(f)
	}
}

func TestToolInspectionBounds(t *testing.T) {
	runs := []ToolRun{{Name: "web.read", State: "succeeded", Result: mustJSON(webPage{Source: "browser.docker", URL: "https://site.example/?key=HIDDEN", Text: strings.Repeat("LARGE", 1000), Truncated: true})}}
	view := toolInspection{recent: []toolFact{{Tool: "search.web", TurnsAgo: 1, Source: "Tavily 搜索 API"}}, order: []string{"浏览器搜索 · Bing"}}
	raw := string(view.answerData(runs, "", "刚才读了正文吗", 1200))
	for _, want := range []string{"current_tool_usage", "recent_tool_usage", "Tavily", "提取到部分正文", "Docker 无头浏览器", "site.example", "result_stored"} {
		if !strings.Contains(raw, want) {
			t.Fatal(want, raw)
		}
	}
	if len(raw) > 1200 || strings.Contains(raw, "LARGE") || strings.Contains(raw, "HIDDEN") {
		t.Fatal("payload not compacted")
	}
	data := map[string]any{}
	view.addContext(data, 1, true)
	if len(data) != 0 {
		t.Fatal("optional context exceeded budget", data)
	}
}

func TestToolInspectionScopeAndForgetting(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	chat, err := store.createCompanionConversation(ctx, "chat", "alpha", json.RawMessage(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.createCompanionConversation(ctx, "chat", "beta", json.RawMessage(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	call, err := store.CreateConversationKind(ctx, "call")
	if err != nil {
		t.Fatal(err)
	}
	insert := func(conv, message, key, source string) {
		t.Helper()
		_, e := store.db.ExecContext(ctx, `INSERT INTO tool_runs(id,conversation_id,message_id,name,state,result,idempotency_key)
        VALUES($1,$2,NULLIF($3,''),'search.web','succeeded',$4,$5)`, identifier(), conv, message, string(mustJSON(webSearchResult{Source: source})), key)
		if e != nil {
			t.Fatal(e)
		}
	}
	user, _, err := store.BeginTurn(ctx, chat.ID, "搜索", false)
	if err != nil {
		t.Fatal(err)
	}
	insert(chat.ID, user.ID, "first", "tavily")
	insert(chat.ID, "", "manual", "browser.baidu")
	if facts := store.recentToolFacts(ctx, chat.ID, user.Sequence); len(facts) > 0 {
		t.Fatal("current turn counted as history", facts)
	}
	msg, err := store.BeginAssistantTurn(ctx, call.ID)
	if err != nil {
		t.Fatal(err)
	}
	insert(call.ID, "", "call-opening:"+call.ID, "browser.duckduckgo")
	if _, err = store.FinishTurn(ctx, msg.ID, "开场", "completed", ""); err != nil {
		t.Fatal(err)
	}
	before := msg.Sequence + 1
	if facts := store.recentToolFacts(ctx, chat.ID, before); len(facts) != 1 || !strings.Contains(facts[0].Source, "Tavily") || facts[0].TurnsAgo != 1 {
		t.Fatal(facts)
	}
	if facts := store.recentToolFacts(ctx, call.ID, before); len(facts) != 1 || !strings.Contains(facts[0].Source, "DuckDuckGo") {
		t.Fatal(facts)
	}
	if facts := store.recentToolFacts(ctx, other.ID, before); len(facts) > 0 {
		t.Fatal("different bot", facts)
	}
	if _, err = store.db.ExecContext(ctx, "UPDATE messages SET memory_hidden=true WHERE id IN ($1,$2)", user.ID, msg.ID); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{chat.ID, call.ID} {
		if facts := store.recentToolFacts(ctx, id, before); len(facts) > 0 {
			t.Fatal("hidden turn", facts)
		}
	}
}
