package companion

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Members live in the catalog snapshot, never in the ordinary model list.
// Published configs keep references to connections, not their credentials.
// ModelRouter 表示可独立引用的路由配置，和面向整个项目的 GlobalRouting 共用执行器。
type ModelRouter struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Enabled     bool           `json:"enabled"`
	Draft       RouterConfig   `json:"draft"`
	Versions    []RouterConfig `json:"versions,omitempty"`
	Active      int            `json:"active,omitempty"`
	Publish     bool           `json:"publish,omitempty"`
}
type RouterConfig struct {
	Version    int              `json:"version,omitempty"`
	Members    []Profile        `json:"members"`
	Operations []RouteOperation `json:"operations"`
}

// RouteOperation 把候选模型、匹配规则、重试条件及超时预算限制在某一项具体能力内。
type RouteOperation struct {
	ID              string        `json:"id"`
	Name            string        `json:"name"`
	Capability      string        `json:"capability"`
	Invocation      string        `json:"invocation"`
	Purposes        []string      `json:"purposes,omitempty"`
	Targets         []RouteTarget `json:"targets"`
	Strategy        string        `json:"strategy"`
	Rules           []RouteRule   `json:"rules,omitempty"`
	Classifier      string        `json:"classifier,omitempty"`
	Prompt          string        `json:"prompt,omitempty"`
	Threshold       float64       `json:"threshold,omitempty"`
	ClassifierMS    int           `json:"classifier_ms,omitempty"`
	ClassifierCost  *float64      `json:"classifier_cost,omitempty"`
	ClassifierChars int           `json:"classifier_chars,omitempty"`
	Allowed         []string      `json:"allowed,omitempty"`
	Temperature     *float64      `json:"temperature,omitempty"`
	MaxOutput       int           `json:"max_output,omitempty"`
	Sticky          bool          `json:"sticky,omitempty"`
	ValidateJSON    bool          `json:"validate_json,omitempty"`
	MaxCost         float64       `json:"max_cost,omitempty"`
	Attempts        int           `json:"attempts,omitempty"`
	Retry           []string      `json:"retry,omitempty"`
	RetrySame       int           `json:"retry_same,omitempty"`
	BackoffMS       int           `json:"backoff_ms,omitempty"`
	TimeoutMS       int           `json:"timeout_ms,omitempty"`
	AttemptMS       int           `json:"attempt_ms,omitempty"`
	Concurrency     int           `json:"concurrency,omitempty"`
	QueueMS         int           `json:"queue_ms,omitempty"`
	RPM             int           `json:"rpm,omitempty"`
	Failures        int           `json:"failures,omitempty"`
	Cooldown        int           `json:"cooldown,omitempty"`
	LogDays         int           `json:"log_days,omitempty"`
}
type RouteTarget struct {
	Member    string   `json:"member"`
	Operation string   `json:"operation"`
	Weight    int      `json:"weight,omitempty"`
	Cost      *float64 `json:"cost,omitempty"`
	Quality   int      `json:"quality,omitempty"`
}
type RouteRule struct {
	Disabled  bool   `json:"disabled,omitempty"`
	Role      string `json:"role,omitempty"`
	Contains  string `json:"contains,omitempty"`
	MinTokens int    `json:"min_tokens,omitempty"`
	Label     string `json:"label,omitempty"`
	Example   string `json:"example,omitempty"`
	Member    string `json:"member"`
}
type routeMember struct {
	RouteTarget
	profile Profile
}
type routePlan struct {
	global        *GlobalRouting
	prefer        string
	defaultMember string // 未指定调用顺序时，只有该绑定可作为规则未命中或失败时的默认目标。
	skips         []string
	role          string
	base          Profile
	router        string
	version       int
	op            RouteOperation
	members       []routeMember
	classifier    *Profile
}

func (r ModelRouter) activeConfig() *RouterConfig {
	for i := range r.Versions {
		if r.Versions[i].Version == r.Active {
			return &r.Versions[i]
		}
	}
	return nil
}

// 保存配置时处理路由版本，运行中的计划仍可按对应版本关联原始配置。
func (c *ModelCatalog) prepareRouterVersions() error {
	for i := range c.Routers {
		r := &c.Routers[i]
		if r.Draft.Members == nil {
			r.Draft.Members = []Profile{}
		}
		if r.Draft.Operations == nil {
			r.Draft.Operations = []RouteOperation{}
		}
		for j := range r.Draft.Operations {
			if r.Draft.Operations[j].Targets == nil {
				r.Draft.Operations[j].Targets = []RouteTarget{}
			}
		}
		if !r.Publish {
			continue
		}
		if !r.Enabled {
			return fmt.Errorf("请先启用路由再发布")
		}
		r.Publish = false
		var v RouterConfig
		data, err := json.Marshal(r.Draft)
		if err != nil {
			return err
		}
		if err = json.Unmarshal(data, &v); err != nil {
			return err
		}
		v.Version = 1
		if n := len(r.Versions); n > 0 {
			v.Version = r.Versions[n-1].Version + 1
		}
		r.Active = v.Version
		r.Versions = append(r.Versions, v)
		if len(r.Versions) > 5 {
			r.Versions = r.Versions[len(r.Versions)-5:]
		}
	}
	return nil
}

func (s Settings) routerBinding(role string) ModelBinding {
	b := s.Bindings[role]
	if b.RouterID == "" && b.ModelID == "" && (role == "information" || role == "summary" || role == "tools") {
		parent := "chat"
		if role == "information" || role == "summary" {
			parent = "memory"
		}
		ref := s.Bindings[parent]
		if ref.RouterID != "" {
			b.RouterID = ref.RouterID
			b.Operation = ref.Operation
			b.Invocation = ref.Invocation
		}
	}
	return b
}

// 校验路由标识及其与模型库的引用关系，防止递归路由和不兼容的用途绑定。
func (s Settings) validateRouters(ids map[string]bool) error {
	if len(s.Routers) > 32 {
		return fmt.Errorf("最多创建 32 个路由模型")
	}
	seen := maps.Clone(ids)
	for _, r := range s.Routers {
		if !profileIDPattern.MatchString(r.ID) || seen[r.ID] || !validLength(strings.TrimSpace(r.Name), 1, 64) || !validLength(r.Description, 0, 500) {
			return fmt.Errorf("请填写路由名称并使用独立的路由标识")
		}
		seen[r.ID] = true
		if len(r.Versions) > 5 || r.Active < 0 || r.Publish {
			return fmt.Errorf("路由版本无效，请通过管理后台发布")
		}
		prev := 0
		for _, v := range r.Versions {
			if v.Version <= prev || len(v.Members) == 0 || len(v.Operations) == 0 || len(v.Members) > 32 || len(v.Operations) > 24 {
				return fmt.Errorf("路由历史版本无效")
			}
			prev = v.Version
		}
		if len(r.Draft.Members) > 32 || len(r.Draft.Operations) > 24 {
			return fmt.Errorf("单个路由最多 32 个成员、24 个操作")
		}
		for _, m := range r.Draft.Members {
			if m.BaseURL != "" || m.APIKeyEnv != "" && !keyReferencePattern.MatchString(m.APIKeyEnv) {
				return fmt.Errorf("路由成员仅可引用已保存的服务，不能填写独立地址或密钥")
			}
		}
		if r.Active == 0 {
			continue
		}
		cfg := r.activeConfig()
		if cfg == nil || len(cfg.Operations) == 0 || len(cfg.Members) == 0 {
			return fmt.Errorf("%s 缺少已发布操作或成员", r.Name)
		}
		if !r.Enabled {
			continue
		}
		for _, m := range cfg.Members {
			if seen[routerMemberID(r.ID, m.ID)] {
				return fmt.Errorf("成员与现有模型用量标识冲突，请重建成员")
			}
			seen[routerMemberID(r.ID, m.ID)] = true
		}
		if err := s.validateRouteConfig(r.ID, *cfg); err != nil {
			return fmt.Errorf("路由 %s：%w", r.Name, err)
		}
		ids[r.ID] = true
	}
	for role, b := range s.Bindings {
		if b.RouterID != "" && b.ModelID != "" {
			return fmt.Errorf("%s 只能选择一个模型或路由", role)
		}
	}
	return nil
}

func (s Settings) validateRouteConfig(id string, cfg RouterConfig) error {
	if len(cfg.Members) == 0 || len(cfg.Members) > 32 || len(cfg.Operations) == 0 || len(cfg.Operations) > 24 {
		return fmt.Errorf("需要 1–32 个成员和 1–24 个操作")
	}
	sub := s
	sub.Endpoints = slices.Clone(s.Endpoints)
	sub.Profiles = slices.Clone(cfg.Members)
	for _, m := range sub.Profiles {
		if m.EndpointID == "" || len(m.Operations) == 0 {
			return fmt.Errorf("成员 %s 需要服务连接和操作", m.Name)
		}
	}
	// Resolve on an isolated copy: legacy endpoint defaults may modify operation maps.
	for i := range sub.Profiles {
		sub.Profiles[i].Operations = maps.Clone(sub.Profiles[i].Operations)
	}
	if err := sub.resolveEndpoints(); err != nil {
		return err
	}
	if err := sub.validateProfiles(); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, op := range cfg.Operations {
		if !profileIDPattern.MatchString(op.ID) || !validLength(strings.TrimSpace(op.Name), 1, 64) || seen[op.ID] {
			return fmt.Errorf("操作名称不能为空，操作标识须唯一")
		}
		seen[op.ID] = true
		if err := op.validate(); err != nil {
			return fmt.Errorf("%s：%w", op.Name, err)
		}
		plan, err := s.makeRoutePlan(id, cfg, op, ModelBinding{}, "")
		if err != nil {
			return fmt.Errorf("%s：%w", op.Name, err)
		}
		if len(plan.members) == 0 {
			return fmt.Errorf("%s 没有可用成员，请检查连接、预算和成员开关", op.Name)
		}
	}
	return nil
}

// 限制并发、请求频率和重试预算，保证一次上游请求不会无限放大下游调用。
func (o RouteOperation) validateLimits() error {
	if o.Attempts < 0 || o.Attempts > 8 || o.RetrySame < 0 || o.RetrySame > 3 || o.BackoffMS < 0 || o.BackoffMS > 30000 || o.TimeoutMS < 0 || o.TimeoutMS > 600000 || o.AttemptMS < 0 || o.AttemptMS > 600000 || o.Concurrency < 0 || o.Concurrency > 512 || o.QueueMS < 0 || o.QueueMS > 60000 || o.RPM < 0 || o.RPM > 100000 || o.Failures < 0 || o.Failures > 100 || o.Cooldown < 0 || o.Cooldown > 86400 || o.LogDays < 0 || o.LogDays > 90 {
		return fmt.Errorf("请检查超时、重试、限流与记录保留范围")
	}
	if !finite(o.Threshold) || o.Threshold < 0 || o.Threshold > 1 || o.ClassifierMS < 0 || o.ClassifierMS > 60000 || o.ClassifierChars < 0 || o.ClassifierChars > 8000 || !validLength(o.Prompt, 0, 3000) || !finite(o.MaxCost) || o.MaxCost < 0 || o.MaxOutput < 0 || o.MaxOutput > 2000000 || o.Temperature != nil && (!finite(*o.Temperature) || *o.Temperature < 0 || *o.Temperature > 2) || o.ClassifierCost != nil && (!finite(*o.ClassifierCost) || *o.ClassifierCost < 0) {
		return fmt.Errorf("请检查分类器、生成参数与费用")
	}
	for _, code := range o.Retry {
		if !slices.Contains([]string{"rate_limit", "timeout", "unavailable", "invalid"}, code) {
			return fmt.Errorf("未知的重试条件")
		}
	}
	return nil
}
func (o RouteOperation) validate() error {
	if !slices.Contains([]string{"priority", "weighted", "round_robin", "least_busy", "latency", "quality", "cost", "fit"}, o.Strategy) {
		return fmt.Errorf("选模策略无效")
	}
	if len(o.Targets) == 0 || len(o.Targets) > 32 || len(o.Rules) > 40 || o.Invocation == "" {
		return fmt.Errorf("请选择成员和调用方式，规则最多 40 条")
	}
	if err := o.validateLimits(); err != nil {
		return err
	}
	for _, role := range o.Purposes {
		if !slices.Contains(modelRoles, role) || roleCapability(role) != o.Capability || purposeInvocationIssue(role, o.Invocation) != nil {
			return fmt.Errorf("不兼容的用途 %s", role)
		}
	}
	members := map[string]bool{}
	for _, t := range o.Targets {
		if members[t.Member] || t.Weight < 0 || t.Weight > 10000 || t.Quality < 0 || t.Quality > 100 || t.Cost != nil && (!finite(*t.Cost) || *t.Cost < 0) {
			return fmt.Errorf("请检查重复成员、权重、质量或价格")
		}
		members[t.Member] = true
	}
	labels := 0
	for _, r := range o.Rules {
		if !members[r.Member] || r.Role != "" && (!slices.Contains(modelRoles, r.Role) || roleCapability(r.Role) != o.Capability) || r.MinTokens < 0 || r.MinTokens > 2000000 || !validLength(r.Label, 0, 60) || !validLength(r.Contains, 0, 160) || !validLength(r.Example, 0, 300) {
			return fmt.Errorf("规则指向无效成员或条件")
		}
		if r.Label != "" && !r.Disabled {
			labels++
		}
	}
	if o.Classifier != "" && (labels == 0 || !slices.Contains([]string{"chat", "vision", "video_understanding", "rerank"}, o.Capability)) {
		return fmt.Errorf("语义分类需要文本请求和至少一条已启用的标签规则")
	}
	if o.ValidateJSON && o.Capability != "chat" {
		return fmt.Errorf("JSON 校验仅适用于文本操作")
	}
	if o.Capability == "embedding" && len(o.Targets) > 1 {
		return fmt.Errorf("为保持记忆向量空间一致，每个向量操作只能选择一个成员")
	}
	return nil
}

// 将保存的配置解析为可执行候选。计划固定本次使用的模型和参数，实际可用性在调用时再检查。
func (s Settings) makeRoutePlan(id string, cfg RouterConfig, o RouteOperation, b ModelBinding, role string) (*routePlan, error) {
	plan := &routePlan{role: role, router: id, version: cfg.Version, op: o}
	resolve := func(mid, key, mode, cap string) (Profile, error) {
		for _, m := range cfg.Members {
			if m.ID != mid {
				continue
			}
			op, ok := m.Operations[key]
			if !ok || op.Capability != cap {
				return Profile{}, fmt.Errorf("成员 %s 的操作不匹配", m.Name)
			}
			m.connections = map[string]ModelEndpoint{}
			for _, e := range s.Endpoints {
				m.connections[e.ID] = e
			}
			if len(s.Profiles) > 0 {
				m.adapters = s.Profiles[0].adapters
			}
			m.selectedOperation = key
			m.selectedInvocation = mode
			m.purpose = role
			m.Capabilities = []string{cap}
			if m.ContextWindow == 0 {
				m.ContextWindow = 32768
			}
			if m.EmbeddingVersion == "" {
				m.EmbeddingVersion = "1"
			}
			p, err := m.forOperation(cap)
			if err != nil {
				return Profile{}, err
			}
			p.ID = routerMemberID(id, mid)
			return p, nil
		}
		return Profile{}, fmt.Errorf("未找到路由成员 %s", mid)
	}
	allowed := func(p Profile) bool { return len(o.Allowed) == 0 || slices.Contains(o.Allowed, p.EndpointID) }
	for _, t := range o.Targets {
		p, err := resolve(t.Member, t.Operation, o.Invocation, o.Capability)
		if err != nil {
			return nil, err
		}
		if o.Temperature != nil {
			p.Temperature = *o.Temperature
		}
		if o.MaxOutput > 0 {
			p.MaxOutputTokens = o.MaxOutput
		}
		if b.Temperature != nil {
			p.Temperature = *b.Temperature
		}
		if b.MaxOutputTokens != nil {
			p.MaxOutputTokens = *b.MaxOutputTokens
		}
		if p.MaxOutputTokens >= p.ContextWindow || p.MaxOutputTokens < 0 || p.Temperature < 0 || p.Temperature > 2 {
			return nil, fmt.Errorf("成员 %s 的输出上限或温度无效", p.Name)
		}
		reason := ""
		switch {
		case !allowed(p):
			reason = "连接未授权"
		case !p.Enabled:
			reason = "成员或连接已停用"
		case p.BaseURL == "" || p.missingModelIdentifier():
			reason = "地址或模型 ID 不完整"
		case o.MaxCost > 0 && t.Cost == nil:
			reason = "价格未知"
		case o.MaxCost > 0 && *t.Cost > o.MaxCost:
			reason = "超出单次预算"
		}
		if reason != "" {
			plan.skips = append(plan.skips, p.Name+" · "+reason)
			continue
		}
		if o.Capability == "chat" && len(plan.members) > 0 && nativePlanningEnabled(p) != nativePlanningEnabled(plan.members[0].profile) {
			return nil, fmt.Errorf("同一文本操作的成员须使用相同的原生工具调用设置")
		}
		plan.members = append(plan.members, routeMember{t, p})
	}
	if o.Classifier != "" {
		mid, key, _ := strings.Cut(o.Classifier, ".")
		var capability string
		for _, m := range cfg.Members {
			if m.ID == mid {
				capability = m.Operations[key].Capability
			}
		}
		if capability != "chat" && capability != "embedding" {
			return nil, fmt.Errorf("分类器须选择完整响应的文字或向量操作")
		}
		judge, err := resolve(mid, key, "request_response", capability)
		if err != nil {
			return nil, err
		}
		if !allowed(judge) || !judge.Enabled || judge.BaseURL == "" || judge.missingModelIdentifier() {
			return nil, fmt.Errorf("分类器停用、配置不完整或超出允许的服务范围")
		}
		if o.MaxCost > 0 && o.ClassifierCost == nil {
			return nil, fmt.Errorf("设置单次预算后需要填写分类器预估费用")
		}
		judge.purpose = "router_classifier"
		plan.classifier = &judge
	}
	return plan, nil
}

// 为业务层提供与普通模型一致的入口，使上层可按用途调用而无需感知成员选择过程。
func (s Settings) routerProfile(role string, b ModelBinding) (Profile, error) {
	for _, r := range s.Routers {
		if r.ID != b.RouterID || !r.Enabled {
			continue
		}
		cfg := r.activeConfig()
		if cfg == nil {
			break
		}
		for _, op := range cfg.Operations {
			if op.ID != b.Operation || op.Capability != roleCapability(role) || b.Invocation != op.Invocation {
				continue
			}
			if len(op.Purposes) > 0 && !slices.Contains(op.Purposes, role) {
				return Profile{}, fmt.Errorf("路由操作不接受 %s 用途，请单独绑定或调整路由的允许用途", role)
			}
			if err := purposeInvocationIssue(role, op.Invocation); err != nil {
				return Profile{}, err
			}
			plan, err := s.makeRoutePlan(r.ID, *cfg, op, b, role)
			if err != nil {
				return Profile{}, err
			}
			if len(plan.members) == 0 {
				break
			}
			// Non-executing capability inspection and prompt budgeting never run a classifier.
			return plan.placeholder(r.Name), nil
		}
	}
	return Profile{}, fmt.Errorf("路由未发布、已停用或操作不兼容，请先调整功能模型绑定")
}

func routerMemberID(router, member string) string {
	return "rm-" + digest([]byte(router + "/" + member))[:24]
}

// Diagnostics can exercise a published private member explicitly. It never
// enters the ordinary binding list, and draft edits cannot change this test.
func (s Settings) diagnosticProfiles() []Profile {
	profiles := slices.Clone(s.Profiles)
	for _, router := range s.Routers {
		cfg := router.activeConfig()
		if !router.Enabled || cfg == nil {
			continue
		}
		for _, m := range cfg.Members {
			if !m.Enabled {
				continue
			}
			m.ID = routerMemberID(router.ID, m.ID)
			if len(s.Profiles) > 0 {
				m.adapters = s.Profiles[0].adapters
			}
			m.Capabilities = nil
			for _, op := range m.Operations {
				m.Capabilities = append(m.Capabilities, op.Capability)
			}
			profiles = append(profiles, m)
		}
	}
	return profiles
}
