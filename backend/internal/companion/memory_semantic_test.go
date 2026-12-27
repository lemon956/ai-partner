package companion

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestSemanticSettingsMigration(t *testing.T) {
	fresh := DefaultSettings().Memory
	if !fresh.EnhancedVectors || !fresh.QueryRewrite {
		t.Fatal(fresh)
	}
	for _, tt := range []struct {
		raw            string
		enhanced, deep bool
	}{
		{`{"enabled":true}`, false, false},
		{`{"extra_vectors":true,"semantic_facets":true}`, true, false},
		{`{"query_rewrite":true}`, false, true},
		{`{"enhanced_vectors":false,"query_rewrite":false}`, false, false},
		{`{"enhanced_vectors":true,"query_rewrite":true}`, true, true},
	} {
		var p MemoryPolicy
		if err := json.Unmarshal([]byte(tt.raw), &p); err != nil {
			t.Fatal(err)
		}
		if err := p.Validate(); err != nil {
			t.Fatal(err)
		}
		raw := string(mustJSON(p))
		if strings.Contains(raw, "extra_vectors") || strings.Contains(raw, "semantic_facets") || json.Unmarshal([]byte(raw), &p) != nil || p.EnhancedVectors != tt.enhanced || p.QueryRewrite != tt.deep {
			t.Fatal(tt, raw)
		}
	}
}

// 走正式消息、队列、信息提取与上下文构建。一次信息判断服务两个阶段，
// 检索不发送其他对话的近期内容，模型判断需澄清时不能把猜测当作新查询。
func TestSemanticIntentSharedWithChat(t *testing.T) {
	s := testStore(t)
	base := context.Background()
	c, err := s.CreateConversation(base)
	if err != nil {
		t.Fatal(err)
	}
	other, _ := s.CreateConversation(base)
	v2Turn(t, s, other.ID, "其他对话内容", "completed")
	privateTurn := v2Turn(t, s, c.ID, "北郊私密代号", "completed")
	v2Turn(t, s, c.ID, "计划去北郊看星星", "completed")
	if _, err := s.AddMemory(base, "周末喜欢看星星", "preference", "", "active"); err != nil {
		t.Fatal(err)
	}
	secret, err := s.addScopedMemory(base, "北郊私密代号", "fact", "", "active", visibilityChange{Scope: "personal", UsePolicy: "quiet"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec("INSERT INTO memory_evidence(memory_id,message_id) VALUES($1,$2)", secret.ID, privateTurn.ID); err != nil {
		t.Fatal(err)
	}
	var intent, deep atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []ModelMessage `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.Messages) < 2 {
			t.Error("unexpected request")
			w.WriteHeader(400)
			return
		}
		args := body.Messages[1].Content
		if strings.Contains(args, "其他对话内容") || strings.Contains(args, "北郊私密代号") {
			t.Error("unrelated context")
		}
		answer := ""
		switch body.Messages[0].Content {
		case memoryIntentPrompt:
			intent.Add(1)
			if !strings.Contains(args, "计划去北郊看星星") || !strings.Contains(args, "Which?") {
				t.Error(args)
			}
			answer = `{"action":"none","confidence":0.98,"recall":{"mode":"reference","targets":[]}}`
		case rewriteMemoryPrompt:
			deep.Add(1)
			answer = `{"cues":["虚构地点"],"needs_clarification":true}`
		default:
			t.Error("extra request")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\ndata: [DONE]\n\n", answer)
	}))
	defer remote.Close()
	cfg := DefaultSettings()
	cfg.Profiles[0].Model = "local"
	cfg.Profiles[0].APIKeyEnv = ""
	cfg.Profiles[0].BaseURL = remote.URL
	if err := s.SaveSettings(base, cfg); err != nil {
		t.Fatal(err)
	}
	ctx, release := s.watchRecall(base)
	defer release()
	u, _, err := s.BeginMemoryTurn(ctx, c.ID, "Which?", nil, cfg.Memory)
	if err != nil {
		t.Fatal(err)
	}
	provider := NewCompatibleProvider()
	worker := MemoryWorker{Store: s, Provider: provider}
	if ok, err := worker.runOnce(base, "explicit"); err != nil || !ok {
		t.Fatal(ok, err)
	}
	if _, ok := s.intentWaiters.Load(u.ID); ok {
		t.Fatal("waiter retained after commit")
	}
	trace := &retrievalTrace{}
	prompt, _, err := BuildContextWithProvider(context.WithValue(ctx, traceKey{}, trace), s, cfg, c.ID, u.Content, provider)
	raw := string(mustJSON(prompt))
	if err != nil || trace.Rewrite != "clarify" || intent.Load() != 1 || deep.Load() != 0 || !strings.Contains(raw, "本轮指代仍不明确") || strings.Contains(raw, "虚构地点") {
		t.Fatal(err, trace, intent.Load(), deep.Load(), raw)
	}
}

func TestSemanticRecallGuardrails(t *testing.T) {
	cfg := DefaultSettings()
	policy := cfg.Memory
	for _, raw := range []string{
		`{"action":"none","confidence":1,"recall":{"mode":"bad"}}`,
		`{"action":"none","confidence":1,"recall":{"mode":"multi","targets":["unseen"]}}`,
		`{"action":"none","confidence":1,"recall":"invalid"}`,
		`{"action":"none","confidence":1}`,
	} {
		var i MemoryIntent
		if err := decodeObject([]byte(raw), &i); err != nil || i.validate() != nil || i.recallFor(policy) != nil {
			t.Fatal(i, err)
		}
	}
	for _, action := range []string{"skip", "mute", "forget", "remember", "update"} {
		i := MemoryIntent{Action: action, Confidence: 1, Recall: &recallDecision{Mode: "complex"}}
		if i.recallFor(policy).Mode != "none" {
			t.Fatal(action)
		}
	}
	for _, invalid := range []recallDecision{
		{Mode: "reference"}, {Mode: "reference", Targets: []string{"甲", "乙"}},
		{Mode: "multi", Targets: []string{"Park", " park "}}, {Mode: "multi", Targets: []string{"甲", "乙", "丙", "丁", "戊"}},
		{Mode: "multi", Targets: []string{"甲", "乙\n丙"}}, {Mode: "reference", Targets: []string{strings.Repeat("文", 161)}},
	} {
		if (MemoryIntent{Action: "none", Confidence: 1, Recall: &invalid}).recallFor(policy) != nil {
			t.Fatal("invalid recall accepted", invalid)
		}
	}
	d := (MemoryIntent{Action: "none", Confidence: 1, Recall: &recallDecision{Mode: "reference", Targets: []string{"  北郊观星安排？ "}}}).recallFor(policy)
	if d == nil || len(d.Targets) != 1 || d.Targets[0] != "北郊观星安排？" {
		t.Fatal("standalone question lost", d)
	}
	s := &Store{}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	ctx, release := s.watchRecall(ctx)
	turn := semanticFor(ctx)
	turn.messageID = "late"
	s.intentWaiters.Store("late", turn.ready)
	if turn.decision(ctx, cfg, nil, "?", nil, true) != nil {
		t.Fatal("timeout")
	}
	release()
	s.deliverRecall("late", d)
	if len(turn.ready) != 0 {
		t.Fatal("late result")
	}
}

func TestSemanticHintProtocol(t *testing.T) {
	var op MemoryOperation
	if err := decodeObject([]byte(`{"content":"Nunca tomo café por la noche","hints":{"semantic":{"enhance":true,"dimensions":["habit","preference","unexpected"],"retrieval_text":"Bebidas sin café antes de dormir"}}}`), &op); err != nil {
		t.Fatal(err)
	}
	_, tags, _, v := hintIndex(op.Content, "fact", op.Hints)
	if !strings.Contains(v, "Bebidas sin café") || !strings.Contains(strings.Join(tags, ","), "semantic:habit,semantic:preference,semantic:other") {
		t.Fatal(tags, v)
	}
	for _, raw := range []string{`{"semantic":{"enhance":false,"dimensions":["habit"],"retrieval_text":"test"}}`, `{"semantic":22}`, `{"scenes":["酒店"]}`} {
		var h MemoryHints
		if err := decodeObject([]byte(raw), &h); err != nil {
			t.Fatal(err)
		}
		if _, _, _, v := hintIndex("酒店住宿要求安静", "preference", h); v != "" {
			t.Fatal(v)
		}
	}
}

// 从真实写入事务核对私有索引和事实的边界，不向真实模型发请求。
func TestSemanticWriteVisibility(t *testing.T) {
	ctx := context.Background()
	for _, tt := range []struct {
		name                string
		enabled, restricted bool
	}{
		{"enabled", true, false}, {"private", true, true}, {"disabled", false, false},
	} {
		// 单独建库，避免同一正文触发历史事实去重，混淆不同策略下的首次写入。
		s := testStore(t)
		c, err := s.CreateConversation(ctx)
		if err != nil {
			t.Fatal(err)
		}
		u := v2Turn(t, s, c.ID, "请记住，熬夜后不要约我早起跑步", "completed")
		job := claimV2(t, s)
		op := operation(u, "exercise."+tt.name, "熬夜后不要约我早起跑步")
		op.Hints.Semantic = &semanticHint{Enhance: true, Dimensions: []string{"habit", "goal"}, RetrievalText: "熬夜次日避免晨练"}
		if tt.restricted {
			op.Scope = "private"
		}
		policy := DefaultSettings().Memory
		policy.EnhancedVectors = tt.enabled
		n, err := s.ApplyMemoryJob(ctx, *job, MemoryExtraction{ExplicitIntent: true, Operations: []MemoryOperation{op}}, nil, policy)
		if err != nil || n != 1 {
			t.Fatal(tt, n, err)
		}
		var text, extra string
		if err := s.db.QueryRowContext(ctx, "SELECT m.content,h.vector_text FROM memories m JOIN memory_hints h ON h.memory_id=m.id WHERE m.source_message_id=$1", u.ID).Scan(&text, &extra); err != nil || text != op.Content || (extra != "") != (tt.enabled && !tt.restricted) {
			t.Fatal(tt, text, extra, err)
		}
	}
}

func TestSemanticIndependentTargets(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	requests := examFixture(t, s)
	cfg, err := s.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cfg.EmbeddingProfileID, cfg.RerankProfileID = "", ""
	cfg.Memory.QueryRewrite, cfg.Memory.SummaryEnabled = true, true
	c, err := s.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	first, err := s.AddMemory(ctx, "摄影展安排在南站", "fact", "", "active")
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.AddMemory(ctx, "周末跑团集合点是北门", "fact", "", "active")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec("UPDATE conversations SET working_state='{\"topic\":\"摄影展安排在南站\"}' WHERE id=$1", c.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err = s.BeginTurn(ctx, c.ID, "那个呢？", false); err != nil {
		t.Fatal(err)
	}
	if _, hits, err := BuildContextWithProvider(ctx, s, cfg, c.ID, "那个呢？", nil); err != nil || len(hits) > 0 {
		t.Fatal("旧话题不应自动扩展检索", hits, err)
	}
	for _, plan := range []*recallDecision{
		{Mode: "reference", Targets: []string{"摄影展"}},
		{Mode: "multi", Targets: []string{"摄影展", "周末跑团"}},
	} {
		tr := &retrievalTrace{}
		hits, err := s.RecallRanked(context.WithValue(withDecision(ctx, plan), traceKey{}, tr), cfg, c.ID, "Where?", NewCompatibleProvider())
		found := map[string]bool{}
		for _, m := range hits {
			found[m.ID] = true
		}
		if err != nil || !found[first.ID] || found[second.ID] != (plan.Mode == "multi") || tr.Lanes[plan.Mode] < len(plan.Targets) || tr.Rewrite != "ok" || requests.Load() != 0 || strings.Contains(string(mustJSON(tr)), "摄影展") {
			t.Fatal(plan, hits, err, tr, requests.Load())
		}
	}
}

// 端到端题目没有写入任务。通过和正式聊天一致的协议获取多目标计划，
// 让第一个向量接口失败，确认第二个目标仍检索、首个目标的本地匹配仍保留。
func TestSemanticReadOnlyMultiPartialFailure(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	var plans, vectors atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Input    []string       `json:"input"`
			Messages []ModelMessage `json:"messages"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil {
			t.Error("bad request")
			w.WriteHeader(400)
			return
		}
		switch {
		case len(body.Messages) >= 2 && body.Messages[0].Content == memoryIntentPrompt:
			plans.Add(1)
			if strings.Contains(body.Messages[1].Content, "request_message_id") || !strings.Contains(body.Messages[1].Content, "Do they meet in the same place?") {
				t.Error("wrong read-only input", body.Messages[1].Content)
			}
			answer := `{"action":"none","confidence":1,"recall":{"mode":"multi","targets":["摄影展地点","周末跑团集合点"]}}`
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\ndata: [DONE]\n\n", answer)
		case len(body.Input) == 1:
			vector := []float32{1, 0}
			switch body.Input[0] {
			case "摄影展地点定在东门":
				vector = []float32{0, 1}
			case "晨练约在西门":
			case "摄影展地点":
				vectors.Add(1)
				w.WriteHeader(400)
				return
			case "周末跑团集合点":
				vectors.Add(1)
			default:
				t.Error("unexpected query", body.Input)
			}
			writeJSON(w, 200, map[string]any{"data": []map[string]any{{"index": 0, "embedding": vector}}})
		default:
			t.Error("unexpected model request")
			w.WriteHeader(400)
		}
	}))
	defer remote.Close()
	cfg := DefaultSettings()
	cfg.Profiles[0].BaseURL = remote.URL
	cfg.Profiles[0].Model = "fixture"
	cfg.Profiles[0].APIKeyEnv = ""
	embed := cfg.Profiles[0]
	embed.ID, embed.Model, embed.Capabilities = "embedding", "embedding", []string{"embedding"}
	cfg.Profiles = append(cfg.Profiles, embed)
	cfg.EmbeddingProfileID = embed.ID
	cfg.RerankProfileID = ""
	cfg.Memory.QueryRewrite = true
	cfg.Memory.EnhancedVectors = false
	if err := s.SaveSettings(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	cfg, err := s.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"摄影展地点定在东门", "晨练约在西门"} {
		if _, err = s.AddMemory(ctx, text, "fact", "", "active"); err != nil {
			t.Fatal(err)
		}
	}
	worker := MemoryWorker{Store: s, Provider: NewCompatibleProvider()}
	if err = s.queueEmbeddingJobs(ctx, cfg.Profile("embedding"), cfg.Memory); err != nil {
		t.Fatal(err)
	}
	for {
		j, e := s.ClaimJob(ctx)
		if e != nil {
			t.Fatal(e)
		}
		if j == nil {
			break
		}
		if err = worker.runEmbeddingJob(ctx, *j, cfg); err != nil {
			t.Fatal(err)
		}
	}
	c, err := s.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tr := &retrievalTrace{}
	ctx = context.WithValue(ctx, traceKey{}, tr)
	ctx = context.WithValue(ctx, semanticKey{}, &semanticTurn{probe: true})
	hits, err := s.RecallRanked(ctx, cfg, c.ID, "Do they meet in the same place?", NewCompatibleProvider())
	if err != nil || len(hits) != 2 || plans.Load() != 1 || vectors.Load() != 2 || tr.SemanticReason != "multi" || tr.Embedding != "unavailable" || tr.Lanes["multi"] != 1 || tr.Lanes["vector"] != 1 {
		t.Fatal(err, len(hits), plans.Load(), vectors.Load(), tr)
	}
}
