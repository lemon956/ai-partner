package companion

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/coder/websocket"
)

type ASREvent struct {
	Type   string
	ItemID string
	Text   string
}

// ASRStream 把持续发送音频与接收识别结果分开，允许客户端在说话的同时看到中间字幕。
type ASRStream interface {
	Send(context.Context, []byte) error
	Read(context.Context) (ASREvent, error)
	Close()
}
type SpeechStream interface {
	Run(context.Context, <-chan string, func([]byte) error) error
}

// Pluggable stream interfaces keep recognition and synthesis independent of chat models.
type VoiceStreamProvider interface {
	OpenASR(context.Context, Profile, VoiceSettings) (ASRStream, error)
	OpenTTS(context.Context, Profile) (SpeechStream, error)
}

type protocolSocket struct {
	*websocket.Conn
	wire     WireCompatibility
	bindings map[string]any
}

// 使用模型端点和认证信息建立协议连接，后续音频帧在同一连接上交换。
func (p *CompatibleProvider) streamDial(ctx context.Context, profile Profile, path string) (*protocolSocket, error) {
	address := profile.requestURL(path)
	u, err := url.Parse(address)
	if err != nil {
		return nil, ProviderError("流式语音地址无效。")
	}
	switch u.Scheme {
	case "https":
		u.Scheme = "wss"
	case "http":
		u.Scheme = "ws"
	default:
		return nil, ProviderError("流式语音根地址须使用 HTTP(S)。")
	}
	request := (&http.Request{Method: http.MethodGet, URL: u, Header: http.Header{}}).WithContext(protocolContext(ctx, profile))
	p.authorize(request, profile)
	headers := request.Header
	if profile.auth == nil {
		headers.Del("Authorization")
		headers.Set("X-Api-Key", p.modelSecret(profile))
	}
	headers.Set("X-Request-Id", identifier())
	rules, err := p.prepareProtocolRequest(request)
	if err != nil {
		return nil, err
	}
	if request.Method != http.MethodGet {
		return nil, ProviderError("当前 WebSocket 驱动的握手方法须为 GET，请检查兼容配置")
	}
	u = request.URL
	if u.Scheme == "https" {
		u.Scheme = "wss"
	}
	if u.Scheme == "http" {
		u.Scheme = "ws"
	}
	if profile.auth == nil && headers.Get("X-Api-Key") == "" {
		return nil, ProviderError("请配置具有实时语音权限的语音 API Key。")
	}
	client := *p.Client
	client.Timeout = 0
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	dialCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	conn, response, err := websocket.Dial(dialCtx, u.String(), &websocket.DialOptions{HTTPClient: &client, HTTPHeader: headers})
	if err != nil {
		if response != nil {
			return nil, ProviderError(fmt.Sprintf("流式语音握手失败（HTTP %d），请检查 Key、服务权限和地址。", response.StatusCode))
		}
		return nil, ProviderError("无法连接流式语音服务。")
	}
	conn.SetReadLimit(2 << 20)
	return &protocolSocket{conn, rules, p.protocolBindings(profile, request)}, nil
}

type jsonSocket interface {
	Read(context.Context) (websocket.MessageType, []byte, error)
	Write(context.Context, websocket.MessageType, []byte) error
}

func wsWrite(ctx context.Context, conn jsonSocket, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if configured, ok := conn.(*protocolSocket); ok {
		raw, err = transformJSON(raw, configured.wire.OutgoingEvents, configured.bindings)
		if err != nil {
			return err
		}
	}
	writeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return conn.Write(writeCtx, websocket.MessageText, raw)
}
func wsRead(ctx context.Context, conn jsonSocket, value any) error {
	kind, raw, err := conn.Read(ctx)
	if err != nil {
		return err
	}
	if kind != websocket.MessageText {
		return ProviderError("语音服务返回了非 JSON 事件。")
	}
	if configured, ok := conn.(*protocolSocket); ok {
		raw, err = transformJSON(raw, configured.wire.IncomingEvents, nil)
		if err != nil {
			return err
		}
	}
	return json.Unmarshal(raw, value)
}

type volcASRStream struct {
	conn   *protocolSocket
	meter  *usageMeter
	bytes  atomic.Int64
	once   sync.Once
	failed atomic.Bool
	audio  *protocolPCM
}

func (p *CompatibleProvider) legacyOpenASR(ctx context.Context, profile Profile, options VoiceSettings) (result ASRStream, resultErr error) {
	meter := p.meter(ctx, profile)
	defer func() {
		if resultErr != nil {
			meter.err = resultErr
			meter.finish()
		}
	}()
	if profile.Adapter != "volcengine_asr_stream" || !profile.Supports("stt_stream") {
		return nil, ProviderError("请选择支持双向流式识别的模型。")
	}
	conn, err := p.streamDial(ctx, profile, profile.apiPath("stt_stream"))
	if err != nil {
		return nil, err
	}
	rate, channels := profile.providerAudio(16000)
	stream := &volcASRStream{conn: conn, audio: newProtocolPCM(16000, rate, 1, channels)}
	conn.SetReadLimit(256 << 10)
	init := map[string]any{"type": "session.create", "event_id": identifier(), "session": map[string]any{"type": "transcription", "audio": map[string]any{"input": map[string]any{"format": map[string]any{"type": "pcm", "rate": rate}, "transcription": map[string]any{"model": profile.Model, "delay": options.ASRDelay}, "turn_detection": map[string]any{"type": "server_vad", "silence_duration_ms": options.SilenceMS}}}}}
	readyCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err = wsWrite(readyCtx, conn, init); err != nil {
		stream.Close()
		return nil, ProviderError("无法初始化实时识别。")
	}
	var ready struct {
		Type string `json:"type"`
	}
	if err = wsRead(readyCtx, conn, &ready); err != nil || ready.Type != "session.created" {
		stream.Close()
		return nil, ProviderError("实时识别会话未就绪，请检查模型和账号权限。")
	}
	stream.meter = meter
	return stream, nil
}

// 将上层 PCM 分片编码为火山识别协议要求的数据包。
func (s *volcASRStream) Send(ctx context.Context, pcm []byte) error {
	s.bytes.Add(int64(len(pcm)))
	if s.audio != nil {
		var err error
		pcm, err = s.audio.convert(pcm)
		if err != nil {
			return err
		}
	}
	return wsWrite(ctx, s.conn, map[string]any{"type": "input_audio_buffer.append", "audio": base64.StdEncoding.EncodeToString(pcm)})
}
func (s *volcASRStream) Close() {
	s.once.Do(func() {
		_ = s.conn.CloseNow()
		if s.meter != nil {
			if s.failed.Load() {
				s.meter.err = ProviderError("实时识别连接中断")
			}
			if s.meter.ctx.Err() != nil {
				s.meter.err = s.meter.ctx.Err()
			}
			s.meter.record.Units["audio_seconds"] = float64(s.bytes.Load()) / 32000
			s.meter.finish()
		}
	})
}

// 从识别响应中区分语音开始、临时转写和最终文本，交给通话事件循环决定是否打断。
func (s *volcASRStream) Read(ctx context.Context) (event ASREvent, resultErr error) {
	defer func() {
		if resultErr != nil {
			s.failed.Store(true)
		}
	}()
	for {
		var event struct {
			Type       string `json:"type"`
			ItemID     string `json:"item_id"`
			Partial    string `json:"partial_transcript"`
			Transcript string `json:"transcript"`
			Text       string `json:"text"`
			Item       struct {
				ID string `json:"id"`
			} `json:"item"`
		}
		if err := wsRead(ctx, s.conn, &event); err != nil {
			return ASREvent{}, err
		}
		if event.ItemID == "" {
			event.ItemID = event.Item.ID
		}
		text := event.Transcript
		if text == "" {
			text = event.Text
		}
		switch event.Type {
		case "input_audio_buffer.speech_started":
			return ASREvent{Type: "speech", ItemID: event.ItemID}, nil
		case "input_audio_buffer.committed", "conversation.item.added":
			return ASREvent{Type: "item", ItemID: event.ItemID}, nil
		case "conversation.item.input_audio_transcription.partial":
			if event.Partial != "" {
				text = event.Partial
			}
			return ASREvent{Type: "partial", ItemID: event.ItemID, Text: text}, nil
		case "conversation.item.input_audio_transcription.completed":
			return ASREvent{Type: "final", ItemID: event.ItemID, Text: text}, nil
		case "error", "session.failed", "conversation.item.input_audio_transcription.failed":
			return ASREvent{}, ProviderError("实时识别会话失败，请检查服务状态与音频参数。")
		case "session.closed":
			return ASREvent{}, ProviderError("实时识别服务已结束会话，请重新拨打。")
		}
	}
}

type volcTTSStream struct {
	conn    *protocolSocket
	profile Profile
	meter   *usageMeter
}

func (p *CompatibleProvider) legacyOpenTTS(ctx context.Context, profile Profile) (result SpeechStream, resultErr error) {
	meter := p.meter(ctx, profile)
	defer func() {
		if resultErr != nil {
			meter.err = resultErr
			meter.finish()
		}
	}()
	if profile.Adapter != "volcengine_tts_stream" || !profile.Supports("tts_stream") || profile.definition().Wire.Path == "" && !safePathIdentifier(profile.Voice) {
		return nil, ProviderError("请选择实时 TTS 模型并填写可用的 3.0 音色。")
	}
	path := strings.TrimRight(profile.apiPath("tts_stream"), "/") + "/" + url.PathEscape(profile.Voice) + "/streaming-input"
	conn, err := p.streamDial(ctx, profile, path)
	if err != nil {
		return nil, err
	}
	language := profile.Language
	if language == "" {
		language = "zh"
	}
	readyCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	err = wsWrite(readyCtx, conn, map[string]any{"event": "init", "session_id": identifier(), "model_id": profile.Model, "language_code": language, "output_format": map[string]any{"format": "pcm", "sample_rate": func() int { rate, _ := profile.providerAudio(24000); return rate }()}, "enable_markdown_filter": true})
	var ready struct {
		Event string `json:"event"`
	}
	if err == nil {
		err = wsRead(readyCtx, conn, &ready)
	}
	if err != nil || ready.Event != "ready" {
		_ = conn.CloseNow()
		return nil, ProviderError("实时合成会话未就绪，请检查音色和账号权限。")
	}
	return &volcTTSStream{conn: conn, profile: profile, meter: meter}, nil
}

// 持续接收可朗读的文本片段并回传合成后的音频，文本结束后还需读取余下响应。
func (s *volcTTSStream) Run(ctx context.Context, texts <-chan string, emit func([]byte) error) (resultErr error) {
	defer func() {
		if s.meter != nil {
			s.meter.err = resultErr
			s.meter.finish()
		}
	}()
	emit, savePCM := meteredPCM(s.meter, emit)
	defer savePCM()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer s.conn.CloseNow()
	batches := make(chan string, 2)
	readDone := make(chan error, 1)
	go func() {
		var carry []byte
		rate, channels := s.profile.providerAudio(24000)
		audio := newProtocolPCM(rate, 24000, channels, 1)
		total := 0
		for {
			var event struct {
				Event  string `json:"event"`
				Audio  string `json:"audio"`
				Final  bool   `json:"is_final"`
				Reason string `json:"reason"`
			}
			if err := wsRead(ctx, s.conn, &event); err != nil {
				readDone <- ProviderError("实时音频流中断。")
				return
			}
			switch event.Event {
			case "audio":
				chunk, err := base64.StdEncoding.DecodeString(event.Audio)
				total += len(chunk)
				if err != nil || total > maxAudioBytes {
					readDone <- ProviderError("实时音频无效或超过大小上限。")
					return
				}
				chunk = append(carry, chunk...)
				carry = nil
				if len(chunk)%2 != 0 {
					carry = append(carry, chunk[len(chunk)-1])
					chunk = chunk[:len(chunk)-1]
				}
				chunk, err = audio.convert(chunk)
				if err != nil {
					readDone <- err
					return
				}
				for len(chunk) > 0 {
					n := min(len(chunk), 7680)
					if err = emit(chunk[:n]); err != nil {
						readDone <- err
						return
					}
					chunk = chunk[n:]
				}
			case "final":
				if !event.Final || len(carry) > 0 {
					readDone <- ProviderError("实时合成返回无效结束事件。")
					return
				}
				if event.Reason != "TTS_STREAM_FINAL_REASON_FLUSHED" && event.Reason != "TTS_STREAM_FINAL_REASON_CLOSED" {
					readDone <- ProviderError("实时合成没有正常结束。")
					return
				}
				select {
				case batches <- event.Reason:
				case <-ctx.Done():
					readDone <- ctx.Err()
					return
				}
				if event.Reason == "TTS_STREAM_FINAL_REASON_CLOSED" {
					readDone <- nil
					return
				}
			case "error":
				readDone <- ProviderError("实时合成失败，请检查音色、语种和服务权限。")
				return
			}
		}
	}()
	wait := func(reason string) error {
		timer := time.NewTimer(30 * time.Second)
		defer timer.Stop()
		select {
		case result := <-batches:
			if result != reason {
				return ProviderError("实时合成批次顺序无效。")
			}
			return nil
		case err := <-readDone:
			if err == nil {
				select {
				case result := <-batches:
					if result == reason {
						return nil
					}
				default:
				}
				return ProviderError("实时合成缺少批次结束事件。")
			}
			return err
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
			return ProviderError("实时合成等待音频超时，请检查服务状态。")
		}
	}
	for {
		select {
		case text, ok := <-texts:
			if !ok {
				if err := wsWrite(ctx, s.conn, map[string]string{"event": "close"}); err != nil {
					return err
				}
				return wait("TTS_STREAM_FINAL_REASON_CLOSED")
			}
			if s.meter != nil {
				s.meter.record.Units["characters"] += float64(utf8.RuneCountInString(text))
			}
			if err := wsWrite(ctx, s.conn, map[string]string{"event": "text", "content": text}); err != nil {
				return err
			}
			if err := wsWrite(ctx, s.conn, map[string]string{"event": "flush"}); err != nil {
				return err
			}
			if err := wait("TTS_STREAM_FINAL_REASON_FLUSHED"); err != nil {
				return err
			}
		case err := <-readDone:
			if err == nil {
				return ProviderError("实时合成提前结束。")
			}
			return err
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}
