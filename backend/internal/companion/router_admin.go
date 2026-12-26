package companion

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"time"
)

// Simulation only reads saved connection metadata. Never invoke classifiers,
// mutate live counters, or send the administrator's test text to a service.
// 按管理端输入构造模拟场景，复用运行时的规则和排序逻辑核对候选去留。
func (s *Server) simulateRouter(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		ID         string       `json:"id"`
		Config     RouterConfig `json:"config"`
		Operation  string       `json:"operation"`
		Role       string       `json:"role"`
		Text       string       `json:"text"`
		Tokens     int          `json:"tokens"`
		Label      string       `json:"label"`
		Confidence float64      `json:"confidence"`
		Fault      string       `json:"fault"`
	}
	if err := readInput(w, r, &in); err != nil {
		return err
	}
	settings, err := s.currentSettings(r.Context())
	if err != nil {
		return err
	}
	if !profileIDPattern.MatchString(in.ID) || !slices.Contains(modelRoles, in.Role) || in.Tokens < 0 || in.Tokens > 2000000 || in.Confidence < 0 || in.Confidence > 1 {
		return httpError{422, "试算参数无效"}
	}
	if err := settings.validateRouteConfig(in.ID, in.Config); err != nil {
		return configError(err)
	}
	for _, op := range in.Config.Operations {
		if op.ID != in.Operation || roleCapability(in.Role) != op.Capability || purposeInvocationIssue(in.Role, op.Invocation) != nil || len(op.Purposes) > 0 && !slices.Contains(op.Purposes, in.Role) {
			continue
		}
		plan, e := settings.makeRoutePlan(in.ID, in.Config, op, ModelBinding{}, in.Role)
		if e != nil {
			return configError(e)
		}
		trace := plan.trace(in.Role)
		input := routeInput{simulated: true, session: "demo", text: in.Text, tokens: max(estimatedTokens(in.Text), in.Tokens), label: in.Label, confidence: in.Confidence}
		s.simulatePlan(r.Context(), plan, input, in.Fault, &trace)
		writeJSON(w, 200, trace)
		return nil
	}
	return httpError{422, "请选择兼容的操作及用途"}
}
func (s *Server) simulatePlan(ctx context.Context, plan *routePlan, input routeInput, fault string, trace *routeTrace) {
	op := plan.op
	choices, spent := s.mediaProvider().rank(ctx, plan, input, 1, trace)
	if len(choices) > 0 {
		limit := op.attemptLimit(input)
	loop:
		for _, member := range choices {
			for k := 0; k <= op.RetrySame; k++ {
				if len(trace.Attempts) >= limit {
					break loop
				}
				if op.MaxCost > 0 {
					cost := routePrice(member.RouteTarget)
					if spent+cost > op.MaxCost {
						break
					}
					spent += cost
				}
				status := "ok"
				if len(trace.Attempts) == 0 && fault != "" {
					status = fault
				}
				trace.Result = status
				trace.Attempts = append(trace.Attempts, routeResult{member.profile.Name, member.profile.EndpointID, status, 0})
				if status == "ok" || !slices.Contains(op.Retry, status) {
					break loop
				}
			}
		}
	}

}

// 将本轮选择与降级原因保存到路由历史，按路由配置的保留期清理。
func (s *Store) saveRouterTrace(ctx context.Context, t routeTrace, days int) {
	sub, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()
	// No prompts, user text, credentials or raw upstream errors in the trace.
	_, _ = s.db.ExecContext(sub, `WITH expired AS (DELETE FROM model_router_traces WHERE id IN (SELECT id FROM model_router_traces WHERE expires_at<=now() LIMIT 100))
 INSERT INTO model_router_traces(router_id,expires_at,value) VALUES($1,$2,$3)`, t.Router, t.At.AddDate(0, 0, days), string(mustJSON(t)))
}
func (s *Server) routerTraces(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.Store.db.QueryContext(r.Context(), "SELECT value FROM model_router_traces WHERE router_id=$1 AND expires_at>now() ORDER BY id DESC LIMIT 50", r.PathValue("id"))
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []json.RawMessage{}
	for rows.Next() {
		var v []byte
		if err := rows.Scan(&v); err != nil {
			return err
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	writeJSON(w, 200, out)
	return nil
}
