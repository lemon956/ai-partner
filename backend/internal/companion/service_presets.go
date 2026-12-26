package companion

import "net/http"

type ServiceProtocol struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Capabilities []string          `json:"capabilities"`
	Paths        map[string]string `json:"paths"`
}

// ServicePreset 封装常用服务的默认连接信息和可选协议，密钥仍由部署者单独提供。
type ServicePreset struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	DocsURL     string        `json:"docs_url"`
	Endpoint    ModelEndpoint `json:"endpoint"`
	Models      []Profile     `json:"models"`
}

type SearchPreset struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Settings    SearchSettings `json:"settings"`
}

type ServiceOptions struct {
	RoleInvocations map[string][]string    `json:"role_invocations"`
	Drivers         []ProtocolDefinition   `json:"drivers"`
	Adapters        []ProtocolDefinition   `json:"adapters"`
	Invocations     []InvocationDefinition `json:"invocations"`
	Protocols       []ServiceProtocol      `json:"protocols"`
	Models          []ServicePreset        `json:"models"`
	Search          []SearchPreset         `json:"search"`
}

// Presets are copied into the user's draft. They never activate a binding or contain credentials.
// Model identifiers are editable examples, not a guarantee about availability or free quotas.
// 整理管理端可选的模型与外部服务配置，减少前端重复维护协议清单。
func serviceOptions() ServiceOptions {
	model := func(id, name, remote string, capabilities ...string) Profile {
		p := DefaultSettings().Profiles[0]
		p.ID, p.Name, p.Model, p.Capabilities = id, name, remote, capabilities
		p.APIKeyEnv = ""
		return p
	}
	sense := model("sensevoice", "录音转文字 · SenseVoice", "FunAudioLLM/SenseVoiceSmall", "stt")
	kolors := model("kolors", "图片生成与编辑 · Kolors", "Kwai-Kolors/Kolors", "image")
	kolors.ImageAPI, kolors.ImageSize = "images", "1024x1024"
	embedding := model("bge-m3", "记忆文本向量化 · BGE-M3", "BAAI/bge-m3", "embedding")
	rerank := model("bge-reranker", "候选结果重排 · BGE", "BAAI/bge-reranker-v2-m3", "rerank")
	whisper := model("whisper", "录音转文字 · Whisper", "whisper-large-v3-turbo", "stt")
	whisper.Language = "zh"
	azureSTT := model("azure-stt", "录音转文字 · Azure", "azure-speech", "stt")
	azureSTT.Language = "zh-CN"
	azureTTS := model("azure-tts", "文字转语音 · Azure", "azure-speech", "tts")
	azureTTS.Language, azureTTS.Voice = "zh-CN", "zh-CN-XiaoxiaoNeural"
	eleven := model("eleven-tts", "文字转语音 · ElevenLabs", "eleven_multilingual_v2", "tts")
	eleven.Voice = "JBFqnCBsd6RMkjVDRZzb"
	gemini := model("gemini", "文字对话与图片理解 · Gemini", "gemini-2.5-flash-lite", "chat", "vision")
	siliconPaths := map[string]string{}
	for key, path := range compatiblePaths {
		siliconPaths[key] = path
	}
	siliconPaths["image_edit"] = "/images/generations"
	preset := func(id, name, adapter, base, key, description, docs string, models ...Profile) ServicePreset {
		endpoint := ModelEndpoint{ID: id, Name: name, Adapter: adapter, BaseURL: base, APIKeyEnv: key, Enabled: true}
		for i := range models {
			models[i].EndpointID = id
		}
		return ServicePreset{ID: id, Name: name, Description: description, DocsURL: docs, Endpoint: endpoint, Models: models}
	}
	options := ServiceOptions{
		RoleInvocations: purposeInvocations(),
		Protocols: []ServiceProtocol{
			{ID: "volcengine_asr_stream", Name: "实时语音转文字 · 双向流 · 火山", Capabilities: []string{"stt_stream"}, Paths: map[string]string{"stt_stream": "/api/v3/speech-to-text/realtime"}},
			{ID: "volcengine_tts_stream", Name: "实时语音合成 · 双向流 · 火山", Capabilities: []string{"tts_stream"}, Paths: map[string]string{"tts_stream": "/api/v3/text-to-speech"}},
			{ID: "volcengine_ark", Name: "火山方舟（含 LLM 重排）", Capabilities: []string{"chat", "vision", "image", "embedding", "rerank"}, Paths: map[string]string{"models": "/models", "chat": "/chat/completions", "image": "/images/generations", "image_edit": "/images/generations", "embedding": "/embeddings/multimodal", "rerank": "/chat/completions"}},
			{ID: "volcengine_asr", Name: "录音转文字 · 同步响应 · 火山", Capabilities: []string{"stt"}, Paths: map[string]string{"stt": "/api/v3/auc/bigmodel/recognize/flash"}},
			{ID: "volcengine_tts", Name: "文字转语音 · 流式响应 · 火山", Capabilities: []string{"tts"}, Paths: map[string]string{"tts": "/api/v3/text-to-speech"}},
			{ID: "compatible", Name: "通用兼容接口", Capabilities: []string{"chat", "vision", "image", "stt", "tts", "embedding", "rerank"}, Paths: compatiblePaths},
			{ID: "siliconflow", Name: "硅基流动", Capabilities: []string{"chat", "vision", "image", "stt", "tts", "embedding", "rerank"}, Paths: siliconPaths},
			{ID: "azure_speech", Name: "Azure Speech", Capabilities: []string{"stt", "tts"}, Paths: map[string]string{"stt": "/speech/recognition/conversation/cognitiveservices/v1", "tts": "/cognitiveservices/v1"}},
			{ID: "elevenlabs", Name: "ElevenLabs TTS", Capabilities: []string{"tts"}, Paths: map[string]string{"tts": "/text-to-speech"}},
		},
		Models: []ServicePreset{
			preset("siliconflow", "硅基流动", "siliconflow", "https://api.siliconflow.cn/v1", "PARTNER_MODEL_SILICONFLOW_KEY", "添加 STT、生图、记忆向量与重排示例；使用硅基流动专用图片格式。价格和限额以控制台为准。", "https://siliconflow.cn/pricing", sense, kolors, embedding, rerank),
			preset("groq", "Groq Whisper", "compatible", "https://api.groq.com/openai/v1", "PARTNER_MODEL_GROQ_KEY", "使用通用转录协议；先填写 Key，再将模型绑定到 STT。", "https://console.groq.com/docs/speech-to-text", whisper),
			preset("azure-stt", "Azure Speech STT", "azure_speech", "https://eastasia.stt.speech.microsoft.com", "PARTNER_MODEL_AZURE_SPEECH_KEY", "请将 eastasia 改为 Speech 资源区域。短音频 REST 使用 16 kHz 单声道 PCM WAV，最多 60 秒，不返回中间识别结果。", "https://learn.microsoft.com/en-us/azure/ai-services/speech-service/rest-speech-to-text-short", azureSTT),
			preset("azure-tts", "Azure Speech TTS", "azure_speech", "https://eastasia.tts.speech.microsoft.com", "PARTNER_MODEL_AZURE_SPEECH_KEY", "请将 eastasia 改为 Speech 资源区域；可修改语言、音色与 MP3/WAV 格式。与 Azure STT 可共用密钥引用。", "https://learn.microsoft.com/en-us/azure/ai-services/speech-service/rest-text-to-speech", azureTTS),
			preset("elevenlabs", "ElevenLabs TTS", "elevenlabs", "https://api.elevenlabs.io/v1", "PARTNER_MODEL_ELEVENLABS_KEY", "请确认账户可用的模型和 voice_id；音色与模型可以替换。WAV 使用 16 kHz PCM 转封装。", "https://elevenlabs.io/docs/api-reference/text-to-speech/convert", eleven),
			preset("gemini", "文字对话与图片理解 · Gemini", "compatible", "https://generativelanguage.googleapis.com/v1beta/openai", "PARTNER_MODEL_GEMINI_KEY", "使用 Google 官方 OpenAI 兼容端点；请确认控制台可用模型。该预设用于文字和图片理解，图片生成需单独配置。", "https://ai.google.dev/gemini-api/docs/openai", gemini),
		},
		Search: []SearchPreset{
			{ID: "compatible", Name: "网络搜索 · JSON 接口", Description: "POST /search，发送 query、max_results；返回 results 数组，包含 title、url、content。", Settings: SearchSettings{Provider: "compatible", MaxResults: 5}},
			{ID: "tavily", Name: "网络搜索 · Tavily", Description: "填写 Tavily API Key；免费额度与调用消耗以控制台为准。", Settings: SearchSettings{Provider: "tavily", BaseURL: "https://api.tavily.com", APIKeyEnv: "PARTNER_TOOL_SEARCH_KEY", MaxResults: 5}},
			{ID: "searxng", Name: "网络搜索 · SearXNG", Description: "填写自己的 SearXNG 根地址，并在服务端启用 JSON 输出。", Settings: SearchSettings{Provider: "searxng", MaxResults: 5}},
		},
	}
	options.Models = append(options.Models, volcenginePresets("PARTNER_MODEL_API_KEY", "PARTNER_MODEL_VOLCENGINE_SPEECH_KEY")...)
	options.Models = append(options.Models, nativeServicePresets()...)
	options.Adapters = protocolDefinitions()
	options.Drivers = protocolDefinitions()
	options.Invocations = invocationDefinitions
	for i := range options.Models {
		preset := &options.Models[i]
		migrateEndpointAuth(&preset.Endpoint)
		for j := range preset.Models {
			p := &preset.Models[j]
			p.Adapter = preset.Endpoint.Adapter
			p.Paths = preset.Endpoint.Paths
			migrateModelOperations(p)
		}
	}
	return options
}

func (s *Server) servicePresets(w http.ResponseWriter, r *http.Request) error {
	options := serviceOptions()
	options.Drivers = protocolDefinitions()
	if s.Store != nil || s.Manager != nil {
		settings, err := s.currentSettings(r.Context())
		if err != nil {
			return err
		}
		options.Adapters, err = settings.protocolDefinitions()
		if err != nil {
			return err
		}
	}
	writeJSON(w, 200, options)
	return nil
}
