package companion

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func clearConfigEnvironment(t *testing.T) {
	t.Helper()
	for _, name := range []string{"PARTNER_ADMIN_USERNAME", "PARTNER_ADMIN_PASSWORD", "PARTNER_ADMIN_PASSWORD_HASH", "PARTNER_ADDR", "PARTNER_FRONTEND_DIR", "PARTNER_ALLOWED_ORIGINS", "PARTNER_DATABASE_URL", "PARTNER_ACCESS_TOKEN", "POSTGRES_PASSWORD", "PGPASSWORD", "PARTNER_MODEL_CONFIG_TEST"} {
		t.Setenv(name, "")
	}
}

func testManager(t *testing.T) *ConfigManager {
	t.Helper()
	clearConfigEnvironment(t)
	path := filepath.Join(t.TempDir(), "partner.yaml")
	manager, err := NewConfigManager(path, DefaultSettings(), effectiveRuntime(DefaultDocument(DefaultSettings()), path))
	if err != nil {
		t.Fatal(err)
	}
	return manager
}

// 连续验证保存、外部编辑、重载和版本冲突，确保磁盘内容与内存快照保持对应。
func TestConfigFileSaveReloadConflictAndPermissions(t *testing.T) {
	manager := testManager(t)
	before := manager.Snapshot()
	settings := before.Settings
	settings.CompanionName = "文件中的陪伴"
	if err := manager.UpdateSettings(settings, before.Revision); err != nil {
		t.Fatal(err)
	}
	loaded, err := os.ReadFile(before.FilePath)
	if err != nil {
		t.Fatal(err)
	}
	document, err := decodeDocument(loaded, DefaultSettings())
	if err != nil || document.Settings.CompanionName != settings.CompanionName {
		t.Fatalf("file save not persisted: %v", err)
	}
	if runtime.GOOS != "windows" {
		info, _ := os.Stat(before.FilePath)
		if info.Mode().Perm() != 0600 {
			t.Fatalf("configuration is not owner-only: %v", info.Mode())
		}
	}
	var conflict ConfigConflictError
	if err := manager.UpdateSettings(before.Settings, before.Revision); !errors.As(err, &conflict) {
		t.Fatalf("stale browser overwrote file: %v", err)
	}
	document.Settings.CompanionName = "手工修改后的名字"
	manual, _ := encodeDocument(document)
	if err := os.WriteFile(before.FilePath, manual, 0600); err != nil {
		t.Fatal(err)
	}
	current := manager.Snapshot()
	if !current.ExternalChanges {
		t.Fatal("external edit was not detected")
	}
	if err := manager.UpdateSettings(settings, current.Revision); !errors.As(err, &conflict) {
		t.Fatal("external edits were overwritten")
	}
	if err := manager.Reload(current.Revision); err != nil {
		t.Fatal(err)
	}
	if manager.Snapshot().Settings.CompanionName != "手工修改后的名字" {
		t.Fatal("manual edit was not applied")
	}
	if err := os.WriteFile(before.FilePath, []byte("version: 1\nsecrets:\n  PARTNER_MODEL_CONFIG_TEST: private-unreported-secret\nunknown: value\n"), 0600); err != nil {
		t.Fatal(err)
	}
	err = manager.Reload(manager.Snapshot().Revision)
	if err == nil || strings.Contains(err.Error(), "private-unreported-secret") {
		t.Fatalf("invalid file accepted or secret leaked: %v", err)
	}
	if manager.Snapshot().Settings.CompanionName != "手工修改后的名字" {
		t.Fatal("failed reload changed active settings")
	}
}

// 管理后台能够替换密钥，但读取配置时不能取回原文，部署环境的覆盖值仍应优先。
func TestConfigSecretsAreWriteOnlyAndEnvironmentWins(t *testing.T) {
	manager := testManager(t)
	snapshot := manager.Snapshot()
	value := "private-file-model-key"
	snapshot.Settings.Profiles[0].APIKeyEnv = "PARTNER_MODEL_CONFIG_TEST"
	input := AdminUpdate{Revision: snapshot.Revision, Settings: snapshot.Settings, Runtime: snapshot.Runtime, Secrets: map[string]*string{"PARTNER_MODEL_CONFIG_TEST": &value}}
	if err := manager.Update(input); err != nil {
		t.Fatal(err)
	}
	if manager.ResolveSecret("PARTNER_MODEL_CONFIG_TEST") != value {
		t.Fatal("saved key was not available to provider")
	}
	snapshot = manager.Snapshot()
	public, _ := json.Marshal(snapshot)
	exported, err := manager.ExportRedacted()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(public), value) || strings.Contains(string(exported), value) {
		t.Fatal("secret appeared in configuration response/export")
	}
	if !snapshot.KeyStatus["default"] {
		t.Fatal("key availability not reported")
	}
	t.Setenv("PARTNER_MODEL_CONFIG_TEST", "environment-model-key")
	if manager.ResolveSecret("PARTNER_MODEL_CONFIG_TEST") != "environment-model-key" {
		t.Fatal("environment did not override file secret")
	}
	input.Revision = manager.Snapshot().Revision
	input.Settings.CompanionName = "不应保存的名字"
	if err := manager.Update(input); err == nil {
		t.Fatal("environment-locked key accepted a write")
	}
	if manager.Snapshot().Settings.CompanionName == input.Settings.CompanionName {
		t.Fatal("failed key update partially applied settings")
	}
	t.Setenv("PARTNER_MODEL_CONFIG_TEST", "")
	input = AdminUpdate{Revision: manager.Snapshot().Revision, Settings: snapshot.Settings, Runtime: snapshot.Runtime, Secrets: map[string]*string{"PARTNER_MODEL_CONFIG_TEST": nil}}
	if err := manager.Update(input); err != nil {
		t.Fatal(err)
	}
	if manager.ResolveSecret("PARTNER_MODEL_CONFIG_TEST") != "" {
		t.Fatal("key clear did not persist")
	}
	settings, _ := manager.Settings(context.Background())
	settings.Profiles[0].Name = "caller mutation"
	if manager.Snapshot().Settings.Profiles[0].Name == "caller mutation" {
		t.Fatal("caller mutated shared config snapshot")
	}
}

func TestConfigRestartBoundaryAndDeploymentOverrides(t *testing.T) {
	manager := testManager(t)
	before := manager.Snapshot()
	newToken := "new-file-access-token"
	input := AdminUpdate{Revision: before.Revision, Settings: before.Settings, Runtime: before.Runtime, Secrets: map[string]*string{"PARTNER_ACCESS_TOKEN": &newToken}}
	input.Runtime.Server.Address = "127.0.0.1:8123"
	input.Settings.CompanionName = "即时生效的名字"
	if err := manager.Update(input); err != nil {
		t.Fatal(err)
	}
	after := manager.Snapshot()
	if after.Settings.CompanionName != input.Settings.CompanionName || after.ActiveRuntime["address"] != "127.0.0.1:8000" {
		t.Fatal("live and restart settings were mixed")
	}
	if strings.Join(after.PendingRestart, ",") != "server.address,security.access_token" {
		t.Fatalf("restart boundary missing: %+v", after.PendingRestart)
	}
	runtimeConfig, err := LoadDeploymentConfig(before.FilePath)
	if err != nil || runtimeConfig.ListenAddr != "127.0.0.1:8123" || runtimeConfig.AccessToken != newToken {
		t.Fatalf("restart did not load new deployment config: %v", err)
	}
	t.Setenv("PARTNER_ADDR", "127.0.0.1:8456")
	t.Setenv("PARTNER_DATABASE_URL", "postgresql://user:private-database-password@db.example/partner?sslmode=require")
	runtimeConfig, err = LoadDeploymentConfig(before.FilePath)
	if err != nil || runtimeConfig.ListenAddr != "127.0.0.1:8456" {
		t.Fatal("deployment override ignored")
	}
	restarted, err := NewConfigManager(before.FilePath, DefaultSettings(), runtimeConfig)
	if err != nil {
		t.Fatal(err)
	}
	public, _ := json.Marshal(restarted.Snapshot())
	if strings.Contains(string(public), "private-database-password") || strings.Contains(string(public), newToken) {
		t.Fatal("runtime metadata leaked credentials")
	}
	if len(restarted.Snapshot().PendingRestart) != 0 {
		t.Fatal("fresh process reported stale restart changes")
	}
	if restarted.Snapshot().Overrides["server.address"] != "PARTNER_ADDR" {
		t.Fatal("environment override not exposed")
	}
	locked := restarted.Snapshot()
	locked.Runtime.Server.Address = "127.0.0.1:8999"
	if err := restarted.Update(AdminUpdate{Revision: locked.Revision, Settings: locked.Settings, Runtime: locked.Runtime}); err == nil {
		t.Fatal("environment-locked server option accepted an API write")
	}
}

func TestInvalidYAMLAndConfigurationKeepSafeDefaults(t *testing.T) {
	clearConfigEnvironment(t)
	for _, text := range []string{
		"version: 1\nversion: 2\n", "version: 1\n---\nversion: 1\n", "[]", "unknown: true", "settings:\n  memory:\n    max_recalled: 0\n",
		"database:\n  url: postgresql://user:secret@localhost/partner\n",
		"secrets:\n  UNRELATED_SECRET: do-not-allow\n",
	} {
		if _, err := decodeDocument([]byte(text), DefaultSettings()); err == nil {
			t.Fatalf("invalid configuration accepted: %s", text)
		}
	}
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "config", "partner.example.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	document, err := decodeDocument(data, DefaultSettings())
	if err != nil || document.Settings.Memory.MaxRecalled != 6 {
		t.Fatalf("example file does not load: %v", err)
	}
	document, err = decodeDocument([]byte("server:\n  allowed_origins: null\n"), DefaultSettings())
	if err != nil || document.Server.AllowedOrigins == nil {
		t.Fatal("empty origin list was not normalized for the admin client")
	}
}

// 模拟持久化失败，检查当前可用的配置不会提前切换到未成功写盘的新值。
func TestFailedConfigWriteKeepsCurrentSnapshot(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("requires POSIX owner permissions")
	}
	manager := testManager(t)
	before := manager.Snapshot()
	directory := filepath.Dir(before.FilePath)
	if err := os.Chmod(directory, 0500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(directory, 0700) })
	settings := before.Settings
	settings.CompanionName = "不能部分保存"
	if err := manager.UpdateSettings(settings, before.Revision); err == nil {
		t.Fatal("read-only directory accepted a save")
	}
	if manager.Snapshot().Settings.CompanionName != before.Settings.CompanionName {
		t.Fatal("failed write updated in-memory settings")
	}
	data, _ := os.ReadFile(before.FilePath)
	if digest(data) != before.Revision {
		t.Fatal("failed write changed original file")
	}
}

// 并发读取只应该看到修改前或完整更新后的快照，不能读到一半旧字段一半新字段。
func TestConfigConcurrentReadersSeeValidatedSnapshots(t *testing.T) {
	manager := testManager(t)
	var group sync.WaitGroup
	for range 4 {
		group.Add(1)
		go func() {
			defer group.Done()
			for range 30 {
				settings, err := manager.Settings(context.Background())
				if err != nil || settings.Validate() != nil {
					t.Error("reader observed invalid configuration")
				}
				_ = manager.Snapshot()
			}
		}()
	}
	for range 10 {
		snapshot := manager.Snapshot()
		snapshot.Settings.CompanionName += "伴"
		if err := manager.UpdateSettings(snapshot.Settings, snapshot.Revision); err != nil {
			t.Fatal(err)
		}
	}
	group.Wait()
}

func adminTestServer(t *testing.T, provider ChatProvider) (*Server, testClient) {
	t.Helper()
	clearConfigEnvironment(t)
	store := testStore(t)
	settings := DefaultSettings()
	settings.Profiles[0].BaseURL, settings.Profiles[0].Model = "http://fixture.invalid/v1", "fixture"
	path := filepath.Join(t.TempDir(), "partner.yaml")
	document := DefaultDocument(settings)
	document.Secrets["PARTNER_ACCESS_TOKEN"] = "admin-test-token"
	data, _ := encodeDocument(document)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	active := effectiveRuntime(document, path)
	active.FrontendDir = t.TempDir()
	active.AdminDir = active.FrontendDir
	if err := os.WriteFile(filepath.Join(active.FrontendDir, "index.html"), []byte("<!doctype html><title>管理后台</title>"), 0600); err != nil {
		t.Fatal(err)
	}
	manager, err := NewConfigManager(path, DefaultSettings(), active)
	if err != nil {
		t.Fatal(err)
	}
	app := NewServer(store, provider, active)
	app.Manager = manager
	server := httptest.NewServer(app)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = app.Shutdown(ctx)
		server.Close()
	})
	return app, testClient{t: t, url: server.URL, token: "admin-test-token"}.withAdmin(store)
}

func TestAdminConfigRoundTripAuthAndFileReload(t *testing.T) {
	app, client := adminTestServer(t, fixtureProvider())
	unauthorized := client
	unauthorized.token = ""
	unauthorized.request("GET", "/api/admin/config", nil, 401)
	initial := decoded[AdminSnapshot](t, client.request("GET", "/api/admin/config", nil, 200))
	secret := "private-model-admin-key"
	initial.Settings.CompanionName = "后台配置的名字"
	initial.Settings.Profiles[0].APIKeyEnv = "PARTNER_MODEL_CONFIG_TEST"
	input := AdminUpdate{Revision: initial.Revision, Settings: initial.Settings, Runtime: initial.Runtime, Secrets: map[string]*string{"PARTNER_MODEL_CONFIG_TEST": &secret}}
	response := client.request("PUT", "/api/admin/config", input, 200)
	if strings.Contains(string(response), secret) || strings.Contains(string(response), "admin-test-token") {
		t.Fatal("admin response leaked credentials")
	}
	current := decoded[AdminSnapshot](t, response)
	client.request("PUT", "/api/admin/config", input, 409)
	settings := decoded[Settings](t, client.request("GET", "/api/settings", nil, 200))
	if settings.CompanionName != "后台配置的名字" {
		t.Fatal("chat endpoint did not use file settings")
	}
	if strings.Contains(string(client.request("GET", "/api/export", nil, 200)), secret) {
		t.Fatal("personal data export leaked key")
	}
	yamlData := client.request("GET", "/api/admin/config/export", nil, 200)
	if strings.Contains(string(yamlData), secret) || strings.Contains(string(yamlData), "admin-test-token") {
		t.Fatal("YAML download leaked key")
	}
	document, err := decodeDocument(yamlData, DefaultSettings())
	if err != nil {
		t.Fatal(err)
	}
	document.Settings.CompanionName = "从文件重载的名字"
	manual, _ := encodeDocument(document)
	if err := os.WriteFile(current.FilePath, manual, 0600); err != nil {
		t.Fatal(err)
	}
	client.request("PUT", "/api/admin/config", AdminUpdate{Revision: current.Revision, Settings: current.Settings, Runtime: current.Runtime}, 409)
	reloaded := decoded[AdminSnapshot](t, client.request("POST", "/api/admin/config/reload", map[string]string{"revision": current.Revision}, 200))
	if reloaded.Settings.CompanionName != document.Settings.CompanionName {
		t.Fatal("external file not applied")
	}
	// Runtime authentication stays active until restart, even if the file no longer has that token.
	client.request("GET", "/api/admin/config", nil, 200)
	responsePage, err := http.Get(client.url + "/admin")
	if err != nil {
		t.Fatal(err)
	}
	defer responsePage.Body.Close()
	page, _ := io.ReadAll(responsePage.Body)
	if responsePage.StatusCode != 200 || !strings.Contains(string(page), "管理后台") {
		t.Fatal("admin deep link not served")
	}
	if app.Manager.ResolveSecret("PARTNER_MODEL_CONFIG_TEST") != "" {
		t.Fatal("removed file key stayed in memory")
	}
}

func TestAdminMemoryPolicyAndProfileTestUseLiveConfig(t *testing.T) {
	app, client := adminTestServer(t, fixtureProvider())
	snapshot := decoded[AdminSnapshot](t, client.request("GET", "/api/admin/config", nil, 200))
	snapshot.Settings.Memory.Enabled = false
	client.request("PUT", "/api/admin/config", AdminUpdate{Revision: snapshot.Revision, Settings: snapshot.Settings, Runtime: snapshot.Runtime}, 200)
	conversation := decoded[Conversation](t, client.request("POST", "/api/conversations", nil, 201))
	events := parseEvents(t, client.request("POST", "/api/conversations/"+conversation.ID+"/messages", map[string]any{"content": "这次不要自动整理", "remember": true}, 200))
	if decoded[map[string]any](t, events[len(events)-1].Data)["memory_queued"] != false {
		t.Fatal("disabled memory policy queued extraction")
	}
	counts, _ := app.Store.JobCounts(context.Background())
	if len(counts) != 0 {
		t.Fatal("disabled memory policy persisted tasks")
	}
	client.request("POST", "/api/admin/models/default/test", nil, 200)
	client.request("POST", "/api/admin/models/missing/test", nil, 404)
}

func TestFileStoredSecretReachesCompatibleProvider(t *testing.T) {
	keyReceived := make(chan string, 1)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		keyReceived <- r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"OK\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	defer upstream.Close()
	provider := NewCompatibleProvider()
	app, client := adminTestServer(t, provider)
	provider.ResolveSecret = app.Manager.ResolveSecret
	snapshot := app.Manager.Snapshot()
	snapshot.Settings.Profiles[0].BaseURL = upstream.URL
	snapshot.Settings.Profiles[0].APIKeyEnv = "PARTNER_MODEL_CONFIG_TEST"
	secret := "fixture-provider-key"
	client.request("PUT", "/api/admin/config", AdminUpdate{Revision: snapshot.Revision, Settings: snapshot.Settings, Runtime: snapshot.Runtime, Secrets: map[string]*string{"PARTNER_MODEL_CONFIG_TEST": &secret}}, 200)
	client.request("POST", "/api/admin/models/default/test", nil, 200)
	select {
	case key := <-keyReceived:
		if key != "Bearer "+secret {
			t.Fatal("file key not sent to provider")
		}
	case <-time.After(time.Second):
		t.Fatal("provider not contacted")
	}
}

func TestShippedExampleIncludesValidOptionalToolsAndPlanningBinding(t *testing.T) {
	raw, err := os.ReadFile("../../../config/partner.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	document, err := decodeDocument(raw, DefaultSettings())
	if err != nil {
		t.Fatal(err)
	}
	if !document.Settings.Tools.Enabled || !document.Settings.Tools.Search.Enabled || document.Settings.Tools.Search.Strategy != "auto" || document.Settings.Tools.Timezone != "Asia/Shanghai" || document.Settings.Profile("tools").ID != "default" {
		t.Fatal("unexpected example defaults")
	}
}

func TestVoicePolicyValidatesSettingsAndPreservesDisabledBargeIn(t *testing.T) {
	v := DefaultVoiceSettings()
	enabled := false
	v.BargeIn = &enabled
	if err := v.Validate(); err != nil || *v.BargeIn {
		t.Fatal("explicit half-duplex setting was lost", err)
	}
	v.Threshold = .9
	if err := v.Validate(); err == nil {
		t.Fatal("invalid VAD energy threshold accepted")
	}
}
