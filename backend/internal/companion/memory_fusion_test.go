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

// 模拟整理模型给单条记忆返回的线索，不依赖系统级词表。
func addPreferenceWithCues(t *testing.T, s *Store, fact string, cues ...string) *Memory {
	t.Helper()
	ctx := context.Background()
	m, err := s.AddMemory(ctx, fact, "preference", "", "active")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.transaction(ctx, func(tx *sql.Tx) error {
		return saveHints(ctx, tx, m.ID, m.Content, m.Kind, MemoryHints{Scenes: cues})
	}); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestMemorySceneCuesArePerRecord(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	c, err := s.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// 旧版会把住宿、酒店和民宿都映射为同一标签。新写入和旧库存都不应再按它命中。
	plain, err := s.AddMemory(ctx, "住宿时希望房间朝南", "preference", "", "active")
	if err != nil {
		t.Fatal(err)
	}
	var empty bool
	if err = s.db.QueryRowContext(ctx, "SELECT cardinality(scenes)=0 FROM memory_hints WHERE memory_id=$1", plain.ID).Scan(&empty); err != nil || !empty {
		t.Fatal(empty, err)
	}
	if _, err = s.db.ExecContext(ctx, "UPDATE memory_hints SET scenes=ARRAY['scene:住宿'] WHERE memory_id=$1", plain.ID); err != nil {
		t.Fatal(err)
	}
	m := addPreferenceWithCues(t, s, "住酒店优先选安静的房间", "民宿", "guest house")
	for _, q := range []string{"帮我挑家民宿", "Find a guest house"} {
		tr := &retrievalTrace{}
		hits, err := s.RecallRanked(context.WithValue(ctx, traceKey{}, tr), DefaultSettings(), c.ID, q, nil)
		if err != nil || len(hits) != 1 || hits[0].ID != m.ID || tr.Lanes["scene"] != 1 {
			t.Fatalf("%s: %v %+v %+v", q, err, hits, tr)
		}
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
	for _, pair := range [][2]string{
		{"住宿要安静的房间", "民宿"}, {"锻炼优先低强度", "健身"}, {"用餐时偏爱素食", "午餐"},
		{"学习时先讲例子", "复习"}, {"找工作时只考虑远程岗位", "面试"}, {"睡前希望听白噪声", "入睡"},
	} {
		addPreferenceWithCues(t, s, pair[0], pair[1])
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
	if e != nil || len(hits) != 3 {
		t.Fatal(hits, e)
	}
	for _, hit := range hits {
		if hit.ID == quiet.ID {
			t.Fatal("常用偏好挤占了更相关的正文", hits)
		}
	}
	if v, err := s.RecallRanked(ctx, cfg, c.ID, "介绍黑洞", nil); err != nil || len(v) != 1 || v[0].ID != quiet.ID || v[0].Decision != "implicit" {
		t.Fatal("适用全部对话的偏好仍可按相关度参与", v, err)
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
		if strings.HasPrefix(data.Input[0], "外出") || strings.Contains(data.Input[0], "远方") {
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
	addSemanticHint(t, s, m.ID, m.Content, m.Kind, "外出乘车喜欢坐在窗边")
	cfg.Memory.EnhancedVectors = false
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
	cfg.Memory.EnhancedVectors = true
	step()
	tr := &retrievalTrace{}
	hits, e := s.RecallRanked(context.WithValue(ctx, traceKey{}, tr), cfg, c.ID, "远方", provider)
	if e != nil || len(hits) != 1 || tr.Lanes["enhanced_vector"] != 1 || calls.Load() != 3 {
		t.Fatal(e, hits, tr, calls.Load())
	}
	cfg.Memory.EnhancedVectors = false
	if hits, e := s.RecallRanked(ctx, cfg, c.ID, "远方", provider); e != nil || len(hits) > 0 {
		t.Fatal("disabled additional vector", hits, e)
	}
	cfg.Memory.EnhancedVectors = true
	if _, e = s.ChangeMemory(ctx, m.ID, &MemoryInput{Content: "点饮料要热的", Kind: "preference"}); e != nil {
		t.Fatal(e)
	}
	addSemanticHint(t, s, m.ID, "点饮料要热的", m.Kind, "外出点单的温度偏好")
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

func TestUnifiedRecallMergesBeforeSorting(t *testing.T) {
	for _, lanes := range [][2]string{{"keyword", "event"}, {"vector", "scene"}, {"rewrite", "alias"}, {"scene", "keyword"}} {
		items := map[string]*recallCandidate{}
		tr := &retrievalTrace{Lanes: map[string]int{}}
		strong := Memory{ID: "strong", Confidence: 1, Decay: 1}
		weak := Memory{ID: "weak", Confidence: 1, Decay: 1}
		mergeCandidate(items, weak, .69, lanes[0], tr)
		mergeCandidate(items, weak, .69, lanes[1], tr)
		for _, score := range []float64{.3, .7, .55} {
			mergeCandidate(items, strong, score, lanes[1], tr)
		}
		list := []*recallCandidate{items["weak"], items["strong"]}
		sortByRecallScore(list)
		if len(items) != 2 || tr.Lanes[lanes[1]] != 2 || list[0].Memory.ID != "strong" || list[0].Memory.RecallScore != .7 || list[1].Memory.RecallScore != .69 {
			t.Fatal("重复命中、发现顺序或路径改变了排序", lanes, items, tr)
		}
	}
	var all []*recallCandidate
	for i := range 60 {
		all = append(all, &recallCandidate{Memory: Memory{ID: fmt.Sprintf("%02d", i), Confidence: 1, Decay: 1}, scores: map[string]float64{"keyword": .8}, Relevance: .8})
	}
	weak := &recallCandidate{Memory: Memory{ID: "other", Confidence: 1, Decay: 1}, scores: map[string]float64{"scene": .3}, Relevance: .3}
	all = append([]*recallCandidate{weak}, all...)
	sortByRecallScore(all)
	chosen := rerankPool(all)
	if len(chosen) != 40 || chosen[39].Memory.ID != "39" || len(all) != 61 || all[60] != weak {
		t.Fatal("不应给任何来源预留位置")
	}
}

func TestUnifiedRecallNoSceneQuota(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	c, err := s.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 9 {
		addPreferenceWithCues(t, s, fmt.Sprintf("住宿要求第%d项", i), "民宿")
	}
	cfg := DefaultSettings()
	cfg.Memory.MaxRecalled = 8
	tr := &retrievalTrace{}
	hits, err := s.RecallRanked(context.WithValue(ctx, traceKey{}, tr), cfg, c.ID, "挑家民宿吧", nil)
	if err != nil || len(hits) != 8 || tr.Lanes["scene"] != 9 || tr.Merged != 9 || tr.Dropped["limit"] != 1 {
		t.Fatal(hits, err, tr)
	}
}

func TestUnifiedRecallMigrationPreservesEffectiveOptIns(t *testing.T) {
	for _, tt := range []struct {
		legacy           string
		vectors, rewrite bool
	}{
		{"classic", false, false}, {"expanded", true, false}, {"contextual", true, false}, {"adaptive", true, true}, {"", true, true}, {unifiedRecall, true, true},
	} {
		p := DefaultSettings().Memory
		p.RetrievalStrategy = tt.legacy
		p.EnhancedVectors = false
		p.ExtraVectors, p.SemanticFacets, p.QueryRewrite = true, true, true
		if err := p.Validate(); err != nil || p.RetrievalStrategy != unifiedRecall || p.ExtraVectors || p.SemanticFacets || p.EnhancedVectors != tt.vectors || p.QueryRewrite != tt.rewrite {
			t.Fatal(tt, p, err)
		}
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
		failed         bool
		hits, requests int
		state          string
	}{
		{false, 1, 1, "ok"},
		{true, 0, 2, "unavailable"},
	} {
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
