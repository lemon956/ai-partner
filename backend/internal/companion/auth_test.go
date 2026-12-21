package companion

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSessionStoreFailureIsRetryableNotUnauthorized(t *testing.T) {
	// A closed pool reproduces a storage outage without requiring PostgreSQL.
	db, err := sql.Open("pgx", "postgresql://p0@127.0.0.1:1/p0?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	app := NewServer(&Store{db: db}, nil, Config{AccessToken: "p0-owner"})
	for _, tc := range []struct {
		method, path, token string
		status              int
	}{
		{"GET", "/api/settings", "ps_" + strings.Repeat("a", 64), 503},
		{"POST", "/api/auth/session", "ps_" + strings.Repeat("a", 64), 503},
		{"POST", "/api/auth/session", "p0-owner", 503},
		{"GET", "/api/settings", "wrong", 401},
		{"POST", "/api/auth/session", "wrong", 401},
	} {
		t.Run(tc.method+tc.path+tc.token[:3], func(t *testing.T) {
			r := httptest.NewRequest(tc.method, "http://localhost"+tc.path, strings.NewReader(`{"mode":"browser"}`))
			// The JSON endpoint now requires an explicit JSON media type.
			r.Header.Set("Content-Type", "application/json")
			if tc.method == "GET" {
				r.AddCookie(&http.Cookie{Name: sessionCookie, Value: tc.token})
			} else {
				r.Header.Set("Authorization", "Bearer "+tc.token)
			}
			w := httptest.NewRecorder()
			app.ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Fatalf("got %d: %s", w.Code, w.Body.String())
			}
			if w.Header().Get("Set-Cookie") != "" {
				t.Fatal("failed request must not replace or revoke the session")
			}
			if tc.status == 503 && (w.Header().Get("Retry-After") != "3" || !strings.Contains(w.Body.String(), sessionStoreUnavailable)) {
				t.Fatal("missing retryable storage error", w.Body.String())
			}
		})
	}
}

func TestBrowserSessionIsClientScopedRevocableAndRootNotExposed(t *testing.T) {
	store := testStore(t)
	app := NewServer(store, nil, Config{AccessToken: "owner-test-only"})
	server := httptest.NewServer(app)
	defer server.Close()
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	request := func(method, path, token, origin string, body any) *http.Response {
		raw, _ := json.Marshal(body)
		req, _ := http.NewRequest(method, server.URL+path, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		response, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return response
	}
	bad := request("POST", "/api/auth/session", "wrong", "", map[string]string{"mode": "browser"})
	if bad.StatusCode != 401 {
		t.Fatal(bad.StatusCode)
	}
	bad.Body.Close()
	csrf := request("POST", "/api/auth/session", "owner-test-only", "https://untrusted.example", map[string]string{"mode": "browser"})
	if csrf.StatusCode != 403 {
		t.Fatal(csrf.StatusCode)
	}
	csrf.Body.Close()
	response := request("POST", "/api/auth/session", "owner-test-only", "", map[string]string{"mode": "browser"})
	raw, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if response.StatusCode != 200 || strings.Contains(string(raw), "ps_") || strings.Contains(string(raw), "owner-test-only") {
		t.Fatal(response.StatusCode, string(raw))
	}
	cookies := response.Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode || cookies[0].MaxAge < 86400 {
		t.Fatal("invalid session cookie", cookies)
	}
	for _, path := range []string{"/api/settings", "/api/conversations"} {
		response = request("GET", path, "", "", nil)
		if response.StatusCode != 200 {
			t.Fatal("cookie not shared", path, response.StatusCode)
		}
		response.Body.Close()
	}
	response = request("GET", "/api/admin/catalog", "", "", nil)
	if response.StatusCode != 403 {
		t.Fatal("client cookie could manage backend", response.StatusCode)
	}
	response.Body.Close()
	var stored string
	if err := store.db.QueryRowContext(context.Background(), "SELECT token_hash FROM auth_sessions LIMIT 1").Scan(&stored); err != nil || stored == cookies[0].Value || stored == "owner-test-only" {
		t.Fatal("session not hashed", err)
	}
	response = request("DELETE", "/api/auth/session", "", "", nil)
	if response.StatusCode != 204 {
		t.Fatal(response.StatusCode)
	}
	response.Body.Close()
	req, _ := http.NewRequest("GET", server.URL+"/api/settings", nil)
	req.AddCookie(cookies[0])
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != 401 {
		t.Fatal("logout did not revoke copied cookie", response.StatusCode)
	}
}

func TestDeviceSessionsExpireRotateAndBridgeOnlyOnce(t *testing.T) {
	store := testStore(t)
	server := httptest.NewServer(NewServer(store, nil, Config{AccessToken: "device-owner"}))
	defer server.Close()
	client := testClient{t: t, url: server.URL, token: "device-owner"}
	var login struct {
		Token string `json:"token"`
	}
	login = decoded[struct {
		Token string `json:"token"`
	}](t, client.request("POST", "/api/auth/session", map[string]string{"mode": "device"}, 200))
	if !strings.HasPrefix(login.Token, "ps_") || len(login.Token) != 67 {
		t.Fatal("no device credential")
	}
	client.token = login.Token
	client.request("GET", "/api/settings", nil, 200)
	client.request("POST", "/api/auth/bridge", nil, 403)
	ownerClient := client
	ownerClient.token = "device-owner"
	ownerClient.request("POST", "/api/auth/bridge", nil, 403)
	ownerClient = ownerClient.withAdmin(store)
	bridge := decoded[map[string]string](t, ownerClient.request("POST", "/api/auth/bridge", nil, 200))["ticket"]
	bridgeClient := testClient{t: t, url: server.URL, token: bridge}
	bridgeClient.request("GET", "/api/settings", nil, 401)
	bridgeClient.request("POST", "/api/auth/session", map[string]string{"mode": "admin"}, 401)
	bridgeClient.request("POST", "/api/admin/auth/session", map[string]string{"mode": "admin"}, 401)
	bridgeClient.request("POST", "/api/auth/session", map[string]string{"mode": "browser"}, 200)
	bridgeClient.request("POST", "/api/auth/session", map[string]string{"mode": "browser"}, 401)
	client.request("GET", "/api/settings", nil, 200) // Opening admin does not revoke the native device.
	rotated := httptest.NewServer(NewServer(store, nil, Config{AccessToken: "rotated-owner"}))
	defer rotated.Close()
	other := testClient{t: t, url: rotated.URL, token: login.Token}
	other.request("GET", "/api/settings", nil, 401)
	if _, err := store.db.Exec("UPDATE auth_sessions SET expires_at=now()-interval '1 second' WHERE token_hash=$1", digest([]byte(login.Token))); err != nil {
		t.Fatal(err)
	}
	client.request("GET", "/api/settings", nil, 401)
	client.request("DELETE", "/api/auth/session", nil, 204)
}
