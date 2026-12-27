package companion

import (
	"net/http"
	"slices"
	"time"
)

type globalPreview struct {
	Roles  map[string]routingOverview `json:"roles"`
	Health map[string]globalHealth    `json:"health"`
	Trace  *routeTrace                `json:"trace,omitempty"`
}
type routingOverview struct {
	Matches    []string `json:"matches"` // 供编辑器选用的模型，包含尚未加入调用顺序的模型。
	DefaultID  string   `json:"default_id,omitempty"`
	Mode       string   `json:"mode"`
	Strategy   string   `json:"strategy,omitempty"`
	Candidates []string `json:"candidates"`
	Order      []string `json:"order"`
	Limit      int      `json:"limit"`
	Skips      []string `json:"skips,omitempty"`
}
type globalHealth struct {
	Samples   uint64 `json:"samples"`
	Successes uint64 `json:"successes"`
	LatencyMS int64  `json:"latency_ms,omitempty"`
	Cooling   bool   `json:"cooling"`
}

// Compile the proposed policy against saved models. No provider calls, trace
// writes, traffic counters or persisted settings are changed by a dry run.
// 为管理端生成各用途的候选顺序和健康信息，方便检查绑定、排除项和降级范围。
func (s *Server) previewGlobalRouting(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Policy     GlobalRouting `json:"policy"`
		Role       string        `json:"role"`
		Text       string        `json:"text"`
		Tokens     int           `json:"tokens"`
		Label      string        `json:"label"`
		Confidence float64       `json:"confidence"`
		Fault      string        `json:"fault"`
	}
	if err := readInput(w, r, &in); err != nil {
		return err
	}
	if in.Role != "" && !slices.Contains(modelRoles, in.Role) || in.Tokens < 0 || in.Tokens > 2000000 || in.Confidence < 0 || in.Confidence > 1 || !slices.Contains([]string{"", "rate_limit", "timeout", "unavailable", "invalid", "rejected", "interrupted"}, in.Fault) {
		return httpError{422, "试算参数无效"}
	}
	v, err := s.currentSettings(r.Context())
	if err != nil {
		return err
	}
	in.Policy.Enabled = true
	v.GlobalRouting = &in.Policy
	if err := v.bindingValidationView().validateGlobalRouting(); err != nil {
		return configError(err)
	}
	provider := s.mediaProvider()
	out := globalPreview{Roles: map[string]routingOverview{}, Health: map[string]globalHealth{}}
	observed := map[string]bool{}
	for _, role := range modelRoles {
		row := routingOverview{Mode: v.Bindings[role].Mode, Candidates: []string{}, Order: []string{}, Limit: 1}
		row.Matches = []string{}
		row.DefaultID = v.configuredID(role)
		req := requirement(role)
		for _, m := range v.Profiles {
			if m.Supports(req.Capability) {
				if candidate, _ := v.globalCandidate(m, req, v.Bindings[role]); candidate.ID != "" {
					row.Matches = append(row.Matches, m.ID)
				}
			}
		}
		if v.useGlobal(role) {
			plan := v.globalPlan(role)
			if row.Mode == "" {
				row.Mode = "auto"
			}
			row.Strategy = plan.op.Strategy
			// A request without user text gives a baseline. Use the live ranker,
			// including availability and health, without calling the classifier.
			baseline := plan.trace(role)
			input := routeInput{simulated: true}
			choices, _ := provider.rank(r.Context(), plan, input, 1, &baseline)
			row.Limit = plan.op.attemptLimit(input)
			row.Skips = baseline.Skips
			for _, choice := range choices {
				row.Order = append(row.Order, choice.Member)
				row.Candidates = append(row.Candidates, choice.profile.Name)
			}
			for _, m := range plan.members {
				k := plan.memberKey(m)
				state := routeState{}
				provider.routes.mu.Lock()
				if current := provider.routes.states[k]; current != nil {
					state = *current
				}
				provider.routes.mu.Unlock()
				if !observed[k] {
					h := out.Health[m.Member]
					h.Samples += state.samples
					h.Successes += state.successes
					if state.latency > 0 {
						h.LatencyMS = state.latency.Milliseconds()
					}
					h.Cooling = h.Cooling || time.Now().Before(state.cooldown)
					out.Health[m.Member] = h
					observed[k] = true
				}
			}
			if role == in.Role {
				trace := plan.trace(role)
				s.simulatePlan(r.Context(), plan, routeInput{simulated: true, session: "preview", tokens: max(in.Tokens, estimatedTokens(in.Text)), text: in.Text, label: in.Label, confidence: in.Confidence}, in.Fault, &trace)
				out.Trace = &trace
			}
		} else {
			p := v.Profile(role)
			if row.Mode == "" {
				row.Mode = "fixed"
			}
			switch {
			case p.ID == "":
				row.Mode = "off"
			case !p.Enabled:
				row.Skips = append(row.Skips, p.Name+" · 已暂停")
			case !provider.credentialsReady(p):
				row.Skips = append(row.Skips, p.Name+" · 缺少密钥")
			default:
				row.Candidates = append(row.Candidates, p.Name)
				row.Order = append(row.Order, p.ID)
			}
		}
		out.Roles[role] = row
	}
	writeJSON(w, 200, out)
	return nil
}
