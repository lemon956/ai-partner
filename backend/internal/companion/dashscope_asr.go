package companion

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

func dashscopeASRAdapter() ProtocolAdapter {
	return ProtocolAdapter{Definition: ProtocolDefinition{ID: "dashscope.asr.task", Driver: "dashscope.asr.task", Name: "录音与实时转文字 · 语音任务 WebSocket", Version: 1, Capabilities: []string{"stt", "stt_stream"}, Invocations: []string{"request_response", "duplex_stream"}, CapabilityInvocations: map[string][]string{"stt": {"request_response"}, "stt_stream": {"duplex_stream"}}, Transport: "websocket", Framing: "json task events + binary audio", ModelField: "model_id", InputSources: []string{"upload", "stream"}, Paths: map[string]string{"stt": "/api-ws/v1/inference", "stt_stream": "/api-ws/v1/inference"}}, LegacyAdapter: "explicit", Transcribe: runDashscopeFileASR, ASR: func(ctx context.Context, p *CompatibleProvider, v Profile, _ VoiceSettings) (ASRStream, error) {
		return p.openDashscopeASR(ctx, v)
	}}
}

type dashscopeASR struct {
	conn           *protocolSocket
	id             string
	audio          *protocolPCM
	meter          *usageMeter
	bytes          atomic.Int64
	failed         atomic.Bool
	once           sync.Once
	finishOnce     sync.Once
	finishErr      error
	writeMu        sync.Mutex
	closed         atomic.Bool
	fileInput      bool
	durationMicros atomic.Int64
}

// 建立识别任务并完成协议初始化，得到可持续发送音频的会话。
func (p *CompatibleProvider) openDashscopeASR(ctx context.Context, v Profile) (*dashscopeASR, error) {
	capability := v.resolvedOperation.Capability
	conn, err := p.streamDial(ctx, v, v.apiPath(capability))
	if err != nil {
		return nil, err
	}
	id := modelTaskRequestID()
	rate, channels := v.providerAudio(16000)
	format := v.resolvedOperation.Media.Container
	if format == "" {
		format = "pcm"
	}
	if capability == "stt_stream" && format != "pcm" {
		conn.CloseNow()
		return nil, ProviderError("实时语音输入使用 PCM16 音频，请将此操作的媒体容器配置为 pcm；录音上传操作可单独选择文件格式")
	}
	parameters := map[string]any{"format": format, "sample_rate": rate}
	if extra, ok := v.resolvedOperation.Parameters.Extra["provider_parameters"].(map[string]any); ok {
		parameters = mergeJSONObject(parameters, extra)
	}
	parameters["format"], parameters["sample_rate"] = format, rate
	input := map[string]any{}
	if extra, ok := v.resolvedOperation.Parameters.Extra["provider_input"].(map[string]any); ok {
		input = extra
	}
	start := map[string]any{"header": map[string]string{"action": "run-task", "task_id": id, "streaming": "duplex"}, "payload": map[string]any{"task_group": "audio", "task": "asr", "function": "recognition", "model": v.Model, "parameters": parameters, "input": input}}
	ready, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := wsWrite(ready, conn, start); err != nil {
		conn.CloseNow()
		return nil, requestFailure(ctx, err, "无法开始语音识别任务")
	}
	message, err := readDashscopeEvent(ready, conn, id)
	if err != nil || message.Header.Event != "task-started" {
		conn.CloseNow()
		if err != nil {
			return nil, err
		}
		return nil, ProviderError("语音任务未确认启动，不能发送音频")
	}
	return &dashscopeASR{conn: conn, id: id, audio: newProtocolPCM(16000, rate, 1, channels), meter: p.meter(ctx, v), fileInput: capability == "stt"}, nil
}

type dashscopeEvent struct {
	Header struct {
		Event  string `json:"event"`
		TaskID string `json:"task_id"`
	} `json:"header"`
	Payload struct {
		Output struct {
			Usage *struct {
				Duration float64 `json:"duration"`
			} `json:"usage"`
			Sentence struct {
				Text      string `json:"text"`
				BeginTime int64  `json:"begin_time"`
				End       bool   `json:"sentence_end"`
				Heartbeat bool   `json:"heartbeat"`
			} `json:"sentence"`
		} `json:"output"`
	} `json:"payload"`
}

func readDashscopeEvent(ctx context.Context, conn *protocolSocket, id string) (dashscopeEvent, error) {
	var event dashscopeEvent
	if err := wsRead(ctx, conn, &event); err != nil {
		return event, requestFailure(ctx, err, "语音任务连接中断，未收到完整识别结果")
	}
	if event.Header.Event == "task-failed" {
		return event, ProviderError("语音识别任务失败，请核对模型权限、格式、额度和服务状态")
	}
	if event.Header.TaskID != id {
		return event, ProviderError("语音识别响应与当前任务标识不匹配")
	}
	return event, nil
}

func (s *dashscopeASR) sendPacket(ctx context.Context, data []byte) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if s.closed.Load() {
		return ProviderError("语音任务已关闭")
	}
	return s.conn.Write(ctx, websocket.MessageBinary, data)
}
func (s *dashscopeASR) Send(ctx context.Context, data []byte) error {
	s.bytes.Add(int64(len(data)))
	pcm, err := s.audio.convert(data)
	if err != nil {
		return err
	}
	if len(pcm) == 0 {
		return nil
	}
	if err := s.sendPacket(ctx, pcm); err != nil {
		s.failed.Store(true)
		return requestFailure(ctx, err, "语音音频发送失败")
	}
	return nil
}

// 输入结束仅通知服务端不再发送新音频，最后的识别结果仍要通过读取路径接收。
func (s *dashscopeASR) Finish(ctx context.Context) error {
	s.finishOnce.Do(func() {
		s.writeMu.Lock()
		defer s.writeMu.Unlock()
		s.finishErr = wsWrite(ctx, s.conn, map[string]any{"header": map[string]string{"action": "finish-task", "task_id": s.id, "streaming": "duplex"}, "payload": map[string]any{"input": map[string]any{}}})
	})
	return s.finishErr
}
func (s *dashscopeASR) Read(ctx context.Context) (ASREvent, error) {
	for {
		event, err := readDashscopeEvent(ctx, s.conn, s.id)
		if err != nil {
			s.failed.Store(true)
			return ASREvent{}, err
		}
		switch event.Header.Event {
		case "result-generated":
			if usage := event.Payload.Output.Usage; usage != nil && usage.Duration >= 0 && usage.Duration < 24*3600 {
				s.durationMicros.Store(int64(usage.Duration * 1e6))
			}
			sentence := event.Payload.Output.Sentence
			if sentence.Heartbeat {
				continue
			}
			if !validLength(sentence.Text, 0, 12000) {
				return ASREvent{}, ProviderError("语音识别正文过大")
			}
			kind := "partial"
			if sentence.End {
				kind = "final"
			}
			return ASREvent{Type: kind, ItemID: fmt.Sprintf("%s:%d", s.id, sentence.BeginTime), Text: sentence.Text}, nil
		case "task-finished":
			return ASREvent{}, io.EOF
		case "task-started":
			continue
		default:
			return ASREvent{}, ProviderError("语音识别返回未支持的任务事件")
		}
	}
}
func (s *dashscopeASR) Close() {
	s.once.Do(func() {
		s.closed.Store(true)
		_ = s.conn.CloseNow()
		if s.meter != nil {
			if s.failed.Load() {
				s.meter.err = ProviderError("语音任务未正常结束")
			}
			if !s.fileInput {
				s.meter.record.Units["audio_seconds"] = float64(s.bytes.Load()) / 32000
			} else {
				s.meter.record.Units["audio_input_bytes"] = float64(s.bytes.Load())
				if duration := s.durationMicros.Load(); duration > 0 {
					s.meter.record.Units["audio_seconds"] = float64(duration) / 1e6
				}
			}
			s.meter.finish()
		}
	})
}

// 使用同一套识别协议转写完整文件，按分片和发送间隔模拟连续的音频输入。
func runDashscopeFileASR(ctx context.Context, p *CompatibleProvider, v Profile, audio []byte, name string) (string, error) {
	if len(audio) == 0 || len(audio) > maxAudioBytes {
		return "", ProviderError("录音为空或超过 20 MiB")
	}
	op := *v.resolvedOperation
	v.resolvedOperation = &op
	format := strings.TrimPrefix(strings.ToLower(filepath.Ext(name)), ".")
	if format == "" {
		format = op.Media.Container
	}
	op.Media.Container = format
	if format == "wav" {
		rate, channels, _, err := saucWAVInfo(audio)
		if err != nil {
			return "", err
		}
		op.Media.SampleRate, op.Media.Channels = rate, channels
	}
	stream, err := p.openDashscopeASR(ctx, v)
	if err != nil {
		return "", err
	}
	defer stream.Close()
	size, interval, err := saucPacketOptions(op.Parameters.Extra)
	if err != nil {
		return "", err
	}
	work, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	var sendErr error
	go func() {
		defer close(done)
		for start := 0; start < len(audio); {
			end := min(len(audio), start+size)
			if sendErr = stream.sendPacket(work, audio[start:end]); sendErr != nil {
				cancel()
				return
			}
			stream.bytes.Add(int64(end - start))
			start = end
			if interval > 0 && start < len(audio) {
				timer := time.NewTimer(interval)
				select {
				case <-timer.C:
				case <-work.Done():
					timer.Stop()
					sendErr = work.Err()
					return
				}
			}
		}
		sendErr = stream.Finish(work)
		if sendErr != nil {
			cancel()
		}
	}()
	defer func() { cancel(); stream.Close(); <-done }()
	finals := map[string]string{}
	order := []string{}
	pending := map[string]bool{}
	for {
		event, err := stream.Read(work)
		if err == io.EOF {
			<-done
			if sendErr != nil {
				return "", requestFailure(ctx, sendErr, "音频发送未完成")
			}
			if len(pending) > 0 {
				return "", ProviderError("语音任务结束但仍有未定稿的识别结果")
			}
			texts := []string{}
			for _, id := range order {
				texts = append(texts, finals[id])
			}
			joined := strings.TrimSpace(strings.Join(texts, "\n"))
			if !validLength(joined, 0, 12000) {
				return "", ProviderError("录音识别正文超过长度上限")
			}
			return joined, nil
		}
		if err != nil {
			return "", err
		}
		if event.Type == "final" {
			if _, seen := finals[event.ItemID]; !seen {
				if len(order) >= 512 {
					return "", ProviderError("录音分句数量超过上限")
				}
				order = append(order, event.ItemID)
			}
			finals[event.ItemID] = event.Text
			delete(pending, event.ItemID)
		} else if event.Text != "" {
			if len(pending) >= 512 {
				return "", ProviderError("录音未定稿分句数量超过上限")
			}
			pending[event.ItemID] = true
		}
	}
}
