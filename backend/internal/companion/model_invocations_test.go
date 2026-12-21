package companion

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func invocationSettings(address string) Settings {
	s := DefaultSettings()
	p := s.Profiles[0]
	p.ID = "binding-model"
	p.Name = "TEST-MAP-BINDINGS"
	p.Kind = "generation"
	p.EndpointID = "binding-api"
	p.Operations = map[string]ModelOperation{"chat": {Capability: "chat", Protocol: "openai.chat_completions", Version: 1, Invocation: "server_stream", Invocations: []string{"request_response", "server_stream"}, Parameters: OperationParameters{ModelID: "fixture-model"}}}
	s.Profiles = []Profile{p}
	s.Endpoints = []ModelEndpoint{{ID: p.EndpointID, Name: "Test API", Enabled: true, Adapter: "explicit", BaseURL: address, Auth: &EndpointAuth{Type: "none"}}}
	s.Bindings = map[string]ModelBinding{"chat": {ModelID: p.ID, Operation: "chat", Invocation: "server_stream"}, "memory": {ModelID: p.ID, Operation: "chat", Invocation: "request_response"}, "summary": {}, "tools": {}}
	return s
}
func TestInvocationBindingsSelectActualWireModeAndFallback(t *testing.T) {
	var mu sync.Mutex
	received := []bool{}
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Stream bool }
		_ = json.NewDecoder(r.Body).Decode(&body)
		mu.Lock()
		received = append(received, body.Stream)
		mu.Unlock()
		if body.Stream {
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"stream\"}}]}\n\ndata: [DONE]\n\n")
		} else {
			writeJSON(w, 200, map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": "complete"}}}})
		}
	}))
	defer remote.Close()
	s := invocationSettings(remote.URL)
	if e := s.Validate(); e != nil {
		t.Fatal(e)
	}
	provider := NewCompatibleProvider()
	for _, role := range []string{"chat", "memory", "tools", "summary"} {
		var text strings.Builder
		p := s.Profile(role)
		e := provider.Stream(context.Background(), p, []ModelMessage{{Role: "user", Content: "test"}}, func(delta string) error { text.WriteString(delta); return nil })
		if e != nil || text.Len() == 0 {
			t.Fatal(role, text.String(), e)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	want := []bool{true, false, true, false}
	for i, v := range want {
		if received[i] != v {
			t.Fatal("binding invocation was ignored", received)
		}
	}
	if s.Profiles[0].Operations["chat"].Invocation != "server_stream" {
		t.Fatal("binding mutated model default")
	}
}
func TestInvocationDeclarationsRejectInvalidCombinations(t *testing.T) {
	for _, kind := range []string{"empty", "duplicate", "unsupported", "default-not-declared", "binding-not-declared", "unknown-binding"} {
		t.Run(kind, func(t *testing.T) {
			s := invocationSettings("http://fixture")
			op := s.Profiles[0].Operations["chat"]
			switch kind {
			case "empty":
				op.Invocations = []string{}
			case "duplicate":
				op.Invocations = []string{"server_stream", "server_stream"}
			case "unsupported":
				op.Invocations = append(op.Invocations, "duplex_stream")
			case "default-not-declared":
				op.Invocations = []string{"request_response"}
			case "binding-not-declared":
				op.Invocations = []string{"server_stream"}
			case "unknown-binding":
				b := s.Bindings["memory"]
				b.Invocation = "invented"
				s.Bindings["memory"] = b
			}
			s.Profiles[0].Operations["chat"] = op
			if e := s.Validate(); e == nil {
				t.Fatal("invalid mode configuration accepted", kind)
			}
		})
	}
}
func TestPurposeInvocationMatrixAndLegacySingleMode(t *testing.T) {
	rules := purposeInvocations()
	if len(rules) != len(modelRoles) {
		t.Fatal("missing purpose declarations")
	}
	for _, role := range modelRoles {
		if len(rules[role]) == 0 {
			t.Fatal(role)
		}
	}
	if purposeInvocationIssue("realtime_stt", "request_response") == nil || purposeInvocationIssue("realtime_tts", "server_stream") == nil {
		t.Fatal("realtime workflow accepted a file-only invocation")
	}
	if e := purposeInvocationIssue("memory", "server_stream"); e != nil {
		t.Fatal("structured text collection can consume streams", e)
	}
	s := invocationSettings("http://fixture")
	op := s.Profiles[0].Operations["chat"]
	op.Invocations = nil
	s.Profiles[0].Operations["chat"] = op
	s.Bindings["memory"] = ModelBinding{ModelID: s.Profiles[0].ID, Operation: "chat"}
	if e := s.Validate(); e != nil {
		t.Fatal(e)
	}
	if s.Profile("memory").resolvedOperation.Invocation != "server_stream" {
		t.Fatal("old single-mode configuration changed")
	}
}
func TestBindingModeFindsOneMatchingConfigButRejectsAmbiguity(t *testing.T) {
	s := invocationSettings("http://fixture")
	original := s.Profiles[0].Operations["chat"]
	stream := original
	stream.Invocations = nil
	complete := original
	complete.Invocation = "request_response"
	complete.Invocations = nil
	s.Profiles[0].Operations = map[string]ModelOperation{"stream": stream, "complete": complete}
	for role, b := range s.Bindings {
		if b.ModelID != "" {
			b.Operation = ""
			s.Bindings[role] = b
		}
	}
	if e := s.Validate(); e != nil {
		t.Fatal(e)
	}
	if s.Profile("chat").operationID != "stream" || s.Profile("memory").operationID != "complete" {
		t.Fatal("mode did not select its config")
	}
	s.Profiles[0].Operations["other-stream"] = stream
	if e := s.Validate(); e == nil {
		t.Fatal("ambiguous configs selected silently")
	}
}
func TestInvocationBindingsPersistAndDiagnosticUsesSelectedMode(t *testing.T) {
	store := testStore(t)
	s := invocationSettings("http://fixture")
	if e := store.SaveSettings(context.Background(), s); e != nil {
		t.Fatal(e)
	}
	if e := store.BootstrapCatalog(context.Background(), s); e != nil {
		t.Fatal(e)
	}
	provider := providerFunc(func(ctx context.Context, p Profile, _ []ModelMessage, emit func(string) error) error {
		if p.resolvedOperation.Invocation != "request_response" {
			t.Error("diagnostic tested model default instead of selected mode")
		}
		return emit("OK")
	})
	app := httptest.NewServer(NewServer(store, provider, Config{}))
	defer app.Close()
	client := testClient{t: t, url: app.URL}.withAdmin(store)
	catalog := decoded[ModelCatalog](t, client.request("GET", "/api/admin/catalog", nil, 200))
	if catalog.Bindings["memory"].Invocation != "request_response" || len(catalog.Models[0].Operations["chat"].Invocations) != 2 {
		t.Fatal("catalog lost mode declaration or binding")
	}
	result := decoded[modelTestResult](t, client.request("POST", "/api/admin/models/binding-model/test?capability=chat&operation=chat&invocation=request_response", map[string]string{}, 200))
	if result.Invocation != "request_response" {
		t.Fatal(result)
	}
	client.request("POST", "/api/admin/models/binding-model/test?capability=chat&operation=chat&invocation=duplex_stream", map[string]string{}, 422)
	catalog.Bindings["chat"] = ModelBinding{ModelID: "binding-model", Operation: "chat", Invocation: "request_response"}
	client.request("PUT", "/api/admin/catalog", catalog, 200)
	settings, e := store.EffectiveSettings(context.Background(), nil)
	if e != nil || settings.Profile("chat").resolvedOperation.Invocation != "request_response" {
		t.Fatal("saved binding did not affect runtime", e)
	}
	catalog = decoded[ModelCatalog](t, client.request("GET", "/api/admin/catalog", nil, 200))
	invalid := catalog.Bindings["chat"]
	invalid.Invocation = "duplex_stream"
	catalog.Bindings["chat"] = invalid
	client.request("PUT", "/api/admin/catalog", catalog, 422)
}
