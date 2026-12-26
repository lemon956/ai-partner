package companion

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

// 暂停后保留用途绑定便于恢复，同时从真实调用入口验证被停用的模型无法继续执行。
func TestCatalogPausePreservesBindingsAndBlocksCalls(t *testing.T) {
	var requests atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		writeJSON(w, 200, map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": "ok"}}}})
	}))
	defer upstream.Close()
	p := NewCompatibleProvider()
	app, client := testServer(t, p, "")
	ctx := context.Background()
	initial := invocationSettings(upstream.URL)
	if err := app.Store.BootstrapCatalog(ctx, initial); err != nil {
		t.Fatal(err)
	}
	load := func() ModelCatalog {
		return decoded[ModelCatalog](t, client.request("GET", "/api/admin/catalog", nil, 200))
	}
	setEnabled := func(active bool) Settings {
		cat := load()
		cat.Models[0].Enabled = active
		client.request("PUT", "/api/admin/catalog", cat, 200)
		saved := load()
		if saved.Models[0].Enabled != active || saved.Bindings["chat"].ModelID != "binding-model" || saved.Bindings["memory"].Invocation != "request_response" {
			t.Fatal("switch changed model or bindings")
		}
		cfg, err := app.currentSettings(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return cfg
	}
	cfg := setEnabled(false)
	for _, role := range []string{"chat", "memory", "tools", "summary"} {
		m := cfg.Profile(role)
		if m.ID != "binding-model" || m.Enabled {
			t.Fatalf("unexpected %s binding", role)
		}
		err := p.Stream(ctx, m, []ModelMessage{{Role: "user", Content: "test"}}, func(string) error { return nil })
		if err == nil || !strings.Contains(err.Error(), "暂停") {
			t.Fatalf("paused %s: %v", role, err)
		}
	}
	if requests.Load() != 0 {
		t.Fatal("paused request reached network")
	}
	statuses, err := app.capabilityStatuses(ctx, cfg, "web")
	if err != nil || statuses["chat"].State != "disabled" {
		t.Fatal("paused status", statuses["chat"], err)
	}
	cfg = setEnabled(true)
	if err := p.Stream(ctx, cfg.Profile("memory"), []ModelMessage{{Role: "user", Content: "test"}}, func(string) error { return nil }); err != nil || requests.Load() != 1 {
		t.Fatal("resume failed", err, requests.Load())
	}
}

func TestCatalogPauseGlobalFallbackAndClassifier(t *testing.T) {
	s := globalFixture("http://fixture.invalid")
	g := s.GlobalRouting
	order := []string{"binding-model", "second"}
	g.Orders = map[string][]string{"chat": slices.Clone(order)}
	g.Classifier = "binding-model.chat"
	g.Rules = []RouteRule{{Role: "memory", Member: "second", Label: "test"}}
	s.Bindings["memory"] = ModelBinding{Mode: "prefer", ModelID: "binding-model"}
	s.Profiles[0].Enabled = false
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	if s.globalClassifier() != nil || s.Profiles[0].Enabled {
		t.Fatal("paused classifier active")
	}
	for _, role := range []string{"chat", "memory"} {
		plan := s.globalPlan(role)
		if len(plan.members) != 1 || plan.members[0].Member != "second" || plan.classifier != nil {
			t.Fatal("paused model routed", role)
		}
	}
	s.Profiles[1].Enabled = false
	if err := s.Validate(); err != nil || s.Profile("chat").ID != "" {
		t.Fatal("all paused must remain unavailable", err)
	}
	g.Excluded = []string{"second", "binding-model"}
	if s.Validate() == nil {
		t.Fatal("pause must not bypass routing exclusions")
	}
	g.Excluded = nil
	s.Profiles[0].Enabled = true
	if err := s.Validate(); err != nil || s.globalClassifier() == nil || s.globalPlan("chat").members[0].Member != "binding-model" || !slices.Equal(g.Orders["chat"], order) {
		t.Fatal("resume lost saved route", err)
	}
}
