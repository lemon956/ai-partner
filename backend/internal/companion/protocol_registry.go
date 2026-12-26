package companion

import (
	"context"
	"fmt"
	"sort"
	"unicode/utf8"
)

// ProtocolAdapter 是协议声明和实际执行函数的对应表，同一协议可以支持多种调用方式。
type ProtocolAdapter struct {
	Jobs          JobProtocol
	Live          func(context.Context, *CompatibleProvider, Profile, LiveOptions) (LiveSession, error)
	Native        func(context.Context, *CompatibleProvider, Profile, NativeRequest, func(NativeEvent) error) (NativeResponse, error)
	Tasks         PollingProtocol
	Definition    ProtocolDefinition
	LegacyAdapter string
	Chat          func(context.Context, *CompatibleProvider, Profile, []ModelMessage, func(ProviderDelta) error) error
	Transcribe    func(context.Context, *CompatibleProvider, Profile, []byte, string) (string, error)
	GenerateAudio func(context.Context, *CompatibleProvider, Profile, string) (ReplyAudio, error)
	Speech        func(context.Context, *CompatibleProvider, Profile, string) ([]byte, string, error)
	Images        func(context.Context, *CompatibleProvider, Profile, string, []ImageInput) ([]ImageInput, error)
	Embed         func(context.Context, *CompatibleProvider, Profile, []string) (EmbeddingBatch, error)
	Rerank        func(context.Context, *CompatibleProvider, Profile, string, []string) ([]float64, error)
	ASR           func(context.Context, *CompatibleProvider, Profile, VoiceSettings) (ASRStream, error)
	TTS           func(context.Context, *CompatibleProvider, Profile) (SpeechStream, error)
}

var protocolRegistry map[string]ProtocolAdapter

func init() { protocolRegistry = buildProtocolRegistry() }

func protocolDefinitions() []ProtocolDefinition {
	out := []ProtocolDefinition{}
	for _, a := range protocolRegistry {
		d := a.Definition
		d.Fields = protocolFields(d)
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// 构建内置协议注册表。新增协议时要同时检查能力声明、请求执行入口及管理端可编辑字段。
func buildProtocolRegistry() map[string]ProtocolAdapter {
	registry := map[string]ProtocolAdapter{}
	add := func(id, name, legacy, transport, framing, modelField string, caps, modes, sources []string, paths map[string]string) {
		a := ProtocolAdapter{Definition: ProtocolDefinition{ID: id, Name: name, Version: 1, Capabilities: caps, Invocations: modes, Transport: transport, Framing: framing, Paths: paths, ModelField: modelField, InputSources: sources}, LegacyAdapter: legacy}
		for _, capability := range caps {
			switch capability {
			case "chat", "vision", "video_understanding":
				a.Chat = func(ctx context.Context, p *CompatibleProvider, v Profile, m []ModelMessage, emit func(ProviderDelta) error) error {
					return p.legacyStreamMultimodal(ctx, v, m, emit)
				}
			case "image":
				a.Images = func(ctx context.Context, p *CompatibleProvider, v Profile, text string, inputs []ImageInput) ([]ImageInput, error) {
					return p.legacyGenerateImages(ctx, v, text, inputs)
				}
			case "stt":
				a.Transcribe = func(ctx context.Context, p *CompatibleProvider, v Profile, data []byte, name string) (string, error) {
					return p.legacyTranscribe(ctx, v, data, name)
				}
			case "tts":
				a.Speech = func(ctx context.Context, p *CompatibleProvider, v Profile, text string) ([]byte, string, error) {
					return p.legacySynthesize(ctx, v, text)
				}
			case "embedding":
				a.Embed = func(ctx context.Context, p *CompatibleProvider, v Profile, texts []string) (EmbeddingBatch, error) {
					return p.legacyEmbed(ctx, v, texts)
				}
			case "rerank":
				a.Rerank = func(ctx context.Context, p *CompatibleProvider, v Profile, q string, docs []string) ([]float64, error) {
					return p.legacyRerank(ctx, v, q, docs)
				}
			case "stt_stream":
				a.ASR = func(ctx context.Context, p *CompatibleProvider, v Profile, o VoiceSettings) (ASRStream, error) {
					return p.legacyOpenASR(ctx, v, o)
				}
			case "tts_stream":
				a.TTS = func(ctx context.Context, p *CompatibleProvider, v Profile) (SpeechStream, error) {
					return p.legacyOpenTTS(ctx, v)
				}
			}
		}
		registry[id] = a
	}
	request := []string{"request_response"}
	stream := []string{"server_stream"}
	duplex := []string{"duplex_stream"}
	add("openai.chat_completions", "文字对话、图片理解/输出与重排 · Chat Completions", "compatible", "http", "json / sse", "model_id", []string{"chat", "vision", "image", "rerank"}, []string{"request_response", "server_stream"}, nil, map[string]string{"chat": "/chat/completions"})
	add("volc.video_understanding", "视频理解 · 火山 Chat API", "volcengine_ark", "http", "json / sse", "model_id", []string{"video_understanding"}, []string{"request_response", "server_stream"}, []string{"inline"}, map[string]string{"chat": "/chat/completions"})
	vu := registry["volc.video_understanding"]
	vu.Definition.Driver = "volc.video_understanding"
	vu.Definition.Fields = []ProtocolField{{Path: "parameters.model_id", Label: "供应商视频理解模型 ID", Type: "text", Required: true}, {Path: "parameters.generation.max_output_tokens", Label: "输出上限", Type: "number"}}
	registry[vu.Definition.ID] = vu
	aImages := registry["openai.chat_completions"]
	aImages.Images = chatImages
	aImages.Definition.CapabilityInvocations = map[string][]string{"image": {"server_stream"}}
	registry[aImages.Definition.ID] = aImages
	add("openai.images", "图片生成与编辑 · OpenAI 兼容", "compatible", "http", "json / multipart", "model_id", []string{"image"}, request, []string{"inline", "upload"}, map[string]string{"image": "/images/generations", "image_edit": "/images/edits"})
	add("openai.transcription", "录音转文字 · 同步响应 · OpenAI 兼容", "compatible", "http", "multipart / json", "model_id", []string{"stt"}, request, []string{"upload"}, map[string]string{"stt": "/audio/transcriptions"})
	add("openai.speech", "文字转语音 · 完整响应 · OpenAI 兼容", "compatible", "http", "json / audio", "model_id", []string{"tts"}, request, nil, map[string]string{"tts": "/audio/speech"})
	add("openai.embeddings", "文本向量化 · OpenAI 兼容", "compatible", "http", "json", "model_id", []string{"embedding"}, request, nil, map[string]string{"embedding": "/embeddings"})
	add("cohere.rerank", "相关性重排 · Cohere 兼容", "compatible", "http", "json", "model_id", []string{"rerank"}, request, nil, map[string]string{"rerank": "/rerank"})
	add("volc.seedream", "图片生成与编辑 · 火山", "volcengine_ark", "http", "json", "model_id", []string{"image"}, request, []string{"inline"}, map[string]string{"image": "/images/generations", "image_edit": "/images/generations"})
	add("volc.multimodal_embeddings", "文本向量化 · 火山多模态接口", "volcengine_ark", "http", "json", "model_id", []string{"embedding"}, request, nil, map[string]string{"embedding": "/embeddings/multimodal"})
	add("volc.asr.flash", "录音转文字 · 同步响应 · 火山", "volcengine_asr", "http", "json", "resource_id", []string{"stt"}, request, []string{"upload"}, map[string]string{"stt": "/api/v3/auc/bigmodel/recognize/flash"})
	add("volc.asr.standard", "录音转文字 · 异步任务 · 火山", "volcengine_asr", "http", "json", "resource_id", []string{"stt"}, []string{"async_poll"}, []string{"accessible_url"}, map[string]string{"stt": "/api/v3/auc/bigmodel/submit", "query": "/api/v3/auc/bigmodel/query"})
	a := registry["volc.asr.standard"]
	a.Tasks = standardASRTaskProtocol{}
	a.Transcribe = func(ctx context.Context, p *CompatibleProvider, v Profile, data []byte, name string) (string, error) {
		return p.standardTranscribe(ctx, v, data, name)
	}
	registry[a.Definition.ID] = a
	add("volc.asr.upload", "录音转文字 · 音频分片直传 · 火山", "volcengine_asr", "websocket", "binary + gzip / json", "resource_id", []string{"stt"}, request, []string{"upload"}, map[string]string{"stt": "/api/v3/sauc/bigmodel_nostream"})
	upload := registry["volc.asr.upload"]
	upload.Transcribe = func(ctx context.Context, p *CompatibleProvider, v Profile, data []byte, name string) (string, error) {
		return p.saucTranscribe(ctx, v, data, name)
	}
	registry[upload.Definition.ID] = upload
	add("volc.asr.realtime", "实时语音转文字 · 双向流 · 火山", "volcengine_asr_stream", "websocket", "json + base64 pcm", "model_id", []string{"stt_stream"}, duplex, []string{"stream"}, map[string]string{"stt_stream": "/api/v3/speech-to-text/realtime"})
	add("volc.tts.http_stream", "文字转语音 · 流式响应 · 火山", "volcengine_tts", "http", "jsonl + base64 audio", "model_id", []string{"tts"}, stream, nil, map[string]string{"tts": "/api/v3/text-to-speech"})
	add("volc.tts.websocket", "实时语音合成 · 双向流 · 火山", "volcengine_tts_stream", "websocket", "json + base64 pcm", "model_id", []string{"tts_stream"}, duplex, nil, map[string]string{"tts_stream": "/api/v3/text-to-speech"})
	add("azure.short_asr", "录音转文字 · 同步响应 · Azure", "azure_speech", "http", "binary wav / json", "model_id", []string{"stt"}, request, []string{"upload"}, map[string]string{"stt": "/speech/recognition/conversation/cognitiveservices/v1"})
	add("azure.ssml", "文字转语音 · 完整响应 · SSML", "azure_speech", "http", "ssml / audio", "model_id", []string{"tts"}, request, nil, map[string]string{"tts": "/cognitiveservices/v1"})
	add("elevenlabs.tts", "文字转语音 · 完整响应 · ElevenLabs", "elevenlabs", "http", "json / audio", "model_id", []string{"tts"}, request, nil, map[string]string{"tts": "/text-to-speech"})
	add("siliconflow.transcription", "录音转文字 · 同步响应 · 硅基流动", "siliconflow", "http", "multipart / json", "model_id", []string{"stt"}, request, []string{"upload"}, map[string]string{"stt": "/audio/transcriptions"})
	add("siliconflow.images", "图片生成与编辑 · 硅基流动", "siliconflow", "http", "json", "model_id", []string{"image"}, request, []string{"inline"}, map[string]string{"image": "/images/generations", "image_edit": "/images/generations"})
	// Protocols are registered with executable handlers; no unimplemented entries are offered as usable.
	for _, d := range generationProtocolDefinitions() {
		a := ProtocolAdapter{Definition: d, LegacyAdapter: "compatible", Chat: runGenerationProtocol}
		registry[d.ID] = a
	}
	for _, sound := range []ProtocolAdapter{audioGenerationAdapter(), seedAudioAdapter()} {
		registry[sound.Definition.ID] = sound
	}
	task := genericTaskAdapter()
	registry[task.Definition.ID] = task
	video := seedanceAdapter()
	registry[video.Definition.ID] = video
	job := genericJobAdapter()
	registry[job.Definition.ID] = job
	custom := genericJSONAdapter()
	registry[custom.Definition.ID] = custom
	grpc := grpcAdapter()
	registry[grpc.Definition.ID] = grpc
	interactions := interactionsAdapter()
	registry[interactions.Definition.ID] = interactions
	live := geminiLiveAdapter()
	registry[live.Definition.ID] = live
	rtc := realtimeWebRTCAdapter()
	registry[rtc.Definition.ID] = rtc
	bedrock := bedrockAdapter()
	registry[bedrock.Definition.ID] = bedrock
	dashASR := dashscopeASRAdapter()
	registry[dashASR.Definition.ID] = dashASR
	dashTTS := dashscopeTTSAdapter()
	registry[dashTTS.Definition.ID] = dashTTS
	realtimeASR := openAIRealtimeASRAdapter()
	registry[realtimeASR.Definition.ID] = realtimeASR
	definitions := builtinDefinitions()
	for id, a := range registry {
		if d, ok := definitions[id]; ok {
			a.Definition = d
			registry[id] = a
		}
		if containsString([]string{"openai.chat_completions", "openai.responses", "anthropic.messages", "gemini.generate_content", "gemini.interactions", "bedrock.converse", "ollama.chat"}, id) {
			a = registry[id]
			a.Native = runNativeGeneration
			a.Definition.NativeTools = true
			registry[id] = a
		}
		if containsString([]string{"gemini.live", "gemini.interactions", "openai.realtime.webrtc", "generic.http_job"}, id) {
			a = registry[id]
			a.Definition.Fields = []ProtocolField{{Path: "parameters.model_id", Label: "模型 ID", Type: "text", Required: true}}
			switch id {
			case "gemini.live":
				a.Definition.Fields = append(a.Definition.Fields, ProtocolField{Path: "parameters.extra.setup", Label: "Live 会话配置 JSON", Type: "json"})
			case "gemini.interactions":
				a.Definition.Fields = append(a.Definition.Fields, ProtocolField{Path: "parameters.extra.interaction", Label: "Interactions 扩展 JSON", Type: "json"})
			case "openai.realtime.webrtc":
				a.Definition.Fields = append(a.Definition.Fields, ProtocolField{Path: "parameters.extra.session", Label: "Realtime 会话配置 JSON", Type: "json"}, ProtocolField{Path: "parameters.extra.ice_servers", Label: "ICE / STUN / TURN JSON", Type: "json"}, ProtocolField{Path: "parameters.extra.local_commit", Label: "本地断句提交（需匹配模型 VAD 配置）", Type: "boolean", Capabilities: []string{"stt_stream"}})
			}
			registry[id] = a
		}
	}
	return registry
}

// 从模型选定操作中找到具体适配器，校验本轮需要的能力是否有对应实现。
func (p *CompatibleProvider) operation(profile Profile, capability string) (Profile, ProtocolAdapter, error) {

	resolved, err := profile.forOperation(capability)
	if err != nil {
		return Profile{}, ProtocolAdapter{}, ProviderError(err.Error())
	}
	// Legacy ad-hoc profiles have no catalog connection or enable switch.
	if resolved.EndpointID != "" && !resolved.Enabled {
		return Profile{}, ProtocolAdapter{}, ProviderError("模型已暂停或服务已停用，请在管理后台启用后重试。")
	}
	a, ok := resolved.adapter(resolved.resolvedOperation.Protocol)
	if !ok || resolved.resolvedOperation.Version != a.Definition.Version {
		return Profile{}, ProtocolAdapter{}, ProviderError("协议适配器未注册或版本不可用")
	}
	if !containsString(a.Definition.Capabilities, resolved.resolvedOperation.Capability) || !supportsInvocation(a.Definition, resolved.resolvedOperation.Capability, resolved.resolvedOperation.Invocation) {
		return Profile{}, ProtocolAdapter{}, ProviderError("协议与能力、调用方式不匹配")
	}
	resolved.Adapter = a.LegacyAdapter
	return resolved, a, nil
}
func unsupportedProtocol(op string) error {
	return ProviderError(fmt.Sprintf("协议适配器不支持 %s 操作", op))
}

// StreamMultimodal 负责把统一聊天消息送入选定协议，并通过增量回调返回文字和媒体。
func (p *CompatibleProvider) StreamMultimodal(ctx context.Context, v Profile, m []ModelMessage, emit func(ProviderDelta) error) error {
	if v.route != nil {
		return p.routeText(ctx, v, m, emit)
	}
	m = inputMediaReferences(m)
	cap := "chat"
	if v.resolvedOperation != nil {
		cap = v.resolvedOperation.Capability
	} else {
		for _, item := range m {
			if len(item.Images) > 0 {
				cap = "vision"
				break
			}
		}
	}
	v, a, err := p.operation(v, cap)
	if err != nil {
		return err
	}
	ctx, cancel := operationContext(ctx, v)
	defer cancel()
	if a.Chat == nil {
		return unsupportedProtocol("文字生成")
	}
	return measureChat(ctx, v, m, emit, func(ctx context.Context, emit func(ProviderDelta) error) error {
		if (v.driverID() == "openai.chat_completions" || v.driverID() == "volc.video_understanding") && v.resolvedOperation.Invocation == "request_response" {
			return runGenerationProtocol(ctx, p, v, m, emit)
		}
		return a.Chat(ctx, p, v, m, emit)
	})
}
func (p *CompatibleProvider) Transcribe(ctx context.Context, v Profile, data []byte, name string) (string, error) {
	if v.route != nil {
		return routeCall(ctx, p, v, routeInput{}, func(ctx context.Context, child Profile, _ *routeAttempt) (string, error) {
			return p.Transcribe(ctx, child, data, name)
		})
	}
	v, a, e := p.operation(v, "stt")
	if e != nil {
		return "", e
	}
	ctx, cancel := operationContext(ctx, v)
	defer cancel()
	if a.Transcribe == nil {
		return "", unsupportedProtocol("转写")
	}
	return a.Transcribe(usageUnits(ctx, audioMeasurement(data, true)), p, v, data, name)
}
func (p *CompatibleProvider) Synthesize(ctx context.Context, v Profile, text string) ([]byte, string, error) {
	if v.route != nil {
		type audio struct {
			data []byte
			mime string
		}
		result, err := routeCall(ctx, p, v, routeInput{text: text, tokens: estimatedTokens(text)}, func(ctx context.Context, child Profile, _ *routeAttempt) (audio, error) {
			data, mime, e := p.Synthesize(ctx, child, text)
			return audio{data, mime}, e
		})
		return result.data, result.mime, err
	}
	v, a, e := p.operation(v, "tts")
	if e != nil {
		return nil, "", e
	}
	ctx, cancel := operationContext(ctx, v)
	defer cancel()
	if a.Speech == nil {
		return nil, "", unsupportedProtocol("合成")
	}
	ctx, capture := captureMedia(ctx, v, map[string]float64{"characters": float64(utf8.RuneCountInString(text))})
	data, mime, err := a.Speech(ctx, p, v, text)
	capture.complete(audioMeasurement(data, false), err)
	return data, mime, err
}
func (p *CompatibleProvider) GenerateImages(ctx context.Context, v Profile, text string, inputs []ImageInput) ([]ImageInput, error) {
	if v.route != nil {
		return routeCall(ctx, p, v, routeInput{single: true, text: text}, func(ctx context.Context, child Profile, _ *routeAttempt) ([]ImageInput, error) {
			return p.GenerateImages(ctx, child, text, inputs)
		})
	}
	v, a, e := p.operation(v, "image")
	if e != nil {
		return nil, e
	}
	ctx, cancel := operationContext(ctx, v)
	defer cancel()
	if a.Images == nil {
		return nil, unsupportedProtocol("图片")
	}
	units := map[string]float64{"input_images": 0, "input_characters": float64(utf8.RuneCountInString(text))}
	measurePictures(units, inputs, true)
	ctx, capture := captureMedia(ctx, v, units)
	images, err := a.Images(ctx, p, v, text, inputs)
	out := map[string]float64{}
	measurePictures(out, images, false)
	capture.complete(out, err)
	return images, err
}
func (p *CompatibleProvider) Embed(ctx context.Context, v Profile, texts []string) (EmbeddingBatch, error) {
	if v.route != nil {
		return routeCall(ctx, p, v, routeInput{}, func(ctx context.Context, child Profile, _ *routeAttempt) (EmbeddingBatch, error) {
			return p.Embed(ctx, child, texts)
		})
	}
	v, a, e := p.operation(v, "embedding")
	if e != nil {
		return EmbeddingBatch{}, e
	}
	ctx, cancel := operationContext(ctx, v)
	defer cancel()
	if a.Embed == nil {
		return EmbeddingBatch{}, unsupportedProtocol("向量")
	}
	if p.exam != nil {
		return p.exam.embed(ctx, p, v, texts, a.Embed)
	}
	return a.Embed(ctx, p, v, texts)
}
func (p *CompatibleProvider) Rerank(ctx context.Context, v Profile, q string, docs []string) ([]float64, error) {
	if v.route != nil {
		return routeCall(ctx, p, v, routeInput{text: q, tokens: estimatedTokens(q)}, func(ctx context.Context, child Profile, _ *routeAttempt) ([]float64, error) {
			return p.Rerank(ctx, child, q, docs)
		})
	}
	v, a, e := p.operation(v, "rerank")
	if e != nil {
		return nil, e
	}
	ctx, cancel := operationContext(ctx, v)
	defer cancel()
	if v.resolvedOperation.Parameters.Rerank != nil && v.resolvedOperation.Parameters.Rerank.Strategy == "llm_scoring" {
		return p.llmRerank(ctx, v, q, docs)
	}
	if a.Rerank == nil {
		return nil, unsupportedProtocol("重排")
	}
	if p.exam != nil {
		ctx = withExamCall(ctx, v)
	}
	return a.Rerank(ctx, p, v, q, docs)
}

// OpenASR 创建跨多个音频分片复用的识别会话，录音文件转写由 Transcribe 单独处理。
func (p *CompatibleProvider) OpenASR(ctx context.Context, v Profile, o VoiceSettings) (ASRStream, error) {
	if v.route != nil {
		return routeCall(ctx, p, v, routeInput{live: true}, func(ctx context.Context, child Profile, _ *routeAttempt) (ASRStream, error) {
			return p.OpenASR(ctx, child, o)
		})
	}
	v, a, e := p.operation(v, "stt_stream")
	if e != nil {
		return nil, e
	}
	if a.ASR == nil {
		return nil, unsupportedProtocol("实时识别")
	}
	bounded, cancel := operationContext(ctx, v)
	stream, err := a.ASR(bounded, p, v, o)
	if err != nil {
		cancel()
		return nil, err
	}
	return &boundedASR{ASRStream: stream, cancel: cancel, ctx: bounded}, nil
}
func (p *CompatibleProvider) OpenTTS(ctx context.Context, v Profile) (SpeechStream, error) {
	if v.route != nil {
		return routeCall(ctx, p, v, routeInput{live: true}, func(ctx context.Context, child Profile, _ *routeAttempt) (SpeechStream, error) {
			return p.OpenTTS(ctx, child)
		})
	}
	v, a, e := p.operation(v, "tts_stream")
	if e != nil {
		return nil, e
	}
	if a.TTS == nil {
		return nil, unsupportedProtocol("实时合成")
	}
	stream, err := a.TTS(ctx, p, v)
	if err != nil {
		return nil, err
	}
	return boundedSpeech{stream, v}, nil
}
