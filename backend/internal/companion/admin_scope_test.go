package companion

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// 升级管理认证时保留普通客户端的登录状态，同时使旧管理入口的临时授权失效。
func TestAdminMigrationPreservesClientsAndRevokesOldBridgeTickets(t *testing.T) {
	store := testStore(t)
	app := NewServer(store, fixtureProvider(), Config{AccessToken: "migration-owner"})
	// Recreate the v8 authentication boundary in this disposable test schema.
	if _, err := store.db.Exec(`DELETE FROM schema_migrations WHERE version>=9;
		ALTER TABLE auth_sessions DROP CONSTRAINT auth_sessions_kind_check;
		ALTER TABLE auth_sessions ADD CONSTRAINT auth_sessions_kind_check CHECK(kind IN ('browser','device','bridge'))`); err != nil {
		t.Fatal(err)
	}
	tokens := map[string]string{"browser": "ps_" + strings.Repeat("a", 64), "device": "ps_" + strings.Repeat("b", 64), "bridge": "pb_" + strings.Repeat("c", 64)}
	for kind, token := range tokens {
		if _, err := store.db.Exec("INSERT INTO auth_sessions(token_hash,owner_hash,kind,expires_at) VALUES($1,$2,$3,now()+interval '1 day')", digest([]byte(token)), app.ownerHash(), kind); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		if err := store.migrate(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	for _, kind := range []string{"browser", "device"} {
		if valid, err := app.validCredential(context.Background(), tokens[kind]); err != nil || !valid {
			t.Fatalf("upgrade revoked %s: %v", kind, err)
		}
		if valid, err := app.validAdminCredential(context.Background(), tokens[kind]); err != nil || valid {
			t.Fatalf("upgrade elevated %s: %v", kind, err)
		}
	}
	var count int
	if err := store.db.QueryRow("SELECT count(*) FROM auth_sessions WHERE kind='bridge'").Scan(&count); err != nil || count != 0 {
		t.Fatalf("old bridge survived upgrade: %d, %v", count, err)
	}
	if _, err := store.db.Exec("INSERT INTO auth_sessions(token_hash,owner_hash,kind,expires_at) VALUES($1,$2,'admin',now()+interval '1 day')", digest([]byte("new-admin")), app.ownerHash()); err != nil {
		t.Fatal("upgrade did not enable independent admin sessions", err)
	}
}

// 同一浏览器可以同时拥有两种会话，登录后台不能提升普通客户端权限，两边注销也应互不影响。
func TestAdminLoginDoesNotElevateClientSessionsAndLogoutsAreSeparate(t *testing.T) {
	store := testStore(t)
	app := NewServer(store, fixtureProvider(), Config{AccessToken: "isolated-admin-owner"})
	call := func(method, path, token, body string, cookies []*http.Cookie, management bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "https://admin.example"+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		if management {
			r.Header.Set("X-Partner-Client", "admin")
		}
		for _, cookie := range cookies {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		app.ServeHTTP(w, r)
		return w
	}
	clientLogin := call("POST", "/api/auth/session", "isolated-admin-owner", `{"mode":"browser"}`, nil, false)
	if clientLogin.Code != 200 {
		t.Fatal(clientLogin.Body.String())
	}
	clientCookies := clientLogin.Result().Cookies()
	deviceLogin := call("POST", "/api/auth/session", "isolated-admin-owner", `{"mode":"device"}`, nil, false)
	var device map[string]string
	_ = json.Unmarshal(deviceLogin.Body.Bytes(), &device)
	for _, request := range []struct{ method, path, body string }{
		{"GET", "/api/admin/traces", ""}, {"GET", "/api/admin/traces/" + identifier(), ""},
		{"GET", "/api/admin/catalog", ""}, {"GET", "/api/admin/config", ""}, {"PUT", "/api/settings", "{}"}, {"POST", "/api/auth/bridge", "{}"},
	} {
		for _, token := range []string{"", device["token"]} {
			response := call(request.method, request.path, token, request.body, clientCookies, false)
			if response.Code != 403 {
				t.Fatalf("client escaped scope: %s %s: %d %s", request.method, request.path, response.Code, response.Body.String())
			}
		}
	}
	for _, path := range []string{"/api/auth/session", "/api/admin/auth/session"} {
		response := call("POST", path, device["token"], `{"mode":"admin"}`, nil, false)
		if response.Code != 401 {
			t.Fatal("device could escalate via mode", response.Code, response.Body.String())
		}
	}
	if err := store.syncAdminAccount(context.Background(), adminConfig{Username: "test-user", Password: "test account password 123"}, app.Config.AccessToken); err != nil {
		t.Fatal(err)
	}
	adminLogin := call("POST", "/api/admin/auth/session", "", `{"username":"test-user","password":"test account password 123"}`, nil, false)
	if adminLogin.Code != 200 || strings.Contains(adminLogin.Body.String(), "pa_") {
		t.Fatal("admin credential exposed or login failed", adminLogin.Body.String())
	}
	adminCookies := adminLogin.Result().Cookies()
	if len(adminCookies) != 1 || adminCookies[0].Name != adminSessionCookie || !adminCookies[0].HttpOnly {
		t.Fatal("missing separate admin cookie")
	}
	both := append(append([]*http.Cookie{}, clientCookies...), adminCookies...)
	if response := call("GET", "/api/admin/catalog", "", "", both, true); response.Code != 200 {
		t.Fatal("admin could not access catalog", response.Body.String())
	}
	if response := call("GET", "/api/settings", "", "", adminCookies, false); response.Code != 401 {
		t.Fatal("admin session silently logged into client", response.Code)
	}
	if response := call("GET", "/api/settings", "", "", adminCookies, true); response.Code != 200 {
		t.Fatal("admin could not read effective settings", response.Code)
	}
	if response := call("DELETE", "/api/auth/session", "", "", both, false); response.Code != 204 {
		t.Fatal(response.Body.String())
	}
	if response := call("GET", "/api/settings", "", "", clientCookies, false); response.Code != 401 {
		t.Fatal("client not revoked")
	}
	if response := call("GET", "/api/admin/catalog", "", "", adminCookies, true); response.Code != 200 {
		t.Fatal("client logout revoked admin")
	}
	if response := call("DELETE", "/api/admin/auth/session", "", "", adminCookies, true); response.Code != 204 {
		t.Fatal("admin logout failed")
	}
	if response := call("GET", "/api/admin/catalog", "", "", adminCookies, true); response.Code != 401 {
		t.Fatal("admin session not revoked")
	}
	if response := call("GET", "/api/settings", device["token"], "", nil, false); response.Code != 200 {
		t.Fatal("admin logout revoked native device")
	}
}
