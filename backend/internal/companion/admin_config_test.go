package companion

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"
)

// 管理员口令不应作为模型密钥被引用，也不能出现在供用户下载的配置中。
func TestAdminCredentialsDoNotReachModelSecretsOrAdminExports(t *testing.T) {
	m := testManager(t)
	const pw = "configuration sample secret!"
	hash, err := HashAdminPassword([]byte(pw))
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"password", "password_hash"} {
		value := pw
		if key == "password_hash" {
			value = hash
		}
		body := "version: 1\nadmin:\n  username: operator-unique\n  " + key + ": '" + value + "'\n"
		if err := os.WriteFile(m.path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		if err := m.Reload(m.Snapshot().Revision); err != nil {
			t.Fatal(err)
		}
		snapshot := m.Snapshot()
		if !strings.Contains(strings.Join(snapshot.PendingRestart, ","), "admin.account") {
			t.Fatal("missing restart hint after account file reload")
		}
		raw, err := json.Marshal(snapshot)
		if err != nil {
			t.Fatal(err)
		}
		redacted, err := m.ExportRedacted()
		if err != nil {
			t.Fatal(err)
		}
		models, err := m.ExportWithModels(snapshot.Settings)
		if err != nil {
			t.Fatal(err)
		}
		for _, data := range [][]byte{raw, redacted, models} {
			if bytes.Contains(data, []byte(value)) || bytes.Contains(data, []byte("operator-unique")) {
				t.Fatal("operator credential in API response")
			}
		}
		if err := m.Update(AdminUpdate{Revision: snapshot.Revision, Settings: snapshot.Settings, Runtime: snapshot.Runtime}); err != nil {
			t.Fatal(err)
		}
		saved, err := os.ReadFile(m.path)
		if err != nil || !bytes.Contains(saved, []byte(value)) {
			t.Fatal("admin update lost deployment configuration", err)
		}
	}
	t.Setenv("PARTNER_ADMIN_USERNAME", "env-user")
	t.Setenv("PARTNER_ADMIN_PASSWORD", pw)
	if m.ResolveSecret("PARTNER_ADMIN_PASSWORD") != "" {
		t.Fatal("admin password accessible via provider secret lookup")
	}
	if got := configuredAdmin(m.document.Admin); got.Username != "env-user" || got.PasswordHash != "" || got.Password != pw {
		t.Fatal("environment must override the entire account")
	}
	t.Setenv("PARTNER_ADMIN_PASSWORD", "")
	if err := configuredAdmin(m.document.Admin).validate(""); err == nil {
		t.Fatal("partial environment must not borrow YAML password")
	}
}

func TestAdminPasswordLength(t *testing.T) {
	for _, tc := range []struct {
		length int
		valid  bool
	}{{7, false}, {8, true}, {128, true}, {129, false}} {
		// Count characters, not UTF-8 bytes.
		password := strings.Repeat("栖", tc.length)
		account := adminConfig{Username: "operator", Password: password}
		if err := account.validate(""); (err == nil) != tc.valid {
			t.Errorf("config with %d characters: %v", tc.length, err)
		}
		if _, err := HashAdminPassword([]byte(password)); (err == nil) != tc.valid {
			t.Errorf("hash helper with %d characters: %v", tc.length, err)
		}
	}
}

func TestAdminConfigRejectsAmbiguousOrInvalidSecrets(t *testing.T) {
	const pw = "a private testing value"
	for _, bad := range []adminConfig{
		{Username: "only-user"},
		{Password: pw},
		{Username: "bad name", Password: pw},
		{Username: "operator", Password: pw, PasswordHash: pw},
		{Username: "operator", PasswordHash: "$argon2id$v=19$m=99999999,t=5,p=1$invalid$data"},
		{Username: "operator", Password: pw},
	} {
		err := bad.validate(pw)
		if err == nil || strings.Contains(err.Error(), pw) {
			t.Fatal("invalid credential accepted or leaked in error")
		}
	}
}

func TestAdminConfigLifecycle(t *testing.T) {
	ctx := context.Background()
	m := testManager(t)
	store := testStore(t)
	srv := NewServer(store, nil, Config{AccessToken: "client"})
	const url = "https://admin.example"
	const pw = "only for temporary db tests"
	sync := func() {
		t.Helper()
		if err := m.SyncAdminAccount(ctx, store); err != nil {
			t.Fatal(err)
		}
	}
	login := func(username string, want int) *http.Cookie {
		t.Helper()
		body, _ := json.Marshal(map[string]string{"username": username, "password": pw})
		r := accountRequest(srv, "POST", url+adminLoginPath, string(body), nil, "")
		if r.Code != want {
			t.Fatal(r.Code, r.Body)
		}
		if want == 200 {
			return r.Result().Cookies()[0]
		}
		return nil
	}
	// Simulate an administrator created by a deployment before config_managed.
	salt := bytes.Repeat([]byte{7}, 16)
	if _, err := store.db.Exec("INSERT INTO admin_account(username,salt,argon2id_v1) VALUES('existing',$1,$2)", salt, adminHash([]byte(pw), salt)); err != nil {
		t.Fatal(err)
	}
	sync()
	old := login("existing", 200)
	hash, err := HashAdminPassword([]byte(pw))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PARTNER_ADMIN_USERNAME", "operator")
	t.Setenv("PARTNER_ADMIN_PASSWORD_HASH", hash)
	sync()
	authorized := func(cookie *http.Cookie, want int) {
		t.Helper()
		r := accountRequest(srv, "GET", url+"/api/admin/catalog", "", cookie, "")
		if r.Code != want {
			t.Fatal(r.Code, r.Body)
		}
	}
	authorized(old, 401)
	current := login("operator", 200)
	sync()
	authorized(current, 200)
	t.Setenv("PARTNER_ADMIN_USERNAME", "")
	t.Setenv("PARTNER_ADMIN_PASSWORD_HASH", "")
	sync()
	authorized(current, 401)
	login("operator", 409)
}
