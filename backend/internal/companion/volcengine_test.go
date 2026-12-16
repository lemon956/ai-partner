package companion

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

func TestVolcengineIndependentEmbeddingsAndDimensions(t *testing.T) {
	var requests atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/embeddings/multimodal" {
			t.Error(r.URL.Path)
		}
		var input struct {
			Input      []struct{ Type, Text string }
			Dimensions int
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Error(err)
		}
		if len(input.Input) != 1 || input.Input[0].Type != "text" || (input.Dimensions != 2 && input.Dimensions != 3) {
			t.Error("memories must be embedded separately", input)
		}
		requests.Add(1)
		n := 1
		if input.Input[0].Text == "second" {
			n = 2
		}
		fmt.Fprintf(w, `{"data":{"embedding":[%d,0.5]}}`, n)
	}))
	defer remote.Close()
	p := Profile{Adapter: "volcengine_ark", Model: "embedding", BaseURL: remote.URL, EmbeddingDimensions: 2}
	result, err := NewCompatibleProvider().Embed(context.Background(), p, []string{"first", "second"})
	if err != nil {
		t.Fatal(err)
	}
	if requests.Load() != 2 || !reflect.DeepEqual(result.Vectors, [][]float32{{1, .5}, {2, .5}}) {
		t.Fatal(result)
	}
	previous := embeddingNamespace(p)
	p.EmbeddingDimensions = 3
	if previous == embeddingNamespace(p) {
		t.Fatal("dimension change reused old vector namespace")
	}
	if _, err := NewCompatibleProvider().Embed(context.Background(), p, []string{"first"}); err == nil {
		t.Fatal("unexpected dimension accepted")
	}
}

func TestVolcengineThinkingStructuredRerankAndImageEditing(t *testing.T) {
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Error(err)
		}
		if r.URL.Path == "/images/generations" {
			var images []string
			if json.Unmarshal(input["image"], &images) != nil || len(images) != 1 || !strings.HasPrefix(images[0], "data:image/png;base64,") {
				t.Error("editing requires JSON reference images")
			}
			if input["n"] != nil || input["sequential_image_generation"] != nil {
				t.Error("OpenAI-only image count leaked into Ark")
			}
			writeJSON(w, 200, map[string]any{"data": []map[string]string{{"b64_json": testPixel}}})
			return
		}
		if string(input["thinking"]) != `{"type":"disabled"}` || string(input["response_format"]) != `{"type":"json_object"}` {
			t.Error("structured request did not disable thinking", input)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"{\\\"scores\\\":[0.9,0.1]}\"}}]}\n\ndata: [DONE]\n\n")
	}))
	defer remote.Close()
	p := Profile{Adapter: "volcengine_ark", BaseURL: remote.URL, Model: "pro", Thinking: "enabled", ContextWindow: 32768, MaxOutputTokens: 8192}
	scores, err := NewCompatibleProvider().Rerank(context.Background(), p, "query", []string{"first", "second"})
	if err != nil || !reflect.DeepEqual(scores, []float64{.9, .1}) {
		t.Fatal(scores, err)
	}
	p.Model = "seedream"
	p.ImageSize = "2048x2048"
	images, err := NewCompatibleProvider().GenerateImages(context.Background(), p, "edit", []ImageInput{{ContentType: "image/png", Data: testPixel}})
	if err != nil || len(images) != 1 {
		t.Fatal(images, err)
	}
}

func TestVolcengineSpeechNativeAuthJSONLAndIncompleteStreams(t *testing.T) {
	var incomplete atomic.Bool
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != "voice-test-key" || r.Header.Get("Authorization") != "" {
			t.Error("wrong speech authentication")
		}
		if strings.Contains(r.URL.Path, "recognize") {
			if r.Header.Get("X-Api-Resource-Id") != "volc.bigasr.auc_turbo" {
				t.Error("missing ASR resource")
			}
			w.Header().Set("X-Api-Status-Code", "20000000")
			fmt.Fprint(w, `{"result":{"text":"记住我周五要开会"}}`)
			return
		}
		if !strings.HasSuffix(r.URL.Path, "/voice-id/streaming") {
			t.Error(r.URL.Path)
		}
		var request struct {
			OutputFormat struct {
				Format string `json:"format"`
			} `json:"output_format"`
		}
		_ = json.NewDecoder(r.Body).Decode(&request)
		data := []byte("ID3test-audio")
		if request.OutputFormat.Format == "pcm" {
			data = []byte{1, 0, 2, 0}
		}
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprint(w, "{\"event\":\"ready\"}\n{\"event\":\"audio\",\"audio\":\"")
		w.(http.Flusher).Flush()
		fmt.Fprintf(w, "%s\"}\n", base64.StdEncoding.EncodeToString(data))
		if !incomplete.Load() {
			fmt.Fprint(w, "{\"event\":\"final\",\"is_final\":true,\"reason\":\"TTS_STREAM_FINAL_REASON_CLOSED\"}\n")
		}
	}))
	defer remote.Close()
	provider := NewCompatibleProvider()
	provider.ResolveSecret = func(string) string { return "voice-test-key" }
	p := Profile{Adapter: "volcengine_asr", BaseURL: remote.URL, Model: "volc.bigasr.auc_turbo", APIKeyEnv: "PARTNER_MODEL_VOICE_TEST"}
	text, err := provider.Transcribe(context.Background(), p, []byte("test-audio"), "voice.wav")
	if err != nil || text != "记住我周五要开会" {
		t.Fatal(text, err)
	}
	if _, err := provider.Transcribe(context.Background(), p, []byte("test"), "voice.webm"); err != nil {
		t.Fatal("driver imposed a provider media whitelist", err)
	}
	p.Adapter = "volcengine_tts"
	p.Model = "doubao-seed-tts-3.0"
	p.Voice = "voice-id"
	p.ResponseFormat = "mp3"
	audio, mime, err := provider.Synthesize(context.Background(), p, "hello")
	if err != nil || mime != "audio/mpeg" || string(audio) != "ID3test-audio" {
		t.Fatal(mime, err)
	}
	p.ResponseFormat = "wav"
	audio, mime, err = provider.Synthesize(context.Background(), p, "hello")
	if err != nil || mime != "audio/wav" || binary.LittleEndian.Uint32(audio[24:]) != 24000 {
		t.Fatal(mime, err)
	}
	incomplete.Store(true)
	if _, _, err := provider.Synthesize(context.Background(), p, "hello"); err == nil {
		t.Fatal("truncated JSONL accepted as success")
	}
}

func TestStrongVolcenginePresetBacksUpOnceAndPreservesManualChanges(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	initial := DefaultSettings()
	initial.Profiles[0].BaseURL = "https://ark.cn-beijing.volces.com/api/v3"
	initial.Profiles[0].Model = "existing"
	initial.Profiles[0].APIKeyEnv = "PARTNER_MODEL_MY_ARK_KEY"
	if err := store.BootstrapCatalog(ctx, initial); err != nil {
		t.Fatal(err)
	}
	before, err := store.Catalog(ctx)
	if err != nil {
		t.Fatal(err)
	}
	applied, err := store.ApplyInitialModelPreset(ctx, VolcengineStrongPreset)
	if err != nil || !applied {
		t.Fatal(applied, err)
	}
	after, err := store.Catalog(ctx)
	if err != nil {
		t.Fatal(err)
	}
	settings := after.apply(DefaultSettings())
	if err := settings.Validate(); err != nil {
		t.Fatal(err)
	}
	if settings.Profile("image").Model != "doubao-seedream-5-5-261028" {
		t.Fatal("unavailable image model selected")
	}
	for _, role := range []string{"memory", "summary", "rerank"} {
		if settings.Profile(role).Model != "doubao-seed-2-1-pro-260915" {
			t.Fatalf("weak %s model", role)
		}
	}
	if settings.Profile("embedding").EmbeddingDimensions != 2048 || settings.Profile("memory").APIKeyEnv != "PARTNER_MODEL_MY_ARK_KEY" {
		t.Fatal("dimension or existing key was lost")
	}
	var raw []byte
	if err := store.db.QueryRow("SELECT previous_catalog FROM model_preset_history WHERE id=$1", VolcengineStrongPreset).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var backup ModelCatalog
	if json.Unmarshal(raw, &backup) != nil || backup.Revision != before.Revision || backup.Models[0].Model != "existing" {
		t.Fatal("missing original catalog backup")
	}
	after.Bindings["chat"] = ModelBinding{ModelID: "default"}
	if err := store.SaveCatalog(ctx, *after); err != nil {
		t.Fatal(err)
	}
	if applied, err := store.ApplyInitialModelPreset(ctx, VolcengineStrongPreset); err != nil || applied {
		t.Fatal(applied, err)
	}
	latest, _ := store.Catalog(ctx)
	if latest.Bindings["chat"].ModelID != "default" {
		t.Fatal("restart overwrote a manual model choice")
	}
	// An explicitly selected v2 may replace v1 once, with an independent backup.
	if applied, err := store.ApplyInitialModelPreset(ctx, VolcengineTaskPreset); err != nil || !applied {
		t.Fatal(applied, err)
	}
	latest, err = store.Catalog(ctx)
	if err != nil || latest.Bindings["memory"].ModelID != "volc-deepseek-v41" {
		t.Fatal("task-specific preset was not applied", err)
	}
	if err := store.db.QueryRow("SELECT previous_catalog FROM model_preset_history WHERE id=$1", VolcengineTaskPreset).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if json.Unmarshal(raw, &backup) != nil || backup.Bindings["chat"].ModelID != "default" {
		t.Fatal("v2 backup did not preserve the state immediately before upgrading")
	}
	latest.Bindings["memory"] = ModelBinding{ModelID: "volc-kimi-k31"}
	if err := store.SaveCatalog(ctx, *latest); err != nil {
		t.Fatal(err)
	}
	if applied, err := store.ApplyInitialModelPreset(ctx, VolcengineTaskPreset); err != nil || applied {
		t.Fatal(applied, err)
	}
	latest, _ = store.Catalog(ctx)
	if latest.Bindings["memory"].ModelID != "volc-kimi-k31" {
		t.Fatal("v2 restart overwrote a manual memory model selection")
	}
}

func TestVolcengineTaskCatalogUsesEvaluatedModelsAndKeepsAlternatives(t *testing.T) {
	initial := catalogFromSettings(DefaultSettings())
	initial.Endpoints[0].BaseURL = "https://ark.cn-beijing.volces.com/api/v3"
	initial.Endpoints[0].APIKeyEnv = "PARTNER_MODEL_EXISTING_KEY"
	catalog, err := VolcengineTaskCatalog(initial)
	if err != nil {
		t.Fatal(err)
	}
	settings := catalog.apply(DefaultSettings())
	for _, role := range []string{"memory", "summary", "tools", "vision", "rerank"} {
		p := settings.Profile(role)
		if p.Model != "deepseek-v4-1-flash-261017" || p.APIKeyEnv != "PARTNER_MODEL_EXISTING_KEY" || p.Thinking != "disabled" {
			t.Fatalf("unexpected %s profile: %s / %s", role, p.Model, p.APIKeyEnv)
		}
	}
	if settings.Profile("chat").Model != "doubao-seed-character-260628" || settings.Profile("chat").Temperature != .1 || settings.Profile("embedding").EmbeddingDimensions != 2048 || settings.Profile("memory").MaxOutputTokens != 8192 || settings.Profile("summary").MaxOutputTokens != 4096 {
		t.Fatal("role-specific model or output budget lost")
	}
	for _, p := range catalog.Models {
		if p.ID == "volc-kimi-k31" && p.Temperature != .6 {
			t.Fatal("Kimi requires temperature 0.6")
		}
	}
	if _, err := VolcengineTaskCatalog(ModelCatalog{}); err != nil {
		t.Fatal("fresh installations must also be supported", err)
	}
}

func TestStreamingCatalogPreservesExistingModelsAndManualChoices(t *testing.T) {
	catalog, err := VolcengineTaskCatalog(ModelCatalog{})
	if err != nil {
		t.Fatal(err)
	}
	catalog.Bindings["memory"] = ModelBinding{ModelID: "volc-kimi-k31"}
	for i := range catalog.Models {
		if catalog.Models[i].ID == "volc-character" {
			catalog.Models[i].Temperature = .4
		}
	}
	result, err := VolcengineStreamingCatalog(catalog)
	if err != nil {
		t.Fatal(err)
	}
	settings := result.apply(DefaultSettings())
	if settings.Profile("memory").Model != "kimi-k3-1-pro-261024" || settings.Profile("chat").Temperature != .4 {
		t.Fatal("streaming upgrade replaced a manual choice")
	}
	if settings.Profile("realtime_stt").Model != "seed-asr-realtime-2.0" || !settings.Profile("realtime_tts").Supports("tts_stream") || settings.Profile("stt").Adapter != "volcengine_asr" {
		t.Fatal("streaming roles must be independent of message-box speech")
	}
}
