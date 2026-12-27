package companion

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
)

// 同一句中三个独立事实，第一次遗漏一个、写坏一个。第二次只能补漏，不能改写已通过的决定。
func TestFactDecisionCoverage(t *testing.T) {
	cfg := DefaultSettings()
	messages := []EvidenceMessage{{ID: "m", Role: "user", Content: "周末排练，东门集合，小林带队", Information: []turnInformation{{"时间", "周末排练"}, {"地点", "东门集合"}, {"联系人", "小林带队"}}}}
	count := 0
	worker := MemoryWorker{Provider: providerFunc(func(ctx context.Context, p Profile, m []ModelMessage, send func(string) error) error {
		count++
		if m[0].Content != automaticMemoryPrompt {
			t.Fatal("unexpected re-extraction")
		}
		if count == 1 {
			return send(`{"operations":[{"action":"upsert","fact_ids":["I1"],"source_message_ids":["m"],"key":"when","kind":"event","content":"周末排练","confidence":1},{"action":"upsert","fact_ids":["I2"],"confidence":"bad"}]}`)
		}
		if !strings.Contains(m[1].Content, `"retry_fact_ids":["I2","I3"]`) || !strings.Contains(string(mustJSON(p.memorySchema)), `"enum":["I2","I3"]`) {
			t.Fatal(m[1].Content)
		}
		return send(`{"operations":[{"action":"upsert","fact_ids":["I2"],"source_message_ids":["m"],"key":"site","kind":"event","content":"东门集合","confidence":1},{"action":"upsert","fact_ids":["I3"],"source_message_ids":["other"],"key":"lead","kind":"event","content":"小林带队","confidence":1}]}`)
	})}
	out, _, err := worker.extract(context.Background(), cfg, Job{Kind: "periodic"}, messages, nil, map[string]any{"messages": messages})
	if err != nil || count != 2 || len(out.Operations) != 2 || out.facts[0].Attempts != 1 || out.facts[1].Attempts != 2 || out.facts[2].Status != "invalid" {
		t.Fatal(out, err, count)
	}
	if strings.Contains(string(mustJSON(out.facts)), "小林") {
		t.Fatal("trace included content")
	}
}

func TestFactCompensationFailureKeepsValidDecisions(t *testing.T) {
	messages := []EvidenceMessage{{ID: "m", Role: "user", Content: "午后去北站", Information: []turnInformation{{"时间", "午后"}, {"地点", "北站"}}}}
	for _, private := range []bool{false, true} {
		calls := 0
		worker := MemoryWorker{Provider: providerFunc(func(ctx context.Context, p Profile, m []ModelMessage, send func(string) error) error {
			calls++
			if calls == 2 {
				return errors.New("request failed")
			}
			op := operation(Message{ID: "m"}, "time", "午后去车站")
			op.FactIDs = []string{"I1"}
			op.Sensitive = private
			return send(string(mustJSON(MemoryExtraction{Operations: []MemoryOperation{op}})))
		})}
		out, _, err := worker.extract(context.Background(), DefaultSettings(), Job{Kind: "periodic"}, messages, nil, map[string]any{"messages": messages})
		if err != nil || calls != 2 || len(out.Operations) == 0 != private || out.facts[1].Status != "retry_failed" {
			t.Fatal(private, err, out)
		}
	}
}

func TestFactDeferredOneBatchAndSQLIsolation(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	cfg := DefaultSettings()
	cfg.Memory.ExtractionInterval = 1
	cfg.Memory.SummaryEnabled = false
	c, err := s.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// 用真实约束错误验证 SAVEPOINT，第一条失败后仍然要写入下一条及证据。
	if _, err = s.db.Exec("ALTER TABLE memories ADD CONSTRAINT fixture_reject_site CHECK(semantic_key<>'site')"); err != nil {
		t.Fatal(err)
	}
	var calls int
	for i, text := range []string{"周末排练，东门集合，小林可能带队", "还有件事", "稍后聊"} {
		u, a, err := s.BeginMemoryTurn(ctx, c.ID, text, nil, cfg.Memory)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = s.FinishMemoryTurn(ctx, a.ID, "好", "completed", u.ID, cfg.Memory); err != nil {
			t.Fatal(err)
		}
		var info []turnInformation
		if i == 0 {
			info = []turnInformation{{"地点", "东门集合"}, {"时间", "周末排练"}, {"待定", "小林可能带队"}}
		}
		if err = s.applyMemoryIntent(ctx, *claimV2(t, s), MemoryIntent{Action: "none", Confidence: 1, Information: info}, cfg.Memory); err != nil {
			t.Fatal(err)
		}
		j := claimV2(t, s)
		w := MemoryWorker{Store: s, Provider: providerFunc(func(ctx context.Context, p Profile, m []ModelMessage, send func(string) error) error {
			calls++
			if i == 0 {
				ops := []MemoryOperation{operation(u, "site", "东门集合"), operation(u, "time", "周末排练"), operation(u, "lead", "小林带队")}
				for k, id := range []string{"I1", "I2", "I3"} {
					ops[k].FactIDs = []string{id}
				}
				ops[2].Confidence = .1
				return send(string(mustJSON(MemoryExtraction{Operations: ops})))
			}
			if i == 1 {
				if !strings.Contains(m[1].Content, `"retry":true`) || strings.Contains(m[1].Content, `"quote":"东门集合"`) {
					t.Fatal(m[1].Content)
				}
				return send(`{"decisions":[{"fact_id":"I1","disposition":"defer"}],"operations":[]}`)
			}
			if strings.Contains(m[1].Content, "带队") {
				t.Fatal("expired fact replayed")
			}
			return send(`{"operations":[]}`)
		})}
		if _, err = w.runMemoryJob(ctx, *j, cfg); err != nil {
			t.Fatal(err)
		}
		var data []byte
		if err = s.db.QueryRow("SELECT result FROM jobs WHERE id=$1 AND state='completed'", j.ID).Scan(&data); err != nil {
			t.Fatal(err)
		}
		var result struct {
			Facts []factResult `json:"facts"`
		}
		if err = json.Unmarshal(data, &result); err != nil {
			t.Fatal(err)
		}
		var statuses []string
		for _, v := range result.Facts {
			statuses = append(statuses, v.Status)
		}
		if !slices.Equal(statuses, [][]string{{"write_failed", "applied", "deferred"}, {"expired"}, {}}[i]) || strings.Contains(string(data), "排练") {
			t.Fatal(string(data))
		}
	}
	values, err := s.Memories(ctx, "", "active")
	if err != nil || len(values) != 1 || values[0].Content != "周末排练" || calls != 3 {
		t.Fatal(values, calls, err)
	}
}

func TestInformationFollowsMemoryUnlessAssigned(t *testing.T) {
	s := globalFixture("https://example.invalid")
	s.GlobalRouting.Orders = map[string][]string{"memory": {"second", "binding-model"}}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	p := s.Profile("information")
	if p.route == nil || len(p.route.members) != 2 || p.purpose != "information" || catalogFromSettings(s).Bindings["information"].ModelID != "" {
		t.Fatal("lost inheritance")
	}
	s.GlobalRouting.Orders["information"] = []string{"binding-model"}
	if p = s.Profile("information"); p.route == nil || len(p.route.members) != 1 || len(s.Profile("memory").route.members) != 2 {
		t.Fatal("not independent")
	}
	s.GlobalRouting = nil
	s.Bindings["information"] = ModelBinding{ModelID: "second", Operation: "chat", Invocation: "request_response"}
	if s.Profile("information").ID != "second" || s.Profile("memory").ID != "binding-model" {
		t.Fatal("bad direct binding")
	}
}

func TestBenchmarkPerspectiveRequiresOriginalEvidence(t *testing.T) {
	c := benchmarkCase{Steps: []benchmarkStep{{Marker: "先让我倾诉"}}, Probes: []benchmarkProbe{{Need: []int{1}}}}
	text := "用户希望先让自己倾诉"
	hit := []benchEvidence{{Content: text, Sources: []int{1}}}
	if c.score(0, hit, text).Status != "pass" {
		t.Fatal("perspective change")
	}
	hit[0].Sources = []int{2}
	if c.score(0, hit, text).Status != "fail" || hasBenchmarkMarker("用户不希望先让自己倾诉", "先让我倾诉") || hasBenchmarkMarker("其他人希望先让自己倾诉", "先让我倾诉") {
		t.Fatal("invalid match")
	}
}
