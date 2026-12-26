package companion

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Live transports expose normalized events; they never execute a tool themselves.
type LiveOptions struct {
	System       string
	Tools        []NativeTool
	Modalities   []string
	ResumeHandle string
}
type LiveInput struct {
	Text       string
	History    []NativeMessage
	Audio      []byte
	AudioEnd   bool
	AudioClear bool
	Results    []NativeToolResult
}
type LiveEvent struct {
	Usage        json.RawMessage  `json:"-"`
	Type         string           `json:"type"`
	Text         string           `json:"text,omitempty"`
	Audio        []byte           `json:"audio,omitempty"`
	ItemID       string           `json:"item_id,omitempty"`
	Calls        []NativeToolCall `json:"calls,omitempty"`
	IDs          []string         `json:"ids,omitempty"`
	ResumeHandle string           `json:"resume_handle,omitempty"`
}

// LiveSession 允许上层分别发送音频、文字和控制信号，并持续读取多模态事件。
type LiveSession interface {
	Send(context.Context, LiveInput) error
	Read(context.Context) (LiveEvent, error)
	Close() error
}

func (p *CompatibleProvider) OpenLive(ctx context.Context, v Profile, options LiveOptions) (LiveSession, error) {
	if v.route != nil {
		return routeCall(ctx, p, v, routeInput{live: true}, func(ctx context.Context, child Profile, _ *routeAttempt) (LiveSession, error) {
			return p.OpenLive(ctx, child, options)
		})
	}
	cap := "chat"
	if v.resolvedOperation != nil {
		cap = v.resolvedOperation.Capability
	} else if op, ok := v.Operations[v.selectedOperation]; ok {
		cap = op.Capability
	} else if _, op, e := v.operationFor("chat", v.selectedOperation); e == nil {
		cap = op.Capability
	}
	v, a, e := p.operation(v, cap)
	if e != nil {
		return nil, e
	}
	if a.Live == nil {
		return nil, unsupportedProtocol("实时模型会话")
	}
	bounded, cancel := operationContext(ctx, v)
	session, err := a.Live(bounded, p, v, options)
	if err != nil {
		cancel()
		return nil, err
	}
	wrapped := &boundedLive{LiveSession: session, cancel: cancel}
	go func() { <-bounded.Done(); wrapped.Close() }()
	return wrapped, nil
}
func geminiLiveAdapter() ProtocolAdapter {
	d := ProtocolDefinition{ID: "gemini.live", Driver: "gemini.live", Name: "实时文字与音频会话 · Gemini Live", Version: 1, Transport: "websocket", Framing: "bidirectional json + pcm", ModelField: "model_id", Capabilities: []string{"chat", "vision", "stt_stream", "tts_stream"}, Invocations: []string{"duplex_stream"}, NativeTools: true, InputSources: []string{"stream", "inline"}, Paths: map[string]string{"chat": "/ws/google.ai.generativelanguage.v1beta.GenerativeService.BidiGenerateContent", "vision": "/ws/google.ai.generativelanguage.v1beta.GenerativeService.BidiGenerateContent", "stt_stream": "/ws/google.ai.generativelanguage.v1beta.GenerativeService.BidiGenerateContent", "tts_stream": "/ws/google.ai.generativelanguage.v1beta.GenerativeService.BidiGenerateContent"}, Description: "等待 setupComplete 后才发送输入；支持原生工具、取消、插话、转写与显式恢复句柄，不重放音频或写操作。"}
	a := ProtocolAdapter{Definition: d, LegacyAdapter: "explicit", Live: openGeminiLive, Native: generateGeminiLive}
	a.Chat = func(ctx context.Context, p *CompatibleProvider, v Profile, messages []ModelMessage, emit func(ProviderDelta) error) error {
		r := NativeRequest{}
		for _, m := range messages {
			r.Messages = append(r.Messages, NativeMessage{Role: m.Role, Text: m.Content, Images: m.Images})
		}
		_, e := generateGeminiLive(ctx, p, v, r, func(n NativeEvent) error {
			if n.Type == "text" {
				return emit(ProviderDelta{Text: n.Delta})
			}
			return nil
		})
		return e
	}
	a.ASR = func(ctx context.Context, p *CompatibleProvider, v Profile, _ VoiceSettings) (ASRStream, error) {
		s, e := openGeminiLive(ctx, p, v, LiveOptions{Modalities: []string{"TEXT"}, System: "Transcribe the user's speech accurately. Do not answer questions."})
		if e != nil {
			return nil, e
		}
		return &geminiLiveASR{session: s, id: identifier()}, nil
	}
	a.TTS = func(ctx context.Context, p *CompatibleProvider, v Profile) (SpeechStream, error) {
		return &geminiLiveTTS{p: p, v: v}, nil
	}
	return a
}

type geminiLiveSession struct {
	readMu      sync.Mutex
	converter   *protocolPCM
	conn        *protocolSocket
	mu          sync.Mutex
	pending     []LiveEvent
	calls       map[string]NativeToolCall
	allowed     map[string]bool
	resume      string
	turn        string
	transcript  string
	outputBytes int
	audioCarry  []byte
	audioRate   int
	closed      bool
}

// 配置实时模型和媒体格式，建立会话后在同一连接上交换输入与生成结果。
func openGeminiLive(ctx context.Context, p *CompatibleProvider, v Profile, o LiveOptions) (LiveSession, error) {
	if len(o.Tools) > 64 || len(o.ResumeHandle) > 4096 {
		return nil, ProviderError("实时会话工具或恢复句柄过大")
	}
	if v.auth == nil {
		v.auth = &EndpointAuth{Type: "header_api_key", Header: "x-goog-api-key", SecretRef: v.APIKeyEnv}
	}
	conn, e := p.streamDial(ctx, v, v.apiPath(v.resolvedOperation.Capability))
	if e != nil {
		return nil, e
	}
	modalities := o.Modalities
	if len(modalities) == 0 {
		modalities = []string{"TEXT"}
	}
	model := v.Model
	if !strings.HasPrefix(model, "models/") {
		model = "models/" + model
	}
	setup := map[string]any{"model": model, "generationConfig": map[string]any{"responseModalities": modalities}, "inputAudioTranscription": map[string]any{}, "outputAudioTranscription": map[string]any{}}
	if o.System != "" {
		setup["systemInstruction"] = map[string]any{"parts": []any{map[string]string{"text": o.System}}}
	}
	allowed := map[string]bool{}
	declarations := []any{}
	for _, t := range o.Tools {
		if !nativeToolName.MatchString(t.Name) || allowed[t.Name] || t.Schema == nil {
			conn.CloseNow()
			return nil, ProviderError("实时会话工具声明无效")
		}
		allowed[t.Name] = true
		declarations = append(declarations, map[string]any{"name": t.Name, "description": t.Description, "parameters": t.Schema})
	}
	if len(declarations) > 0 {
		setup["tools"] = []any{map[string]any{"functionDeclarations": declarations}}
	}
	if extra, ok := v.resolvedOperation.Parameters.Extra["setup"].(map[string]any); ok {
		setup = mergeJSONObject(setup, extra)
	}
	// Tool declarations always come from the checked call site, not untrusted input.
	delete(setup, "tools")
	if len(declarations) > 0 {
		setup["tools"] = []any{map[string]any{"functionDeclarations": declarations}}
	}
	if o.ResumeHandle != "" {
		setup["sessionResumption"] = map[string]string{"handle": o.ResumeHandle}
	}
	ready, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if e = wsWrite(ready, conn, map[string]any{"setup": setup}); e != nil {
		conn.CloseNow()
		return nil, requestFailure(ctx, e, "Live 配置发送失败")
	}
	var ack map[string]json.RawMessage
	if e = wsRead(ready, conn, &ack); e != nil {
		conn.CloseNow()
		return nil, requestFailure(ctx, e, "Live 握手未完成")
	}
	if ack["setupComplete"] == nil {
		conn.CloseNow()
		return nil, ProviderError("Live 未确认 setupComplete，请检查模型、权限和配置")
	}
	return meterLive(ctx, p, v, &geminiLiveSession{conn: conn, calls: map[string]NativeToolCall{}, allowed: allowed, turn: identifier()}), nil
}
func (s *geminiLiveSession) Send(ctx context.Context, in LiveInput) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ProviderError("实时会话已关闭")
	}
	kinds := 0
	if len(in.Audio) > 0 {
		kinds++
	}
	if in.AudioEnd {
		kinds++
	}
	if len(in.Results) > 0 {
		kinds++
	}
	if in.Text != "" || len(in.History) > 0 {
		kinds++
	}
	if kinds != 1 {
		return ProviderError("每次实时输入须选择音频、音频结束、文字或工具结果之一")
	}
	if len(in.Audio) > 0 {
		if len(in.Audio)%2 != 0 || len(in.Audio) > 1<<20 {
			return ProviderError("实时音频须为 16 kHz 单声道 PCM16，单帧不超过 1 MiB")
		}
		return wsWrite(ctx, s.conn, map[string]any{"realtimeInput": map[string]any{"audio": map[string]string{"mimeType": "audio/pcm;rate=16000", "data": base64.StdEncoding.EncodeToString(in.Audio)}}})
	}
	if in.AudioEnd {
		return wsWrite(ctx, s.conn, map[string]any{"realtimeInput": map[string]bool{"audioStreamEnd": true}})
	}
	if len(in.Results) > 0 {
		responses := []any{}
		seen := map[string]bool{}
		for _, r := range in.Results {
			call, ok := s.calls[r.ID]
			var result any
			if !ok || seen[r.ID] || r.Name != call.Name || len(r.Content) > 64<<10 || json.Unmarshal(r.Content, &result) != nil {
				return ProviderError("实时工具结果缺少匹配调用、已取消或编码无效")
			}
			seen[r.ID] = true
			if r.Error {
				result = map[string]any{"error": result}
			}
			responses = append(responses, map[string]any{"id": r.ID, "name": call.Name, "response": result})
		}
		if e := wsWrite(ctx, s.conn, map[string]any{"toolResponse": map[string]any{"functionResponses": responses}}); e != nil {
			return e
		}
		for id := range seen {
			delete(s.calls, id)
		}
		return nil
	}
	history := in.History
	if in.Text != "" {
		history = append(history, NativeMessage{Role: "user", Text: in.Text})
	}
	if len(history) > 256 {
		return ProviderError("实时会话历史消息过多")
	}
	turns := []any{}
	size := 0
	for _, m := range history {
		role := m.Role
		if role == "assistant" {
			role = "model"
		}
		if role == "tool" {
			role = "user"
		}
		if !containsString([]string{"user", "model"}, role) {
			return ProviderError("实时历史只接受用户和模型消息")
		}
		parts := nativeTextParts(m, "gemini.generate_content")
		for _, call := range m.Calls {
			parts = append(parts, map[string]any{"functionCall": map[string]any{"id": call.ID, "name": call.Name, "args": call.Arguments}})
		}
		for _, result := range m.Results {
			parts = append(parts, map[string]any{"functionResponse": map[string]any{"id": result.ID, "name": result.Name, "response": result.Content}})
		}
		if len(parts) > 0 {
			turns = append(turns, map[string]any{"role": role, "parts": parts})
		}
		size += len(m.Text)
		for _, im := range m.Images {
			size += len(im.Data)
		}
	}
	if size > 16<<20 {
		return ProviderError("实时会话输入超过预算")
	}
	return wsWrite(ctx, s.conn, map[string]any{"clientContent": map[string]any{"turns": turns, "turnComplete": true}})
}
func (s *geminiLiveSession) Read(ctx context.Context) (LiveEvent, error) {
	s.readMu.Lock()
	defer s.readMu.Unlock()
	for {
		s.mu.Lock()
		if len(s.pending) > 0 {
			e := s.pending[0]
			s.pending = s.pending[1:]
			s.mu.Unlock()
			return e, nil
		}
		s.mu.Unlock()
		var raw map[string]json.RawMessage
		if e := wsRead(ctx, s.conn, &raw); e != nil {
			return LiveEvent{}, requestFailure(ctx, e, "Live 会话连接中断")
		}
		s.mu.Lock()
		e := s.consume(raw)
		s.mu.Unlock()
		if e != nil {
			return LiveEvent{}, e
		}
	}
}

// 一个远程响应可能同时含文字、音频、工具或结束信息，需要拆成上层能够依次消费的事件。
func (s *geminiLiveSession) consume(raw map[string]json.RawMessage) error {
	if raw["usageMetadata"] != nil {
		payload, _ := json.Marshal(map[string]json.RawMessage{"usageMetadata": raw["usageMetadata"]})
		s.pending = append(s.pending, LiveEvent{Type: "usage", Usage: payload})
	}
	if raw["error"] != nil {
		return ProviderError("Live 上游返回错误，请检查模型与会话参数")
	}
	if v := raw["toolCallCancellation"]; v != nil {
		var c struct {
			IDs []string `json:"ids"`
		}
		if json.Unmarshal(v, &c) != nil {
			return ProviderError("Live 工具取消事件无效")
		}
		for _, id := range c.IDs {
			delete(s.calls, id)
		}
		s.pending = append(s.pending, LiveEvent{Type: "tool.cancel", IDs: c.IDs})
	}
	if v := raw["toolCall"]; v != nil {
		var c struct {
			Calls []struct {
				ID, Name string
				Args     json.RawMessage
			} `json:"functionCalls"`
		}
		if json.Unmarshal(v, &c) != nil || len(c.Calls) > 32 {
			return ProviderError("Live 工具事件无效")
		}
		calls := []NativeToolCall{}
		for _, call := range c.Calls {
			var args map[string]any
			if call.ID == "" || !s.allowed[call.Name] || s.calls[call.ID].ID != "" || len(s.calls) >= 64 || len(call.Args) > 64<<10 || json.Unmarshal(call.Args, &args) != nil || args == nil {
				return ProviderError("Live 工具调用未声明、重复或参数无效")
			}
			normalized := NativeToolCall{ID: call.ID, Name: call.Name, Arguments: call.Args}
			s.calls[call.ID] = normalized
			calls = append(calls, normalized)
		}
		if len(calls) > 0 {
			s.pending = append(s.pending, LiveEvent{Type: "tool.calls", Calls: calls})
		}
	}
	if v := raw["sessionResumptionUpdate"]; v != nil {
		var r struct {
			Resumable bool
			Handle    string `json:"newHandle"`
		}
		if json.Unmarshal(v, &r) != nil {
			return ProviderError("Live 恢复事件无效")
		}
		if r.Resumable {
			s.resume = r.Handle
		} else {
			s.resume = ""
		}
		s.pending = append(s.pending, LiveEvent{Type: "resume", ResumeHandle: s.resume})
	}
	if raw["goAway"] != nil {
		s.pending = append(s.pending, LiveEvent{Type: "go_away", ResumeHandle: s.resume})
	}
	if v := raw["serverContent"]; v != nil {
		var c struct {
			ModelTurn struct {
				Parts []struct {
					Text    string
					Thought bool
					Data    *struct{ MIME, Data string } `json:"inlineData"`
				}
			}
			Input *struct {
				Text     string
				Finished bool
			} `json:"inputTranscription"`
			Interim *struct {
				Text     string
				Finished bool
			} `json:"interimInputTranscription"`
			Output *struct {
				Text     string
				Finished bool
			} `json:"outputTranscription"`
			Interrupted, TurnComplete bool
			GenerationComplete        bool
		}
		if e := json.Unmarshal(v, &c); e != nil {
			return ProviderError("Live 内容事件无效")
		}
		if c.Interrupted {
			s.audioCarry = nil
			s.pending = append(s.pending, LiveEvent{Type: "interrupted", ItemID: s.turn})
		}
		for _, part := range c.ModelTurn.Parts {
			if part.Text != "" && !part.Thought {
				s.outputBytes += len(part.Text)
				s.pending = append(s.pending, LiveEvent{Type: "text", Text: part.Text, ItemID: s.turn})
			}
		}

		// Decode inlineData separately to retain the exact camel-case MIME field.
		var audio struct {
			ModelTurn struct {
				Parts []struct {
					Inline *struct {
						MIME string `json:"mimeType"`
						Data string
					} `json:"inlineData"`
				}
			}
		}
		_ = json.Unmarshal(v, &audio)
		for _, part := range audio.ModelTurn.Parts {
			if part.Inline == nil {
				continue
			}
			mime := part.Inline.MIME
			if !strings.HasPrefix(mime, "audio/pcm") {
				return ProviderError("Live 音频须为 PCM；请配置响应格式")
			}
			rate := 24000
			for _, param := range strings.Split(mime, ";")[1:] {
				if strings.HasPrefix(param, "rate=") {
					n, e := strconv.Atoi(strings.TrimPrefix(param, "rate="))
					if e != nil || n < 8000 || n > 96000 {
						return ProviderError("Live 采样率无效")
					}
					rate = n
				}
			}
			pcm, e := base64.StdEncoding.DecodeString(part.Inline.Data)
			if e != nil {
				return ProviderError("Live 音频编码无效")
			}
			if len(s.audioCarry) > 0 && rate != s.audioRate {
				return ProviderError("Live 音频在半个采样处切换格式")
			}
			s.audioRate = rate
			pcm = append(s.audioCarry, pcm...)
			s.audioCarry = nil
			if len(pcm)%2 != 0 {
				s.audioCarry = append([]byte{}, pcm[len(pcm)-1])
				pcm = pcm[:len(pcm)-1]
			}
			s.outputBytes += len(pcm)
			if len(pcm) > 0 {
				if s.converter == nil || s.converter.from != rate {
					s.converter = newProtocolPCM(rate, 24000, 1, 1)
				}
				converted, err := s.converter.convert(pcm)
				if err != nil {
					return err
				}
				s.pending = append(s.pending, LiveEvent{Type: "audio", Audio: converted, ItemID: s.turn})
			}
		}
		transcript := c.Input
		if transcript == nil {
			transcript = c.Interim
		}
		if transcript != nil {
			s.transcript += transcript.Text
			if len(s.transcript) > 48000 {
				return ProviderError("Live 转写超过预算")
			}
			kind := "transcript.partial"
			if transcript.Finished {
				kind = "transcript.final"
			}
			s.pending = append(s.pending, LiveEvent{Type: kind, Text: s.transcript, ItemID: s.turn})
			if transcript.Finished {
				s.transcript = ""
			}
		}
		if c.Output != nil {
			s.pending = append(s.pending, LiveEvent{Type: "output_transcript", Text: c.Output.Text, ItemID: s.turn})
		}
		if s.outputBytes > 32<<20 {
			return ProviderError("Live 单轮输出超过预算")
		}
		if c.TurnComplete {
			if len(s.audioCarry) > 0 {
				return ProviderError("Live 音频采样未完整结束")
			}
			if s.transcript != "" {
				s.pending = append(s.pending, LiveEvent{Type: "transcript.final", Text: s.transcript, ItemID: s.turn})
				s.transcript = ""
			}
			s.pending = append(s.pending, LiveEvent{Type: "turn_complete", ItemID: s.turn})
			s.turn = identifier()
			s.outputBytes = 0
		}
	}
	if len(s.pending) > 128 {
		return ProviderError("Live 事件积压超过预算")
	}
	return nil
}
func (s *geminiLiveSession) Close() error {
	s.mu.Lock()
	s.closed = true
	s.calls = map[string]NativeToolCall{}
	s.mu.Unlock()
	s.conn.CloseNow()
	return nil
}
func generateGeminiLive(ctx context.Context, p *CompatibleProvider, v Profile, in NativeRequest, emit func(NativeEvent) error) (NativeResponse, error) {
	if in.Schema != nil {
		return NativeResponse{}, ProviderError("Live 结构化输出请使用原生工具 Schema 或普通生成协议")
	}
	system := ""
	history := []NativeMessage{}
	for _, m := range in.Messages {
		if m.Role == "system" {
			system += m.Text + "\n"
		} else {
			history = append(history, m)
		}
	}
	tools := in.Tools
	if in.Choice == "none" {
		tools = nil
	}
	session, e := openGeminiLive(ctx, p, v, LiveOptions{System: system, Tools: tools, Modalities: []string{"TEXT"}})
	if e != nil {
		return NativeResponse{}, e
	}
	defer session.Close()
	if e = session.Send(ctx, LiveInput{History: history}); e != nil {
		return NativeResponse{}, e
	}
	collector := newNativeCollector(in, emit)
	collector.response.Protocol = "gemini.live"
	for {
		event, e := session.Read(ctx)
		if e != nil {
			return NativeResponse{}, e
		}
		switch event.Type {
		case "text":
			if e = collector.event(NativeEvent{Type: "text", Delta: event.Text}); e != nil {
				return NativeResponse{}, e
			}
		case "tool.calls":
			for i, c := range event.Calls {
				if e = nativeCallEvent(collector, fmt.Sprint(i), c.ID, c.Name, c.Arguments); e != nil {
					return NativeResponse{}, e
				}
			}
			_ = collector.event(NativeEvent{Type: "done"})
			return collector.finish()
		case "turn_complete":
			_ = collector.event(NativeEvent{Type: "done"})
			return collector.finish()
		case "go_away":
			return NativeResponse{}, ProviderError("Live 服务要求重连；未重放本轮输入，请显式使用恢复句柄")
		}
	}
}

// 把完整实时会话适配为仅提供识别的流，以便继续使用其他聊天和合成模型。
type geminiLiveASR struct {
	session LiveSession
	id      string
}

func (s *geminiLiveASR) Send(ctx context.Context, data []byte) error {
	return s.session.Send(ctx, LiveInput{Audio: data})
}
func (s *geminiLiveASR) Read(ctx context.Context) (ASREvent, error) {
	for {
		e, err := s.session.Read(ctx)
		if err != nil {
			return ASREvent{}, err
		}
		switch e.Type {
		case "transcript.partial":
			return ASREvent{Type: "partial", Text: e.Text, ItemID: e.ItemID}, nil
		case "transcript.final":
			return ASREvent{Type: "final", Text: e.Text, ItemID: e.ItemID}, nil
		case "go_away":
			return ASREvent{}, ProviderError("Live 转写会话需要恢复，请重新连接")
		}
	}
}
func (s *geminiLiveASR) Close() { _ = s.session.Close() }

type geminiLiveTTS struct {
	p *CompatibleProvider
	v Profile
}

func (s *geminiLiveTTS) Run(ctx context.Context, text <-chan string, emit func([]byte) error) error {
	session, e := openGeminiLive(ctx, s.p, s.v, LiveOptions{Modalities: []string{"AUDIO"}, System: "Read each supplied text exactly as written. Do not add or remove words."})
	if e != nil {
		return e
	}
	defer session.Close()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case piece, ok := <-text:
			if !ok {
				return nil
			}
			if strings.TrimSpace(piece) == "" {
				continue
			}
			if e = session.Send(ctx, LiveInput{Text: piece}); e != nil {
				return e
			}
			audio := false
			for {
				event, e := session.Read(ctx)
				if e != nil {
					return e
				}
				if event.Type == "audio" {
					audio = true
					if e = emit(event.Audio); e != nil {
						return e
					}
				}
				if event.Type == "turn_complete" {
					if !audio {
						return ProviderError("Live 合成未返回音频")
					}
					break
				}
				if event.Type == "go_away" {
					return ProviderError("Live 合成要求恢复，未重复发送文字")
				}
			}
		}
	}
}
