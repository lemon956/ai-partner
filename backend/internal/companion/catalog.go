package companion

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// ModelEndpoint 维护同一服务的公共连接参数，模型通过端点标识复用这些信息。
type ModelEndpoint struct {
	Billing   *BillingSource    `json:"billing,omitempty"`
	Auth      *EndpointAuth     `json:"auth,omitempty"`
	Headers   map[string]string `json:"headers,omitempty"`
	Query     map[string]string `json:"query,omitempty"`
	Paths     map[string]string `json:"paths,omitempty"`
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Adapter   string            `json:"adapter"`
	BaseURL   string            `json:"base_url"`
	APIKeyEnv string            `json:"api_key_env"`
	Enabled   bool              `json:"enabled"`
}

func (e *ModelEndpoint) UnmarshalJSON(data []byte) error {
	type plain ModelEndpoint
	value := plain{Enabled: true, Adapter: "compatible"}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&value); err != nil {
		return err
	}
	*e = ModelEndpoint(value)
	return nil
}

// 把端点参数展开到实际调用配置，减少同一服务下每个模型重复保存地址和认证信息。
func (s *Settings) resolveEndpoints() error {
	adapters, err := resolveCompatibilities(s.ProtocolCompatibilities)
	if err != nil {
		return err
	}
	endpoints := map[string]ModelEndpoint{}
	for i := range s.Endpoints {
		e := &s.Endpoints[i]
		e.ID = strings.TrimSpace(e.ID)
		e.Name = strings.TrimSpace(e.Name)
		e.BaseURL = strings.TrimRight(strings.TrimSpace(e.BaseURL), "/")
		if !profileIDPattern.MatchString(e.ID) || endpoints[e.ID].ID != "" || !validLength(e.Name, 1, 64) || !validAdapter(e.Adapter) {
			return errors.New("API 连接标识、名称或协议无效")
		}
		if err := validateBilling(*e); err != nil {
			return err
		}
		if err := validateAPIPaths(e.Paths); err != nil {
			return err
		}
		if err := validateEndpointAuth(*e); err != nil {
			return err
		}
		if e.APIKeyEnv != "" && !keyReferencePattern.MatchString(e.APIKeyEnv) {
			return errors.New("API 密钥引用须以 PARTNER_MODEL_ 开头")
		}
		if e.BaseURL != "" {
			u, err := url.Parse(e.BaseURL)
			if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
				return errors.New("API 根地址须为不含凭据的 HTTP(S) 地址")
			}
		}
		endpoints[e.ID] = *e
	}
	for i := range s.Profiles {
		p := &s.Profiles[i]
		if err := validateTargets(*p); err != nil {
			return err
		}
		p.connections = endpoints
		p.adapters = adapters
		if p.EndpointID != "" {
			e, ok := endpoints[p.EndpointID]
			if !ok {
				return errors.New("模型引用了不存在的 API 连接")
			}
			p.Adapter, p.BaseURL, p.APIKeyEnv = e.Adapter, e.BaseURL, e.APIKeyEnv
			p.Paths = e.Paths
			p.auth = e.Auth
			if e.Auth != nil {
				p.APIKeyEnv = e.Auth.SecretRef
				if e.Auth.Type == "none" {
					p.APIKeyEnv = ""
				}
			}
			p.connectionHeaders = e.Headers
			p.connectionQuery = e.Query
		}
		if len(p.Operations) > 0 {
			p.Capabilities = []string{}
			for _, id := range p.operationIDs() {
				op := p.Operations[id]
				if op.EndpointID == "" {
					op.EndpointID = p.EndpointID
					p.Operations[id] = op
				}
				if !containsString(p.Capabilities, op.Capability) {
					p.Capabilities = append(p.Capabilities, op.Capability)
				}
			}
		}
	}
	return nil
}

// ModelBinding 描述功能用途和模型间的选择关系，切换用途绑定无需重新创建模型。
type ModelBinding struct {
	Mode            string   `json:"mode,omitempty"`
	Strategy        string   `json:"strategy,omitempty"`
	RouterID        string   `json:"router_id,omitempty"`
	Invocation      string   `json:"invocation,omitempty"`
	Operation       string   `json:"operation,omitempty"`
	ModelID         string   `json:"model_id"`
	Temperature     *float64 `json:"temperature,omitempty"`
	MaxOutputTokens *int     `json:"max_output_tokens,omitempty"`
}
type ModelCatalog struct {
	GlobalRouting           *GlobalRouting          `json:"global_routing,omitempty"`
	RouterMemberIDs         map[string]string       `json:"router_member_ids,omitempty"`
	Routers                 []ModelRouter           `json:"routers"`
	ProtocolCompatibilities []ProtocolCompatibility `json:"protocol_compatibilities,omitempty"`
	Revision                int64                   `json:"revision"`
	Endpoints               []ModelEndpoint         `json:"endpoints"`
	Models                  []Profile               `json:"models"`
	Bindings                map[string]ModelBinding `json:"bindings"`
}

var modelRoles = func() []string {
	roles := make([]string, 0, len(modelRequirements))
	for _, r := range modelRequirements {
		roles = append(roles, r.Role)
	}
	return roles
}()

func roleCapability(role string) string {
	for _, r := range modelRequirements {
		if r.Role == role {
			return r.Capability
		}
	}
	return role
}

// 把旧设置里的模型信息整理成独立目录，为首次初始化提供数据。
func catalogFromSettings(s Settings) ModelCatalog {
	c := ModelCatalog{GlobalRouting: s.GlobalRouting, Routers: s.Routers, ProtocolCompatibilities: s.ProtocolCompatibilities, Endpoints: append([]ModelEndpoint{}, s.Endpoints...), Models: append([]Profile{}, s.Profiles...), Bindings: map[string]ModelBinding{}}
	for i := range c.Models {
		p := &c.Models[i]
		if p.EndpointID == "" {
			paths, _ := json.Marshal(p.Paths)
			endpointID := "api-" + digest([]byte(p.Adapter + "\x00" + p.BaseURL + "\x00" + p.APIKeyEnv + "\x00" + string(paths)))[:16]
			for _, e := range c.Endpoints {
				ePaths, _ := json.Marshal(e.Paths)
				if e.Adapter == p.Adapter && e.BaseURL == p.BaseURL && e.APIKeyEnv == p.APIKeyEnv && string(paths) == string(ePaths) {
					endpointID = e.ID
					break
				}
			}
			found := false
			for _, e := range c.Endpoints {
				found = found || e.ID == endpointID
			}
			if !found {
				name := []rune(p.Name)
				if len(name) > 60 {
					name = name[:60]
				}
				c.Endpoints = append(c.Endpoints, ModelEndpoint{ID: endpointID, Name: string(name) + " API", Adapter: p.Adapter, BaseURL: p.BaseURL, APIKeyEnv: p.APIKeyEnv, Paths: p.Paths, Enabled: true})
			}
			p.EndpointID = endpointID
		}
	}
	for _, role := range modelRoles {
		if b, ok := s.Bindings[role]; ok {
			c.Bindings[role] = b
		} else {
			if role == "information" || s.routerBinding(role).RouterID != "" {
				c.Bindings[role] = ModelBinding{}
			} else {
				c.Bindings[role] = ModelBinding{ModelID: s.configuredID(role)}
			}
			if role == "memory" || role == "summary" || role == "tools" {
				temperature := .1
				b = c.Bindings[role]
				b.Temperature = &temperature
				c.Bindings[role] = b
			}
		}
	}
	return c
}

func (c ModelCatalog) apply(s Settings) Settings {
	s.ProtocolCompatibilities = c.ProtocolCompatibilities
	s.Bindings = c.Bindings
	s.Routers = c.Routers
	s.GlobalRouting = c.GlobalRouting
	s.Endpoints, s.Profiles = c.Endpoints, append([]Profile{}, c.Models...)
	s.ChatProfileID = c.Bindings["chat"].ModelID
	s.MemoryProfileID = c.Bindings["memory"].ModelID
	s.SummaryProfileID = c.Bindings["summary"].ModelID
	s.VisionProfileID = c.Bindings["vision"].ModelID
	s.STTProfileID = c.Bindings["stt"].ModelID
	s.TTSProfileID = c.Bindings["tts"].ModelID
	s.EmbeddingProfileID = c.Bindings["embedding"].ModelID
	s.RerankProfileID = c.Bindings["rerank"].ModelID
	_ = s.resolveEndpoints()
	return s
}

// 同时检查目录内部的标识、引用和能力约束，防止保存后留下无法解析的用途。
func (c *ModelCatalog) validate() error {
	if err := c.prepareRouterVersions(); err != nil {
		return err
	}
	if data, err := json.Marshal(c); err != nil || len(data) > 3<<20 {
		return errors.New("模型目录超过 3 MiB，请减少路由或成员数量")
	}
	// Old exports may contain this retired role. Preserve their usable models.
	delete(c.Bindings, "model_planner")
	if len(c.Endpoints) < 1 || len(c.Endpoints) > 40 {
		return errors.New("请维护 1 到 40 个 API 连接")
	}
	known := map[string]bool{}
	for _, r := range modelRoles {
		known[r] = true
	}
	for role, b := range c.Bindings {
		if !known[role] {
			return errors.New("未知的模型用途")
		}
		if b.Temperature != nil && (!finite(*b.Temperature)) {
			return errors.New("用途温度须为有限数值")
		}
		if b.MaxOutputTokens != nil && (*b.MaxOutputTokens < 0) {
			return errors.New("用途输出上限不能为负数")
		}
	}
	for i := range c.Endpoints {
		migrateEndpointAuth(&c.Endpoints[i])
	}
	s := c.apply(DefaultSettings())
	if err := s.resolveEndpoints(); err != nil {
		return err
	}
	for i := range s.Profiles {
		migrateModelOperations(&s.Profiles[i])
	}
	if err := s.resolveEndpoints(); err != nil {
		return err
	}
	if err := s.Validate(); err != nil {
		return err
	}
	for _, profile := range s.Profiles {
		if len(profile.Operations) == 0 && profile.Supports("stt") {
			if err := validateSpeechConfiguration(profile); err != nil {
				return err
			}
		}
	}
	for role, b := range c.Bindings {
		if b.ModelID == "" {
			continue
		}
		for _, p := range s.Profiles {
			if p.ID == b.ModelID {
				p.selectedInvocation = b.Invocation
				id, _, err := p.operationFor(roleCapability(role), b.Operation)
				if err != nil {
					return fmt.Errorf("%s：%w", role, err)
				}
				b.Operation = id
				if effective, _ := s.configuredProfile(role); effective.resolvedOperation != nil {
					b.Invocation = effective.resolvedOperation.Invocation
				}
				c.Bindings[role] = b
			}
		}
	}
	for _, role := range modelRoles {
		p := s.Profile(role)
		if p.ID == "" {
			continue
		}
		for _, e := range c.Endpoints {
			if e.ID == p.EndpointID && !e.Enabled {
				return fmt.Errorf("%s 正在引用已停用 API，请先替换功能模型", role)
			}
		}
	}
	c.Models = s.Profiles
	return nil
}

// BootstrapCatalog 在目录尚未建立时初始化模型数据，后续读取以已保存的版本为准。
func (s *Store) BootstrapCatalog(ctx context.Context, settings Settings) error {
	var exists bool
	if err := s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM model_catalog_meta)").Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	c := catalogFromSettings(settings)
	if err := c.validate(); err != nil {
		return err
	}
	return s.transaction(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(73916022)"); err != nil {
			return err
		}
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM model_catalog_meta)").Scan(&exists); err != nil {
			return err
		}
		if exists {
			return nil
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO model_catalog_meta(id,revision) VALUES(1,1)"); err != nil {
			return err
		}
		return writeCatalog(ctx, tx, c)
	})
}

func writeCatalog(ctx context.Context, tx *sql.Tx, c ModelCatalog) error {
	// Routing policy and model references share the catalog revision and transaction.
	if _, err := tx.ExecContext(ctx, "UPDATE model_catalog_meta SET global_routing=$1 WHERE id=1", string(mustJSON(c.GlobalRouting))); err != nil {
		return err
	}
	for _, table := range []string{"model_bindings", "model_routers", "models", "model_endpoints", "protocol_compatibilities"} {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+table); err != nil {
			return err
		}
	}
	for _, entry := range c.ProtocolCompatibilities {
		data, _ := json.Marshal(entry)
		if _, err := tx.ExecContext(ctx, "INSERT INTO protocol_compatibilities(id,value) VALUES($1,$2)", entry.ID, string(data)); err != nil {
			return err
		}
	}
	for _, e := range c.Endpoints {
		data, _ := json.Marshal(e)
		if _, err := tx.ExecContext(ctx, "INSERT INTO model_endpoints(id,value) VALUES($1,$2)", e.ID, string(data)); err != nil {
			return err
		}
	}
	for _, p := range c.Models {
		p.BaseURL, p.APIKeyEnv = "", ""
		p.Paths = nil
		data, _ := json.Marshal(p)
		if _, err := tx.ExecContext(ctx, "INSERT INTO models(id,endpoint_id,value) VALUES($1,$2,$3)", p.ID, p.EndpointID, string(data)); err != nil {
			return err
		}
	}
	for _, router := range c.Routers {
		data, err := json.Marshal(router)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO model_routers(id,value) VALUES($1,$2)", router.ID, string(data)); err != nil {
			return err
		}
	}
	for _, role := range modelRoles {
		b := c.Bindings[role]
		data, _ := json.Marshal(b)
		if _, err := tx.ExecContext(ctx, `INSERT INTO purpose_binding_versions(role,binding_hash) VALUES($1,$2)
		 ON CONFLICT(role) DO UPDATE SET revision=purpose_binding_versions.revision+1,binding_hash=EXCLUDED.binding_hash
		 WHERE purpose_binding_versions.binding_hash<>EXCLUDED.binding_hash`, role, digest(data)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO model_bindings(role,model_id,parameters,router_id) VALUES($1,NULLIF($2,''),$3,NULLIF($4,''))", role, b.ModelID, string(data), b.RouterID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) Catalog(ctx context.Context) (*ModelCatalog, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	c, err := readCatalogTx(ctx, tx)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return c, nil
}

// 通过同一个事务读取目录各部分，避免并发编辑时拼出不同版本的端点和绑定。
func readCatalogTx(ctx context.Context, tx *sql.Tx) (*ModelCatalog, error) {
	c := &ModelCatalog{Routers: []ModelRouter{}, Endpoints: []ModelEndpoint{}, Models: []Profile{}, Bindings: map[string]ModelBinding{}}
	var policy []byte
	err := tx.QueryRowContext(ctx, "SELECT revision,global_routing FROM model_catalog_meta WHERE id=1").Scan(&c.Revision, &policy)
	if err == nil && len(policy) > 0 {
		err = json.Unmarshal(policy, &c.GlobalRouting)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	for _, table := range []string{"protocol_compatibilities", "model_endpoints", "models", "model_routers", "model_bindings"} {
		column := "value"
		if table == "model_bindings" {
			column = "parameters"
		}
		order := "id"
		if table == "model_bindings" {
			order = "role"
		}
		rows, err := tx.QueryContext(ctx, "SELECT "+order+","+column+" FROM "+table+" ORDER BY "+order)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var id string
			var raw []byte
			if err := rows.Scan(&id, &raw); err != nil {
				rows.Close()
				return nil, err
			}
			switch table {
			case "protocol_compatibilities":
				var profile ProtocolCompatibility
				err = json.Unmarshal(raw, &profile)
				c.ProtocolCompatibilities = append(c.ProtocolCompatibilities, profile)
			case "model_endpoints":
				var e ModelEndpoint
				err = json.Unmarshal(raw, &e)
				c.Endpoints = append(c.Endpoints, e)
			case "models":
				var p Profile
				err = json.Unmarshal(raw, &p)
				c.Models = append(c.Models, p)
			case "model_routers":
				var router ModelRouter
				err = json.Unmarshal(raw, &router)
				c.Routers = append(c.Routers, router)
			case "model_bindings":
				var b ModelBinding
				err = json.Unmarshal(raw, &b)
				c.Bindings[id] = b
			}
			if err != nil {
				rows.Close()
				return nil, err
			}
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, err
		}
	}
	return c, nil
}

// SaveCatalog 负责版本冲突处理和目录的事务写入，调用方应携带读取时拿到的版本。
func (s *Store) SaveCatalog(ctx context.Context, c ModelCatalog) error {
	if err := c.validate(); err != nil {
		return err
	}
	return s.transaction(ctx, func(tx *sql.Tx) error {
		return saveCatalogTx(ctx, tx, c)
	})
}

// 调用方先校验目录。版本检查和写入共用数据库事务，方便接入流程在提交前保存密钥。
func saveCatalogTx(ctx context.Context, tx *sql.Tx, c ModelCatalog) error {
	var rev int64
	if err := tx.QueryRowContext(ctx, "SELECT revision FROM model_catalog_meta WHERE id=1 FOR UPDATE").Scan(&rev); err != nil {
		return err
	}
	if c.Revision != rev {
		return ConfigConflictError{}
	}
	if err := writeCatalog(ctx, tx, c); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, "UPDATE model_catalog_meta SET revision=revision+1 WHERE id=1")
	return err
}

func (s Settings) applyBinding(role string, b ModelBinding) Profile {
	p := s.Profile(role)
	if b.Temperature != nil {
		p.Temperature = *b.Temperature
	}
	if b.MaxOutputTokens != nil {
		p.MaxOutputTokens = *b.MaxOutputTokens
	}
	return p
}

func (p *MemoryPolicy) UnmarshalJSON(data []byte) error {
	type plain MemoryPolicy
	v := plain(DefaultSettings().Memory)
	// 未写入策略名的历史报告沿用当时的默认值。只有活动配置会在 Validate 时升级。
	v.RetrievalStrategy = ""
	// 旧版本省略值为 false 的字段。仅全新安装使用开启默认值。
	v.EnhancedVectors, v.QueryRewrite = false, false
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&v); err != nil {
		return err
	}
	// 同一结构也用于已归档的评测，保留当时的实际轮数。正式设置由 Settings.Validate 统一覆盖。
	*p = MemoryPolicy(v)
	return nil
}

const unifiedRecall = "unified"

func (p *MemoryPolicy) Validate() error {
	switch p.RetrievalStrategy {
	case "classic":
		// 旧策略会忽略这些开关。迁移时保留原有的实际调用范围，避免首次启动就触发付费补算。
		p.ExtraVectors, p.SemanticFacets, p.QueryRewrite, p.EnhancedVectors = false, false, false, false
	case "expanded", "contextual":
		p.QueryRewrite = false
	case "", "adaptive", unifiedRecall:
	default:
		return fmt.Errorf("记忆召回策略无效")
	}
	p.EnhancedVectors = p.EnhancedVectors || p.SemanticFacets || p.ExtraVectors
	p.SemanticFacets, p.ExtraVectors = false, false
	p.RetrievalStrategy = unifiedRecall
	if p.ExtractionInterval == 0 {
		p.ExtractionInterval = chatExtractionTurns
	}
	if p.ContextTokens == 0 {
		p.ContextTokens = 20000
	}
	if p.DecayBeta == 0 {
		p.DecayBeta = .6
	}
	if p.EventStabilityDays == 0 {
		p.EventStabilityDays = 90
	}
	if p.MinimumConfidence == 0 {
		p.MinimumConfidence = .75
	}
	if (p.ExtractionInterval != 1 && (p.ExtractionInterval < 3 || p.ExtractionInterval > 5)) || p.ContextTokens < 512 || p.ContextTokens > 100000 || !finite(p.DecayBeta) || p.DecayBeta <= 0 || p.DecayBeta > 3 || !finite(p.EventStabilityDays) || p.EventStabilityDays < 1 || p.EventStabilityDays > 36500 || !finite(p.MinimumConfidence) || p.MinimumConfidence < .5 || p.MinimumConfidence > 1 || !finite(p.RecallThreshold) || p.RecallThreshold < 0 || p.RecallThreshold > 1 {
		return errors.New("请检查记忆整理周期、上下文预算、置信度与衰减参数")
	}
	return nil
}
