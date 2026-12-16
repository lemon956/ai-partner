package companion

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

func sampleRouter() ModelRouter {
	cfg := RouterConfig{}
	op := RouteOperation{ID: "reply", Name: "对话", Capability: "chat", Invocation: "request_response", Strategy: "priority", Attempts: 2, Retry: []string{"rate_limit", "unavailable", "invalid"}, LogDays: 2, Rules: []RouteRule{{Contains: "分析", Member: "strong"}}}
	for _, id := range []string{"fast", "strong", "judge"} {
		m := invocationSettings("").Profiles[0]
		m.ID = id
		m.Name = id
		o := m.Operations["chat"]
		o.Parameters.ModelID = id
		m.Operations["chat"] = o
		cfg.Members = append(cfg.Members, m)
		if id != "judge" {
			op.Targets = append(op.Targets, RouteTarget{Member: id, Operation: "chat"})
		}
	}
	cfg.Operations = []RouteOperation{op}
	return ModelRouter{ID: "test-route", Name: "测试路由", Draft: cfg, Enabled: true}
}
func sampleBinding() ModelBinding {
	return ModelBinding{RouterID: "test-route", Operation: "reply", Invocation: "request_response"}
}
func TestRouterCatalogLifecycle(t *testing.T) {
	var calls atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var body struct{ Model string }
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.Model == "fast" {
			w.WriteHeader(429)
			return
		}
		writeJSON(w, 200, map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": body.Model}}}})
	}))
	defer remote.Close()
	p := NewCompatibleProvider()
	s, c := testServer(t, p, "")
	if err := s.Store.BootstrapCatalog(context.Background(), invocationSettings(remote.URL)); err != nil {
		t.Fatal(err)
	}
	current := func() ModelCatalog { return decoded[ModelCatalog](t, c.request("GET", "/api/admin/catalog", nil, 200)) }
	save := func(cat ModelCatalog) ModelCatalog {
		return decoded[ModelCatalog](t, c.request("PUT", "/api/admin/catalog", cat, 200))
	}
	cat := current()
	cat.Routers = []ModelRouter{sampleRouter()}
	cat = save(cat)
	if cat.Routers[0].Active != 0 || len(cat.Models) != 1 {
		t.Fatal("draft leaked into model list")
	}
	cat.Bindings["chat"] = sampleBinding()
	c.request("PUT", "/api/admin/catalog", cat, 422)
	route := &cat.Routers[0]
	trace := decoded[routeTrace](t, c.request("POST", "/api/admin/routers/simulate", map[string]any{"id": route.ID, "config": route.Draft, "operation": "reply", "role": "chat", "text": "请分析"}, 200))
	if !slices.Equal(trace.Order, []string{"strong", "fast"}) || calls.Load() != 0 {
		t.Fatalf("simulation %+v", trace)
	}
	route.Publish = true
	cat = save(cat)
	if cat.Routers[0].Active != 1 || cat.Routers[0].Publish {
		t.Fatal("missing published config")
	}
	settings, err := s.currentSettings(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if settings.Profile("tools").route == nil || settings.Profile("memory").route != nil {
		t.Fatal("incorrect inheritance")
	}
	var buf strings.Builder
	err = p.Stream(context.Background(), settings.Profile("chat"), []ModelMessage{{Role: "user", Content: "secret-input"}}, func(text string) error { buf.WriteString(text); return nil })
	if err != nil || buf.String() != "strong" || calls.Load() != 2 {
		t.Fatalf("fallback %q %d %v", buf.String(), calls.Load(), err)
	}
	raw := c.request("GET", "/api/admin/routers/test-route/traces", nil, 200)
	logs := decoded[[]routeTrace](t, raw)
	if len(logs) != 1 || len(logs[0].Attempts) != 2 || strings.Contains(string(raw), "secret-input") {
		t.Fatalf("trace %s", raw)
	}
	cat = current()
	memberID := cat.RouterMemberIDs["test-route/strong"]
	if memberID == "" {
		t.Fatal("missing member usage id")
	}
	check := decoded[modelTestResult](t, c.request("POST", "/api/admin/models/"+memberID+"/test?capability=chat&operation=chat&invocation=request_response", map[string]string{"text": "fixture"}, 200))
	if !check.OK || check.ModelID != memberID {
		t.Fatalf("bad member check %+v", check)
	}
	cat.Routers[0].Draft.Operations[0].Strategy = "quality"
	cat.Routers[0].Publish = true
	cat = save(cat)
	cat.Routers[0].Active = 1
	cat = save(cat)
	if cat.Routers[0].activeConfig().Operations[0].Strategy != "priority" {
		t.Fatal("rollback failed")
	}
	cat.Routers[0].Versions[0].Operations[0].Name = "tamper"
	c.request("PUT", "/api/admin/catalog", cat, 422)
	cat = current()
	cat.Routers = []ModelRouter{}
	c.request("PUT", "/api/admin/catalog", cat, 422)
}
func TestRouterSelectionAndBoundaries(t *testing.T) {
	c := catalogFromSettings(invocationSettings("http://fixture.invalid"))
	r := sampleRouter()
	r.Publish = true
	c.Routers = []ModelRouter{r}
	c.Bindings["chat"] = sampleBinding()
	if err := c.validate(); err != nil {
		t.Fatal(err)
	}
	v := c.apply(DefaultSettings()).Profile("chat")
	p := NewCompatibleProvider()
	op := &v.route.op
	op.Failures = 1
	op.Cooldown = 60
	run := func(text string, commit bool) (string, error) {
		return routeCall(context.Background(), p, v, routeInput{text: text}, func(ctx context.Context, child Profile, a *routeAttempt) (string, error) {
			if child.Model == "fast" {
				if commit {
					a.commit()
				}
				a.status.Store(503)
				return "", fmt.Errorf("broken")
			}
			return child.Model, nil
		})
	}
	if val, e := run("分析", false); val != "strong" || e != nil {
		t.Fatal(val, e)
	}
	if _, e := run("你好", true); e == nil {
		t.Fatal("retried after commit")
	}
	if val, e := run("你好", false); val != "strong" || e != nil {
		t.Fatal(val, e)
	}
	op.MaxCost = 1
	tr := v.route.trace("chat")
	if list, _ := p.rank(context.Background(), v.route, routeInput{simulated: true}, 1, &tr); len(list) != 0 {
		t.Fatal("missing price treated as free")
	}
	c.Bindings["chat"] = ModelBinding{RouterID: r.ID, ModelID: "binding-model"}
	if c.validate() == nil {
		t.Fatal("accepted two targets")
	}
}
func TestRouterClassifierAndValidation(t *testing.T) {
	var n atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		var body struct{ Model string }
		_ = json.NewDecoder(r.Body).Decode(&body)
		result := map[string]string{"judge": `{"label":"think","confidence":0.92}`, "fast": "invalid", "strong": `{"answer":"ok"}`}[body.Model]
		writeJSON(w, 200, map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": result}}}})
	}))
	defer remote.Close()
	c := catalogFromSettings(invocationSettings(remote.URL))
	r := sampleRouter()
	r.Publish = true
	op := &r.Draft.Operations[0]
	op.Classifier = "judge.chat"
	op.Threshold = .85
	op.ValidateJSON = true
	op.Rules = []RouteRule{{Label: "think", Member: "strong"}}
	c.Routers = []ModelRouter{r}
	c.Bindings["memory"] = sampleBinding()
	if err := c.validate(); err != nil {
		t.Fatal(err)
	}
	v := c.apply(DefaultSettings()).Profile("memory")
	p := NewCompatibleProvider()
	for i, want := range []int32{2, 5} {
		if i == 1 {
			v.route.op.Threshold = .99
		}
		var buf strings.Builder
		err := p.Stream(context.Background(), v, []ModelMessage{{Role: "user", Content: "test"}}, func(text string) error { buf.WriteString(text); return nil })
		if err != nil || n.Load() != want || buf.String() != `{"answer":"ok"}` {
			t.Fatalf("%v %d %s", err, n.Load(), buf.String())
		}
	}
}

func TestRouterFileAndIndependentOperations(t *testing.T) {
	c := catalogFromSettings(invocationSettings("http://fixture.invalid/v1"))
	r := sampleRouter()
	op := r.Draft.Operations[0]
	op.ID = "extract"
	op.Purposes = []string{"memory", "summary"}
	op.ValidateJSON = true
	r.Draft.Operations = append(r.Draft.Operations, op)
	r.Publish = true
	c.Routers = []ModelRouter{r}
	c.Bindings["chat"] = sampleBinding()
	b := sampleBinding()
	b.Operation = "extract"
	c.Bindings["memory"] = b
	if err := c.validate(); err != nil {
		t.Fatal(err)
	}
	cfg := c.apply(DefaultSettings())
	bytes, err := encodeDocument(DefaultDocument(cfg))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := decodeDocument(bytes, DefaultSettings())
	if err != nil {
		t.Fatal(err)
	}
	for role, want := range map[string]string{"chat": "reply", "memory": "extract", "tools": "reply", "summary": "extract"} {
		v := doc.Settings.Profile(role)
		if v.route == nil || v.route.op.ID != want {
			t.Fatalf("%s did not route to %s", role, want)
		}
	}
	doc.Settings.Routers[0].Draft.Operations[0].Strategy = "cost"
	if doc.Settings.Profile("chat").route.op.Strategy != "priority" {
		t.Fatal("draft changed active config")
	}
}
func TestRouterConcurrentSelection(t *testing.T) {
	c := catalogFromSettings(invocationSettings("http://fixture.invalid/v1"))
	r := sampleRouter()
	r.Publish = true
	r.Draft.Operations[0].Strategy = "round_robin"
	c.Routers = []ModelRouter{r}
	c.Bindings["chat"] = sampleBinding()
	if err := c.validate(); err != nil {
		t.Fatal(err)
	}
	v := c.apply(DefaultSettings()).Profile("chat")
	p := NewCompatibleProvider()
	done := make(chan string, 40)
	for range 40 {
		go func() {
			result, err := routeCall(context.Background(), p, v, routeInput{}, func(_ context.Context, m Profile, _ *routeAttempt) (string, error) { return m.Model, nil })
			if err != nil {
				t.Error(err)
			}
			done <- result
		}()
	}
	n := 0
	for range 40 {
		if <-done == "fast" {
			n++
		}
	}
	if n != 20 {
		t.Errorf("round robin chose fast %d times", n)
	}
}
func TestRouterGuardrails(t *testing.T) {
	c := catalogFromSettings(invocationSettings("http://fixture.invalid/v1"))
	r := sampleRouter()
	r.Publish = true
	priceA, priceB := .015, .01
	op := &r.Draft.Operations[0]
	op.MaxCost = .02
	op.Targets[0].Cost = &priceA
	op.Targets[1].Cost = &priceB
	c.Routers = []ModelRouter{r}
	c.Bindings["chat"] = sampleBinding()
	if err := c.validate(); err != nil {
		t.Fatal(err)
	}
	v := c.apply(DefaultSettings()).Profile("chat")
	p := NewCompatibleProvider()
	count := 0
	_, err := routeCall(context.Background(), p, v, routeInput{}, func(ctx context.Context, child Profile, a *routeAttempt) (string, error) {
		count++
		a.status.Store(503)
		return "", fmt.Errorf("exception")
	})
	if count != 1 || err == nil {
		t.Fatalf("exceeded budget %d: %v", count, err)
	}
	for _, strategy := range []string{"cost", "fit", "least_busy", "quality", "weighted", "latency"} {
		v.route.op.Strategy = strategy
		trace := v.route.trace("chat")
		list, _ := p.rank(context.Background(), v.route, routeInput{simulated: true}, 1, &trace)
		if len(list) != 2 || strategy == "cost" && list[0].Member != "strong" {
			t.Fatalf("%s: %+v", strategy, trace)
		}
	}
	trace := v.route.trace("chat")
	if list, _ := p.rank(context.Background(), v.route, routeInput{simulated: true, tokens: 65536}, 1, &trace); len(list) > 0 || len(trace.Skips) != 2 {
		t.Fatalf("window check failed %+v", trace)
	}
}

func TestRouterClassifierScope(t *testing.T) {
	input := routeMessages([]ModelMessage{{Role: "system", Content: "secret prompt"}, {Role: "user", Content: `{"messages":[{"role":"user","content":"hello"},{"role":"assistant","content":"private"}],"existing_memories":["private"]}`}})
	if input.text != "hello" || routeUserText(`{"existing_memories":["private"]}`) != "" {
		t.Fatal("auxiliary data sent to classifier")
	}
}
func TestRouterYAMLExample(t *testing.T) {
	data, err := os.ReadFile("../../../docs/design/router-models.example.yaml")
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
	if err := c.validate(); err != nil {
		t.Fatal(err)
	}
	cfg := c.apply(DefaultSettings())
	if v := cfg.Profile("chat"); v.route == nil || len(v.route.members) != 2 || v.route.classifier != nil {
		t.Fatal("unexpected chat routing")
	}
	if cfg.Profile("memory").route != nil || cfg.Profile("summary").route == nil {
		t.Fatal("usage bindings changed")
	}
}
