package companion

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func soundFixtureSettings(url string, native, generator bool) Settings {
	s := purposeFixtureSettings(url)
	s.Tools.Enabled, s.Memory.Enabled = false, false
	if native {
		p := s.Profiles[0]
		p.ID, p.Name, p.Kind = "voice-events", "动作音色", operationKind("tts")
		p.Operations = map[string]ModelOperation{"tts": {
			Capability: "tts", Protocol: "volc.tts.http_stream", Version: 1, Invocation: "server_stream", Paths: map[string]string{"tts": "/tts"},
			Parameters: OperationParameters{ModelID: "doubao-seed-tts-3.0", Speech: &SpeechOptions{VoiceID: "test_voice", Format: "mp3", Language: "zh"}},
		}}
		s.Profiles = append(s.Profiles, p)
		s.Bindings["tts"] = ModelBinding{ModelID: p.ID, Operation: "tts", Invocation: "server_stream"}
	}
	if generator {
		p := s.Profiles[0]
		p.ID, p.Name, p.Kind = "sound-model", "声音生成", operationKind("audio_generation")
		p.Operations = map[string]ModelOperation{"sound": {
			Capability: "audio_generation", Protocol: "audio.generate", Version: 1, Invocation: "request_response",
			Parameters: OperationParameters{ModelID: "sound-demo"},
		}}
		s.Profiles = append(s.Profiles, p)
		s.Bindings["audio_generation"] = ModelBinding{ModelID: p.ID, Operation: "sound", Invocation: "request_response"}
	}
	return s
}

func TestAudioGenerationChat(t *testing.T) {
	const request = "给我模拟一段打哈欠的声音"
	const yawn = `{"calls":[{"name":"generate_audio","user_requested":true,"arguments":{"prompt":"自然地打一次哈欠"}}]}`
	for _, tc := range []struct {
		name, user, plan, want    string
		native, generator, global bool
	}{
		{"no tag fallback", request, yawn, "missing", true, false, false},
		{"global TTS is not generation", request, yawn, "missing", true, false, true},
		{"generator takes precedence", request, yawn, "generated bar", true, true, true},
		{"file", "给我一个雨声文件", `{"calls":[{"name":"generate_audio","user_requested":true,"arguments":{"prompt":"雨声","as_file":true}}]}`, "file", true, true, false},
		{"no compatible model", request, `{"calls":[{"name":"report_missing_media","arguments":{"capability":"audio_generation"}}]}`, "missing", false, false, false},
		{"off", request, yawn, "missing", true, true, false},
		{"arbitrary", "学一声硬币沿螺旋轨道滚进铜杯的声音", `{"calls":[{"name":"generate_audio","user_requested":true,"arguments":{"prompt":"硬币滚入铜杯"}}]}`, "generated bar", true, true, false},
		{"empty response", request, yawn, "failed", true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var plans, calls atomic.Int32
			wav := pcmWAV(make([]byte, 16000))

			remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				body := map[string]any{}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				switch r.URL.Path {
				case "/audio/generations":
					if body["model"] != "sound-demo" || (body["prompt"] != "自然地打一次哈欠" && body["prompt"] != "雨声" && body["prompt"] != "硬币滚入铜杯") || len(body) != 2 {
						t.Errorf("unexpected generation request %#v", body)
					}
					if tc.want == "failed" {
						writeJSON(w, 200, map[string]string{"text": "啊——哈"})
						return
					}
					w.Header().Set("Content-Type", "audio/wav")
					w.Write(wav)
				default:
					t.Errorf("unexpected request %s", r.URL.Path)
					w.WriteHeader(500)
				}
			}))
			defer remote.Close()
			store := testStore(t)
			s := soundFixtureSettings(remote.URL, tc.native, tc.generator)
			if tc.global {
				s.GlobalRouting = &GlobalRouting{Enabled: true, Strategy: "balanced", LogDays: 1}
			}
			if tc.name == "off" {
				s.Bindings["audio_generation"] = ModelBinding{Mode: "off"}
			}
			ctx := context.Background()
			if err := store.SaveSettings(ctx, s); err != nil {
				t.Fatal(err)
			}
			provider := providerFunc(func(_ context.Context, p Profile, m []ModelMessage, emit func(string) error) error {
				if p.purpose != "reply_planning" || !strings.Contains(m[0].Content, "generate_audio") || !strings.Contains(m[1].Content, tc.user) {
					t.Errorf("unexpected text generation %s", p.purpose)
				}
				plans.Add(1)
				return emit(tc.plan)
			})
			app := NewServer(store, provider, Config{})
			defer app.Shutdown(ctx)
			host := httptest.NewServer(app)
			defer host.Close()
			c := testClient{t: t, url: host.URL}
			conv := decoded[Conversation](t, c.request("POST", "/api/conversations", nil, 201))
			sse := string(c.request("POST", "/api/conversations/"+conv.ID+"/messages", map[string]string{"content": tc.user}, 200))
			rows, err := store.Messages(ctx, conv.ID)
			if err != nil || len(rows) != 2 || plans.Load() != 1 {
				t.Fatal(err, sse)
			}
			msg := rows[1]
			if tc.want == "missing" {
				if calls.Load() != 0 || !strings.Contains(sse, "capability_diagnosis") || !strings.Contains(sse, "音频生成") || msg.Audio != nil {
					t.Fatal(sse)
				}
				return
			}
			if calls.Load() != 1 || msg.Content != "" || strings.Contains(sse, "event: delta") || strings.Contains(sse, `"transcript":`) {
				t.Fatal(calls.Load(), sse)
			}
			if tc.want == "failed" {
				if msg.Status != "failed" || msg.Audio != nil || len(msg.Attachments) != 0 {
					t.Fatal(sse)
				}
				return
			}
			if msg.Status != "completed" {
				t.Fatal(sse)
			}
			if tc.want == "file" {
				if msg.Audio != nil || len(msg.Attachments) != 1 || msg.Attachments[0].Kind != "audio" || !strings.Contains(sse, "event: attachment") {
					t.Fatal(sse)
				}
				if !bytes.Equal(c.request("GET", "/api/attachments/"+msg.Attachments[0].ID, nil, 200), wav) {
					t.Fatal("wrong attachment")
				}
				return
			}
			if msg.Audio == nil || msg.Audio.Kind != "sound" || msg.Audio.TranscriptOnly || !strings.Contains(sse, "event: audio") {
				t.Fatal(sse)
			}
			want := wav

			if !bytes.Equal(c.request("GET", "/api/messages/"+msg.ID+"/audio", nil, 200), want) {
				t.Fatal("wrong voice bar")
			}
		})
	}
}

func TestAudioGenerationDecode(t *testing.T) {
	wav := pcmWAV(make([]byte, 16000))
	audio, err := decodeGeneratedAudio(mustJSON(map[string]any{"audio": map[string]any{"data": wav, "content_type": "audio/wav"}}))
	if err != nil || !bytes.Equal(audio.Data, wav) || audio.Name != "生成音频.wav" {
		t.Fatal(err)
	}
	for _, bad := range []string{"", `{"audio":{"data":"***"}}`, `{"audio":{"content_type":"audio/wav","data":"dGVzdA=="}}`, "并非音频"} {
		if _, err := decodeGeneratedAudio([]byte(bad)); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestAudioGenerationSeedAudio(t *testing.T) {
	const prompt = "一个人自然打一次哈欠，无台词"
	var calls atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var in struct {
			Model   string
			Content []struct{ Type, Text string }
			Format  string `json:"output_format"`
		}
		if r.Method != "POST" || r.URL.Path != "/contents/generations" || json.NewDecoder(r.Body).Decode(&in) != nil || in.Model != "test-seedaudio" || in.Format != "mp3" || len(in.Content) != 1 || in.Content[0].Text != prompt || in.Content[0].Type != "text" {
			t.Errorf("unexpected SeedAudio request %#v %s", in, r.URL.Path)
		}
		fmt.Fprint(w, `{"content":{"audios":[{"url":"https://127.0.0.1/file.mp3?signature=private"}]}}`)
	}))
	defer remote.Close()
	s := purposeFixtureSettings(remote.URL)
	meta := arkModelMetadata{ID: "test-seedaudio", Status: "Published", APIs: map[string]json.RawMessage{"contents/generations": json.RawMessage("true")}}
	meta.Modalities.Output = []string{"audio"}
	candidate, p := arkCandidateProfile(meta, s.Endpoints[0])
	if !candidate.Addable || p.Kind != "audio_generation" || p.Operations["audio_generation"].Protocol != "volc.seedaudio" {
		t.Fatal(candidate)
	}
	s.Profiles = append(s.Profiles, p)
	s.Bindings["audio_generation"] = ModelBinding{ModelID: p.ID, Operation: "audio_generation", Invocation: "request_response"}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	_, err := NewCompatibleProvider().GenerateAudio(context.Background(), s.Profile("audio_generation"), prompt)
	if err == nil || !strings.Contains(err.Error(), "安全下载") || strings.Contains(err.Error(), "private") || calls.Load() != 1 {
		t.Fatal("private audio URL was not rejected safely", err, calls.Load())
	}
	meta.Modalities.Output = []string{"video"}
	if c, _ := arkCandidateProfile(meta, s.Endpoints[0]); c.Addable {
		t.Fatal("mistook video output for audio")
	}
}

func TestAudioGenerationDiagnostics(t *testing.T) {
	var calls atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Model, Prompt string }
		if json.NewDecoder(r.Body).Decode(&in) != nil || r.URL.Path != "/audio/generations" || in.Model != "sound-demo" || (in.Prompt != "哈欠" && !strings.Contains(in.Prompt, "雨声")) {
			t.Error("wrong diagnostic", r.URL.Path, in)
		}
		calls.Add(1)
		writeJSON(w, 200, map[string]any{"audio": map[string]any{"content_type": "audio/wav", "data": pcmWAV(make([]byte, 16000))}})
	}))
	defer remote.Close()
	store := testStore(t)
	s := soundFixtureSettings(remote.URL, false, true)
	ctx := context.Background()
	if err := store.SaveSettings(ctx, s); err != nil {
		t.Fatal(err)
	}
	app := NewServer(store, providerFunc(purposeFixtureText), Config{AccessToken: "owner-fixture"})
	defer app.Shutdown(ctx)
	host := httptest.NewServer(app)
	defer host.Close()
	c := testClient{t: t, url: host.URL, token: "owner-fixture"}.withAdmin(store)
	check := decoded[modelTestResult](t, c.request("POST", "/api/admin/models/sound-model/test?capability=audio_generation&operation=sound&invocation=request_response", map[string]string{"text": "哈欠"}, 200))
	if !check.OK || check.Audio == nil || check.Audio.ContentType != "audio/wav" {
		t.Fatal("missing audio from diagnostic")
	}
	status := purposeStatuses(t, c)["audio_generation"]
	if !status.Configured || status.State == "available" {
		t.Fatal(status)
	}
	probe := decoded[purposeCheckResult](t, c.request("POST", "/api/admin/purposes/audio_generation/verify", map[string]string{"verification_key": status.VerificationKey}, 200))
	if !probe.OK || probe.Audio == nil || purposeStatuses(t, c)["audio_generation"].State != "available" || calls.Load() != 2 {
		t.Fatal("missing audio in purpose validation", probe.OK, calls.Load())
	}
}

func TestAudioGenerationSeparateNarration(t *testing.T) {
	var speech, generation atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Text, Prompt string }
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			t.Error(err)
		}
		switch r.URL.Path {
		case "/tts":
			if in.Text != "晚安。" || in.Prompt != "" {
				t.Error("unexpected speech", in)
			}
			speech.Add(1)
		case "/audio/generations":
			if in.Prompt != "雨声" || in.Text != "" {
				t.Error("unexpected generated audio", in)
			}
			generation.Add(1)
		default:
			t.Error(r.URL.Path)
		}
		writeJSON(w, 200, map[string]any{"audio": map[string]any{"content_type": "audio/wav", "data": pcmWAV(make([]byte, 16000))}})
	}))
	defer remote.Close()
	store := testStore(t)
	ctx := context.Background()
	if err := store.SaveSettings(ctx, soundFixtureSettings(remote.URL, false, true)); err != nil {
		t.Fatal(err)
	}
	app := NewServer(store, providerFunc(func(_ context.Context, p Profile, _ []ModelMessage, emit func(string) error) error {
		if p.purpose == "reply_planning" {
			return emit(`{"calls":[{"name":"generate_audio","user_requested":true,"arguments":{"prompt":"雨声"}}],"reply":"speech"}`)
		}
		return emit("晚安。")
	}), Config{})
	defer app.Shutdown(ctx)
	host := httptest.NewServer(app)
	defer host.Close()
	c := testClient{t: t, url: host.URL}
	conv := decoded[Conversation](t, c.request("POST", "/api/conversations", nil, 201))
	sse := string(c.request("POST", "/api/conversations/"+conv.ID+"/messages", map[string]string{"content": "生成一小段雨声，另外用语音跟我说声晚安"}, 200))
	rows, err := store.Messages(ctx, conv.ID)
	if err != nil || len(rows) != 2 || speech.Load() != 1 || generation.Load() != 1 || rows[1].Content != "晚安。" || rows[1].Audio == nil || !rows[1].Audio.TranscriptOnly || len(rows[1].Attachments) != 1 || rows[1].Attachments[0].Kind != "audio" || rows[1].Status != "completed" {
		t.Fatal(err, sse)
	}
}
