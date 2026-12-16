package companion

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDesktopAdminAndRetiredMobileRoutes(t *testing.T) {
	desktop, admin := t.TempDir(), t.TempDir()
	for dir, content := range map[string]string{desktop: "desktop-app", admin: "admin-app"} {
		if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "asset.js"), []byte(content+"-asset"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	handler := frontendHandler(Config{FrontendDir: desktop, AdminDir: admin})
	for _, test := range []struct {
		path, want string
		status     int
	}{
		{"/", "desktop-app", 200}, {"/admin", "/admin/", 307}, {"/admin/", "admin-app", 200}, {"/admin/asset.js", "admin-app-asset", 200}, {"/admin/missing.js", "", 404}, {"/settings", "desktop-app", 200}, {"/agenda", "desktop-app", 200}, {"/agenda/", "desktop-app", 200}, {"/memories", "desktop-app", 200},
		{"/asset.js", "desktop-app-asset", 200}, {"/client/", "已退役", 410}, {"/client/asset.js", "已退役", 410},
		{"/client?preview=1", "已退役", 410}, {"/api/absent", "接口不存在", 404}, {"/missing.js", "", 404}, {"/client/missing.js", "已退役", 410},
	} {
		t.Run(test.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest("GET", test.path, nil))
			if response.Code != test.status || !strings.Contains(response.Body.String(), test.want) {
				t.Fatalf("got %d %s", response.Code, response.Body.String())
			}
		})
	}
	// Old bundled mobile assets must not leak through the desktop handler when disabled.
	if err := os.Mkdir(filepath.Join(desktop, "client"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(desktop, "client", "index.html"), []byte("stale-mobile"), 0600); err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	frontendHandler(Config{FrontendDir: desktop}).ServeHTTP(response, httptest.NewRequest("GET", "/client/", nil))
	if response.Code != 410 {
		t.Fatal("disabled mobile app was served from the desktop build")
	}
}

func TestLegacyMobileConfigurationLoadsAndIsRemovedFromExport(t *testing.T) {
	raw, err := encodeDocument(DefaultDocument(DefaultSettings()))
	if err != nil {
		t.Fatal(err)
	}
	raw = []byte(strings.Replace(string(raw), "server:", "server:\n  mobile_dir: removed/bundle", 1))
	document, err := decodeDocument(raw, DefaultSettings())
	if err != nil {
		t.Fatal("existing deployments must still load", err)
	}
	exported, err := encodeDocument(document)
	if err != nil || strings.Contains(string(exported), "mobile_dir") {
		t.Fatal("retired field was exported", err)
	}
}
