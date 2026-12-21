package companion

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestModelDiagnosticSamplesAndNoBusinessWrites(t *testing.T) {
	var calls atomic.Int32
	wav := silentWAV()
	image, _ := base64.StdEncoding.DecodeString(testPixel)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path == "/audio/transcriptions" || r.URL.Path == "/images/edits" {
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Error(err)
				w.WriteHeader(400)
				return
			}
			defer r.MultipartForm.RemoveAll()
			name, want := "file", wav
			if r.URL.Path == "/images/edits" {
				name, want = "image", image
			}
			file, _, err := r.FormFile(name)
			if err != nil {
				t.Error(err)
				w.WriteHeader(400)
				return
			}
			defer file.Close()
			raw, _ := io.ReadAll(file)
			if !bytes.Equal(raw, want) || r.FormValue("model") != "diagnostic-model" {
				t.Error("custom sample/model lost")
			}
			if name == "file" {
				writeJSON(w, 200, map[string]string{"text": "测试录音甲"})
			} else {
				writeJSON(w, 200, map[string]any{"data": []map[string]string{{"b64_json": testPixel}}})
			}
			return
		}
		var body map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
			return
		}
		var model string
		json.Unmarshal(body["model"], &model)
		if model != "diagnostic-model" {
			t.Error(model)
		}
		switch r.URL.Path {
		case "/chat/completions":
			if !bytes.Contains(body["messages"], []byte("自选样本")) {
				t.Error("custom prompt lost")
			}
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"可核对的识别结果\"}}]}\n\ndata: [DONE]\n\n")
		case "/audio/speech":
			if !bytes.Contains(body["input"], []byte("自选样本")) {
				t.Error("custom TTS text lost")
			}
			w.Write(wav)
		case "/images/generations":
			writeJSON(w, 200, map[string]any{"data": []map[string]string{{"b64_json": testPixel}}})
		case "/embeddings":
			var inputs []string
			json.Unmarshal(body["input"], &inputs)
			values := []map[string]any{}
			for i := range inputs {
				values = append(values, map[string]any{"index": i, "embedding": []float32{1, float32(i), .5}})
			}
			writeJSON(w, 200, map[string]any{"data": values})
		case "/rerank":
			writeJSON(w, 200, map[string]any{"results": []map[string]any{{"index": 1, "relevance_score": .9}, {"index": 0, "relevance_score": .1}}})
		default:
			t.Error("unexpected path", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer upstream.Close()
	s := testStore(t)
	settings := DefaultSettings()
	p := &settings.Profiles[0]
	p.BaseURL, p.Model, p.APIKeyEnv, p.Voice, p.ResponseFormat = upstream.URL, "diagnostic-model", "", "test-voice", "wav"
	p.Capabilities = []string{"chat", "vision", "image", "stt", "tts", "embedding", "rerank"}
	p.EmbeddingDimensions = 3
	if err := s.SaveSettings(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
	remote := httptest.NewServer(NewServer(s, NewCompatibleProvider(), Config{AccessToken: "diagnostic-owner"}))
	defer remote.Close()
	c := testClient{t: t, url: remote.URL, token: "diagnostic-owner"}.withAdmin(s)
	for _, capability := range p.Capabilities {
		t.Run(capability, func(t *testing.T) {
			c.t = t
			input := modelTestInput{Text: "自选样本", Inputs: []string{"甲", "乙", "丙"}, Query: "茶", Documents: []string{"终端", "茶饮"}}
			if capability == "vision" || capability == "image" {
				input.Images = []ImageInput{{Name: "sample.png", ContentType: "image/png", Data: testPixel}}
			}
			if capability == "stt" {
				input.Audio = &diagnosticAudio{Name: "sample.wav", ContentType: "audio/wav", Data: base64.StdEncoding.EncodeToString(wav)}
			}
			var result modelTestResult
			json.Unmarshal(c.request("POST", "/api/admin/models/default/test?capability="+capability, input, 200), &result)
			if !result.OK || result.Capability != capability || result.Model != "diagnostic-model" || result.Scope != "sample" {
				t.Fatal(result)
			}
			switch capability {
			case "chat", "vision", "stt":
				if result.Text == "" {
					t.Fatal("missing text")
				}
			case "image":
				if len(result.Images) != 1 || result.Images[0].Data != testPixel {
					t.Fatal("missing original image")
				}
			case "tts":
				raw, _ := base64.StdEncoding.DecodeString(result.Audio.Data)
				if !bytes.Equal(raw, wav) {
					t.Fatal("audio bytes changed")
				}
			case "embedding":
				if result.Dimensions != 3 || len(result.Vectors) != 3 {
					t.Fatal(result)
				}
			case "rerank":
				if len(result.Results) != 2 || result.Results[1].Index != 1 || result.Results[1].Document != "茶饮" || result.Results[1].Score != .9 {
					t.Fatal(result)
				}
			}
		})
	}
	before := calls.Load()
	c.request("POST", "/api/admin/models/default/test?capability=stt", modelTestInput{Audio: &diagnosticAudio{ContentType: "audio/wav", Data: base64.StdEncoding.EncodeToString([]byte("not audio"))}}, 422)
	c.request("POST", "/api/admin/models/default/test?capability=vision", modelTestInput{Images: []ImageInput{{ContentType: "image/jpeg", Data: testPixel}}}, 422)
	c.request("POST", "/api/admin/models/default/test?capability=chat", modelTestInput{Text: strings.Repeat("甲", 4001)}, 422)
	if calls.Load() != before {
		t.Fatal("invalid samples reached provider")
	}
	for _, table := range []string{"messages", "jobs", "memories"} {
		var n int
		if err := s.db.QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil || n != 0 {
			t.Fatal("diagnostics wrote business data", table, n, err)
		}
	}
}

func TestJSONContentTypeBoundary(t *testing.T) {
	s := testStore(t)
	remote := httptest.NewServer(NewServer(s, fixtureProvider(), Config{AccessToken: "mime-owner"}))
	defer remote.Close()
	for _, contentType := range []string{"text/plain", "application/x-www-form-urlencoded", "multipart/form-data", "", "application/json; broken"} {
		for _, path := range []string{"/api/memories", "/api/conversations/test/messages", "/api/devices/test/calendar/snapshot"} {
			req, _ := http.NewRequest("POST", remote.URL+path, strings.NewReader(`{"content":"TEST-MIME","kind":"fact"}`))
			req.Header.Set("Authorization", "Bearer mime-owner")
			req.Header.Set("Content-Type", contentType)
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			res.Body.Close()
			if res.StatusCode != 415 {
				t.Fatal(contentType, path, res.StatusCode)
			}
		}
	}
	for _, contentType := range []string{"application/json", "application/json; charset=utf-8", "application/vnd.partner+json"} {
		req, _ := http.NewRequest("POST", remote.URL+"/api/memories", strings.NewReader(`{"content":"TEST-MIME","kind":"fact"}`))
		req.Header.Set("Authorization", "Bearer mime-owner")
		req.Header.Set("Content-Type", contentType)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 201 {
			t.Fatal(contentType, res.StatusCode)
		}
	}
	// Empty-body actions remain compatible; an unauthorized request remains 401.
	c := testClient{t: t, url: remote.URL, token: "mime-owner"}
	c.request("POST", "/api/conversations", nil, 201)
	req, _ := http.NewRequest("POST", remote.URL+"/api/memories", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "text/plain")
	res, _ := http.DefaultClient.Do(req)
	res.Body.Close()
	if res.StatusCode != 401 {
		t.Fatal(res.StatusCode)
	}
}

func TestRateLimitErrorsAndEmbeddingAdapters(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(429) }))
	defer up.Close()
	p := DefaultSettings().Profiles[0]
	p.BaseURL, p.Model, p.APIKeyEnv = up.URL, "test", ""
	provider := NewCompatibleProvider()
	err := provider.Stream(context.Background(), p, []ModelMessage{{Role: "user", Content: "TEST"}}, func(string) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "限流") || !strings.Contains(err.Error(), "额度") {
		t.Fatal(err)
	}
	p.Capabilities = []string{"embedding"}
	_, err = provider.Embed(context.Background(), p, []string{"TEST"})
	if err == nil || !strings.Contains(err.Error(), "限流") {
		t.Fatal(err)
	}
	for _, adapter := range []string{"compatible", "volcengine_ark"} {
		bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if adapter == "compatible" {
				fmt.Fprint(w, `{"data":[{"index":0,"embedding":[0,0,0]}]}`)
			} else {
				fmt.Fprint(w, `{"data":{"embedding":[0,0,0]}}`)
			}
		}))
		p.BaseURL, p.Adapter, p.EmbeddingDimensions = bad.URL, adapter, 3
		_, err = provider.Embed(context.Background(), p, []string{"TEST"})
		bad.Close()
		if err == nil {
			t.Fatal("zero vector accepted", adapter)
		}
	}
}

func TestStreamingDiagnosticsStateAndPlayableWAV(t *testing.T) {
	voice, remote := voiceTestApp(t, fixtureProvider())
	client := testClient{t: t, url: remote.URL, token: "owner-fixture"}.withAdmin(voice.Store)
	settings := decoded[Settings](t, client.request("GET", "/api/settings", nil, 200))
	for _, capability := range []string{"stt_stream", "tts_stream"} {
		id := ""
		for _, p := range settings.Profiles {
			if p.Supports(capability) {
				id = p.ID
				break
			}
		}
		var result modelTestResult
		json.Unmarshal(client.request("POST", "/api/admin/models/"+id+"/test?capability="+capability, nil, 200), &result)
		if capability == "stt_stream" {
			if result.Scope != "protocol_only" || result.Stage != "audio_sent" || result.Note == "" {
				t.Fatal(result)
			}
			continue
		}
		if result.Audio == nil {
			t.Fatal("missing stream audio")
		}
		data, _ := base64.StdEncoding.DecodeString(result.Audio.Data)
		if len(data) <= 44 || string(data[:4]) != "RIFF" || binary.LittleEndian.Uint32(data[24:]) != 24000 || int(binary.LittleEndian.Uint32(data[40:])) != len(data)-44 {
			t.Fatal("not playable 24k mono PCM WAV")
		}
	}
}
