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

func TestMemoryFacetsIsolationAndRevisions(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	examFixture(t, s)
	cfg, err := s.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Memory.SemanticFacets = true
	var ids []string
	for _, v := range []struct{ kind, content string }{
		{"event", "周六去看流星雨"}, {"agreement", "参加讲座必须带耳机"}, {"preference", "心情不好希望安静陪伴"},
	} {
		m, err := s.AddMemory(ctx, v.content, v.kind, "", "active")
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, m.ID)
	}
	if _, err := s.addScopedMemory(ctx, "压力大时要独处", "preference", "", "active", visibilityChange{Scope: "personal", UsePolicy: "quiet"}); err != nil {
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
		if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM memory_embeddings WHERE model LIKE '%:%'`).Scan(&got); err != nil || got != want {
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
	if err != nil || trace.Lanes["support_vector"] != 1 || trace.Lanes["event_vector"] != 1 || trace.Lanes["constraint_vector"] != 1 {
		t.Fatal(err, trace)
	}
	if _, err = s.ChangeMemory(ctx, ids[0], nil); err != nil {
		t.Fatal(err)
	}
	if _, err = s.ChangeMemory(ctx, ids[1], &MemoryInput{Content: "进场只带纸笔", Kind: "agreement"}); err != nil {
		t.Fatal(err)
	}
	count(1)
	cfg.Memory.SemanticFacets = false
	_, err = s.RecallRanked(context.WithValue(ctx, traceKey{}, trace), cfg, c.ID, "有什么需要注意的", provider)
	if err != nil || trace.Lanes["support_vector"] > 0 {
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
	query := func(q string) []Memory {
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
