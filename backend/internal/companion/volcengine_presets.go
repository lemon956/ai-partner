package companion

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
)

const arkOfficialBaseURL = "https://ark.cn-beijing.volces.com/api/v3"

const VolcengineStrongPreset = "volcengine-companion-strong-v1"
const VolcengineTaskPreset = "volcengine-companion-tasks-v3"
const VolcengineStreamPreset = "volcengine-companion-streaming-v4"

// 构建火山服务的可选接入预设，模型标识、协议和用途绑定需配套维护。
func volcenginePresets(key, speechKey string) []ServicePreset {
	model := func(id, name, remote string, capabilities ...string) Profile {
		p := DefaultSettings().Profiles[0]
		p.ID = id
		p.Name = name
		p.Model = remote
		p.APIKeyEnv = ""
		p.Capabilities = capabilities
		p.Thinking = "disabled"
		return p
	}
	character := model("volc-character", "日常对话与图片理解 · Seed Character", "doubao-seed-character-260628", "chat", "vision")
	character.ContextWindow = 131072
	character.MaxOutputTokens = 2048
	character.Temperature = .1
	pro := model("volc-memory-pro", "记忆提取、摘要与重排 · Seed 2.1 Pro", "doubao-seed-2-1-pro-260915", "chat", "vision", "rerank")
	pro.ContextWindow = 1048576
	pro.MaxOutputTokens = 8192
	pro.Temperature = .1
	lite := model("volc-lite", "图片理解与工具规划 · Seed 2.1 Lite", "doubao-seed-2-1-lite-260915", "chat", "vision")
	lite.ContextWindow = 1048576
	lite.MaxOutputTokens = 4096
	lite.Temperature = .1
	deepseek := model("volc-deepseek-v41", "记忆提取、工具规划与图片理解 · DeepSeek V4.1 Flash", "deepseek-v4-1-flash-261017", "chat", "vision", "rerank")
	deepseek.ContextWindow = 1048576
	deepseek.MaxOutputTokens = 8192
	deepseek.Temperature = .1
	kimi := model("volc-kimi-k31", "对话、图片理解与重排 · Kimi K3.1 Pro", "kimi-k3-1-pro-261024", "chat", "vision", "rerank")
	kimi.ContextWindow = 1048576
	kimi.MaxOutputTokens = 8192
	kimi.Temperature = .6 // Ark rejects other temperatures for this model version.
	glm := model("volc-glm-53", "对话、图片理解与重排 · GLM 5.3 Flash", "glm-5-3-flash-260828", "chat", "vision", "rerank")
	glm.ContextWindow = 1048576
	glm.MaxOutputTokens = 8192
	glm.Temperature = .1
	image := model("volc-seedream", "图片生成与编辑 · Seedream 5.5", "doubao-seedream-5-5-261028", "image")
	image.ImageAPI = "images"
	image.ImageSize = "2048x2048"
	image.Thinking = ""
	embedding := model("volc-embedding", "记忆文本向量化 · 2048 维", "doubao-embedding-vision-251215", "embedding")
	embedding.ContextWindow = 131072
	embedding.EmbeddingDimensions = 2048
	embedding.EmbeddingVersion = "251215-2048"
	embedding.Thinking = ""
	asr := model("volc-asr", "录音转文字 · 同步响应 · 火山", "volc.bigasr.auc_turbo", "stt")
	asr.Language = "zh-CN"
	asr.Thinking = ""
	asrTask := model("volc-asr-task", "录音转文字 · 异步任务 · 火山", "volc.seedasr.auc", "stt")
	asrTask.Kind = "transcription"
	asrTask.Language = "zh-CN"
	asrTask.Thinking = ""
	asrTask.Operations = map[string]ModelOperation{"stt": {
		Capability: "stt", Protocol: "volc.asr.standard", Version: 1, Invocation: "async_poll", EndpointID: "volcengine-asr-task",
		Parameters: OperationParameters{ResourceID: "volc.seedasr.auc", Transcription: &TranscriptionOptions{Language: "zh-CN"}},
		Media:      MediaOptions{InputSource: "accessible_url", Container: "wav"},
	}}
	asrUpload := model("volc-asr-upload", "录音转文字 · 音频分片直传 · 火山", "volc.seedasr.sauc.duration", "stt")
	asrUpload.Kind, asrUpload.Thinking = "transcription", ""
	asrUpload.Operations = map[string]ModelOperation{"stt": {
		Capability: "stt", Protocol: "volc.asr.upload", Version: 1, Invocation: "request_response", EndpointID: "volcengine-asr-upload",
		Parameters: OperationParameters{ResourceID: "volc.seedasr.sauc.duration", Transcription: &TranscriptionOptions{}, Extra: map[string]any{"chunk_bytes": 6400, "packet_interval_ms": 200}},
		Media:      MediaOptions{InputSource: "upload", Container: "wav", SampleRate: 16000, Channels: 1},
		Execution:  ExecutionPolicy{TimeoutSeconds: 180},
	}}
	tts := model("volc-tts", "文字转语音 · 流式响应 · 火山", "doubao-seed-tts-3.0", "tts")
	tts.Language = "zh"
	tts.Voice = "multi_female_tuanzi_v3_uranus_bigtts"
	tts.ResponseFormat = "mp3"
	tts.Thinking = ""
	sttLive := model("volc-asr-live", "实时语音转文字 · 双向流 · 火山", "seed-asr-realtime-2.0", "stt_stream")
	sttLive.Thinking = ""
	ttsLive := tts
	ttsLive.ID = "volc-tts-live"
	ttsLive.Name = "实时语音合成 · 双向流 · 火山"
	ttsLive.Capabilities = []string{"tts_stream"}
	preset := func(id, name, adapter, base, description, docs string, models ...Profile) ServicePreset {
		for i := range models {
			models[i].EndpointID = id
		}
		endpointKey := key
		if adapter != "volcengine_ark" {
			endpointKey = speechKey
		}
		return ServicePreset{ID: id, Name: name, Description: description, DocsURL: docs, Endpoint: ModelEndpoint{ID: id, Name: name, Adapter: adapter, BaseURL: base, APIKeyEnv: endpointKey, Enabled: true}, Models: models}
	}
	return []ServicePreset{
		preset("volcengine-ark", "对话、图片生成与文本向量化 · 火山方舟", "volcengine_ark", arkOfficialBaseURL, "Character 陪伴；DeepSeek V4.1 用于记忆、摘要、工具、看图与 LLM 重排；保留 Pro、Lite、Kimi、GLM 可选。Seedream 生图与编辑，独立 2048 维向量。", "https://docs.volcengine.com/docs/ark/model-list?lang=zh", character, pro, lite, deepseek, kimi, glm, image, embedding),
		preset("volcengine-asr-upload", "录音转文字 · 音频分片直传 · 火山", "volcengine_asr", "https://openspeech.bytedance.com", "将本地录音经后端分片发送并返回完整文字，无需公网音频 URL 或媒体暂存。使用流式语音识别资源授权；与实时通话用途独立配置。", "https://docs.volcengine.com/docs/doubao-voice/unidirectional-streaming-automatic-speech-recognition-websocket?lang=zh", asrUpload),
		preset("volcengine-asr-task", "录音转文字 · 异步任务 · 火山", "volcengine_asr", "https://openspeech.bytedance.com", "录音文件识别 2.0：提交服务方可访问的音频 URL，再查询结果；本地上传需另配可访问的暂存根地址。API Key 须有 volc.seedasr.auc 授权。", "https://docs.volcengine.com/docs/doubao-voice/task-submission-http-1?lang=zh", asrTask),
		preset("volcengine-asr", "录音转文字 · 同步响应 · 火山（存量接口）", "volcengine_asr", "https://openspeech.bytedance.com", "存量账号可选接口，需单独获得 volc.bigasr.auc_turbo 授权；该接口已从控制台下线，普通新账号应优先选择异步任务预设。不能仅改资源 ID，须同时选配对应协议。", "https://docs.volcengine.com/docs/doubao-voice/access-must-read-1?lang=zh", asr),
		preset("volcengine-tts", "文字转语音 · 流式响应 · 火山", "volcengine_tts", "https://voice.cn-beijing.volces.com", "解析原生 JSONL 音频流，供当前分句通话和手动朗读使用。需确认语音 API Key 和可用的 3.0 音色；可单独修改密钥引用。", "https://docs.volcengine.com/docs/doubao-voice/seed-tts-3-0-http-streaming?lang=zh", tts),
		preset("volcengine-asr-stream", "实时语音转文字 · 双向流 · 火山", "volcengine_asr_stream", "https://openspeech.bytedance.com", "双向 WebSocket：持续 PCM 上传、临时字幕和定稿；独立于消息框录音识别。", "https://docs.volcengine.com/docs/doubao-voice/real-time-speech-recognition?lang=en", sttLive),
		preset("volcengine-tts-stream", "实时语音合成 · 双向流 · 火山", "volcengine_tts_stream", "https://voice.cn-beijing.volces.com", "双向 WebSocket：增量文字输入与 24 kHz PCM 音频输出，支持插话取消。", "https://docs.volcengine.com/docs/doubao-voice/seed-tts-3-0-websocket?lang=zh", ttsLive),
	}
}

func VolcengineStreamingCatalog(current ModelCatalog) (ModelCatalog, error) {
	configured := false
	for _, model := range current.Models {
		if model.ID == "volc-character" {
			configured = true
		}
	}
	if !configured {
		var err error
		current, err = VolcengineTaskCatalog(current)
		if err != nil {
			return ModelCatalog{}, err
		}
	} else {
		// Adding streaming does not replace previously chosen chat/memory models,
		// parameters, API roots or credentials in an already configured catalog.
		for _, preset := range volcenginePresets("PARTNER_MODEL_API_KEY", "PARTNER_MODEL_VOLCENGINE_SPEECH_KEY") {
			if preset.Endpoint.Adapter != "volcengine_asr_stream" && preset.Endpoint.Adapter != "volcengine_tts_stream" {
				continue
			}
			found := false
			for _, endpoint := range current.Endpoints {
				found = found || endpoint.ID == preset.Endpoint.ID
			}
			if !found {
				current.Endpoints = append(current.Endpoints, preset.Endpoint)
			}
			for _, model := range preset.Models {
				found = false
				for _, existing := range current.Models {
					found = found || existing.ID == model.ID
				}
				if !found {
					current.Models = append(current.Models, model)
				}
			}
		}
	}
	if current.Bindings == nil {
		current.Bindings = map[string]ModelBinding{}
	}
	for role, id := range map[string]string{"realtime_stt": "volc-asr-live", "realtime_tts": "volc-tts-live"} {
		if current.Bindings[role].ModelID == "" {
			current.Bindings[role] = ModelBinding{ModelID: id}
		}
	}
	if err := current.validate(); err != nil {
		return ModelCatalog{}, err
	}
	return current, nil
}

// Keep v1 available for existing deployments; the task preset is an opted-in update
// with its own atomic backup and history marker.
func VolcengineTaskCatalog(current ModelCatalog) (ModelCatalog, error) {
	current, err := VolcengineStrongCatalog(current)
	if err != nil {
		return ModelCatalog{}, err
	}
	for _, role := range []string{"memory", "summary", "tools", "vision", "rerank"} {
		current.Bindings[role] = ModelBinding{ModelID: "volc-deepseek-v41"}
	}
	for role, limit := range map[string]int{"memory": 8192, "summary": 4096, "tools": 4096, "rerank": 1536} {
		current.Bindings[role] = ModelBinding{ModelID: "volc-deepseek-v41", MaxOutputTokens: &limit}
	}
	if err := current.validate(); err != nil {
		return ModelCatalog{}, err
	}
	return current, nil
}

func VolcengineStrongCatalog(current ModelCatalog) (ModelCatalog, error) {
	// Only reuse a credential already attached to the official Ark host.
	key := "PARTNER_MODEL_API_KEY"
	for _, endpoint := range current.Endpoints {
		u, err := url.Parse(endpoint.BaseURL)
		if err == nil && u.Hostname() == "ark.cn-beijing.volces.com" && endpoint.APIKeyEnv != "" {
			key = endpoint.APIKeyEnv
			break
		}
	}
	for _, preset := range volcenginePresets(key, "PARTNER_MODEL_VOLCENGINE_SPEECH_KEY") {
		found := false
		for i, e := range current.Endpoints {
			if e.ID == preset.Endpoint.ID {
				if preset.Endpoint.Adapter != "volcengine_ark" && e.APIKeyEnv != "" {
					preset.Endpoint.APIKeyEnv = e.APIKeyEnv
				}
				current.Endpoints[i] = preset.Endpoint
				found = true
				break
			}
		}
		if !found {
			current.Endpoints = append(current.Endpoints, preset.Endpoint)
		}
		for _, profile := range preset.Models {
			found = false
			for i, m := range current.Models {
				if m.ID == profile.ID {
					current.Models[i] = profile
					found = true
					break
				}
			}
			if !found {
				current.Models = append(current.Models, profile)
			}
		}
	}
	if current.Bindings == nil {
		current.Bindings = map[string]ModelBinding{}
	}
	for role, id := range map[string]string{"chat": "volc-character", "memory": "volc-memory-pro", "summary": "volc-memory-pro", "rerank": "volc-memory-pro", "tools": "volc-lite", "vision": "volc-lite", "image": "volc-seedream", "embedding": "volc-embedding", "stt": "volc-asr-upload", "tts": "volc-tts"} {
		current.Bindings[role] = ModelBinding{ModelID: id}
	}
	limit := 8192
	current.Bindings["memory"] = ModelBinding{ModelID: "volc-memory-pro", MaxOutputTokens: &limit}
	summaryLimit := 4096
	current.Bindings["summary"] = ModelBinding{ModelID: "volc-memory-pro", MaxOutputTokens: &summaryLimit}
	if err := current.validate(); err != nil {
		return ModelCatalog{}, err
	}
	return current, nil
}

// Explicitly requested deployment preset, applied exactly once. The old catalog
// is backed up in the same transaction; later restarts preserve manual edits.
// ApplyInitialModelPreset 处理首次使用时的目录初始化，已有模型配置应按正常编辑流程维护。
func (s *Store) ApplyInitialModelPreset(ctx context.Context, id string) (bool, error) {
	merge := VolcengineStrongCatalog
	switch id {
	case VolcengineStrongPreset:
	case VolcengineTaskPreset:
		merge = VolcengineTaskCatalog
	case VolcengineStreamPreset:
		merge = VolcengineStreamingCatalog
	default:
		return false, errors.New("未知的首次模型配置方案")
	}
	applied := false
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(483910726)"); err != nil {
			return err
		}
		var exists bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM model_preset_history WHERE id=$1)", id).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return nil
		}
		var revision int64
		if err := tx.QueryRowContext(ctx, "SELECT revision FROM model_catalog_meta WHERE id=1 FOR UPDATE").Scan(&revision); err != nil {
			return err
		}
		current, err := readCatalogTx(ctx, tx)
		if err != nil {
			return err
		}
		if current == nil {
			return errors.New("请先初始化模型库")
		}
		backup, err := json.Marshal(current)
		if err != nil {
			return err
		}
		merged, err := merge(*current)
		if err != nil {
			return err
		}
		if err := writeCatalog(ctx, tx, merged); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE model_catalog_meta SET revision=revision+1 WHERE id=1"); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO model_preset_history(id,previous_catalog,applied_revision) VALUES($1,$2,$3)", id, string(backup), revision+1); err != nil {
			return err
		}
		applied = true
		return nil
	})
	return applied, err
}
