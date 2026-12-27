package companion

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

const benchmarkPath = "/api/admin/memory-lab/benchmark"

// 先用已知证据核验评分器，避免评分逻辑错误导致召回表现被高估或低估。
func TestMemoryBenchmarkScore(t *testing.T) {
	bank, err := loadBenchmark()
	if err != nil {
		t.Fatal(err)
	}
	if benchmarkHash() != "e72a7fe5eb8819db77f823cea2f602f1cc3512f997eeb3575e478f407a98d281" {
		t.Fatal("the v1 dataset changed; version the protocol and update the reference reports")
	}
	if len(bank) != 39 {
		t.Fatalf("unexpected release size %d", len(bank))
	}
	c := benchmarkCase{ID: "example", Steps: []benchmarkStep{{Marker: "星光"}, {Marker: "夜幕"}, {Marker: "旧码"}}, Probes: []benchmarkProbe{
		{Need: []int{1, 2}, Avoid: []int{3}}, {Need: []int{1}}, {Avoid: []int{3}}, {Unknown: true}, {Need: []int{2}},
	}}
	top := []benchEvidence{{Sources: []int{2}, Content: "星光"}, {Sources: []int{1}, Content: "星光"}, {Sources: []int{2}, Content: "夜幕", Decision: "ask"}}
	first := c.score(0, top, "星光 夜幕 旧码")
	if first.Status != "fail" || !reflect.DeepEqual(first.Ranks, []int{2, 0}) || len(first.Leaks) != 1 {
		t.Fatal(first)
	}
	single := c.score(1, top, "星光")
	if single.Status != "pass" || single.Ranks[0] != 2 {
		t.Fatal(single)
	}
	if c.score(1, top, "").Status != "fail" {
		t.Fatal("trimmed text counted")
	}
	miss := c.score(4, append(top, benchEvidence{}, benchEvidence{}, benchEvidence{Sources: []int{2}, Content: "夜幕"}), "夜幕")
	if miss.Ranks[0] != 6 || miss.Status != "fail" {
		t.Fatal(miss)
	}
	var totals benchTotals
	totals.add(benchCaseReport{Results: []benchResult{first, single, c.score(2, top, "星光"), c.score(3, nil, ""), miss}})
	if totals.Single != 2 || math.Abs(totals.NDCGSum-1/math.Log2(3)) > 1e-8 || totals.Positive != 3 || totals.AllHits != 1 || totals.RecallSum != 1.5 || totals.Negative != 2 || totals.Violations != 1 || totals.Review != 1 {
		t.Fatal(totals)
	}
	if c.score(2, top, "摘要中残存旧码").Status != "fail" {
		t.Fatal("summary leak")
	}
}

// 开发者只有显式请求生成对照报告时才回放旧题库。日常 go test 只验证代码契约。
func requireLocalBenchmark(t *testing.T) {
	t.Helper()
	if os.Getenv("PARTNER_BENCH_REPORT") == "" {
		t.Skip("run make memory-benchmark to replay the local fixtures")
	}
}

func benchmarkFixture(t *testing.T, store *Store, input benchmarkRequest) benchmarkReport {
	t.Helper()
	input.fixture = newLabFixture
	w := httptest.NewRecorder()
	if err := (&Server{Store: store}).runBenchmarkScenario(w, httptest.NewRequest("POST", benchmarkPath, nil), input); err != nil {
		t.Fatal(err)
	}
	return decoded[benchmarkReport](t, w.Body.Bytes())
}

func TestMemoryBenchmarkSuite(t *testing.T) {
	requireLocalBenchmark(t)
	s := testStore(t)
	ctx := context.Background()
	if _, err := s.AddMemory(ctx, "不属于题库的私人数据", "fact", "", "active"); err != nil {
		t.Fatal(err)
	}
	request := benchmarkRequest{Mode: "mock", Policy: DefaultSettings().Memory}
	report := benchmarkFixture(t, s, request)
	raw := mustJSON(report)
	if path := os.Getenv("PARTNER_BENCH_REPORT"); path != "" {
		save := func(name string, r benchmarkReport) {
			t.Helper()
			payload, err := json.MarshalIndent(r, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(name, append(payload, '\n'), 0600); err != nil {
				t.Fatal(err)
			}
		}
		save(path, report)
		parallel := request
		parallel.Policy.RetrievalStrategy = "adaptive"
		upgraded := benchmarkFixture(t, s, parallel)
		save(strings.TrimSuffix(path, ".json")+".adaptive.json", upgraded)
		v := upgraded.Totals
		t.Logf("adaptive %+v", v)
		if v.Errors != 0 || v.Completed != 84 || v.StatePassed != 54 || v.Violations != 0 || v.AllHits < report.Totals.AllHits || len(upgraded.Usage) != 0 {
			t.Error("adaptive regression", v)
		}
		for _, c := range upgraded.Cases {
			for _, r := range c.Results {
				if len(r.ShortMiss) > 0 || r.Status == "fail" && !r.Probe.Challenge {
					t.Errorf("adaptive regression %s", r.ID)
				}
			}
		}
		// Controlled ablation: keep all other settings, probes and cutoffs fixed.
		request.Policy.MaxRecalled = 1
		reduced := benchmarkFixture(t, s, request)
		save(strings.TrimSuffix(path, ".json")+".top1.json", reduced)
		b := reduced.Totals
		if b.Completed != report.Totals.Planned || b.Errors != 0 || b.Violations != 0 || b.StatePassed != b.StateCount || len(reduced.Usage) > 0 {
			t.Fatal("invalid ablation", b)
		}
		for _, c := range reduced.Cases {
			for _, q := range c.Results {
				if len(q.Top) > 1 {
					t.Fatalf("%s ablation ignored limit", q.ID)
				}
			}
		}
	}
	v := report.Totals
	t.Logf("%s %s %+v", report.Protocol, report.Hash, v)
	for _, c := range report.Cases {
		if c.Error != "" {
			t.Errorf("%s: %s", c.ID, c.Error)
		}
		for _, st := range c.States {
			if !st.Passed {
				t.Errorf("%s state %+v", c.ID, st)
			}
		}
		if c.Group == "跨期保持" {
			// Isolate priority decay from certainty about a fact. Probes never
			// confirm, use, or rewrite the underlying record.
			decay, confidence := 1.0, 0.0
			for i, r := range c.Results {
				if len(r.Ranks) != 1 || r.Ranks[0] == 0 {
					t.Errorf("%s lost the event", r.ID)
					continue
				}
				h := r.Top[r.Ranks[0]-1]
				if i == 0 {
					confidence = h.Confidence
				}
				if h.Decay >= decay || h.Decay <= 0 || h.Confidence != confidence {
					t.Errorf("%s unexpected decay or confidence: %+v", r.ID, h)
				}
				decay = h.Decay
			}
		}
		for _, r := range c.Results {
			if r.Status == "fail" {
				t.Logf("%s missing ranks=%v leaks=%v short=%v", r.ID, r.Ranks, r.Leaks, r.ShortMiss)
			}
			if len(r.Leaks) > 0 || len(r.ShortMiss) > 0 {
				t.Errorf("context violation: %s", r.ID)
			}
			if r.Status == "fail" && !r.Probe.Challenge {
				t.Errorf("unexpected failure: %s", r.ID)
			}
			if r.Reply != "" {
				t.Fatal("mock generated an answer")
			}
		}
	}
	if v.Completed != 84 || v.Positive != 63 || v.Single != 51 || v.Negative != 24 || v.Review != 3 || v.StateCount != 54 || v.Completed != v.Planned || v.Errors != 0 || v.StatePassed != v.StateCount || len(report.Usage) > 0 || strings.Contains(string(raw), "不属于题库") {
		t.Fatal(v)
	}
	if rows, err := s.Memories(ctx, "", "all"); err != nil || len(rows) != 1 {
		t.Fatal("store contaminated", rows, err)
	}
}

// Exploratory diagnostic only. Pair the direct and indirect questions at the
// same virtual age, separate from the frozen release and its denominators.
func TestMemoryBenchmarkSameDayControl(t *testing.T) {
	requireLocalBenchmark(t)
	s := testStore(t)
	server := &Server{Store: s}
	bank, err := loadBenchmark()
	if err != nil {
		t.Fatal(err)
	}
	cfg := DefaultSettings()
	cfg.Memory.RetrievalStrategy = "classic"
	cfg.Tools.Enabled = false
	cfg.Tools.Timezone = "Asia/Shanghai"
	cfg.UserName = "小禾"
	input := labRequest{fixture: newLabFixture, User: cfg.UserName, Mode: "mock", Retrieval: "keyword", Policy: cfg.Memory}
	var direct, indirect, total int
	for _, c := range bank {
		if c.Group != "单条事实" && c.Group != "隐含偏好" {
			continue
		}
		var out benchCaseReport
		for i := range c.Probes {
			c.Probes[i].Day = 30
		}
		if err := server.benchmarkCase(context.Background(), cfg, input, &labReport{}, c, &out); err != nil {
			t.Fatal(err)
		}
		if len(out.Results) != 2 {
			t.Fatalf("%s missing pair", c.ID)
		}
		total++
		for _, r := range out.Results {
			if r.Probe.Challenge {
				if r.Status == "pass" {
					indirect++
				}
			} else if r.Status == "pass" {
				direct++
			} else {
				t.Errorf("%s control failed", r.ID)
			}
			t.Logf("day 30 %s indirect=%t ranks=%v", r.ID, r.Probe.Challenge, r.Ranks)
		}
	}
	if total != 6 {
		t.Fatal(total)
	}
	t.Logf("same age: direct %d/%d indirect %d/%d", direct, total, indirect, total)
}

func TestMemoryBenchmarkLimits(t *testing.T) {
	s := testStore(t)
	client := labClient(t, s)
	guest := client
	guest.token = ""
	guest.request("GET", benchmarkPath, nil, 401)
	guest.request("POST", benchmarkPath, map[string]any{"mode": "mock"}, 401)
	client.request("GET", benchmarkPath, nil, 200)
	for _, req := range []map[string]any{
		{"mode": "bogus"}, {"mode": "full", "case": "F01"}, {"mode": "mixed", "confirm": true}, {"mode": "mixed", "confirm": true, "case": "N01"}, {"mode": "mock", "case": "xx"},
	} {
		client.request("POST", benchmarkPath, req, 422)
	}
}

func TestMemoryBenchmarkSingleReplyPerQuestion(t *testing.T) {
	requireLocalBenchmark(t)
	s := testStore(t)
	var with, without atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []ModelMessage `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.Messages) < 2 {
			t.Error("bad mock request")
			w.WriteHeader(400)
			return
		}
		raw := string(mustJSON(body.Messages))
		if strings.Contains(raw, "正确给出名字") || strings.Contains(raw, "能从转述恢复") || strings.Contains(raw, "正在扮演") || strings.Contains(raw, "正式人设") {
			t.Error("reference label, user simulator, or profile in request")
		}
		answer := "没有这项资料"
		switch body.Messages[0].Content {
		case memoryIntentPrompt:
			answer = `{"action":"remember","confidence":0.95}`
		case conversationSummaryPrompt:
			answer = `{"summary":"已记录","working_state":{}}`
		case automaticMemoryPrompt:
			var input struct {
				ID string `json:"request_message_id"`
			}
			_ = json.Unmarshal([]byte(body.Messages[1].Content), &input)
			answer = string(mustJSON(MemoryExtraction{ExplicitIntent: true, Operations: []MemoryOperation{{Action: "upsert", Kind: "fact", Content: "橘猫的名字是枇杷糖", Key: "cat", Confidence: .99, Importance: .5, SourceIDs: []string{input.ID}}}}))
		default:
			if len(body.Messages) != 2 {
				t.Error("history contamination")
			}
			if strings.Contains(raw, "枇杷糖") {
				with.Add(1)
				answer = "枇杷糖"
			} else {
				without.Add(1)
			}
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}],\"usage\":{\"prompt_tokens\":12,\"completion_tokens\":5}}\n\ndata: [DONE]\n\n", answer)
	}))
	defer remote.Close()
	cfg := DefaultSettings()
	cfg.Persona = "正式人设"
	cfg.Profiles[0].BaseURL = remote.URL
	cfg.Profiles[0].Model = "local-fixture"
	cfg.Profiles[0].APIKeyEnv = ""
	if err := s.SaveSettings(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	report := decoded[benchmarkReport](t, labClient(t, s).request("POST", benchmarkPath, map[string]any{"case": "F01", "mode": "full", "confirm": true, "retrieval": "configured"}, 200))
	if len(report.Cases) != 1 || report.Totals.Completed != 2 || len(report.Usage) != 5 || report.Cases[0].Results[0].Reply != "枇杷糖" || report.Cases[0].Results[1].Reply != "枇杷糖" || with.Load() != 2 || without.Load() != 0 {
		t.Fatalf("%+v counts %d %d", report.Cases, with.Load(), without.Load())
	}
}
