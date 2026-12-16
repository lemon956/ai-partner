package companion

import (
	"reflect"
	"testing"
)

func TestMemoryBenchmarkPaperCatalog(t *testing.T) {
	b, err := loadBenchmarkCatalog()
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Suites) != 5 || len(b.Cases) != 39 || len(b.Supplement) != 6 {
		t.Fatal("unexpected catalog size")
	}
	expected := map[string]struct {
		cases, questions, manual int
		hash                     string
	}{
		"longmemeval": {15, 24, 3, "1bea1379c6f9a2ea7a7d48bb208fc4087f6882afb78501a03e4f2b35534d9440"},
		"locomo":      {9, 18, 0, "8fba5c98b87dc810f670de7a6d1bd50e31b3c9662dad59965f75fe1a746b72ca"},
		"locomo-plus": {6, 12, 0, "5f5870d3aec9b792d4d767c477cc9b5fe2da0fd2c48b0d7ca63d8015e2d8dd33"},
		"memora":      {6, 15, 0, "7859bf0f22d0c9932fa6aa46d615134d59dbaf8de7228063f49249d12b0b9fb8"},
		"regression":  {39, 84, 3, benchmarkHash()},
	}
	used := map[string]bool{}
	for _, s := range b.Suites {
		want, ok := expected[s.ID]
		if !ok {
			t.Fatalf("unexpected or duplicate suite %q", s.ID)
		}
		delete(expected, s.ID)
		questions, manual := 0, 0
		for i, c := range s.cases {
			if c.ID != s.CaseIDs[i] {
				t.Fatal("preview and run differ")
			}
			used[c.ID] = true
			for j := range c.Probes {
				questions++
				if c.score(j, nil, "").Status == "review" {
					manual++
				}
			}
		}
		if s.ID != "regression" && (s.Paper == "" || s.Venue == "" || s.URL == "") {
			t.Error("missing source", s.ID)
		}
		if len(s.CaseIDs) != want.cases || questions != want.questions || manual != want.manual || want.hash != s.Hash {
			t.Errorf("%s: %d histories %d questions %d review %s", s.ID, len(s.CaseIDs), questions, manual, s.Hash)
		}
	}
	legacy, err := b.suite("")
	if err != nil || !reflect.DeepEqual(legacy.cases, b.Cases) || legacy.Protocol != benchmarkProtocol || legacy.Hash != benchmarkHash() || len(used) != 45 {
		t.Fatal("coverage or legacy compatibility lost")
	}
}

func TestMemoryBenchmarkPaperRuns(t *testing.T) {
	client := labClient(t, testStore(t))
	bank := decoded[benchmarkCatalog](t, client.request("GET", benchmarkPath, nil, 200))
	if len(bank.Suites) != 5 || len(bank.Supplement) != 6 {
		t.Fatal("missing paper sets")
	}
	for _, s := range bank.Suites {
		if s.ID == "regression" {
			continue
		}
		input := map[string]any{"mode": "mock", "suite": s.ID, "policy": map[string]string{"retrieval_strategy": "adaptive"}}
		out := decoded[benchmarkReport](t, client.request("POST", benchmarkPath, input, 200))
		t.Logf("%s %+v", s.ID, out.Totals)
		if out.Suite != s.ID || out.Protocol != s.Protocol || out.Hash != s.Hash || len(out.Cases) != len(s.CaseIDs) || out.Totals.Errors != 0 || out.Totals.Planned != out.Totals.Completed || out.Totals.Completed != out.Totals.Passed+out.Totals.Failed+out.Totals.Review || len(out.Usage) > 0 || out.Totals.StatePassed != out.Totals.StateCount {
			t.Fatalf("incomplete offline run %s", s.ID)
		}
		for i, c := range out.Cases {
			if c.ID != s.CaseIDs[i] {
				t.Fatal("wrong case", c.ID)
			}
			for _, r := range c.Results {
				if r.Status == "fail" {
					t.Logf("miss %s %v", r.ID, r.Ranks)
				}
			}
		}
	}
	single := decoded[benchmarkReport](t, client.request("POST", benchmarkPath, map[string]any{"suite": "locomo-plus", "case": "H02", "mode": "mock"}, 200))
	if single.Case != "H02" || len(single.Cases) != 1 || single.Cases[0].ID != "H02" || single.Totals.Planned != 2 {
		t.Fatal("invalid case selection")
	}
	for _, req := range []map[string]any{
		{"mode": "mock", "suite": "unknown"}, {"mode": "mock", "suite": "longmemeval", "case": "H01"}, {"mode": "mock", "case": "H01"},
		{"mode": "mixed", "suite": "locomo", "confirm": true}, {"mode": "full", "suite": "locomo-plus", "case": "H01"},
	} {
		client.request("POST", benchmarkPath, req, 422)
	}
}
