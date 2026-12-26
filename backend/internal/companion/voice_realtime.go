package companion

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/coder/websocket"
)

type voiceTicket struct {
	ClientContext                             *ClientContext
	ConversationID, OwnerHash, CredentialHash string
	Owner                                     bool
	Expires                                   time.Time
}

const nativeVoiceHeader = "X-Partner-Voice-Ticket"

// 部分鸿蒙原生连接会省略来源端口，兼容范围仅限持有通话票据的升级请求，连接后仍需复核凭据。
// Older HarmonyOS WebSockets omit the port in Origin, even on a LAN with a
// non-default port. Accept only this mismatch, on a native ticket upgrade.
// The ticket is consumed and its credential is revalidated in realtimeVoice.
func (s *Server) harmonyVoiceOrigin(r *http.Request, origin *url.URL) bool {
	if r.Method != http.MethodGet || r.URL.Path != "/api/voice/realtime" ||
		!strings.EqualFold(r.Header.Get("Upgrade"), "websocket") || len(r.Header.Values("Origin")) != 1 ||
		r.Header.Get("Sec-Fetch-Mode") != "" || r.Header.Get("Cookie") != "" || r.URL.Query().Has("ticket") ||
		origin.User != nil || origin.Path != "" || origin.RawQuery != "" || origin.Fragment != "" ||
		(origin.Scheme != "http" && origin.Scheme != "https") || origin.Port() != "" {
		return false
	}
	host := &url.URL{Host: r.Host}
	token := r.Header.Get(nativeVoiceHeader)
	if host.Port() == "" || !strings.EqualFold(origin.Hostname(), host.Hostname()) || token == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.voiceTickets[digest([]byte(token))]
	return ok && t.ClientContext != nil && t.ClientContext.Platform == "harmonyos" && time.Now().Before(t.Expires)
}

func (s *Server) streamProvider() VoiceStreamProvider {
	if s.VoiceProvider != nil {
		return s.VoiceProvider
	}
	return s.mediaProvider()
}
func (s *Server) voiceProfiles(ctx context.Context) (Settings, error) {
	settings, err := s.currentSettings(ctx)
	if err != nil {
		return settings, err
	}
	if settings.Voice.Transport != "streaming" {
		return settings, httpError{400, "当前为分段 HTTP 通话，请在语音设置切换为流式通话。"}
	}
	for role, capability := range map[string]string{"realtime_stt": "stt_stream", "realtime_tts": "tts_stream"} {
		profile := settings.Profile(role)
		adapter, ok := profile.adapter(profile.protocolID(capability))
		implemented := ok && (capability == "stt_stream" && adapter.ASR != nil || capability == "tts_stream" && adapter.TTS != nil)
		if !implemented || !profile.Enabled || profile.missingModelIdentifier() || profile.BaseURL == "" {
			return settings, httpError{400, "请分配已启用且支持对应流式能力的识别与合成模型。"}
		}
		if requiresModelSecret(profile) && !s.mediaProvider().credentialsReady(profile) {
			return settings, httpError{400, "所选流式服务声明需要鉴权，请配置该连接引用的密钥。"}
		}
	}

	return settings, nil
}

// 为本次通话签发短期连接票据，客户端无需把长期凭据直接放入实时连接地址。
func (s *Server) voiceSessionTicket(w http.ResponseWriter, r *http.Request) error {
	var input struct {
		ConversationID string         `json:"conversation_id"`
		ClientContext  *ClientContext `json:"client_context,omitempty"`
	}
	if err := readInput(w, r, &input); err != nil {
		return err
	}
	if err := input.ClientContext.validate(); err != nil {
		return err
	}
	if _, err := s.voiceProfiles(r.Context()); err != nil {
		return err
	}
	if input.ConversationID == "" {
		return httpError{422, "请先创建或选择聊天。"}
	}
	if err := s.requireConversation(r.Context(), input.ConversationID); err != nil {
		return err
	}
	conversation, err := s.Store.Conversation(r.Context(), input.ConversationID)
	if err != nil {
		return err
	}
	// 从文字会话发起电话时单独分配通话记录，保留机器人关联，同时隔离两种对话历史。
	// Legacy clients may request a call from a text conversation. Always allocate
	// an independent call record instead of writing voice turns into text history.
	if conversation.Kind != "call" {
		conversation, err = s.Store.createCompanionConversation(r.Context(), "call", conversation.CompanionID, conversation.CompanionSnapshot)
		if err != nil {
			return err
		}
		input.ConversationID = conversation.ID
	}
	if conversation.EndedAt != nil {
		return httpError{409, "通话已结束，请重新拨打"}
	}
	token, err := newSessionToken("pv_")
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, ticket := range s.voiceTickets {
		if time.Now().After(ticket.Expires) {
			delete(s.voiceTickets, key)
		}
	}
	if s.closing || len(s.voiceCalls) > 0 {
		return httpError{409, "已有语音通话，先挂断后再拨打。"}
	}
	if len(s.voiceTickets) >= 16 {
		return httpError{429, "语音连接请求过多，请稍后重试。"}
	}
	value := credential(r)
	s.voiceTickets[digest([]byte(token))] = voiceTicket{ClientContext: input.ClientContext, ConversationID: input.ConversationID, OwnerHash: s.ownerHash(), CredentialHash: digest([]byte(value)), Owner: value == s.Config.AccessToken, Expires: time.Now().Add(30 * time.Second)}
	info := map[string]any{"ticket": token, "expires_in": 30, "conversation_id": input.ConversationID}
	if input.ClientContext != nil && input.ClientContext.Platform == "harmonyos" {
		info["native_ticket_header"] = true
	}
	writeJSON(w, 200, info)
	return nil
}

// 消费票据时移除对应记录，避免同一票据重复建立多个会话。
func (s *Server) consumeVoiceTicket(ctx context.Context, token string) (voiceTicket, bool) {
	s.mu.Lock()
	ticket, ok := s.voiceTickets[digest([]byte(token))]
	delete(s.voiceTickets, digest([]byte(token)))
	s.mu.Unlock()
	if !ok || time.Now().After(ticket.Expires) || !s.voiceCredentialValid(ctx, ticket) {
		return ticket, false
	}
	return ticket, true
}

func (s *Server) voiceCredentialValid(ctx context.Context, ticket voiceTicket) bool {
	if ticket.OwnerHash != s.ownerHash() {
		return false
	}
	if !ticket.Owner {
		var valid bool
		err := s.Store.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM auth_sessions WHERE token_hash=$1 AND owner_hash=$2 AND kind IN ('browser','device') AND expires_at>now())", ticket.CredentialHash, ticket.OwnerHash).Scan(&valid)
		if err != nil || !valid {
			return false
		}
	}
	return true
}

// 播放窗口跟踪已发送和已确认的音频进度。客户端播放跟不上时，发送方应等待可用空间。
type pcmWindow struct {
	mu           sync.Mutex
	available    int
	sent         int64
	acknowledged int64
	changed      chan struct{}
}

func newPCMWindow() *pcmWindow { return &pcmWindow{available: 48000, changed: make(chan struct{}, 1)} }
func (w *pcmWindow) ack(n int) {
	w.mu.Lock()
	if n > 0 && n <= 7680 && w.available+n <= 48000 {
		w.available += n
		w.acknowledged += int64(n)
	}
	w.mu.Unlock()
	select {
	case w.changed <- struct{}{}:
	default:
	}
}
func (w *pcmWindow) wait(ctx context.Context, n int) error {
	for {
		w.mu.Lock()
		ready := w.available >= n
		if ready && n > 0 {
			w.available -= n
			w.sent += int64(n)
		}
		w.mu.Unlock()
		if ready {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-w.changed:
		}
	}
}

// 等待播放端消化已发送的音频，避免刚发完最后一个分片就把整轮标记为播放结束。
func (w *pcmWindow) drained(ctx context.Context) error {
	for {
		w.mu.Lock()
		done := w.available == 48000
		w.mu.Unlock()
		if done {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-w.changed:
		}
	}
}
func (w *pcmWindow) progress() (int64, int64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.sent, w.acknowledged
}

type voiceTurn struct {
	id     int64
	cancel context.CancelFunc
	window *pcmWindow
}
type voiceTurnDone struct{ id int64 }
type voiceInput struct {
	View          string         `json:"view,omitempty"`
	ClientContext *ClientContext `json:"client_context,omitempty"`
	Type          string         `json:"type"`
	Muted         bool           `json:"muted"`
	TurnID        int64          `json:"turn_id"`
	Bytes         int            `json:"bytes"`
}
type asrPacket struct {
	event ASREvent
	epoch int
	err   error
}

// 实时通话的事件循环统一协调客户端控制帧、音频输入、识别结果和回复协程。
func (s *Server) realtimeVoice(w http.ResponseWriter, r *http.Request) (retErr error) {
	token := r.URL.Query().Get("ticket")
	native := r.Header.Get(nativeVoiceHeader)
	if native != "" {
		if token != "" {
			return httpError{400, "语音凭据重复"}
		}
		token = native
	}
	ticket, ok := s.consumeVoiceTicket(r.Context(), token)
	if !ok || (native != "" && (ticket.ClientContext == nil || ticket.ClientContext.Platform != "harmonyos")) {
		return httpError{401, "语音连接凭据失效，请重新拨打。"}
	}
	settings, err := s.voiceProfiles(r.Context())
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(usageConversation(withVoiceRoutes(context.Background()), ticket.ConversationID), time.Duration(settings.Voice.SessionMinutes)*time.Minute)
	s.mu.Lock()
	if s.closing || len(s.voiceCalls) > 0 {
		s.mu.Unlock()
		cancel()
		return httpError{409, "已有语音通话或服务正在关闭。"}
	}
	s.voiceCalls[ticket.ConversationID] = cancel
	s.turns.Add(1)
	s.mu.Unlock()
	defer func() {
		cancel()
		s.mu.Lock()
		delete(s.voiceCalls, ticket.ConversationID)
		s.mu.Unlock()
		s.turns.Done()
	}()
	patterns := []string{}
	for _, origin := range s.Config.AllowedOrigins {
		if u, e := url.Parse(origin); e == nil {
			patterns = append(patterns, u.Host)
		}
	}
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: patterns})
	if err != nil {
		return nil
	}
	defer conn.CloseNow()
	ctx, session := s.Store.beginAgentTrace(ctx, "voice", ticket.ConversationID)
	defer func() {
		if retErr != nil {
			session.finish(retErr, nil)
		} else {
			session.finish(ctx.Err(), nil)
		}
	}()
	conn.SetReadLimit(16 << 10)
	var writeMu sync.Mutex
	var generation atomic.Int64
	// 多个协程共用同一条连接发送事件，通过轮次标识让播放端区分新回复与已中断的旧回复。
	emit := func(kind string, id int64, data any) error {
		writeMu.Lock()
		defer writeMu.Unlock()
		if id > 0 && id != generation.Load() {
			return context.Canceled
		}
		writeCtx, finish := context.WithTimeout(ctx, 10*time.Second)
		defer finish()
		return wsWrite(writeCtx, conn, map[string]any{"type": kind, "turn_id": id, "data": data})
	}
	type clientPacket struct {
		audio   []byte
		control *voiceInput
	}
	input := make(chan clientPacket, 24)
	readErrors := make(chan error, 1)
	go func() {
		for {
			kind, raw, e := conn.Read(ctx)
			if e != nil {
				readErrors <- e
				return
			}
			packet := clientPacket{}
			if kind == websocket.MessageBinary {
				packet.audio = raw
			} else {
				var value voiceInput
				if decodeObject(raw, &value) != nil {
					readErrors <- errors.New("语音控制消息无效")
					return
				}
				packet.control = &value
			}
			select {
			case input <- packet:
			case <-ctx.Done():
				return
			}
		}
	}()
	packets := make(chan asrPacket, 32)
	asrEpoch := 0
	var asr ASRStream
	var asrCancel context.CancelFunc
	var recognition *agentSpan
	closeASR := func() {
		asrEpoch++
		if asrCancel != nil {
			asrCancel()
		}
		if asr != nil {
			asr.Close()
			recognition.finish(ctx.Err(), nil)
			asr = nil
		}
	}
	defer closeASR()
	// 新开识别流时单独启动接收循环，通过代次标记隔离重连前尚在途的识别结果。
	openASR := func() error {
		closeASR()
		epoch := asrEpoch
		var ownCtx context.Context
		ownCtx, recognition = beginAgentSpan(ctx, "stream_asr")
		ownCtx, asrCancel = context.WithCancel(ownCtx)
		stream, e := s.streamProvider().OpenASR(ownCtx, settings.Profile("realtime_stt"), settings.Voice)
		if e != nil {
			recognition.finish(e, nil)
			session.finish(e, nil)
			return e
		}
		asr = stream
		go func() {
			for {
				event, e := stream.Read(ownCtx)
				select {
				case packets <- asrPacket{event: event, epoch: epoch, err: e}:
				case <-ownCtx.Done():
					return
				}
				if e != nil {
					return
				}
			}
		}()
		return nil
	}
	if err = openASR(); err != nil {
		_ = emit("error", 0, map[string]string{"message": providerMessage(err)})
		return nil
	}
	if err = s.Store.CallState(ctx, ticket.ConversationID, "connected"); err != nil {
		return err
	}
	defer func() {
		cleanup, finish := context.WithTimeout(context.Background(), 5*time.Second)
		defer finish()
		_ = s.Store.CallState(cleanup, ticket.ConversationID, "ended")
	}()
	openingTimer := time.NewTimer(5 * time.Second)
	defer openingTimer.Stop()
	heardSpeech := false
	initialLoudSamples := 0
	// 设备权限与日历目标可能在通话中更新。当前轮次保留启动时的快照，新上下文只影响后续轮次。
	// Only the event loop replaces this pointer. Each turn keeps its own
	// immutable snapshot, including the calendar binding, until it completes.
	device := ticket.ClientContext
	view := ""
	if emit("session.ready", 0, map[string]any{"conversation_id": ticket.ConversationID, "trace_id": agentTraceID(ctx), "input_rate": 16000, "output_rate": 24000, "context_update": device != nil, "portrait_update": true}) != nil {
		return nil
	}
	muted := false
	var active *voiceTurn
	pending := []string{}
	done := make(chan voiceTurnDone, 2)
	order := []string{}
	known := map[string]bool{}
	finals := map[string]string{}
	seen := map[string]bool{}
	ignored := map[string]bool{}
	// 打断时先使旧轮次失效，再停止生成和播放，防止晚到的音频重新进入扬声器。
	interrupt := func() {
		if active == nil || active.id != generation.Load() {
			return
		}
		old := active.id
		active.cancel()
		generation.Add(1)
		_ = emit("response.interrupted", 0, map[string]any{"turn_id": old})
	}
	defer func() {
		if active != nil {
			active.cancel()
			select {
			case <-done:
			case <-time.After(7 * time.Second):
			}
		}
	}()
	// 为新发言建立独立的取消范围，用户打断某次回复时仍要保持整条电话连接。
	start := func(text string) {
		ownCtx, stop := context.WithCancel(ctx)
		id := generation.Add(1)
		turn := &voiceTurn{id: id, cancel: stop, window: newPCMWindow()}
		active = turn
		request := r.Clone(withActionPrincipal(withClientContext(withAvatarView(ownCtx, view), device), ticket.CredentialHash))
		request.SetPathValue("id", ticket.ConversationID)
		go func() {
			defer func() { stop(); done <- voiceTurnDone{id: id} }()
			s.runVoiceTurn(ownCtx, request, settings, text, turn, emit)
		}()
	}
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	lastAudio := time.Now()
	audioCredit := 32000.0
	for {
		select {
		case packet := <-input:
			if packet.control == nil {
				raw := packet.audio

				if len(raw) == 0 || len(raw) > 3200 || len(raw)%2 != 0 {
					_ = emit("error", 0, map[string]string{"message": "音频须为 16 kHz 单声道 PCM16，每包不超过 100 ms。"})
					return nil
				}
				now := time.Now()
				audioCredit = min(32000, audioCredit+now.Sub(lastAudio).Seconds()*16000)
				lastAudio = now
				audioCredit -= float64(len(raw) / 2)
				if audioCredit < 0 {
					_ = emit("error", 0, map[string]string{"message": "音频发送速度超过实时上限。"})
					return nil
				}
				if !muted && asr != nil {
					if !heardSpeech {
						if voicePCMLoud(raw, settings.Voice.Threshold) {
							initialLoudSamples += len(raw) / 2
						} else {
							initialLoudSamples = 0
						}
						if initialLoudSamples >= 16000*max(100, min(settings.Voice.MinimumMS, 500))/1000 {
							heardSpeech = true
							openingTimer.Stop()
						}
					}
					if err = asr.Send(ctx, raw); err != nil {
						recognition.finish(err, nil)
						session.finish(err, nil)
						_ = emit("error", 0, map[string]string{"message": "上传实时音频失败，请重新拨打。"})
						return nil
					}
				}
				continue
			}
			control := *packet.control

			switch control.Type {
			case "session.stop":
				return nil
			case "session.portrait":
				view = avatarView(control.View)
				_ = emit("session.portrait.updated", 0, map[string]string{"view": view})
			case "session.context":
				next := control.ClientContext
				if device == nil || next == nil || next.DeviceID != device.DeviceID || next.Platform != device.Platform || next.validate() != nil {
					_ = emit("session.context.rejected", 0, map[string]string{"message": "本机权限状态更新失败，请重新拨打。"})
					continue
				}
				device = next
				_ = emit("session.context.updated", 0, nil)
			case "input.mute":
				muted = control.Muted
				order = nil
				known = map[string]bool{}
				finals = map[string]string{}
				seen = map[string]bool{}
				ignored = map[string]bool{}
				pending = nil
				if muted {
					closeASR()
				} else {
					if err = openASR(); err != nil {
						_ = emit("error", 0, map[string]string{"message": providerMessage(err)})
						return nil
					}
					_ = emit("input.ready", 0, nil)
				}
			case "response.interrupt":
				interrupt()
			case "audio.ack":
				if active != nil && control.TurnID == active.id {
					active.window.ack(control.Bytes)
				}
			case "ping":
				_ = emit("pong", 0, nil)
			default:
				_ = emit("error", 0, map[string]string{"message": "未知语音控制事件。"})
				return nil
			}
		// 等待期内未听到用户且当前没有回复时，才触发主动开场。
		case <-openingTimer.C:
			if !heardSpeech && active == nil {
				start("")
			}
		// 丢弃旧识别会话和静音期间的结果，避免过时语句开启新一轮回答。
		case packet := <-packets:
			if packet.epoch != asrEpoch || muted {
				continue
			}
			if packet.err != nil {
				recognition.finish(packet.err, nil)
				session.finish(packet.err, nil)
				_ = emit("error", 0, map[string]string{"message": "实时识别连接中断，请重新拨打。"})
				return nil
			}
			event := packet.event
			if event.Type == "speech" || (event.Type == "partial" || event.Type == "final") && strings.TrimSpace(event.Text) != "" {
				heardSpeech = true
				openingTimer.Stop()
			}
			if event.ItemID == "" {
				continue
			}
			if seen[event.ItemID] {
				continue
			}
			if !known[event.ItemID] && !seen[event.ItemID] {
				if len(seen)+len(known) > 4096 {
					_ = emit("error", 0, map[string]string{"message": "本次通话已达语句上限，请重新拨打。"})
					return nil
				}
				known[event.ItemID] = true
				order = append(order, event.ItemID)
			}
			if active != nil && active.id == generation.Load() && (!*settings.Voice.BargeIn || settings.Voice.BargeInMode == "manual") {
				ignored[event.ItemID] = true
			}
			if event.Type == "speech" {
				if active != nil && active.id == generation.Load() {
					if !*settings.Voice.BargeIn || settings.Voice.BargeInMode == "manual" {
						ignored[event.ItemID] = true
					}
				}
				_ = emit("input.speech", 0, map[string]string{"item_id": event.ItemID})
			}
			if event.Type == "partial" && !ignored[event.ItemID] {
				if active != nil && *settings.Voice.BargeIn && settings.Voice.BargeInMode != "manual" && confirmedVoiceText(event.Text) {
					interrupt()
				}
				if !validLength(event.Text, 0, 12000) {
					return nil
				}
				_ = emit("asr.partial", 0, map[string]string{"item_id": event.ItemID, "text": event.Text})
			}
			if event.Type == "final" && !seen[event.ItemID] {
				if !validLength(event.Text, 0, 12000) {
					return nil
				}
				finals[event.ItemID] = strings.TrimSpace(event.Text)
			}
			// 最终文本可能乱序到达。按语句首次出现的顺序取出，排在前面的识别未结束时先等待。
			for len(order) > 0 {
				item := order[0]
				text, ready := finals[item]
				if !ready {
					break
				}
				order = order[1:]
				delete(finals, item)
				delete(known, item)
				seen[item] = true
				if ignored[item] || text == "" || (active != nil && active.id == generation.Load() && !confirmedVoiceText(text)) {
					delete(ignored, item)
					continue
				}
				_ = emit("asr.final", 0, map[string]string{"item_id": item, "text": text})
				if active == nil {
					start(text)
				} else {
					if *settings.Voice.BargeIn && settings.Voice.BargeInMode != "manual" {
						interrupt()
					}
					if len(pending) >= 2 {
						_ = emit("warning", 0, map[string]string{"message": "语音处理暂时跟不上，请稍后再说。"})
					} else {
						pending = append(pending, text)
					}
				}
			}
		case result := <-done:
			if active != nil && active.id == result.id {
				active = nil
				if len(pending) > 0 && !muted {
					text := strings.Join(pending, "，")
					pending = nil
					start(text)
				}
			}
		case <-ticker.C:
			pingCtx, finish := context.WithTimeout(ctx, 5*time.Second)
			if !s.voiceCredentialValid(pingCtx, ticket) {
				finish()
				_ = emit("error", 0, map[string]string{"message": "设备登录已失效，请重新登录。"})
				return nil
			}
			e := conn.Ping(pingCtx)
			finish()
			if e != nil {
				return nil
			}
		case <-readErrors:
			return nil
		case <-ctx.Done():
			_ = conn.Close(websocket.StatusNormalClosure, "通话已结束")
			return nil
		}
	}
}

// 执行一次语音轮次，复用聊天中的记忆与工具流程，并把逐步生成的文字交给流式语音合成。
func (s *Server) runVoiceTurn(ctx context.Context, r *http.Request, settings Settings, text string, turn *voiceTurn, emit func(string, int64, any) error) {
	started := time.Now()
	ctx, voiceStep := beginAgentSpan(ctx, "voice_turn")
	r = r.WithContext(context.WithValue(r.Context(), agentTraceKey{}, activeAgentSpan(ctx)))
	var firstText, firstAudio atomic.Int64
	_ = emit("response.start", turn.id, nil)
	texts := make(chan string, 64)
	ttsDone := make(chan error, 1)
	var audible atomic.Bool
	audible.Store(true)
	go func() {
		synthCtx, synth := beginAgentSpan(ctx, "stream_tts")
		stream, err := s.streamProvider().OpenTTS(synthCtx, settings.Profile("realtime_tts"))
		if err == nil {
			err = stream.Run(synthCtx, texts, func(pcm []byte) error {
				if err := turn.window.wait(ctx, len(pcm)); err != nil {
					return err
				}
				firstAudio.CompareAndSwap(0, max(1, time.Since(started).Milliseconds()))
				return emit("audio.delta", turn.id, map[string]any{"audio": base64.StdEncoding.EncodeToString(pcm), "sample_rate": 24000})
			})
		}
		audible.Store(false)
		synth.finish(err, nil)
		ttsDone <- err
	}()
	buffer := ""
	characters := 0
	assistantID := ""
	// 将缓存的文字按可朗读片段入队，结束时还要冲刷没有句末标点的内容。
	enqueue := func(finish bool) {
		for buffer != "" {
			runes := []rune(buffer)
			cut := 0
			for i, ch := range runes {
				if strings.ContainsRune("。！？!?；;，,\n", ch) {
					cut = i + 1
					break
				}
			}
			if cut == 0 && len(runes) >= 40 {
				cut = 40
			}
			if cut == 0 && finish {
				cut = len(runes)
			}
			if cut == 0 {
				return
			}
			piece := strings.TrimSpace(string(runes[:cut]))
			buffer = string(runes[cut:])
			if piece == "" || !audible.Load() {
				continue
			}
			characters += utf8.RuneCountInString(piece)
			if characters > settings.Voice.MaxPlaybackCharacters {
				continue
			}
			select {
			case texts <- piece:
			default:
				audible.Store(false)
				_ = emit("warning", turn.id, map[string]string{"message": "播报队列已满，本轮余下内容请查看文字。"})
			}
		}
	}
	err := s.chatTurn(nil, r, chatTurnInput{Content: text, opening: text == ""}, func(kind string, data any) error {
		if kind == "start" {
			if values, ok := data.(map[string]any); ok {
				if message, ok := values["assistant"].(Message); ok {
					assistantID = message.ID
				}
			}
		}
		if e := emit("chat.event", turn.id, map[string]any{"event": kind, "data": data}); e != nil {
			return e
		}
		if kind == "delta" {
			firstText.CompareAndSwap(0, max(1, time.Since(started).Milliseconds()))
			if value, ok := data.(map[string]string); ok {
				buffer += value["text"]
				enqueue(false)
			}
		}
		return nil
	})
	enqueue(true)
	close(texts)
	ttsErr := <-ttsDone
	if err != nil && ctx.Err() == nil {
		_ = emit("warning", turn.id, map[string]string{"message": providerMessage(err)})
	}
	if ttsErr != nil && ctx.Err() == nil {
		_ = emit("warning", turn.id, map[string]string{"message": providerMessage(ttsErr)})
	}
	if ctx.Err() == nil {
		_ = emit("audio.done", turn.id, nil)
		waitCtx, finish := context.WithTimeout(ctx, 5*time.Second)
		_ = turn.window.drained(waitCtx)
		finish()
	}
	if ctx.Err() != nil && assistantID != "" {
		cleanup, finish := context.WithTimeout(context.Background(), 5*time.Second)
		_, _ = s.Store.db.ExecContext(cleanup, "UPDATE messages SET status='interrupted' WHERE id=$1 AND status='completed'", assistantID)
		finish()
	}
	sent, acked := turn.window.progress()
	state := "completed"
	if ctx.Err() != nil {
		state = "interrupted"
	} else if ttsErr != nil || sent == 0 {
		state = "failed"
	} else if acked < sent {
		state = "unconfirmed"
	}
	playback := VoicePlayback{MessageID: assistantID, SentBytes: sent, AcknowledgedBytes: acked, State: state, ElapsedMS: time.Since(started).Milliseconds(), FirstTextMS: firstText.Load(), FirstAudioMS: firstAudio.Load()}
	s.Store.saveVoicePlayback(ctx, playback)
	result := "ok"
	if ctx.Err() != nil {
		result = agentState(ctx.Err())
	} else if err != nil || state == "failed" {
		result = "failed"
	}
	voiceStep.end(result, spanFields{"number": turn.id, "first_text_ms": firstText.Load(), "first_audio_ms": firstAudio.Load(), "bytes": sent, "acked": acked, "result": state})
	_ = emit("response.playback", turn.id, playback)
	_ = emit("response.done", turn.id, nil)
}

// 检测到声音只用于抑制主动开场，真正的语句边界由识别服务决定。
// Initial voice activity only suppresses the unsolicited opening. ASR still owns turn boundaries.
func voicePCMLoud(raw []byte, threshold float64) bool {
	if len(raw) < 2 || len(raw)%2 != 0 {
		return false
	}
	var sum float64
	for i := 0; i < len(raw); i += 2 {
		v := float64(int16(binary.LittleEndian.Uint16(raw[i:i+2]))) / 32768
		sum += v * v
	}
	return sum/float64(len(raw)/2) >= threshold*threshold
}

// 单纯的起音信号容易由噪声触发，取消正在播放的回复还需检查有效的识别文字。
// A sound-onset packet alone is insufficient to cancel an audible reply.
func confirmedVoiceText(text string) bool {
	text = strings.TrimSpace(text)
	if containsString([]string{"停", "停下", "停止", "等一下", "stop"}, strings.ToLower(text)) {
		return true
	}
	n := 0
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			n++
		}
	}
	return n >= 2
}
