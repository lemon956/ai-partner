package companion

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

var imageSizePattern = regexp.MustCompile(`^(auto|[0-9]{3,4}x[0-9]{3,4})$`)

// Connections own credentials and network settings. Protocols belong to model operations.
// EndpointAuth 定义端点级认证方式，保存的是密钥引用，实际凭据在调用时解析。
type EndpointAuth struct {
	Name            string    `json:"name,omitempty"`
	Prefix          string    `json:"prefix,omitempty"`
	Type            string    `json:"type"`
	Header          string    `json:"header,omitempty"`
	SecretRef       string    `json:"secret_ref,omitempty"`
	AccessKeyRef    string    `json:"access_key_ref,omitempty"`
	SessionTokenRef string    `json:"session_token_ref,omitempty"`
	ClientIDRef     string    `json:"client_id_ref,omitempty"`
	TokenURL        string    `json:"token_url,omitempty"`
	Scopes          []string  `json:"scopes,omitempty"`
	ClientAuth      string    `json:"client_auth,omitempty"`
	Region          string    `json:"region,omitempty"`
	Service         string    `json:"service,omitempty"`
	HMAC            *HMACAuth `json:"hmac,omitempty"`
}

type HMACAuth struct {
	Algorithm     string `json:"algorithm,omitempty"`
	Encoding      string `json:"encoding,omitempty"`
	Canonical     string `json:"canonical"`
	Value         string `json:"value,omitempty"`
	ValueEncoding string `json:"value_encoding,omitempty"`
	Target        string `json:"target,omitempty"`
	DateHeader    string `json:"date_header,omitempty"`
	DateQuery     string `json:"date_query,omitempty"`
	DateFormat    string `json:"date_format,omitempty"`
}

func (a EndpointAuth) SecretReferences() []string {
	if a.Type == "none" {
		return nil
	}
	refs := []string{a.SecretRef}
	switch a.Type {
	case "oauth2_client_credentials":
		refs = append(refs, a.ClientIDRef)
	case "aws_sigv4":
		refs = append(refs, a.AccessKeyRef, a.SessionTokenRef)
	case "hmac":
		refs = append(refs, a.AccessKeyRef)
	}
	out := []string{}
	for _, ref := range refs {
		if ref != "" && !containsString(out, ref) {
			out = append(out, ref)
		}
	}
	return out
}

type GenerationOptions struct {
	NativeTools      bool     `json:"native_tools,omitempty"`
	Temperature      *float64 `json:"temperature,omitempty"`
	MaxOutputTokens  int      `json:"max_output_tokens,omitempty"`
	ContextWindow    int      `json:"context_window,omitempty"`
	Thinking         string   `json:"thinking,omitempty"`
	StructuredOutput string   `json:"structured_output,omitempty"`
}
type ImageOptions struct {
	Size string `json:"size,omitempty"`
}
type TranscriptionOptions struct {
	Language string `json:"language,omitempty"`
}
type SpeechOptions struct {
	VoiceID  string `json:"voice_id,omitempty"`
	Language string `json:"language,omitempty"`
	Format   string `json:"format,omitempty"`
}
type EmbeddingOptions struct {
	Dimensions   int    `json:"dimensions,omitempty"`
	IndexVersion string `json:"index_version,omitempty"`
}
type RerankOptions struct {
	Strategy string `json:"strategy,omitempty"`
}

// OperationParameters 将不同能力的可调参数分组，避免把聊天生成参数直接传给向量或语音接口。
type OperationParameters struct {
	Extra         map[string]any        `json:"extra,omitempty"`
	ModelID       string                `json:"model_id,omitempty"`
	ResourceID    string                `json:"resource_id,omitempty"`
	Generation    *GenerationOptions    `json:"generation,omitempty"`
	Image         *ImageOptions         `json:"image,omitempty"`
	Transcription *TranscriptionOptions `json:"transcription,omitempty"`
	Speech        *SpeechOptions        `json:"speech,omitempty"`
	Embedding     *EmbeddingOptions     `json:"embedding,omitempty"`
	Rerank        *RerankOptions        `json:"rerank,omitempty"`
}
type MediaOptions struct {
	Container     string `json:"container,omitempty"`
	InputSource   string `json:"input_source,omitempty"`
	PublicBaseURL string `json:"public_base_url,omitempty"`
	Encoding      string `json:"encoding,omitempty"`
	SampleRate    int    `json:"sample_rate,omitempty"`
	Channels      int    `json:"channels,omitempty"`
}
type ExecutionPolicy struct {
	TimeoutSeconds    int `json:"timeout_seconds,omitempty"`
	PollIntervalMS    int `json:"poll_interval_ms,omitempty"`
	MaxPollIntervalMS int `json:"max_poll_interval_ms,omitempty"`
}

// ModelOperation 绑定一种业务能力与一个具体调用协议。同一模型可以提供多种操作。
type ModelOperation struct {
	Invocations []string            `json:"invocations,omitempty"`
	Capability  string              `json:"capability"`
	Protocol    string              `json:"protocol_adapter"`
	Version     int                 `json:"adapter_version"`
	Invocation  string              `json:"invocation"`
	EndpointID  string              `json:"connection_ref,omitempty"`
	Paths       map[string]string   `json:"paths,omitempty"`
	Parameters  OperationParameters `json:"parameters"`
	Media       MediaOptions        `json:"media,omitempty"`
	Execution   ExecutionPolicy     `json:"execution,omitempty"`
}

// ProtocolDefinition 描述协议能够接受的输入、调用方式和可配置字段，供运行时和管理端共用。
type ProtocolDefinition struct {
	NativeTools           bool                `json:"native_tools,omitempty"`
	Task                  *TaskCompatibility  `json:"task,omitempty"`
	Errors                []ProtocolErrorRule `json:"errors,omitempty"`
	Driver                string              `json:"driver"`
	Defaults              map[string]any      `json:"defaults,omitempty"`
	Wire                  WireCompatibility   `json:"wire,omitempty"`
	Fields                []ProtocolField     `json:"fields"`
	ID                    string              `json:"id"`
	Name                  string              `json:"name"`
	Version               int                 `json:"version"`
	Capabilities          []string            `json:"capabilities"`
	Invocations           []string            `json:"invocations"`
	CapabilityInvocations map[string][]string `json:"capability_invocations,omitempty"`
	Transport             string              `json:"transport"`
	Framing               string              `json:"framing"`
	Paths                 map[string]string   `json:"paths"`
	ModelField            string              `json:"model_field"`
	InputSources          []string            `json:"input_sources,omitempty"`
	Description           string              `json:"description"`
}
type InvocationDefinition struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

var invocationDefinitions = []InvocationDefinition{
	{"request_response", "完整响应", "完整输入，等待并校验完整结果"},
	{"server_stream", "流式响应", "完整输入，逐步消费服务端事件或音频"},
	{"duplex_stream", "双向流", "会话内连续输入与连续输出"},
	{"async_poll", "异步任务", "提交任务、保存任务标识、轮询并获取最终结果"},
	{"async_callback", "任务回调", "持久化提交任务，通过已验签的服务方回调获取结果"},
}

func containsString(values []string, value string) bool {
	for _, v := range values {
		if v == value {
			return true
		}
	}
	return false
}
func supportsInvocation(d ProtocolDefinition, capability, mode string) bool {
	if !containsString(d.Invocations, mode) {
		return false
	}
	if modes, ok := d.CapabilityInvocations[capability]; ok {
		return containsString(modes, mode)
	}
	return containsString(d.Invocations, mode)
}
func operationKind(capability string) string {
	switch capability {
	case "chat", "vision", "video_understanding":
		return "generation"
	case "audio_generation", "video":
		return capability
	case "image":
		return "image"
	case "stt", "stt_stream":
		return "transcription"
	case "tts", "tts_stream":
		return "speech"
	case "embedding":
		return "embedding"
	case "rerank":
		return "rerank"
	}
	return ""
}

// 从旧版模型字段推导等价操作，为尚未迁移的部署保留调用方式。
func legacyOperation(p Profile, capability string) ModelOperation {
	op := ModelOperation{Capability: capability, Version: 1, Invocation: "request_response", EndpointID: p.EndpointID, Paths: p.Paths, Parameters: OperationParameters{ModelID: p.Model}}
	switch capability {
	case "chat", "vision":
		op.Protocol = "openai.chat_completions"
		op.Invocation = "server_stream"
		op.Parameters.Generation = &GenerationOptions{}
	case "image":
		op.Protocol = "openai.images"
		op.Parameters.Image = &ImageOptions{Size: p.ImageSize}
		if p.ImageAPI == "chat" {
			op.Protocol = "openai.chat_completions"
			op.Invocation = "server_stream"
		}
	case "stt":
		op.Protocol = "openai.transcription"
		op.Parameters.Transcription = &TranscriptionOptions{Language: p.Language}
		op.Media.InputSource = "upload"
	case "tts":
		op.Protocol = "openai.speech"
		op.Parameters.Speech = &SpeechOptions{VoiceID: p.Voice, Language: p.Language, Format: p.ResponseFormat}
	case "embedding":
		op.Protocol = "openai.embeddings"
		op.Parameters.Embedding = &EmbeddingOptions{Dimensions: p.EmbeddingDimensions, IndexVersion: p.EmbeddingVersion}
	case "rerank":
		op.Protocol = "cohere.rerank"
		op.Parameters.Rerank = &RerankOptions{Strategy: "native"}
	case "stt_stream":
		op.Protocol = "volc.asr.realtime"
		op.Invocation = "duplex_stream"
		op.Media = MediaOptions{InputSource: "stream", Encoding: "pcm_s16le", SampleRate: 16000, Channels: 1}
		op.Parameters.Transcription = &TranscriptionOptions{Language: p.Language}
	case "tts_stream":
		op.Protocol = "volc.tts.websocket"
		op.Invocation = "duplex_stream"
		op.Parameters.Speech = &SpeechOptions{VoiceID: p.Voice, Language: p.Language, Format: "pcm"}
		op.Media = MediaOptions{Encoding: "pcm_s16le", SampleRate: 24000, Channels: 1}
	}
	switch p.Adapter {
	case "volcengine_ark":
		switch capability {
		case "embedding":
			op.Protocol = "volc.multimodal_embeddings"
		case "image":
			op.Protocol = "volc.seedream"
		case "rerank":
			op.Protocol = "openai.chat_completions"
			op.Invocation = "server_stream"
			op.Parameters.Rerank = &RerankOptions{Strategy: "llm_scoring"}
		}
	case "volcengine_asr":
		op.Protocol = "volc.asr.flash"
		op.Parameters.ResourceID = p.Model
		op.Parameters.ModelID = ""
	case "volcengine_tts":
		op.Protocol = "volc.tts.http_stream"
		op.Invocation = "server_stream"
	case "azure_speech":
		if capability == "stt" {
			op.Protocol = "azure.short_asr"
		} else {
			op.Protocol = "azure.ssml"
		}
	case "elevenlabs":
		op.Protocol = "elevenlabs.tts"
	case "siliconflow":
		switch capability {
		case "stt":
			op.Protocol = "siliconflow.transcription"
		case "image":
			op.Protocol = "siliconflow.images"
		}
	}
	if op.Parameters.Transcription != nil && op.Protocol != "openai.transcription" && op.Protocol != "azure.short_asr" && op.Protocol != "volc.asr.standard" {
		op.Parameters.Transcription.Language = ""
	}
	if op.Parameters.Speech != nil && op.Protocol == "openai.speech" {
		op.Parameters.Speech.Language = ""
	}
	return op
}

// Migration uses only the saved adapter/capability. Never infer a protocol from a hostname or model name.
func migrateModelOperations(p *Profile) {
	if len(p.Operations) > 0 || p.Kind != "" {
		return
	}
	p.Operations = map[string]ModelOperation{}
	caps := p.Capabilities
	if caps == nil {
		caps = []string{"chat"}
	}
	kinds := map[string]bool{}
	for _, capability := range caps {
		p.Operations[capability] = legacyOperation(*p, capability)
		kinds[operationKind(capability)] = true
	}
	if p.Kind == "" {
		if len(kinds) == 1 {
			for kind := range kinds {
				p.Kind = kind
			}
		} else {
			p.Kind = "composite"
		}
	}
}
func (p Profile) operationIDs() []string {
	ids := make([]string, 0, len(p.Operations))
	for id := range p.Operations {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// 在多个操作中选出符合本次能力和调用方式的配置，避免仅按模型名称决定协议。
func (p Profile) operationFor(capability, selected string) (string, ModelOperation, error) {
	if selected != "" {
		op, ok := p.Operations[selected]
		if !ok || op.Capability != capability {
			return "", ModelOperation{}, errors.New("功能模型的模型操作不存在或能力不匹配")
		}
		return selected, op, nil
	}
	if op, ok := p.Operations[capability]; ok && op.Capability == capability && (p.selectedInvocation == "" || containsString(declaredInvocations(op), p.selectedInvocation)) {
		return capability, op, nil
	}
	var found string
	var value ModelOperation
	for _, id := range p.operationIDs() {
		op := p.Operations[id]
		if op.Capability == capability && (p.selectedInvocation == "" || containsString(declaredInvocations(op), p.selectedInvocation)) {
			if found != "" {
				return "", ModelOperation{}, errors.New("存在多个同能力操作，请显式选择用途操作")
			}
			found, value = id, op
		}
	}
	if found == "" {
		if p.selectedInvocation != "" {
			return "", ModelOperation{}, fmt.Errorf("模型没有为该能力勾选调用方式 %s", p.selectedInvocation)
		}
		return "", ModelOperation{}, errors.New("模型没有对应能力的操作")
	}
	return found, value, nil
}

// 将操作级参数应用到本次模型副本，不应把某项能力的覆盖值写回其他用途。
func (p Profile) forOperation(capability string) (Profile, error) {
	if p.resolvedOperation != nil {
		if p.resolvedOperation.Capability == capability || (capability == "chat" && (p.resolvedOperation.Capability == "vision" || p.resolvedOperation.Capability == "image" || p.resolvedOperation.Capability == "rerank")) {
			return p, nil
		}
		return Profile{}, errors.New("当前模型操作与请求能力不匹配")
	}
	if len(p.Operations) == 0 {
		op := legacyOperation(p, capability)
		var err error
		op, err = resolveInvocation(op, p.selectedInvocation)
		if err != nil {
			return Profile{}, err
		}
		p.resolvedOperation = &op
		p.operationID = capability
		return p, nil
	}
	id, op, err := p.operationFor(capability, p.selectedOperation)
	if err != nil {
		return Profile{}, err
	}
	if a, ok := p.adapter(op.Protocol); ok {
		op = defaultOperation(op, a.Definition)
	}
	op, err = resolveInvocation(op, p.selectedInvocation)
	if err != nil {
		return Profile{}, err
	}
	if a, ok := p.adapter(op.Protocol); !ok || !supportsInvocation(a.Definition, capability, op.Invocation) {
		return Profile{}, errors.New("所选调用方式不受当前协议和能力支持")
	}
	p.operationID = id
	p.resolvedOperation = &op
	if op.EndpointID == "" {
		op.EndpointID = p.EndpointID
	}
	if e, ok := p.connections[op.EndpointID]; ok {
		p.Enabled = p.Enabled && e.Enabled
		if op.Paths == nil && e.Adapter != "explicit" {
			op.Paths = e.Paths
		}
		p.EndpointID = e.ID
		p.BaseURL = e.BaseURL
		p.APIKeyEnv = e.APIKeyEnv
		if e.Auth != nil {
			p.APIKeyEnv = e.Auth.SecretRef
			if e.Auth.Type == "none" {
				p.APIKeyEnv = ""
			}
		}
		p.auth = e.Auth
		p.connectionHeaders = e.Headers
		p.connectionQuery = e.Query
	} else if op.EndpointID != "" {
		return Profile{}, errors.New("模型操作引用的服务连接不存在")
	}
	if a, ok := p.adapter(op.Protocol); ok {
		p.Adapter = a.LegacyAdapter
	}
	p.Paths = op.Paths
	p.Model = op.Parameters.ModelID
	if op.Parameters.ResourceID != "" && (p.definition().ModelField == "resource_id" || op.Parameters.ModelID == "") {
		p.Model = op.Parameters.ResourceID
	}
	if v := op.Parameters.Generation; v != nil {
		if v.StructuredOutput == "json_object" {
			p.structuredOutput = true
		}
		if v.Temperature != nil {
			p.Temperature = *v.Temperature
		}
		if v.MaxOutputTokens > 0 {
			p.MaxOutputTokens = v.MaxOutputTokens
		}
		if v.ContextWindow > 0 {
			p.ContextWindow = v.ContextWindow
		}
		if v.Thinking != "" {
			p.Thinking = v.Thinking
		}
	}
	if v := op.Parameters.Image; v != nil {
		if v.Size != "" {
			p.ImageSize = v.Size
		}
		p.ImageAPI = "images"
		if op.Protocol == "openai.chat_completions" {
			p.ImageAPI = "chat"
		}
	}
	if v := op.Parameters.Transcription; v != nil {
		p.Language = v.Language
	}
	if v := op.Parameters.Speech; v != nil {
		p.Voice = v.VoiceID
		p.Language = v.Language
		p.ResponseFormat = v.Format
	}
	if v := op.Parameters.Embedding; v != nil {
		p.EmbeddingDimensions = v.Dimensions
		if v.IndexVersion != "" {
			p.EmbeddingVersion = v.IndexVersion
		}
	}
	return p, nil
}
func (p Profile) protocolID(capability string) string {
	if p.resolvedOperation != nil {
		return p.resolvedOperation.Protocol
	}
	return legacyOperation(p, capability).Protocol
}
func validateEndpointAuth(e ModelEndpoint) error {
	if e.Auth != nil {
		if !containsString([]string{"none", "bearer", "header_api_key", "query_api_key", "body_api_key", "oauth2_client_credentials", "aws_sigv4", "hmac"}, e.Auth.Type) {
			return errors.New("未知鉴权方式")
		}
		if e.Auth.SecretRef != "" && !keyReferencePattern.MatchString(e.Auth.SecretRef) {
			return errors.New("鉴权密钥引用须以 PARTNER_MODEL_ 开头")
		}
		if err := validateDynamicAuth(*e.Auth); err != nil {
			return err
		}
		if e.Auth.Type == "header_api_key" && !validHTTPHeaderName(e.Auth.Header) {
			return errors.New("鉴权 Header 名称无效")
		}
		if strings.ContainsAny(e.Auth.Name+e.Auth.Prefix, "\r\n\x00") {
			return errors.New("鉴权参数包含控制字符")
		}
		if e.Auth.Type == "body_api_key" && !validJSONPointer(e.Auth.Name) {
			return errors.New("正文鉴权位置须使用 JSON Pointer")
		}
		if (e.Auth.Type == "body_api_key" || e.Auth.Type == "query_api_key") && e.Auth.Name == "" {
			return errors.New("请填写鉴权字段位置")
		}
	}
	for key, value := range e.Headers {
		if !validHTTPHeaderName(key) || len(value) > 2048 || strings.ContainsAny(value, "\r\n\x00") || containsString([]string{"authorization", "cookie", "host", "content-length", "connection", "transfer-encoding", "x-api-key", "xi-api-key", "ocp-apim-subscription-key"}, strings.ToLower(key)) {
			return errors.New("自定义 Header 无效；凭据请使用鉴权密钥引用")
		}
	}
	for key, value := range e.Query {
		if len(key) > 128 || len(value) > 1024 || strings.ContainsAny(key+value, "\r\n\x00") || strings.Contains(strings.ToLower(key), "key") || strings.Contains(strings.ToLower(key), "token") {
			return errors.New("查询参数无效；凭据请使用鉴权引用")
		}
	}
	return nil
}
func (p Profile) missingModelIdentifier() bool {
	return p.definition().ModelField != "" && p.Model == ""
}
func safePathIdentifier(value string) bool {
	return value != "" && value != "." && value != ".." && !strings.ContainsAny(value, "/\\?#\r\n\x00")
}
func validHTTPHeaderName(v string) bool {
	if v == "" || len(v) > 100 {
		return false
	}
	for _, r := range v {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("!#$%&'*+-.^_`|~", r)) {
			return false
		}
	}
	return true
}

// 用端点地址、协议路径及模型标识拼接实际请求地址，模型标识作为路径参数需单独处理。
func (p Profile) requestURL(path string) string {
	address := p.BaseURL + path
	if len(p.connectionQuery) > 0 {
		if u, e := url.Parse(address); e == nil {
			q := u.Query()
			for k, v := range p.connectionQuery {
				q.Set(k, v)
			}
			u.RawQuery = q.Encode()
			address = u.String()
		}
	}
	return address
}
func (p Profile) applyConnectionHeaders(request *http.Request) {
	for k, v := range p.connectionHeaders {
		request.Header.Set(k, v)
	}
}

// 从协议声明检查操作参数和连接要求，让不兼容的配置在保存阶段就能被发现。
func validateOperation(id string, op ModelOperation, p Profile) error {
	if !profileIDPattern.MatchString(id) {
		return errors.New("模型操作标识无效")
	}
	a, ok := p.adapter(op.Protocol)
	if !ok {
		return fmt.Errorf("兼容配置未注册：%s", op.Protocol)
	}
	d := a.Definition
	if len(declaredInvocations(op)) == 0 || len(declaredInvocations(op)) > len(invocationDefinitions) {
		return errors.New("模型至少勾选一种调用方式，且不能超过已注册的调用方式数量")
	}
	seenModes := map[string]bool{}
	for _, mode := range declaredInvocations(op) {
		if seenModes[mode] || !supportsInvocation(d, op.Capability, mode) {
			return errors.New("模型勾选的调用方式重复，或协议未实现该能力与调用方式组合")
		}
		seenModes[mode] = true
		if mode == "async_callback" && (d.Task == nil || d.Task.Callback == nil) {
			return errors.New("回调调用方式需要在接口协议中填写回调地址与验签参数")
		}
	}
	if !seenModes[op.Invocation] {
		return errors.New("默认调用方式必须在模型勾选的调用方式中")
	}
	if op.Invocation == "async_callback" && (d.Task == nil || d.Task.Callback == nil) {
		return errors.New("回调调用方式需要在接口协议中填写回调地址与验签参数")
	}
	if op.Version != d.Version {
		return errors.New("兼容配置版本不匹配")
	}
	if !containsString(d.Capabilities, op.Capability) || !supportsInvocation(d, op.Capability, op.Invocation) {
		return errors.New("兼容配置未声明该能力与调用流程组合")
	}
	if p.Kind != "" && p.Kind != "composite" && p.Kind != operationKind(op.Capability) {
		return errors.New("模型类型与操作能力不匹配")
	}
	for _, path := range op.Paths {
		if err := validateAPIPaths(map[string]string{"chat": path}); err != nil {
			return err
		}
	}
	if op.EndpointID != "" {
		if _, exists := p.connections[op.EndpointID]; !exists {
			return errors.New("模型操作引用了不存在的服务连接")
		}
	}
	if len(op.Parameters.ModelID) > 4096 || len(op.Parameters.ResourceID) > 4096 {
		return errors.New("模型或资源标识过长")
	}
	for _, v := range []struct {
		present bool
		kind    string
	}{{op.Parameters.Generation != nil, "generation"}, {op.Parameters.Image != nil, "image"}, {op.Parameters.Transcription != nil, "transcription"}, {op.Parameters.Speech != nil, "speech"}, {op.Parameters.Embedding != nil, "embedding"}, {op.Parameters.Rerank != nil, "rerank"}} {
		if v.present && v.kind != operationKind(op.Capability) {
			return errors.New("专用参数类型与操作能力不匹配；扩展参数请放入 extra")
		}
	}
	if op.Execution.TimeoutSeconds < 0 || op.Execution.PollIntervalMS < 0 || op.Execution.MaxPollIntervalMS < 0 {
		return errors.New("执行时长与查询间隔不能为负数")
	}
	if op.Execution.MaxPollIntervalMS > 0 && op.Execution.MaxPollIntervalMS < op.Execution.PollIntervalMS {
		return errors.New("最大查询间隔不能小于初始查询间隔")
	}
	if op.Parameters.Generation != nil && op.Parameters.Generation.NativeTools && !d.NativeTools {
		return errors.New("此驱动未实现原生工具协议，请更换兼容配置或关闭原生工具规划")
	}
	if d.Transport == "grpc" {
		for _, mode := range declaredInvocations(op) {
			v := p
			effective := defaultOperation(op, d)
			effective.Invocation = mode
			v.resolvedOperation = &effective
			if _, _, err := grpcMethod(v); err != nil {
				return err
			}
		}
	}
	return validateDeclaredFields(defaultOperation(op, d), d)
}

func migrateEndpointAuth(e *ModelEndpoint) {
	if e.Auth != nil {
		return
	}
	typeName, header := "bearer", ""
	switch e.Adapter {
	case "volcengine_asr", "volcengine_tts", "volcengine_asr_stream", "volcengine_tts_stream":
		typeName, header = "header_api_key", "X-Api-Key"
	case "azure_speech":
		typeName, header = "header_api_key", "Ocp-Apim-Subscription-Key"
	case "elevenlabs":
		typeName, header = "header_api_key", "xi-api-key"
	}
	if e.APIKeyEnv == "" {
		typeName = "none"
	}
	e.Auth = &EndpointAuth{Type: typeName, Header: header, SecretRef: e.APIKeyEnv}
}
func requiresModelSecret(p Profile) bool {
	if p.auth != nil {
		return p.auth.Type != "none"
	}
	return containsString([]string{"volcengine_asr", "volcengine_tts", "volcengine_asr_stream", "volcengine_tts_stream"}, p.Adapter)
}
func (p Profile) effectiveConnection() ModelEndpoint {
	return ModelEndpoint{ID: p.EndpointID, Adapter: "explicit", BaseURL: p.BaseURL, APIKeyEnv: p.APIKeyEnv, Auth: p.auth, Headers: p.connectionHeaders, Query: p.connectionQuery, Enabled: p.Enabled}
}
