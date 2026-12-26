package companion

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"strings"
	"time"
)

var benchmarkStart = time.Date(2025, 1, 6, 4, 0, 0, 0, time.UTC)

type benchmarkRequest struct {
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
	catalog, err := loadExamCatalog()
	if err != nil {
		return err
	}
	suite, err := catalog.suite(req.Suite)
	if err != nil {
		return err
	}
	if req.Mode != "mock" && (req.Case == "" || !req.Confirm) {
		return httpError{422, "真实模型仅支持逐场景运行，请选择场景并确认本次费用"}
	}
	selected := []benchmarkCase{}
	in := labRequest{Mode: req.Mode, Policy: req.Policy, Confirm: req.Confirm, User: "小禾", Model: req.Model, Retrieval: req.Retrieval}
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
		if !in.Policy.Enabled {
			return httpError{422, "标准评测需要启用实验记忆写入"}
		}
		for _, p := range c.Probes {
			if p.Noise > 0 && req.Mode != "mock" {
				return httpError{422, "人工干扰记录只用于免费关键词测试"}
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
	cfg.Tools.Timezone = "Asia/Shanghai"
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
		if out.Error != "" {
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
	// Capture a matched empty-store prompt before writing anything. Each probe
	// uses a separate unbound transcript and cannot teach the next probe.
	controls := map[int][]ModelMessage{}
	if in.Mode == "full" {
		for i, p := range c.Probes {
			if p.Same {
				continue
			}
			clock.at = benchmarkStart.AddDate(0, 0, p.Day)
			id, err := run.probeConversation(ctx, p)
			if err != nil {
				return err
			}
			prompt, hits, err := run.benchmarkContext(ctx, id, p)
			if err != nil {
				return err
			}
			if len(hits) > 0 {
				return errors.New("control has memories")
			}
			controls[i] = prompt
		}
	}
	// The full-dialogue lab normally paraphrases the user. A standard test must
	// keep the exact history, questions and assistant acknowledgements fixed.
	history := in
	if history.Mode == "full" {
		history.Mode = "mixed"
	}
	turns := map[string]int{}
	ever := map[int]bool{}
	for i, step := range c.Steps {
		clock.at = benchmarkStart.AddDate(0, 0, step.Day).Add(time.Duration(i) * time.Second)
		turn := labTurn{Text: step.Text, Day: step.Day}
		if err := run.turn(ctx, history, step.labStep, &turn); err != nil {
			return err
		}
		turns[turn.sourceID] = i + 1
		for j, label := range c.Steps[:i+1] {
			if label.Marker == "" {
				continue
			}
			for _, m := range run.previous {
				if m.Status == "active" && strings.Contains(m.Content, label.Marker) && m.SourceMessageID != nil && turns[*m.SourceMessageID] == j+1 {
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
		evaluate := func(r labRunner) (benchResult, []ModelMessage, error) {
			trace := &retrievalTrace{}
			prompt, hits, err := r.benchmarkContext(context.WithValue(ctx, traceKey{}, trace), id, p)
			if err != nil {
				return benchResult{}, nil, err
			}
			if in.exam != nil && in.exam.Stats.Stopped != "" {
				return benchResult{}, nil, ProviderError(in.exam.Stats.Stopped)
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
			return result, prompt, nil
		}
		result, prompt, err := evaluate(run)
		if err != nil {
			return err
		}
		if in.exam != nil {
			// Same DB snapshot and exact same transcript. No replay of extraction
			// or chat requests, and vector queries share the per-run cache.
			result.Variants = map[string]examVariant{}
			for _, lane := range []string{"local", "vector"} {
				if lane == "vector" && in.Mode == "vector" {
					continue
				}
				other := run
				other.settings.Bindings = maps.Clone(cfg.Bindings)
				if other.settings.Bindings == nil {
					other.settings.Bindings = map[string]ModelBinding{}
				}
				other.settings.Bindings["rerank"] = ModelBinding{Mode: "off"}
				other.settings.Memory.QueryRewrite = false
				if lane == "local" {
					other.media = nil
					other.settings.Bindings["embedding"] = ModelBinding{}
				}
				alt, _, err := evaluate(other)
				if err != nil {
					return err
				}
				result.Variants[lane] = examVariant{alt.Status, alt.Trace.Duration, alt.Trace.Embedding}
			}
		}
		if in.Mode == "full" {
			result.Reply, err = run.benchmarkReply(ctx, prompt)
			if err != nil {
				return err
			}
			if control, ok := controls[i]; ok {
				result.Control, err = run.benchmarkReply(examStage(ctx, "control"), control)
				if err != nil {
					return err
				}
			}
		}
		out.Results = append(out.Results, result)
	}
	return nil
}

func (run *labRunner) benchmarkReply(ctx context.Context, prompt []ModelMessage) (string, error) {
	v, err := collect(ctx, run.media, run.settings.Profile("chat"), prompt)
	if err != nil || strings.TrimSpace(v) == "" {
		return "", ProviderError("评测回复生成失败，请检查对话模型")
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
			if !strings.Contains(m.Content, st.Marker) && !(linked && (st.State == "skip" || st.State == "forgotten")) {
				continue
			}
			found = true
			check.Observed = append(check.Observed, m.Status+"/"+m.Scope+"/"+m.UsePolicy+"/"+m.Kind)
			active = active || m.Status == "active"
			scope := st.Scope
			if scope == "" {
				scope = "personal"
			}
			if !linked || m.Scope != scope || scope != "personal" && m.CompanionID != "lab_a" || st.Kind == "episode" && m.Kind != "episode" {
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
