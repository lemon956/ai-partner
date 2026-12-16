package companion

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

type nativeMediaPlanner struct {
	t     *testing.T
	calls atomic.Int32
}

func (p *nativeMediaPlanner) Stream(context.Context, Profile, []ModelMessage, func(string) error) error {
	p.t.Error("unexpected extra JSON planning or narration")
	return errors.New("unexpected reply")
}
func (p *nativeMediaPlanner) GenerateNative(_ context.Context, _ Profile, in NativeRequest, _ func(NativeEvent) error) (NativeResponse, error) {
	p.calls.Add(1)
	if in.Choice == "none" {
		out := in.Messages[len(in.Messages)-1].Results
		if len(out) != 1 || out[0].ID != "sound-id" || out[0].Error || !strings.Contains(string(out[0].Content), "audio/wav") || len(out[0].Content) > 256 {
			p.t.Error("missing compact receipt", out)
		}
		return NativeResponse{Text: "ack"}, nil
	}
	tools := map[string]bool{}
	for _, tool := range in.Tools {
		tools[tool.Name] = true
	}
	if !tools["generate_audio"] || !tools["generate_image"] || tools["generate_video"] || !tools["report_missing_media"] || !tools["partner_reply"] {
		p.t.Fatal("bad native tool availability", tools)
	}
	return NativeResponse{Calls: []NativeToolCall{{ID: "sound-id", Name: "generate_audio", Arguments: json.RawMessage(`{"arguments":{"prompt":"冰块在玻璃瓶中滑动，无对白","duration_seconds":4},"user_requested":true}`)}}}, nil
}
func TestAgentMediaNativeAndToolAudit(t *testing.T) {
	var calls atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		if r.URL.Path != "/audio/generations" || json.NewDecoder(r.Body).Decode(&body) != nil || !strings.Contains(body["prompt"], "4 秒") || !strings.Contains(body["prompt"], "玻璃瓶") {
			t.Error("bad generation", r.URL.Path, body)
		}
		calls.Add(1)
		w.Write(pcmWAV(make([]byte, 16000)))
	}))
	defer remote.Close()
	s := soundFixtureSettings(remote.URL, false, true)
	s.Tools.Enabled = true
	op := s.Profiles[0].Operations["chat"]
	op.Parameters.Generation = &GenerationOptions{NativeTools: true, ContextWindow: 32768, MaxOutputTokens: 2048}
	s.Profiles[0].Operations["chat"] = op
	s.Bindings["tools"] = ModelBinding{ModelID: s.Profiles[0].ID, Operation: "chat", Invocation: "request_response"}
	provider := &nativeMediaPlanner{t: t}
	app, c := testServer(t, provider, "")
	ctx := context.Background()
	if err := app.Store.SaveSettings(ctx, s); err != nil {
		t.Fatal(err)
	}
	conv := decoded[Conversation](t, c.request("POST", "/api/conversations", nil, 201))
	sse := string(c.request("POST", "/api/conversations/"+conv.ID+"/messages", map[string]string{"content": "学一下冰块在玻璃瓶中滑动的声音，大约四秒"}, 200))
	runs, err := app.Store.ToolRuns(ctx, conv.ID)
	if err != nil || calls.Load() != 1 || provider.calls.Load() != 2 || len(runs) != 1 || runs[0].Name != "generate_audio" || runs[0].State != "succeeded" || len(runs[0].Result) > 256 || !strings.Contains(sse, "event: audio") || strings.Contains(sse, "event: tool") || strings.Contains(sse, "event: delta") {
		t.Fatal(err, calls.Load(), provider.calls.Load(), runs, sse)
	}
}

func TestAgentMediaAudioFallback(t *testing.T) {
	for _, status := range []int{429, 503, 400, 200} {
		var calls atomic.Int32
		remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body map[string]string
			if r.URL.Path != "/audio/generations" || json.NewDecoder(r.Body).Decode(&body) != nil {
				t.Error(r.URL.Path)
			}
			n := calls.Add(1)
			if n == 1 {
				if body["model"] != "sound-demo" {
					t.Error(body)
				}
				w.WriteHeader(status)
				return
			}
			if body["model"] != "sound-backup" {
				t.Error(body)
			}
			w.Write(pcmWAV(make([]byte, 16000)))
		}))
		s := soundFixtureSettings(remote.URL, false, true)
		backup := s.Profiles[len(s.Profiles)-1]
		backup.ID, backup.Name = "sound-alt", "备用声音"
		op := backup.Operations["sound"]
		op.Parameters.ModelID = "sound-backup"
		backup.Operations = map[string]ModelOperation{"sound": op}
		s.Profiles = append(s.Profiles, backup)
		s.GlobalRouting = &GlobalRouting{Enabled: true, Attempts: 2, Orders: map[string][]string{"audio_generation": {"sound-model", "sound-alt"}}}
		if err := s.Validate(); err != nil {
			t.Fatal(err)
		}
		_, err := NewCompatibleProvider().GenerateAudio(context.Background(), s.Profile("audio_generation"), "窗外冰雹敲击铁皮的声音")
		remote.Close()
		if status == 429 || status == 503 {
			if err != nil || calls.Load() != 2 {
				t.Fatal(status, calls.Load(), err)
			}
		} else if err == nil || calls.Load() != 1 {
			t.Fatal("retried rejected or malformed output", status, calls.Load(), err)
		}
	}
}
