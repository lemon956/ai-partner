package companion

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGatewayValidationRejectsConfigInjectionAndBuildsAccessURLs(t *testing.T) {
	for _, g := range []GatewayOptions{{Host: "x\n{ admin off }"}, {Upstream: "https://bad.example"}, {Upstream: "host:8000 {"}, {Mode: "public_https", Host: "192.0.2.2"}, {Host: "0.0.0.0"}, {HTTPPort: 8000, HTTPSPort: 8000}} {
		if err := g.Validate(); err == nil {
			t.Fatal("invalid configuration accepted", g)
		}
	}
	g := GatewayOptions{Mode: "local_ca", Host: "2001:db8::1", HTTPPort: 8080, HTTPSPort: 9443, RedirectHTTP: true}
	config, err := renderGateway(g)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(config, "tls internal") || !strings.Contains(config, "redir https://[2001:db8::1]:9443{uri} 308") {
		t.Fatal(config)
	}
	g = GatewayOptions{Mode: "public_https", Host: "partner.example.com", HTTPPort: 80, HTTPSPort: 443}
	if g.publicURL() != "https://partner.example.com" {
		t.Fatal(g.publicURL())
	}
}

func TestGatewayAppliesOnlySavedConfigAndUpdatesAccessAfterAcknowledgement(t *testing.T) {
	manager := testManager(t)
	var loaded string
	var loads int
	reject := false
	var rollback bool
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"apps":{}}`))
			return
		}
		loads++
		if r.Header.Get("Content-Type") == "application/json" {
			rollback = true
			w.WriteHeader(200)
			return
		}
		if reject {
			http.Error(w, "sensitive-provider-error", 400)
			return
		}
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(r.Body)
		loaded = buf.String()
		w.WriteHeader(200)
	}))
	defer remote.Close()
	t.Setenv("PARTNER_GATEWAY_ADMIN_URL", remote.URL)
	s, client := testServer(t, fixtureProvider(), "")
	s.Manager = manager
	snap := manager.Snapshot()
	snap.Runtime.Server.Gateway = GatewayOptions{Mode: "local_ca", Host: "192.0.2.10", HTTPPort: 8080, HTTPSPort: 9443, Upstream: "partner:8000", RedirectHTTP: true}
	if err := manager.Update(AdminUpdate{Revision: snap.Revision, Runtime: snap.Runtime, Settings: snap.Settings}); err != nil {
		t.Fatal(err)
	}
	snap = manager.Snapshot()
	client.request("POST", "/api/admin/gateway/apply", map[string]string{"revision": "stale"}, 409)
	if loads != 0 {
		t.Fatal("stale request changed gateway")
	}
	client.request("POST", "/api/admin/gateway/apply", map[string]string{"revision": snap.Revision}, 200)
	if !strings.Contains(loaded, "tls internal") || s.accessOptions().HTTPSURL != "https://192.0.2.10:9443" {
		t.Fatal("published gateway did not become active")
	}
	before, _ := os.ReadFile(manager.path + ".gateway.json")
	reject = true
	data := client.request("POST", "/api/admin/gateway/apply", map[string]string{"revision": snap.Revision}, 502)
	after, _ := os.ReadFile(manager.path + ".gateway.json")
	if !rollback || !bytes.Equal(before, after) || strings.Contains(string(data), "sensitive-provider-error") {
		t.Fatal("failed publication was not safely restored", string(data))
	}
	// Draft-only changes must never overwrite the applied access entry.
	snap.Runtime.Server.Gateway.Host = "192.0.2.11"
	if err := manager.Update(AdminUpdate{Revision: snap.Revision, Runtime: snap.Runtime, Settings: snap.Settings}); err != nil {
		t.Fatal(err)
	}
	if s.accessOptions().HTTPSURL != "https://192.0.2.10:9443" {
		t.Fatal("unpublished draft became active")
	}
	t.Setenv("PARTNER_PUBLIC_URL", "https://deployment.example.com")
	s.Config.Access = AccessOptions{Mode: "public_https", HTTPSURL: "https://deployment.example.com"}
	if s.accessOptions().HTTPSURL != "https://deployment.example.com" {
		t.Fatal("deployment override was ignored")
	}
	client.request("POST", "/api/admin/gateway/apply", map[string]string{"revision": manager.Snapshot().Revision}, 422)
	if err := s.Store.SaveSettings(context.Background(), DefaultSettings()); err != nil {
		t.Fatal(err)
	}
}

func TestGatewayBundleIsRedactedAndPortChangesRequireDeployment(t *testing.T) {
	s, client := testServer(t, fixtureProvider(), "")
	s.Manager = testManager(t)
	g := GatewayOptions{Mode: "http", Upstream: "partner:8000", HTTPPort: 80, HTTPSPort: 443}
	raw := client.request("POST", "/api/admin/gateway/bundle", g, 200)
	archive, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil || len(archive.File) != 3 {
		t.Fatal("invalid deployment bundle", err)
	}
	snap := s.Manager.Snapshot()
	snap.Runtime.Server.Gateway = g
	if err := s.Manager.Update(AdminUpdate{Revision: snap.Revision, Runtime: snap.Runtime, Settings: snap.Settings}); err != nil {
		t.Fatal(err)
	}
	client.request("POST", "/api/admin/gateway/apply", map[string]string{"revision": s.Manager.Snapshot().Revision}, 409)
	request := httptest.NewRequest("POST", "https://admin.example/api/admin/gateway/preview", strings.NewReader(`{}`))
	request.RemoteAddr = "192.0.2.3:1234"
	s.Config.AccessToken = "owner"
	w := httptest.NewRecorder()
	s.ServeHTTP(w, request)
	if w.Code != 401 {
		t.Fatal("gateway APIs require admin authorization", w.Code)
	}
}

func TestGatewayCaddyAcceptsAllGeneratedModes(t *testing.T) {
	binary := os.Getenv("PARTNER_TEST_CADDY_BIN")
	if binary == "" {
		t.Skip("set PARTNER_TEST_CADDY_BIN for official Caddy validation")
	}
	for _, mode := range []string{"http", "local_ca", "public_https"} {
		t.Run(mode, func(t *testing.T) {
			g := GatewayOptions{Mode: mode, Host: "partner.example.com", RedirectHTTP: true}
			config, err := renderGateway(g)
			if err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(t.TempDir(), "Caddyfile")
			if err = os.WriteFile(file, []byte(config), 0600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(binary, "adapt", "--config", file, "--adapter", "caddyfile", "--validate")
			cmd.Env = append(os.Environ(), "XDG_DATA_HOME="+t.TempDir(), "XDG_CONFIG_HOME="+t.TempDir())
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			output, err := cmd.Output()
			if err != nil {
				t.Fatal("Caddy rejected generated configuration", err, string(output), stderr.String())
			}
			start := bytes.IndexByte(output, '{')
			end := bytes.LastIndexByte(output, '}')
			if start < 0 || end < start || !json.Valid(output[start:end+1]) {
				t.Fatal("expected Caddy native config output")
			}
		})
	}
}
