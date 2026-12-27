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

// GlobalRouting 直接引用模型库。按场景指定调用顺序，未指定则使用该用途绑定与显式规则。
type GlobalRouting struct {
	Enabled  bool     `json:"enabled"`
	Strategy string   `json:"strategy,omitempty"` // 兼容旧导出。仅 privacy 的服务白名单约束仍生效。
	Weights  []int    `json:"weights,omitempty"`
	Allowed  []string `json:"allowed,omitempty"`
	Excluded []string `json:"excluded,omitempty"`
	// 按数组顺序尝试。禁止根据价格、延迟或其他统计信息更换顺序。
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

func legacyStrategy(v string) bool {
	return slices.Contains([]string{"", "balanced", "quality", "latency", "cost", "free", "privacy", "custom"}, v)
}

// 旧配置没有 information。未单独指定时，完整继承记忆模型的绑定、路由顺序、规则和降级。
func (s Settings) followsMemory(role string) bool {
	if role != "information" {
		return false
	}
	b := s.Bindings[role]
	if b.ModelID != "" || b.RouterID != "" || b.Mode != "" {
		return false
	}
	if g := s.GlobalRouting; g != nil && g.Enabled {
		if _, ok := g.Orders[role]; ok {
			return false
		}
		for _, r := range g.Rules {
			if !r.Disabled && r.Role == role {
				return false
			}
		}
	}
	return true
}
func (s Settings) useGlobal(role string) bool {
	if s.followsMemory(role) {
		return s.useGlobal("memory")
	}
	b := s.Bindings[role]
	return s.GlobalRouting != nil && s.GlobalRouting.Enabled && role != "embedding" && b.RouterID == "" && (b.Mode == "" || b.Mode == "prefer")
}

func (s Settings) profileID(role string) string {
	if s.followsMemory(role) {
		return s.profileID("memory")
	}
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
	if s.followsMemory(role) {
		p, err := s.profileForRole("memory")
		if b := s.Bindings[role]; p.ID != "" {
			if b.Temperature != nil {
				p.Temperature = *b.Temperature
			}
			if b.MaxOutputTokens != nil {
				p.MaxOutputTokens = *b.MaxOutputTokens
			}
		}
		p.purpose = role
		return p, err
	}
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
		if !slices.Contains([]string{"", "prefer", "fixed", "off"}, b.Mode) || !legacyStrategy(b.Strategy) || b.Strategy == "privacy" {
			return fmt.Errorf("%s 的调度方式无效", role)
		}
		if b.Mode == "off" && (role == "chat" || role == "information" || role == "memory") {
			return fmt.Errorf("日常对话、信息提取和记忆整理需要可用模型")
		}
		if b.Mode == "prefer" && (b.ModelID == "" || role == "embedding") || b.Mode == "fixed" && b.ModelID == "" && b.RouterID == "" {
			return fmt.Errorf("%s 需要明确指定模型", role)
		}
		if b.Mode == "off" && (b.ModelID != "" || b.RouterID != "") {
			return fmt.Errorf("停用用途请先清除绑定")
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
	if !legacyStrategy(g.Strategy) || len(g.Rules) > 40 || len(g.Excluded) > 64 || len(g.Allowed) > 40 {
		return fmt.Errorf("全局策略无效或规则过多")
	}
	if g.Strategy == "privacy" && len(g.Allowed) == 0 {
		return fmt.Errorf("已启用服务白名单，请至少指定一个服务")
	}
	for _, id := range g.Allowed {
		if !slices.ContainsFunc(s.Endpoints, func(e ModelEndpoint) bool { return id == e.ID }) {
			return fmt.Errorf("允许的服务已删除，请更新全局路由")
		}
	}
	// Share the guards and validation limits used by local routers.
	if err := g.operation("chat", "chat").validateLimits(); err != nil {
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
		if s.useGlobal(role) && !s.unassignedGlobal(role) && len(s.globalPlan(role).members) == 0 {
			return fmt.Errorf("%s 没有兼容的全局候选，请检查模型能力、上下文和服务范围", diagnosisNames[role])
		}
	}
	return nil
}

func classifiable(cap string) bool {
	return slices.Contains([]string{"chat", "vision", "video_understanding", "rerank"}, cap)
}

// 从全局参数生成一次调用使用的路由操作，使全局和独立路由共用下游执行逻辑。
func (g GlobalRouting) operation(role, cap string) RouteOperation {
	o := RouteOperation{ID: role, Name: requirement(role).Name, Capability: cap, Strategy: "priority", Allowed: g.Allowed,
		Threshold: g.Threshold, ClassifierMS: g.ClassifierMS, ClassifierChars: g.ClassifierChars,
		Retry: g.Retry, AttemptMS: g.AttemptMS, TimeoutMS: g.TimeoutMS, Failures: g.Failures, Cooldown: g.Cooldown, Concurrency: g.Concurrency, RPM: g.RPM, LogDays: g.LogDays}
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

// 旧版允许没有绑定、完全依赖评分的用途。升级后保留未分配状态，让管理员能进入页面补选。
// 任何时候都不应从模型库擅自挑选一个模型代替缺失的绑定。
func (s Settings) unassignedGlobal(role string) bool {
	return s.useGlobal(role) && len(s.GlobalRouting.Orders[role]) == 0 && s.configuredID(role) == ""
}

// 全局计划只包含用户指定的目标。手动顺序优先于规则；没有顺序时，
// 只纳入功能绑定和明确配置的规则目标，新加入模型库的模型不会收到请求。
func (s Settings) globalPlan(role string) *routePlan {
	if s.followsMemory(role) {
		return s.globalPlan("memory")
	}
	g, b, req := s.GlobalRouting, s.Bindings[role], requirement(role)
	plan := &routePlan{router: globalRouterID, version: 1, role: role, global: g, op: g.operation(role, req.Capability)}
	ids := []string{}
	add := func(id string) {
		if id != "" && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	if b.Mode == "prefer" {
		plan.prefer = b.ModelID
		add(plan.prefer)
	}
	if order, manual := g.Orders[role]; manual {
		plan.op.Rules = nil
		for _, id := range order {
			add(id)
		}
	} else {
		plan.defaultMember = s.configuredID(role)
		add(plan.defaultMember)
		for _, rule := range g.Rules {
			if !rule.Disabled && rule.Role == role {
				add(rule.Member)
			}
		}
	}
	for _, id := range ids {
		i := slices.IndexFunc(s.Profiles, func(m Profile) bool { return m.ID == id })
		if i < 0 || !s.Profiles[i].Supports(req.Capability) {
			continue
		}
		m := s.Profiles[i]
		p, reason := s.globalCandidate(m, req, b)
		if p.ID == "" {
			plan.skips = append(plan.skips, m.Name+" · "+reason)
			continue
		}
		if len(plan.members) > 0 && !compatibleRouteInvocation(role, plan.members[0].profile, p) {
			plan.skips = append(plan.skips, m.Name+" · 执行流程不同")
			continue
		}
		plan.members = append(plan.members, routeMember{RouteTarget: RouteTarget{Member: m.ID, Operation: p.operationID}, profile: p})
	}
	if len(plan.members) == 0 {
		return plan
	}
	plan.op.Invocation = plan.members[0].profile.resolvedOperation.Invocation
	// 每个候选最多尝试一次。实时、异步或已输出的请求由执行层限制重试。
	plan.op.Attempts = len(plan.members)
	if len(plan.op.Rules) > 0 {
		plan.op.Attempts = min(plan.op.Attempts, 2) // 至多命中的目标和默认绑定。
	}
	if g.Classifier != "" && slices.ContainsFunc(plan.op.Rules, func(r RouteRule) bool { return !r.Disabled && r.Role == role && r.Label != "" }) {
		plan.classifier = s.globalClassifier()
		plan.op.Classifier = g.Classifier
	}
	return plan
}

func compatibleRouteInvocation(role string, first, other Profile) bool {
	return invocationFamily(first.resolvedOperation.Invocation) == invocationFamily(other.resolvedOperation.Invocation) &&
		(role != "tools" || nativePlanningEnabled(first) == nativePlanningEnabled(other))
}
