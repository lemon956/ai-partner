package companion

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"sort"
	"time"
)

// Only server-owned questions and model bindings can enter a batch.
type examInput struct {
	Suite   string  `json:"suite"`
	Mode    string  `json:"mode"`
	Sample  int     `json:"sample"`
	Confirm bool    `json:"confirm"`
	Limit   int     `json:"limit"`
	Budget  float64 `json:"budget"`
	Quote   string  `json:"quote"`
}
type examEstimate struct {
	Count    int               `json:"count"`
	Requests int               `json:"requests"`
	Models   map[string]string `json:"models"`
	ByRole   map[string]int    `json:"by_role"`
	Cost     *float64          `json:"cost"`
	Currency string            `json:"currency"`
	Quote    string            `json:"quote"`
}
type examRun struct {
	input     examInput
	request   labRequest
	config    Settings
	plans     []examPlan
	estimate  examEstimate
	signature string
}

func (in labRequest) fixedWrites() bool { return in.Mode == "vector" || in.Mode == "rerank" }

// Sample probes, not independent histories. Keep original question numbers,
// all prior writes and any distractor setup triggered by an earlier probe.
// 按各题集在总量中的占比抽样，用累计配额分摊取整误差，避免小题集全部落在最后。
func sampleExam(plans []examPlan, size int) []examPlan {
	total := 0
	for _, p := range plans {
		total += p.Count
	}
	if size == 0 || size >= total {
		return plans
	}
	result := make([]examPlan, 0, len(plans))
	used, assigned := 0, 0
	for _, p := range plans {
		used += p.Count
		quota := (used*size+total/2)/total - assigned
		assigned += quota
		type entry struct {
			key   string
			index int
		}
		pool := make([]entry, 0, p.Count)
		for _, c := range p.Cases {
			for j := range c.Probes {
				key := sha256.Sum256([]byte(fmt.Sprintf("%s/%s/%d", examProtocol, c.ID, j)))
				pool = append(pool, entry{fmt.Sprintf("%x", key), len(pool)})
			}
		}
		sort.Slice(pool, func(i, j int) bool { return pool[i].key < pool[j].key })
		pick := map[int]bool{}
		for _, e := range pool[:quota] {
			pick[e.index] = true
		}
		var subset []benchmarkCase
		index := 0
		for _, c := range p.Cases {
			var selected []benchmarkProbe
			noise := 0
			for j, q := range c.Probes {
				noise += q.Noise
				if pick[index] {
					q.number = j + 1
					q.Noise = noise
					noise = 0
					selected = append(selected, q)
				}
				index++
			}
			if len(selected) > 0 {
				c.Probes = selected
				subset = append(subset, c)
			}
		}
		p.Cases = subset
		p.Count = quota
		p.Hash = fmt.Sprintf("%x", sha256.Sum256(mustJSON(subset)))
		result = append(result, p)
	}
	return result
}

// 执行前检查评测模式实际依赖的模型和配置，区分固定样例与真实模型调用。
func (s *Server) prepareExam(ctx context.Context, input examInput, preview bool) (*examRun, error) {
	if input.Suite == "" {
		input.Suite = "all"
	}
	if input.Mode == "" {
		input.Mode = "offline"
	}
	if input.Sample != 0 && input.Sample != 30 && input.Sample != 100 && input.Sample != 300 {
		return nil, httpError{422, "请选择 30、100、300 或全部题目"}
	}
	in := labRequest{Mode: input.Mode, User: "小禾", Policy: DefaultSettings().Memory, Retrieval: "rerank"}
	in.Policy.RetrievalStrategy = "adaptive"
	switch input.Mode {
	case "offline":
		in.Mode = "mock"
		in.Retrieval = "keyword"
	case "vector":
		in.Retrieval = "vector"
	case "rerank", "mixed", "full":
	default:
		return nil, httpError{422, "未知评测模式"}
	}
	live := in.Mode != "mock"
	if live && !preview && (!input.Confirm || input.Limit < 1 || input.Limit > 30000 || input.Budget < 0 || !finite(input.Budget)) {
		return nil, httpError{422, "请先预估费用并确认本轮请求上限（1–30000）"}
	}
	b, err := loadBenchmarkCatalog()
	if err != nil {
		return nil, err
	}
	plans, err := examPlans(b)
	if err != nil {
		return nil, err
	}
	run := &examRun{input: input}
	for _, p := range plans {
		if input.Suite == "all" || input.Suite == p.Section.ID {
			run.plans = append(run.plans, p)
		}
	}
	if len(run.plans) == 0 {
		return nil, httpError{422, "没有这套评测题"}
	}
	run.plans = sampleExam(run.plans, input.Sample)
	in.Policy.ExtraVectors = live
	in.Policy.SemanticFacets = live
	in.Policy.QueryRewrite = live && !in.fixedWrites()
	cfg, err := s.labSettings(ctx, in)
	if err != nil {
		return nil, err
	}
	cfg.Tools.Timezone = "Asia/Shanghai"
	run.config = cfg
	run.request = in
	e := examEstimate{ByRole: map[string]int{}, Models: map[string]string{}}
	var steps, writes, replies, indexed int
	for _, p := range run.plans {
		e.Count += p.Count
		for _, c := range p.Cases {
			steps += len(c.Steps)
			for _, v := range c.Steps {
				if v.Value != "" {
					writes++
					indexed++
					if v.Kind == "preference" || v.Kind == "agreement" || v.Kind == "event" || v.Kind == "episode" {
						indexed++
						_, _, _, extra := hintIndex(v.Value, v.Kind, MemoryHints{})
						if extra != "" && (v.Kind == "preference" || v.Kind == "agreement") {
							indexed++
						}
					}
				}
			}
			for _, q := range c.Probes {
				replies++
				if !q.Same {
					replies++
				}
			}
		}
	}
	if live {
		// Planning estimate before cache hits. Extraction, gating, extra facets
		// and rerank eligibility depend on the data returned during the run.
		e.ByRole["embedding"] = e.Count + indexed
		if in.Retrieval == "rerank" {
			e.ByRole["rerank"] = e.Count
		}
		if !in.fixedWrites() {
			e.ByRole["memory"] = steps + writes + e.Count
			e.ByRole["summary"] = (steps + in.Policy.ExtractionInterval - 1) / in.Policy.ExtractionInterval
			e.ByRole["embedding"] += e.Count
		}
		if in.Mode == "full" {
			e.ByRole["chat"] = replies
		}
	}
	priced := true
	cost := 0.0
	identities := map[string]string{}
	for _, role := range []string{"embedding", "rerank", "memory", "summary", "chat"} {
		n, ok := e.ByRole[role]
		if !ok {
			continue
		}
		p := cfg.Profile(role)
		e.Models[role] = p.ID + " · " + p.Model
		identities[role] = fmt.Sprintf("%s/%s/%x", p.ID, p.Model, sha256.Sum256(mustJSON([]any{p, p.connectionHeaders, p.connectionQuery, cfg.Bindings[role]})))
		e.Requests += n
		inputTokens, outputTokens := 1400, 300
		if role == "embedding" {
			inputTokens, outputTokens = 100, 0
		}
		if role == "rerank" {
			inputTokens, outputTokens = 600, 0
			if p.Adapter == "volcengine_ark" || (p.resolvedOperation != nil && p.resolvedOperation.Parameters.Rerank != nil && p.resolvedOperation.Parameters.Rerank.Strategy == "llm_scoring") {
				outputTokens = 128
			}
		}
		if plan := p.route; plan != nil {
			// Reserve the most expensive eligible path, including optional classification.
			// The transport still enforces the administrator's absolute call/fee caps.
			e.Models[role] = fmt.Sprintf("%s v%d · %s", p.Name, plan.version, plan.op.Name)
			identities[role] = s.modelFingerprint(p)
			perAttempt := 0.0
			for _, member := range plan.members {
				price, found := examPrice(cfg.Usage, member.profile.ID)
				if !found || e.Currency != "" && e.Currency != price.Currency {
					priced = false
					continue
				}
				e.Currency = price.Currency
				perAttempt = math.Max(perAttempt, examCharge(price, inputTokens, outputTokens))
			}
			attempts := min(max(1, plan.op.Attempts), len(plan.members)*(1+plan.op.RetrySame))
			if plan.op.Invocation == "async_poll" || plan.op.Invocation == "async_callback" {
				attempts = 1
			}
			e.ByRole[role] = n * attempts
			e.Requests += n * (attempts - 1)
			cost += float64(n*attempts) * perAttempt
			if judge := plan.classifier; judge != nil && len(plan.members) > 1 {
				e.Requests += n
				e.ByRole["router_classifier"] += n
				price, found := examPrice(cfg.Usage, judge.ID)
				if !found || e.Currency != "" && e.Currency != price.Currency {
					priced = false
				} else {
					e.Currency = price.Currency
					cost += float64(n) * examCharge(price, 1400, 96)
				}
			}
			continue
		}
		price, ok := examPrice(cfg.Usage, p.ID)
		if !ok || e.Currency != "" && e.Currency != price.Currency {
			priced = false
			continue
		}
		e.Currency = price.Currency
		cost += float64(n) * examCharge(price, inputTokens, outputTokens)
	}
	if priced {
		e.Cost = &cost
	} else {
		e.Currency = ""
	}
	if !preview && input.Budget > 0 && !priced {
		return nil, httpError{422, "请先为涉及的模型设置同币种的请求或 Token 单价"}
	}
	if live {
		run.signature = fmt.Sprintf("%x", sha256.Sum256(mustJSON([]any{input.Mode, identities, in.Policy})))
		e.Quote = fmt.Sprintf("%x", sha256.Sum256(mustJSON([]any{run.signature, input.Suite, input.Sample, e, cfg.Usage.Prices, examProtocol})))
		if !preview && input.Quote != e.Quote {
			return nil, httpError{422, "请先重新预估，确认当前模型、样本与费用"}
		}
		in.exam = &examMeter{limit: input.Limit, budget: input.Budget, policy: cfg.Usage, cache: map[[32]byte]EmbeddingBatch{}, Stats: examStats{Roles: map[string]*examRole{}, Stages: map[string]int{}}}
		run.request = in
	}
	run.estimate = e
	return run, nil
}

func (s *Server) estimateExam(w http.ResponseWriter, r *http.Request) error {
	var input examInput
	if err := readInput(w, r, &input); err != nil {
		return err
	}
	run, err := s.prepareExam(r.Context(), input, true)
	if err != nil {
		return err
	}
	writeJSON(w, 200, run.estimate)
	return nil
}

type examRole struct {
	elapsed   time.Duration
	Cost      float64 `json:"cost"`
	Currency  string  `json:"currency,omitempty"`
	Estimated int     `json:"estimated"`
	Unknown   int     `json:"unknown"`
	Calls     int     `json:"calls"`
	Failed    int     `json:"failed"`
	Duration  int64   `json:"duration_ms"`
	Tokens    int64   `json:"tokens"`
	Missing   int     `json:"missing_usage"`
}
type examStats struct {
	Stages    map[string]int       `json:"stages"`
	Roles     map[string]*examRole `json:"roles"`
	Requests  int                  `json:"requests"`
	CacheHits int                  `json:"cache_hits"`
	Cost      float64              `json:"cost"`
	Unknown   int                  `json:"unknown"`
	Estimated int                  `json:"estimated"`
	Stopped   string               `json:"stopped,omitempty"`
}
type examMeter struct {
	limit  int
	budget float64
	policy UsagePolicy
	cache  map[[32]byte]EmbeddingBatch
	bytes  int
	Stats  examStats
}

func examPrice(policy UsagePolicy, id string) (UsagePrice, bool) {
	for _, p := range policy.Prices {
		if p.ModelID == id && (p.Unit == "" || p.Unit == "requests") {
			return p, true
		}
	}
	return UsagePrice{}, false
}
func examCharge(p UsagePrice, input, output int) float64 {
	if p.Unit == "requests" {
		return p.UnitPrice
	}
	return (float64(input)*max(p.Input, p.Cached) + float64(output)*p.Output) / 1e6
}

type examCallKey struct{}
type examStageKey struct{}

func examStage(ctx context.Context, stage string) context.Context {
	return context.WithValue(ctx, examStageKey{}, stage)
}

type examCall struct {
	profile  Profile
	estimate float64
	known    bool
	counted  bool
	started  time.Time
}

func withExamCall(ctx context.Context, p Profile) context.Context {
	return context.WithValue(ctx, examCallKey{}, &examCall{profile: p})
}

// Each batch is serial. The HTTP boundary is the last gate before sending,
// including retries. Hold a conservative fee until provider usage arrives.
type examTransport struct {
	*http.Transport
	meter *examMeter
}

// 在 HTTP 传输层记录实际发生的请求，内部重试也会经过这里，便于控制实验开销。
func (t examTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	m := t.meter
	c, _ := req.Context().Value(examCallKey{}).(*examCall)
	if c == nil || m.Stats.Requests >= m.limit {
		m.Stats.Stopped = "达到请求上限，已停止。"
	}
	if m.Stats.Stopped != "" {
		return nil, ProviderError(m.Stats.Stopped)
	}
	p := c.profile
	price, ok := examPrice(m.policy, p.ID)
	out := p.MaxOutputTokens
	if p.purpose == "embedding" {
		out = 0
	}
	c.known = ok && (price.Unit == "requests" || req.ContentLength >= 0 && (out > 0 || p.purpose == "embedding" || price.Output == 0))
	c.estimate = examCharge(price, int(max(0, req.ContentLength))+128, out)
	if m.budget > 0 && (!c.known || m.Stats.Cost+c.estimate > m.budget+1e-10) {
		m.Stats.Stopped = "下一次请求可能超出预算，已停止。"
		return nil, ProviderError(m.Stats.Stopped)
	}
	if c.known {
		m.Stats.Cost += c.estimate
		m.Stats.Estimated++
	} else {
		m.Stats.Unknown++
	}
	m.Stats.Requests++
	row := m.Stats.Roles[p.purpose]
	if row == nil {
		row = &examRole{}
		m.Stats.Roles[p.purpose] = row
	}
	row.Calls++
	stage, _ := req.Context().Value(examStageKey{}).(string)
	if stage == "" {
		stage = p.purpose
	}
	m.Stats.Stages[stage]++
	if c.known {
		row.Currency = price.Currency
		row.Cost += c.estimate
		row.Estimated++
	} else {
		row.Unknown++
	}

	c.counted = true
	c.started = time.Now()
	resp, err := t.Transport.RoundTrip(req)
	if err != nil || resp.StatusCode >= 400 {
		row.Failed++
	}
	return resp, err
}

func (m *examMeter) observe(ctx context.Context, r UsageRecord) {
	c, _ := ctx.Value(examCallKey{}).(*examCall)
	if c == nil || !c.counted {
		return
	}
	c.counted = false
	v := m.Stats.Roles[c.profile.purpose]
	v.elapsed += time.Since(c.started)
	v.Duration = v.elapsed.Milliseconds()
	if r.Total != nil {
		v.Tokens += *r.Total
	} else if r.Input != nil {
		v.Tokens += *r.Input
		if r.Output != nil {
			v.Tokens += *r.Output
		}
	} else {
		v.Missing++
	}
	if r.Cost != nil && finite(*r.Cost) {
		if c.known {
			m.Stats.Cost -= c.estimate
			m.Stats.Estimated--
			v.Estimated--
			v.Cost -= c.estimate
		} else {
			m.Stats.Unknown--
			v.Unknown--
		}
		v.Currency = r.Currency
		v.Cost = math.Max(0, v.Cost+*r.Cost)
		m.Stats.Cost = math.Max(0, m.Stats.Cost+*r.Cost)
	}
}

func (m *examMeter) embed(ctx context.Context, p *CompatibleProvider, v Profile, texts []string, call func(context.Context, *CompatibleProvider, Profile, []string) (EmbeddingBatch, error)) (EmbeddingBatch, error) {
	raw, _ := json.Marshal(texts)
	key := sha256.Sum256(append([]byte(embeddingNamespace(v)), raw...))
	if b, ok := m.cache[key]; ok {
		m.Stats.CacheHits++
		return b, nil
	}
	b, err := call(withExamCall(ctx, v), p, v, texts)
	if err == nil && len(b.Vectors) > 0 && m.bytes+b.Dimensions*len(texts)*4 <= 64<<20 {
		if _, e := vectorJSON(b.Vectors[0]); e == nil {
			m.cache[key] = b
			m.bytes += b.Dimensions * len(texts) * 4
		}
	}
	return b, err
}

type examVariant struct {
	Status    string `json:"status"`
	Latency   int64  `json:"duration_ms"`
	Embedding string `json:"embedding"`
}
type strategyTotals struct {
	Passed int `json:"passed"`
	Failed int `json:"failed"`
	Gained int `json:"gained"`
	Lost   int `json:"lost"`
}
