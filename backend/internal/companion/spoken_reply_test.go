package companion

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestSpokenReplyPlanAndSynthesis(t *testing.T) {
	for _, tc := range []struct {
		name, request, mode, answer string
		rejects                     int32
		unconfigured                bool
	}{
		{"speech", "用困倦的声音跟我说晚安", "speech", "晚安，做个好梦。", 0, false},
		{"retry", "想听你语音问个好", "speech", "你好呀！", 1, false},
		{"verbatim", "原样念出这句话：我无法发送语音。", "verbatim", "我无法发送语音。", 0, false},
		{"blocked", "发语音和我打个招呼", "speech", "", 2, false},
		{"missing", "发语音和我打个招呼", "speech", "", 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var plans, replies, speech atomic.Int32
			remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/tts" {
					t.Errorf("unexpected call %s", r.URL.Path)
					w.WriteHeader(500)
					return
				}
				speech.Add(1)
				var body struct{ Text string }
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Text != tc.answer {
					t.Errorf("unexpected TTS input %q, %v", body.Text, err)
				}
				writeJSON(w, 200, map[string]any{"audio": map[string]string{"data": base64.StdEncoding.EncodeToString(pcmWAV(make([]byte, 16000))), "content_type": "audio/wav"}})
			}))
			defer remote.Close()
			store := testStore(t)
			settings := purposeFixtureSettings(remote.URL)
			settings.Tools.Enabled, settings.Memory.Enabled = false, false
			if tc.unconfigured {
				settings.Bindings["tts"] = ModelBinding{Mode: "off"}
			}
			if err := store.SaveSettings(context.Background(), settings); err != nil {
				t.Fatal(err)
			}
			provider := providerFunc(func(ctx context.Context, p Profile, m []ModelMessage, emit func(string) error) error {
				if p.purpose == "reply_planning" {
					plans.Add(1)
					if !strings.Contains(m[0].Content, "generate_audio") || !strings.Contains(m[1].Content, tc.request) {
						t.Error("missing semantic planning input")
					}
					return emit(string(mustJSON(ToolPlan{Reply: tc.mode})))
				}
				n := replies.Add(1)
				if !strings.Contains(m[0].Content, speechGuidance(tc.mode, false, n > 1)) {
					t.Errorf("missing speech context, attempt %d", n)
				}
				if n <= tc.rejects {
					if err := emit("抱歉，我是一个文字模型，没法"); err != nil {
						return err
					}
					return emit("直接给你发语音。<capability-check>[\"tts\"]</capability-check>")
				}
				return emit(tc.answer)
			})
			app := NewServer(store, provider, Config{})
			defer app.Shutdown(context.Background())
			host := httptest.NewServer(app)
			defer host.Close()
			client := testClient{t: t, url: host.URL}
			c := decoded[Conversation](t, client.request("POST", "/api/conversations", nil, 201))
			sse := string(client.request("POST", "/api/conversations/"+c.ID+"/messages", map[string]string{"content": tc.request}, 200))
			rows, err := store.Messages(context.Background(), c.ID)
			if err != nil || len(rows) != 2 || plans.Load() != 1 || strings.Contains(sse, "没法直接给你发语音") {
				t.Fatal(sse, err)
			}
			if tc.unconfigured {
				if !strings.Contains(sse, "capability_diagnosis") || !strings.Contains(sse, "文字转语音") || replies.Load() != 0 || speech.Load() != 0 {
					t.Fatal(sse)
				}
				return
			}
			if tc.rejects == 2 {
				if speech.Load() != 0 || replies.Load() != 2 || rows[1].Audio != nil || rows[1].Status != "failed" || rows[1].Content != "" {
					t.Fatal("unusable reply escaped", sse)
				}
				return
			}
			if speech.Load() != 1 || replies.Load() != tc.rejects+1 || rows[1].Audio == nil || !rows[1].Audio.TranscriptOnly || rows[1].Content != tc.answer || strings.Contains(sse, "event: delta") || strings.Contains(sse, "capability_diagnosis") {
				t.Fatal("audio/transcript mismatch", sse)
			}
		})
	}
}

func TestSpokenReplyChannelScoping(t *testing.T) {
	for _, text := range []string{"我无法发送语音。", "我只能用文字回复。", "抱歉，我暂时不能说语音。", "I can't send voice messages."} {
		if !deniesSpeechChannel(text, nil) {
			t.Error("missed", text)
		}
	}
	for _, text := range []string{"不行，我不能复制别人的音色。", "我无法生成真正的雷声录音。", "我无法发语音到你朋友的微信。", "我不能答应这件事。", "他说我不能发语音。", "我不能发语音给第三方。"} {
		if deniesSpeechChannel(text, nil) {
			t.Error("unexpected repair", text)
		}
	}
	if deniesSpeechChannel("我不能发语音。", []ModelMessage{{Role: "user", Content: "跟我念：我不能发语音。"}}) {
		t.Fatal("repaired a quote")
	}
	for _, mode := range []string{"speech", "verbatim"} {
		if estimatedTokens(speechGuidance(mode, true, false)) > 256 {
			t.Fatal("channel instruction exceeds reserve", mode)
		}
	}
	ctx := context.Background()
	original := []ModelMessage{{Role: "system", Content: "persona"}, {Role: "user", Content: "聊一聊"}}
	plain := &Server{Provider: providerFunc(func(_ context.Context, _ Profile, m []ModelMessage, emit func(string) error) error {
		if m[0].Content != "persona" {
			t.Error("speech instructions leaked into plain text")
		}
		return emit("我无法发送语音。")
	})}
	var got string
	if err := plain.streamReply(ctx, Profile{}, original, replyMediaPlan{Modalities: []string{"text"}}, false, func(d ProviderDelta) error { got += d.Text; return nil }); err != nil || got != "我无法发送语音。" {
		t.Fatal(got, err)
	}
}

func TestSpokenReplyLiveCall(t *testing.T) {
	var calls atomic.Int32
	chat := providerFunc(func(ctx context.Context, p Profile, m []ModelMessage, emit func(string) error) error {
		n := calls.Add(1)
		if !strings.Contains(m[0].Content, speechGuidance("", true, n > 1)) || !strings.Contains(m[0].Content, avatarGuidance) || !strings.Contains(m[0].Content, "shot_whole") || p.purpose == "reply_planning" {
			t.Errorf("wrong live prompt %d", n)
		}
		if n == 1 {
			return emit("[[act:shake,0,750]]我无法发语音。")
		}
		if err := emit("[[act:wi"); err != nil {
			return err
		}
		return emit("nk,120,600]][[act:shot_whole,0,3000]]喵呜。")
	})
	app, remote := voiceTestApp(t, chat)
	id := voiceJSON(t, remote, "/api/conversations", "owner-fixture", map[string]string{"kind": "call"})["id"].(string)
	ticket := voiceJSON(t, remote, "/api/voice/sessions", "owner-fixture", map[string]string{"conversation_id": id})["ticket"].(string)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, strings.Replace(remote.URL, "http:", "ws:", 1)+"/api/voice/realtime?ticket="+ticket, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	readVoice(t, ctx, conn, "session.ready")
	if err := wsWrite(ctx, conn, map[string]string{"type": "session.portrait", "view": "whole"}); err != nil {
		t.Fatal(err)
	}
	readVoice(t, ctx, conn, "session.portrait.updated")
	asr := <-(app.VoiceProvider.(*fixtureVoiceProvider)).opened
	asr.events <- ASREvent{Type: "final", ItemID: "sound", Text: "学一声猫叫"}
	seen := false
	for {
		e := readVoice(t, ctx, conn, "chat.event")
		var frame struct {
			Event string
			Data  struct {
				Actions     []avatarAction
				AssistantID string `json:"assistant_id"`
			}
		}
		if err := json.Unmarshal(e.Data, &frame); err != nil {
			t.Fatal(err)
		}
		if frame.Event == "avatar.actions" {
			if seen || e.TurnID <= 0 || frame.Data.AssistantID == "" || len(frame.Data.Actions) != 2 || frame.Data.Actions[1] != (avatarAction{"shot_whole", 0, 3000}) || frame.Data.Actions[0] != (avatarAction{"wink", 120, 600}) {
				t.Fatal(string(e.Data))
			}
			seen = true
		}
		if frame.Event == "delta" {
			if !seen || strings.Contains(string(e.Data), "[[act:") {
				t.Fatal(string(e.Data))
			}
			break
		}
	}
	readVoice(t, ctx, conn, "audio.delta")
	readVoice(t, ctx, conn, "response.done")
	rows, err := app.Store.Messages(ctx, id)
	if err != nil || calls.Load() != 2 || len(rows) != 2 || rows[1].Audio != nil || rows[1].Content != "喵呜。" {
		t.Fatal(calls.Load(), rows, err)
	}
}

func TestSpokenReplyKeepsStreamingAndHonorsCancellation(t *testing.T) {
	messages := []ModelMessage{{Role: "system", Content: "persona"}, {Role: "user", Content: "学小猫叫"}}
	var got string
	send := func(d ProviderDelta) error { got += d.Text; return nil }
	app := &Server{Provider: providerFunc(func(_ context.Context, _ Profile, _ []ModelMessage, emit func(string) error) error {
		if err := emit("喵，"); err != nil {
			return err
		}
		if got != "喵，" {
			t.Error("live audio held until end of generation")
		}
		return emit("喵。")
	})}
	if err := app.streamReply(context.Background(), Profile{}, messages, replyMediaPlan{}, true, send); err != nil || got != "喵，喵。" || messages[0].Content != "persona" {
		t.Fatal(got, err)
	}
	got = ""
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	app.Provider = providerFunc(func(_ context.Context, _ Profile, _ []ModelMessage, emit func(string) error) error {
		calls++
		if err := emit("我无法说语音。"); err != nil {
			return err
		}
		cancel()
		return nil
	})
	if err := app.streamReply(ctx, Profile{}, messages, replyMediaPlan{}, true, send); err != context.Canceled || got != "" || calls != 1 {
		t.Fatal("cancelled call retried", got, calls, err)
	}
}

func TestSpokenReplyReadsActualReceiptWithoutReplayingCalendar(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	target := systemCalendarTarget(t, store)
	settings := purposeFixtureSettings(purposeFixtureRemote(t).URL)
	settings.Memory.Enabled = false
	settings.Tools.Enabled = true
	settings.Tools.MaxCalls = 1
	if err := store.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	var tools, replies atomic.Int32
	provider := providerFunc(func(ctx context.Context, p Profile, m []ModelMessage, emit func(string) error) error {
		switch {
		case m[0].Content == toolPlannerPrompt:
			tools.Add(1)
			event := CalendarInput{Title: "五分钟后休息", StartsAt: stamp(store.clockNow().Add(5 * time.Minute)), EndsAt: stamp(store.clockNow().Add(6 * time.Minute)), Timezone: "Asia/Shanghai", Target: target}
			return emit(string(mustJSON(ToolPlan{Reply: "speech", Calls: []PlannedCall{{Name: "calendar.create", UserRequested: true, Arguments: mustJSON(event)}}})))
		}
		if replies.Add(1) == 1 {
			return emit("我不能发语音。")
		}
		return emit("日程已经提交，等手机同步。")
	})
	app := NewServer(store, provider, Config{})
	defer app.Shutdown(ctx)
	host := httptest.NewServer(app)
	defer host.Close()
	client := testClient{t: t, url: host.URL}
	c := decoded[Conversation](t, client.request("POST", "/api/conversations", nil, 201))
	ack := make(chan error, 1)
	go func() {
		for range 100 {
			cmd, err := store.ClaimDeviceCommand(ctx, "system-fixture")
			if err != nil {
				ack <- err
				return
			}
			if cmd != nil {
				ack <- store.AckDeviceCommand(ctx, cmd.DeviceID, cmd.ID, DeviceAck{LeaseToken: cmd.LeaseToken, Success: true, ExternalID: "clock"})
				return
			}
			time.Sleep(25 * time.Millisecond)
		}
		ack <- context.DeadlineExceeded
	}()
	body := string(client.request("POST", "/api/conversations/"+c.ID+"/messages", map[string]string{"content": "五分钟后提醒我休息，语音告诉我结果"}, 200))
	if err := <-ack; err != nil {
		t.Fatal(err)
	}
	events, err := store.CalendarEvents(ctx, store.clockNow(), store.clockNow().Add(time.Hour))
	if err != nil || len(events) != 1 || tools.Load() != 1 || replies.Load() != 0 || !strings.Contains(body, "系统日历已添加日程") || !strings.Contains(body, "event: audio") || strings.Contains(body, "我不能发语音") {
		t.Fatal(err, len(events), tools.Load(), replies.Load(), body)
	}
}
