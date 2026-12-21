package companion

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestMCPAdminDiscoveryReadsDisabledSavedConnectionWithoutExecutingTools(t *testing.T) {
	var requests, calls atomic.Int32
	remote := mcp.NewServer(&mcp.Implementation{Name: "fixture", Version: "1"}, nil)
	mcp.AddTool(remote, &mcp.Tool{Name: "read_document", Description: "Read a document"}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, any, error) {
		calls.Add(1)
		return nil, nil, nil
	})
	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return remote }, nil)
	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Header.Get("Authorization") != "Bearer fixture-mcp-secret" {
			t.Error("missing configured credential")
		}
		handler.ServeHTTP(w, r)
	}))
	defer host.Close()
	t.Setenv("PARTNER_TOOL_MCP_FIXTURE", "fixture-mcp-secret")
	s, client := testServer(t, fixtureProvider(), "owner-token")
	settings := DefaultSettings()
	c := MCPConnection{ID: "docs", URL: host.URL, APIKeyEnv: "PARTNER_TOOL_MCP_FIXTURE", Enabled: false, AllowedTools: []string{}}
	settings.Tools.MCP = []MCPConnection{c}
	if err := s.Store.SaveSettings(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
	input := map[string]string{"id": c.ID, "url": c.URL, "api_key_env": c.APIKeyEnv}
	var result struct {
		Tools []mcpToolSummary `json:"tools"`
	}
	if err := json.Unmarshal(client.request("POST", "/api/admin/mcp/discover", input, 200), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Tools) != 1 || result.Tools[0].Name != "read_document" || calls.Load() != 0 || requests.Load() == 0 {
		t.Fatal("discovery must only list tools", result, calls.Load())
	}
	current, err := s.currentSettings(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if current.Tools.MCP[0].Enabled || len(current.Tools.MCP[0].AllowedTools) != 0 {
		t.Fatal("discovery changed permissions")
	}
	before := requests.Load()
	input["url"] = "http://unsaved.invalid/mcp"
	client.request("POST", "/api/admin/mcp/discover", input, 409)
	if requests.Load() != before {
		t.Fatal("unsaved URL was contacted")
	}
	request := httptest.NewRequest("POST", "https://admin.example/api/admin/mcp/discover", strings.NewReader(`{}`))
	request.RemoteAddr = "192.0.2.1:1234"
	w := httptest.NewRecorder()
	s.ServeHTTP(w, request)
	if w.Code != 401 {
		t.Fatal("admin endpoint must require authorization", w.Code)
	}
}

func TestMCPDiscoveryErrorsDoNotExposeProviderSecrets(t *testing.T) {
	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "fixture-sensitive-secret", 403) }))
	defer host.Close()
	s, client := testServer(t, fixtureProvider(), "")
	settings := DefaultSettings()
	settings.Tools.MCP = []MCPConnection{{ID: "denied", URL: host.URL}}
	if err := s.Store.SaveSettings(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
	data := client.request("POST", "/api/admin/mcp/discover", map[string]string{"id": "denied", "url": host.URL}, 502)
	if strings.Contains(string(data), "fixture-sensitive-secret") || !strings.Contains(string(data), "Streamable HTTP") {
		t.Fatal("unsafe or unhelpful discovery error", string(data))
	}
}

func TestRetiredAutoModelRoutesAndLegacyBinding(t *testing.T) {
	_, client := testServer(t, fixtureProvider(), "")
	client.request("POST", "/api/admin/models/auto-plan", map[string]string{}, 404)
	client.request("GET", "/api/admin/model-requirements", nil, 404)
	settings := DefaultSettings()
	catalog := catalogFromSettings(settings)
	chat := catalog.Bindings["chat"]
	catalog.Bindings["model_planner"] = ModelBinding{ModelID: "retired-missing-model"}
	if err := catalog.validate(); err != nil {
		t.Fatal("old catalogs must remain editable", err)
	}
	if _, ok := catalog.Bindings["model_planner"]; ok {
		t.Fatal("retired binding retained")
	}
	if catalog.Bindings["chat"].ModelID != chat.ModelID || len(catalog.Models) != len(settings.Profiles) {
		t.Fatal("active catalog changed")
	}
}
