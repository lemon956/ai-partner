package companion

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestLocalMCPDiscoveryAndExecution(t *testing.T) {
	s, c := testServer(t, fixtureProvider(), "owner")
	cfg := DefaultSettings()
	cfg.Tools.MCP = []MCPConnection{
		{ID: "math", URL: calculatorMCP, AllowedTools: []string{"calculate"}},
		{ID: "time", URL: timeMCP, AllowedTools: []string{"days_between", "convert_time"}},
	}
	ctx := context.Background()
	if err := s.Store.SaveSettings(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	for _, conn := range cfg.Tools.MCP {
		v := decoded[struct {
			Tools []mcpToolSummary `json:"tools"`
		}](t, c.request("POST", "/api/admin/mcp/discover", map[string]string{"id": conn.ID, "url": conn.URL}, 200))
		if len(v.Tools) != len(conn.AllowedTools) {
			t.Fatal(v)
		}
	}
	if _, err := s.executeBuiltin(ctx, "mcp.math.calculate", mustJSON(map[string]string{"expression": "3+2"}), "", cfg.Tools); err == nil {
		t.Fatal("disabled connection executed")
	}
	for i := range cfg.Tools.MCP {
		cfg.Tools.MCP[i].Enabled = true
	}
	cfg.Tools.Enabled = true
	if err := s.Store.SaveSettings(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, args, want string }{
		{"math.calculate", `{"expression":"(12.5+3)*2"}`, "31"},
		{"time.convert_time", `{"instant":"2026-07-01T00:00:00Z","timezone":"America/New_York"}`, "2026-06-30T20:00:00-04:00"},
		{"time.days_between", `{"from":"2024-02-28","to":"2024-03-01"}`, "2"},
	} {
		run, err := s.ExecuteTool(ctx, "mcp."+tc.name, json.RawMessage(tc.args), identifier(), "", "", cfg.Tools)
		if err != nil || run.State != "succeeded" || !strings.Contains(string(run.Result), tc.want) {
			t.Fatal(run, err, string(run.Result))
		}
	}
	cfg.Tools.MCP[0].AllowedTools = nil
	if _, err := s.executeBuiltin(ctx, "mcp.math.calculate", []byte("{}"), "", cfg.Tools); err == nil {
		t.Fatal("missing allowlist bypassed")
	}
}

func TestLocalMCPValidation(t *testing.T) {
	for _, c := range []MCPConnection{{URL: "builtin://command"}, {URL: timeMCP, APIKeyEnv: "PARTNER_TOOL_TEST"}, {URL: playwrightMCP, AllowedTools: []string{"browser_run_code"}}, {URL: "builtin://time?cmd=ls"}} {
		if validateMCP(c, true) == nil {
			t.Fatal(c)
		}
	}
	for _, v := range []string{"1/0", "2*(3+4", "x+y", "(3+4)/*ignored*/", "1 << 30", "2;3", strings.Repeat("1+", 200) + "1"} {
		if _, err := calculateExpression(v); err == nil {
			t.Fatal("accepted", v)
		}
	}
	for _, v := range []string{"file:///tmp/hello", "data:text/html,hello", "http://127.0.0.1", "http://[::1]", "https://192.168.1.1", "https://example.com:8000", "http://user@host"} {
		if validateBrowserTarget(context.Background(), mustJSON(map[string]string{"url": v})) == nil {
			t.Fatal("accepted", v)
		}
	}
}

func TestPlaywrightMCPLocalTransport(t *testing.T) {
	if os.Getenv("PARTNER_TEST_PLAYWRIGHT") != "1" {
		t.Skip("requires local Playwright MCP and Chrome")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	t.Setenv("PARTNER_PLAYWRIGHT_MCP_URL", os.Getenv("PARTNER_TEST_PLAYWRIGHT_ENDPOINT"))
	s := &Server{}
	c := MCPConnection{ID: "playwright", URL: playwrightMCP, AllowedTools: []string{"browser_navigate"}}
	session, err := s.mcpSession(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	found := false
	for tool, err := range session.Tools(ctx, nil) {
		if err != nil {
			t.Fatal(err)
		}
		if tool.Name == "browser_navigate" {
			found = true
		}
	}
	if !found {
		t.Fatal("browser_navigate missing")
	}
	// Exercise the official runtime using only this synthetic loopback fixture.
	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte("<title>Partner Runtime Fixture</title><h1>Local rendering works</h1>"))
	}))
	defer page.Close()
	result, err := readBrowserPage(ctx, session, mustJSON(map[string]string{"url": page.URL}))
	if err != nil || !strings.Contains(string(mustJSON(result)), "Local rendering works") {
		t.Fatal(err, result)
	}
}
