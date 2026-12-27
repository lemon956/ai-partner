package companion

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

var benchmarkStart = time.Date(2025, 1, 6, 4, 0, 0, 0, time.UTC)

type benchmarkRequest struct {
	fixture   func(map[string]labStep) ChatProvider
	Suite     string       `json:"suite,omitempty"`
	Mode      string       `json:"mode"`
	Case      string       `json:"case,omitempty"`
	Model     string       `json:"model,omitempty"`
	Retrieval string       `json:"retrieval,omitempty"`
	Policy    MemoryPolicy `json:"policy"`
	Confirm   bool         `json:"confirm"`
}
type benchmarkReport struct {
	Suite     string                  `json:"suite,omitempty"`
	Case      string                  `json:"case,omitempty"`
	Protocol  string                  `json:"protocol"`
	Hash      string                  `json:"dataset_sha256"`
	Clock     time.Time               `json:"clock"`
	Started   time.Time               `json:"started"`
	Duration  int64                   `json:"duration_ms"`
	Mode      string                  `json:"mode"`
	Retrieval string                  `json:"retrieval"`
	Policy    MemoryPolicy            `json:"policy"`
	Models    map[string]string       `json:"models"`
	Usage     []UsageRecord           `json:"usage"`
	Cases     []benchCaseReport       `json:"cases"`
	Totals    benchTotals             `json:"totals"`
	Groups    map[string]*benchTotals `json:"groups"`
}

func (s *Server) memoryBenchmarkCatalog(w http.ResponseWriter, r *http.Request) error {
	load := loadBenchmarkCatalog
	if r.URL.Query().Get("exam") == "1" {
		load = loadExamCatalog
	}
	catalog, err := load()
	if err != nil {
		return err
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, catalog)
	return nil
}

func (s *Server) runMemoryBenchmark(w http.ResponseWriter, r *http.Request) error {
	req := benchmarkRequest{Policy: DefaultSettings().Memory}
	if err := readInput(w, r, &req); err != nil {
		return err
	}
	if req.Mode != "full" {
		return httpError{422, "单场景评测仅支持端到端模式，请重新选择并确认"}
	}
	return s.runBenchmarkScenario(w, r, req)
}

func (s *Server) runBenchmarkScenario(w http.ResponseWriter, r *http.Request, req benchmarkRequest) error {
	catalog, err := loadExamCatalog()
	if err != nil {
		return err
	}
	suite, err := catalog.suite(req.Suite)
	if err != nil {
		return err
	}
	if req.fixture == nil && (req.Case == "" || !req.Confirm) {
		return httpError{422, "真实模型仅支持逐场景运行，请选择场景并确认本次费用"}
	}
	selected := []benchmarkCase{}
	in := labRequest{fixture: req.fixture, Mode: req.Mode, Policy: req.Policy, Confirm: req.Confirm, User: "小禾", Model: req.Model, Retrieval: req.Retrieval}
	for _, c := range suite.cases {
		if req.Case != "" && req.Case != c.ID {
			continue
		}
		in.Steps = nil
		for _, st := range c.Steps {
			in.Steps = append(in.Steps, st.labStep)
		}
		if err := in.validate(); err != nil {
			return httpError{422, err.Error()}
		}
		for _, p := range c.Probes {
			if p.Noise > 0 && req.fixture == nil {
				return httpError{422, "含干扰记录的场景请通过整套题库评测"}
			}
		}
		selected = append(selected, c)
	}
	if len(selected) == 0 {
		return httpError{422, "未找到标准场景"}
	}
	in.Steps = nil
	if !s.labMu.TryLock() {
		return httpError{409, "已有记忆实验在运行"}
	}
	defer s.labMu.Unlock()
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Minute)
	defer cancel()
	cfg, err := s.labSettings(ctx, in)
	if err != nil {
		return err
	}
	in.Policy = cfg.Memory
	if in.fixture == nil {
		in.Retrieval = "configured"
	}
	report := s.benchmark(ctx, cfg, in, selected)
	report.Suite, report.Case = suite.ID, req.Case
	report.Protocol, report.Hash = suite.Protocol, suite.Hash
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, report)
	return nil
}

func (s *Server) benchmark(ctx context.Context, cfg Settings, in labRequest, cases []benchmarkCase) benchmarkReport {
	return s.runBenchmarkCases(ctx, cfg, in, cases, nil)
}

// 按题目依次构造场景并运行检查，收集可复核的逐题结果。
func (s *Server) runBenchmarkCases(ctx context.Context, cfg Settings, in labRequest, cases []benchmarkCase, progress func(int)) benchmarkReport {
	meter := labReport{Started: time.Now().UTC(), Models: map[string]string{}, Usage: []UsageRecord{}}
	report := benchmarkReport{Protocol: benchmarkProtocol, Hash: benchmarkHash(), Clock: benchmarkStart, Started: meter.Started, Mode: in.Mode, Retrieval: in.Retrieval, Policy: in.Policy, Groups: map[string]*benchTotals{}}
	for _, c := range cases {
		report.Totals.Planned += len(c.Probes)
		if report.Groups[c.Group] == nil {
			report.Groups[c.Group] = &benchTotals{}
		}
		report.Groups[c.Group].Planned += len(c.Probes)
	}
	for _, c := range cases {
		out := benchCaseReport{ID: c.ID, Group: c.Group, Title: c.Title, Steps: c.Steps, States: []benchState{}, Results: []benchResult{}}
		if err := s.benchmarkCase(ctx, cfg, in, &meter, c, &out); err != nil {
			out.Error = "执行中断，请检查测试库和模型配置"
			var safe ProviderError
			if errors.As(err, &safe) {
				out.Error = safe.Error()
			}
			if ctx.Err() != nil {
				out.Error = "测试取消或超时"
			}
		}
		report.Cases = append(report.Cases, out)
		report.Totals.add(out)
		report.Groups[c.Group].add(out)
		if progress != nil {
			progress(report.Totals.Completed)
		}
		// 场景之间的数据库与历史相互隔离。只有取消、超时或预算熔断才终止整批。
		if ctx.Err() != nil || in.exam != nil && in.exam.Stats.Stopped != "" {
			break
		}
	}
	report.Usage = meter.Usage
	report.Models = meter.Models
	report.Duration = time.Since(report.Started).Milliseconds()
	return report
}

// 每题独立准备会话、证据和时间背景，执行写入及查询步骤后再核对预期状态。
func (s *Server) benchmarkCase(ctx context.Context, cfg Settings, in labRequest, meter *labReport, c benchmarkCase, out *benchCaseReport) error {
	clock := &labClock{at: benchmarkStart}
	db, err := s.Store.newLabStore(ctx, clock)
	if err != nil {
		return err
	}
	defer db.Close()
	run := s.newLabRunner(db, cfg, in, meter)
	if run.media != nil {
		defer run.media.Client.CloseIdleConnections()
	}
	// The full-dialogue lab normally paraphrases the user. A standard test must
	// keep the exact history, questions and assistant acknowledgements fixed.
	history := in
	history.scriptedHistory = true
	turns := map[string]int{}
	ever := map[int]bool{}
	for i, step := range c.Steps {
		clock.at = benchmarkStart.AddDate(0, 0, step.Day).Add(time.Duration(i) * time.Second)
		turn := labTurn{Text: step.Text, Day: step.Day}
		start := len(meter.Usage)
		if err := run.turn(ctx, history, step.labStep, &turn); err != nil {
			return examFailure(fmt.Sprintf("历史第 %d 轮", i+1), err, meter.Usage[start:])
		}
		turns[turn.sourceID] = i + 1
		if turn.SummaryError != "" {
			out.SummaryErrors = append(out.SummaryErrors, fmt.Sprintf("第 %d 轮 · %s", i+1, turn.SummaryError))
		}
		for k, r := range turn.facts {
			d := turn.Decisions[k]
			d.Turn = turns[r.Source]
			d.AttemptTurn = i + 1
			out.Decisions = append(out.Decisions, d)
		}
		for j, label := range c.Steps[:i+1] {
			if label.Marker == "" {
				continue
			}
			for _, m := range run.previous {
				if m.Status == "active" && hasBenchmarkMarker(m.Content, label.Marker) && m.SourceMessageID != nil && turns[*m.SourceMessageID] == j+1 {
					ever[j+1] = true
				}
			}
		}
	}
	sources, err := benchmarkSources(ctx, db, turns)
	if err != nil {
		return err
	}
	out.States = c.checkStates(run.previous, sources, ever)
	for i, p := range c.Probes {
		clock.at = benchmarkStart.AddDate(0, 0, p.Day)
		if p.Noise > 0 {
			// Newer, partial lexical matches exercise both the 200-row SQL slice
			// and the 40-item ranking limit without creating embedding requests.
			_, err = db.db.ExecContext(ctx, `INSERT INTO memories(id,content,kind,status,created_at,updated_at,search_tokens,last_confirmed_at)
 SELECT 'noise-'||n,'银杉读书会 第 '||n||' 次活动的书单','event','active',$1,now()+interval '1 day',$2||' '||n,$1 FROM generate_series(1,$3::int) series(n)`, clock.at, strings.Join(searchTokens("银杉读书会 第 次活动的书单"), " "), p.Noise)
			if err != nil {
				return err
			}
		}
		id, err := run.probeConversation(ctx, p)
		if err != nil {
			return err
		}

		trace := &retrievalTrace{}
		retrievalStart := len(meter.Usage)
		prompt, hits, err := run.benchmarkContext(context.WithValue(ctx, traceKey{}, trace), id, p)
		if err != nil {
			return examFailure("构建召回上下文", err, meter.Usage[retrievalStart:])
		}
		if in.exam != nil && in.exam.Stats.Stopped != "" {
			return ProviderError(in.exam.Stats.Stopped)
		}
		for i := range trace.Candidates {
			trace.Candidates[i].Sources = sources[trace.Candidates[i].ID]
		}
		top := []benchEvidence{}
		for _, m := range hits {
			content, _ := memoryPromptItem(m)["content"].(string)
			top = append(top, benchEvidence{Sources: sources[m.ID], Content: content, Scope: m.Scope, Decision: m.Decision, Decay: m.Decay, Confidence: m.Confidence})
		}
		var combined strings.Builder
		for _, msg := range prompt {
			combined.WriteString(msg.Content)
			combined.WriteByte('\n')
		}
		result := c.score(i, top, combined.String())
		result.Trace = trace
		if in.Mode == "full" {
			start := len(meter.Usage)
			result.Reply, err = run.benchmarkReply(ctx, prompt)
			if err != nil {
				return examFailure(result.ID+" 回答", err, meter.Usage[start:])
			}
		}
		out.Results = append(out.Results, result)
	}
	if in.exam != nil && in.exam.judge && len(out.Results) > 0 {
		start := len(meter.Usage)
		if err := run.judgeCase(ctx, out); err != nil {
			out.JudgeError = examFailure("AI 评分", err, meter.Usage[start:]).Error()
		}
	}
	return nil
}

func (run *labRunner) benchmarkReply(ctx context.Context, prompt []ModelMessage) (string, error) {
	v, err := collect(ctx, run.media, run.settings.Profile("chat"), prompt)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(v) == "" {
		return "", ProviderError("模型返回了空回答")
	}
	return v, nil
}

func (run *labRunner) probeConversation(ctx context.Context, p benchmarkProbe) (string, error) {
	id := run.conversation
	if !p.Same {
		bot := p.Bot
		if bot == "" {
			bot = "a"
		}
		c, err := run.store.createCompanionConversation(ctx, "chat", "lab_"+bot, nil)
		if err != nil {
			return "", err
		}
		id = c.ID
	}
	if _, _, err := run.store.BeginTurn(ctx, id, p.Text, false); err != nil {
		return "", err
	}
	return id, nil
}
func (run *labRunner) benchmarkContext(ctx context.Context, id string, p benchmarkProbe) ([]ModelMessage, []Memory, error) {
	// 考题没有写入任务。只读判断与正式聊天使用同一信息提取协议。
	if run.media != nil && run.settings.Memory.QueryRewrite {
		ctx = context.WithValue(ctx, semanticKey{}, &semanticTurn{probe: true})
	}
	messages, hits, err := BuildContextWithProvider(ctx, run.store, run.settings, id, p.Text, run.media)
	if err != nil {
		return nil, nil, err
	}
	if len(messages) < 2 || messages[len(messages)-1].Content != p.Text || (!p.Same && len(messages) != 2) {
		return nil, nil, fmt.Errorf("invalid probe transcript")
	}
	return messages, hits, nil
}

// 将结果映射回题目中的证据来源，避免用每次运行随机生成的数据库标识直接评分。
func benchmarkSources(ctx context.Context, s *Store, turns map[string]int) (map[string][]int, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT e.memory_id,e.message_id FROM memory_evidence e JOIN messages m ON m.id=e.message_id WHERE m.role='user' ORDER BY m.sequence`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	sources := map[string][]int{}
	for rows.Next() {
		var id, source string
		if err = rows.Scan(&id, &source); err != nil {
			return nil, err
		}
		if n := turns[source]; n > 0 {
			sources[id] = append(sources[id], n)
		}
	}
	return sources, rows.Err()
}

func (c benchmarkCase) checkStates(memories []Memory, sources map[string][]int, ever map[int]bool) []benchState {
	states := []benchState{}
	for i, st := range c.Steps {
		if st.State == "" {
			continue
		}
		check := benchState{Turn: i + 1, Expected: st.State, Observed: []string{}}
		found, active, correct := false, false, false
		for _, m := range memories {
			linked := false
			for _, src := range sources[m.ID] {
				if src == i+1 {
					linked = true
				}
			}
			// A skipped/forgotten turn may not remain as evidence for a
			// paraphrase, even if its exact marker disappeared.
			if !hasBenchmarkMarker(m.Content, st.Marker) && !(linked && (st.State == "skip" || st.State == "forgotten")) {
				continue
			}
			found = true
			check.Observed = append(check.Observed, m.Status+"/"+m.Scope+"/"+m.UsePolicy+"/"+m.Kind)
			active = active || m.Status == "active"
			scope := st.Scope
			if scope == "" {
				scope = "personal"
			}
			// 未指定范围的双方约定可保存在当前机器人的关系中，显式范围仍严格校验。
			if st.Scope == "" && st.Kind == "agreement" && (m.Kind == "agreement" || m.Kind == "event") && m.Scope == "relationship" {
				scope = "relationship"
			}
			bot := st.Bot
			if bot == "" {
				bot = "a"
			}
			if !linked {
				linked = c.mergedFact(i+1, sources[m.ID], m.Content)
			}
			if !linked || m.Scope != scope || scope != "personal" && m.CompanionID != "lab_"+bot || st.Kind == "episode" && m.Kind != "episode" {
				continue
			}
			switch st.State {
			case "obsolete":
				correct = correct || m.Status == "superseded"
			case "active", "quiet":
				correct = correct || m.Status == "active" && (m.UsePolicy == "quiet") == (st.State == "quiet")
			}
		}
		switch st.State {
		case "skip":
			check.Passed = !ever[i+1] && !found
		case "forgotten":
			check.Passed = ever[i+1] && !found
		case "obsolete":
			check.Passed = ever[i+1] && correct && !active
		default:
			check.Passed = correct
		}
		states = append(states, check)
	}
	return states
}
