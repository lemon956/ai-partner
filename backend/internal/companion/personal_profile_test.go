package companion

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"strings"
	"testing"
)

func TestPersonalProfileSync(t *testing.T) {
	for _, file := range []bool{false, true} {
		t.Run(map[bool]string{true: "file", false: "database"}[file], func(t *testing.T) {
			server, c := testServer(t, fixtureProvider(), "device-secret")
			if file {
				server.Manager = testManager(t)
			}
			url := "/api/me/profile"
			input := image.NewRGBA(image.Rect(0, 0, 600, 300))
			for y := 0; y < 300; y++ {
				for x := 150; x < 450; x++ {
					input.SetRGBA(x, y, color.RGBA{0, 125, 72, 255})
				}
			}
			var raw bytes.Buffer
			if err := png.Encode(&raw, input); err != nil {
				t.Fatal(err)
			}
			raw.WriteString("GPS fixture")
			before := decoded[personalProfile](t, c.request("GET", url, nil, 200))
			anon := c
			anon.token = ""
			anon.request("PATCH", url, map[string]string{"user_name": "无效"}, 401)
			for _, bad := range []map[string]string{
				{"user_avatar": "bad"}, {"user_avatar": base64.StdEncoding.EncodeToString([]byte("not an image"))},
				{"user_name": " "}, {"user_name": "a\nb"}, {"user_name": strings.Repeat("栖", 49)},
				{"user_name": "失效", "user_avatar": ""}, {"user_name": "越权", "persona": "bad"},
			} {
				c.request("PATCH", url, bad, 422)
			}
			avatar := decoded[personalProfile](t, c.request("PATCH", url, map[string]string{"user_avatar": base64.StdEncoding.EncodeToString(raw.Bytes())}, 200))
			data, err := base64.StdEncoding.DecodeString(avatar.Avatar)
			if err != nil || bytes.Contains(data, []byte("GPS fixture")) {
				t.Fatal("invalid avatar or unstripped metadata")
			}
			img, err := jpeg.Decode(bytes.NewReader(data))
			if err != nil || img.Bounds().Dx() != 256 || img.Bounds().Dy() != 256 {
				t.Fatal("invalid avatar dimensions")
			}
			_, green, _, _ := img.At(0, 0).RGBA()
			if green > 40000 {
				t.Fatal("center crop failed")
			}
			c.request("PATCH", url, map[string]string{"user_name": "  林初  ", "previous_name": before.Name}, 200)
			c.request("PATCH", url, map[string]string{"user_name": "过期", "previous_name": "未同步"}, 409)
			if file {
				cfg := decoded[AdminSnapshot](t, c.request("GET", "/api/admin/config", nil, 200))
				if cfg.Settings.UserName != "林初" {
					t.Fatal("mobile name not synced")
				}
				b, err := os.ReadFile(cfg.FilePath)
				if err != nil || bytes.Contains(b, []byte(avatar.Avatar)) {
					t.Fatal("avatar leaked to config")
				}
				cfg.Settings.UserName = "南风"
				c.request("PUT", "/api/admin/config", AdminUpdate{Revision: cfg.Revision, Settings: cfg.Settings, Runtime: cfg.Runtime}, 200)
				restarted, err := NewConfigManager(cfg.FilePath, DefaultSettings(), server.Config)
				if err != nil {
					t.Fatal(err)
				}
				server.Manager = restarted
			}
			identity := decoded[personalProfile](t, c.request("GET", "/api/me", nil, 200))
			if identity.Name != map[bool]string{true: "南风", false: "林初"}[file] || identity.Avatar != avatar.Avatar {
				t.Fatal("summary out of sync")
			}
			settings, err := server.currentSettings(context.Background())
			if err != nil || settings.UserName != identity.Name {
				t.Fatal("assistant settings out of sync")
			}
			cleared := decoded[personalProfile](t, c.request("PATCH", url, map[string]string{"user_avatar": ""}, 200))
			if cleared.Avatar != "" || cleared.Name != identity.Name {
				t.Fatal("reset changed name")
			}
		})
	}
}

func TestRobotNamesOverrideOnlyTheCurrentTurn(t *testing.T) {
	app, c := testServer(t, fixtureProvider(), "")
	app.Manager = testManager(t)
	save := func(cfg AdminSnapshot) {
		c.request("PUT", "/api/admin/config", AdminUpdate{Revision: cfg.Revision, Settings: cfg.Settings, Runtime: cfg.Runtime}, 200)
	}
	cfg := app.Manager.Snapshot()
	cfg.Settings.UserName = "青禾"
	cfg.Settings.Robots = []RobotProfile{{ID: "first", Name: "小芽", Enabled: true, UserName: "  小禾  "}, {ID: "second", Name: "林栖", Enabled: true}}
	save(cfg)
	ctx := context.Background()
	check := func(id, want string) {
		settings, err := app.currentSettings(ctx)
		if err != nil {
			t.Fatal(err)
		}
		v, err := app.companionSettings(ctx, id, settings)
		if err != nil || v.UserName != want {
			t.Fatalf("got %q want %q: %v", v.UserName, want, err)
		}
		msgs, _, err := BuildContext(ctx, app.Store, v, id, "你好")
		if err != nil || len(msgs) == 0 || !strings.Contains(msgs[0].Content, "用户称呼："+want+"。") {
			t.Fatalf("missing name in model context: %v", err)
		}
	}
	for _, kind := range []string{"chat", "call"} {
		create := func(id string) string {
			return decoded[Conversation](t, c.request("POST", "/api/conversations", map[string]string{"companion_id": id, "kind": kind}, 201)).ID
		}
		a, b := create("first"), create("second")
		check(a, "小禾")
		check(b, "青禾")
		c.request("PATCH", "/api/me/profile", map[string]string{"user_name": "阿青"}, 200)
		check(a, "小禾")
		check(b, "阿青")
		cfg = app.Manager.Snapshot()
		cfg.Settings.Robots[0].UserName = ""
		cfg.Settings.Robots[1].UserName = "同学"
		save(cfg)
		check(a, "阿青")
		check(b, "同学")
		cfg.Settings.Robots[0].UserName = "小禾"
		cfg.Settings.Robots[1].UserName = ""
		cfg.Settings.UserName = "青禾"
		cfg.Revision = app.Manager.Snapshot().Revision
		save(cfg)
	}
	for _, bad := range []string{"一\n二", strings.Repeat("栖", 49)} {
		cfg.Settings.Robots[0].UserName = bad
		if cfg.Settings.Validate() == nil {
			t.Fatal("invalid name accepted")
		}
	}
}
