package companion

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"sync"
	"time"

	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
)

// SDP is exchanged by the backend. Provider credentials never reach a browser.
// G.711 is negotiated explicitly, keeping the deployment CGO-free.
func realtimeWebRTCAdapter() ProtocolAdapter {
	d := ProtocolDefinition{ID: "openai.realtime.webrtc", Driver: "openai.realtime.webrtc", Name: "实时文字与音频会话 · Realtime WebRTC", Version: 1, Transport: "webrtc", Framing: "SDP / DTLS-SRTP PCMU / datachannel JSON", ModelField: "model_id", Capabilities: []string{"chat", "vision", "stt_stream", "tts_stream"}, Invocations: []string{"duplex_stream"}, NativeTools: true, InputSources: []string{"stream", "inline"}, Paths: map[string]string{"chat": "/v1/realtime/calls", "vision": "/v1/realtime/calls", "stt_stream": "/v1/realtime/calls", "tts_stream": "/v1/realtime/calls"}, Description: "后端协商 PCMU 音轨和 JSON 数据通道；ICE/STUN/TURN 与 session 均由扩展参数配置。"}
	a := ProtocolAdapter{Definition: d, LegacyAdapter: "explicit", Live: openRealtimeWebRTC, Native: generateRealtimeWebRTC}
	a.Chat = func(ctx context.Context, p *CompatibleProvider, v Profile, m []ModelMessage, emit func(ProviderDelta) error) error {
		input := NativeRequest{}
		for _, x := range m {
			input.Messages = append(input.Messages, NativeMessage{Role: x.Role, Text: x.Content, Images: x.Images})
		}
		_, e := generateRealtimeWebRTC(ctx, p, v, input, func(n NativeEvent) error {
			if n.Type == "text" {
				return emit(ProviderDelta{Text: n.Delta})
			}
			return nil
		})
		return e
	}
	a.ASR = func(ctx context.Context, p *CompatibleProvider, v Profile, options VoiceSettings) (ASRStream, error) {
		s, e := openRealtimeWebRTC(ctx, p, v, LiveOptions{})
		if e != nil {
			return nil, e
		}
		local, _ := v.resolvedOperation.Parameters.Extra["local_commit"].(bool)
		return &rtcASR{session: s, localCommit: local, options: options}, nil
	}
	a.TTS = func(ctx context.Context, p *CompatibleProvider, v Profile) (SpeechStream, error) {
		return &rtcTTS{p: p, v: v}, nil
	}
	return a
}

type rtcLive struct {
	outputMu         sync.Mutex
	pc               *webrtc.PeerConnection
	dc               *webrtc.DataChannel
	track            *webrtc.TrackLocalStaticSample
	ctx              context.Context
	cancel           context.CancelFunc
	once             sync.Once
	writeMu          sync.Mutex
	stateMu          sync.Mutex
	queue            chan LiveEvent
	fault            chan error
	wire             WireCompatibility
	bindings         map[string]any
	inputPCM         *protocolPCM
	outputPCM        *protocolPCM
	carry            []byte
	partials         map[string]string
	calls            map[string]NativeToolCall
	allowed          map[string]bool
	items            map[string]NativeToolCall
	transcription    bool
	audio            bool
	responseComplete bool
}

func rtcAPI() (*webrtc.API, error) {
	engine := &webrtc.MediaEngine{}
	if e := engine.RegisterCodec(webrtc.RTPCodecParameters{RTPCodecCapability: webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypePCMU, ClockRate: 8000, Channels: 1}, PayloadType: 0}, webrtc.RTPCodecTypeAudio); e != nil {
		return nil, e
	}
	return webrtc.NewAPI(webrtc.WithMediaEngine(engine)), nil
}

// 建立实时连接，协商媒体轨道与控制消息通道，在同一会话内处理音频和业务事件。
func openRealtimeWebRTC(ctx context.Context, p *CompatibleProvider, v Profile, o LiveOptions) (LiveSession, error) {
	if len(o.Tools) > 64 || o.ResumeHandle != "" {
		return nil, ProviderError("WebRTC 工具数量过大或该协议不支持恢复句柄")
	}
	api, e := rtcAPI()
	if e != nil {
		return nil, e
	}
	cfg := webrtc.Configuration{}
	if extra, ok := v.resolvedOperation.Parameters.Extra["ice_servers"]; ok {
		raw, _ := json.Marshal(extra)
		if json.Unmarshal(raw, &cfg.ICEServers) != nil || len(cfg.ICEServers) > 16 {
			return nil, ProviderError("ICE 服务配置无效")
		}
	}
	if policy, _ := v.resolvedOperation.Parameters.Extra["ice_transport_policy"].(string); policy == "relay" {
		cfg.ICETransportPolicy = webrtc.ICETransportPolicyRelay
	}
	pc, e := api.NewPeerConnection(cfg)
	if e != nil {
		return nil, ProviderError("无法创建 WebRTC 会话")
	}
	life, cancel := context.WithCancel(ctx)
	s := &rtcLive{pc: pc, ctx: life, cancel: cancel, queue: make(chan LiveEvent, 128), fault: make(chan error, 1), wire: v.definition().Wire, inputPCM: newProtocolPCM(16000, 8000, 1, 1), outputPCM: newProtocolPCM(8000, 24000, 1, 1), partials: map[string]string{}, calls: map[string]NativeToolCall{}, items: map[string]NativeToolCall{}, allowed: map[string]bool{}, transcription: v.resolvedOperation.Capability == "stt_stream"}
	success := false
	defer func() {
		if !success {
			s.Close()
		}
	}()
	s.track, e = webrtc.NewTrackLocalStaticSample(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypePCMU, ClockRate: 8000, Channels: 1}, "audio", "partner")
	if e != nil {
		return nil, e
	}
	sender, e := pc.AddTrack(s.track)
	if e != nil {
		return nil, e
	}
	go func() {
		b := make([]byte, 1500)
		for {
			if _, _, err := sender.Read(b); err != nil {
				return
			}
		}
	}()
	ready := make(chan struct{})
	var readyOnce sync.Once
	s.dc, e = pc.CreateDataChannel("oai-events", nil)
	if e != nil {
		return nil, e
	}
	s.dc.OnOpen(func() { readyOnce.Do(func() { close(ready) }) })
	s.dc.OnMessage(func(m webrtc.DataChannelMessage) {
		if !m.IsString || len(m.Data) > 2<<20 {
			s.fail(ProviderError("WebRTC 数据通道返回无效或过大的事件"))
			return
		}
		s.stateMu.Lock()
		err := s.consume(m.Data)
		s.stateMu.Unlock()
		if err != nil {
			s.fail(err)
		}
	})
	s.dc.OnError(func(error) { s.fail(ProviderError("WebRTC 数据通道中断")) })
	pc.OnConnectionStateChange(func(state webrtc.PeerConnectionState) {
		if state == webrtc.PeerConnectionStateFailed || state == webrtc.PeerConnectionStateClosed {
			s.fail(ProviderError("WebRTC 连接已中断"))
		}
	})
	pc.OnTrack(func(track *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		if track.Codec().MimeType != webrtc.MimeTypePCMU {
			s.fail(ProviderError("WebRTC 上游未使用协商的 PCMU 编码"))
			return
		}
		for {
			packet, _, err := track.ReadRTP()
			if err != nil {
				return
			}
			pcm := make([]byte, len(packet.Payload)*2)
			for i, value := range packet.Payload {
				binary.LittleEndian.PutUint16(pcm[i*2:], uint16(muLawDecode(value)))
			}
			s.outputMu.Lock()
			converted, err := s.outputPCM.convert(pcm)
			s.outputMu.Unlock()
			if err != nil {
				s.fail(err)
				return
			}
			if len(converted) > 0 {
				s.push(LiveEvent{Type: "audio", Audio: converted})
			}
		}
	})
	modalities := o.Modalities
	if len(modalities) == 0 {
		modalities = []string{"text"}
	}
	s.audio = false
	for _, m := range modalities {
		if m == "audio" || m == "AUDIO" {
			s.audio = true
		}
	}
	session := map[string]any{"type": "realtime", "model": v.Model, "output_modalities": modalities, "instructions": o.System}
	if s.transcription {
		transcription := map[string]any{"model": v.Model}
		if v.Language != "" {
			transcription["language"] = v.Language
		}
		session = map[string]any{"type": "transcription", "audio": map[string]any{"input": map[string]any{"transcription": transcription, "turn_detection": map[string]any{"type": "server_vad"}}}}
	}
	if extra, ok := v.resolvedOperation.Parameters.Extra["session"].(map[string]any); ok {
		session = mergeJSONObject(session, extra)
	}
	tools := []any{}
	for _, t := range o.Tools {
		if !nativeToolName.MatchString(t.Name) || s.allowed[t.Name] || t.Schema == nil {
			return nil, ProviderError("WebRTC 工具声明无效")
		}
		s.allowed[t.Name] = true
		tools = append(tools, map[string]any{"type": "function", "name": t.Name, "description": t.Description, "parameters": t.Schema})
	}
	if !s.transcription {
		session["tools"] = tools
	}
	offer, e := pc.CreateOffer(nil)
	if e != nil {
		return nil, e
	}
	gathered := webrtc.GatheringCompletePromise(pc)
	if e = pc.SetLocalDescription(offer); e != nil {
		return nil, e
	}
	handshake, stop := context.WithTimeout(ctx, 15*time.Second)
	defer stop()
	select {
	case <-handshake.Done():
		return nil, ProviderError("WebRTC ICE 收集超时，请检查网络和 ICE 配置")
	case <-gathered:
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	_ = writer.WriteField("sdp", pc.LocalDescription().SDP)
	raw, _ := json.Marshal(session)
	_ = writer.WriteField("session", string(raw))
	_ = writer.Close()
	req, e := http.NewRequestWithContext(protocolContext(handshake, v), "POST", v.requestURL(v.apiPath(v.resolvedOperation.Capability)), &body)
	if e != nil {
		return nil, e
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	p.authorize(req, v)
	s.bindings = p.protocolBindings(v, req)
	response, e := p.do(req)
	if e != nil {
		return nil, requestFailure(ctx, e, "WebRTC SDP 交换失败")
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, modelHTTPError(response.StatusCode)
	}
	answer, e := io.ReadAll(io.LimitReader(response.Body, (1<<20)+1))
	if e != nil || len(answer) > 1<<20 {
		return nil, ProviderError("WebRTC SDP 回答中断或过大")
	}
	if e = pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: string(answer)}); e != nil {
		return nil, ProviderError("WebRTC SDP 回答无效或音频编码不兼容")
	}
	select {
	case <-ready:
		success = true
		go func() { <-life.Done(); s.Close() }()
		return meterLive(ctx, p, v, s), nil
	case err := <-s.fault:
		return nil, err
	case <-handshake.Done():
		return nil, ProviderError("WebRTC 通道建立超时，请检查 UDP、STUN/TURN 或防火墙")
	}
}
func (s *rtcLive) push(e LiveEvent) {
	select {
	case s.queue <- e:
	case <-s.ctx.Done():
	default:
		s.fail(ProviderError("WebRTC 事件积压超过预算"))
	}
}
func (s *rtcLive) fail(e error) {
	select {
	case s.fault <- e:
	default:
	}
	s.cancel()
}
func (s *rtcLive) write(ctx context.Context, event any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.ctx.Err() != nil {
		return ProviderError("WebRTC 会话已关闭")
	}
	raw, e := json.Marshal(event)
	if e == nil {
		raw, e = transformJSON(raw, s.wire.OutgoingEvents, s.bindings)
	}
	if e != nil {
		return e
	}
	if s.dc.BufferedAmount() > 2<<20 {
		return ProviderError("WebRTC 发送缓冲区已满")
	}
	if e = s.dc.SendText(string(raw)); e != nil {
		return ProviderError("WebRTC 事件发送失败")
	}
	return nil
}

// Send 将上层实时输入按类型送到对应的媒体或控制通道。
func (s *rtcLive) Send(ctx context.Context, in LiveInput) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if len(in.Audio) > 0 {
		if len(in.Audio)%2 != 0 || len(in.Audio) > 1<<20 {
			return ProviderError("WebRTC 输入须为 16 kHz 单声道 PCM16")
		}
		converted, e := s.inputPCM.convert(in.Audio)
		if e != nil {
			return e
		}
		s.carry = append(s.carry, converted...)
		for len(s.carry) >= 320 {
			payload := make([]byte, 160)
			for i := range payload {
				payload[i] = muLawEncode(int16(binary.LittleEndian.Uint16(s.carry[i*2:])))
			}
			s.carry = s.carry[320:]
			if e = s.track.WriteSample(media.Sample{Data: payload, Duration: 20 * time.Millisecond}); e != nil {
				return ProviderError("WebRTC 音频发送失败")
			}
		}
		return nil
	}
	if in.AudioEnd {
		if len(s.carry) > 0 {
			payload := make([]byte, 160)
			for i := range payload {
				sample := int16(0)
				if i*2+1 < len(s.carry) {
					sample = int16(binary.LittleEndian.Uint16(s.carry[i*2:]))
				}
				payload[i] = muLawEncode(sample)
			}
			s.carry = nil
			if e := s.track.WriteSample(media.Sample{Data: payload, Duration: 20 * time.Millisecond}); e != nil {
				return ProviderError("WebRTC 尾部音频发送失败")
			}
		}
		return s.write(ctx, map[string]string{"type": "input_audio_buffer.commit"})
	}
	if in.AudioClear {
		s.carry = nil
		return s.write(ctx, map[string]string{"type": "input_audio_buffer.clear"})
	}
	if len(in.Results) > 0 {
		s.stateMu.Lock()
		defer s.stateMu.Unlock()
		seen := map[string]bool{}
		for _, r := range in.Results {
			call, ok := s.calls[r.ID]
			if !ok || seen[r.ID] || call.Name != r.Name || len(r.Content) > 64<<10 || !json.Valid(r.Content) {
				return ProviderError("WebRTC 工具结果不匹配或已取消")
			}
			seen[r.ID] = true
		}
		for _, r := range in.Results {
			if e := s.write(ctx, map[string]any{"type": "conversation.item.create", "item": map[string]any{"type": "function_call_output", "call_id": r.ID, "output": string(r.Content)}}); e != nil {
				return e
			}
			delete(s.calls, r.ID)
		}
		return s.write(ctx, map[string]string{"type": "response.create"})
	}
	history := in.History
	if in.Text != "" {
		history = append(history, NativeMessage{Role: "user", Text: in.Text})
	}
	if len(history) == 0 || len(history) > 256 {
		return ProviderError("WebRTC 文字或历史输入无效")
	}
	for _, m := range history {
		role := m.Role
		content := []any{}
		kind := "input_text"
		if role == "assistant" {
			kind = "output_text"
		}
		if m.Text != "" {
			content = append(content, map[string]string{"type": kind, "text": m.Text})
		}
		for _, im := range m.Images {
			content = append(content, map[string]string{"type": "input_image", "image_url": "data:" + im.ContentType + ";base64," + im.Data})
		}
		if len(content) > 0 {
			if e := s.write(ctx, map[string]any{"type": "conversation.item.create", "item": map[string]any{"type": "message", "role": role, "content": content}}); e != nil {
				return e
			}
		}
		for _, c := range m.Calls {
			if e := s.write(ctx, map[string]any{"type": "conversation.item.create", "item": map[string]any{"type": "function_call", "call_id": c.ID, "name": c.Name, "arguments": string(c.Arguments)}}); e != nil {
				return e
			}
		}
		for _, r := range m.Results {
			if e := s.write(ctx, map[string]any{"type": "conversation.item.create", "item": map[string]any{"type": "function_call_output", "call_id": r.ID, "output": string(r.Content)}}); e != nil {
				return e
			}
		}
	}
	return s.write(ctx, map[string]string{"type": "response.create"})
}
func (s *rtcLive) Read(ctx context.Context) (LiveEvent, error) {
	select {
	case e := <-s.queue:
		return e, nil
	case e := <-s.fault:
		return LiveEvent{}, e
	case <-ctx.Done():
		return LiveEvent{}, ctx.Err()
	case <-s.ctx.Done():
		select {
		case e := <-s.fault:
			return LiveEvent{}, e
		default:
			return LiveEvent{}, ProviderError("WebRTC 会话已结束")
		}
	}
}
func (s *rtcLive) Close() error {
	var err error
	s.once.Do(func() { s.cancel(); err = s.pc.Close() })
	return err
}

// 将远端实时事件转换为本地会话消息，供上层统一处理转写、回复和结束状态。
func (s *rtcLive) consume(raw []byte) error {
	raw, e := transformJSON(raw, s.wire.IncomingEvents, nil)
	if e != nil {
		return e
	}
	var v struct {
		Type, Delta, Text, Transcript, Arguments string
		ItemID                                   string `json:"item_id"`
		Item                                     struct {
			Type, ID, Name, Arguments string
			CallID                    string `json:"call_id"`
		}
		Response struct{ Status string }
	}
	if json.Unmarshal(raw, &v) != nil {
		return ProviderError("WebRTC JSON 事件无效")
	}
	switch v.Type {
	case "error", "conversation.item.input_audio_transcription.failed":
		return ProviderError("WebRTC 上游会话失败，请检查权限和参数")
	case "input_audio_buffer.speech_started":
		s.push(LiveEvent{Type: "speech", ItemID: v.ItemID})
		s.push(LiveEvent{Type: "interrupted"})
	case "conversation.item.input_audio_transcription.delta":
		if v.ItemID == "" || len(s.partials) >= 512 {
			return ProviderError("WebRTC 转写分句标识无效")
		}
		s.partials[v.ItemID] += v.Delta
		if len(s.partials[v.ItemID]) > 48000 {
			return ProviderError("WebRTC 转写过长")
		}
		s.push(LiveEvent{Type: "transcript.partial", Text: s.partials[v.ItemID], ItemID: v.ItemID})
	case "conversation.item.input_audio_transcription.completed":
		if v.ItemID == "" || !validLength(v.Transcript, 0, 12000) {
			return ProviderError("WebRTC 转写定稿无效")
		}
		delete(s.partials, v.ItemID)
		s.push(LiveEvent{Type: "transcript.final", Text: v.Transcript, ItemID: v.ItemID})
	case "response.output_text.delta", "response.text.delta":
		s.push(LiveEvent{Type: "text", Text: v.Delta})
	case "response.output_audio_transcript.delta":
		s.push(LiveEvent{Type: "output_transcript", Text: v.Delta})
	case "response.output_item.added":
		if v.Item.Type == "function_call" {
			s.items[v.Item.ID] = NativeToolCall{ID: v.Item.CallID, Name: v.Item.Name}
		}
	case "response.function_call_arguments.done":
		call := s.items[v.ItemID]
		var args map[string]any
		if call.ID == "" || !s.allowed[call.Name] || s.calls[call.ID].ID != "" || len(s.calls) >= 32 || len(v.Arguments) > 64<<10 || json.Unmarshal([]byte(v.Arguments), &args) != nil || args == nil {
			return ProviderError("WebRTC 原生工具调用无效、重复或未声明")
		}
		call.Arguments = json.RawMessage(v.Arguments)
		s.calls[call.ID] = call
		s.push(LiveEvent{Type: "tool.calls", Calls: []NativeToolCall{call}})
	case "response.done":
		var usage struct{ Response json.RawMessage }
		_ = json.Unmarshal(raw, &usage)
		if len(usage.Response) > 0 {
			s.push(LiveEvent{Type: "usage", Usage: usage.Response})
		}
		if v.Response.Status != "completed" && v.Response.Status != "cancelled" {
			return ProviderError("WebRTC 生成未完成")
		}
		if v.Response.Status == "cancelled" {
			ids := []string{}
			for id := range s.calls {
				ids = append(ids, id)
			}
			s.calls = map[string]NativeToolCall{}
			s.push(LiveEvent{Type: "tool.cancel", IDs: ids})
			s.push(LiveEvent{Type: "interrupted"})
		}
		s.responseComplete = true
		if !s.audio {
			s.push(LiveEvent{Type: "turn_complete"})
		}
		s.items = map[string]NativeToolCall{}
	case "output_audio_buffer.stopped":
		if s.audio {
			s.push(LiveEvent{Type: "turn_complete"})
		}
	case "output_audio_buffer.cleared":
		s.push(LiveEvent{Type: "interrupted"})
	}
	return nil
}
func muLawEncode(sample int16) byte {
	value := int(sample)
	mask := byte(0xff)
	if value < 0 {
		value = -value
		mask = 0x7f
	}
	if value > 32635 {
		value = 32635
	}
	value += 132
	segment := 0
	for limit := 0xff; value > limit && segment < 7; limit = (limit << 1) | 1 {
		segment++
	}
	return byte((segment<<4)|((value>>(segment+3))&0xf)) ^ mask
}
func muLawDecode(value byte) int16 {
	value = ^value
	sample := (int(value&15) << 3) + 132
	sample <<= uint((value & 0x70) >> 4)
	sample -= 132
	if value&0x80 != 0 {
		sample = -sample
	}
	return int16(sample)
}

// 复用实时连接提供单独的语音识别能力，让其他聊天模型仍可独立配置。
type rtcASR struct {
	session        LiveSession
	mu             sync.Mutex
	localCommit    bool
	options        VoiceSettings
	samples, quiet int
	voiced         bool
}

func (s *rtcASR) Send(ctx context.Context, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if e := s.session.Send(ctx, LiveInput{Audio: data}); e != nil {
		return e
	}
	if !s.localCommit {
		return nil
	}
	energy := float64(0)
	for i := 0; i+1 < len(data); i += 2 {
		v := float64(int16(binary.LittleEndian.Uint16(data[i:]))) / 32768
		energy += v * v
	}
	n := len(data) / 2
	s.samples += n
	threshold := s.options.Threshold
	if threshold <= 0 {
		threshold = .015
	}
	if n > 0 && math.Sqrt(energy/float64(n)) >= threshold {
		s.voiced = true
		s.quiet = 0
	} else {
		s.quiet += n
	}
	minimum, maximum, silence := s.options.MinimumMS, s.options.MaximumMS, s.options.SilenceMS
	if maximum <= 0 {
		maximum = 30000
	}
	if silence <= 0 {
		silence = 750
	}
	if s.voiced && s.samples*1000/16000 >= minimum && (s.quiet*1000/16000 >= silence || s.samples*1000/16000 >= maximum) {
		if e := s.session.Send(ctx, LiveInput{AudioEnd: true}); e != nil {
			return e
		}
		s.samples, s.quiet, s.voiced = 0, 0, false
	} else if !s.voiced && s.samples*1000/16000 >= maximum {
		if e := s.session.Send(ctx, LiveInput{AudioClear: true}); e != nil {
			return e
		}
		s.samples, s.quiet = 0, 0
	}
	return nil
}
func (s *rtcASR) Close() { s.session.Close() }
func (s *rtcASR) Read(ctx context.Context) (ASREvent, error) {
	for {
		e, err := s.session.Read(ctx)
		if err != nil {
			return ASREvent{}, err
		}
		switch e.Type {
		case "speech":
			return ASREvent{Type: "speech", ItemID: e.ItemID}, nil
		case "transcript.partial":
			return ASREvent{Type: "partial", Text: e.Text, ItemID: e.ItemID}, nil
		case "transcript.final":
			return ASREvent{Type: "final", Text: e.Text, ItemID: e.ItemID}, nil
		}
	}
}
func generateRealtimeWebRTC(ctx context.Context, p *CompatibleProvider, v Profile, in NativeRequest, emit func(NativeEvent) error) (NativeResponse, error) {
	tools := in.Tools
	if in.Choice == "none" {
		tools = nil
	}
	session, e := openRealtimeWebRTC(ctx, p, v, LiveOptions{Tools: tools, Modalities: []string{"text"}})
	if e != nil {
		return NativeResponse{}, e
	}
	defer session.Close()
	if e = session.Send(ctx, LiveInput{History: in.Messages}); e != nil {
		return NativeResponse{}, e
	}
	c := newNativeCollector(in, emit)
	c.response.Protocol = v.driverID()
	for {
		event, e := session.Read(ctx)
		if e != nil {
			return NativeResponse{}, e
		}
		switch event.Type {
		case "text":
			if e = c.event(NativeEvent{Type: "text", Delta: event.Text}); e != nil {
				return NativeResponse{}, e
			}
		case "tool.calls":
			for _, call := range event.Calls {
				if e = nativeCallEvent(c, call.ID, call.ID, call.Name, call.Arguments); e != nil {
					return NativeResponse{}, e
				}
			}
		case "turn_complete":
			_ = c.event(NativeEvent{Type: "done"})
			return c.finish()
		case "interrupted":
			return NativeResponse{}, ProviderError("WebRTC 原生工具生成已中断，未执行本轮工具")
		}
	}
}

type rtcTTS struct {
	p *CompatibleProvider
	v Profile
}

func (s *rtcTTS) Run(ctx context.Context, text <-chan string, emit func([]byte) error) error {
	session, e := openRealtimeWebRTC(ctx, s.p, s.v, LiveOptions{Modalities: []string{"audio"}, System: "Read each supplied text exactly as written, without any additional words."})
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
			if e = session.Send(ctx, LiveInput{Text: piece}); e != nil {
				return e
			}
			got := false
			for {
				event, e := session.Read(ctx)
				if e != nil {
					return e
				}
				if event.Type == "audio" {
					got = true
					if e = emit(event.Audio); e != nil {
						return e
					}
				}
				if event.Type == "turn_complete" {
					if !got {
						return ProviderError("WebRTC 未返回音频")
					}
					break
				}
			}
		}
	}
}
