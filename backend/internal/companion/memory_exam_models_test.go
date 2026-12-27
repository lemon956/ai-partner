package companion

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

// 检查抽样后每个题集的样本数与总量，避免小样本运行时无意丢掉整类题目。
func TestExamSampling(t *testing.T) {
	b, _ := loadBenchmarkCatalog()
	plans, _ := examPlans(b)
	for _, size := range []int{30, 100, 300} {
		sample := sampleExam(plans, size)
		count := 0
		for i, p := range sample {
			if p.Count < 1 || p.Hash == plans[i].Hash || p.Hash != sampleExam(plans, size)[i].Hash {
				t.Fatal("sampling", i)
			}
			for _, c := range p.Cases {
				for j, q := range c.Probes {
					count++
					if q.number < 1 || c.score(j, nil, "").ID != fmt.Sprintf("%s-%02d", c.ID, q.number) {
						t.Fatal("question ID lost")
					}
				}
			}
		}
		if count != size {
			t.Fatal(count, size)
		}
	}
}

func examFixture(t *testing.T, s *Store) *atomic.Int32 {
	return examFixtureWithFailure(t, s, false)
}

func examFixtureWithFailure(t *testing.T, s *Store, failFirst bool) *atomic.Int32 {
	var failed atomic.Bool
	t.Helper()
	var requests atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		var body struct {
			Input    []string       `json:"input"`
			Docs     []string       `json:"documents"`
			Messages []ModelMessage `json:"messages"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil {
			t.Error("invalid JSON")
			return
		}
		if strings.Contains(string(mustJSON(body)), "正式人设") {
			t.Error("personal data in lab")
		}
		usage := map[string]int{"prompt_tokens": 8, "completion_tokens": 2, "total_tokens": 10}
		switch {
		case len(body.Input) == 1:
			writeJSON(w, 200, map[string]any{"usage": usage, "data": []map[string]any{{"index": 0, "embedding": []float32{1, 0}}}})
		case len(body.Docs) > 0:
			results := []map[string]any{}
			for i := range body.Docs {
				results = append(results, map[string]any{"index": i, "relevance_score": .8})
			}
			writeJSON(w, 200, map[string]any{"usage": usage, "results": results})
		case len(body.Messages) >= 2:
			answer := "模拟回答"
			switch body.Messages[0].Content {
			case memoryIntentPrompt:
				answer = `{"action":"remember","confidence":0.95}`
				if !failFirst {
					var input struct {
						Request string `json:"request"`
					}
					if err := json.Unmarshal([]byte(body.Messages[1].Content), &input); err != nil {
						t.Error(err)
					}
					answer = string(mustJSON(MemoryIntent{Action: "remember", Confidence: .95, Information: []turnInformation{{"虚构场景", input.Request}}}))
				}
			case examJudgePrompt:
				var fields map[string]any
				if json.Unmarshal([]byte(body.Messages[1].Content), &fields) != nil || len(fields) != 1 || fields["questions"] == nil {
					t.Error("unexpected judge data")
				}
				var input struct {
					Questions []struct {
						ID string `json:"id"`
					} `json:"questions"`
				}
				if json.Unmarshal([]byte(body.Messages[1].Content), &input) != nil {
					t.Error("judge input")
				}
				var items []examAnswer
				for _, q := range input.Questions {
					items = append(items, examAnswer{ID: q.ID, Answer: "fail", Reason: "回答缺少日期"})
				}
				answer = string(mustJSON(map[string]any{"items": items}))
			case automaticMemoryPrompt:
				if failFirst && (failed.CompareAndSwap(false, true) || strings.Contains(body.Messages[1].Content, `"correction"`)) {
					answer = `{"operations":[{"action":"invalid","content":"unsafe-body"}]}`
					break
				}
				var input struct {
					ID   string `json:"request_message_id"`
					Mode string `json:"mode"`
				}
				json.Unmarshal([]byte(body.Messages[1].Content), &input)
				answer = `{"explicit_intent":false,"operations":[]}`
				if input.Mode == "explicit" {
					answer = string(mustJSON(MemoryExtraction{ExplicitIntent: true, Operations: []MemoryOperation{{Action: "upsert", Kind: "fact", Content: "猫叫枇杷糖", Key: "user.pet", Confidence: .99, Importance: .5, SourceIDs: []string{input.ID}}}}))
				}
			case conversationSummaryPrompt:
				answer = `{"summary":"测试小结"}`
			case rewriteMemoryPrompt:
				answer = `{"cues":["观星","天文台"]}`
			}
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}],\"usage\":{\"prompt_tokens\":12,\"completion_tokens\":5}}\n\ndata: [DONE]\n\n", answer)
		default:
			t.Error("unrecognized request")
			w.WriteHeader(400)
		}
	}))
	t.Cleanup(remote.Close)
	cfg := DefaultSettings()
	cfg.Persona = "正式人设"
	cfg.Profiles[0].BaseURL = remote.URL
	cfg.Profiles[0].Model = "fixture"
	cfg.Profiles[0].APIKeyEnv = ""
	for _, role := range []string{"embedding", "rerank"} {
		p := cfg.Profiles[0]
		p.ID = role
		p.Model = role
		p.Capabilities = []string{role}
		cfg.Profiles = append(cfg.Profiles, p)
	}
	cfg.EmbeddingProfileID = "embedding"
	cfg.RerankProfileID = "rerank"
	if err := s.SaveSettings(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	return &requests
}

func TestExamBatchModels(t *testing.T) {
	if os.Getenv("PARTNER_TEST_EXAM") != "1" {
		t.Skip("run make memory-exam for end-to-end fixture batches")
	}
	s := testStore(t)
	// The local HTTP fixture has no public tariff. Simulate the read-only
	// pricing service separately, including loss of its quote after refresh.
	var unavailable atomic.Bool
	s.pricing = func(_ context.Context, _ *ConfigManager, cfg *Settings) {
		if unavailable.Load() {
			return
		}
		for _, p := range cfg.Profiles {
			cfg.Usage.Prices = append(cfg.Usage.Prices, UsagePrice{ModelID: p.ID, Currency: "CNY", Unit: "requests", UnitPrice: .01})
		}
	}
	c := labClient(t, s)
	in := examInput{Suite: "semantic", Sample: 30, Mode: "full", Limit: 300, Confirm: true}
	c.request("POST", examPath+"/estimate", in, 422)
	n := examFixture(t, s)
	run := func() examFile {
		t.Helper()
		n.Store(0)
		quote := decoded[examEstimate](t, c.request("POST", examPath+"/estimate", in, 200))
		if n.Load() != 0 || quote.Count != 30 || quote.ByRole["chat"] != quote.Count || quote.Cost == nil || quote.Quote == "" {
			t.Fatal(quote)
		}
		in.Quote = quote.Quote
		job := decoded[examTask](t, c.request("POST", examPath, in, 202))
		if v := waitExam(t, c, job.ID); v.Status != "done" {
			t.Fatal(v)
		}
		f := decoded[examFile](t, c.request("GET", examPath+"/"+job.ID, nil, 200))
		if f.Stats == nil || int(n.Load()) != f.Stats.Requests {
			t.Fatal("HTTP count", n.Load(), f.Stats)
		}
		return f
	}
	c.request("POST", examPath, in, 422)
	in.Limit = 2
	c.request("POST", examPath, in, 422)
	if v := run(); v.Summary.Complete || v.Stats.Requests != 2 || v.Stats.Stopped == "" {
		t.Fatal(v.Summary, v.Stats)
	}
	in.Limit = 300
	in.Budget = .01
	if v := run(); v.Summary.Complete || v.Stats.Requests != 1 || v.Stats.Stopped == "" {
		t.Fatal(v.Summary, v.Stats)
	}
	in.Budget = 0
	in.Suite = "core"
	in.Limit = 700
	v := run()
	if !v.Summary.Complete || v.Stats.Stages["extract"] == 0 || v.Stats.Stages["control"] != 0 || v.Stats.Stages["chat"] != v.Summary.Totals.Completed || v.Stats.Stages["intent"] == 0 || v.Stats.Roles["chat"] == nil || v.Stats.Roles["memory"] == nil || v.Sections[0].Cases[0].Results[0].Reply == "" {
		for _, b := range v.Sections[0].Cases {
			if b.Error != "" {
				t.Log(b.ID, b.Error)
			}
		}
		t.Fatal(v.Summary, v.Stats)
	}
	if len(v.Sections[0].Cases[0].Decisions) == 0 || v.Sections[0].Cases[0].Decisions[0].Excerpt == "" || v.Stats.Roles["information"] == nil {
		t.Fatal("缺少信息提取模型用量或逐条处理记录")
	}
	unavailable.Store(true)
	n.Store(0)
	c.request("POST", examPath, in, 422)
	q := decoded[examEstimate](t, c.request("POST", examPath+"/estimate", in, 200))
	if q.Cost != nil {
		t.Fatal("unknown price reported as free")
	}
	in.Quote = q.Quote
	in.Budget = 1
	c.request("POST", examPath, in, 422)
	if n.Load() != 0 {
		t.Fatal("sent without confirmed prices")
	}
}

func TestExamDegradedRetrievalDoesNotSetBaseline(t *testing.T) {
	for _, stage := range []string{"embedding", "rerank", "rewrite", "no_index"} {
		trace := &retrievalTrace{Embedding: "ok", Rerank: "ok"}
		switch stage {
		case "embedding":
			trace.Embedding = "unavailable"
		case "rerank":
			trace.Rerank = "unavailable"
		case "rewrite":
			trace.Rewrite = "unavailable"
		case "no_index":
			trace.Embedding = "no_index"
		}
		f := examFile{Stats: &examStats{}, Sections: []benchmarkReport{{Totals: benchTotals{Planned: 1}, Cases: []benchCaseReport{{Results: []benchResult{{Status: "pass", Trace: trace}}}}}}}
		f.summarize()
		if !f.Summary.Complete || !f.Summary.Degraded {
			t.Fatal("degraded flag", stage)
		}
		clean := examFile{Summary: examSummary{Complete: true}}
		f.compare(&clean)
		clean.compare(&f)
		if clean.Comparison != nil || f.Comparison != nil {
			t.Fatal("degraded baseline", stage)
		}
	}
}

// 费用预估按预期写入计数。检索复用同一个查询向量，只有问题改写需要二次编码。
func TestExamRecallEnhancementEstimate(t *testing.T) {
	ctx := context.Background()
	db := testStore(t)
	calls := examFixture(t, db)
	s := &Server{Store: db}
	cfg, err := db.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	estimate := func(scene, facet, rewrite bool) examEstimate {
		t.Helper()
		cfg.Memory.EnhancedVectors = false
		cfg.Memory.ExtraVectors, cfg.Memory.SemanticFacets, cfg.Memory.QueryRewrite = scene, facet, rewrite
		if err := db.SaveSettings(ctx, cfg); err != nil {
			t.Fatal(err)
		}
		run, err := s.prepareExam(ctx, examInput{Mode: "full", Suite: "core", Sample: 30}, true)
		if err != nil {
			t.Fatal(err)
		}
		return run.estimate
	}
	base := estimate(false, false, false)
	scene := estimate(true, false, false)
	facet := estimate(false, true, false)
	both := estimate(true, true, false)
	extra := scene.ByRole["embedding"] - base.ByRole["embedding"]
	if extra <= 0 || facet.ByRole["embedding"] != base.ByRole["embedding"]+extra || both.ByRole["embedding"] != base.ByRole["embedding"]+extra || both.ByRole["memory"] != base.ByRole["memory"] {
		t.Fatal(base.ByRole, scene.ByRole, facet.ByRole, both.ByRole)
	}
	rewrite := estimate(false, false, true)
	if rewrite.ByRole["information"] != base.ByRole["information"]+base.Count || rewrite.ByRole["memory"] != base.ByRole["memory"]+base.Count || rewrite.ByRole["embedding"] != base.ByRole["embedding"]+(maxRecallTargets-1)*base.Count {
		t.Fatal(rewrite.ByRole)
	}
	cfg.EmbeddingProfileID = ""
	cfg.Bindings = map[string]ModelBinding{"embedding": {Mode: "off"}}
	textOnly := estimate(false, false, true)
	if textOnly.ByRole["memory"] != rewrite.ByRole["memory"] || textOnly.ByRole["embedding"] != 0 || calls.Load() != 0 {
		t.Fatal(textOnly.ByRole, calls.Load())
	}
}
