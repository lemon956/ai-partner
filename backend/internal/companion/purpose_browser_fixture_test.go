package companion

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Explicit opt-in. This runs the real APIs and built UIs against an isolated
// PostgreSQL schema and synthetic providers, never production or a cloud model.
func TestPurposeBrowserFixture(t *testing.T) {
	if os.Getenv("PARTNER_PURPOSE_BROWSER") != "1" && os.Getenv("PARTNER_COMPANION_BROWSER") != "1" {
		t.Skip("opt-in browser fixture")
	}
	store := testStore(t)
	settings := purposeFixtureSettings(purposeFixtureRemote(t).URL)
	if os.Getenv("PARTNER_EXAM_BROWSER") == "1" {
		examFixture(t, store)
		var err error
		settings, err = store.Settings(context.Background())
		if err != nil {
			t.Fatal(err)
		}
	}
	companionMode := os.Getenv("PARTNER_COMPANION_BROWSER") == "1"
	if companionMode {
		settings.Biographies = companionFixtureSettings().Biographies
		settings.Tools.Enabled = true
		settings.Memory.Enabled = false
	}
	if e := store.SaveSettings(context.Background(), settings); e != nil {
		t.Fatal(e)
	}
	if e := store.BootstrapCatalog(context.Background(), settings); e != nil {
		t.Fatal(e)
	}
	manager := testManager(t)
	snap := manager.Snapshot()
	if e := manager.UpdateSettings(settings, snap.Revision); e != nil {
		t.Fatal(e)
	}
	root, e := filepath.Abs("../../..")
	if e != nil {
		t.Fatal(e)
	}
	provider := providerFunc(func(ctx context.Context, p Profile, m []ModelMessage, emit func(string) error) error {
		if companionMode && strings.HasPrefix(m[0].Content, toolPlannerPrompt) {
			var input struct {
				Client *ClientContext `json:"client_device"`
			}
			_ = json.Unmarshal([]byte(m[1].Content), &input)
			if input.Client != nil && input.Client.Permissions["calendar"].State != "granted" {
				return emit(`{"calls":[{"name":"device.request_permission","arguments":{"permission":"calendar","reason":"需要允许本机日历访问"}}]}`)
			}
			return emit(`{"calls":[]}`)
		}
		if companionMode && m[0].Content == replyMediaPrompt {
			return emit(`{"calls":[]}`)
		}
		if m[0].Content == replyMediaPrompt || (p.purpose == "tools" && m[0].Content == toolPlannerPrompt) {
			// Fixture markers control synthetic model decisions, not production routing.
			if strings.Contains(m[1].Content, "TEST-AUDIO-ONLY") {
				return emit(`{"calls":[],"reply":"speech"}`)
			}
			if strings.Contains(m[1].Content, "TEST-IMAGE-ONLY") {
				return emit(`{"calls":[{"name":"generate_image","user_requested":true,"arguments":{"prompt":"合成图片"}}]}`)
			}
			return emit(`{"calls":[{"name":"generate_image","user_requested":true,"arguments":{"prompt":"给用户一张盆栽图"}}],"reply":"text_speech"}`)
		}
		if p.purpose == "purpose_validation" {
			select {
			case <-time.After(700 * time.Millisecond):
			case <-ctx.Done():
				return ctx.Err()
			}
			return purposeFixtureText(ctx, p, m, emit)
		}
		if m[0].Content == memoryIntentPrompt {
			return emit(`{"action":"none","confidence":0.99}`)
		}
		if companionMode {
			if strings.Contains(m[0].Content, "你的名字是北屿") {
				return emit("北屿：我在听，今天想聊些什么？")
			}
			if strings.Contains(m[0].Content, "你的名字是青岚") {
				return emit("青岚：慢慢说，我在这里。")
			}
			return emit("栖伴：我在这里陪你。")
		}
		return emit("给你画了一盆青岚，也附上一段语音。愿今天的小小陪伴让你放松一点。")
	})
	listener, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	app := NewServer(store, provider, Config{ListenAddr: listener.Addr().String(), FrontendDir: filepath.Join(root, "frontend/dist"), AdminDir: filepath.Join(root, "admin/dist")})
	app.Manager = manager
	app.VoiceProvider = purposeVoice{asr: &purposeASR{final: true}}
	host := &http.Server{Handler: app, ReadHeaderTimeout: 5 * time.Second}
	go host.Serve(listener)
	stop := make(chan struct{}, 1)
	app.mux.HandleFunc("POST /__fixture_stop", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(204)
		select {
		case stop <- struct{}{}:
		default:
		}
	})
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = host.Shutdown(ctx)
		_ = app.Shutdown(ctx)
	})
	url := "http://" + listener.Addr().String()
	if e = os.WriteFile(filepath.Join(root, ".build/purpose-browser-url.txt"), []byte(url), 0600); e != nil {
		t.Fatal(e)
	}
	fmt.Println("PURPOSE_BROWSER_READY", url)
	select {
	case <-stop:
	case <-time.After(25 * time.Minute):
		t.Error("fixture timeout")
	}
}
