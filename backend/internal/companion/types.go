package companion

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Profile 描述一个可调用模型的协议、能力和推理参数。用途绑定通过标识引用它，多个用途可以共享同一模型。
type Profile struct {
	BillingTargets      map[string]BillingTarget `json:"billing_targets,omitempty"`
	route               *routePlan
	Kind                string                    `json:"kind,omitempty"`
	Operations          map[string]ModelOperation `json:"operations,omitempty"`
	adapters            map[string]ProtocolAdapter
	connections         map[string]ModelEndpoint
	selectedOperation   string
	selectedInvocation  string
	operationID         string
	resolvedOperation   *ModelOperation
	auth                *EndpointAuth
	connectionHeaders   map[string]string
	connectionQuery     map[string]string
	Quality             string `json:"quality,omitempty"`
	QualitySource       string `json:"quality_source,omitempty"`
	CapabilitySource    string `json:"capability_source,omitempty"`
	StructuredOutput    *bool  `json:"structured_output,omitempty"`
	StreamUsage         *bool  `json:"stream_usage,omitempty"`
	purpose             string
	Thinking            string `json:"thinking,omitempty"`
	EmbeddingDimensions int    `json:"embedding_dimensions,omitempty"`
	structuredOutput    bool
	memorySchema        map[string]any
	Paths               map[string]string `json:"paths,omitempty"`
	ImageAPI            string            `json:"image_api,omitempty"`
	ImageSize           string            `json:"image_size,omitempty"`
	EndpointID          string            `json:"endpoint_id,omitempty"`
	Enabled             bool              `json:"enabled"`
	ContextWindow       int               `json:"context_window"`
	EmbeddingVersion    string            `json:"embedding_version"`
	Capabilities        []string          `json:"capabilities"`
	Voice               string            `json:"voice"`
	Language            string            `json:"language"`
	ResponseFormat      string            `json:"response_format"`
	ID                  string            `json:"id"`
	Name                string            `json:"name"`
	Adapter             string            `json:"adapter"`
	BaseURL             string            `json:"base_url"`
	Model               string            `json:"model"`
	APIKeyEnv           string            `json:"api_key_env"`
	Temperature         float64           `json:"temperature"`
	MaxOutputTokens     int               `json:"max_output_tokens"`
}

func (p *Profile) UnmarshalJSON(data []byte) error {
	type plain Profile
	value := plain{Enabled: true, ContextWindow: 32768, EmbeddingVersion: "1", Adapter: "compatible", Capabilities: []string{"chat"}, ResponseFormat: "mp3", APIKeyEnv: "PARTNER_MODEL_API_KEY", Temperature: 0.7, MaxOutputTokens: 2048}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&value); err != nil {
		return err
	}
	*p = Profile(value)
	return nil
}

// Settings 汇总运行期业务配置，模型服务、能力分配和机器人偏好由各自的子结构负责校验。
type Settings struct {
	GlobalRouting           *GlobalRouting          `json:"global_routing,omitempty"`
	Routers                 []ModelRouter           `json:"routers,omitempty"`
	Robots                  []RobotProfile          `json:"robots,omitempty"`
	Biographies             BiographyLibrary        `json:"biographies"`
	ProtocolCompatibilities []ProtocolCompatibility `json:"protocol_compatibilities,omitempty"`
	Usage                   UsagePolicy             `json:"usage"`
	Followup                FollowupPolicy          `json:"followup"`
	Voice                   VoiceSettings           `json:"voice"`
	Tools                   ToolSettings            `json:"tools"`
	Bindings                map[string]ModelBinding `json:"model_bindings,omitempty"`
	Endpoints               []ModelEndpoint         `json:"endpoints,omitempty"`
	SummaryProfileID        string                  `json:"summary_profile_id"`
	RerankProfileID         string                  `json:"rerank_profile_id"`
	CompanionName           string                  `json:"companion_name"`
	UserName                string                  `json:"user_name"`
	Persona                 string                  `json:"persona"`
	ChatProfileID           string                  `json:"chat_profile_id"`
	MemoryProfileID         string                  `json:"memory_profile_id"`
	VisionProfileID         string                  `json:"vision_profile_id"`
	STTProfileID            string                  `json:"stt_profile_id"`
	TTSProfileID            string                  `json:"tts_profile_id"`
	EmbeddingProfileID      string                  `json:"embedding_profile_id"`
	Profiles                []Profile               `json:"profiles"`
	Memory                  MemoryPolicy            `json:"memory"`
}

const (
	chatExtractionTurns = 5
	labExtractionTurns  = 1

	// 保留上一个整理周期和正在进行的周期。当前提问已落库，需另留一条，
	// 否则按偶数条消息裁剪会截掉最早一轮的用户消息，只留下助手回答。
	chatHistoryTurns    = 2 * chatExtractionTurns
	chatHistoryMessages = 2*chatHistoryTurns + 1
)

// MemoryPolicy 中保留周期和窗口字段，供客户端、旧配置与历史评测报告读取。
type MemoryPolicy struct {
	RetrievalStrategy string `json:"retrieval_strategy,omitempty"`
	QueryRewrite      bool   `json:"query_rewrite"`
	EnhancedVectors   bool   `json:"enhanced_vectors"`
	// 仅兼容旧配置和历史评测。运行时统一为一份增强索引。
	SemanticFacets     bool    `json:"semantic_facets,omitempty"`
	ExtraVectors       bool    `json:"extra_vectors,omitempty"`
	ExtractionInterval int     `json:"extraction_interval"`
	SummaryEnabled     bool    `json:"summary_enabled"`
	MinimumConfidence  float64 `json:"minimum_confidence"`
	DecayBeta          float64 `json:"decay_beta"`
	EventStabilityDays float64 `json:"event_stability_days"`
	RecallThreshold    float64 `json:"recall_threshold"`
	ContextTokens      int     `json:"context_tokens"`
	Enabled            bool    `json:"enabled"`
	MaxRecalled        int     `json:"max_recalled"`
	HistoryMessages    int     `json:"history_messages"`
	ContextCharacters  int     `json:"context_characters"`
}

func DefaultSettings() Settings {
	return Settings{
		Biographies:   BiographyLibrary{Profiles: []CompanionBiography{}},
		Tools:         DefaultToolSettings(),
		Voice:         DefaultVoiceSettings(),
		CompanionName: "栖伴",
		Persona: "你是一个温和、真诚、有自己判断的个人陪伴助手。先理解对方此刻需要倾听还是建议。" +
			"自然地交流，避免夸张奉承和机械总结。不编造共同经历；记忆不足时坦诚询问。" +
			"尊重对方的自主选择与现实生活，保持合适的互动边界。",
		ChatProfileID: "default", MemoryProfileID: "default",
		Memory: MemoryPolicy{RetrievalStrategy: unifiedRecall, EnhancedVectors: true, QueryRewrite: true, Enabled: true, MaxRecalled: 6, HistoryMessages: chatHistoryMessages, ContextCharacters: 18000, ExtractionInterval: chatExtractionTurns, SummaryEnabled: true, MinimumConfidence: .75, DecayBeta: .6, EventStabilityDays: 90, RecallThreshold: .12, ContextTokens: 20000},
		Profiles: []Profile{{Enabled: true, ContextWindow: 32768, EmbeddingVersion: "1", ID: "default", Name: "默认连接", Adapter: "compatible", Capabilities: []string{"chat"}, ResponseFormat: "mp3",
			APIKeyEnv: "PARTNER_MODEL_API_KEY", Temperature: 0.7, MaxOutputTokens: 2048}},
	}
}

var profileIDPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)
var keyReferencePattern = regexp.MustCompile(`^PARTNER_MODEL_[A-Z0-9_]+$`)

func validLength(value string, min, max int) bool {
	length := utf8.RuneCountInString(value)
	return length >= min && length <= max
}

func (s *Settings) Validate() error {
	if s.Robots != nil {
		s.Biographies.ActiveID = ""
	} // Explicit robot bindings replace the legacy single active biography.
	if err := s.Biographies.Validate(); err != nil {
		return err
	}
	if err := s.validateRobots(); err != nil {
		return err
	}
	if err := s.Usage.Validate(); err != nil {
		return err
	}
	s.Followup.normalize()
	if s.Followup.AfterHours < 1 || s.Followup.AfterHours > 720 || s.Followup.ExpiryDays < 1 || s.Followup.ExpiryDays > 90 || s.Followup.MaxPerDay < 1 || s.Followup.MaxPerDay > 5 || s.Followup.CooldownHours < 1 || s.Followup.CooldownHours > 720 {
		return fmt.Errorf("事件跟进间隔、有效期或频率无效")
	}
	if err := s.Voice.Validate(); err != nil {
		return err
	}
	if err := s.Tools.Validate(); err != nil {
		return err
	}
	// 正式配置统一归一化，旧客户端或 YAML 传入的数值不能缩短上下文或改变整理频率。
	// 评测只在取得正式配置的副本之后改用逐轮提取。
	s.Memory.ExtractionInterval = chatExtractionTurns
	s.Memory.HistoryMessages = chatHistoryMessages
	if err := s.Memory.Validate(); err != nil {
		return err
	}
	if err := s.resolveEndpoints(); err != nil {
		return err
	}
	if s.Memory.MaxRecalled < 1 || s.Memory.MaxRecalled > 30 || s.Memory.ContextCharacters < 1000 || s.Memory.ContextCharacters > 100000 {
		return fmt.Errorf("记忆召回须为 1–30 条，上下文字符预算须为 1000–100000")
	}
	s.CompanionName, s.UserName, s.Persona = strings.TrimSpace(s.CompanionName), strings.TrimSpace(s.UserName), strings.TrimSpace(s.Persona)
	if !validLength(s.CompanionName, 1, 48) || !validLength(s.UserName, 0, 48) || !validLength(s.Persona, 1, 10000) {
		return fmt.Errorf("请检查称呼与性格内容的长度")
	}
	if err := s.validateProfiles(); err != nil {
		return err
	}
	ids := map[string]bool{}
	for _, p := range s.Profiles {
		ids[p.ID] = true
	}
	if err := s.validateRouters(ids); err != nil {
		return err
	}
	return s.bindingValidationView().validateRoleBindings()
}

// validateRoleBindings 核对用途引用及所需能力，避免把只支持一种模态的端点分配给不兼容的任务。
func (s Settings) validateRoleBindings() error {
	if err := s.validateGlobalRouting(); err != nil {
		return err
	}
	if (s.profileID("chat") == "" && !s.unassignedGlobal("chat")) || (s.profileID("memory") == "" && !s.unassignedGlobal("memory")) {
		return fmt.Errorf("对话和记忆用途必须绑定已有模型")
	}
	for _, role := range modelRoles {
		p, err := s.profileForRole(role)
		if err != nil {
			return fmt.Errorf("%s：%w", role, err)
		}
		if p.ID == "" && s.profileID(role) == "" {
			continue
		}
		capability := roleCapability(role)
		if p.ID == "" || !p.Supports(capability) {
			return fmt.Errorf("%s 用途必须绑定声明对应能力的模型", role)
		}
		if p.resolvedOperation != nil {
			op := *p.resolvedOperation
			if capability == "chat" || capability == "vision" || capability == "video_understanding" {
				temperature := p.Temperature
				op.Parameters.Generation = &GenerationOptions{Temperature: &temperature, MaxOutputTokens: p.MaxOutputTokens, ContextWindow: p.ContextWindow, Thinking: p.Thinking}
			}
			if err := validateDeclaredFields(op, p.definition()); err != nil {
				return err
			}
		}

		if (capability == "chat" || capability == "vision" || capability == "video_understanding") && p.MaxOutputTokens >= p.ContextWindow {
			return fmt.Errorf("%s 的输出上限必须小于模型上下文上限", role)
		}

	}
	return nil
}

func (p Profile) Supports(capability string) bool {
	if p.Capabilities == nil {
		return capability == "chat"
	}
	for _, value := range p.Capabilities {
		if value == capability {
			return true
		}
	}
	return false
}

// configuredID 根据用途解析配置引用，集中处理用途之间允许复用的默认选择。
func (s Settings) configuredID(role string) string {
	if b := s.Bindings[role]; b.RouterID != "" {
		return b.RouterID
	}
	if b, ok := s.Bindings[role]; ok && b.ModelID == "" {
		if role == "information" || role == "summary" {
			return s.configuredID("memory")
		}
		if role == "tools" {
			return s.configuredID("chat")
		}
	}
	if b, ok := s.Bindings[role]; ok && (b.ModelID != "" || (role != "summary" && role != "tools")) {
		return b.ModelID
	}
	switch role {
	case "tools":
		return s.configuredID("chat")
	case "chat":
		return s.ChatProfileID
	case "information":
		return s.configuredID("memory")
	case "memory":
		return s.MemoryProfileID
	case "vision":
		return s.VisionProfileID
	case "stt":
		return s.STTProfileID
	case "tts":
		return s.TTSProfileID
	case "embedding":
		return s.EmbeddingProfileID
	case "summary":
		if s.SummaryProfileID == "" {
			return s.configuredID("memory")
		}
		return s.SummaryProfileID
	case "rerank":
		return s.RerankProfileID
	}
	return ""
}

func (s Settings) Profile(role string) Profile {
	p, _ := s.profileForRole(role)
	return p
}
func (s Settings) configuredProfile(role string) (Profile, error) {
	id := s.configuredID(role)
	if b := s.routerBinding(role); b.RouterID != "" {
		return s.routerProfile(role, b)
	}
	for _, p := range s.Profiles {
		if p.ID == id {
			p.connections = map[string]ModelEndpoint{}
			for _, e := range s.Endpoints {
				p.connections[e.ID] = e
			}
			p.purpose = role
			b := s.Bindings[role]
			if b.ModelID == "" {
				fallback := ""
				if role == "tools" {
					fallback = "chat"
				}
				if (role == "information" || role == "summary") && id == s.configuredID("memory") {
					fallback = "memory"
				}
				if fallback != "" {
					b.Operation = s.Bindings[fallback].Operation
					b.Invocation = s.Bindings[fallback].Invocation
				}
			}
			p.selectedOperation = b.Operation
			p.selectedInvocation = b.Invocation
			{
				resolved, err := p.forOperation(roleCapability(role))
				if err != nil {
					return Profile{}, err
				}
				p = resolved
			}
			if err := purposeInvocationIssue(role, p.resolvedOperation.Invocation); err != nil {
				return Profile{}, err
			}
			if b.Temperature != nil {
				p.Temperature = *b.Temperature
			}
			if b.MaxOutputTokens != nil {
				p.MaxOutputTokens = *b.MaxOutputTokens
			}
			return p, nil
		}
	}
	return Profile{}, nil
}

type Conversation struct {
	CompanionID       string          `json:"companion_id"`
	CompanionName     string          `json:"companion_name,omitempty"`
	CompanionSnapshot json.RawMessage `json:"-"`
	Kind              string          `json:"kind"`
	CallStatus        string          `json:"call_status,omitempty"`
	ConnectedAt       *string         `json:"connected_at,omitempty"`
	EndedAt           *string         `json:"ended_at,omitempty"`
	DurationSeconds   int64           `json:"duration_seconds"`
	ID                string          `json:"id"`
	Title             string          `json:"title"`
	CreatedAt         string          `json:"created_at"`
	UpdatedAt         string          `json:"updated_at"`
}

// Message 同时用于历史展示和流式轮次的持久化。序号表示会话内顺序，状态表示当前生成进度。
type Message struct {
	Operation      *OperationStatus    `json:"operation,omitempty"`
	Attachments    []MessageAttachment `json:"attachments,omitempty"`
	Audio          *AudioInfo          `json:"audio,omitempty"`
	Sequence       int64               `json:"sequence"`
	MemoryJobID    string              `json:"memory_job_id,omitempty"`
	Images         []ImageInput        `json:"images"`
	ID             string              `json:"id"`
	ConversationID string              `json:"conversation_id"`
	Role           string              `json:"role"`
	Content        string              `json:"content"`
	Status         string              `json:"status"`
	MemoryAllowed  int                 `json:"memory_allowed"`
	CreatedAt      string              `json:"created_at"`
}

// Memory 保存可召回的事实及其来源。记录的可信程度与本次问题下的召回优先级分别计算。
type Memory struct {
	Scope       string   `json:"scope"`
	CompanionID string   `json:"companion_id,omitempty"`
	UsePolicy   string   `json:"use_policy"`
	Sensitive   bool     `json:"sensitive"`
	Episode     *Episode `json:"episode,omitempty"`
	Decision    string   `json:"decision,omitempty"`
	EventStatus string   `json:"event_status,omitempty"`
	// Per-query diagnostics, never persisted or sent as model input.
	keywordMatch, vectorSimilarity, rerankScore *float64
	SemanticKey                                 string  `json:"semantic_key"`
	Confidence                                  float64 `json:"confidence"`
	Importance                                  float64 `json:"importance"`
	StabilityDays                               float64 `json:"stability_days"`
	Pinned                                      bool    `json:"pinned"`
	LastConfirmedAt                             string  `json:"last_confirmed_at"`
	OccurredAt                                  *string `json:"occurred_at"`
	ValidFrom                                   *string `json:"valid_from"`
	ValidTo                                     *string `json:"valid_to"`
	Version                                     int     `json:"version"`
	RecallScore                                 float64 `json:"recall_score,omitempty"`
	Relevance                                   float64 `json:"relevance,omitempty"`
	Decay                                       float64 `json:"decay,omitempty"`
	ID                                          string  `json:"id"`
	Content                                     string  `json:"content"`
	Kind                                        string  `json:"kind"`
	Status                                      string  `json:"status"`
	SourceMessageID                             *string `json:"source_message_id"`
	CreatedAt                                   string  `json:"created_at"`
	UpdatedAt                                   string  `json:"updated_at"`
	SourceContent                               *string `json:"source_content"`
	SourceConversationID                        *string `json:"source_conversation_id"`
}

type MemoryInput struct {
	Content string `json:"content"`
	Kind    string `json:"kind"`
}

func (m *MemoryInput) Validate() error {
	m.Content, m.Kind = strings.TrimSpace(m.Content), strings.TrimSpace(m.Kind)
	if !validLength(m.Content, 1, 2000) {
		return fmt.Errorf("记忆内容须为 1 到 2000 个字符")
	}
	switch m.Kind {
	case "fact", "preference", "event", "agreement", "episode":
		return nil
	default:
		return fmt.Errorf("记忆类型无效")
	}
}

// Job 承载后台记忆任务，除单条来源外也可通过会话和序号范围描述一次周期提取。
type Job struct {
	Kind            string
	ConversationID  string
	StartSequence   int64
	EndSequence     int64
	Epoch           int64
	MemoryID        string
	Payload         json.RawMessage
	ID              string
	SourceMessageID string
	Content         string
	CreatedAt       string
	Attempts        int
	MemoryAllowed   int
}

func (s *Settings) validateProfiles() error {
	if len(s.Profiles) < 1 || len(s.Profiles) > 64 {
		return fmt.Errorf("请保留 1 到 64 个模型连接")
	}
	ids := make(map[string]bool)
	for i := range s.Profiles {
		p := &s.Profiles[i]
		p.ID, p.Name, p.BaseURL = strings.TrimSpace(p.ID), strings.TrimSpace(p.Name), strings.TrimSpace(p.BaseURL)
		p.Model, p.APIKeyEnv, p.Adapter = strings.TrimSpace(p.Model), strings.TrimSpace(p.APIKeyEnv), strings.TrimSpace(p.Adapter)
		if !profileIDPattern.MatchString(p.ID) || !validLength(p.Name, 1, 64) || ids[p.ID] {
			return fmt.Errorf("模型连接的标识和名称无效，标识须唯一")
		}
		ids[p.ID] = true
		// A missing capability list in legacy files means a text connection.
		if p.Capabilities == nil {
			p.Capabilities = []string{"chat"}
		}
		if p.Quality != "" && p.Quality != "strong" && p.Quality != "balanced" && p.Quality != "light" {
			return fmt.Errorf("模型质量声明须为strong/balanced/light或留空")
		}
		for _, source := range []string{p.CapabilitySource, p.QualitySource} {
			if source != "" && source != "api" && source != "manual" && source != "catalog" && source != "planner" {
				return fmt.Errorf("模型元数据来源无效")
			}
		}
		if p.Thinking != "" && p.Thinking != "disabled" && p.Thinking != "enabled" {
			return fmt.Errorf("思考模式须为默认、disabled 或 enabled")
		}
		if p.EmbeddingDimensions < 0 || p.EmbeddingDimensions > 65536 {
			return fmt.Errorf("向量维度须为 0–65536")
		}
		if p.ContextWindow == 0 {
			p.ContextWindow = 32768
		}
		if p.EmbeddingVersion == "" {
			p.EmbeddingVersion = "1"
		}
		if p.ContextWindow < 1024 || p.ContextWindow > 2000000 || !validLength(p.EmbeddingVersion, 1, 64) {
			return fmt.Errorf("模型上下文上限或嵌入版本无效")
		}
		if len(p.Capabilities) == 0 || len(p.Capabilities) > 12 {
			return fmt.Errorf("每个模型连接须声明至少一种能力")
		}
		seen := map[string]bool{}
		for _, capability := range p.Capabilities {
			if seen[capability] || operationKind(capability) == "" {
				return fmt.Errorf("模型能力无效或重复")
			}
			seen[capability] = true
			if len(p.Operations) == 0 && !adapterSupports(p.Adapter, capability) {
				return fmt.Errorf("%s 协议不支持 %s 能力", p.Adapter, capability)
			}
		}
		if p.ImageAPI == "" {
			p.ImageAPI = "images"
		}
		if p.ImageSize == "" {
			p.ImageSize = "1024x1024"
		}
		if (p.ImageAPI != "images" && p.ImageAPI != "chat") || !regexp.MustCompile(`^(auto|[0-9]{3,4}x[0-9]{3,4})$`).MatchString(p.ImageSize) {
			return fmt.Errorf("图片接口须为 images/chat，尺寸须为 auto 或 宽x高")
		}
		p.Voice, p.Language = strings.TrimSpace(p.Voice), strings.TrimSpace(p.Language)
		if p.ResponseFormat == "" {
			p.ResponseFormat = "mp3"
		}
		if !validLength(p.Voice, 0, 100) || !validLength(p.Language, 0, 16) || (p.ResponseFormat != "mp3" && p.ResponseFormat != "wav") {
			return fmt.Errorf("请检查音色、识别语言和音频格式（mp3/wav）")
		}
		if !validAdapter(p.Adapter) || !validLength(p.Model, 0, 200) || !validLength(p.BaseURL, 0, 2048) {
			return fmt.Errorf("模型协议、标识或接口地址无效")
		}
		if err := validateAPIPaths(p.Paths); err != nil {
			return err
		}
		if p.Adapter == "siliconflow" && p.Supports("image") && p.ImageAPI == "chat" {
			return fmt.Errorf("硅基流动图片输出请使用 Images 接口")
		}
		if p.BaseURL != "" {
			parsed, err := url.Parse(p.BaseURL)
			if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" ||
				parsed.User != nil || parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" {
				return fmt.Errorf("使用不包含凭据、查询参数和片段的 HTTP(S) 接口地址")
			}
			p.BaseURL = strings.TrimRight(p.BaseURL, "/")
		}
		if p.APIKeyEnv != "" && !keyReferencePattern.MatchString(p.APIKeyEnv) {
			return fmt.Errorf("密钥环境变量须以 PARTNER_MODEL_ 开头")
		}
		if math.IsNaN(p.Temperature) || math.IsInf(p.Temperature, 0) || p.Temperature < 0 || p.Temperature > 2 ||
			p.MaxOutputTokens < 0 {
			return fmt.Errorf("请检查温度和输出长度的取值范围")
		}

		if len(p.Operations) > 0 {
			if len(p.Operations) > 24 || !containsString([]string{"generation", "image", "transcription", "speech", "embedding", "rerank", "video", "audio_generation", "composite"}, p.Kind) {
				return fmt.Errorf("模型类型无效，或操作数量超过 24")
			}
			for id, op := range p.Operations {
				if err := validateOperation(id, op, *p); err != nil {
					return fmt.Errorf("模型操作 %s：%w", id, err)
				}
			}
		} else if p.Kind != "" {
			return fmt.Errorf("类型化模型须配置至少一个操作")
		}
	}
	return nil
}
