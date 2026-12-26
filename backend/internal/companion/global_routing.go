package companion

import (
	"fmt"
	"slices"
	"strings"
)

// 用真实模型库不接受的标识构造虚拟计划，防止与已有模型冲突或被递归选作决策模型。
// Not a legal catalog ID. A virtual plan cannot conflict with a real model
// or be chosen recursively as a classifier.
const globalRouterID = "@global"

// GlobalRouting 直接引用模型库。全局策略决定默认排序，按用途设置的顺序和局部绑定可覆盖默认选择。
type GlobalRouting struct {
	Enabled  bool     `json:"enabled"`
	Strategy string   `json:"strategy,omitempty"`
	Weights  []int    `json:"weights,omitempty"`
	Allowed  []string `json:"allowed,omitempty"`
	Excluded []string `json:"excluded,omitempty"`
	// 未指定顺序的用途走动态排序。指定后仅在列表中的模型之间依次降级，并考虑已有的绑定偏好。
	// Absent roles use dynamic ranking. An explicit list is a strict subset
	// of the model library in failover order (after any binding preference).
	Orders          map[string][]string `json:"orders,omitempty"`
	Rules           []RouteRule         `json:"rules,omitempty"`
	Classifier      string              `json:"classifier,omitempty"`
	Threshold       float64             `json:"threshold,omitempty"`
	ClassifierMS    int                 `json:"classifier_ms,omitempty"`
	ClassifierChars int                 `json:"classifier_chars,omitempty"`
	Attempts        int                 `json:"attempts,omitempty"`
	Retry           []string            `json:"retry"`
	AttemptMS       int                 `json:"attempt_ms,omitempty"`
	TimeoutMS       int                 `json:"timeout_ms,omitempty"`
	Failures        int                 `json:"failures,omitempty"`
	Cooldown        int                 `json:"cooldown,omitempty"`
	Concurrency     int                 `json:"concurrency,omitempty"`
	RPM             int                 `json:"rpm,omitempty"`
	LogDays         int                 `json:"log_days"`
}

func globalStrategy(v string) bool {
	return slices.Contains([]string{"", "balanced", "quality", "latency", "cost", "free", "privacy", "custom"}, v)
}

func (s Settings) useGlobal(role string) bool {
	b := s.Bindings[role]
	return s.GlobalRouting != nil && s.GlobalRouting.Enabled && role != "embedding" && b.RouterID == "" && (b.Mode == "" || b.Mode == "prefer")
}

func (s Settings) profileID(role string) string {
	if s.Bindings[role].Mode == "off" {
		return ""
	}
	if s.useGlobal(role) {
		p, _ := s.profileForRole(role)
		return p.ID
	}
	return s.configuredID(role)
}

// 按用途解析本轮的实际入口，业务代码只需要声明自己要用的能力。
func (s Settings) profileForRole(role string) (Profile, error) {
	if s.Bindings[role].Mode == "off" {
		return Profile{}, nil
	}
	if !s.useGlobal(role) {
		p, err := s.configuredProfile(role)
		if err == nil && p.ID != "" && s.GlobalRouting != nil && s.GlobalRouting.Enabled && s.GlobalRouting.Strategy == "privacy" {
			err = s.GlobalRouting.checkPrivate(p)
			if err != nil {
				return Profile{}, err
			}
		}
		return p, err
	}
	plan := s.globalPlan(role)
	if len(plan.members) == 0 {
		return Profile{}, nil
	}
	return plan.placeholder("全局路由"), nil
}

func (plan *routePlan) placeholder(name string) Profile {
	p := plan.members[0].profile
	for _, m := range plan.members[1:] {
		if m.profile.ContextWindow > p.ContextWindow {
			p = m.profile
		}
	}
	p.structuredOutput = false
	plan.base = p
	p.route = plan
	if plan.op.Capability != "embedding" {
		p.ID = plan.router
		p.Name = name
	}
	return p
}

func (g GlobalRouting) permits(p Profile) bool {
	return len(g.Allowed) == 0 || slices.Contains(g.Allowed, p.EndpointID)
}

func (g GlobalRouting) checkPrivate(p Profile) error {
	if len(g.Allowed) == 0 || !g.permits(p) {
		return fmt.Errorf("固定模型不在允许的服务范围内")
	}
	if plan := p.route; plan != nil {
		for _, m := range plan.members {
			if !g.permits(m.profile) {
				return fmt.Errorf("局部路由超出允许的服务范围")
			}
		}
		if plan.classifier != nil && !g.permits(*plan.classifier) {
			return fmt.Errorf("局部分类器超出允许的服务范围")
		}
	}
	return nil
}

// 暂停模型需要保留可恢复的绑定和顺序。校验时允许检查暂停项，运行时仍须排除它们。
// A pause is reversible. Check that the stored bindings, classifiers and
// orders will still work on resume, without changing the live candidate pool.
// Service switches, privacy filters and explicit exclusions still apply.
func (s Settings) bindingValidationView() Settings {
	if slices.ContainsFunc(s.Profiles, func(p Profile) bool { return !p.Enabled }) {
		s.Profiles = slices.Clone(s.Profiles)
		for i := range s.Profiles {
			s.Profiles[i].Enabled = true
		}
	}
	return s
}

// 验证候选范围、规则、决策模型和执行限制，防止保存一份无法在关闭全局路由后继续使用的配置。
func (s Settings) validateGlobalRouting() error {
	g := s.GlobalRouting
	for role, b := range s.Bindings {
		if b.Temperature != nil && (!finite(*b.Temperature) || *b.Temperature < 0 || *b.Temperature > 2) || b.MaxOutputTokens != nil && (*b.MaxOutputTokens < 0 || *b.MaxOutputTokens > 2000000) {
			return fmt.Errorf("%s 的用途温度或输出上限无效", role)
		}
		if !slices.Contains([]string{"", "prefer", "fixed", "off"}, b.Mode) || !globalStrategy(b.Strategy) || b.Strategy == "privacy" {
			return fmt.Errorf("%s 的调度方式无效", role)
		}
		if b.Mode == "off" && (role == "chat" || role == "memory") {
			return fmt.Errorf("日常对话和记忆提取需要可用模型")
		}
		if b.Mode == "prefer" && (b.ModelID == "" || role == "embedding") || b.Mode == "fixed" && b.ModelID == "" && b.RouterID == "" {
			return fmt.Errorf("%s 需要明确指定模型", role)
		}
		if b.Mode == "off" && (b.ModelID != "" || b.RouterID != "") {
			return fmt.Errorf("停用用途请先清除绑定")
		}
		if b.Strategy == "custom" && (g == nil || len(g.Weights) != 4) {
			return fmt.Errorf("请在模型路由中设置自定义权重")
		}
		if g == nil || !g.Enabled {
			continue
		}
		// Keep the manual selection usable when the global switch is turned off.
		if b.ModelID != "" || b.RouterID != "" {
			p, err := s.configuredProfile(role)
			if err != nil || p.ID == "" || !p.Enabled {
				return fmt.Errorf("%s 原绑定不可用，请更换或清除", role)
			}
			if g.Strategy == "privacy" && !s.useGlobal(role) {
				if err := g.checkPrivate(p); err != nil {
					return fmt.Errorf("%s：%w", role, err)
				}
			}
		}
	}
	if g == nil {
		return nil
	}
	for role, ids := range g.Orders {
		if !slices.Contains(modelRoles, role) || role == "embedding" || len(ids) == 0 || len(ids) > 64 {
			return fmt.Errorf("指定顺序需要有效的调度用途和至少一个模型")
		}
		for i, id := range ids {
			if slices.Contains(ids[:i], id) || !slices.ContainsFunc(s.Profiles, func(p Profile) bool {
				return p.ID == id && p.Supports(roleCapability(role))
			}) {
				return fmt.Errorf("%s 的指定顺序包含重复、已删除或能力不匹配的模型，请在模型路由中调整", requirement(role).Name)
			}
		}
	}
	if !g.Enabled {
		return nil
	}
	if !globalStrategy(g.Strategy) || len(g.Rules) > 40 || len(g.Excluded) > 64 || len(g.Allowed) > 40 {
		return fmt.Errorf("全局策略无效或规则过多")
	}
	if g.Strategy == "privacy" && len(g.Allowed) == 0 {
		return fmt.Errorf("隐私优先需要至少一个允许使用的服务")
	}
	if len(g.Weights) > 0 || g.Strategy == "custom" {
		sum := 0
		for _, n := range g.Weights {
			if n < 0 || n > 100 {
				return fmt.Errorf("策略权重须为 0–100")
			}
			sum += n
		}
		if len(g.Weights) != 4 || sum != 100 {
			return fmt.Errorf("四项策略权重相加应等于 100")
		}
	}
	for _, id := range g.Allowed {
		if !slices.ContainsFunc(s.Endpoints, func(e ModelEndpoint) bool { return id == e.ID }) {
			return fmt.Errorf("允许的服务已删除，请更新全局路由")
		}
	}
	// Share the guards and validation limits used by local routers.
	if err := g.operation("chat", "chat", "").validateLimits(); err != nil {
		return err
	}
	if g.Classifier != "" && s.globalClassifier() == nil {
		return fmt.Errorf("决策模型需要可用、允许且支持完整响应的文本或向量操作")
	}
	for _, r := range g.Rules {
		if r.Disabled {
			continue
		}
		if !slices.Contains(modelRoles, r.Role) || r.Role == "embedding" || r.MinTokens < 0 || r.MinTokens > 2000000 || !validLength(r.Contains, 0, 160) || !validLength(r.Label, 0, 60) || !validLength(r.Example, 0, 300) {
			return fmt.Errorf("路由规则的用途、长度或条件无效")
		}
		if r.Label != "" && (g.Classifier == "" || !classifiable(roleCapability(r.Role))) {
			return fmt.Errorf("语义规则需要选择决策模型和支持文本的用途")
		}
		if !slices.ContainsFunc(s.Profiles, func(p Profile) bool { return p.ID == r.Member && p.Supports(roleCapability(r.Role)) }) {
			return fmt.Errorf("%s 规则目标已移除或缺少对应能力", r.Role)
		}
	}
	for _, role := range []string{"chat", "memory"} {
		if s.useGlobal(role) && len(s.globalPlan(role).members) == 0 {
			return fmt.Errorf("%s 没有兼容的全局候选，请检查模型能力、上下文和服务范围", diagnosisNames[role])
		}
	}
	return nil
}

func classifiable(cap string) bool {
	return slices.Contains([]string{"chat", "vision", "video_understanding", "rerank"}, cap)
}

// 从全局参数生成一次调用使用的路由操作，使全局和独立路由共用下游执行逻辑。
func (g GlobalRouting) operation(role, cap, strategy string) RouteOperation {
	if strategy == "" {
		strategy = g.Strategy
	}
	if strategy == "" {
		strategy = "balanced"
	}
	o := RouteOperation{ID: role, Name: requirement(role).Name, Capability: cap, Strategy: strategy, Allowed: g.Allowed,
		Threshold: g.Threshold, ClassifierMS: g.ClassifierMS, ClassifierChars: g.ClassifierChars, Attempts: g.Attempts,
		Retry: g.Retry, AttemptMS: g.AttemptMS, TimeoutMS: g.TimeoutMS, Failures: g.Failures, Cooldown: g.Cooldown, Concurrency: g.Concurrency, RPM: g.RPM, LogDays: g.LogDays}
	if o.Attempts == 0 {
		o.Attempts = 2
	}
	if o.Retry == nil {
		o.Retry = []string{"rate_limit", "unavailable", "timeout"}
	}
	if o.Threshold == 0 {
		o.Threshold = .8
	}
	if o.Failures == 0 {
		o.Failures = 3
	}
	if o.Cooldown == 0 {
		o.Cooldown = 60
	}
	// Preserve the original rule indices in traces and simulation.
	o.Rules = g.Rules
	return o
}

func (s Settings) globalClassifier() *Profile {
	g := s.GlobalRouting
	mid, key, _ := strings.Cut(g.Classifier, ".")
	for _, m := range s.Profiles {
		if m.ID != mid || slices.Contains(g.Excluded, mid) {
			continue
		}
		cap := m.Operations[key].Capability
		if cap != "chat" && cap != "embedding" {
			continue
		}
		m.selectedOperation = key
		m.selectedInvocation = "request_response"
		p, err := m.forOperation(cap)
		if err == nil && p.Enabled && g.permits(p) && p.BaseURL != "" && !p.missingModelIdentifier() {
			p.purpose = "router_classifier"
			return &p
		}
	}
	return nil
}

func requirement(role string) ModelRequirement {
	for _, r := range modelRequirements {
		if r.Role == role {
			return r
		}
	}
	return ModelRequirement{Role: role, Capability: role}
}

// 一个模型可能实现多个协议操作。每个实际模型只加入一次，按本次需要选择完整或流式调用。
// Each real catalog ID can appear only once, even for composite models.
// Preserve the requested operation on a preferred model. Otherwise select a
// compatible streaming or complete operation according to the caller.
func (s Settings) globalCandidate(m Profile, req ModelRequirement, b ModelBinding) (Profile, string) {
	g := s.GlobalRouting
	if !m.Enabled || slices.Contains(g.Excluded, m.ID) {
		return Profile{}, "已停用或被全局排除"
	}
	migrateModelOperations(&m)
	preferredMode := "request_response"
	if req.Role == "chat" || req.Role == "vision" || req.Role == "video_understanding" {
		preferredMode = "server_stream"
	}
	reason := "无兼容调用方式"
	best := Profile{}
	bestScore := -1
	for _, key := range m.operationIDs() {
		op := m.Operations[key]
		if op.Capability != req.Capability {
			continue
		}
		for _, mode := range declaredInvocations(op) {
			if purposeInvocationIssue(req.Role, mode) != nil {
				continue
			}
			if b.Mode == "prefer" && b.ModelID == m.ID && (b.Operation != "" && key != b.Operation || b.Invocation != "" && b.Invocation != mode) {
				continue
			}
			m.selectedOperation = key
			m.selectedInvocation = mode
			m.purpose = req.Role
			p, err := m.forOperation(req.Capability)
			if err != nil {
				continue
			}
			if b.Temperature != nil {
				p.Temperature = *b.Temperature
			}
			if b.MaxOutputTokens != nil {
				p.MaxOutputTokens = *b.MaxOutputTokens
			}
			switch {
			case !p.Enabled || p.BaseURL == "" || p.missingModelIdentifier():
				reason = "服务未启用或配置不完整"
				continue
			case !g.permits(p):
				reason = "服务不在允许范围"
				continue
			case p.ContextWindow < req.MinContext || p.MaxOutputTokens >= p.ContextWindow:
				reason = "上下文不足"
				continue
			case req.Role == "stt" && recordingUploadIssue(p) != "":
				reason = "不支持录音上传"
				continue
			}
			score := 0
			if mode == preferredMode {
				score += 4
			}
			if mode == op.Invocation {
				score++
			}
			if key == req.Capability {
				score++
			}
			if key == b.Operation && m.ID == b.ModelID && mode == b.Invocation {
				score += 8
			}
			if score > bestScore {
				p.Capabilities = []string{req.Capability}
				best = p
				bestScore = score
			}
		}
	}
	return best, reason
}

func invocationFamily(mode string) string {
	if mode == "request_response" || mode == "server_stream" {
		return "text-or-sync"
	}
	return mode
}

// 组合绑定偏好、用途限制和可用模型，生成运行时计划，排序与重试由执行器接管。
func (s Settings) globalPlan(role string) *routePlan {
	g, b, req := s.GlobalRouting, s.Bindings[role], requirement(role)
	op := g.operation(role, req.Capability, b.Strategy)
	plan := &routePlan{router: globalRouterID, version: 1, role: role, global: g, prices: s.Usage.Prices, op: op}
	if b.Mode == "prefer" {
		plan.prefer = b.ModelID
	}
	order, manual := g.Orders[role]
	if manual {
		// 用户明确指定顺序后无需再把问题发给决策模型，直接按给定顺序构造候选。
		// This override replaces automatic scoring and conditional selection.
		// Do not send an excerpt to a classifier when the order is explicit.
		plan.op.Strategy = "priority"
		plan.op.Rules = nil
	}
	for _, m := range s.Profiles {
		if manual && m.ID != plan.prefer && !slices.Contains(order, m.ID) {
			continue
		}
		if !m.Supports(req.Capability) {
			continue
		}
		p, reason := s.globalCandidate(m, req, b)
		if p.ID == "" {
			plan.skips = append(plan.skips, m.Name+" · "+reason)
			continue
		}
		plan.members = append(plan.members, routeMember{RouteTarget: RouteTarget{Member: m.ID, Operation: p.operationID}, profile: p})
	}
	if len(plan.members) == 0 {
		return plan
	}
	// 先确定首选模型，再选择能沿用相同执行方式的备选项。评分相同时优先保留手动绑定。
	// Choose the leading candidate before filtering by execution family.
	// Stable ties in automatic mode preserve the manual binding.
	id := s.configuredID(role)
	if manual {
		slices.SortStableFunc(plan.members, func(a, b routeMember) int {
			return slices.Index(order, a.Member) - slices.Index(order, b.Member)
		})
		id = plan.prefer
	}
	if idx := slices.IndexFunc(plan.members, func(m routeMember) bool { return m.Member == id }); idx > 0 {
		chosen := plan.members[idx]
		copy(plan.members[1:idx+1], plan.members[:idx])
		plan.members[0] = chosen
	}
	first := plan.members[0].profile
	plan.op.Invocation = first.resolvedOperation.Invocation
	plan.members = slices.DeleteFunc(plan.members, func(m routeMember) bool {
		if invocationFamily(plan.op.Invocation) != invocationFamily(m.profile.resolvedOperation.Invocation) || role == "tools" && nativePlanningEnabled(first) != nativePlanningEnabled(m.profile) {
			plan.skips = append(plan.skips, m.profile.Name+" · 执行流程不同")
			return true
		}
		return false
	})
	if g.Classifier != "" && slices.ContainsFunc(plan.op.Rules, func(r RouteRule) bool { return !r.Disabled && r.Role == role && r.Label != "" }) {
		plan.classifier = s.globalClassifier()
		plan.op.Classifier = g.Classifier
	}
	return plan
}
