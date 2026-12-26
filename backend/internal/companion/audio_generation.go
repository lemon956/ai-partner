package companion

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"mime"
	"strings"
	"unicode/utf8"
)

// Audio generation accepts a description, never a transcript for a TTS voice.
// The default path and JSON schema are the project's gateway contract.
func audioGenerationAdapter() ProtocolAdapter {
	return ProtocolAdapter{
		LegacyAdapter: "explicit", GenerateAudio: generateAudioHTTP,
		Definition: ProtocolDefinition{
			ID: "audio.generate", Driver: "audio.generate", Version: 1,
			Name: "音频生成 · 声音描述转音频", ModelField: "model_id",
			Description: "发送 model 和 prompt，接收音频文件或含 audio.data 和 audio.content_type 的 JSON。可按服务协议映射字段和路径。",
			Transport:   "http", Framing: "json / audio", Capabilities: []string{"audio_generation"},
			Invocations: []string{"request_response"}, Paths: map[string]string{"audio_generation": "/audio/generations"},
			Fields: []ProtocolField{{Path: "parameters.model_id", Label: "音频生成模型 ID", Type: "text", Required: true}},
		},
	}
}

// GenerateAudio 根据声音描述生成独立音频，输入内容用于指导声音生成，无需逐字朗读。
func (p *CompatibleProvider) GenerateAudio(ctx context.Context, v Profile, prompt string) (ReplyAudio, error) {
	prompt = strings.TrimSpace(prompt)
	if !validLength(prompt, 1, 4000) {
		return ReplyAudio{}, ProviderError("请提供 1 到 4000 字的声音描述")
	}
	if v.route != nil {
		return routeCall(ctx, p, v, routeInput{text: prompt, tokens: estimatedTokens(prompt)}, func(ctx context.Context, child Profile, _ *routeAttempt) (ReplyAudio, error) {
			return p.GenerateAudio(ctx, child, prompt)
		})
	}
	v, adapter, err := p.operation(v, "audio_generation")
	if err != nil {
		return ReplyAudio{}, err
	}
	if adapter.GenerateAudio == nil {
		return ReplyAudio{}, unsupportedProtocol("音频生成")
	}
	ctx, cancel := operationContext(ctx, v)
	defer cancel()
	ctx, capture := captureMedia(ctx, v, map[string]float64{"input_characters": float64(utf8.RuneCountInString(prompt))})
	audio, err := adapter.GenerateAudio(ctx, p, v, prompt)
	capture.complete(audioMeasurement(audio.Data, false), err)
	return audio, err
}

func generateAudioHTTP(ctx context.Context, p *CompatibleProvider, v Profile, prompt string) (ReplyAudio, error) {
	body := mustJSON(map[string]string{"model": v.Model, "prompt": prompt})
	data, err := p.call(ctx, v, v.apiPath("audio_generation"), "application/json", bytes.NewReader(body), 28<<20)
	if err != nil {
		return ReplyAudio{}, err
	}
	return decodeGeneratedAudio(data)
}

// 统一解析供应商返回的音频数据，校验可用性后再作为聊天媒体保存。
func decodeGeneratedAudio(data []byte) (ReplyAudio, error) {
	var contentType string
	if bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) {
		var response struct {
			Audio struct {
				Data        string `json:"data"`
				ContentType string `json:"content_type"`
			} `json:"audio"`
		}
		if json.Unmarshal(data, &response) != nil || response.Audio.Data == "" {
			return ReplyAudio{}, ProviderError("音频生成接口没有返回音频，请检查响应中 audio.data 和 audio.content_type 的映射")
		}
		var err error
		data, err = base64.StdEncoding.DecodeString(response.Audio.Data)
		if err != nil {
			return ReplyAudio{}, ProviderError("生成音频的 Base64 编码无效")
		}
		contentType, _, _ = mime.ParseMediaType(response.Audio.ContentType)
	} else {
		kind, detected, err := attachmentKind(data, "generated", "")
		if err != nil || kind != "audio" {
			return ReplyAudio{}, ProviderError("音频生成接口未返回受支持的音频文件")
		}
		contentType = detected
	}
	if err := validateReplyAudio(data, contentType); err != nil {
		return ReplyAudio{}, err
	}
	ext := map[string]string{"audio/wav": "wav", "audio/x-wav": "wav", "audio/mpeg": "mp3", "audio/mp4": "m4a", "audio/flac": "flac", "audio/ogg": "ogg", "audio/webm": "webm"}[contentType]
	return ReplyAudio{Data: data, ContentType: contentType, Name: "生成音频." + ext}, nil
}

// Keep sound assets separate from the single voice bar / transcript on a message.
func (s *Store) saveGeneratedAudio(ctx context.Context, messageID string, audio ReplyAudio) (MessageAttachment, error) {
	if err := validateReplyAudio(audio.Data, audio.ContentType); err != nil {
		return MessageAttachment{}, err
	}
	file := MessageAttachment{ID: identifier(), Name: audio.Name, ContentType: audio.ContentType, Kind: "audio", Size: len(audio.Data)}
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		r, err := tx.ExecContext(ctx, `UPDATE messages SET attachments=attachments || $2::jsonb WHERE id=$1 AND role='assistant' AND status='streaming'`, messageID, string(mustJSON([]MessageAttachment{file})))
		if err != nil {
			return err
		}
		if n, err := r.RowsAffected(); err != nil || n != 1 {
			return errors.New("助手消息已结束，音频附件未保存")
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO message_attachments(id,message_id,name,content_type,kind,data) VALUES($1,$2,$3,$4,'audio',$5)`, file.ID, messageID, file.Name, file.ContentType, audio.Data)
		return err
	})
	return file, err
}

func (p *CompatibleProvider) checkAudioGeneration(ctx context.Context, profile Profile, description string) (*diagnosticAudio, error) {
	if strings.TrimSpace(description) == "" {
		description = "一小段轻柔的雨声，约两秒，无人声"
	}
	audio, err := p.GenerateAudio(ctx, profile, description)
	if err != nil {
		return nil, err
	}
	if len(audio.Data) > maxDiagnosticAudioBytes {
		return nil, ProviderError("测试音频超过4 MiB。")
	}
	return &diagnosticAudio{Name: audio.Name, ContentType: audio.ContentType, Data: base64.StdEncoding.EncodeToString(audio.Data)}, nil
}

func seedAudioAdapter() ProtocolAdapter {
	a := audioGenerationAdapter()
	a.LegacyAdapter = "volcengine_ark"
	a.GenerateAudio = generateSeedAudio
	a.Definition.ID, a.Definition.Driver = "volc.seedaudio", "volc.seedaudio"
	a.Definition.Name = "音频生成 · 火山方舟 SeedAudio"
	a.Definition.Description = "按声音描述生成一段无旁白音频。填写方舟已开通的 SeedAudio 模型或接入点 ID，使用方舟密钥。"
	a.Definition.Framing = "json"
	a.Definition.Paths["audio_generation"] = "/contents/generations"
	return a
}

// 将音效请求适配到具体的生成协议，与普通文字转语音接口分别调用。
func generateSeedAudio(ctx context.Context, p *CompatibleProvider, v Profile, prompt string) (ReplyAudio, error) {
	body := mustJSON(map[string]any{
		"model":         v.Model,
		"content":       []map[string]string{{"type": "text", "text": prompt}},
		"output_format": "mp3",
	})
	raw, err := p.call(ctx, v, v.apiPath("audio_generation"), "application/json", bytes.NewReader(body), 1<<20)
	if err != nil {
		return ReplyAudio{}, err
	}
	var res struct {
		Content struct {
			Audios []struct {
				URL string `json:"url"`
			} `json:"audios"`
		} `json:"content"`
	}
	if json.Unmarshal(raw, &res) != nil || len(res.Content.Audios) != 1 || res.Content.Audios[0].URL == "" {
		return ReplyAudio{}, ProviderError("火山方舟没有返回单段音频，请检查 SeedAudio 模型与文生音频权限")
	}
	data, err := downloadGeneratedMedia(ctx, res.Content.Audios[0].URL, "音频", maxAudioBytes)
	if err != nil {
		return ReplyAudio{}, err
	}
	return decodeGeneratedAudio(data)
}
