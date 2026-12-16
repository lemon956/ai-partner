package companion

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Explicit opt-in fixture: real admin APIs, file manager and isolated PostgreSQL,
// with synthetic model-directory and biography-generation providers only.
func TestArkBiographyBrowserFixture(t *testing.T) {
	if os.Getenv("PARTNER_ARK_BIO_BROWSER") != "1" {
		t.Skip("opt-in browser fixture")
	}
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fixture-only-key" {
			http.Error(w, "fixture auth", 403)
			return
		}
		writeJSON(w, 200, map[string]any{"data": []any{
			map[string]any{"id": "existing-text", "name": "已有文字模型", "status": "Published", "api_supported": map[string]bool{"chat_completions": true}},
			map[string]any{"id": "fixture-new-text", "name": "示例文字与视觉模型", "status": "Published", "api_supported": map[string]bool{"chat_completions": true}, "modalities": map[string]any{"input_modalities": []string{"text", "image"}}, "context_window": 131072},
			map[string]any{"id": "fixture-new-image", "name": "示例图片模型", "status": "Published", "api_supported": map[string]bool{"images_generations": true}},
			map[string]any{"id": "fixture-video", "name": "示例视频模型", "api_supported": map[string]bool{"videos_generations": true}},
		}})
	}))
	defer remote.Close()
	t.Setenv("PARTNER_MODEL_ARK_FIXTURE", "fixture-only-key")
	manager := testManager(t)
	snap := manager.Snapshot()
	settings := snap.Settings
	settings.Endpoints = []ModelEndpoint{{ID: "ark-fixture", Name: "火山方舟 · 合成数据", Adapter: "volcengine_ark", BaseURL: remote.URL + "/api/v3", APIKeyEnv: "PARTNER_MODEL_ARK_FIXTURE", Enabled: true}}
	settings.Profiles[0].EndpointID = "ark-fixture"
	settings.Profiles[0].Model = "existing-text"
	settings.Profiles[0].Name = "已有文字模型"
	if err := manager.UpdateSettings(settings, snap.Revision); err != nil {
		t.Fatal(err)
	}
	store := testStore(t)
	if err := store.BootstrapCatalog(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	html, err := os.ReadFile(filepath.Join(root, "admin/dist/index.html"))
	if err != nil {
		t.Fatal(err)
	}
	html = []byte(strings.Replace(string(html), "<body>", `<body><div style="padding:10px;text-align:center;background:#fff2cc">本地验收 · 合成模型与生平 · 不连接正式服务</div>`, 1))
	if err = os.WriteFile(filepath.Join(dir, "index.html"), html, 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink(filepath.Join(root, "admin/dist/assets"), filepath.Join(dir, "assets")); err != nil {
		t.Fatal(err)
	}
	provider := providerFunc(func(ctx context.Context, p Profile, messages []ModelMessage, emit func(string) error) error {
		if messages[0].Content != biographyGenerationPrompt {
			return fixtureProvider().Stream(ctx, p, messages, emit)
		}
		var input struct {
			Variant int `json:"variant"`
		}
		_ = json.Unmarshal([]byte(messages[1].Content), &input)
		name := fmt.Sprintf("林舟%d", input.Variant)
		return emit(string(mustJSON(map[string]any{"profiles": []any{map[string]any{"title": fmt.Sprintf("海边插画师 %d", input.Variant), "content": biographyTestContent(name)}}})))
	})
	s := NewServer(store, provider, Config{AdminDir: dir, FrontendDir: filepath.Join(root, "frontend/dist"), ListenAddr: "127.0.0.1:38432"})
	s.Manager = manager
	listener, err := net.Listen("tcp", "127.0.0.1:38432")
	if err != nil {
		t.Fatal(err)
	}
	stop := make(chan struct{}, 1)
	s.mux.HandleFunc("POST /__fixture_stop", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(204)
		select {
		case stop <- struct{}{}:
		default:
		}
	})
	host := &http.Server{Handler: s}
	go host.Serve(listener)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = host.Shutdown(ctx)
		_ = s.Shutdown(ctx)
	})
	fmt.Println("ARK_BIO_FIXTURE_READY http://127.0.0.1:38432/admin/")
	select {
	case <-stop:
	case <-time.After(25 * time.Minute):
		t.Error("fixture timeout")
	}
}
