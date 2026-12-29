package companion

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

type arkModelMetadata struct {
	ID              string                     `json:"id"`
	Name            string                     `json:"name"`
	Domain          string                     `json:"domain"`
	Status          string                     `json:"status"`
	ContextWindow   int                        `json:"context_window"`
	MaxOutputTokens int                        `json:"max_output_tokens"`
	APIs            map[string]json.RawMessage `json:"api_supported"`
	Modalities      struct {
		Input  []string `json:"input_modalities"`
		Output []string `json:"output_modalities"`
	} `json:"modalities"`
	TokenLimits struct {
		Context int `json:"context_window"`
		Output  int `json:"max_output_token_length"`
	} `json:"token_limits"`
	Features struct {
		Structured *struct {
			Object bool `json:"json_object"`
			Schema bool `json:"json_schema"`
		} `json:"structured_outputs"`
	} `json:"features"`
}
type arkCandidate struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Domain          string   `json:"domain"`
	Status          string   `json:"status"`
	Capabilities    []string `json:"capabilities"`
	ContextWindow   int      `json:"context_window"`
	MaxOutputTokens int      `json:"max_output_tokens"`
	AlreadyAdded    bool     `json:"already_added"`
	Addable         bool     `json:"addable"`
	Reason          string   `json:"reason"`
	Permission      string   `json:"permission"`
}
type arkDiscovery struct {
	ID           string         `json:"discovery_id"`
	EndpointID   string         `json:"endpoint_id"`
	Revision     int64          `json:"revision"`
	Models       []arkCandidate `json:"models"`
	Truncated    bool           `json:"truncated"`
	NewEndpoint  bool           `json:"new_endpoint,omitempty"`
	EndpointName string         `json:"endpoint_name"`
	planned      ModelEndpoint
	fileRevision string
	expires      time.Time
	fingerprint  string
	profiles     map[string]Profile
}

func arkConnection(e ModelEndpoint) bool {
	u, _ := url.Parse(e.BaseURL)
	return e.Adapter == "volcengine_ark" || u != nil && u.Hostname() == "ark.cn-beijing.volces.com"
}
func arkCredential(e ModelEndpoint, p *CompatibleProvider) (string, error) {
	ref := e.APIKeyEnv
	if e.Auth != nil {
		if e.Auth.Type != "bearer" {
			return "", errors.New("火山模型目录需要 Bearer API Key，请检查连接鉴权方式")
		}
		ref = e.Auth.SecretRef
	}
	key := strings.TrimSpace(p.resolveCredential(ref))
	if key == "" {
		return "", errors.New("请先在服务连接中填写并保存火山方舟 API Key")
	}
	return key, nil
}
func arkFingerprint(e ModelEndpoint, key string) string {
	return digest(append(mustJSON(e), []byte(key)...))
}
func arkAPIEnabled(v json.RawMessage) bool {
	var b bool
	if json.Unmarshal(v, &b) == nil {
		return b
	}
	var o struct {
		Enabled bool `json:"enabled"`
	}
	return json.Unmarshal(v, &o) == nil && o.Enabled
}

// 根据方舟返回的模型元数据推断可配置的能力和调用参数，作为导入前的候选项。
func arkCandidateProfile(v arkModelMetadata, e ModelEndpoint) (arkCandidate, Profile) {
	c := arkCandidate{ID: v.ID, Name: v.Name, Domain: v.Domain, Status: v.Status, Capabilities: []string{}, Permission: "unverified"}
	if c.Name == "" {
		c.Name = v.ID
	}
	p := DefaultSettings().Profiles[0]
	p.ID = "ark-" + digest([]byte(e.ID + "\x00" + v.ID))[:24]
	p.Name = boundedText(c.Name, 64)
	p.Model = v.ID
	p.EndpointID = e.ID
	p.Adapter = "explicit"
	p.APIKeyEnv = ""
	p.BaseURL = ""
	p.Capabilities = []string{}
	p.Operations = map[string]ModelOperation{}
	p.CapabilitySource = "api"
	p.Kind = "generation"
	if !validLength(strings.TrimSpace(v.ID), 1, 200) || strings.ContainsAny(v.ID, "\r\n\t") {
		c.Reason = "模型标识无效"
		return c, p
	}
	if v.Status != "" && v.Status != "Published" && v.Status != "Retiring" {
		c.Reason = "模型当前未处于可用生命周期"
		return c, p
	}
	add := func(cap, protocol, invocation string) {
		if containsString(p.Capabilities, cap) {
			return
		}
		p.Capabilities = append(p.Capabilities, cap)
		p.Operations[cap] = ModelOperation{Capability: cap, Protocol: protocol, Version: 1, Invocation: invocation, EndpointID: e.ID, Parameters: OperationParameters{ModelID: v.ID}}
	}
	for name, enabled := range v.APIs {
		if !arkAPIEnabled(enabled) {
			continue
		}
		name = strings.NewReplacer("/", "", "_", "", "-", "", ".", "", " ", "").Replace(strings.ToLower(name))
		switch name {
		case "chatcompletions", "chatcompletion":
			add("chat", "openai.chat_completions", "server_stream")
			if containsString(v.Modalities.Input, "video") {
				add("video_understanding", "volc.video_understanding", "server_stream")
			}
			if containsString(v.Modalities.Input, "image") {
				add("vision", "openai.chat_completions", "server_stream")
			}
		case "contentsgenerations", "audiogenerations", "audiogeneration":
			if len(v.Modalities.Output) == 0 || containsString(v.Modalities.Output, "audio") {
				add("audio_generation", "volc.seedaudio", "request_response")
			}
		case "videosgenerations", "videogeneration", "contentsgenerationstasks":
			add("video", "volc.seedance", "async_poll")
		case "imagesgenerations", "imagegeneration", "images":
			add("image", "volc.seedream", "request_response")
		case "embeddingsmultimodal", "multimodalembeddings":
			add("embedding", "volc.multimodal_embeddings", "request_response")
		case "embeddings", "embedding":
			add("embedding", "openai.embeddings", "request_response")
		}
	}
	if len(v.APIs) == 0 {
		for _, preset := range volcenginePresets("", "") {
			if preset.Endpoint.Adapter != "volcengine_ark" {
				continue
			}
			for _, known := range preset.Models {
				if known.Model == v.ID {
					known.EndpointID = e.ID
					known.Adapter = "volcengine_ark"
					migrateModelOperations(&known)
					p = known
					p.ID = "ark-" + digest([]byte(e.ID + "\x00" + v.ID))[:24]
					p.Name = boundedText(c.Name, 64)
					p.APIKeyEnv = ""
					p.BaseURL = ""
					p.CapabilitySource = "catalog"
				}
			}
		}
	}
	if len(p.Capabilities) == 0 {
		c.Reason = "接口未声明当前项目支持的调用方式，可手动添加配置"
		return c, p
	}
	contextWindow := v.ContextWindow
	if contextWindow == 0 {
		contextWindow = v.TokenLimits.Context
	}
	output := v.MaxOutputTokens
	if output == 0 {
		output = v.TokenLimits.Output
	}
	c.ContextWindow = contextWindow
	c.MaxOutputTokens = output
	if contextWindow > 0 {
		if contextWindow < 1024 || contextWindow > 2000000 {
			c.Reason = "上下文大小超出当前项目支持范围"
			return c, p
		}
		p.ContextWindow = contextWindow
	}
	if output > 0 {
		p.MaxOutputTokens = min(2048, output)
	}
	p.MaxOutputTokens = min(p.MaxOutputTokens, p.ContextWindow-1)
	if p.MaxOutputTokens < 64 {
		c.Reason = "输出长度不足以添加该模型"
		return c, p
	}
	if v.Features.Structured != nil {
		b := v.Features.Structured.Object || v.Features.Structured.Schema
		p.StructuredOutput = &b
		if v.Features.Structured.Schema {
			for key, op := range p.Operations {
				if op.Capability != "chat" {
					continue
				}
				if op.Parameters.Generation == nil {
					op.Parameters.Generation = &GenerationOptions{}
				}
				op.Parameters.Generation.StructuredOutput = "json_schema"
				p.Operations[key] = op
			}
		}
	}
	if containsString(p.Capabilities, "image") {
		p.Kind = "image"
		p.ImageSize = "2048x2048"
		op := p.Operations["image"]
		op.Parameters.Image = &ImageOptions{Size: "2048x2048"}
		p.Operations["image"] = op
	}
	if containsString(p.Capabilities, "embedding") {
		p.Kind = "embedding"
		op := p.Operations["embedding"]
		if op.Parameters.Embedding == nil {
			op.Parameters.Embedding = &EmbeddingOptions{IndexVersion: "1"}
		}
		p.Operations["embedding"] = op
	}
	kinds := map[string]bool{}
	for _, cap := range p.Capabilities {
		kinds[operationKind(cap)] = true
	}
	if len(kinds) > 1 {
		p.Kind = "composite"
	} else {
		for k := range kinds {
			p.Kind = k
		}
	}
	c.Capabilities = append([]string{}, p.Capabilities...)
	sort.Strings(c.Capabilities)
	c.Addable = true
	c.Reason = "目录可见，调用权限与额度待实际测试"
	if v.Status == "Retiring" {
		c.Reason = "计划下线，调用权限待验证"
	}
	return c, p
}
func arkAlreadyAdded(c ModelCatalog, endpoint, remote string) bool {
	for _, p := range c.Models {
		if p.EndpointID == endpoint && p.Model == remote {
			return true
		}
		for _, op := range p.Operations {
			if op.EndpointID == endpoint && op.Parameters.ModelID == remote {
				return true
			}
		}
	}
	return false
}

// 探测仅返回候选模型。新连接的原始密钥不进入探测缓存，导入时由后台页面再次提交并校验。
func (s *Server) discoverArkModels(w http.ResponseWriter, r *http.Request) error {
	var input struct {
		EndpointID   string `json:"endpoint_id"`
		APIKey       string `json:"api_key"`
		FileRevision string `json:"file_revision"`
	}
	if err := readInput(w, r, &input); err != nil {
		return err
	}
	catalog, err := s.Store.Catalog(r.Context())
	if err != nil {
		return err
	}
	if catalog == nil {
		return httpError{422, "请先配置服务连接"}
	}
	var e ModelEndpoint
	provider := s.mediaProvider()
	var create bool
	key := strings.TrimSpace(input.APIKey)
	if input.APIKey != "" {
		if input.EndpointID != "" {
			return httpError{422, "新密钥只能用于方舟官方连接，请勿同时指定已有连接"}
		}
		e, create, err = s.planArkEndpoint(catalog, key, provider)
		if err != nil {
			return err
		}
		if create {
			s.Manager.mu.RLock()
			current := s.Manager.revision
			s.Manager.mu.RUnlock()
			if current != input.FileRevision {
				return configError(ConfigConflictError{})
			}
		}
	} else {
		for _, c := range catalog.Endpoints {
			if c.ID == input.EndpointID {
				e = c
				break
			}
		}
		if !e.Enabled || !arkConnection(e) {
			return httpError{422, "请选择已保存并启用的火山方舟连接"}
		}
		key, err = arkCredential(e, provider)
		if err != nil {
			return httpError{422, err.Error()}
		}
	}
	address := strings.TrimRight(e.BaseURL, "/") + "/models"
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", address, nil)
	if err != nil {
		return httpError{422, "模型目录地址无效"}
	}
	req.Header.Set("Authorization", "Bearer "+key)
	client := *provider.Client
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	response, err := client.Do(req)
	if err != nil {
		return httpError{502, "无法读取火山模型目录，请检查网络和连接地址"}
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		detail := "火山模型目录请求失败，请检查连接、权限和平台状态"
		if response.StatusCode == 401 || response.StatusCode == 403 {
			detail = "火山模型目录拒绝访问，请检查方舟 API Key 所属项目和目录权限"
		}
		return httpError{502, detail}
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, (4<<20)+1))
	if err != nil || len(body) > 4<<20 {
		return httpError{502, "模型目录过大或读取失败"}
	}
	var data struct {
		Data []arkModelMetadata `json:"data"`
	}
	if json.Unmarshal(body, &data) != nil || data.Data == nil {
		return httpError{502, "火山模型目录格式不兼容，未添加任何模型"}
	}
	d := arkDiscovery{ID: identifier(), EndpointID: e.ID, EndpointName: e.Name, NewEndpoint: create, Revision: catalog.Revision, Models: []arkCandidate{}, expires: time.Now().Add(10 * time.Minute), fingerprint: arkFingerprint(e, key), profiles: map[string]Profile{}}
	if create {
		d.planned = e
		d.fileRevision = input.FileRevision
	}
	seen := map[string]bool{}
	for _, meta := range data.Data {
		// 即使目录返回成功，也不把误放入模型元数据的鉴权信息带回管理端、缓存或模型库。
		for _, value := range []string{meta.ID, meta.Name, meta.Domain, meta.Status} {
			if value == key || strings.Contains(value, "Bearer "+key) || (len(key) >= 8 && strings.Contains(value, key)) {
				return httpError{502, "方舟目录包含异常字段，未保存任何更改"}
			}
		}
		if seen[meta.ID] {
			continue
		}
		seen[meta.ID] = true
		if len(d.Models) >= 512 {
			d.Truncated = true
			break
		}
		candidate, profile := arkCandidateProfile(meta, e)
		candidate.AlreadyAdded = arkAlreadyAdded(*catalog, e.ID, meta.ID)
		if candidate.AlreadyAdded {
			candidate.Addable = false
			candidate.Reason = "已添加到模型列表"
		}
		d.Models = append(d.Models, candidate)
		if candidate.Addable {
			d.profiles[candidate.ID] = profile
		}
	}
	s.arkMu.Lock()
	if s.arkDiscoveries == nil {
		s.arkDiscoveries = map[string]arkDiscovery{}
	}
	for id, v := range s.arkDiscoveries {
		if time.Now().After(v.expires) {
			delete(s.arkDiscoveries, id)
		}
	}
	if len(s.arkDiscoveries) >= 16 {
		var oldest string
		for id, v := range s.arkDiscoveries {
			if oldest == "" || v.expires.Before(s.arkDiscoveries[oldest].expires) {
				oldest = id
			}
		}
		delete(s.arkDiscoveries, oldest)
	}
	s.arkDiscoveries[d.ID] = d
	s.arkMu.Unlock()
	writeJSON(w, 200, d)
	return nil
}

// 导入时按选中的标识处理候选模型，复用对应服务配置，避免重复添加已有记录。
func (s *Server) importArkModels(w http.ResponseWriter, r *http.Request) error {
	var input struct {
		DiscoveryID string   `json:"discovery_id"`
		Revision    int64    `json:"revision"`
		IDs         []string `json:"ids"`
		APIKey      string   `json:"api_key"`
	}
	if err := readInput(w, r, &input); err != nil {
		return err
	}
	if len(input.IDs) < 1 || len(input.IDs) > 64 {
		return httpError{422, "请选择 1–64 个模型"}
	}
	s.arkMu.Lock()
	d, ok := s.arkDiscoveries[input.DiscoveryID]
	s.arkMu.Unlock()
	if !ok || time.Now().After(d.expires) {
		return httpError{410, "探测结果已过期，请重新探测；当前选择未写入"}
	}
	catalog, err := s.Store.Catalog(r.Context())
	if err != nil {
		return err
	}
	if catalog == nil || catalog.Revision != input.Revision {
		return httpError{409, "模型库已变化，请刷新探测结果后再添加"}
	}
	var e ModelEndpoint
	var key string
	if d.NewEndpoint {
		if d.Revision != catalog.Revision {
			return httpError{409, "服务列表已变化，请重新探测"}
		}
		e = d.planned
		key = strings.TrimSpace(input.APIKey)
		catalog.Endpoints = append(catalog.Endpoints, e)
	} else {
		if input.APIKey != "" {
			return httpError{422, "已保存的服务不接受新密钥，请重新探测"}
		}
		for _, c := range catalog.Endpoints {
			if c.ID == d.EndpointID {
				e = c
				break
			}
		}
		key, err = arkCredential(e, s.mediaProvider())
	}
	if err != nil || key == "" || !e.Enabled || arkFingerprint(e, key) != d.fingerprint {
		return httpError{409, "连接或密钥已变化，请重新探测"}
	}
	added, skipped := []string{}, []string{}
	seen := map[string]bool{}
	for _, id := range input.IDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		p, ok := d.profiles[id]
		if !ok {
			return httpError{422, "所选模型不在可添加的探测结果中"}
		}
		if arkAlreadyAdded(*catalog, e.ID, id) {
			skipped = append(skipped, id)
			continue
		}
		for _, old := range catalog.Models {
			if old.ID == p.ID {
				return httpError{409, "模型标识冲突，请重新探测"}
			}
		}
		catalog.Models = append(catalog.Models, p)
		added = append(added, id)
	}
	if len(catalog.Models) > 64 {
		return httpError{422, "模型总数最多 64 个，请减少选择或移除不用的模型"}
	}
	if len(added) > 0 {
		if d.NewEndpoint {
			err = s.saveArkSetup(r.Context(), *catalog, e, key, d.fileRevision)
		} else {
			err = s.Store.SaveCatalog(r.Context(), *catalog)
		}
		if err != nil {
			return configError(err)
		}
	}
	updated, err := s.Store.Catalog(r.Context())
	if err != nil {
		return err
	}
	prepareAdminCatalog(updated)
	writeJSON(w, 200, map[string]any{"catalog": updated, "added": added, "skipped": skipped})
	return nil
}
