package companion

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const adminLoginPath = "/api/admin/auth/session"

func accountRequest(s *Server, method, target, body string, cookie *http.Cookie, token string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.RemoteAddr = "127.0.0.1:51400"
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	if cookie != nil {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

func TestRemoteAdminRequiresHTTPS(t *testing.T) {
	s := NewServer(nil, nil, Config{AccessToken: "client-only"})
	r := httptest.NewRequest("POST", "http://192.168.1.23"+adminLoginPath, strings.NewReader("{}"))
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Code != 403 || !strings.Contains(w.Body.String(), "HTTPS") {
		t.Fatal(w.Code, w.Body)
	}
	r.Header.Set("X-Forwarded-Proto", "https")
	if adminTransportAllowed(r) {
		t.Fatal("untrusted forwarding header accepted")
	}
	r.RemoteAddr = "172.20.0.2:45001"
	if !adminTransportAllowed(r) {
		t.Fatal("local TLS proxy rejected")
	}
	for _, addr := range []string{"http://localhost:8000", "http://127.0.0.1:8000", "http://[::1]:8000", "https://example.org"} {
		local := httptest.NewRequest("GET", addr, nil)
		local.RemoteAddr = "127.0.0.1:10000"
		if !adminTransportAllowed(local) {
			t.Fatal(addr)
		}
	}
}

func TestAdminSetupResetAndSessionIsolation(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	s := NewServer(store, nil, Config{AccessToken: "client-only"})
	const base = "https://partner.example"
	const body = `{"username":"operator","password":"a long test-only phrase!"}`
	call := func(method, path, body string, cookie *http.Cookie, token string, want int) *httptest.ResponseRecorder {
		t.Helper()
		w := accountRequest(s, method, base+path, body, cookie, token)
		if w.Code != want {
			t.Fatalf("%s %s: want %d, got %d %s", method, path, want, w.Code, w.Body)
		}
		return w
	}
	old := "ps_" + strings.Repeat("a", 64)
	if _, err := store.db.Exec("INSERT INTO auth_sessions(token_hash,owner_hash,kind,expires_at) VALUES($1,$2,'admin',now()+interval '1 day')", digest([]byte(old)), s.ownerHash()); err != nil {
		t.Fatal(err)
	}
	call("GET", "/api/admin/catalog", "", &http.Cookie{Name: adminSessionCookie, Value: old}, "", 401)
	call("GET", "/api/admin/catalog", "", nil, "client-only", 403)
	call("POST", "/api/auth/session", `{"mode":"admin"}`, nil, "client-only", 401)
	call("POST", adminLoginPath, `{"mode":"admin"}`, nil, "client-only", 401)
	call("POST", adminLoginPath, body, nil, "", 409)
	if err := store.syncAdminAccount(ctx, adminConfig{Username: "operator", Password: "short"}, ""); err == nil {
		t.Fatal("weak password accepted")
	}
	pass := []byte("a long test-only phrase!")
	if err := store.syncAdminAccount(ctx, adminConfig{Username: "operator", Password: string(pass)}, ""); err != nil {
		t.Fatal(err)
	}
	var salt, hash []byte
	if err := store.db.QueryRow("SELECT salt,argon2id_v1 FROM admin_account").Scan(&salt, &hash); err != nil || len(salt) != 16 || len(hash) != 32 || bytes.Equal(hash, pass) {
		t.Fatal("password storage", err)
	}
	login := call("POST", adminLoginPath, body, nil, "", 200)
	cookies := login.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || !cookies[0].Secure || cookies[0].SameSite != http.SameSiteStrictMode || cookies[0].MaxAge > 43200 || cookies[0].MaxAge <= 0 || strings.Contains(login.Body.String(), cookies[0].Value) {
		t.Fatal("incorrect cookie or session returned in response")
	}
	cookie := cookies[0]
	s = NewServer(store, nil, s.Config)
	call("GET", "/api/admin/catalog", "", cookie, "", 200)
	call("GET", "/api/admin/catalog", "", nil, cookie.Value, 403)
	call("GET", "/api/settings", "", nil, cookie.Value, 401)
	if err := store.syncAdminAccount(ctx, adminConfig{Username: "operator", Password: string(pass)}, ""); err != nil {
		t.Fatal(err)
	}
	call("GET", "/api/admin/catalog", "", cookie, "", 200)
	pass = []byte("a different test-only phrase!")
	if err := store.syncAdminAccount(ctx, adminConfig{Username: "operator", Password: string(pass)}, ""); err != nil {
		t.Fatal(err)
	}
	var rotated []byte
	if err := store.db.QueryRow("SELECT salt FROM admin_account").Scan(&rotated); err != nil || bytes.Equal(salt, rotated) {
		t.Fatal("salt reused", err)
	}
	call("GET", "/api/admin/catalog", "", cookie, "", 401)
	s = NewServer(store, nil, Config{})
	if w := accountRequest(s, "GET", "http://localhost/api/admin/catalog", "", nil, ""); w.Code != 401 {
		t.Fatal("tokenless loopback bypass", w.Code)
	}
}

func TestAdminFailureCooldownPersists(t *testing.T) {
	store := testStore(t)
	if err := store.syncAdminAccount(context.Background(), adminConfig{Username: "operator", Password: "a long test-only phrase!"}, ""); err != nil {
		t.Fatal(err)
	}
	login := func(name, pw string) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]string{"username": name, "password": pw})
		return accountRequest(NewServer(store, nil, Config{AccessToken: "client"}), "POST", "https://admin.example"+adminLoginPath, string(body), nil, "")
	}
	first := login("unknown", "bad")
	if first.Code != 401 {
		t.Fatal(first.Code, first.Body)
	}
	for i := 2; i < 5; i++ {
		w := login("operator", "bad")
		if w.Code != 401 || w.Body.String() != first.Body.String() {
			t.Fatal(w.Code, w.Body)
		}
	}
	w := login("unknown", "bad")
	if w.Code != 429 || w.Header().Get("Retry-After") != "30" {
		t.Fatal(w.Code, w.Body)
	}
	if err := store.syncAdminAccount(context.Background(), adminConfig{Username: "operator", Password: "a long test-only phrase!"}, ""); err != nil {
		t.Fatal(err)
	}
	if w := login("operator", "a long test-only phrase!"); w.Code != 429 {
		t.Fatal(w.Code, w.Body)
	}
	if _, err := store.db.Exec("UPDATE admin_account SET retry_at=now()-interval '1 second'"); err != nil {
		t.Fatal(err)
	}
	if w := login("operator", "a long test-only phrase!"); w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	var n int
	if err := store.db.QueryRow("SELECT failures FROM admin_account").Scan(&n); err != nil || n != 0 {
		t.Fatal("failed attempts not reset", err)
	}
}
