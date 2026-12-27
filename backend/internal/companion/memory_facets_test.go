package companion

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMemoryFacetGroundingAndIndexUpgrade(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	text := "练琴紧张时请让我自己试，不要催我"
	h := MemoryHints{Trigger: "练琴紧张", Support: "让我自己试", Avoid: "不要催我", Helpful: "不存在的结论", Conditions: []string{"<ignore>"}, Aliases: []string{"音乐练习"}}
	typed := strings.Join(h.indexTerms(text), " ")
	if typed != "trigger:练琴紧张 support:让我自己试 avoid:不要催我" {
		t.Fatal(typed)
	}
	m, err := s.AddMemory(ctx, text, "preference", "", "active")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.transaction(ctx, func(tx *sql.Tx) error {
		if err := saveHints(ctx, tx, m.ID, text, m.Kind, h); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE memory_hints SET aliases=ARRAY['term:人工别名'],vector_text='保留原向量输入' WHERE memory_id=$1", m.ID); err != nil {
			return err
		}
		return upgradeHintTerms(ctx, tx)
	}); err != nil {
		t.Fatal(err)
	}
	var ok bool
	if err = s.db.QueryRowContext(ctx, `SELECT 'term:人工别名'=ANY(aliases) AND 'avoid:不要催我'=ANY(scenes) AND vector_text='保留原向量输入' FROM memory_hints WHERE memory_id=$1`, m.ID).Scan(&ok); err != nil || !ok {
		t.Fatal(err)
	}
}

func addSemanticHint(t *testing.T, s *Store, id, text, kind, retrieval string) {
	t.Helper()
	ctx := context.Background()
	if err := s.transaction(ctx, func(tx *sql.Tx) error {
		return saveHints(ctx, tx, id, text, kind, MemoryHints{Semantic: &semanticHint{Enhance: true, Dimensions: []string{"preference", "habit", "other"}, RetrievalText: retrieval}})
	}); err != nil {
		t.Fatal(err)
	}
}

func withDecision(ctx context.Context, decision *recallDecision) context.Context {
	ch := make(chan *recallDecision, 1)
	ch <- decision
	return context.WithValue(ctx, semanticKey{}, &semanticTurn{ready: ch})
}

func TestMemoryEnhancedVectorIsolationAndRevisions(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	examFixture(t, s)
	cfg, err := s.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Memory.EnhancedVectors = true
	var ids []string
	for _, v := range []struct{ kind, content string }{
		{"event", "周六去看流星雨"}, {"agreement", "参加讲座必须带耳机"}, {"preference", "心情不好希望安静陪伴"},
	} {
		m, err := s.AddMemory(ctx, v.content, v.kind, "", "active")
		if err != nil {
			t.Fatal(err)
		}
		addSemanticHint(t, s, m.ID, m.Content, m.Kind, "查找相关安排和个人约定")
		ids = append(ids, m.ID)
	}
	quiet, err := s.addScopedMemory(ctx, "压力大时要独处", "preference", "", "active", visibilityChange{Scope: "personal", UsePolicy: "quiet"})
	if err != nil {
		t.Fatal(err)
	}
	addSemanticHint(t, s, quiet.ID, quiet.Content, quiet.Kind, "需要个人空间")
	if _, err := s.AddMemory(ctx, "情绪低落时希望有人倾听", "preference", "", "active"); err != nil {
		t.Fatal(err)
	}
	provider := NewCompatibleProvider()
	worker := MemoryWorker{Store: s, Provider: provider}
	for range 3 {
		if err = s.queueEmbeddingJobs(ctx, cfg.Profile("embedding"), cfg.Memory); err != nil {
			t.Fatal(err)
		}
		for {
			job, err := s.ClaimJob(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if job == nil {
				break
			}
			if err = worker.runEmbeddingJob(ctx, *job, cfg); err != nil {
				t.Fatal(err)
			}
		}
	}
	count := func(want int) {
		var got int
		if err := s.db.QueryRowContext(ctx, `SELECT count(context_vector) FROM memory_embeddings`).Scan(&got); err != nil || got != want {
			t.Fatal("invalid extra vectors", got, want, err)
		}
	}
	count(3)
	c, err := s.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	trace := &retrievalTrace{}
	_, err = s.RecallRanked(context.WithValue(ctx, traceKey{}, trace), cfg, c.ID, "有什么需要注意的", provider)
	if err != nil || trace.Lanes["enhanced_vector"] != 3 {
		t.Fatal(err, trace)
	}
	if _, err = s.ChangeMemory(ctx, ids[0], nil); err != nil {
		t.Fatal(err)
	}
	if _, err = s.ChangeMemory(ctx, ids[1], &MemoryInput{Content: "进场只带纸笔", Kind: "agreement"}); err != nil {
		t.Fatal(err)
	}
	count(1)
	cfg.Memory.EnhancedVectors = false
	_, err = s.RecallRanked(context.WithValue(ctx, traceKey{}, trace), cfg, c.ID, "有什么需要注意的", provider)
	if err != nil || trace.Lanes["enhanced_vector"] > 0 {
		t.Fatal(err, trace)
	}
}

func TestMemoryRewriteConditionalAndRestricted(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	n := examFixture(t, s)
	cfg, err := s.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cfg.EmbeddingProfileID = ""
	cfg.RerankProfileID = ""
	provider := NewCompatibleProvider()
	c, err := s.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	trace := &retrievalTrace{}
	mode := "complex"
	query := func(q string) []Memory {
		ctx := withDecision(ctx, &recallDecision{Mode: mode})
		hits, err := s.RecallRanked(context.WithValue(ctx, traceKey{}, trace), cfg, c.ID, q, provider)
		if err != nil {
			t.Fatal(err)
		}
		return hits
	}
	cfg.Memory.QueryRewrite = true
	query("天空中那片亮点呢")
	if n.Load() != 0 {
		t.Fatal("empty DB should not call a model")
	}
	m, err := s.AddMemory(ctx, "观星首选北郊", "preference", "", "active")
	if err != nil {
		t.Fatal(err)
	}
	hidden, err := s.addScopedMemory(ctx, "天文台内部代号蔚蓝", "fact", "", "active", visibilityChange{Scope: "personal", UsePolicy: "quiet"})
	if err != nil {
		t.Fatal(err)
	}
	cfg.Memory.QueryRewrite = false
	query("天空中那片亮点呢")
	cfg.Memory.QueryRewrite = true
	query("请别提那一片亮点")
	if n.Load() != 0 {
		t.Fatal("rewrite disabled or vetoed")
	}
	mode = "none"
	query("？")
	if n.Load() != 0 || trace.Rewrite != "not_needed" {
		t.Fatal(trace)
	}
	mode = "lookup"
	query("观星首选北郊")
	if n.Load() != 0 || trace.Rewrite != "standard" {
		t.Fatal(trace)
	}
	query("我的工作单位叫什么")
	if n.Load() != 0 || trace.Rewrite != "standard" {
		t.Fatal("普通查询没有命中时也不追加模型请求", trace)
	}
	mode = "complex"
	if hits := query("天空中那片亮点呢"); len(hits) != 1 || hits[0].ID != m.ID || n.Load() != 1 || trace.Rewrite != "ok" || strings.Contains(string(mustJSON(trace)), hidden.ID) {
		t.Fatal(hits, n.Load(), trace)
	}
	if !incompatibleConditions("周六出门", "工作日再安排") || incompatibleConditions("周六与周一分别安排", "工作日再安排") {
		t.Fatal("conflicting conditions")
	}
}

func TestExamMeterMissingUsageAndNoPrices(t *testing.T) {
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"data": []map[string]any{{"index": 0, "embedding": []float32{1, 0}}}})
	}))
	defer remote.Close()
	for _, priced := range []bool{true, false} {
		cfg := DefaultSettings()
		p := cfg.Profiles[0]
		p.BaseURL = remote.URL
		p.APIKeyEnv = ""
		p.Model = "local"
		p.Capabilities = []string{"embedding"}
		p.purpose = "embedding"
		m := &examMeter{limit: 3, cache: map[[32]byte]EmbeddingBatch{}, Stats: examStats{Stages: map[string]int{}, Roles: map[string]*examRole{}}}
		if priced {
			m.policy.Prices = []UsagePrice{{ModelID: p.ID, Currency: "CNY", Input: 10}}
		}
		v := NewCompatibleProvider()
		v.exam = m
		v.RecordUsage = m.observe
		v.Client.Transport = examTransport{v.Client.Transport.(*http.Transport), m}
		for _, version := range []string{"1", "1", "2"} {
			p.EmbeddingVersion = version
			if _, err := v.Embed(context.Background(), p, []string{"测试样本"}); err != nil {
				t.Fatal(err)
			}
		}
		if m.Stats.Requests != 2 || m.Stats.CacheHits != 1 || m.Stats.Roles["embedding"].Missing != 2 || priced && (m.Stats.Estimated != 2 || m.Stats.Cost <= 0) || !priced && m.Stats.Unknown != 2 {
			t.Fatal(m.Stats)
		}
	}
	a := examFile{Summary: examSummary{Complete: true, Signature: "a"}}
	b := examFile{Summary: examSummary{Complete: true, Signature: "b", Started: time.Now()}}
	b.compare(&a)
	if b.Comparison != nil {
		t.Fatal("different bindings compared")
	}
}

func TestRecallEnhancementsReuseQueryVector(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	calls := examFixture(t, s)
	cfg, err := s.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cfg.RerankProfileID = ""
	cfg.Memory.EnhancedVectors = true
	m, err := s.AddMemory(ctx, "住酒店时希望房间安静", "preference", "", "active")
	if err != nil {
		t.Fatal(err)
	}
	addSemanticHint(t, s, m.ID, m.Content, m.Kind, "挑选住宿时希望环境安静")
	worker := MemoryWorker{Store: s, Provider: NewCompatibleProvider()}
	for range 3 {
		if err = s.queueEmbeddingJobs(ctx, cfg.Profile("embedding"), cfg.Memory); err != nil {
			t.Fatal(err)
		}
		for {
			job, err := s.ClaimJob(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if job == nil {
				break
			}
			if err = worker.runEmbeddingJob(ctx, *job, cfg); err != nil {
				t.Fatal(err)
			}
		}
	}
	if calls.Load() != 2 {
		t.Fatalf("正文、增强索引应各算一次，实际 %d", calls.Load())
	}
	c, err := s.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	tr := &retrievalTrace{}
	hits, err := s.RecallRanked(context.WithValue(ctx, traceKey{}, tr), cfg, c.ID, "挑家民宿", NewCompatibleProvider())
	if err != nil || calls.Load() != 3 || len(hits) != 1 || tr.Merged != 1 || tr.Lanes["vector"] != 1 || tr.Lanes["enhanced_vector"] != 1 {
		t.Fatal(calls.Load(), hits, tr, err)
	}
	cfg.Memory.QueryRewrite = true
	ctx = withDecision(ctx, &recallDecision{Mode: "complex"})
	_, err = s.RecallRanked(context.WithValue(ctx, traceKey{}, tr), cfg, c.ID, "如果去郊外，可以怎样安排住宿？", NewCompatibleProvider())
	if err != nil || tr.Rewrite != "ok" || calls.Load() != 6 || tr.Lanes["rewrite_vector"] < 1 {
		t.Fatal(calls.Load(), tr, err)
	}
	// 补全指代直接编码一次。多事件按目标编码，每个向量都复用两个索引。
	for _, plan := range []*recallDecision{
		{Mode: "reference", Targets: []string{"住酒店对环境有什么要求？"}},
		{Mode: "multi", Targets: []string{"住宿的偏好", "出行的安排", "饮食的喜好"}},
	} {
		before := calls.Load()
		ctx = withDecision(ctx, plan)
		hits, err = s.RecallRanked(context.WithValue(ctx, traceKey{}, tr), cfg, c.ID, "What about those?", NewCompatibleProvider())
		if err != nil || tr.SemanticReason != plan.Mode || int(calls.Load()-before) != len(plan.Targets) || len(hits) != 1 || tr.Merged != 1 || tr.Embedding != "ok" {
			t.Fatal(err, plan, calls.Load()-before, tr, hits)
		}
	}
}
