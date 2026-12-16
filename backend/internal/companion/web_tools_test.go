package companion

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type webFixture func(*http.Request) (*http.Response, error)

func (f webFixture) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func webResponse(r *http.Request, html string) *http.Response {
	return &http.Response{Request: r, StatusCode: 200, Body: io.NopCloser(strings.NewReader(html)), Header: http.Header{"Content-Type": []string{"text/html; charset=utf-8"}}}
}
func TestWebStrategiesAndLegacyConfiguration(t *testing.T) {
	s := &Server{}
	settings := DefaultToolSettings()
	settings.Search = SearchSettings{Enabled: true}
	if e := settings.Validate(); e != nil || settings.Search.Strategy != "auto" || settings.Search.MaxResults != 5 {
		t.Fatal(e, settings.Search)
	}
	v := settings.Search
	v.BaseURL = "https://search.example"
	v.MCPTool = "mcp.docs.web_search"
	tools := []MCPConnection{{ID: "docs", Enabled: true, URL: "https://example.org/mcp", AllowedTools: []string{"web_search"}}}
	for _, tc := range []struct {
		strategy, provider, want string
		skip, stop               bool
	}{
		{"auto", "compatible", "api,mcp,browser", false, false},
		{"free_first", "compatible", "browser,api,mcp", false, false},
		{"free_first", "searxng", "api,browser,mcp", false, false},
		{"performance", "compatible", "api,browser,mcp", false, false},
		{"browser_only", "compatible", "browser", false, false},
		{"api_only", "compatible", "api", false, false},
		{"auto", "compatible", "mcp,browser", true, false},
		{"auto", "compatible", "api", false, true},
		{"auto", "tavily", "mcp,browser", false, false},
	} {
		v.Strategy, v.Provider, v.SkipAPI, v.DisableFallback = tc.strategy, tc.provider, tc.skip, tc.stop
		if got := strings.Join(s.searchOrder(v, tools), ","); got != tc.want {
			t.Errorf("%+v: %s", tc, got)
		}
	}
	tools[0].Enabled = false
	if got := s.searchOrder(v, tools); !slices.Equal(got, []string{"browser"}) {
		t.Fatal(got)
	}
	v.Enabled = false
	if _, e := s.webSearch(context.Background(), v, "query"); e == nil {
		t.Fatal("search disable bypassed")
	}
	settings.Search = v
	for _, d := range builtinTools(settings) {
		if d.Name == "web.read" || d.Name == "search.web" || d.Name == "browser.page" {
			t.Fatal("visible when disabled")
		}
	}
}
func TestWebReadStaticAndRestrictions(t *testing.T) {
	var count atomic.Int32
	s := &Server{webTransport: webFixture(func(r *http.Request) (*http.Response, error) {
		count.Add(1)
		if r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Error("leaked credentials")
		}
		if r.URL.Path == "/redirect" {
			res := webResponse(r, "")
			res.StatusCode = 302
			res.Header.Set("Location", "http://169.254.169.254/metadata")
			return res, nil
		}
		return webResponse(r, "<title>Title</title><nav>do not include</nav><article>"+strings.Repeat("有效正文", 32)+"<script>bad</script><a href='/next'>下文</a></article>"), nil
	})}
	v := DefaultToolSettings().Search
	v.Browser = "remote"
	v.CDPURL = "http://127.0.0.1:1"
	ctx := context.Background()
	read := func(raw string) (any, error) {
		return s.readWebTool(ctx, v, "web.read", mustJSON(map[string]string{"url": raw}))
	}
	result, e := read("https://public.example/start")
	if e != nil {
		t.Fatal(e)
	}
	p := result.(webPage)
	if !strings.Contains(p.Text, "有效正文") || strings.Contains(p.Text, "bad") || p.Title != "Title" || p.Source != "http" || len(p.Links) != 1 || p.Links[0].URL != "https://public.example/next" {
		t.Fatal(p)
	}
	for _, addr := range []string{"https://public.example/redirect", "file:///tmp/private", "http://localhost/", "https://127.0.0.1", "https://10.0.0.1", "https://testuser@public.example/a", "https://[::ffff:127.0.0.1]/", "https://public.example:8443"} {
		if _, e := read(addr); e == nil {
			t.Fatal(addr)
		}
	}
	if count.Load() != 2 {
		t.Fatal("private request was sent", count.Load())
	}
	if _, e := s.readWebTool(ctx, v, "browser.page", json.RawMessage(`{"url":"https://public.example"}`)); e == nil {
		t.Fatal("browser actions off")
	}
	v.Enabled = false
	if _, e := read("https://public.example/start"); e == nil {
		t.Fatal("off")
	}
}
func TestWebMCPFallback(t *testing.T) {
	type query struct {
		Query string `json:"query"`
	}
	m := mcp.NewServer(&mcp.Implementation{Name: "fixture", Version: "1"}, nil)
	mcp.AddTool(m, &mcp.Tool{Name: "web_search", Description: "fixture"}, func(ctx context.Context, r *mcp.CallToolRequest, input query) (*mcp.CallToolResult, any, error) {
		if input.Query != "天气" {
			t.Error(input)
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: `{"results":[{"url":"https://example.org/source","title":"晴天"}]}`}}}, nil, nil
	})
	h := httptest.NewServer(mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return m }, nil))
	defer h.Close()
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) }))
	defer api.Close()
	s := &Server{}
	v := DefaultToolSettings()
	v.Search.BaseURL = api.URL
	v.Search.MCPTool = "mcp.docs.web_search"
	v.MCP = []MCPConnection{{ID: "docs", Enabled: true, URL: h.URL, AllowedTools: []string{"web_search"}}}
	result, e := s.executeBuiltin(context.Background(), "search.web", json.RawMessage(`{"query":"天气"}`), "", v)
	if e != nil || !strings.Contains(string(mustJSON(result)), "晴天") || !strings.Contains(string(mustJSON(result)), "mcp.docs.web_search") {
		t.Fatal(result, e)
	}
	fact := toolFactFor(ToolRun{Name: "search.web", State: "succeeded", Result: mustJSON(result)})
	if len(fact.Route) != 2 || !strings.Contains(fact.Route[0], "HTTP 503") || !strings.Contains(fact.Route[1], "mcp.docs.web_search") || !strings.Contains(fact.Source, "MCP 搜索") {
		t.Fatal(fact)
	}
	v.Search.DisableFallback = true
	if _, e = s.searchWithTools(context.Background(), v.Search, "天气", v.MCP); e == nil || !strings.Contains(cleanToolError(e), "503") {
		t.Fatal(e)
	}
}
func TestWebChromium(t *testing.T) {
	if os.Getenv("PARTNER_TEST_BROWSER") != "1" {
		t.Skip("set PARTNER_TEST_BROWSER=1 for isolated Chromium")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 70*time.Second)
	defer cancel()
	v := DefaultToolSettings().Search
	v.Browser = "local"
	if addr := os.Getenv("PARTNER_TEST_CDP"); addr != "" {
		v.Browser = "remote"
		v.CDPURL = addr
	}
	var pageVisits atomic.Int32
	s := &Server{webTransport: webFixture(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Authorization") != "" {
			t.Error("key leaked")
		}
		switch r.URL.Hostname() {
		case "www.bing.com", "www.baidu.com", "html.duckduckgo.com", "www.so.com":
			if r.URL.Query().Get("q") != "模拟 测试" && r.URL.Query().Get("wd") != "模拟 测试" {
				t.Error("bad query", r.URL)
			}
			content := `<div id="content_left"><div class="results"><li class="b_algo result res-list"><h2><a href="https://example.org/page">结果标题</a></h2><time datetime="` + time.Now().Format(time.RFC3339) + `"></time><p>结果摘要</p></li></div></div>`
			return webResponse(r, content), nil
		case "example.org":
			pageVisits.Add(1)
			return webResponse(r, `<html><title>JS title</title><main><input type="search"><details><summary>details</summary><p>展开正文</p></details><div id="onlyJS"></div></main><script>setTimeout(()=>document.querySelector('#onlyJS').innerText="动态内容".repeat(40),50); document.querySelector('input').oninput=e=>document.querySelector('summary').textContent=e.target.value;</script></html>`), nil
		default:
			return nil, fmt.Errorf("unexpected host")
		}
	})}
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(429) }))
	defer api.Close()
	for _, engine := range []string{"bing", "baidu", "duckduckgo", "so360"} {
		v.Engine = engine
		if engine == "baidu" {
			v.BaseURL = api.URL
		}
		if engine == "duckduckgo" {
			v.Strategy = "browser_only"
		}
		v.recent = true
		result, e := s.webSearch(ctx, v, "模拟 测试")
		if e != nil || !strings.Contains(string(mustJSON(result)), "结果标题") || !strings.Contains(string(mustJSON(result)), "browser."+engine) {
			t.Fatalf("engine=%s result=%v err=%v", engine, result, e)
		}
		if result.BrowserRuntime != "browser."+v.Browser {
			t.Fatal(result.BrowserRuntime)
		}
		if engine == "baidu" {
			fact := toolFactFor(ToolRun{Name: "search.web", State: "succeeded", Result: mustJSON(result)})
			if result.Attempts != 2 || len(fact.Route) != 2 || !strings.Contains(fact.Route[0], "HTTP 429") || !strings.Contains(fact.Source, "百度") || fact.Runtime != readLabel("browser."+v.Browser) {
				t.Fatal(fact)
			}
		}
	}
	v.Strategy = "auto"
	result, e := s.readWebTool(ctx, v, "web.read", json.RawMessage(`{"url":"https://example.org/page"}`))
	if e != nil || !strings.Contains(string(mustJSON(result)), "动态内容") || pageVisits.Load() != 2 {
		t.Fatal(result, e, pageVisits.Load())
	}
	v.Interactions = true
	screenshot := false
	ctx = context.WithValue(ctx, webImageKey{}, func(img ImageInput) error {
		screenshot = img.ContentType == "image/png" && len(img.Data) > 100
		return nil
	})
	result, e = s.readWebTool(ctx, v, "browser.page", json.RawMessage(`{"url":"https://example.org/page","actions":[{"action":"input","selector":"input","text":"query_value"},{"action":"click","selector":"summary"},{"action":"scroll","pixels":120}],"screenshot":true}`))
	if e != nil || !strings.Contains(string(mustJSON(result)), "query_value") || !strings.Contains(string(mustJSON(result)), "展开正文") || !screenshot {
		t.Fatal(result, e, screenshot)
	}
}

func TestWebDNSGuard(t *testing.T) {
	for _, tc := range []struct {
		host, port, ip string
		opt, allowed   bool
	}{
		{"www.bing.com", "443", "198.18.3.9", false, false},
		{"www.bing.com", "443", "198.18.3.9", true, true},
		{"www.bing.com", "80", "198.18.3.9", true, false},
		{"198.18.3.9", "443", "198.18.3.9", true, false},
		{"public.example", "443", "fc00::3dd", true, false},
		{"public.example", "443", "127.0.0.1", true, false},
		{"public.example", "443", "10.0.0.3", true, false},
		{"public.example", "443", "8.8.8.8", false, true},
	} {
		if webDialAllowed(tc.host, tc.port, netip.MustParseAddr(tc.ip), tc.opt) != tc.allowed {
			t.Fatal(tc)
		}
	}
}

func TestWebChatSearchThenRead(t *testing.T) {
	var planned, searched, followUps atomic.Int32
	p := providerFunc(func(ctx context.Context, profile Profile, m []ModelMessage, emit func(string) error) error {
		raw := string(mustJSON(m))
		if strings.Contains(raw, "刚刚通过什么搜出来的") {
			for _, want := range []string{"recent_tool_usage", "turns_ago", "SearXNG", "Google", "museum.example", "提取到网页正文", "HTTP 直接读取", "search_order_now", "百度"} {
				if !strings.Contains(raw, want) {
					t.Errorf("missing %q from follow-up context (planner=%t)", want, strings.HasPrefix(m[0].Content, toolPlannerPrompt))
				}
			}
			if strings.Contains(raw, "PRIVATE_SNIPPET") || strings.Contains(raw, "PRIVATE_QUERY") || strings.Contains(raw, "PRIVATE_PAGE") {
				t.Error("old payload leaked")
			}
			followUps.Add(1)
			if strings.HasPrefix(m[0].Content, toolPlannerPrompt) {
				return emit(`{"calls":[]}`)
			}
			if !strings.Contains(raw, "available_tools_now") || strings.Contains(raw, "current_tool_usage\\\":") {
				t.Error("ambiguous tool inventory")
			}
			return emit("上次用的是 SearXNG，也打开了博物馆网页。")
		}
		if strings.HasPrefix(m[0].Content, toolPlannerPrompt) {
			switch planned.Add(1) {
			case 1:
				if !strings.Contains(raw, "web.read") {
					t.Error("missing read tool")
				}
				return emit(`{"calls":[{"name":"search.web","arguments":{"query":"展览时间 PRIVATE_QUERY"}}]}`)
			case 2:
				if !strings.Contains(raw, "https://museum.example/exhibit") {
					t.Error("source missing")
				}
				return emit(`{"calls":[{"name":"web.read","arguments":{"url":"https://museum.example/exhibit"}}]}`)
			default:
				return emit(`{"calls":[]}`)
			}
		}
		if !strings.Contains(raw, "开幕日期为周六") || !strings.Contains(raw, "SearXNG 聚合搜索") || !strings.Contains(raw, "current_tool_usage") {
			t.Error("answer has no page evidence")
		}
		return emit("周六开幕。[来源](https://museum.example/exhibit)")
	})
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		searched.Add(1)
		writeJSON(w, 200, map[string]any{"results": []webHit{{URL: "https://museum.example/exhibit", Title: "展览", Engine: "google", Content: "PRIVATE_SNIPPET"}}})
	}))
	defer api.Close()
	app, c := testServer(t, p, "")
	app.webTransport = webFixture(func(r *http.Request) (*http.Response, error) {
		return webResponse(r, "<article>开幕日期为周六 PRIVATE_PAGE"+strings.Repeat("展览介绍。", 26)+"</article>"), nil
	})
	cfg := DefaultSettings()
	cfg.Memory.Enabled = false
	cfg.Tools.Enabled = true
	cfg.Tools.Search.BaseURL = api.URL
	cfg.Profiles[0].BaseURL = "http://fixture"
	cfg.Profiles[0].Model = "fixture"
	cfg.Profiles[0].APIKeyEnv = ""
	if e := app.Store.SaveSettings(context.Background(), cfg); e != nil {
		t.Fatal(e)
	}
	conv := decoded[Conversation](t, c.request("POST", "/api/conversations", nil, 201))
	stream := string(c.request("POST", "/api/conversations/"+conv.ID+"/messages", map[string]string{"content": "请联网查一下展览时间并给我来源"}, 200))
	runs, err := app.Store.ToolRuns(context.Background(), conv.ID)
	if err != nil || len(runs) != 2 || planned.Load() != 3 || !strings.Contains(stream, "周六开幕") {
		t.Fatal(err, len(runs), planned.Load(), boundedText(stream, 200))
	}
	var searchParent string
	if err := app.Store.db.QueryRow(`SELECT parent.attrs->>'tool' FROM agent_spans s JOIN agent_spans parent ON s.trace_id=parent.trace_id AND s.parent_id=parent.id WHERE s.kind='search'`).Scan(&searchParent); err != nil || searchParent != "search.web" {
		t.Fatal(err, searchParent)
	}
	// The current engine is not evidence about how a previous result was found.
	cfg.Tools.Search.Strategy = "browser_only"
	cfg.Tools.Search.Engine = "baidu"
	if err := app.Store.SaveSettings(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	second := string(c.request("POST", "/api/conversations/"+conv.ID+"/messages", map[string]string{"content": "刚刚通过什么搜出来的？有没有看原网页？"}, 200))
	runs, err = app.Store.ToolRuns(context.Background(), conv.ID)
	if err != nil || len(runs) != 2 || followUps.Load() != 2 || searched.Load() != 1 || !strings.Contains(second, "上次用的是 SearXNG") {
		t.Fatal(err, len(runs), followUps.Load(), searched.Load(), boundedText(second, 250))
	}
}
