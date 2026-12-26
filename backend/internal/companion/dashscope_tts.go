package companion

import (
	"context"
	"encoding/json"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/coder/websocket"
)

func dashscopeTTSAdapter() ProtocolAdapter {
	return ProtocolAdapter{Definition: ProtocolDefinition{ID: "dashscope.tts.task", Driver: "dashscope.tts.task", Name: "文字转语音 · 增量文本任务 WebSocket", Version: 1, Capabilities: []string{"tts", "tts_stream"}, Invocations: []string{"server_stream", "duplex_stream"}, CapabilityInvocations: map[string][]string{"tts": {"server_stream"}, "tts_stream": {"duplex_stream"}}, Transport: "websocket", Framing: "json task events + binary audio", ModelField: "model_id", Paths: map[string]string{"tts": "/api-ws/v1/inference", "tts_stream": "/api-ws/v1/inference"}}, LegacyAdapter: "explicit", Speech: runDashscopeSpeech, TTS: func(ctx context.Context, p *CompatibleProvider, v Profile) (SpeechStream, error) {
		return p.openDashscopeTTS(ctx, v, "pcm", true)
	}}
}

type dashscopeTTS struct {
	conn         *protocolSocket
	id           string
	profile      Profile
	meter        *usageMeter
	normalizePCM bool
	stop         func() bool
}

func (p *CompatibleProvider) openDashscopeTTS(ctx context.Context, v Profile, format string, normalize bool) (*dashscopeTTS, error) {
	conn, err := p.streamDial(ctx, v, v.apiPath(v.resolvedOperation.Capability))
	if err != nil {
		return nil, err
	}
	id := modelTaskRequestID()
	rate, _ := v.providerAudio(24000)
	parameters := map[string]any{"text_type": "PlainText", "voice": v.Voice, "format": format, "sample_rate": rate}
	if extra, ok := v.resolvedOperation.Parameters.Extra["provider_parameters"].(map[string]any); ok {
		parameters = mergeJSONObject(parameters, extra)
	}
	// Media framing must agree with the decoder selected for this operation.
	parameters["format"], parameters["sample_rate"] = format, rate
	initial := map[string]any{"header": map[string]string{"action": "run-task", "task_id": id, "streaming": "duplex"}, "payload": map[string]any{"task_group": "audio", "task": "tts", "function": "SpeechSynthesizer", "model": v.Model, "parameters": parameters, "input": map[string]any{}}}
	ready, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := wsWrite(ready, conn, initial); err != nil {
		conn.CloseNow()
		return nil, requestFailure(ctx, err, "无法开始语音合成任务")
	}
	event, err := readDashscopeEvent(ready, conn, id)
	if err != nil || event.Header.Event != "task-started" {
		conn.CloseNow()
		if err != nil {
			return nil, err
		}
		return nil, ProviderError("语音合成任务未确认启动")
	}
	stop := context.AfterFunc(ctx, func() { conn.CloseNow() })
	return &dashscopeTTS{conn: conn, id: id, profile: v, meter: p.meter(ctx, v), normalizePCM: normalize, stop: stop}, nil
}

// 通过任务消息提交文本，区分控制事件与实际音频数据，持续读取直至合成完成。
func (s *dashscopeTTS) Run(ctx context.Context, texts <-chan string, emit func([]byte) error) (resultErr error) {
	defer s.stop()
	defer s.conn.CloseNow()
	defer func() { s.meter.err = resultErr; s.meter.finish() }()
	if s.normalizePCM {
		var savePCM func()
		emit, savePCM = meteredPCM(s.meter, emit)
		defer savePCM()
	}
	work, cancel := context.WithCancel(ctx)
	sent := make(chan struct{})
	finishing := make(chan struct{})
	var writeErr error
	characters := 0
	send := func(action string, input map[string]any) error {
		return wsWrite(work, s.conn, map[string]any{"header": map[string]string{"action": action, "task_id": s.id, "streaming": "duplex"}, "payload": map[string]any{"input": input}})
	}
	go func() {
		defer close(sent)
		for {
			select {
			case <-work.Done():
				writeErr = work.Err()
				return
			case text, open := <-texts:
				if !open {
					if characters == 0 {
						writeErr = ProviderError("语音合成文本为空")
					} else {
						close(finishing)
						writeErr = send("finish-task", map[string]any{})
					}
					if writeErr != nil {
						cancel()
					}
					return
				}
				if strings.TrimSpace(text) == "" {
					continue
				}
				characters += utf8.RuneCountInString(text)
				if characters > 20000 {
					writeErr = ProviderError("语音合成文本超过预算")
					cancel()
					return
				}
				if writeErr = send("continue-task", map[string]any{"text": text}); writeErr != nil {
					cancel()
					return
				}
			}
		}
	}()
	defer func() { cancel(); s.conn.CloseNow(); <-sent; s.meter.record.Units["characters"] = float64(characters) }()
	rate, channels := s.profile.providerAudio(24000)
	convert := newProtocolPCM(rate, 24000, channels, 1)
	var carry []byte
	received := 0
	for {
		kind, raw, err := s.conn.Read(work)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			select {
			case <-sent:
				if writeErr != nil {
					return requestFailure(ctx, writeErr, "语音输入中断")
				}
			default:
			}
			return ProviderError("语音合成连接中断，未收到任务完成事件")
		}
		if kind == websocket.MessageBinary {
			received += len(raw)
			if received > maxAudioBytes {
				return ProviderError("合成音频超过 20 MiB")
			}
			if s.normalizePCM {
				data := append(carry, raw...)
				n := len(data) / (2 * channels) * (2 * channels)
				carry = append([]byte{}, data[n:]...)
				raw, err = convert.convert(data[:n])
				if err != nil {
					return err
				}
			}
			if len(raw) > 0 {
				if err := emit(raw); err != nil {
					return err
				}
			}
			continue
		}
		if kind != websocket.MessageText {
			return ProviderError("语音合成返回未知帧类型")
		}
		mapped, err := transformJSON(raw, s.conn.wire.IncomingEvents, s.conn.bindings)
		if err != nil {
			return err
		}
		var event dashscopeEvent
		if json.Unmarshal(mapped, &event) != nil {
			return ProviderError("语音合成事件不是有效 JSON")
		}
		if event.Header.Event == "task-failed" {
			return ProviderError("语音合成任务失败，请核对模型、音色、权限和额度")
		}
		if event.Header.TaskID != s.id {
			return ProviderError("语音合成事件与当前任务不匹配")
		}
		switch event.Header.Event {
		case "task-finished":
			select {
			case <-finishing:
			default:
				return ProviderError("语音任务提前结束，输入文本尚未提交完成")
			}
			<-sent
			if writeErr != nil {
				return requestFailure(ctx, writeErr, "语音输入没有发送完成")
			}
			if received == 0 || len(carry) != 0 {
				return ProviderError("语音合成没有返回完整音频")
			}
			return nil
		case "result-generated", "task-started":
		default:
			return ProviderError("语音合成返回尚未支持的任务事件")
		}
	}
}

// 将流式合成适配为一次性语音输出，供普通消息朗读和功能验证使用。
func runDashscopeSpeech(ctx context.Context, p *CompatibleProvider, v Profile, text string) ([]byte, string, error) {
	format := v.ResponseFormat
	if format == "" {
		format = "mp3"
	}
	if !containsString([]string{"mp3", "wav", "pcm"}, format) {
		return nil, "", ProviderError("此语音任务处理器支持 mp3、wav、pcm 输出；请在操作的音频格式中选择对应格式")
	}
	upstream := format
	if format == "wav" {
		upstream = "pcm"
	}
	stream, err := p.openDashscopeTTS(ctx, v, upstream, format == "wav")
	if err != nil {
		return nil, "", err
	}
	input := make(chan string, 1)
	input <- text
	close(input)
	var data []byte
	if err := stream.Run(ctx, input, func(chunk []byte) error {
		if len(data)+len(chunk) > maxAudioBytes {
			return ProviderError("合成音频超过大小限制")
		}
		data = append(data, chunk...)
		return nil
	}); err != nil {
		return nil, "", err
	}
	switch format {
	case "wav":
		return diagnosticWAV(data), "audio/wav", nil
	case "pcm":
		return data, "audio/pcm", nil
	default:
		return data, "audio/mpeg", nil
	}
}
