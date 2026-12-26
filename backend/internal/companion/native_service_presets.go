package companion

// 这些预设明确指定供应商原生协议，用户仍可自行选择其他兼容配置。
// Native wire formats are optional presets, never vendor-name inference rules.
func nativeServicePresets() []ServicePreset {
	temperature := .5
	profile := func(id, name, kind, endpoint string, operations map[string]ModelOperation) Profile {
		p := DefaultSettings().Profiles[0]
		p.ID, p.Name, p.Kind, p.EndpointID = id, name, kind, endpoint
		p.APIKeyEnv, p.Thinking, p.Model = "", "", ""
		p.Capabilities = nil
		p.Operations = operations
		return p
	}
	asr := profile("dashscope-native-asr", "录音与实时转文字 · 原生语音任务", "transcription", "dashscope-native", map[string]ModelOperation{
		"file": {Capability: "stt", Protocol: "dashscope.asr.task", Version: 1, Invocation: "request_response", Parameters: OperationParameters{ModelID: "your-asr-model", Extra: map[string]any{"chunk_bytes": 6400, "packet_interval_ms": 200}}, Media: MediaOptions{InputSource: "upload", Container: "wav", SampleRate: 16000, Channels: 1}, Execution: ExecutionPolicy{TimeoutSeconds: 180}},
		"live": {Capability: "stt_stream", Protocol: "dashscope.asr.task", Version: 1, Invocation: "duplex_stream", Parameters: OperationParameters{ModelID: "your-asr-model"}, Media: MediaOptions{InputSource: "stream", Container: "pcm", Encoding: "pcm_s16le", SampleRate: 16000, Channels: 1}, Execution: ExecutionPolicy{TimeoutSeconds: 1800}},
	})
	tts := profile("dashscope-native-tts", "消息朗读与通话播报 · 增量文本任务", "speech", "dashscope-native", map[string]ModelOperation{
		"read": {Capability: "tts", Protocol: "dashscope.tts.task", Version: 1, Invocation: "server_stream", Parameters: OperationParameters{ModelID: "your-tts-model", Speech: &SpeechOptions{VoiceID: "your-authorized-voice", Format: "mp3"}}, Media: MediaOptions{SampleRate: 24000, Channels: 1}},
		"live": {Capability: "tts_stream", Protocol: "dashscope.tts.task", Version: 1, Invocation: "duplex_stream", Parameters: OperationParameters{ModelID: "your-tts-model", Speech: &SpeechOptions{VoiceID: "your-authorized-voice", Format: "pcm"}}, Media: MediaOptions{Encoding: "pcm_s16le", SampleRate: 24000, Channels: 1}, Execution: ExecutionPolicy{TimeoutSeconds: 1800}},
	})
	realtime := profile("openai-native-transcription", "实时字幕 · Realtime transcription", "transcription", "openai-native-transcription", map[string]ModelOperation{
		"live": {Capability: "stt_stream", Protocol: "openai.realtime.transcription", Version: 1, Invocation: "duplex_stream", Parameters: OperationParameters{ModelID: "your-transcription-model", Extra: map[string]any{"local_commit": true}}, Media: MediaOptions{InputSource: "stream", Container: "pcm", Encoding: "pcm_s16le", SampleRate: 24000, Channels: 1}, Execution: ExecutionPolicy{TimeoutSeconds: 1800}},
	})
	bedrock := profile("bedrock-native-conversation", "文字与图片理解 · Converse", "generation", "bedrock-native", map[string]ModelOperation{
		"chat":   {Capability: "chat", Protocol: "bedrock.converse", Version: 1, Invocation: "server_stream", Parameters: OperationParameters{ModelID: "your-model-or-inference-profile-id", Generation: &GenerationOptions{Temperature: &temperature, MaxOutputTokens: 2048, ContextWindow: 32768}}},
		"vision": {Capability: "vision", Protocol: "bedrock.converse", Version: 1, Invocation: "server_stream", Parameters: OperationParameters{ModelID: "your-model-or-inference-profile-id", Generation: &GenerationOptions{Temperature: &temperature, MaxOutputTokens: 2048, ContextWindow: 32768}}},
	})
	geminiLive := profile("gemini-live", "实时文字、识别与语音输出 · Live", "composite", "gemini-live", map[string]ModelOperation{})
	for _, cap := range []string{"chat", "vision", "stt_stream", "tts_stream"} {
		geminiLive.Operations[cap] = ModelOperation{Capability: cap, Protocol: "gemini.live", Version: 1, Invocation: "duplex_stream", Parameters: OperationParameters{ModelID: "your-live-model"}, Execution: ExecutionPolicy{TimeoutSeconds: 1800}}
	}
	interactions := profile("gemini-interactions", "文字、图片与录音 · Interactions", "composite", "gemini-interactions", map[string]ModelOperation{})
	for _, cap := range []string{"chat", "vision", "image", "stt", "tts"} {
		mode := "request_response"
		if cap == "chat" || cap == "vision" {
			mode = "server_stream"
		}
		interactions.Operations[cap] = ModelOperation{Capability: cap, Protocol: "gemini.interactions", Version: 1, Invocation: mode, Parameters: OperationParameters{ModelID: "your-model-for-" + cap}}
	}
	rtc := profile("openai-webrtc", "实时文字与音频 · WebRTC", "composite", "openai-webrtc", map[string]ModelOperation{})
	for _, cap := range []string{"chat", "vision", "stt_stream", "tts_stream"} {
		rtc.Operations[cap] = ModelOperation{Capability: cap, Protocol: "openai.realtime.webrtc", Version: 1, Invocation: "duplex_stream", Parameters: OperationParameters{ModelID: "your-model-for-" + cap}, Execution: ExecutionPolicy{TimeoutSeconds: 1800}}
	}
	return []ServicePreset{
		{ID: "gemini-live", Name: "实时会话 · Gemini Live", Description: "原生 setup/音频/字幕/工具与取消事件。按实际模型配置 responseModalities、转写和音色；独立识别和合成仍可绑定不同模型。未配置额度或密钥。", DocsURL: "https://aistudio.google.com/api-reference/live", Endpoint: ModelEndpoint{ID: "gemini-live", Name: "Gemini Live", Adapter: "explicit", BaseURL: "https://generativelanguage.googleapis.com", APIKeyEnv: "PARTNER_MODEL_GEMINI_KEY", Auth: &EndpointAuth{Type: "header_api_key", Header: "x-goog-api-key", SecretRef: "PARTNER_MODEL_GEMINI_KEY"}, Enabled: true}, Models: []Profile{geminiLive}},
		{ID: "gemini-interactions", Name: "文字、图片与音频 · Gemini Interactions", Description: "原生 Step 与函数参数流。每个能力分别填写账号支持的模型；默认 store=false，未承诺同一模型支持所有输出。", DocsURL: "https://aistudio.google.com/api-reference/interactions-api/create-interaction", Endpoint: ModelEndpoint{ID: "gemini-interactions", Name: "Gemini Interactions", Adapter: "explicit", BaseURL: "https://generativelanguage.googleapis.com", APIKeyEnv: "PARTNER_MODEL_GEMINI_KEY", Auth: &EndpointAuth{Type: "header_api_key", Header: "x-goog-api-key", SecretRef: "PARTNER_MODEL_GEMINI_KEY"}, Enabled: true}, Models: []Profile{interactions}},
		{ID: "openai-webrtc", Name: "实时会话 · Realtime WebRTC", Description: "后端 SDP、PCMU 音轨和数据通道。需要可用 UDP 或显式配置 TURN；转写与生成分别填写支持的模型。浏览器录音权限仍受访问来源规则约束。", DocsURL: "https://developers.openai.com/api/docs/guides/voice-webrtc?api=realtime", Endpoint: ModelEndpoint{ID: "openai-webrtc", Name: "Realtime WebRTC", Adapter: "explicit", BaseURL: "https://api.openai.com", APIKeyEnv: "PARTNER_MODEL_OPENAI_KEY", Auth: &EndpointAuth{Type: "bearer", SecretRef: "PARTNER_MODEL_OPENAI_KEY"}, Enabled: true}, Models: []Profile{rtc}},
		{ID: "dashscope-native", Name: "录音、实时识别与语音合成 · DashScope 原生任务", Description: "原生 run-task / continue-task / finish-task 及二进制音频。请按区域修改地址，并填写账号支持的模型和音色；添加后仍需选择功能分配。", DocsURL: "https://help.aliyun.com/zh/model-studio/websocket-for-paraformer-real-time-service", Endpoint: ModelEndpoint{ID: "dashscope-native", Name: "DashScope 原生语音", Adapter: "explicit", BaseURL: "https://dashscope.aliyuncs.com", APIKeyEnv: "PARTNER_MODEL_DASHSCOPE_KEY", Auth: &EndpointAuth{Type: "bearer", SecretRef: "PARTNER_MODEL_DASHSCOPE_KEY"}, Enabled: true}, Models: []Profile{asr, tts}},
		{ID: "openai-native-transcription", Name: "实时转文字 · OpenAI Realtime", Description: "后端 WebSocket 转写并输出字幕；不是语音到语音或浏览器 WebRTC。默认本地断句提交，可按模型要求配置服务端 VAD 和转写参数。", DocsURL: "https://developers.openai.com/api/docs/guides/realtime-transcription", Endpoint: ModelEndpoint{ID: "openai-native-transcription", Name: "Realtime transcription", Adapter: "explicit", BaseURL: "https://api.openai.com", APIKeyEnv: "PARTNER_MODEL_OPENAI_KEY", Auth: &EndpointAuth{Type: "bearer", SecretRef: "PARTNER_MODEL_OPENAI_KEY"}, Enabled: true}, Models: []Profile{realtime}},
		{ID: "bedrock-native", Name: "文字与图片理解 · Bedrock Converse", Description: "原生 JSON / AWS EventStream。此示例使用 SigV4，可在连接中改用账号支持的 Bearer 等鉴权。区域、模型或推理配置 ID 均须按账号填写。", DocsURL: "https://docs.aws.amazon.com/bedrock/latest/APIReference/API_runtime_Converse.html", Endpoint: ModelEndpoint{ID: "bedrock-native", Name: "Bedrock Converse", Adapter: "explicit", BaseURL: "https://bedrock-runtime.us-west-2.amazonaws.com", APIKeyEnv: "PARTNER_MODEL_AWS_SECRET", Auth: &EndpointAuth{Type: "aws_sigv4", AccessKeyRef: "PARTNER_MODEL_AWS_ACCESS_ID", SecretRef: "PARTNER_MODEL_AWS_SECRET", Region: "us-west-2", Service: "bedrock"}, Enabled: true}, Models: []Profile{bedrock}},
	}
}
