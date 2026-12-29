package companion

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

const arkDiscoverPath = "/api/admin/volcengine/models/discover"
const arkImportPath = "/api/admin/volcengine/models/import"

// 测试只接管 HTTP 传输，不把可修改的探测地址暴露给前端。
type arkTestTransport func(*http.Request) (*http.Response, error)

func (f arkTestTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func arkSetupFixture(t *testing.T) (*Server, testClient, *ModelCatalog) {
	t.Helper()
	m := testManager(t)
	p := NewCompatibleProvider()
	p.ResolveSecret = m.ResolveSecret
	p.Client.Transport = arkTestTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != "https://ark.cn-beijing.volces.com/api/v3/models" || r.Method != "GET" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		status := 200
		body := `{"data":[{"id":"chat-a","name":"对话","api_supported":{"chat_completions":true}},{"id":"img-b","api_supported":{"images_generations":true}},{"id":"unknown-c"}]}`
		switch r.Header.Get("Authorization") {
		case "Bearer first-synthetic-key", "Bearer second-synthetic-key":
		case "Bearer echo-synthetic-key":
			body = `{"data":[{"id":"chat-a","name":"echo-synthetic-key"}]}`
		default:
			status = 403
			body = "do-not-echo"
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})
	s, client := testServer(t, p, "")
	s.Manager = m
	client.request("GET", "/api/admin/catalog", nil, 200)
	before, err := s.Store.Catalog(context.Background())
	if err != nil || before == nil {
		t.Fatal(err)
	}
	return s, client, before
}

func probeNewArkKey(t *testing.T, s *Server, client testClient, key string) arkDiscovery {
	t.Helper()
	body := client.request("POST", arkDiscoverPath, map[string]any{"api_key": key, "file_revision": s.Manager.Snapshot().Revision}, 200)
	var d arkDiscovery
	if json.Unmarshal(body, &d) != nil || d.ID == "" || strings.Contains(string(body), key) || len(d.Models) != 3 || d.Models[2].Addable {
		t.Fatal("invalid directory or exposed key")
	}
	return d
}

func TestArkSetupCreatesConnectionAndReusesKey(t *testing.T) {
	s, client, before := arkSetupFixture(t)
	ctx := context.Background()
	original := s.Manager.Snapshot()
	key := "first-synthetic-key"
	d := probeNewArkKey(t, s, client, key)
	if !d.NewEndpoint || d.EndpointName != "火山方舟" || s.Manager.Snapshot().Revision != original.Revision {
		t.Fatal("discovery wrote configuration")
	}
	input := map[string]any{"discovery_id": d.ID, "revision": d.Revision, "api_key": key, "ids": []string{"chat-a", "img-b", "chat-a"}}
	body := client.request("POST", arkImportPath, input, 200)
	c, err := s.Store.Catalog(ctx)
	if err != nil || len(c.Endpoints) != len(before.Endpoints)+1 || len(c.Models) != len(before.Models)+2 || !arkAlreadyAdded(*c, d.EndpointID, "chat-a") || !arkAlreadyAdded(*c, d.EndpointID, "img-b") || string(mustJSON(c.Bindings)) != string(mustJSON(before.Bindings)) {
		t.Fatal("catalog or bindings", err)
	}
	var ref string
	for _, e := range c.Endpoints {
		if e.ID == d.EndpointID && e.Enabled && e.BaseURL == arkOfficialBaseURL && e.Auth != nil && e.Auth.Type == "bearer" && e.APIKeyEnv == e.Auth.SecretRef {
			ref = e.APIKeyEnv
		}
	}
	if ref == "" || s.Manager.ResolveSecret(ref) != key {
		t.Fatal("missing credential")
	}
	reopened, err := NewConfigManager(original.FilePath, DefaultSettings(), s.Manager.active)
	if err != nil || reopened.ResolveSecret(ref) != key {
		t.Fatal("secret did not persist", err)
	}
	for _, data := range [][]byte{body, mustJSON(c), client.request("GET", "/api/admin/config", nil, 200), client.request("GET", "/api/admin/catalog", nil, 200)} {
		if strings.Contains(string(data), key) {
			t.Fatal("key in response or database catalog")
		}
	}
	client.request("POST", arkImportPath, input, 409)
	same := probeNewArkKey(t, s, client, key)
	if same.NewEndpoint || same.EndpointID != d.EndpointID || !same.Models[0].AlreadyAdded || !same.Models[1].AlreadyAdded {
		t.Fatal("did not reuse existing endpoint")
	}
	other := probeNewArkKey(t, s, client, "second-synthetic-key")
	if !other.NewEndpoint || other.EndpointID == same.EndpointID || other.EndpointName == same.EndpointName {
		t.Fatal("different accounts clash")
	}
	client.request("POST", arkImportPath, map[string]any{"discovery_id": other.ID, "revision": other.Revision, "api_key": "second-synthetic-key", "ids": []string{"img-b"}}, 200)
	if s.Manager.ResolveSecret(ref) != key {
		t.Fatal("overwrote original key")
	}
}

func TestArkSetupRejectedChangesNeverWrite(t *testing.T) {
	s, client, before := arkSetupFixture(t)
	original := s.Manager.Snapshot()
	key := "first-synthetic-key"
	for _, data := range []map[string]string{{"api_key": "with spaces"}, {"api_key": key, "endpoint_id": before.Endpoints[0].ID}} {
		client.request("POST", arkDiscoverPath, data, 422)
	}
	rejected := client.request("POST", arkDiscoverPath, map[string]string{"api_key": "rejected-synthetic-key", "file_revision": original.Revision}, 502)
	if strings.Contains(string(rejected), "do-not-echo") || strings.Contains(string(rejected), "rejected-synthetic-key") {
		t.Fatal("credential failure echoed")
	}
	echo := client.request("POST", arkDiscoverPath, map[string]string{"api_key": "echo-synthetic-key", "file_revision": original.Revision}, 502)
	if strings.Contains(string(echo), "echo-synthetic-key") {
		t.Fatal("unexpected key in catalog metadata")
	}
	d := probeNewArkKey(t, s, client, key)
	input := map[string]any{"discovery_id": d.ID, "revision": d.Revision, "api_key": "wrong-key", "ids": []string{"chat-a"}}
	client.request("POST", arkImportPath, input, 409)
	input["api_key"] = key
	input["ids"] = []string{"unknown-c"}
	client.request("POST", arkImportPath, input, 422)
	input["ids"] = []string{"chat-a"}
	if err := os.WriteFile(original.FilePath, []byte("# external change\n"), 0600); err != nil {
		t.Fatal(err)
	}
	client.request("POST", arkImportPath, input, 409)
	after, err := s.Store.Catalog(context.Background())
	if err != nil || after.Revision != before.Revision || len(after.Endpoints) != len(before.Endpoints) || len(after.Models) != len(before.Models) || s.Manager.Snapshot().Revision != original.Revision {
		t.Fatal("partial save", err)
	}
}

// 在临时测试 schema 中模拟提交时才出现的数据库异常，覆盖文件已保存、数据库尚未提交的分支。
func TestArkSetupCommitFailureRestoresConfig(t *testing.T) {
	s, client, before := arkSetupFixture(t)
	original := s.Manager.Snapshot()
	data, err := os.ReadFile(original.FilePath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.Store.db.Exec(`CREATE FUNCTION reject_ark_setup() RETURNS TRIGGER LANGUAGE plpgsql AS $$
		BEGIN RAISE EXCEPTION 'synthetic commit failure'; END; $$;
		CREATE CONSTRAINT TRIGGER reject_ark_setup AFTER UPDATE ON model_catalog_meta
		DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION reject_ark_setup()`)
	if err != nil {
		t.Fatal(err)
	}
	key := "first-synthetic-key"
	d := probeNewArkKey(t, s, client, key)
	result := client.request("POST", arkImportPath, map[string]any{"discovery_id": d.ID, "revision": d.Revision, "api_key": key, "ids": []string{"chat-a"}}, 422)
	if !strings.Contains(string(result), "已还原密钥配置") {
		t.Fatal("expected a commit failure")
	}
	after, err := s.Store.Catalog(context.Background())
	if err != nil || after.Revision != before.Revision || len(after.Endpoints) != len(before.Endpoints) {
		t.Fatal("partial database change", err)
	}
	restored, err := os.ReadFile(original.FilePath)
	if err != nil || string(restored) != string(data) || s.Manager.Snapshot().Revision != original.Revision {
		t.Fatal("configuration file not restored", err)
	}
}
