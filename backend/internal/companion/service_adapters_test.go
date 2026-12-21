package companion

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServicePresetsAreOptionalValidatedAndAuthenticated(t *testing.T) {
	app := httptest.NewServer(NewServer(nil, nil, Config{AccessToken: "personal-test-token"}))
	defer app.Close()
	client := testClient{t: t, url: app.URL}
	client.request("GET", "/api/admin/service-presets", nil, 401)
	client.token = "personal-test-token"
	client.request("GET", "/api/admin/service-presets", nil, 403)
	options := serviceOptions()
	if len(options.Models) != 19 || len(options.Protocols) != 9 || len(options.Search) != 3 {
		t.Fatal("missing service presets", options)
	}
	for _, preset := range options.Models {
		s := DefaultSettings()
		s.Endpoints = []ModelEndpoint{preset.Endpoint}
		s.Profiles = append(s.Profiles, preset.Models...)
		if err := s.Validate(); err != nil {
			t.Fatalf("%s: %v", preset.ID, err)
		}
		if s.profileID("chat") != "default" || s.profileID("stt") != "" || s.profileID("tts") != "" || s.profileID("image") != "" {
			t.Fatal("preset activated a binding")
		}
		for _, p := range s.Profiles[1:] {
			if p.EndpointID != preset.Endpoint.ID || p.Adapter != preset.Endpoint.Adapter || p.APIKeyEnv != preset.Endpoint.APIKeyEnv {
				t.Fatal("model did not inherit endpoint", p)
			}
		}
	}
	for _, preset := range options.Search {
		v := DefaultToolSettings()
		v.Search = preset.Settings
		if v.Search.Enabled {
			t.Fatal("search preset enabled itself")
		}
		if err := v.Validate(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestServicePathsAndCapabilityValidation(t *testing.T) {
	for _, path := range []string{"https://other.example/key", "//other.example/key", "/x?key=hidden", "/x#fragment", "/../other", "/a/./b", "/%2e%2e/other", "/a\\b", "/a\r\nX-Key: hidden"} {
		if validateAPIPaths(map[string]string{"chat": path}) == nil {
			t.Fatal("accepted unsafe path", path)
		}
	}
	if validateAPIPaths(map[string]string{"unknown": "/foo"}) == nil {
		t.Fatal("unknown path accepted")
	}
	s := DefaultSettings()
	s.Endpoints = []ModelEndpoint{{ID: "proxy", Name: "自己的网关", Adapter: "compatible", Paths: map[string]string{"chat": "/inference/chat"}, Enabled: true}}
	s.Profiles[0].EndpointID = "proxy"
	if err := s.Validate(); err != nil || s.Profiles[0].apiPath("chat") != "/inference/chat" {
		t.Fatal(err, s.Profiles)
	}
	s.Endpoints[0].Adapter = "azure_speech"
	if s.Validate() == nil {
		t.Fatal("speech endpoint accepted a chat binding")
	}
	s = DefaultSettings()
	s.Profiles[0].Capabilities = []string{"chat", "vision", "image", "stt", "tts", "embedding", "rerank"}
	if err := s.Validate(); err != nil {
		t.Fatal("all seven compatible capabilities should be configurable", err)
	}
}

func TestCompatibleCustomPathsCoverEveryModelCapability(t *testing.T) {
	seen := map[string]bool{}
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen[r.URL.Path] = true
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Error("missing bearer key")
		}
		switch r.URL.Path {
		case "/v1/custom/chat":
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"OK\"}}]}\n\ndata: [DONE]\n\n")
		case "/v1/custom/stt":
			writeJSON(w, 200, map[string]string{"text": "你好"})
		case "/v1/custom/tts":
			w.Write([]byte("ID3speech"))
		case "/v1/custom/embedding":
			fmt.Fprint(w, `{"data":[{"index":0,"embedding":[0.1,0.2]}]}`)
		case "/v1/custom/rerank":
			fmt.Fprint(w, `{"results":[{"index":0,"relevance_score":0.9}]}`)
		case "/v1/custom/image", "/v1/custom/image-edit":
			writeJSON(w, 200, map[string]any{"data": []map[string]string{{"b64_json": testPixel}}})
		default:
			t.Error("wrong custom path", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer remote.Close()
	p := NewCompatibleProvider()
	p.ResolveSecret = func(string) string { return "test-key" }
	profile := Profile{Adapter: "compatible", BaseURL: remote.URL + "/v1", Model: "test-model", APIKeyEnv: "PARTNER_MODEL_TEST", Voice: "test-voice", Paths: map[string]string{}}
	for _, capability := range []string{"chat", "stt", "tts", "embedding", "rerank", "image"} {
		profile.Paths[capability] = "/custom/" + capability
	}
	profile.Paths["image_edit"] = "/custom/image-edit"
	ctx := context.Background()
	if err := p.Stream(ctx, profile, []ModelMessage{{Role: "user", Content: "测试"}}, func(string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Transcribe(ctx, profile, silentWAV(), "voice.wav"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := p.Synthesize(ctx, profile, "你好"); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Embed(ctx, profile, []string{"记忆"}); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Rerank(ctx, profile, "记忆", []string{"记忆"}); err != nil {
		t.Fatal(err)
	}
	if _, err := p.GenerateImages(ctx, profile, "图片", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := p.GenerateImages(ctx, profile, "编辑", []ImageInput{{ContentType: "image/png", Data: testPixel}}); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 7 {
		t.Fatal("some capability paths were ignored", seen)
	}
}

func TestSiliconFlowTranscriptionAndImageFormats(t *testing.T) {
	imagesCalled := 0
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer silicon-key" {
			t.Error("missing key")
		}
		switch r.URL.Path {
		case "/audio/transcriptions":
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Error(err)
				return
			}
			defer r.MultipartForm.RemoveAll()
			if len(r.MultipartForm.Value) != 1 || r.FormValue("model") != "FunAudioLLM/SenseVoiceSmall" {
				t.Error("unsupported transcription parameters", r.MultipartForm.Value)
			}
			writeJSON(w, 200, map[string]string{"text": "中文识别"})
		case "/images/generations":
			imagesCalled++
			var value map[string]any
			if err := json.NewDecoder(r.Body).Decode(&value); err != nil {
				t.Error(err)
			}
			if value["size"] != nil || value["n"] != nil {
				t.Error("OpenAI image fields leaked into SiliconFlow request", value)
			}
			if imagesCalled == 1 && value["image_size"] != "1024x1024" {
				t.Error(value)
			}
			if imagesCalled == 2 && (value["image_size"] != nil || value["image"] != "data:image/png;base64,"+testPixel) {
				t.Error("wrong edit format", value)
			}
			writeJSON(w, 200, map[string]any{"images": []map[string]string{{"url": "data:image/png;base64," + testPixel}}})
		default:
			t.Error("wrong path", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer remote.Close()
	p := NewCompatibleProvider()
	p.ResolveSecret = func(string) string { return "silicon-key" }
	profile := Profile{Adapter: "siliconflow", BaseURL: remote.URL, Model: "FunAudioLLM/SenseVoiceSmall", APIKeyEnv: "PARTNER_MODEL_TEST", Language: "zh"}
	if text, err := p.Transcribe(context.Background(), profile, silentWAV(), "input.wav"); err != nil || text != "中文识别" {
		t.Fatal(text, err)
	}
	profile.Model = "Kwai-Kolors/Kolors"
	if images, err := p.GenerateImages(context.Background(), profile, "画一棵树", nil); err != nil || len(images) != 1 {
		t.Fatal(images, err)
	}
	profile.Model = "Qwen/Qwen-Image-Edit-2509"
	if images, err := p.GenerateImages(context.Background(), profile, "换成蓝色", []ImageInput{{ContentType: "image/png", Data: testPixel}}); err != nil || len(images) != 1 {
		t.Fatal(images, err)
	}
}

func TestAzureSpeechFormatsAndSSMLEscaping(t *testing.T) {
	text := `你好 <voice name="injected"> & 再见`
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Ocp-Apim-Subscription-Key") != "azure-key" || r.Header.Get("Authorization") != "" {
			t.Error("incorrect Azure authentication")
		}
		switch r.URL.Path {
		case "/speech/recognition/conversation/cognitiveservices/v1":
			body, _ := io.ReadAll(r.Body)
			if r.URL.Query().Get("language") != "zh-CN" || r.URL.Query().Get("format") != "simple" || !azureWAVValid(body) {
				t.Error("bad Azure STT request")
			}
			writeJSON(w, 200, map[string]string{"RecognitionStatus": "Success", "DisplayText": "你好。"})
		case "/cognitiveservices/v1":
			decoder := xml.NewDecoder(r.Body)
			voices := 0
			var chars strings.Builder
			for {
				token, err := decoder.Token()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Error(err)
					break
				}
				switch v := token.(type) {
				case xml.StartElement:
					if v.Name.Local == "voice" {
						voices++
					}
				case xml.CharData:
					chars.Write(v)
				}
			}
			if voices != 1 || chars.String() != text {
				t.Error("SSML text was interpreted as markup", voices, chars.String())
			}
			if r.Header.Get("X-Microsoft-OutputFormat") == "riff-16khz-16bit-mono-pcm" {
				w.Write(silentWAV())
			} else {
				w.Write([]byte("ID3audio"))
			}
		default:
			t.Error(r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer remote.Close()
	p := NewCompatibleProvider()
	p.ResolveSecret = func(string) string { return "azure-key" }
	profile := Profile{Adapter: "azure_speech", BaseURL: remote.URL, Model: "azure-speech", APIKeyEnv: "PARTNER_MODEL_TEST", Language: "zh-CN", Voice: "zh-CN-XiaoxiaoNeural"}
	if value, err := p.Transcribe(context.Background(), profile, silentWAV(), "voice.wav"); err != nil || value != "你好。" {
		t.Fatal(value, err)
	}
	for _, format := range []string{"mp3", "wav"} {
		profile.ResponseFormat = format
		if _, _, err := p.Synthesize(context.Background(), profile, text); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := p.Transcribe(context.Background(), profile, []byte("webm"), "voice.webm"); err == nil {
		t.Fatal("unsupported Azure audio accepted")
	}
	if !azureWAVValid(pcmWAV(make([]byte, 16000*2*61))) {
		t.Fatal("codec imposed a provider duration policy")
	}
	if err := p.Stream(context.Background(), profile, nil, func(string) error { return nil }); err == nil {
		t.Fatal("speech protocol sent chat request")
	}
}

func TestElevenLabsAuthenticationMP3AndPCMWAV(t *testing.T) {
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("xi-api-key") != "eleven-key" || r.Header.Get("Authorization") != "" || r.URL.Path != "/v1/text-to-speech/test_voice" {
			t.Error("incorrect ElevenLabs request", r.URL.Path)
		}
		var value map[string]string
		_ = json.NewDecoder(r.Body).Decode(&value)
		if value["model_id"] != "eleven_multilingual_v2" || value["text"] != "你好" || len(value) != 2 {
			t.Error(value)
		}
		switch r.URL.Query().Get("output_format") {
		case "mp3_44100_128":
			w.Write([]byte("ID3audio"))
		case "pcm_16000":
			w.Write([]byte{0, 0, 1, 0})
		default:
			t.Error("wrong ElevenLabs format")
		}
	}))
	defer remote.Close()
	p := NewCompatibleProvider()
	p.ResolveSecret = func(string) string { return "eleven-key" }
	profile := Profile{Adapter: "elevenlabs", BaseURL: remote.URL + "/v1", Model: "eleven_multilingual_v2", Voice: "test_voice", APIKeyEnv: "PARTNER_MODEL_TEST"}
	for _, format := range []string{"mp3", "wav"} {
		profile.ResponseFormat = format
		data, mime, err := p.Synthesize(context.Background(), profile, "你好")
		if err != nil {
			t.Fatal(err)
		}
		if format == "wav" && (!azureWAVValid(data) || mime != "audio/wav" || !bytes.Equal(data[44:], []byte{0, 0, 1, 0})) {
			t.Fatal("PCM was not correctly wrapped as WAV")
		}
	}
	profile.Voice = "../other-route"
	if _, _, err := p.Synthesize(context.Background(), profile, "你好"); err == nil {
		t.Fatal("unsafe voice ID accepted")
	}
}

func TestServiceCredentialsNeverFollowRedirects(t *testing.T) {
	leaked := false
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { leaked = true; w.Write([]byte("ID3audio")) }))
	defer target.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
	}))
	defer redirect.Close()
	p := NewCompatibleProvider()
	p.ResolveSecret = func(string) string { return "private-never-echoed-key" }
	for _, adapter := range []string{"compatible", "azure_speech", "elevenlabs"} {
		_, _, err := p.Synthesize(context.Background(), Profile{Adapter: adapter, BaseURL: redirect.URL, Model: "model", Voice: "voice", APIKeyEnv: "PARTNER_MODEL_TEST"}, "你好")
		if err == nil || strings.Contains(err.Error(), "private-never-echoed-key") {
			t.Fatal("redirect or key exposure", err)
		}
	}
	if leaked {
		t.Fatal("provider credentials followed a redirect")
	}
}

func TestGenericSearchUsesConfigurablePathAndNormalizedContract(t *testing.T) {
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/gateway/query" {
			t.Error("generic search route", r.URL)
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["query"] != "日历" || body["max_results"] != float64(3) || len(body) != 2 {
			t.Error("provider-specific fields leaked into generic search", body)
		}
		writeJSON(w, 200, map[string]any{"results": []map[string]string{{"title": "日历文档", "url": "https://example.org/calendar", "content": "日历接口"}}})
	}))
	defer remote.Close()
	server := &Server{}
	result, err := server.webSearch(context.Background(), SearchSettings{Enabled: true, Provider: "compatible", BaseURL: remote.URL, Path: "/gateway/query", MaxResults: 3}, "日历")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(result)
	if !strings.Contains(string(raw), "日历接口") {
		t.Fatal(string(raw))
	}
}

func TestServiceCatalogDatabaseAndYAMLRoundTrip(t *testing.T) {
	store := testStore(t)
	manager := testManager(t)
	settings := DefaultSettings()
	if err := store.BootstrapCatalog(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
	app := NewServer(store, nil, Config{AccessToken: "roundtrip-token"})
	app.Manager = manager
	remote := httptest.NewServer(app)
	defer remote.Close()
	client := testClient{t: t, url: remote.URL, token: "roundtrip-token"}.withAdmin(store)
	client.request("GET", "/api/admin/service-presets", nil, 200)
	catalog := decoded[ModelCatalog](t, client.request("GET", "/api/admin/catalog", nil, 200))
	for _, preset := range serviceOptions().Models {
		catalog.Endpoints = append(catalog.Endpoints, preset.Endpoint)
		catalog.Models = append(catalog.Models, preset.Models...)
	}
	catalog.Endpoints[0].Paths = map[string]string{"chat": "/custom/chat"}
	catalog.Bindings["stt"] = ModelBinding{ModelID: "sensevoice"}
	catalog.Bindings["tts"] = ModelBinding{ModelID: "azure-tts"}
	catalog.Bindings["image"] = ModelBinding{ModelID: "kolors"}
	catalog.Bindings["embedding"] = ModelBinding{ModelID: "bge-m3"}
	catalog.Bindings["rerank"] = ModelBinding{ModelID: "bge-reranker"}
	catalog = decoded[ModelCatalog](t, client.request("PUT", "/api/admin/catalog", catalog, 200))
	secret := "file-secret-not-returned"
	snapshot := manager.Snapshot()
	if err := manager.Update(AdminUpdate{Revision: snapshot.Revision, Settings: snapshot.Settings, Runtime: snapshot.Runtime, Secrets: map[string]*string{"PARTNER_MODEL_AZURE_SPEECH_KEY": &secret}}); err != nil {
		t.Fatal(err)
	}
	public := client.request("GET", "/api/admin/config", nil, 200)
	exported := client.request("GET", "/api/admin/config/export", nil, 200)
	if strings.Contains(string(public), secret) || strings.Contains(string(exported), secret) {
		t.Fatal("credential was returned")
	}
	document, err := decodeDocument(exported, DefaultSettings())
	if err != nil {
		t.Fatal("exported service configuration could not be read", err)
	}
	if document.Settings.Profile("tts").Adapter != "azure_speech" || document.Settings.Profile("image").Adapter != "siliconflow" || document.Settings.Profile("chat").apiPath("chat") != "/custom/chat" {
		t.Fatal("adapter or custom path lost in YAML round trip")
	}
	imported := catalogFromSettings(document.Settings)
	if err := imported.validate(); err != nil {
		t.Fatal("exported file cannot be reimported", err)
	}
	// A second save exercises reads from the jsonb tables rather than the initial in-memory draft.
	client.request("PUT", "/api/admin/catalog", catalog, 200)
}
