package companion

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func globalFixture(url string) Settings {
	s := invocationSettings(url)
	other := invocationSettings(url).Profiles[0]
	other.ID = "second"
	other.Name = "备用"
	op := other.Operations["chat"]
	op.Parameters.ModelID = "backup"
	other.Operations["chat"] = op
	s.Profiles = append(s.Profiles, other)
	s.GlobalRouting = &GlobalRouting{Enabled: true, LogDays: 1}
	return s
}

// 从已保存的模型库测试全局候选与失败降级，确保路由计划能落到真实配置的成员。
func TestGlobalRoutingCatalogAndFallback(t *testing.T) {
	var calls atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var body struct{ Model string }
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.Model == "fixture-model" {
			w.WriteHeader(429)
			return
		}
		writeJSON(w, 200, map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": "backup answer"}}}})
	}))
	defer remote.Close()
	p := NewCompatibleProvider()
	s, c := testServer(t, p, "")
	ctx := context.Background()
	settings := globalFixture(remote.URL)
	settings.GlobalRouting = nil
	if err := s.Store.BootstrapCatalog(ctx, settings); err != nil {
		t.Fatal(err)
	}
	current := func() ModelCatalog { return decoded[ModelCatalog](t, c.request("GET", "/api/admin/catalog", nil, 200)) }
	cat := current()
	if cat.GlobalRouting != nil {
		t.Fatal("migration must not enable auto-routing")
	}
	cat.GlobalRouting = &GlobalRouting{Enabled: true, Strategy: "balanced", LogDays: 1, Failures: 1}
	fixed := cat.Bindings["chat"]
	fixed.Mode = "fixed"
	cat.Bindings["chat"] = fixed
	b := cat.Bindings["memory"]
	cat.GlobalRouting.Orders = map[string][]string{"memory": {"second"}}
	b.Mode = "prefer"
	cat.Bindings["memory"] = b
	cat.Bindings["summary"] = ModelBinding{Mode: "off"}
	c.request("PUT", "/api/admin/catalog", cat, 200)
	c.request("PUT", "/api/admin/catalog", cat, 409)
	cat = current()
	if !cat.GlobalRouting.Enabled || cat.Bindings["memory"].Invocation != "request_response" {
		t.Fatal("lost manual binding")
	}
	cfg, err := s.currentSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Profile("chat").route != nil || cfg.Profile("memory").route == nil || cfg.Profile("tools").route == nil || cfg.Profile("summary").ID != "" || cfg.Profile("embedding").route != nil {
		t.Fatal("bad scopes")
	}
	dryRun := func() globalPreview {
		return decoded[globalPreview](t, c.request("POST", "/api/admin/routing/preview", map[string]any{"policy": cat.GlobalRouting, "role": "memory", "text": "secret", "fault": "rate_limit"}, 200))
	}
	preview := dryRun()
	if calls.Load() != 0 || len(preview.Trace.Attempts) != 2 || preview.Trace.Result != "ok" || preview.Roles["chat"].Mode != "fixed" {
		t.Fatalf("bad preview %+v", preview)
	}
	var out strings.Builder
	err = p.Stream(ctx, cfg.Profile("memory"), []ModelMessage{{Role: "user", Content: "secret"}}, func(d string) error { out.WriteString(d); return nil })
	if err != nil || out.String() != "backup answer" || calls.Load() != 2 {
		t.Fatalf("fallback %s %v %d", out.String(), err, calls.Load())
	}
	trace := c.request("GET", "/api/admin/routers/@global/traces", nil, 200)
	if strings.Contains(string(trace), "secret") || !strings.Contains(string(trace), "rate_limit") {
		t.Fatal(string(trace))
	}
	preview = dryRun()
	if !preview.Health["binding-model"].Cooling || preview.Health["second"].Successes != 1 || len(preview.Trace.Order) != 1 {
		t.Fatalf("shared health %+v", preview)
	}
	if data := c.request("GET", "/api/settings", nil, 200); strings.Contains(string(data), "global_routing") {
		t.Fatal("exposed policy")
	}
	cat.GlobalRouting.Enabled = false
	c.request("PUT", "/api/admin/catalog", cat, 200)
	cfg, _ = s.currentSettings(ctx)
	if cfg.Profile("memory").ID != "binding-model" || cfg.Profile("memory").route != nil {
		t.Fatal("manual selection lost")
	}
}
func TestGlobalRoutingRulesIgnoreLegacyPricingAndRetainPrivacy(t *testing.T) {
	s := globalFixture("https://fixture.invalid")
	g := s.GlobalRouting
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	p := NewCompatibleProvider()
	rank := func(role string) routeTrace {
		plan := s.globalPlan(role)
		tr := plan.trace(role)
		p.rank(context.Background(), plan, routeInput{simulated: true, text: "分析", tokens: 200, label: "复杂", confidence: .9}, 1, &tr)
		return tr
	}
	g.Strategy = "free"
	if rank("chat").Order[0] == "备用" {
		t.Fatal("unknown prices misclassified")
	}
	s.Usage.Prices = []UsagePrice{{ModelID: "second", Currency: "CNY", Unit: "requests"}}
	if !slices.Equal(rank("chat").Order, []string{"TEST-MAP-BINDINGS"}) {
		t.Fatal("legacy pricing silently added a model")
	}
	g.Strategy = "cost"
	s.Usage.Prices = []UsagePrice{{ModelID: "binding-model", Currency: "CNY", Input: 1}, {ModelID: "second", Currency: "USD", Input: .1}}
	if rank("chat").Order[0] == "备用" {
		t.Fatal("compared mixed currencies")
	}
	g.Rules = []RouteRule{{Role: "chat", Member: "second", Contains: "分析"}}
	if rank("chat").Rule != 1 || rank("memory").Rule != 0 {
		t.Fatal("rule crossed purpose boundary")
	}
	g.Rules[0].Contains = ""
	g.Rules[0].Label = "复杂"
	g.Classifier = "second.chat"
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	if rank("chat").Rule != 1 {
		t.Fatal("semantic route not used")
	}
	g.Threshold = .99
	if rank("chat").Rule != 0 {
		t.Fatal("low confidence not degraded")
	}
	g.Strategy = "privacy"
	if s.Validate() == nil {
		t.Fatal("missing allowlist accepted")
	}
	g.Allowed = []string{"binding-api"}
	g.Excluded = []string{"second"}
	if s.Validate() == nil {
		t.Fatal("excluded decision model accepted")
	}
	g.Classifier = ""
	g.Rules = nil
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(rank("chat").Order, []string{"TEST-MAP-BINDINGS"}) {
		t.Fatal("excluded member used")
	}
	g.Excluded = append(g.Excluded, "binding-model")
	if s.Validate() == nil {
		t.Fatal("empty mandatory pool accepted")
	}
}
func TestGlobalRoutingSelectionAndLimits(t *testing.T) {
	s := globalFixture("http://fixture.invalid")
	s.Bindings = map[string]ModelBinding{"chat": {}, "memory": {}}
	s.ChatProfileID = ""
	s.MemoryProfileID = ""
	s.Profiles[0].ContextWindow = 8192
	if e := s.Validate(); e != nil {
		t.Fatal(e)
	}
	if s.Profile("chat").ID != "" || s.Profile("memory").ID != "" {
		t.Fatal("unassigned roles must not recruit library models")
	}
	s.GlobalRouting.Orders = map[string][]string{"chat": {"binding-model", "second"}, "memory": {"binding-model", "second"}}
	if len(s.Profile("chat").route.members) != 2 || len(s.Profile("memory").route.members) != 1 {
		t.Fatal("minimum window filtering")
	}
	p := NewCompatibleProvider()
	v := s.Profile("chat")
	for _, tc := range []struct {
		status int32
		commit bool
		single bool
		want   int
	}{{500, false, false, 2}, {403, false, false, 1}, {500, true, false, 1}, {429, false, true, 1}} {
		n := 0
		_, _ = routeCall(context.Background(), p, v, routeInput{single: tc.single}, func(_ context.Context, _ Profile, a *routeAttempt) (string, error) {
			n++
			if tc.commit {
				a.commit()
			}
			a.status.Store(tc.status)
			return "", errors.New("failed")
		})
		if n != tc.want {
			t.Fatalf("%+v got %d", tc, n)
		}
	}
	s.GlobalRouting.AttemptMS = 5
	p = NewCompatibleProvider()
	n := 0
	_, err := routeCall(context.Background(), p, s.Profile("chat"), routeInput{}, func(ctx context.Context, _ Profile, a *routeAttempt) (string, error) {
		n++
		if n == 1 {
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(time.Second):
				t.Fatal("timeout not enforced")
			}
		}
		return "ok", nil
	})
	if err != nil || n != 2 {
		t.Fatalf("timeout %d %v", n, err)
	}
}

func TestGlobalRoutingYAML(t *testing.T) {
	data, err := os.ReadFile("../../../docs/design/global-routing.example.yaml")
	if os.IsNotExist(err) {
		t.Skip("documentation not packaged")
	}
	if err != nil {
		t.Fatal(err)
	}
	doc, err := decodeDocument(data, DefaultSettings())
	if err != nil {
		t.Fatal(err)
	}
	c := catalogFromSettings(doc.Settings)
	if err = c.validate(); err != nil {
		t.Fatal(err)
	}
	s := c.apply(DefaultSettings())
	if s.Profile("memory").ID != "extra" || s.Profile("tools").route.prefer != "daily" || s.Profile("summary").route.op.Strategy != "priority" || len(s.Profile("chat").route.members) != 2 {
		t.Fatal("global policy lost")
	}
	raw, err := encodeDocument(DefaultDocument(s))
	if err != nil {
		t.Fatal(err)
	}
	again, err := decodeDocument(raw, DefaultSettings())
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(again.Settings.GlobalRouting.Orders["tools"], []string{"daily", "extra"}) {
		t.Fatal("ordered model IDs lost during YAML import/export")
	}
}

func idsOfCandidates(group []routeCandidate) []string {
	var ids []string
	for _, c := range group {
		ids = append(ids, c.Member)
	}
	return ids
}

func TestGlobalRoutingClassifierDegradesAndDoesNotRecurse(t *testing.T) {
	var calls atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer remote.Close()
	s := globalFixture(remote.URL)
	g := s.GlobalRouting
	g.Classifier = "second.chat"
	g.Rules = []RouteRule{{Role: "tools", Member: "second", Contains: "辅助"}, {Role: "chat", Member: "second", Contains: "直接"}, {Role: "chat", Label: "分析", Member: "second"}}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	p := NewCompatibleProvider()
	plan := s.Profile("chat").route
	for _, tc := range []struct {
		text  string
		rule  int
		calls int32
	}{{"直接", 2, 0}, {"你好", 0, 1}} {
		trace := plan.trace("chat")
		group, _ := p.rank(context.Background(), plan, routeInput{text: tc.text}, 1, &trace)
		// 决策模型失败时只保留默认绑定，未命中的规则目标不能作为备用。
		want := []string{"binding-model"}
		if tc.rule != 0 {
			want = []string{"second", "binding-model"}
		}
		if trace.Rule != tc.rule || calls.Load() != tc.calls || !slices.Equal(want, idsOfCandidates(group)) {
			t.Fatalf("%+v %#v", tc, trace)
		}
	}
	g.Strategy = "privacy"
	g.Allowed = []string{"other"}
	s.Bindings["chat"] = ModelBinding{Mode: "fixed", ModelID: "binding-model"}
	if s.Profile("chat").ID != "" {
		t.Fatal("fixed binding escaped privacy restriction")
	}
}

func TestGlobalRoutingVoiceAffinity(t *testing.T) {
	s := globalFixture("http://fixture.invalid")
	s.GlobalRouting.Orders = map[string][]string{"chat": {"binding-model", "second"}}
	if e := s.Validate(); e != nil {
		t.Fatal(e)
	}
	p := NewCompatibleProvider()
	ctx := withVoiceRoutes(context.Background())
	v := s.Profile("chat")
	call := func(ctx context.Context) string {
		id, e := routeCall(ctx, p, v, routeInput{live: true}, func(_ context.Context, m Profile, _ *routeAttempt) (string, error) { return m.ID, nil })
		if e != nil {
			t.Fatal(e)
		}
		return id
	}
	if call(ctx) != "binding-model" {
		t.Fatal("expected initial selection")
	}
	v.route.prefer = "second"
	if call(ctx) != "binding-model" || call(withVoiceRoutes(context.Background())) != "second" {
		t.Fatal("affinity must stay inside its session")
	}
}
func TestGlobalRoutingProtectedEmbeddingAndLocalOverride(t *testing.T) {
	s := globalFixture("https://fixture.invalid")
	c := catalogFromSettings(s)
	r := sampleRouter()
	r.Publish = true
	c.Routers = []ModelRouter{r}
	c.Bindings["chat"] = sampleBinding()
	if e := c.validate(); e != nil {
		t.Fatal(e)
	}
	cfg := c.apply(DefaultSettings())
	if cfg.Profile("chat").route.router != r.ID || cfg.Profile("memory").route.router != globalRouterID {
		t.Fatal("local override was lost")
	}
	cfg.Bindings["embedding"] = ModelBinding{Mode: "prefer", ModelID: "second"}
	if cfg.Validate() == nil {
		t.Fatal("embedding must remain pinned")
	}
	cfg.Bindings["embedding"] = ModelBinding{}
	cfg.Bindings["tools"] = ModelBinding{Mode: "off"}
	if cfg.Profile("tools").ID != "" {
		t.Fatal("disabled tools inherited parent")
	}
}

func TestGlobalRoutingExplicitOrder(t *testing.T) {
	s := globalFixture("http://fixture.invalid")
	g := s.GlobalRouting
	g.Strategy = "free"
	s.Usage.Prices = []UsagePrice{{ModelID: "binding-model", Currency: "CNY", Unit: "requests"}}
	g.Rules = []RouteRule{{Role: "chat", Contains: "test", Member: "binding-model"}, {Role: "chat", Label: "text", Member: "binding-model"}}
	g.Classifier = "binding-model.chat"
	g.Orders = map[string][]string{"chat": {"second", "binding-model"}}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	p := NewCompatibleProvider()
	v := s.Profile("chat")
	if v.route.classifier != nil || len(v.route.op.Rules) != 0 || s.Profile("memory").route.op.Strategy != "priority" {
		t.Fatal("local override changed other roles or still calls classifier")
	}
	var ids []string
	call := func(ctx context.Context, m Profile, a *routeAttempt) (string, error) {
		ids = append(ids, m.ID)
		if m.ID == "second" {
			a.status.Store(429)
			return "", errors.New("busy")
		}
		return "ok", nil
	}
	got, err := routeCall(context.Background(), p, v, routeInput{text: "test"}, call)
	if err != nil || got != "ok" || !slices.Equal(ids, g.Orders["chat"]) {
		t.Fatalf("custom order: %v %v", ids, err)
	}
	g.Orders["chat"] = []string{"second"}
	ids = nil
	if _, err = routeCall(context.Background(), p, s.Profile("chat"), routeInput{}, call); err == nil || !slices.Equal(ids, []string{"second"}) {
		t.Fatalf("escaped allowlist: %v", ids)
	}
	g.Excluded = []string{"second"}
	if s.Validate() == nil || len(s.globalPlan("chat").members) != 0 {
		t.Fatal("selection bypassed exclusion")
	}
	g.Excluded = nil
	s.Bindings["chat"] = ModelBinding{Mode: "prefer", ModelID: "binding-model"}
	if plan := s.globalPlan("chat"); len(plan.members) != 2 || plan.members[0].Member != "binding-model" {
		t.Fatal("local preferred model must precede ordered alternatives")
	}
	s.Bindings["chat"] = ModelBinding{Mode: "fixed", ModelID: "binding-model"}
	if s.Profile("chat").route != nil {
		t.Fatal("fixed model was routed")
	}
	for _, bad := range []map[string][]string{{"chat": {}}, {"chat": {"second", "second"}}, {"chat": {"missing"}}, {"embedding": {"second"}}, {"vision": {"second"}}, {"unknown": {"second"}}} {
		g.Orders = bad
		if s.Validate() == nil {
			t.Fatalf("invalid order accepted: %v", bad)
		}
	}
}

func TestGlobalRoutingPreviewMatchesPriority(t *testing.T) {
	s, c := testServer(t, NewCompatibleProvider(), "")
	ctx := context.Background()
	cfg := globalFixture("http://fixture.invalid")
	if err := s.Store.BootstrapCatalog(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	read := func() ModelCatalog { return decoded[ModelCatalog](t, c.request("GET", "/api/admin/catalog", nil, 200)) }
	cat := read()
	g := cat.GlobalRouting
	g.Orders = map[string][]string{"chat": {"second", "binding-model"}}
	c.request("PUT", "/api/admin/catalog", cat, 200)
	if !slices.Equal(read().GlobalRouting.Orders["chat"], g.Orders["chat"]) {
		t.Fatal("order lost after save")
	}
	preview := func() globalPreview {
		return decoded[globalPreview](t, c.request("POST", "/api/admin/routing/preview", map[string]any{"policy": g, "role": "chat", "fault": "rate_limit"}, 200))
	}
	out := preview()
	// 下拉候选和实际调用顺序分开。模型库有两个兼容模型，未设置顺序时只调用功能绑定。
	if row := out.Roles["memory"]; len(row.Matches) != 2 || !slices.Contains(row.Matches, "second") ||
		!slices.Contains(row.Matches, "binding-model") || row.DefaultID != "binding-model" || !slices.Equal(row.Order, []string{"binding-model"}) {
		t.Fatalf("library choices must not expand the call order: %+v", row)
	}
	if row := out.Roles["video"]; row.Matches == nil || len(row.Matches) != 0 {
		t.Fatalf("unsupported role should have an explicit empty list: %+v", row)
	}
	if row := out.Roles["chat"]; row.Limit != 2 || !slices.Equal(row.Order, g.Orders["chat"]) || !slices.Equal(row.Candidates, out.Trace.Order) || len(out.Trace.Attempts) != 2 {
		t.Fatalf("preview out of sync: %+v", row)
	}
	g.Orders = nil
	g.Rules = []RouteRule{{Role: "chat", Member: "second"}}
	g.Retry = []string{}
	out = preview()
	if row := out.Roles["chat"]; row.Limit != 1 || row.Order[0] != "second" || !slices.Equal(row.Candidates, out.Trace.Order) || len(out.Trace.Attempts) != 1 {
		t.Fatalf("explicit rule out of sync: %+v", row)
	}
}

// 即使保留旧的策略、尝试上限和报价，调度也必须按新指定的三项顺序逐一降级。
func TestGlobalRoutingOnlySelectedTargets(t *testing.T) {
	s := globalFixture("https://fixture.invalid")
	third := invocationSettings("https://fixture.invalid").Profiles[0]
	third.ID, third.Name = "third", "三号"
	s.Profiles = append(s.Profiles, third)
	g := s.GlobalRouting
	g.Strategy, g.Attempts = "balanced", 2
	g.Weights = []int{0, 0, 100, 0}
	s.Bindings["memory"] = ModelBinding{ModelID: "second", Strategy: "cost"}
	s.Usage.Prices = []UsagePrice{{ModelID: "third", Currency: "CNY", Unit: "requests"}}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	if plan := s.Profile("memory").route; len(plan.members) != 1 || plan.members[0].Member != "second" {
		t.Fatal("memory must retain its binding")
	}
	g.Orders = map[string][]string{"chat": {"second", "binding-model", "third"}}
	p := NewCompatibleProvider()
	var ids []string
	_, err := routeCall(context.Background(), p, s.Profile("chat"), routeInput{}, func(_ context.Context, m Profile, a *routeAttempt) (string, error) {
		ids = append(ids, m.ID)
		if m.ID == "third" {
			return "ok", nil
		}
		a.status.Store(429)
		return "", errors.New("busy")
	})
	if err != nil || !slices.Equal(ids, g.Orders["chat"]) {
		t.Fatal(ids, err)
	}
	g.Orders = nil
	g.Rules = []RouteRule{{Role: "chat", Member: "second", Contains: "数学"}, {Role: "chat", Member: "third", Contains: "翻译"}}
	plan := s.globalPlan("chat")
	for text, want := range map[string][]string{"闲聊": {"TEST-MAP-BINDINGS"}, "翻译": {"三号", "TEST-MAP-BINDINGS"}} {
		tr := plan.trace("chat")
		p.rank(context.Background(), plan, routeInput{simulated: true, text: text}, 1, &tr)
		if !slices.Equal(tr.Order, want) {
			t.Fatalf("%s: %v", text, tr.Order)
		}
	}
}
