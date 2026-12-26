package companion

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestStreamingVolcASRAndTTSWireProtocol(t *testing.T) {
	t.Setenv("PARTNER_MODEL_STREAM_TEST", "fixture")
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != "fixture" || r.Header.Get("Authorization") != "" {
			t.Error("speech authentication headers")
		}
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		if strings.Contains(r.URL.Path, "speech-to-text") {
			var init map[string]any
			if wsRead(ctx, conn, &init) != nil {
				return
			}
			if init["type"] != "session.create" {
				t.Error(init)
			}
			_ = wsWrite(ctx, conn, map[string]string{"type": "session.created"})
			var audio struct{ Type, Audio string }
			if wsRead(ctx, conn, &audio) != nil {
				return
			}
			pcm, e := base64.StdEncoding.DecodeString(audio.Audio)
			if e != nil || len(pcm) != 1280 || audio.Type != "input_audio_buffer.append" {
				t.Error("PCM upload")
			}
			_ = wsWrite(ctx, conn, map[string]string{"type": "conversation.item.done", "item_id": "one"})
			_ = wsWrite(ctx, conn, map[string]string{"type": "conversation.item.input_audio_transcription.partial", "item_id": "one", "partial_transcript": "以后用"})
			_ = wsWrite(ctx, conn, map[string]string{"type": "conversation.item.input_audio_transcription.completed", "item_id": "one", "transcript": "以后用 fish"})
			_, _, _ = conn.Read(ctx)
		} else {
			var init struct {
				Event  string
				Output map[string]any `json:"output_format"`
			}
			if wsRead(ctx, conn, &init) != nil {
				return
			}
			if init.Event != "init" || init.Output["format"] != "pcm" || init.Output["sample_rate"] != float64(24000) {
				t.Error("PCM streaming parameters")
			}
			_ = wsWrite(ctx, conn, map[string]string{"event": "ready"})
			for {
				var event struct{ Event, Content string }
				if wsRead(ctx, conn, &event) != nil {
					return
				}
				switch event.Event {
				case "text":
					if event.Content == "" {
						t.Error("empty text")
					}
				case "flush":
					_ = wsWrite(ctx, conn, map[string]string{"event": "audio", "audio": base64.StdEncoding.EncodeToString([]byte{1, 2, 3})})
					_ = wsWrite(ctx, conn, map[string]string{"event": "audio", "audio": base64.StdEncoding.EncodeToString([]byte{4})})
					_ = wsWrite(ctx, conn, map[string]any{"event": "final", "is_final": true, "reason": "TTS_STREAM_FINAL_REASON_FLUSHED"})
				case "close":
					_ = wsWrite(ctx, conn, map[string]any{"event": "final", "is_final": true, "reason": "TTS_STREAM_FINAL_REASON_CLOSED"})
					return
				}
			}
		}
	}))
	defer remote.Close()
	provider := NewCompatibleProvider()
	profile := Profile{Adapter: "volcengine_asr_stream", Capabilities: []string{"stt_stream"}, BaseURL: remote.URL, Model: "seed-asr-realtime-2.0", APIKeyEnv: "PARTNER_MODEL_STREAM_TEST"}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	asr, err := provider.OpenASR(ctx, profile, DefaultVoiceSettings())
	if err != nil {
		t.Fatal(err)
	}
	if err = asr.Send(ctx, make([]byte, 1280)); err != nil {
		t.Fatal(err)
	}
	event, err := asr.Read(ctx)
	if err != nil || event.Type != "partial" || event.Text != "以后用" {
		t.Fatal(event, err)
	}
	event, err = asr.Read(ctx)
	if err != nil || event.Type != "final" || event.Text != "以后用 fish" {
		t.Fatal(event, err)
	}
	asr.Close()
	profile.Adapter = "volcengine_tts_stream"
	profile.Capabilities = []string{"tts_stream"}
	profile.Model = "doubao-seed-tts-3.0"
	profile.Voice = "fixture_voice"
	stream, err := provider.OpenTTS(ctx, profile)
	if err != nil {
		t.Fatal(err)
	}
	texts := make(chan string, 2)
	texts <- "你好。"
	texts <- "再见。"
	close(texts)
	var pcm []byte
	if err = stream.Run(ctx, texts, func(data []byte) error { pcm = append(pcm, data...); return nil }); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(pcm, []byte{1, 2, 3, 4, 1, 2, 3, 4}) {
		t.Fatal("fragment boundaries changed PCM", pcm)
	}
}

type fixtureASR struct {
	events chan ASREvent
	sent   chan []byte
}

func (a *fixtureASR) Send(ctx context.Context, pcm []byte) error {
	select {
	case a.sent <- pcm:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func (a *fixtureASR) Read(ctx context.Context) (ASREvent, error) {
	select {
	case e := <-a.events:
		return e, nil
	case <-ctx.Done():
		return ASREvent{}, ctx.Err()
	}
}
func (a *fixtureASR) Close() {}

type fixtureSpeech struct{}

func (fixtureSpeech) Run(ctx context.Context, texts <-chan string, emit func([]byte) error) error {
	for {
		select {
		case _, ok := <-texts:
			if !ok {
				return nil
			}
			if err := emit(make([]byte, 1920)); err != nil {
				return err
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

type fixtureVoiceProvider struct{ opened chan *fixtureASR }

func (p *fixtureVoiceProvider) OpenASR(ctx context.Context, _ Profile, _ VoiceSettings) (ASRStream, error) {
	a := &fixtureASR{events: make(chan ASREvent, 16), sent: make(chan []byte, 16)}
	p.opened <- a
	return a, nil
}
func (p *fixtureVoiceProvider) OpenTTS(context.Context, Profile) (SpeechStream, error) {
	return fixtureSpeech{}, nil
}

func voiceTestApp(t *testing.T, chat ChatProvider) (*Server, *httptest.Server) {
	t.Helper()
	t.Setenv("PARTNER_MODEL_VOLCENGINE_SPEECH_KEY", "fixture")
	store := testStore(t)
	settings := DefaultSettings()
	settings.Profiles[0].BaseURL = "http://model.fixture"
	settings.Profiles[0].Model = "fixture"
	catalog, err := VolcengineStreamingCatalog(catalogFromSettings(settings))
	if err != nil {
		t.Fatal(err)
	}
	settings = catalog.apply(settings)
	// This fixture's chat stub models speech only. Persist its tool policy
	// explicitly instead of inheriting the first-deployment defaults.
	if err = store.SaveSettings(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
	if err = store.BootstrapCatalog(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
	app := NewServer(store, chat, Config{AccessToken: "owner-fixture"})
	app.VoiceProvider = &fixtureVoiceProvider{opened: make(chan *fixtureASR, 8)}
	remote := httptest.NewServer(app)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = app.Shutdown(ctx)
		remote.Close()
	})
	return app, remote
}
func voiceJSON(t *testing.T, remote *httptest.Server, path, credential string, value any) map[string]any {
	t.Helper()
	raw, _ := json.Marshal(value)
	request, _ := http.NewRequest(http.MethodPost, remote.URL+path, bytes.NewReader(raw))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+credential)
	response, err := remote.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		data, _ := io.ReadAll(response.Body)
		t.Fatalf("%s: %d %s", path, response.StatusCode, data)
	}
	var out map[string]any
	if json.NewDecoder(response.Body).Decode(&out) != nil {
		t.Fatal("invalid JSON")
	}
	return out
}

type testVoiceEvent struct {
	Type   string          `json:"type"`
	TurnID int64           `json:"turn_id"`
	Data   json.RawMessage `json:"data"`
}

func readVoice(t *testing.T, ctx context.Context, c *websocket.Conn, kind string) testVoiceEvent {
	t.Helper()
	for {
		var event testVoiceEvent
		if err := wsRead(ctx, c, &event); err != nil {
			t.Fatal(kind, err)
		}
		if event.Type == "error" {
			t.Fatal(string(event.Data))
		}
		if event.Type == "audio.delta" {
			var audio struct{ Audio string }
			_ = json.Unmarshal(event.Data, &audio)
			pcm, _ := base64.StdEncoding.DecodeString(audio.Audio)
			_ = wsWrite(ctx, c, map[string]any{"type": "audio.ack", "turn_id": event.TurnID, "bytes": len(pcm)})
		}
		if event.Type == kind {
			return event
		}
	}
}

// 组合重复最终识别结果、插话与记忆调用，检查同一句发言只形成一个有效轮次。
func TestRealtimeVoiceFinalDedupBargeInAndSharedChatMemory(t *testing.T) {
	var calls atomic.Int32
	chat := providerFunc(func(ctx context.Context, _ Profile, _ []ModelMessage, emit func(string) error) error {
		n := calls.Add(1)
		if err := emit("你好。"); err != nil {
			return err
		}
		if n == 1 {
			<-ctx.Done()
			return ctx.Err()
		}
		return nil
	})
	app, remote := voiceTestApp(t, chat)
	conversation := voiceJSON(t, remote, "/api/conversations", "owner-fixture", map[string]string{"kind": "call"})["id"].(string)
	ticket := voiceJSON(t, remote, "/api/voice/sessions", "owner-fixture", map[string]string{"conversation_id": conversation})["ticket"].(string)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, strings.Replace(remote.URL, "http:", "ws:", 1)+"/api/voice/realtime?ticket="+ticket, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	readVoice(t, ctx, conn, "session.ready")
	asr := <-(app.VoiceProvider.(*fixtureVoiceProvider)).opened
	asr.events <- ASREvent{Type: "speech", ItemID: "one"}
	asr.events <- ASREvent{Type: "partial", ItemID: "one", Text: "以后"}
	readVoice(t, ctx, conn, "asr.partial")
	messages, _ := app.Store.Messages(ctx, conversation)
	if len(messages) != 0 || calls.Load() != 0 {
		t.Fatal("partial triggered chat or persistence")
	}
	asr.events <- ASREvent{Type: "final", ItemID: "one", Text: "以后给我 fish 命令。"}
	readVoice(t, ctx, conn, "audio.delta")
	asr.events <- ASREvent{Type: "final", ItemID: "one", Text: "以后给我 fish 命令。"}
	asr.events <- ASREvent{Type: "partial", ItemID: "two", Text: "嗯"}
	readVoice(t, ctx, conn, "asr.partial")
	messages, _ = app.Store.Messages(ctx, conversation)
	if len(messages) != 2 || calls.Load() != 1 {
		t.Fatal("duplicate final created another turn")
	}
	asr.events <- ASREvent{Type: "speech", ItemID: "two"}
	readVoice(t, ctx, conn, "input.speech")
	asr.events <- ASREvent{Type: "partial", ItemID: "two", Text: "等一下"}
	readVoice(t, ctx, conn, "response.interrupted")
	asr.events <- ASREvent{Type: "final", ItemID: "two", Text: "等一下，先告诉我时间。"}
	readVoice(t, ctx, conn, "response.done")
	messages, _ = app.Store.Messages(ctx, conversation)
	if len(messages) != 4 || messages[1].Status != "interrupted" || messages[3].Status != "completed" {
		t.Fatal("voice chat persistence", messages)
	}
	var jobs int
	if err = app.Store.db.QueryRow("SELECT count(*) FROM jobs WHERE kind='intent'").Scan(&jobs); err != nil || jobs != 2 {
		t.Fatal("memory intent must run once per final", jobs, err)
	}
	_ = wsWrite(ctx, conn, map[string]any{"type": "input.mute", "muted": true})
	_ = wsWrite(ctx, conn, map[string]string{"type": "ping"})
	readVoice(t, ctx, conn, "pong")
	asr.events <- ASREvent{Type: "final", ItemID: "late", Text: "静音前迟到的识别不得提交"}
	_ = wsWrite(ctx, conn, map[string]any{"type": "input.mute", "muted": false})
	readVoice(t, ctx, conn, "input.ready")
	fresh := <-(app.VoiceProvider.(*fixtureVoiceProvider)).opened
	fresh.events <- ASREvent{Type: "speech", ItemID: "one"}
	fresh.events <- ASREvent{Type: "final", ItemID: "one", Text: "新连接可以复用项目编号"}
	readVoice(t, ctx, conn, "response.done")
	messages, _ = app.Store.Messages(ctx, conversation)
	var voiceTraces, voiceTurns, interrupted, streams int
	if e := app.Store.db.QueryRow(`SELECT count(distinct t.id),count(*) filter(where s.kind='voice_turn'),count(*) filter(where s.kind='voice_turn' and s.state='cancelled'),count(*) filter(where s.kind='stream_tts') FROM agent_traces t LEFT JOIN agent_spans s ON s.trace_id=t.id WHERE t.conversation_id=$1 AND t.kind='voice'`, conversation).Scan(&voiceTraces, &voiceTurns, &interrupted, &streams); e != nil || voiceTraces != 1 || voiceTurns != 3 || interrupted != 1 || streams != 3 {
		t.Fatal("voice tracing", e, voiceTraces, voiceTurns, interrupted, streams)
	}
	if len(messages) != 6 || messages[4].Content != "新连接可以复用项目编号" {
		t.Fatal("mute leaked old text or rejected fresh item ID")
	}
	_ = wsWrite(ctx, conn, map[string]string{"type": "session.stop"})
}

// 验证一次性票据、来源限制与原登录会话撤销，防止签发后的票据绕过后续身份检查。
func TestVoiceTicketOneUseOriginAndRevokedSession(t *testing.T) {
	app, remote := voiceTestApp(t, providerFunc(func(context.Context, Profile, []ModelMessage, func(string) error) error { return nil }))
	conversation := voiceJSON(t, remote, "/api/conversations", "owner-fixture", map[string]string{"kind": "call"})["id"].(string)
	device := voiceJSON(t, remote, "/api/auth/session", "owner-fixture", map[string]string{"mode": "device"})["token"].(string)
	ticket := voiceJSON(t, remote, "/api/voice/sessions", device, map[string]string{"conversation_id": conversation})["ticket"].(string)
	request, _ := http.NewRequest(http.MethodDelete, remote.URL+"/api/auth/session", nil)
	request.Header.Set("Authorization", "Bearer "+device)
	response, err := remote.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	address := strings.Replace(remote.URL, "http:", "ws:", 1) + "/api/voice/realtime?ticket=" + ticket
	_, response, err = websocket.Dial(ctx, address, nil)
	if err == nil || response == nil || response.StatusCode != 401 {
		t.Fatal("revoked device session could upgrade")
	}
	ticket = voiceJSON(t, remote, "/api/voice/sessions", "owner-fixture", map[string]string{"conversation_id": conversation})["ticket"].(string)
	address = strings.Replace(remote.URL, "http:", "ws:", 1) + "/api/voice/realtime?ticket=" + ticket
	_, response, err = websocket.Dial(ctx, address, &websocket.DialOptions{HTTPHeader: http.Header{"Origin": []string{"https://untrusted.example"}}})
	if err == nil || response == nil || response.StatusCode != 403 {
		t.Fatal("untrusted origin could upgrade")
	}
	app.mu.Lock()
	stored := app.voiceTickets[digest([]byte(ticket))]
	stored.Expires = time.Now().Add(-time.Second)
	app.voiceTickets[digest([]byte(ticket))] = stored
	app.mu.Unlock()
	_, response, err = websocket.Dial(ctx, address, nil)
	if err == nil || response == nil || response.StatusCode != 401 {
		t.Fatal("expired ticket could upgrade")
	}
	_, response, err = websocket.Dial(ctx, address, nil)
	if err == nil || response == nil || response.StatusCode != 401 {
		t.Fatal("consumed ticket could be reused")
	}
}

// 模拟慢速播放器，未收到音频消费确认前发送窗口应保持受限。
func TestPCMWindowRequiresConsumptionAcknowledgements(t *testing.T) {
	window := newPCMWindow()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if window.wait(ctx, 48000) != nil {
		t.Fatal("initial credit")
	}
	window.ack(50000)
	if err := window.wait(ctx, 2); err == nil {
		t.Fatal("played acknowledgement bypassed buffer limit")
	}
	window.ack(1920)
	if window.wait(context.Background(), 1920) != nil {
		t.Fatal("valid consumption did not replenish credit")
	}
}

// 手动打断或关闭自动打断时，晚到的最终识别结果也不能中止当前播报。
func TestRealtimeManualOrDisabledInterruptionIgnoresFinalWithoutSpeechOnset(t *testing.T) {
	for _, mode := range []string{"manual", "disabled"} {
		t.Run(mode, func(t *testing.T) {
			var calls atomic.Int32
			app, remote := voiceTestApp(t, providerFunc(func(ctx context.Context, p Profile, m []ModelMessage, emit func(string) error) error {
				n := calls.Add(1)
				if e := emit("先听我说。"); e != nil {
					return e
				}
				if n == 1 {
					<-ctx.Done()
					return ctx.Err()
				}
				return nil
			}))
			settings, e := app.currentSettings(context.Background())
			if e != nil {
				t.Fatal(e)
			}
			enabled := mode != "disabled"
			settings.Voice.BargeIn = &enabled
			if mode == "manual" {
				settings.Voice.BargeInMode = "manual"
			}
			if e = app.Store.SaveSettings(context.Background(), settings); e != nil {
				t.Fatal(e)
			}
			conversation := voiceJSON(t, remote, "/api/conversations", "owner-fixture", map[string]string{"kind": "call"})["id"].(string)
			ticket := voiceJSON(t, remote, "/api/voice/sessions", "owner-fixture", map[string]string{"conversation_id": conversation})["ticket"].(string)
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			conn, _, e := websocket.Dial(ctx, strings.Replace(remote.URL, "http:", "ws:", 1)+"/api/voice/realtime?ticket="+ticket, nil)
			if e != nil {
				t.Fatal(e)
			}
			defer conn.CloseNow()
			readVoice(t, ctx, conn, "session.ready")
			asr := <-(app.VoiceProvider.(*fixtureVoiceProvider)).opened
			asr.events <- ASREvent{Type: "final", ItemID: "first", Text: "先讲一段话"}
			readVoice(t, ctx, conn, "audio.delta")
			// Some providers only send final text. Manual mode must ignore it while replying.
			asr.events <- ASREvent{Type: "final", ItemID: "noise", Text: "背景电视的讲话"}
			asr.events <- ASREvent{Type: "speech", ItemID: "barrier"}
			readVoice(t, ctx, conn, "input.speech")
			asr.events <- ASREvent{Type: "final", ItemID: "barrier", Text: ""}
			if calls.Load() != 1 {
				t.Fatal("background final interrupted or queued a reply")
			}
			if e = wsWrite(ctx, conn, map[string]string{"type": "response.interrupt"}); e != nil {
				t.Fatal(e)
			}
			readVoice(t, ctx, conn, "response.interrupted")
			asr.events <- ASREvent{Type: "final", ItemID: "after-button", Text: "手动打断后继续"}
			readVoice(t, ctx, conn, "response.done")
			if calls.Load() != 2 {
				t.Fatal("manual interruption did not allow next turn", calls.Load())
			}
		})
	}
}

// 覆盖鸿蒙原生连接省略端口的兼容情况，同时保留对原生票据的要求。
func TestHarmonyVoicePortlessOriginAndNativeTicket(t *testing.T) {
	_, remote := voiceTestApp(t, providerFunc(func(context.Context, Profile, []ModelMessage, func(string) error) error { return nil }))
	conversation := voiceJSON(t, remote, "/api/conversations", "owner-fixture", map[string]string{"kind": "call"})["id"].(string)
	device := voiceJSON(t, remote, "/api/auth/session", "owner-fixture", map[string]string{"mode": "device"})["token"].(string)
	ticket := voiceJSON(t, remote, "/api/voice/sessions", device, map[string]any{"conversation_id": conversation, "client_context": ClientContext{Platform: "harmonyos", DeviceID: "hm-test"}})
	if ticket["native_ticket_header"] != true {
		t.Fatal("missing native ticket mode")
	}
	key := ticket["ticket"].(string)
	addr := strings.Replace(remote.URL, "http:", "ws:", 1) + "/api/voice/realtime"
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	for _, tc := range []struct{ origin, token, query string }{
		{"http://127.0.0.1", "", "?ticket=" + key},
		{"http://elsewhere.invalid", key, ""},
		{"http://127.0.0.1:1", key, ""},
		{"http://127.0.0.1", "invalid", ""},
	} {
		headers := http.Header{}
		headers.Set("Origin", tc.origin)
		if tc.token != "" {
			headers.Set(nativeVoiceHeader, tc.token)
		}
		_, resp, err := websocket.Dial(ctx, addr+tc.query, &websocket.DialOptions{HTTPHeader: headers})
		if err == nil || resp == nil || resp.StatusCode != 403 {
			t.Fatal("did not reject mismatched or unbound origin", tc.origin)
		}
	}
	options := &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {"http://127.0.0.1"}, nativeVoiceHeader: {key}}}
	conn, _, err := websocket.Dial(ctx, addr, options)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	readVoice(t, ctx, conn, "session.ready")
	if _, _, err := websocket.Dial(ctx, addr, options); err == nil {
		t.Fatal("ticket was reused")
	}
}

func TestVoiceLiveContextRefresh(t *testing.T) {
	for _, platform := range []string{"android", "harmonyos"} {
		t.Run(platform, func(t *testing.T) {
			plans := make(chan ClientContext, 8)
			replies := make(chan string, 8)
			chat := providerFunc(func(ctx context.Context, p Profile, m []ModelMessage, emit func(string) error) error {
				if len(m) > 1 && strings.HasPrefix(m[0].Content, toolPlannerPrompt) {
					var in struct {
						Client ClientContext `json:"client_device"`
					}
					if err := json.Unmarshal([]byte(m[1].Content), &in); err != nil {
						return err
					}
					plans <- in.Client
					if in.Client.Permissions["calendar"].State != "granted" {
						return emit(`{"calls":[{"name":"device.request_permission","arguments":{"permission":"calendar","reason":"需要本机日历"}}]}`)
					}
					return emit(`{"calls":[]}`)
				}
				if p.purpose == "reply_planning" {
					return emit(`{"calls":[]}`)
				}
				if p.purpose == "capability_audit" {
					return emit(`{"capabilities":[]}`)
				}
				if len(m) > 0 && strings.Contains(m[0].Content, "client_device=") {
					replies <- m[0].Content
				}
				return emit("好的。")
			})
			app, remote := voiceTestApp(t, chat)
			device := permissionFixture()
			device.Platform = platform
			conversation := voiceJSON(t, remote, "/api/conversations", "owner-fixture", map[string]string{"kind": "call"})["id"].(string)
			ticket := voiceJSON(t, remote, "/api/voice/sessions", "owner-fixture", map[string]any{"conversation_id": conversation, "client_context": device})["ticket"].(string)
			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
			defer cancel()
			c, _, err := websocket.Dial(ctx, strings.Replace(remote.URL, "http:", "ws:", 1)+"/api/voice/realtime?ticket="+ticket, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer c.CloseNow()
			ready := readVoice(t, ctx, c, "session.ready")
			if !bytes.Contains(ready.Data, []byte(`"context_update":true`)) {
				t.Fatal("context negotiation missing")
			}
			asr := <-(app.VoiceProvider.(*fixtureVoiceProvider)).opened
			say := func(id, state, calendar string) {
				t.Helper()
				asr.events <- ASREvent{Type: "final", ItemID: id, Text: "请查看我本机今天的日程"}
				readVoice(t, ctx, c, "response.done")
				select {
				case got := <-plans:
					if got.Platform != platform || got.DeviceID != device.DeviceID || got.CalendarDeviceID != calendar || got.Permissions["calendar"].State != state {
						t.Fatalf("planner got %+v", got)
					}
					select {
					case prompt := <-replies:
						if !strings.Contains(prompt, "client_device="+string(mustJSON(got))) {
							t.Fatal("stale device in reply")
						}
					default:
						t.Fatal("reply missed device context")
					}
				default:
					t.Fatal("no tool planning")
				}
			}
			update := func(v *ClientContext, want string) {
				t.Helper()
				if e := wsWrite(ctx, c, map[string]any{"type": "session.context", "client_context": v}); e != nil {
					t.Fatal(e)
				}
				readVoice(t, ctx, c, "session.context."+want)
			}
			say("a", "denied", "")
			device.Permissions["calendar"] = ClientPermission{State: "granted", Kind: "runtime"}
			device.CalendarDeviceID = "local-calendar"
			update(device, "updated")
			other := *device
			other.DeviceID = "other-phone"
			other.CalendarDeviceID = "wrong-calendar"
			update(&other, "rejected")
			other.DeviceID = device.DeviceID
			other.Platform = map[string]string{"android": "harmonyos", "harmonyos": "android"}[platform]
			update(&other, "rejected")
			other.Platform = platform
			other.Permissions = map[string]ClientPermission{"unknown": {State: "granted", Kind: "runtime"}}
			update(&other, "rejected")
			update(nil, "rejected")
			say("b", "granted", "local-calendar")
			runs, e := app.Store.ToolRuns(ctx, conversation)
			if e != nil || len(runs) != 1 || runs[0].Name != "device.request_permission" {
				t.Fatal("duplicate permission request", runs, e)
			}
			device.Permissions["calendar"] = ClientPermission{State: "disabled", Kind: "runtime"}
			device.CalendarDeviceID = ""
			update(device, "updated")
			say("c", "disabled", "")
		})
	}
}
