package companion

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"strings"
	"testing"
)

func TestCapabilityAssignmentsAndLegacyConfig(t *testing.T) {
	s := DefaultSettings()
	raw, _ := json.Marshal(s)
	var old map[string]any
	_ = json.Unmarshal(raw, &old)
	for _, p := range old["profiles"].([]any) {
		delete(p.(map[string]any), "capabilities")
	}
	raw, _ = json.Marshal(old)
	if err := json.Unmarshal(raw, &s); err != nil || s.Validate() != nil || !s.Profile("chat").Supports("chat") {
		t.Fatal("legacy profiles are incompatible", err)
	}
	if s.Profile("stt").ID != "" || s.Profile("unknown").ID != "" {
		t.Fatal("unassigned role silently fell back to chat")
	}
	s.STTProfileID = s.ChatProfileID
	if s.Validate() == nil {
		t.Fatal("text profile accepted as STT")
	}
	s.Profiles[0].Capabilities = []string{"chat", "stt", "tts", "vision", "embedding"}
	s.TTSProfileID = s.ChatProfileID
	if s.Validate() == nil {
		t.Fatal("missing voice accepted")
	}
	s.Profiles[0].Voice = "fixture"
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	s.Profiles[0].Capabilities = []string{"chat", "chat"}
	if s.Validate() == nil {
		t.Fatal("duplicate capabilities accepted")
	}
}

func TestMultimodalHTTPAdapters(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fixture-secret" {
			t.Error("missing model key")
		}
		switch r.URL.Path {
		case "/v1/chat/completions":
			var body struct {
				Messages []struct {
					Content []map[string]any `json:"content"`
				} `json:"messages"`
			}
			if json.NewDecoder(r.Body).Decode(&body) != nil || len(body.Messages) != 1 || len(body.Messages[0].Content) != 2 {
				t.Error("image content parts lost")
			}
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"图片\"}}]}\n\ndata: [DONE]\n\n")
		case "/v1/audio/transcriptions":
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Error(err)
				return
			}
			defer r.MultipartForm.RemoveAll()
			f, _, err := r.FormFile("file")
			if err != nil {
				t.Error(err)
				return
			}
			defer f.Close()
			audio, _ := io.ReadAll(f)
			if !bytes.Equal(audio, silentWAV()) || r.FormValue("model") != "fixture" || r.FormValue("language") != "zh" {
				t.Error("STT request mismatch")
			}
			io.WriteString(w, `{"text":"我喜欢散步"}`)
		case "/v1/audio/speech":
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["voice"] != "fixture-voice" || body["response_format"] != "wav" || body["input"] != "你好" {
				t.Error("TTS options lost")
			}
			w.Write(silentWAV())
		case "/v1/embeddings":
			io.WriteString(w, `{"data":[{"index":1,"embedding":[3,4]},{"index":0,"embedding":[1,2]}]}`)
		default:
			t.Errorf("unexpected request: %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer upstream.Close()
	p := NewCompatibleProvider()
	p.ResolveSecret = func(string) string { return "fixture-secret" }
	profile := DefaultSettings().Profiles[0]
	profile.BaseURL, profile.Model, profile.Voice, profile.Language, profile.ResponseFormat = upstream.URL+"/v1", "fixture", "fixture-voice", "zh", "wav"
	ctx := context.Background()
	if err := p.Stream(ctx, profile, []ModelMessage{{Role: "user", Content: "看图", Images: []ImageInput{{ContentType: "image/png", Data: testPixel}}}}, func(string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	text, err := p.Transcribe(ctx, profile, silentWAV(), "recording.wav")
	if err != nil || text != "我喜欢散步" {
		t.Fatal(text, err)
	}
	audio, mime, err := p.Synthesize(ctx, profile, "你好")
	if err != nil || mime != "audio/wav" || !bytes.Equal(audio, silentWAV()) {
		t.Fatal("audio response mismatch", err)
	}
	batch, err := p.Embed(ctx, profile, []string{"一", "二"})
	if err != nil || batch.Dimensions != 2 || batch.Vectors[0][0] != 1 {
		t.Fatal("embedding order lost", err)
	}
}

func TestMediaErrorsAndCancellation(t *testing.T) {
	for _, test := range []struct {
		body   string
		status int
	}{{`{"error":"private-secret"}`, 401}, {`{"text":null}`, 200}, {`{}`, 200}, {`not-json`, 200}} {
		upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(test.status); io.WriteString(w, test.body) }))
		profile := DefaultSettings().Profiles[0]
		profile.BaseURL, profile.Model = upstream.URL, "fixture"
		_, err := NewCompatibleProvider().Transcribe(context.Background(), profile, silentWAV(), "a.wav")
		if err == nil || strings.Contains(err.Error(), "private-secret") {
			t.Error("invalid response or secret exposed", err)
		}
		if _, _, err := NewCompatibleProvider().Synthesize(context.Background(), profile, "你好"); err == nil {
			t.Error("non audio accepted")
		}
		upstream.Close()
	}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer upstream.Close()
	profile := DefaultSettings().Profiles[0]
	profile.BaseURL, profile.Model = upstream.URL, "fixture"
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := NewCompatibleProvider().Transcribe(ctx, profile, nil, "a.wav")
	if !errors.Is(err, context.Canceled) {
		t.Fatal("cancellation lost", err)
	}
}

func TestImageValidation(t *testing.T) {
	valid := []ImageInput{{Name: "fixture.png", ContentType: "image/png", Data: testPixel}}
	if err := validateImages(valid); err != nil {
		t.Fatal(err)
	}
	for _, images := range [][]ImageInput{
		{{ContentType: "image/png", Data: "https://localhost/private"}},
		{{ContentType: "image/jpeg", Data: testPixel}},
		{{ContentType: "image/svg+xml", Data: testPixel}},
		{valid[0], valid[0], valid[0], valid[0], valid[0]},
	} {
		if validateImages(images) == nil {
			t.Fatal("invalid images accepted")
		}
	}
}

func TestImagePersistenceRoutingMemoryAndDeletion(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	settings := DefaultSettings()
	settings.Profiles[0].BaseURL, settings.Profiles[0].Model = "http://fixture.invalid/v1", "text-model"
	vision := settings.Profiles[0]
	vision.ID, vision.Model, vision.Capabilities = "vision", "vision-model", []string{"vision"}
	settings.Profiles = append(settings.Profiles, vision)
	settings.VisionProfileID = "vision"
	if err := store.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	provider := providerFunc(func(ctx context.Context, p Profile, messages []ModelMessage, emit func(string) error) error {
		if p.purpose == "reply_planning" {
			return emit(`{"calls":[]}`)
		}
		if p.Model != "vision-model" {
			t.Error("image routed to text model")
		}
		if len(messages[len(messages)-1].Images) != 1 {
			t.Error("image absent from context")
		}
		return emit("看到了图片。")
	})
	server := NewServer(store, provider, Config{AccessToken: "owner"})
	httpServer := httptest.NewServer(server)
	defer httpServer.Close()
	client := testClient{t: t, url: httpServer.URL, token: "owner"}
	c := decoded[Conversation](t, client.request("POST", "/api/conversations", nil, 201))
	input := map[string]any{"content": "", "images": []ImageInput{{Name: "test.png", ContentType: "image/png", Data: testPixel}}, "remember": true}
	client.request("POST", "/api/conversations/"+c.ID+"/messages", input, 200)
	messages := decoded[[]Message](t, client.request("GET", "/api/conversations/"+c.ID+"/messages", nil, 200))
	if len(messages) != 2 || len(messages[0].Images) != 1 || messages[0].MemoryAllowed != 0 {
		t.Fatal("image or memory policy not persisted")
	}
	var jobs int
	_ = store.db.QueryRow("SELECT count(*) FROM jobs").Scan(&jobs)
	if jobs != 0 {
		t.Fatal("image-only fact extraction queued")
	}
	exported, err := store.Export(ctx)
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(exported)
	if !bytes.Contains(encoded, []byte(testPixel)) {
		t.Fatal("export lost original image")
	}
	settings.VisionProfileID = ""
	if err := store.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	client.request("POST", "/api/conversations/"+c.ID+"/messages", map[string]any{"content": "再聊聊"}, 400)
	messages, _ = store.Messages(ctx, c.ID)
	if len(messages) != 2 {
		t.Fatal("unconfigured model mutated history")
	}
	client.request("DELETE", "/api/conversations/"+c.ID, nil, 204)
	messages, _ = store.Messages(ctx, c.ID)
	if len(messages) != 0 {
		t.Fatal("image history survived conversation deletion")
	}
}

func TestVoiceAPIAuthAndTransientAudio(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "transcriptions") {
			io.WriteString(w, `{"text":"我喜欢散步"}`)
		} else {
			w.Write(silentWAV())
		}
	}))
	defer upstream.Close()
	store := testStore(t)
	settings := DefaultSettings()
	profile := settings.Profiles[0]
	profile.ID, profile.Capabilities, profile.BaseURL, profile.Model, profile.Voice, profile.ResponseFormat = "voice", []string{"stt", "tts"}, upstream.URL, "audio-model", "voice", "wav"
	settings.Profiles = append(settings.Profiles, profile)
	settings.STTProfileID, settings.TTSProfileID = "voice", "voice"
	if err := store.SaveSettings(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(NewServer(store, NewCompatibleProvider(), Config{AccessToken: "owner"}))
	defer server.Close()
	client := testClient{t: t, url: server.URL, token: "owner"}.withAdmin(store)
	client.request("POST", "/api/voice/speech", map[string]string{"text": "你好"}, 200)
	client.request("POST", "/api/voice/speech", map[string]string{"text": strings.Repeat("字", 4001)}, 422)
	client.request("POST", "/api/admin/models/voice/test?capability=tts", nil, 200)
	client.request("POST", "/api/admin/models/voice/test?capability=stt", nil, 200)
	unauthorized := testClient{t: t, url: server.URL}
	unauthorized.request("POST", "/api/voice/speech", map[string]string{"text": "你好"}, 401)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", `form-data; name="file"; filename="sample.wav"`)
	header.Set("Content-Type", "audio/wav")
	part, _ := writer.CreatePart(header)
	part.Write(silentWAV())
	writer.Close()
	request, _ := http.NewRequest("POST", server.URL+"/api/voice/transcriptions", &body)
	request.Header.Set("Authorization", "Bearer owner")
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	data, _ := io.ReadAll(response.Body)
	if response.StatusCode != 200 || !bytes.Contains(data, []byte("我喜欢散步")) {
		t.Fatal("transcription API failed", string(data))
	}
	var count int
	_ = store.db.QueryRow("SELECT count(*) FROM messages").Scan(&count)
	if count != 0 {
		t.Fatal("unsent transcript persisted")
	}
}

func TestImageMigrationPreservesExistingText(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	conversation, err := store.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	user, _, err := store.BeginTurn(ctx, conversation.ID, "原来的文字", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.Exec("ALTER TABLE messages DROP COLUMN images"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(ctx, imageSchema); err != nil {
		t.Fatal(err)
	}
	messages, err := store.Messages(ctx, conversation.ID)
	if err != nil || len(messages) != 2 || messages[0].ID != user.ID || messages[0].Content != "原来的文字" || len(messages[0].Images) != 0 {
		t.Fatal("migration lost legacy messages", err)
	}
}

func TestBoundedImageContextAndExampleConfig(t *testing.T) {
	image := ImageInput{ContentType: "image/png", Data: testPixel}
	messages := []Message{{Role: "user", Content: "旧图片", Status: "completed", Images: []ImageInput{image, image, image}}, {Role: "assistant", Content: "失败", Status: "failed"}, {Role: "user", Content: "新图片", Status: "completed", Images: []ImageInput{image, image, image}}}
	history := boundedHistory(messages, DefaultSettings().Memory)
	if len(history) != 2 || len(history[0].Images) != 3 || len(history[1].Images) != 1 || !strings.Contains(history[1].Content, "未纳入") {
		t.Fatal("image budget lost", history)
	}
	policy := DefaultSettings().Memory
	policy.HistoryMessages = 1
	history = boundedHistory(messages, policy)
	if len(history) != 1 || history[0].Content != "新图片" {
		t.Fatal("history bound lost")
	}
	data, err := os.ReadFile("../../../config/partner.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := decodeDocument(data, DefaultSettings())
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.Validate(); err != nil {
		t.Fatal("example config invalid", err)
	}
}
