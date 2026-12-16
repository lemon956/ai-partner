package companion

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestImageGenerationPersistsAssistantImageOnlyTurn(t *testing.T) {
	store := testStore(t)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/chat/completions" {
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"不客气\"}}]}\n\ndata: [DONE]\n\n")
			return
		}
		if r.URL.Path != "/images/generations" {
			t.Error(r.URL.Path)
		}
		var v map[string]any
		_ = json.NewDecoder(r.Body).Decode(&v)
		if v["model"] != "image-fixture" || v["prompt"] != "画一棵树" {
			t.Error(v)
		}
		writeJSON(w, 200, map[string]any{"data": []map[string]string{{"b64_json": testPixel}}})
	}))
	defer upstream.Close()
	settings := DefaultSettings()
	settings.Profiles[0].BaseURL = upstream.URL
	settings.Profiles[0].Model = "text-fixture"
	settings.Profiles = append(settings.Profiles, Profile{ID: "image", Name: "图片模型", Adapter: "compatible", BaseURL: upstream.URL, Model: "image-fixture", Enabled: true, Capabilities: []string{"image"}, ContextWindow: 32768, MaxOutputTokens: 2048, ImageAPI: "images", ImageSize: "1024x1024"})
	settings.Bindings = map[string]ModelBinding{"image": {ModelID: "image"}}
	if err := settings.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveSettings(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
	app := httptest.NewServer(NewServer(store, NewCompatibleProvider(), Config{}))
	defer app.Close()
	client := testClient{t: t, url: app.URL}
	conv := decoded[Conversation](t, client.request("POST", "/api/conversations", nil, 201))
	result := client.request("POST", "/api/conversations/"+conv.ID+"/messages", map[string]any{"content": "画一棵树", "mode": "image"}, 200)
	if !strings.Contains(string(result), "event: image") || !strings.Contains(string(result), `"status":"completed"`) {
		t.Fatal(string(result))
	}
	messages, err := store.Messages(context.Background(), conv.ID)
	if err != nil || len(messages) != 2 || messages[1].Role != "assistant" || len(messages[1].Images) != 1 || messages[1].Images[0].Data != testPixel || messages[1].Content != "" || messages[1].Status != "completed" {
		t.Fatal(messages, err)
	}
	follow := client.request("POST", "/api/conversations/"+conv.ID+"/messages", map[string]any{"content": "谢谢"}, 200)
	if !strings.Contains(string(follow), `"status":"completed"`) {
		t.Fatal("text follow-up after generated image incorrectly required a vision model", string(follow))
	}

}
func TestMultimodalProviderStreamsTextAndImagesAndRejectsPrivateDownloads(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		data, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": map[string]any{"content": []map[string]any{{"type": "text", "text": "给你一张图"}, {"type": "image_url", "image_url": map[string]string{"url": "data:image/png;base64," + testPixel}}}}}}})
		fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", data)
	}))
	defer upstream.Close()
	p := NewCompatibleProvider()
	var text strings.Builder
	var images []ImageInput
	err := p.StreamMultimodal(context.Background(), Profile{BaseURL: upstream.URL, Model: "fixture"}, []ModelMessage{{Role: "user", Content: "图片"}}, func(delta ProviderDelta) error {
		text.WriteString(delta.Text)
		images = append(images, delta.Images...)
		return nil
	})
	if err != nil || text.String() != "给你一张图" || len(images) != 1 {
		t.Fatal(text.String(), images, err)
	}
	if _, err = resolveOutputImage(context.Background(), "https://127.0.0.1:38431/private"); err == nil {
		t.Fatal("private image URL accepted")
	}
	if _, err = resolveOutputImage(context.Background(), "data:image/png;base64,"+base64.StdEncoding.EncodeToString([]byte("not an image"))); err == nil {
		t.Fatal("fake image accepted")
	}
}
func TestImageEditingUsesAuthenticatedMultipartAndKeepsInputAndOutputSeparate(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/images/edits" || r.Header.Get("Authorization") != "Bearer image-key" {
			t.Error("bad image edit request")
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatal(err)
		}
		defer r.MultipartForm.RemoveAll()
		f, _, err := r.FormFile("image")
		if err != nil {
			t.Error("missing original image", err)
		} else {
			f.Close()
		}
		writeJSON(w, 200, map[string]any{"data": []map[string]string{{"b64_json": testPixel}}})
	}))
	defer upstream.Close()
	p := NewCompatibleProvider()
	p.ResolveSecret = func(string) string { return "image-key" }
	images, err := p.GenerateImages(context.Background(), Profile{BaseURL: upstream.URL, Model: "fixture", APIKeyEnv: "PARTNER_MODEL_FIXTURE", ImageSize: "1024x1024"}, "换成蓝色", []ImageInput{{Name: "input", ContentType: "image/png", Data: testPixel}})
	if err != nil || len(images) != 1 {
		t.Fatal(err)
	}
}

func TestStructuredTextCallsDoNotRequestImageModalities(t *testing.T) {
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["modalities"] != nil {
			t.Error("image generation leaked into memory/planning call")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"{}\"}}]}\n\ndata: [DONE]\n\n")
	}))
	defer remote.Close()
	profile := Profile{BaseURL: remote.URL, Model: "multimodal", Capabilities: []string{"chat", "vision", "image"}, ImageAPI: "chat"}
	if err := NewCompatibleProvider().Stream(context.Background(), profile, nil, func(string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if !profile.Supports("image") {
		t.Fatal("shared profile mutated")
	}
}
