package companion

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestMemoryFusionHintsLifecycle(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	c, err := s.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	u := v2Turn(t, s, c.ID, "请记住，我给工作画板取名叫银杏", "completed")
	op := operation(u, "drawing.surface", "工作画板名为银杏")
	op.Kind = "fact"
	op.Hints = MemoryHints{Aliases: []string{"速写工具", "concept board", "内部别名勿引用", "<not a cue>"}}
	if n := applyV2(t, s, *claimV2(t, s), op); n != 1 {
		t.Fatal(n)
	}
	cfg := DefaultSettings()
	other, err := s.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	q := "我的速写工具叫什么？"
	if _, _, err = s.BeginTurn(ctx, other.ID, q, false); err != nil {
		t.Fatal(err)
	}
	trace := &retrievalTrace{}
	msg, hits, err := BuildContextWithProvider(context.WithValue(ctx, traceKey{}, trace), s, cfg, other.ID, q, nil)
	if err != nil || len(hits) != 1 || !strings.Contains(msg[0].Content, "银杏") || strings.Contains(msg[0].Content, "内部别名") || trace.Lanes["alias"] != 1 || trace.Delivered != 1 {
		t.Fatal("missing or leaking generated terms", hits, err, trace)
	}
	id := hits[0].ID
	cfg.Memory.RetrievalStrategy = "classic"
	if v, e := s.RecallRanked(ctx, cfg, c.ID, q, nil); e != nil || len(v) != 0 {
		t.Fatal("baseline changed", v, e)
	}
	cfg.Memory.RetrievalStrategy = "expanded"
	if v, e := s.RecallRanked(ctx, cfg, c.ID, "concept board", nil); e != nil || len(v) != 1 {
		t.Fatal("alias miss", v, e)
	}
	if _, e := s.ChangeMemory(ctx, id, &MemoryInput{Kind: "fact", Content: "新的项目叫寒山"}); e != nil {
		t.Fatal(e)
	}
	if v, e := s.RecallRanked(ctx, cfg, c.ID, q, nil); e != nil || len(v) != 0 {
		t.Fatal("stale aliases", v, e)
	}
	if _, e := s.ChangeMemory(ctx, id, nil); e != nil {
		t.Fatal(e)
	}
	var n int
	if err = s.db.QueryRow("SELECT count(*) FROM memory_hints").Scan(&n); err != nil || n != 0 {
		t.Fatal("orphan index", n, err)
	}
}

func TestMemoryFusionNewScenarios(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	c, err := s.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cfg := DefaultSettings()
	// Competing preferences from unrelated situations, in the same store.
	for _, fact := range []string{"住宿要安静的房间", "锻炼优先低强度", "用餐时偏爱素食", "学习时先讲例子", "找工作时只考虑远程岗位", "睡前希望听白噪声"} {
		if _, err := s.AddMemory(ctx, fact, "preference", "", "active"); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range [][2]string{
		{"在海边挑家民宿吧", "安静"}, {"明天的健身内容怎么安排", "低强度"}, {"午餐有什么建议", "素食"},
		{"帮我整理复习大纲", "例子"}, {"面试机会怎么选", "远程"}, {"最近入睡比较慢", "白噪声"},
		{"换算一下摄氏温度", ""}, {"帮我给生日贺卡润色", ""}, {"写个并发队列", ""}, {"分析这份季度财报", ""},
	} {
		tr := &retrievalTrace{}
		v, e := s.RecallRanked(context.WithValue(ctx, traceKey{}, tr), cfg, c.ID, p[0], nil)
		if e != nil || p[1] == "" && len(v) != 0 || p[1] != "" && (len(v) != 1 || !strings.Contains(v[0].Content, p[1]) || v[0].Decision != "implicit") {
			t.Errorf("%s %+v %v %+v", p[0], v, e, tr)
		}
	}
	cfg.Memory.RetrievalStrategy = "expanded"
	if v, e := s.RecallRanked(ctx, cfg, c.ID, "今天午餐推荐", nil); e != nil || len(v) > 0 {
		t.Fatal("scene ran in expansion-only mode", v, e)
	}
}

func TestMemoryFusionPreferenceAndPrivacy(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	c, _ := s.CreateConversation(ctx)
	cfg := DefaultSettings()
	cfg.Memory.MaxRecalled = 3
	quiet, err := s.AddMemory(ctx, "每次交流都请使用简体中文", "preference", "", "active")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddMemory(ctx, "心情低落的时候每次回复都简短", "preference", "", "active"); err != nil {
		t.Fatal(err)
	}
	for i := range 5 {
		if _, err := s.AddMemory(ctx, fmt.Sprintf("短篇创作 %d", i), "fact", "", "active"); err != nil {
			t.Fatal(err)
		}
	}
	hits, e := s.RecallRanked(ctx, cfg, c.ID, "短篇创作", nil)
	if e != nil || len(hits) != 3 || hits[2].ID != quiet.ID || hits[2].Decision != "implicit" {
		t.Fatal(hits, e)
	}
	if e = s.transaction(ctx, func(tx *sql.Tx) error {
		return changeVisibilityTx(ctx, tx, quiet.ID, visibilityChange{UsePolicy: "quiet"})
	}); e != nil {
		t.Fatal(e)
	}
	tr := &retrievalTrace{}
	if v, e := s.RecallRanked(context.WithValue(ctx, traceKey{}, tr), cfg, c.ID, "介绍黑洞", nil); e != nil || len(v) != 0 || strings.Contains(string(mustJSON(tr)), quiet.ID) {
		t.Fatal(v, e, tr)
	}
	sensitive := true
	m, e := s.addScopedMemory(ctx, "我住酒店要高楼层", "preference", "", "active", visibilityChange{Scope: "personal", Sensitive: &sensitive, UsePolicy: "normal"})
	if e != nil {
		t.Fatal(e)
	}
	if v, e := s.RecallRanked(context.WithValue(ctx, traceKey{}, tr), cfg, c.ID, "选个民宿吧", nil); e != nil || len(v) != 0 || strings.Contains(string(mustJSON(tr)), m.ID) {
		t.Fatal(v, e, tr)
	}
	if v, e := s.RecallRanked(ctx, cfg, c.ID, "酒店", nil); e != nil || len(v) != 0 {
		t.Fatal("private permission inferred", v, e)
	}
}

func TestMemoryFusionContextVector(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	var calls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var data struct {
			Input []string `json:"input"`
		}
		if json.NewDecoder(r.Body).Decode(&data) != nil || len(data.Input) != 1 {
			t.Error("unexpected request")
			http.Error(w, "", 400)
			return
		}
		calls.Add(1)
		vector := []float32{1, 0}
		if strings.HasPrefix(data.Input[0], "适用场景") || strings.Contains(data.Input[0], "远方") {
			vector = []float32{0, 1}
		}
		writeJSON(w, 200, map[string]any{"data": []map[string]any{{"index": 0, "embedding": vector}}})
	}))
	defer upstream.Close()
	cfg := DefaultSettings()
	p := cfg.Profiles[0]
	p.ID = "local-embed"
	p.Model = "embed"
	p.BaseURL = upstream.URL
	p.Capabilities = []string{"embedding"}
	p.APIKeyEnv = ""
	cfg.Profiles = append(cfg.Profiles, p)
	cfg.EmbeddingProfileID = p.ID
	provider := NewCompatibleProvider()
	worker := MemoryWorker{Store: s, Provider: provider}
	m, e := s.AddMemory(ctx, "出行喜欢靠窗", "preference", "", "active")
	if e != nil {
		t.Fatal(e)
	}
	c, _ := s.CreateConversation(ctx)
	step := func() {
		t.Helper()
		if err := s.queueEmbeddingJobs(ctx, cfg.Profile("embedding"), cfg.Memory); err != nil {
			t.Fatal(err)
		}
		j := claimV2(t, s)
		if err := worker.runEmbeddingJob(ctx, *j, cfg); err != nil {
			t.Fatal(err)
		}
	}
	step()
	if err := s.queueEmbeddingJobs(ctx, cfg.Profile("embedding"), cfg.Memory); err != nil {
		t.Fatal(err)
	}
	if j, e := s.ClaimJob(ctx); e != nil || j != nil {
		t.Fatal("opt-in required", j, e)
	}
	cfg.Memory.ExtraVectors = true
	step()
	tr := &retrievalTrace{}
	hits, e := s.RecallRanked(context.WithValue(ctx, traceKey{}, tr), cfg, c.ID, "远方", provider)
	if e != nil || len(hits) != 1 || tr.Lanes["context_vector"] != 1 || calls.Load() != 3 {
		t.Fatal(e, hits, tr, calls.Load())
	}
	cfg.Memory.ExtraVectors = false
	if hits, e := s.RecallRanked(ctx, cfg, c.ID, "远方", provider); e != nil || len(hits) > 0 {
		t.Fatal("disabled additional vector", hits, e)
	}
	cfg.Memory.ExtraVectors = true
	if _, e = s.ChangeMemory(ctx, m.ID, &MemoryInput{Content: "点饮料要热的", Kind: "preference"}); e != nil {
		t.Fatal(e)
	}
	step()
	if err := s.queueEmbeddingJobs(ctx, cfg.Profile("embedding"), cfg.Memory); err != nil {
		t.Fatal(err)
	}
	stale := claimV2(t, s)
	if _, e = s.ChangeMemory(ctx, m.ID, &MemoryInput{Content: "改成温水", Kind: "preference"}); e != nil {
		t.Fatal(e)
	}
	before := calls.Load()
	if e = worker.runEmbeddingJob(ctx, *stale, cfg); e != nil || before != calls.Load() {
		t.Fatal("stale vector call", e)
	}
	var n int
	if e = s.db.QueryRow("SELECT count(*) FROM memory_embeddings").Scan(&n); e != nil || n != 0 {
		t.Fatal("stale vector", n, e)
	}
}

func TestMemoryFusionShortlistAndAdaptiveWeights(t *testing.T) {
	var all []*recallCandidate
	for i := range 60 {
		all = append(all, &recallCandidate{Memory: Memory{ID: fmt.Sprint(i)}, scores: map[string]float64{"keyword": .8}, Relevance: .8})
	}
	extra := &recallCandidate{scores: map[string]float64{"scene": .3}, Relevance: .3}
	chosen := shortlist(append(all, extra), false)
	if len(chosen) != 40 {
		t.Fatal(len(chosen))
	}
	found := false
	for _, item := range chosen {
		found = found || item == extra
	}
	if !found || routeWeights("什么名字", "adaptive")["keyword"] <= routeWeights("安排健身", "adaptive")["keyword"] {
		t.Fatal("lane starved or weights static")
	}
	bad := DefaultSettings().Memory
	bad.RetrievalStrategy = "invalid"
	if bad.Validate() == nil {
		t.Fatal("invalid strategy")
	}
}

func TestMemoryFusionLateThresholdAndFallback(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	c, err := s.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	m, err := s.AddMemory(ctx, "青岚标牌", "fact", "", "active")
	if err != nil {
		t.Fatal(err)
	}
	var fault atomic.Bool
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if fault.Load() {
			http.Error(w, "fixture", 503)
			return
		}
		var input struct {
			Documents []string `json:"documents"`
		}
		if json.NewDecoder(r.Body).Decode(&input) != nil || len(input.Documents) != 1 || input.Documents[0] != m.Content {
			t.Error("unexpected shortlist")
		}
		writeJSON(w, 200, map[string]any{"results": []map[string]any{{"index": 0, "relevance_score": .94}}})
	}))
	defer server.Close()
	cfg := DefaultSettings()
	p := cfg.Profiles[0]
	p.BaseURL, p.Model, p.ID, p.APIKeyEnv = server.URL, "fixture", "rerank", ""
	p.Capabilities = []string{"rerank"}
	cfg.Profiles = append(cfg.Profiles, p)
	cfg.RerankProfileID = p.ID
	cfg.Memory.RecallThreshold = .8
	provider := NewCompatibleProvider()
	for _, tt := range []struct {
		strategy       string
		failed         bool
		hits, requests int
		state          string
	}{
		{"classic", false, 0, 0, "too_few"},
		{"adaptive", false, 1, 1, "ok"},
		{"adaptive", true, 0, 2, "unavailable"},
	} {
		cfg.Memory.RetrievalStrategy = tt.strategy
		fault.Store(tt.failed)
		tr := &retrievalTrace{}
		hits, err := s.RecallRanked(context.WithValue(ctx, traceKey{}, tr), cfg, c.ID, "标牌上面刻的文字能告诉我吗", provider)
		if err != nil || len(hits) != tt.hits || int(calls.Load()) != tt.requests || tr.Rerank != tt.state {
			t.Errorf("late gate %+v, trace=%+v hits=%+v calls=%d err=%v", tt, tr, hits, calls.Load(), err)
		}
	}
}

func TestMemoryFusionTraceDistinguishesTruncation(t *testing.T) {
	trace := retrievalTrace{Dropped: map[string]int{}, Candidates: []traceItem{
		{ID: "one", Reason: "selected"}, {ID: "two", Reason: "selected"}, {ID: "three", Reason: "selected"},
	}}
	trace.afterPrompt([]Memory{{ID: "one", Decision: "explicit"}, {ID: "two", Decision: "ask"}})
	if trace.Delivered != 1 || trace.Dropped["trimmed"] != 1 || trace.Dropped["clarify"] != 1 {
		t.Fatal(trace)
	}
}
