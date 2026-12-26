package companion

import (
	"context"
	"encoding/binary"
	"math"
	"sync"
	"time"
)

func openAIRealtimeASRAdapter() ProtocolAdapter {
	return ProtocolAdapter{Definition: ProtocolDefinition{ID: "openai.realtime.transcription", Driver: "openai.realtime.transcription", Name: "实时语音转文字 · Realtime transcription", Version: 1, Capabilities: []string{"stt_stream"}, Invocations: []string{"duplex_stream"}, Transport: "websocket", Framing: "json events + base64 pcm", ModelField: "model_id", InputSources: []string{"stream"}, Paths: map[string]string{"stt_stream": "/v1/realtime"}}, LegacyAdapter: "explicit", ASR: func(ctx context.Context, p *CompatibleProvider, v Profile, options VoiceSettings) (ASRStream, error) {
		return p.openAITranscription(ctx, v, options)
	}}
}

type openAITranscriptionStream struct {
	*volcASRStream
	partials       map[string]string
	writeMu        sync.Mutex
	localCommit    bool
	options        VoiceSettings
	samples, quiet int
	voiced         bool
}

// 配置实时转写连接和输入格式，识别结果通过同一会话异步返回。
func (p *CompatibleProvider) openAITranscription(ctx context.Context, v Profile, options VoiceSettings) (ASRStream, error) {
	conn, err := p.streamDial(ctx, v, v.apiPath("stt_stream"))
	if err != nil {
		return nil, err
	}
	rate, channels := v.providerAudio(24000)
	if rate != 24000 || channels != 1 {
		conn.CloseNow()
		return nil, ProviderError("Realtime transcription 的 PCM 输入须为 24 kHz 单声道；后端会从通话的 16 kHz PCM 转换")
	}
	transcription := map[string]any{"model": v.Model}
	if v.Language != "" {
		transcription["language"] = v.Language
	}
	if extra, ok := v.resolvedOperation.Parameters.Extra["provider_transcription"].(map[string]any); ok {
		transcription = mergeJSONObject(transcription, extra)
	}
	var detection any = map[string]any{"type": "server_vad", "silence_duration_ms": options.SilenceMS}
	if override, ok := v.resolvedOperation.Parameters.Extra["turn_detection"]; ok {
		detection = override
	}
	localCommit, _ := v.resolvedOperation.Parameters.Extra["local_commit"].(bool)
	if localCommit {
		detection = nil
	}
	initial := map[string]any{"type": "session.update", "session": map[string]any{"type": "transcription", "audio": map[string]any{"input": map[string]any{"format": map[string]any{"type": "audio/pcm", "rate": rate}, "transcription": transcription, "turn_detection": detection}}}}
	ready, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := wsWrite(ready, conn, initial); err != nil {
		conn.CloseNow()
		return nil, requestFailure(ctx, err, "无法配置 Realtime 转写会话")
	}
	for i := 0; i < 32; i++ {
		var event struct {
			Type string `json:"type"`
		}
		if err := wsRead(ready, conn, &event); err != nil {
			conn.CloseNow()
			return nil, requestFailure(ctx, err, "Realtime 转写会话未就绪")
		}
		if event.Type == "error" {
			conn.CloseNow()
			return nil, ProviderError("Realtime 会话配置失败，请核对模型、音频格式、断句方式与权限")
		}
		if event.Type == "session.updated" {
			return &openAITranscriptionStream{volcASRStream: &volcASRStream{conn: conn, meter: p.meter(ctx, v), audio: newProtocolPCM(16000, rate, 1, channels)}, partials: map[string]string{}, localCommit: localCommit, options: options}, nil
		}
		if event.Type != "session.created" {
			conn.CloseNow()
			return nil, ProviderError("Realtime 返回未预期的初始化事件")
		}
	}
	conn.CloseNow()
	return nil, ProviderError("Realtime 会话初始化事件过多")
}

func (s *openAITranscriptionStream) Send(ctx context.Context, pcm []byte) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if len(pcm)%2 != 0 {
		return ProviderError("实时音频必须为 PCM16 数据")
	}
	if err := s.volcASRStream.Send(ctx, pcm); err != nil {
		return err
	}
	if !s.localCommit {
		return nil
	}
	energy := float64(0)
	for i := 0; i < len(pcm); i += 2 {
		sample := float64(int16(binary.LittleEndian.Uint16(pcm[i:]))) / 32768
		energy += sample * sample
	}
	n := len(pcm) / 2
	s.samples += n
	if n > 0 && math.Sqrt(energy/float64(n)) >= s.options.Threshold {
		s.voiced = true
		s.quiet = 0
	} else {
		s.quiet += n
	}
	maximum := s.options.MaximumMS
	if maximum == 0 {
		maximum = 30000
	}
	if s.voiced && s.samples*1000/16000 >= s.options.MinimumMS && (s.quiet*1000/16000 >= s.options.SilenceMS || s.samples*1000/16000 >= maximum) {
		if err := wsWrite(ctx, s.conn, map[string]string{"type": "input_audio_buffer.commit"}); err != nil {
			return err
		}
		s.samples, s.quiet, s.voiced = 0, 0, false
	} else if !s.voiced && s.samples*1000/16000 >= maximum {
		if err := wsWrite(ctx, s.conn, map[string]string{"type": "input_audio_buffer.clear"}); err != nil {
			return err
		}
		s.samples, s.quiet = 0, 0
	}
	return nil
}

// 将供应商的语音活动和转写事件映射到统一结构，保留原语句标识用于去重。
func (s *openAITranscriptionStream) Read(ctx context.Context) (event ASREvent, resultErr error) {
	defer func() {
		if resultErr != nil {
			s.failed.Store(true)
		}
	}()
	for {
		var value struct {
			Type       string `json:"type"`
			ID         string `json:"item_id"`
			Delta      string `json:"delta"`
			Transcript string `json:"transcript"`
		}
		if err := wsRead(ctx, s.conn, &value); err != nil {
			return ASREvent{}, requestFailure(ctx, err, "Realtime 转写连接中断")
		}
		switch value.Type {
		case "input_audio_buffer.speech_started":
			return ASREvent{Type: "speech", ItemID: value.ID}, nil
		case "input_audio_buffer.committed":
			return ASREvent{Type: "item", ItemID: value.ID}, nil
		case "conversation.item.input_audio_transcription.delta":
			_, exists := s.partials[value.ID]
			if value.ID == "" || (!exists && len(s.partials) >= 512) {
				return ASREvent{}, ProviderError("Realtime 转写分句标识或数量无效")
			}
			text := s.partials[value.ID] + value.Delta
			if !validLength(text, 0, 12000) {
				return ASREvent{}, ProviderError("Realtime 转写正文过长")
			}
			s.partials[value.ID] = text
			return ASREvent{Type: "partial", ItemID: value.ID, Text: text}, nil
		case "conversation.item.input_audio_transcription.completed":
			if value.ID == "" || !validLength(value.Transcript, 0, 12000) {
				return ASREvent{}, ProviderError("Realtime 转写定稿无效")
			}
			delete(s.partials, value.ID)
			return ASREvent{Type: "final", ItemID: value.ID, Text: value.Transcript}, nil
		case "error", "conversation.item.input_audio_transcription.failed":
			return ASREvent{}, ProviderError("Realtime 转写失败，请核对模型、音频和服务状态")
		case "session.created", "session.updated", "input_audio_buffer.speech_stopped", "input_audio_buffer.cleared", "conversation.item.created":
		default:
			return ASREvent{}, ProviderError("Realtime 转写返回尚未支持的事件")
		}
	}
}
