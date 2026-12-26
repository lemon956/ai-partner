package companion

import (
	"context"
	"math"
	"sort"
	"sync"
	"time"
	"unicode/utf8"
)

// Per-call affinity expires with the voice session. Never retain conversation
// IDs or raw text in the shared health counters.
type voiceRouteKey struct{}

// 把本次通话选中的路由信息随上下文传递，避免不同会话共享可变的选择状态。
func withVoiceRoutes(ctx context.Context) context.Context {
	return context.WithValue(ctx, voiceRouteKey{}, &sync.Map{})
}

func (plan *routePlan) memberKey(m routeMember) string {
	if plan.global == nil {
		return plan.key() + "/" + m.Member
	}
	v := m.profile
	return globalRouterID + "/" + v.EndpointID + "/" + m.Member + "/" + m.Operation + "/" + v.resolvedOperation.Invocation + "/" + v.Model
}

func (plan *routePlan) weights() [4]int {
	// Fit, measured latency, estimated cost, observed availability.
	switch plan.op.Strategy {
	case "quality":
		return [4]int{75, 0, 0, 25}
	case "cost":
		return [4]int{0, 0, 100, 0}
	case "latency":
		return [4]int{0, 100, 0, 0}
	case "custom":
		if len(plan.global.Weights) == 4 {
			return [4]int(plan.global.Weights)
		}
	}
	switch plan.role {
	case "memory", "tools":
		return [4]int{65, 5, 10, 20}
	case "summary":
		return [4]int{25, 10, 45, 20}
	case "realtime_stt", "realtime_tts", "stt", "tts":
		return [4]int{20, 50, 10, 20}
	}
	return [4]int{45, 25, 15, 15}
}

// Price data comes from the existing billing policy. Unknown or incomparable
// prices never count as free. Use an identical reference workload per role.
// 根据本次调用和可用价格信息比较候选开销，最终费用仍取决于实际用量及计费快照。
func (plan *routePlan) price(id string, in routeInput) (float64, string) {
	for _, p := range plan.prices {
		if p.ModelID != id {
			continue
		}
		switch p.Unit {
		case "characters":
			if plan.role == "tts" && in.text != "" {
				return float64(utf8.RuneCountInString(in.text)) * p.UnitPrice, p.Currency
			}
		case "images":
			if plan.role == "image" {
				return p.UnitPrice, p.Currency
			}
		case "requests":
			return p.UnitPrice, p.Currency
		case "":
			if !classifiable(plan.op.Capability) {
				return 0, ""
			}
			req := requirement(plan.role)
			return (float64(max(1, in.tokens))*p.Input + float64(req.OutputTokens)*p.Output) / 1e6, p.Currency
		}
	}
	return 0, ""
}

func globalFit(req ModelRequirement, v Profile) float64 {
	// No quality labels inferred from a name, packaging or vendor.
	fit := 1.0
	if req.PreferredContext > 0 {
		fit = min(1, float64(v.ContextWindow)/float64(req.PreferredContext))
	}
	if req.OutputTokens > 0 && v.MaxOutputTokens > 0 {
		fit = (fit + min(1, float64(v.MaxOutputTokens)/float64(req.OutputTokens))) / 2
	}
	if req.Structured && !v.structuredOutput && !(req.Role == "tools" && nativePlanningEnabled(v)) {
		fit *= .8
	}
	return fit
}

// 综合任务匹配度和运行指标生成全局排序，只有满足前置能力限制的模型才参与比较。
func (plan *routePlan) rankGlobal(group []routeCandidate, in routeInput) {
	req := requirement(plan.role)
	weights := plan.weights()
	maxCost := 0.0
	currency := ""
	mixed := false
	var fastest time.Duration
	for _, c := range group {
		cost, unit := plan.price(c.Member, in)
		if unit != "" && cost > 0 {
			if currency != "" && currency != unit {
				mixed = true
			}
			currency = unit
			maxCost = max(maxCost, cost)
		}
		if c.state.latency > 0 && (fastest == 0 || c.state.latency < fastest) {
			fastest = c.state.latency
		}
	}
	for i, c := range group {
		cost, unit := plan.price(c.Member, in)
		priceFit := 0.0
		zero := unit != "" && cost == 0
		if zero {
			priceFit = 1
		} else if !mixed && maxCost > 0 && unit != "" {
			priceFit = 1 - cost/(maxCost*1.1)
		}
		if plan.op.Strategy == "free" {
			priceFit = 0
			if zero {
				priceFit = 1
			}
		}
		speed := .5
		if c.state.latency > 0 {
			speed = float64(fastest) / float64(c.state.latency)
		} else if plan.op.Strategy == "latency" {
			speed = 1.01
		}
		availability := (float64(c.state.successes) + 3) / (float64(c.state.samples) + 4)
		score := globalFit(req, c.profile)*float64(weights[0]) + speed*float64(weights[1]) + priceFit*float64(weights[2]) + availability*float64(weights[3])
		if plan.op.Strategy == "free" && zero {
			score += 101
		}
		group[i].score = math.Round(score*100) / 100
	}
	sort.SliceStable(group, func(i, j int) bool { return group[i].score > group[j].score })
}
