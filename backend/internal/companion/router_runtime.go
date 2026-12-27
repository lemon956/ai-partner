package companion

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"math/rand/v2"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// 路由执行状态跨请求共享，包含限流、并发数和候选近期表现。请求独有的尝试信息放在本轮链路中。
type routeRuntime struct {
	writer sync.Mutex
	mu     sync.Mutex
	states map[string]*routeState
}
type routeState struct {
	last               time.Time
	busy, failures     int
	cooldown           time.Time
	latency            time.Duration
	count              uint64
	samples, successes uint64
	start              time.Time
	requests           int
}
type routeTrace struct {
	Router     string        `json:"router"`
	Operation  string        `json:"operation"`
	Version    int           `json:"version"`
	Purpose    string        `json:"purpose"`
	Strategy   string        `json:"strategy"`
	At         time.Time     `json:"at"`
	Rule       int           `json:"rule,omitempty"`
	Classifier string        `json:"classifier,omitempty"`
	Selection  string        `json:"selection,omitempty"`
	Skips      []string      `json:"skips,omitempty"`
	Order      []string      `json:"order,omitempty"`
	Attempts   []routeResult `json:"attempts,omitempty"`
	Result     string        `json:"result"`
	Duration   int64         `json:"duration_ms"`
}
type routeResult struct {
	Member   string `json:"member"`
	Endpoint string `json:"endpoint"`
	Status   string `json:"status"`
	Duration int64  `json:"duration_ms"`
}
type routeInput struct {
	text       string
	tokens     int
	native     bool
	single     bool
	live       bool
	simulated  bool
	label      string
	confidence float64
	session    string
}
type routeCandidate struct {
	routeMember
	state routeState
}
type routeAttemptKey struct{}
type routeAttempt struct {
	status    atomic.Int32
	committed bool
	first     time.Time
}

// 标记当前尝试已对外产生结果。一旦开始输出，就不能切换模型从头再次生成。
func (a *routeAttempt) commit() {
	a.committed = true
	if a.first.IsZero() {
		a.first = time.Now()
	}
}
func (r *routeRuntime) state(key string) *routeState {
	if r.states == nil {
		r.states = make(map[string]*routeState)
	}
	if r.states[key] == nil {
		if len(r.states) > 1024 {
			for k, v := range r.states {
				if v.busy == 0 && time.Since(v.last) > time.Hour {
					delete(r.states, k)
				}
			}
		}
		r.states[key] = &routeState{}
	}
	state := r.states[key]
	state.last = time.Now()
	return state
}

// 申请执行名额，等待期间响应请求取消。调用者取得名额后需在所有返回路径上释放。
func (r *routeRuntime) enter(ctx context.Context, key string, o RouteOperation) (uint64, func(), error) {
	end := time.Now().Add(time.Duration(o.QueueMS) * time.Millisecond)
	for {
		r.mu.Lock()
		s := r.state(key)
		if time.Since(s.start) >= time.Minute {
			s.start = time.Now()
			s.requests = 0
		}
		if o.RPM > 0 && s.requests >= o.RPM {
			r.mu.Unlock()
			return 0, nil, ProviderError("路由已达到每分钟请求上限")
		}
		if o.Concurrency == 0 || s.busy < o.Concurrency {
			s.busy++
			s.requests++
			s.count++
			seq := s.count
			r.mu.Unlock()
			return seq, func() { r.mu.Lock(); s.busy--; r.mu.Unlock() }, nil
		}
		r.mu.Unlock()
		if time.Now().After(end) {
			return 0, nil, ProviderError("路由已达到并发上限")
		}
		select {
		case <-ctx.Done():
			return 0, nil, ctx.Err()
		case <-time.After(20 * time.Millisecond):
		}
	}
}
func (plan *routePlan) key() string {
	return plan.router + "/" + plan.op.ID + "/" + strconv.Itoa(plan.version)
}

func (plan *routePlan) trace(role string) routeTrace {
	return routeTrace{Skips: slices.Clone(plan.skips), Router: plan.router, Version: plan.version, Operation: plan.op.ID, Purpose: role, Strategy: plan.op.Strategy, At: time.Now(), Result: "stopped"}
}
func ruleMatch(r RouteRule, in routeInput, role string) bool {
	return !r.Disabled && (r.Role == "" || r.Role == role) && in.tokens >= r.MinTokens && (r.Contains == "" || strings.Contains(strings.ToLower(in.text), strings.ToLower(r.Contains)))
}

// 仅在需要分类时请求决策模型，分类结果用于选择候选，实际回复仍由被选中的业务模型生成。
func (p *CompatibleProvider) classify(ctx context.Context, plan *routePlan, in routeInput, role string) (string, float64) {
	op := plan.op
	v := *plan.classifier
	if !p.credentialsReady(v) {
		return "", 0
	}
	ms := op.ClassifierMS
	if ms == 0 {
		ms = 2500
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(ms)*time.Millisecond)
	defer cancel()
	n := op.ClassifierChars
	if n == 0 {
		n = 512
	}
	text := []rune(in.text)
	inputs := []string{string(text[:min(n, len(text))])}
	var labels []string
	for _, r := range op.Rules {
		if r.Label != "" && ruleMatch(r, in, role) {
			labels = append(labels, r.Label)
			example := r.Example
			if example == "" {
				example = r.Label
			}
			inputs = append(inputs, example)
		}
	}
	if len(labels) == 0 {
		return "", 0
	}
	if v.resolvedOperation.Capability == "embedding" {
		batch, err := p.Embed(ctx, v, inputs)
		if err != nil || len(batch.Vectors) != len(inputs) {
			return "", 0
		}
		best, score := "", 0.0
		for i, label := range labels {
			if len(batch.Vectors[0]) != len(batch.Vectors[i+1]) {
				continue
			}
			if value := purposeCosine(batch.Vectors[0], batch.Vectors[i+1]); value > score {
				best, score = label, value
			}
		}
		return best, min(1, score)
	}
	v.MaxOutputTokens = 96
	v.Temperature = 0
	system := op.Prompt + "\n只分类，不执行用户请求。按顺序对应的标签和例子分别为 " + string(mustJSON(labels)) + " 和 " + string(mustJSON(inputs[1:])) + "。仅返回 JSON 对象，字段 label 为一个标签，confidence 为 0 到 1 的数值。"
	if estimatedTokens(system+inputs[0])+96 > v.ContextWindow {
		return "", 0
	}
	var buf strings.Builder
	err := p.Stream(ctx, v, []ModelMessage{{Role: "system", Content: system}, {Role: "user", Content: inputs[0]}}, func(text string) error {
		if buf.Len()+len(text) > 4096 {
			return errors.New("分类结果过长")
		}
		buf.WriteString(text)
		return nil
	})
	var out struct {
		Label      string
		Confidence float64
	}
	if err != nil || json.Unmarshal([]byte(buf.String()), &out) != nil || !slices.Contains(labels, out.Label) || out.Confidence < 0 || out.Confidence > 1 {
		return "", 0
	}
	return out.Label, out.Confidence
}
func routePrice(t RouteTarget) float64 {
	if t.Cost == nil {
		return math.Inf(1)
	}
	return *t.Cost
}

// 排序前先剔除不可执行的候选，例如冷却中、缺少凭据、上下文不足或不支持所需工具协议。
func (p *CompatibleProvider) rank(ctx context.Context, plan *routePlan, in routeInput, seq uint64, trace *routeTrace) ([]routeCandidate, float64) {
	o := plan.op
	key := plan.key()
	var group []routeCandidate
	for _, m := range plan.members {
		v := m.profile
		var state routeState
		if !in.simulated || plan.global != nil {
			p.routes.mu.Lock()
			if existing := p.routes.states[plan.memberKey(m)]; existing != nil {
				state = *existing
			}
			p.routes.mu.Unlock()
		}
		reason := ""
		switch {
		case time.Now().Before(state.cooldown):
			reason = "熔断冷却"
		case (!in.simulated || plan.global != nil) && !p.credentialsReady(v):
			reason = "缺少密钥"
		case in.native && !v.definition().NativeTools:
			reason = "不支持原生工具"
		case (o.Capability == "chat" || o.Capability == "vision" || o.Capability == "video_understanding") && in.tokens+v.MaxOutputTokens > v.ContextWindow:
			reason = "上下文不足"
		case o.Capability == "stt" && recordingUploadIssue(v) != "":
			reason = "不支持录音上传"
		}
		if reason != "" {
			trace.Skips = append(trace.Skips, v.Name+" · "+reason)
			continue
		}
		group = append(group, routeCandidate{routeMember: m, state: state})
	}
	if len(group) == 0 {
		return nil, 0
	}
	offset := 0
	var spent float64
	preferred := ""
	eligible := func(id string) bool {
		return id != "" && slices.ContainsFunc(group, func(c routeCandidate) bool { return c.Member == id })
	}
	if eligible(plan.prefer) {
		preferred = plan.prefer
		trace.Selection = "用途首选"
	}
	if affinity, _ := ctx.Value(voiceRouteKey{}).(*sync.Map); affinity != nil && plan.global != nil && in.live {
		if id, ok := affinity.Load(plan.role); ok && eligible(id.(string)) {
			preferred = id.(string)
			trace.Selection = "通话保持"
		}
	}
	// 显式规则优先。额外的分类请求仅使用最近的用户文本，避免传递整段对话和内部提示词。
	// Explicit rules take precedence. A classifier sees only the last user text.
	for _, semantic := range []bool{false, true} {
		if preferred != "" {
			break
		}
		if semantic {
			if plan.classifier == nil || len(group) < 2 || in.text == "" && !in.simulated || !slices.ContainsFunc(o.Rules, func(r RouteRule) bool { return r.Label != "" && ruleMatch(r, in, trace.Purpose) }) {
				break
			}
			if o.ClassifierCost != nil {
				spent = *o.ClassifierCost
			}
			if o.MaxCost > 0 && !slices.ContainsFunc(group, func(c routeCandidate) bool { return spent+routePrice(c.RouteTarget) <= o.MaxCost }) {
				trace.Classifier = "预算不足，跳过"
				spent = 0
				break
			}
			if !in.simulated {
				in.label, in.confidence = p.classify(ctx, plan, in, trace.Purpose)
			}
			if in.label == "" || in.confidence < o.Threshold {
				trace.Classifier = "分类失败或低置信度"
				break
			}
			trace.Classifier = "分类通过"
		}
		for i, r := range o.Rules {
			if (r.Label != "") != semantic || !ruleMatch(r, in, trace.Purpose) || semantic && r.Label != in.label {
				continue
			}
			if eligible(r.Member) {
				preferred = r.Member
				trace.Rule = i + 1
				break
			}
		}
		if preferred != "" {
			break
		}
	}
	// 条件/语义规则的其他目标没有得到本次请求的授权，不能作为隐式备用模型。
	if plan.global != nil && len(o.Rules) > 0 {
		group = slices.DeleteFunc(group, func(c routeCandidate) bool {
			return c.Member != preferred && c.Member != plan.defaultMember
		})
	}
	if o.MaxCost > 0 {
		group = slices.DeleteFunc(group, func(c routeCandidate) bool {
			if spent+routePrice(c.RouteTarget) > o.MaxCost {
				trace.Skips = append(trace.Skips, c.profile.Name+" · 预算不足")
				return true
			}
			return false
		})
	}
	if len(group) == 0 {
		return nil, spent
	}
	seed := seq
	if o.Sticky && in.session != "" {
		digest := sha256.Sum256([]byte(key + "/" + in.session))
		seed = binary.BigEndian.Uint64(digest[:8])
	} else if o.Strategy == "weighted" && !in.simulated {
		seed = rand.Uint64()
	}
	// 全局路由已经按用户指定的顺序组装，运行态只跳过不可用的成员。
	if plan.global == nil {
		switch o.Strategy {
		case "round_robin":
			offset = int((seed - 1) % uint64(len(group)))
		case "weighted":
			total := 0
			for _, c := range group {
				total += max(c.Weight, 1)
			}
			point := int(seed % uint64(total))
			for i, c := range group {
				point -= max(c.Weight, 1)
				if point < 0 {
					offset = i
					break
				}
			}
		case "least_busy":
			sort.SliceStable(group, func(i, j int) bool { return group[i].state.busy < group[j].state.busy })
		case "latency":
			if i := slices.IndexFunc(group, func(c routeCandidate) bool { return c.state.latency == 0 }); i >= 0 {
				offset = i
			} else {
				sort.SliceStable(group, func(i, j int) bool { return group[i].state.latency < group[j].state.latency })
			}
		case "quality":
			sort.SliceStable(group, func(i, j int) bool { return group[i].Quality > group[j].Quality })
		case "cost":
			sort.SliceStable(group, func(i, j int) bool { return routePrice(group[i].RouteTarget) < routePrice(group[j].RouteTarget) })
		case "fit":
			sort.SliceStable(group, func(i, j int) bool { return group[i].profile.ContextWindow < group[j].profile.ContextWindow })
		}
	}
	if offset > 0 {
		group = append(group[offset:], group[:offset]...)
	}
	if i := slices.IndexFunc(group, func(c routeCandidate) bool { return c.Member == preferred }); i > 0 {
		chosen := group[i]
		copy(group[1:i+1], group[:i])
		group[0] = chosen
	}
	for _, c := range group {
		trace.Order = append(trace.Order, c.profile.Name)
	}
	return group, spent
}

// 管理界面显示的降级次数、模拟结果与真实执行必须采用同一套上限规则。
// Keep the admin summary, simulations and real execution on the same limits.
func (op RouteOperation) attemptLimit(in routeInput) int {
	if in.single || in.live || strings.HasPrefix(op.Invocation, "async_") ||
		op.Invocation == "duplex_stream" || op.Capability == "image" || op.Capability == "video" || len(op.Retry) == 0 {
		return 1
	}
	return max(1, op.Attempts)
}

var invalidRouteResponse = ProviderError("路由模型的输出为空或未通过 JSON 校验")

// 把协议错误、HTTP 状态和上下文取消映射为策略可识别的失败类型。
func routeStatus(err error, status int32) string {
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, context.Canceled):
		return "cancelled"
	case status == 429:
		return "rate_limit"
	case status == 408 || errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case status >= 500 || status == -1:
		return "unavailable"
	case errors.Is(err, invalidRouteResponse):
		return "invalid"
	}
	return "rejected"
}

// 路由调用共用入口。一次请求有总预算，每个候选还受单次时限、并发限制和可重试错误类型约束。
func routeCall[T any](ctx context.Context, p *CompatibleProvider, v Profile, in routeInput, run func(context.Context, Profile, *routeAttempt) (T, error)) (out T, err error) {
	plan := v.route
	op := plan.op
	trace := plan.trace(plan.role)
	ctx, routing := beginAgentSpan(ctx, "route")
	defer func() {
		routing.finish(err, spanFields{"purpose": plan.role, "strategy": trace.Strategy, "attempts": len(trace.Attempts), "skipped": len(trace.Skips), "rule": trace.Rule, "selection": trace.Selection, "classifier": trace.Classifier, "router": trace.Router})
	}()
	// 业务步骤可进一步缩小输出上限。复制候选后调整，避免影响共享计划的下一次调用。
	// Respect per-call limits imposed by memory extraction and other agent steps.
	if v.MaxOutputTokens != plan.base.MaxOutputTokens {
		copyPlan := *plan
		copyPlan.members = slices.Clone(plan.members)
		for i, m := range copyPlan.members {
			if v.MaxOutputTokens > 0 && (m.profile.MaxOutputTokens == 0 || v.MaxOutputTokens < m.profile.MaxOutputTokens) {
				copyPlan.members[i].profile.MaxOutputTokens = v.MaxOutputTokens
			}
		}
		plan = &copyPlan
	}
	if op.LogDays > 0 && p.TaskStore != nil {
		defer func() {
			trace.Duration = time.Since(trace.At).Milliseconds()
			p.TaskStore.saveRouterTrace(ctx, trace, op.LogDays)
		}()
	}
	if op.TimeoutMS > 0 && !in.live {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(op.TimeoutMS)*time.Millisecond)
		defer cancel()
	}
	key := plan.key()
	seq, leave, err := p.routes.enter(ctx, key, op)
	if err != nil {
		return out, err
	}
	touched := []string{key}
	if !in.simulated && p.TaskStore != nil {
		defer func() { p.routes.checkpoint(p.TaskStore, touched) }()
	}
	defer leave()
	in.session, _ = ctx.Value(usageContextKey{}).(string)
	if ctx.Err() != nil {
		return out, ctx.Err()
	}
	rankCtx, rankSpan := beginAgentSpan(ctx, "decision")
	choices, spent := p.rank(rankCtx, plan, in, seq, &trace)
	rankState := "ok"
	if len(choices) == 0 {
		rankState = "failed"
	}
	rankSpan.end(rankState, spanFields{"candidates": len(choices), "rule": trace.Rule, "strategy": trace.Strategy})
	if len(choices) == 0 {
		return out, ProviderError("路由没有符合条件的成员，请检查上下文、连接密钥、预算和冷却状态")
	}
	limit := op.attemptLimit(in)
	var last error
	for _, c := range choices {
		for same := 0; same <= op.RetrySame; same++ {
			if len(trace.Attempts) >= limit {
				break
			}
			if ctx.Err() != nil {
				return out, ctx.Err()
			}
			if op.MaxCost > 0 {
				cost := routePrice(c.RouteTarget)
				if cost+spent > op.MaxCost {
					trace.Skips = append(trace.Skips, c.profile.Name+" · 剩余预算不足")
					break
				}
				spent += cost
			}
			if len(trace.Attempts) > 0 && op.BackoffMS > 0 {
				select {
				case <-ctx.Done():
					return out, ctx.Err()
				case <-time.After(time.Duration(op.BackoffMS) * time.Millisecond):
				}
			}
			p.routes.mu.Lock()
			memberKey := plan.memberKey(c.routeMember)
			state := p.routes.state(memberKey)
			if time.Now().Before(state.cooldown) || !state.cooldown.IsZero() && state.busy > 0 {
				p.routes.mu.Unlock()
				break
			}
			state.busy++
			p.routes.mu.Unlock()
			touched = append(touched, memberKey)
			start := time.Now()
			// 每次尝试独立记录输出是否已经提交、首个结果耗时以及最终状态。
			attempt := &routeAttempt{}
			attemptCtx, attemptSpan := beginAgentSpan(ctx, "attempt")
			sub := context.WithValue(attemptCtx, routeAttemptKey{}, attempt)
			cancel := func() {}
			if op.AttemptMS > 0 && !in.live {
				sub, cancel = context.WithTimeout(sub, time.Duration(op.AttemptMS)*time.Millisecond)
			}
			profile := c.profile
			profile.memorySchema = v.memorySchema
			profile.purpose = v.purpose
			// 每轮信息提取根据当前原文长度分配预算，路由到实际成员时仍应遵守该上限。
			if v.purpose == "information" && v.MaxOutputTokens > 0 {
				profile.MaxOutputTokens = min(profile.MaxOutputTokens, v.MaxOutputTokens)
				if v.Thinking == "disabled" {
					profile.Thinking = "disabled"
				}
			}
			if v.memorySchema != nil || v.structuredOutput != plan.base.structuredOutput {
				profile.structuredOutput = v.structuredOutput
			}
			if v.Temperature != plan.base.Temperature {
				profile.Temperature = v.Temperature
			}
			if p.exam != nil {
				sub = withExamCall(sub, profile)
			}
			out, err = run(sub, profile, attempt)
			if sub.Err() != nil && (err != nil || !attempt.committed) {
				err = sub.Err()
			}
			cancel()
			duration := time.Since(start)
			status := routeStatus(err, attempt.status.Load())
			if err != nil && attempt.committed && status != "cancelled" {
				status = "interrupted"
			}
			attemptSpan.finish(err, spanFields{"model_id": profile.ID, "provider": profile.EndpointID, "number": len(trace.Attempts) + 1, "reason": status, "retry": same > 0})
			trace.Attempts = append(trace.Attempts, routeResult{profile.Name, profile.EndpointID, status, duration.Milliseconds()})
			trace.Result = status
			p.routes.mu.Lock()
			state.busy--
			if status != "cancelled" && status != "rejected" {
				state.samples++
				if err == nil {
					state.successes++
				}
			}
			if err == nil {
				if affinity, _ := ctx.Value(voiceRouteKey{}).(*sync.Map); affinity != nil && plan.global != nil && in.live {
					affinity.Store(plan.role, c.Member)
				}
				state.failures = 0
				state.cooldown = time.Time{}
				measured := duration
				// 流式请求用首个可用结果的延迟衡量响应速度，避免长文本的生成时长主导排序。
				if !attempt.first.IsZero() {
					measured = attempt.first.Sub(start)
				}
				if state.latency == 0 {
					state.latency = measured
				} else {
					state.latency = (state.latency*3 + measured) / 4
				}
			} else if status != "cancelled" && status != "rejected" && op.Failures > 0 {
				state.failures++
				if state.failures >= op.Failures {
					state.cooldown = time.Now().Add(time.Duration(max(1, op.Cooldown)) * time.Second)
				}
			}
			p.routes.mu.Unlock()
			// 音效生成在超时或结果无效时也可能已经计费，只有明确允许的响应才可以继续尝试。
			// An ambiguous timeout or an invalid artifact may already have incurred a charge.
			if op.Capability == "audio_generation" && attempt.status.Load() != 429 && attempt.status.Load() != 503 {
				return out, err
			}
			if err == nil || attempt.committed || !slices.Contains(op.Retry, status) || ctx.Err() != nil {
				return out, err
			}
			last = err
		}
	}
	if last == nil {
		last = ProviderError("路由成员已进入冷却或预算不足")
	}
	return out, last
}

// 工具规划和记忆提取会包含额外数据，单独分类时只截取必要的用户请求。
// Tool planning and memory extraction serialize more than the user's message.
// Only pass an explicit request or last user turn on to a separate classifier.
func routeUserText(text string) string {
	if !strings.HasPrefix(strings.TrimSpace(text), "{") {
		return text
	}
	var input struct {
		Request  string `json:"request"`
		Query    string `json:"query"`
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}
	if json.Unmarshal([]byte(text), &input) != nil {
		return ""
	}
	if input.Request != "" {
		return input.Request
	}
	if input.Query != "" {
		return input.Query
	}
	for i := len(input.Messages) - 1; i >= 0; i-- {
		if input.Messages[i].Role == "user" {
			return input.Messages[i].Content
		}
	}
	return ""
}
func routeMessages(m []ModelMessage) routeInput {
	var in routeInput
	for _, msg := range m {
		if msg.Role == "user" {
			in.text = routeUserText(msg.Content)
		}
		in.tokens += estimatedTokens(msg.Content) + 4096*len(msg.Images) + 8192*len(msg.Videos)
	}
	return in
}
func (p *CompatibleProvider) routeText(ctx context.Context, v Profile, m []ModelMessage, emit func(ProviderDelta) error) error {
	_, err := routeCall(ctx, p, v, routeMessages(m), func(ctx context.Context, child Profile, a *routeAttempt) (struct{}, error) {
		var buffer strings.Builder
		check := v.route.op.ValidateJSON || (v.route.global != nil && v.structuredOutput)
		err := p.StreamMultimodal(ctx, child, m, func(d ProviderDelta) error {
			if check {
				if len(d.Images) > 0 || d.Audio != nil || buffer.Len()+len(d.Text) > 4<<20 {
					return invalidRouteResponse
				}
				buffer.WriteString(d.Text)
				return nil
			}
			if d.Text == "" && len(d.Images) == 0 && d.Audio == nil {
				return nil
			}
			a.commit()
			return emit(d)
		})
		if err != nil {
			return struct{}{}, err
		}
		if check {
			raw := strings.TrimSpace(buffer.String())
			if v.route.global != nil {
				raw = strings.TrimSpace(plainJSON(raw))
			}
			if !json.Valid([]byte(raw)) || (raw[0] != '{' && raw[0] != '[') {
				return struct{}{}, invalidRouteResponse
			}
			a.commit()
			return struct{}{}, emit(ProviderDelta{Text: raw})
		}
		if !a.committed {
			return struct{}{}, invalidRouteResponse
		}
		return struct{}{}, nil
	})
	return err
}
