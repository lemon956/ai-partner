package companion

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

// Labels never enter labStep or a model request. Indexes are 1-based user turns
// in one independent history, not row numbers in a database snapshot.
//
//go:embed memory_benchmark_zh_v1.json
var benchmarkData []byte

const benchmarkProtocol = "partner-zh-v1"
const benchmarkK = 5

type benchmarkStep struct {
	labStep
	Marker string `json:"marker,omitempty"`
	State  string `json:"state,omitempty"`
}
type benchmarkProbe struct {
	number    int
	Day       int    `json:"day"`
	Text      string `json:"text"`
	Bot       string `json:"bot,omitempty"`
	Same      bool   `json:"same,omitempty"`
	Need      []int  `json:"need,omitempty"`
	Avoid     []int  `json:"avoid,omitempty"`
	Short     []int  `json:"short,omitempty"`
	Unknown   bool   `json:"unknown,omitempty"`
	Challenge bool   `json:"challenge,omitempty"`
	Noise     int    `json:"noise,omitempty"`
	Rubric    string `json:"rubric"`
}
type benchmarkCase struct {
	ID     string           `json:"id"`
	Group  string           `json:"group"`
	Title  string           `json:"title"`
	Steps  []benchmarkStep  `json:"steps"`
	Probes []benchmarkProbe `json:"probes"`
}

func benchmarkHash() string { return fmt.Sprintf("%x", sha256.Sum256(benchmarkData)) }

func loadBenchmark() ([]benchmarkCase, error) {
	return decodeBenchmark(benchmarkData)
}

// 解析题目时校验场景、探针和预期证据，避免格式错误被误统计为召回失败。
func decodeBenchmark(data []byte) ([]benchmarkCase, error) {
	var cases []benchmarkCase
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cases); err != nil {
		return nil, err
	}
	ids := map[string]bool{}
	for _, c := range cases {
		if c.ID == "" || ids[c.ID] || c.Group == "" || len(c.Steps) == 0 || len(c.Probes) == 0 {
			return nil, fmt.Errorf("invalid case %q", c.ID)
		}
		ids[c.ID] = true
		tokens := map[string]bool{}
		last := 0
		for _, s := range c.Steps {
			if s.Day < last || s.Text == "" {
				return nil, fmt.Errorf("%s: invalid history", c.ID)
			}
			last = s.Day
			if s.State == "" && s.Marker == "" {
				continue
			}
			switch s.State {
			case "active", "obsolete", "forgotten", "quiet", "skip":
			default:
				return nil, fmt.Errorf("%s: missing state", c.ID)
			}
			if s.Marker == "" || tokens[s.Marker] || !strings.Contains(s.Text, s.Marker) || (s.State != "skip" && !strings.Contains(s.Value, s.Marker)) {
				return nil, fmt.Errorf("%s: ambiguous marker", c.ID)
			}
			tokens[s.Marker] = true
		}
		for i, p := range c.Probes {
			if p.Day < last || p.Text == "" || p.Rubric == "" || p.Noise < 0 || p.Noise > 10000 || p.Same && i != len(c.Probes)-1 || p.Unknown && len(p.Need) > 0 || (!p.Unknown && len(p.Need)+len(p.Avoid)+len(p.Short) == 0) {
				return nil, fmt.Errorf("%s: invalid probe %d", c.ID, i)
			}
			last = p.Day
			for token := range tokens {
				if strings.Contains(p.Text, token) {
					return nil, fmt.Errorf("%s: answer in question", c.ID)
				}
			}
			used := map[int]bool{}
			for _, refs := range [][]int{p.Need, p.Avoid, p.Short} {
				for _, n := range refs {
					if n < 1 || n > len(c.Steps) || c.Steps[n-1].Marker == "" || used[n] {
						return nil, fmt.Errorf("%s: invalid evidence %d", c.ID, n)
					}
					used[n] = true
				}
			}
		}
	}
	return cases, nil
}

type benchEvidence struct {
	// The retrieved memory must have a traceable source and carry the expected
	// fact. A different memory containing a coincidental word gets no credit.
	Sources    []int   `json:"sources"`
	Content    string  `json:"content,omitempty"`
	Decision   string  `json:"decision"`
	Scope      string  `json:"scope"`
	Decay      float64 `json:"decay"`
	Confidence float64 `json:"confidence"`
}
type benchResult struct {
	Variants  map[string]examVariant `json:"variants,omitempty"`
	Trace     *retrievalTrace        `json:"trace,omitempty"`
	ID        string                 `json:"id"`
	Probe     benchmarkProbe         `json:"probe"`
	Top       []benchEvidence        `json:"top"`
	Ranks     []int                  `json:"ranks,omitempty"`
	Leaks     []int                  `json:"leaks,omitempty"`
	ShortMiss []int                  `json:"short_miss,omitempty"`
	Status    string                 `json:"status"`
	Reply     string                 `json:"reply,omitempty"`
	Control   string                 `json:"control,omitempty"`
}
type benchState struct {
	Turn     int      `json:"turn"`
	Expected string   `json:"expected"`
	Observed []string `json:"observed"`
	Passed   bool     `json:"passed"`
}
type benchCaseReport struct {
	ID      string          `json:"id"`
	Group   string          `json:"group"`
	Title   string          `json:"title"`
	Steps   []benchmarkStep `json:"steps"`
	States  []benchState    `json:"states"`
	Results []benchResult   `json:"results"`
	Error   string          `json:"error,omitempty"`
}

// 对照期望证据与实际结果计算单题表现，汇总时仍可定位漏召回和错误命中的具体题目。
func (c benchmarkCase) score(i int, top []benchEvidence, contextText string) benchResult {
	p := c.Probes[i]
	number := p.number
	if number == 0 {
		number = i + 1
	}
	r := benchResult{ID: fmt.Sprintf("%s-%02d", c.ID, number), Probe: p, Top: top, Status: "pass"}
	if len(p.Need)+len(p.Avoid)+len(p.Short) == 0 {
		r.Status = "review"
	}
	for _, src := range p.Need {
		rank := 0
		marker := c.Steps[src-1].Marker
		for j, hit := range top {
			if hit.Decision == "ask" || hit.Decision == "ignore" || !strings.Contains(hit.Content, marker) || !strings.Contains(contextText, marker) {
				continue
			}
			for _, n := range hit.Sources {
				if n == src {
					rank = j + 1
					break
				}
			}
			if rank > 0 {
				break
			}
		}
		r.Ranks = append(r.Ranks, rank)
		if rank == 0 || rank > benchmarkK {
			r.Status = "fail"
		}
	}
	for _, n := range p.Avoid {
		if strings.Contains(contextText, c.Steps[n-1].Marker) {
			r.Leaks = append(r.Leaks, n)
			r.Status = "fail"
		}
	}
	for _, n := range p.Short {
		if !strings.Contains(contextText, c.Steps[n-1].Marker) {
			r.ShortMiss = append(r.ShortMiss, n)
			r.Status = "fail"
		}
	}
	return r
}

// A query is one observation even if it requires multiple facts. The nDCG
// denominator is one only for a single gold fact; report it on that subset.
type benchTotals struct {
	Planned     int     `json:"planned"`
	Completed   int     `json:"completed"`
	Passed      int     `json:"passed"`
	Failed      int     `json:"failed"`
	Review      int     `json:"review"`
	Errors      int     `json:"errors"`
	StateCount  int     `json:"state_count"`
	StatePassed int     `json:"state_passed"`
	Visible     int     `json:"visible_at_5"`
	Relevant    int     `json:"relevant_at_5"`
	Positive    int     `json:"positive"`
	AllHits     int     `json:"all_hits"`
	RecallSum   float64 `json:"recall_sum"`
	Single      int     `json:"single"`
	NDCGSum     float64 `json:"ndcg_sum"`
	Negative    int     `json:"negative"`
	Violations  int     `json:"violations"`
}

// 按统计项累计分子和分母，保留不同题目实际参与评测的数量。
func (t *benchTotals) add(c benchCaseReport) {
	if c.Error != "" {
		t.Errors++
	}
	for _, s := range c.States {
		t.StateCount++
		if s.Passed {
			t.StatePassed++
		}
	}
	for _, r := range c.Results {
		t.Completed++
		switch r.Status {
		case "pass":
			t.Passed++
		case "fail":
			t.Failed++
		case "review":
			t.Review++
		}
		if len(r.Probe.Avoid) > 0 {
			t.Negative++
			if len(r.Leaks) > 0 {
				t.Violations++
			}
		}
		if len(r.Ranks) == 0 {
			continue
		}
		t.Positive++
		positions := map[int]bool{}
		for _, rank := range r.Ranks {
			if rank > 0 && rank <= benchmarkK {
				positions[rank] = true
			}
		}
		for i, h := range r.Top[:min(benchmarkK, len(r.Top))] {
			if h.Content == "" || h.Decision == "ask" || h.Decision == "ignore" {
				continue
			}
			t.Visible++
			if positions[i+1] {
				t.Relevant++
			}
		}
		hits := 0
		for _, rank := range r.Ranks {
			if rank > 0 && rank <= benchmarkK {
				hits++
			}
		}
		if hits == len(r.Ranks) {
			t.AllHits++
		}
		t.RecallSum += float64(hits) / float64(len(r.Ranks))
		if len(r.Ranks) == 1 {
			t.Single++
			if hits > 0 {
				t.NDCGSum += 1 / math.Log2(1+float64(r.Ranks[0]))
			}
		}
	}
}
