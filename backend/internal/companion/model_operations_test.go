package companion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func operationFixture(protocol, capability, mode, address string) Profile {
	p := DefaultSettings().Profiles[0]
	p.ID = "operation-test"
	p.Model = "old-model"
	p.EndpointID = "connection"
	p.Kind = operationKind(capability)
	p.Capabilities = []string{capability}
	p.Operations = map[string]ModelOperation{"selected": {Capability: capability, Protocol: protocol, Version: 1, Invocation: mode, EndpointID: p.EndpointID, Parameters: OperationParameters{ModelID: "explicit-model"}}}
	p.connections = map[string]ModelEndpoint{p.EndpointID: {ID: p.EndpointID, Name: "Test connection", Adapter: "explicit", BaseURL: address, Auth: &EndpointAuth{Type: "header_api_key", Header: "X-Model-Key", SecretRef: "PARTNER_MODEL_TEST"}, Headers: map[string]string{"X-Region": "test"}, Query: map[string]string{"region": "one"}, Enabled: true}}
	p.selectedOperation = "selected"
	return p
}
func TestExplicitOperationsSelectConnectionAndRejectAmbiguity(t *testing.T) {
	p := operationFixture("openai.responses", "chat", "server_stream", "https://one.example")
	p.Kind = "generation"
	p.Operations["other"] = p.Operations["selected"]
	p.selectedOperation = ""
	if _, _, err := p.operationFor("chat", ""); err == nil {
		t.Fatal("ambiguous operation accepted")
	}
	second := p.connections[p.EndpointID]
	second.ID = "second"
	second.BaseURL = "https://second.example"
	second.Auth = &EndpointAuth{Type: "none"}
	p.connections[second.ID] = second
	op := p.Operations["other"]
	op.EndpointID = second.ID
	op.Parameters.ModelID = "other-model"
	p.Operations["other"] = op
	p.selectedOperation = "other"
	resolved, err := p.forOperation("chat")
	if err != nil || resolved.BaseURL != second.BaseURL || resolved.Model != "other-model" || resolved.APIKeyEnv != "" {
		t.Fatal("operation selection lost", err)
	}
	if resolved.protocolID("chat") != "openai.responses" {
		t.Fatal("protocol was inferred from legacy fields")
	}
	if err = validateOperation("other", op, p); err != nil {
		t.Fatal(err)
	}
	if profileFingerprint(resolved, "") == profileFingerprint(p, "") {
		t.Fatal("selected operations share a fingerprint")
	}
}
func TestExplicitOperationValidation(t *testing.T) {
	tests := []struct {
		name string
		edit func(*ModelOperation, *Profile)
	}{
		{"version", func(op *ModelOperation, p *Profile) { op.Version = 2 }},
		{"unregistered", func(op *ModelOperation, p *Profile) { op.Protocol = "vendor.missing" }},
		{"mode", func(op *ModelOperation, p *Profile) { op.Invocation = "duplex_stream" }},
		{"capability", func(op *ModelOperation, p *Profile) { op.Capability = "embedding" }},
		{"kind", func(op *ModelOperation, p *Profile) { p.Kind = "speech" }},
		{"connection", func(op *ModelOperation, p *Profile) { op.EndpointID = "missing" }},
		{"params", func(op *ModelOperation, p *Profile) { op.Parameters.Speech = &SpeechOptions{VoiceID: "invalid"} }},
		{"path_escape", func(op *ModelOperation, p *Profile) { op.Paths = map[string]string{"chat": "//attacker.example"} }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := operationFixture("openai.responses", "chat", "server_stream", "https://example.test")
			op := p.Operations["selected"]
			tc.edit(&op, &p)
			if validateOperation("selected", op, p) == nil {
				t.Fatal("invalid configuration accepted")
			}
		})
	}
	for _, e := range []ModelEndpoint{{Auth: &EndpointAuth{Type: "unknown"}}, {Auth: &EndpointAuth{Type: "header_api_key", Header: "bad\r\nheader"}}, {Headers: map[string]string{"Authorization": "secret"}}, {Query: map[string]string{"api_key": "secret"}}} {
		if validateEndpointAuth(e) == nil {
			t.Fatal("invalid auth accepted")
		}
	}
}
func TestLegacyOperationMigrationIsDeterministicAndIdempotent(t *testing.T) {
	for _, preset := range serviceOptions().Models {
		for _, p := range preset.Models {
			before, _ := json.Marshal(p)
			migrateModelOperations(&p)
			after, _ := json.Marshal(p)
			if string(before) != string(after) {
				t.Fatal("preset migration is not idempotent", p.ID)
			}
			for id, op := range p.Operations {
				if op.Version != 1 || protocolRegistry[op.Protocol].Definition.ID == "" || id == "" {
					t.Fatal("non-executable preset", p.ID)
				}
			}
		}
	}
	p := DefaultSettings().Profiles[0]
	p.BaseURL = "https://openspeech.bytedance.com"
	p.Model = "volc.seedasr.auc"
	p.Adapter = "compatible"
	p.Capabilities = []string{"stt"}
	migrateModelOperations(&p)
	if p.Operations["stt"].Protocol != "openai.transcription" {
		t.Fatal("migration guessed protocol from hostname/model")
	}
}
func TestFallbackRolesInheritExplicitOperation(t *testing.T) {
	s := DefaultSettings()
	p := operationFixture("openai.responses", "chat", "server_stream", "https://example.test")
	p.Operations["other"] = p.Operations["selected"]
	p.selectedOperation = ""
	s.Profiles = []Profile{p}
	s.Endpoints = []ModelEndpoint{p.connections[p.EndpointID]}
	s.Bindings = map[string]ModelBinding{"chat": {ModelID: p.ID, Operation: "selected"}, "memory": {ModelID: p.ID, Operation: "other"}}
	s.ChatProfileID = p.ID
	s.MemoryProfileID = p.ID
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	if s.Profile("tools").operationID != "selected" || s.Profile("summary").operationID != "other" {
		t.Fatal("fallback roles lost explicit operation")
	}
}
func TestEmbeddingProtocolChangeInvalidatesIndexNamespace(t *testing.T) {
	p := operationFixture("openai.embeddings", "embedding", "request_response", "https://example.test")
	a, _ := p.forOperation("embedding")
	op := p.Operations["selected"]
	op.Protocol = "volc.multimodal_embeddings"
	p.Operations["selected"] = op
	b, _ := p.forOperation("embedding")
	if embeddingNamespace(a) == embeddingNamespace(b) {
		t.Fatal("different embedding protocols reuse an index")
	}
}
func TestProtocolConfigurationExampleRoundTrip(t *testing.T) {
	raw, err := os.ReadFile("../../../config/protocols.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := decodeDocument(raw, DefaultSettings())
	if err != nil {
		t.Fatal("example cannot be loaded", err)
	}
	c := catalogFromSettings(doc.Settings)
	if err = c.validate(); err != nil {
		t.Fatal("example catalog invalid", err)
	}
	if len(c.Models) != 7 || c.Bindings["stt"].Operation != "file" {
		t.Fatal("example lost typed operations")
	}
	s := testStore(t)
	if err = s.BootstrapCatalog(context.Background(), doc.Settings); err != nil {
		t.Fatal(err)
	}
	stored, err := s.Catalog(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	settings := stored.apply(DefaultSettings())
	if settings.Profile("stt").protocolID("stt") != "volc.asr.standard" || settings.Profile("memory").protocolID("chat") != "openai.responses" || settings.Profile("realtime_tts").ResponseFormat != "pcm" {
		t.Fatal("database lost operation choices")
	}
	if settings.Profile("stt").auth.Header != "X-Api-Key" {
		t.Fatal("database lost explicit auth")
	}
}
func TestGenerationProtocolsWireFormatsAndUsage(t *testing.T) {
	for _, protocol := range []string{"openai.chat_completions", "openai.responses", "anthropic.messages", "gemini.generate_content", "ollama.chat"} {
		for _, mode := range []string{"request_response", "server_stream"} {
			if protocol == "openai.chat_completions" && mode == "server_stream" {
				continue
			} // covered by existing SSE tests
			t.Run(protocol+"/"+mode, func(t *testing.T) {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Header.Get("X-Model-Key") != "test-key" || r.Header.Get("X-Region") != "test" || r.URL.Query().Get("region") != "one" || r.Header.Get("Authorization") != "" {
						t.Error("connection auth/headers/query not honored")
					}
					body, _ := io.ReadAll(r.Body)
					marker := map[string]string{"openai.chat_completions": "image_url", "openai.responses": "input_image", "anthropic.messages": "media_type", "gemini.generate_content": "inlineData", "ollama.chat": "images"}[protocol]
					if !strings.Contains(string(body), marker) || !strings.Contains(string(body), "explicit-model") && protocol != "gemini.generate_content" {
						t.Error("model/vision mapping missing", string(body))
					}
					if protocol == "gemini.generate_content" && !strings.Contains(r.URL.Path, "explicit-model:") {
						t.Error("Gemini model not in action path")
					}
					if protocol == "anthropic.messages" && r.Header.Get("anthropic-version") == "" {
						t.Error("missing native version")
					}
					sync := map[string]string{
						"openai.chat_completions": `{"choices":[{"message":{"content":"你好"}}],"usage":{"prompt_tokens":10,"completion_tokens":2}}`,
						"openai.responses":        `{"status":"completed","output":[{"content":[{"type":"output_text","text":"你好"}]}],"usage":{"input_tokens":10,"output_tokens":2}}`,
						"anthropic.messages":      `{"type":"message","content":[{"type":"text","text":"你好"}],"usage":{"input_tokens":8,"output_tokens":2,"cache_read_input_tokens":2}}`,
						"gemini.generate_content": `{"candidates":[{"content":{"parts":[{"text":"你好"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":10,"candidatesTokenCount":2}}`,
						"ollama.chat":             `{"message":{"content":"你好"},"done":true,"prompt_eval_count":10,"eval_count":2}`,
					}
					streams := map[string][]string{
						"openai.responses":        {`{"type":"response.output_text.delta","delta":"你好"}`, `{"type":"response.completed","response":{"usage":{"input_tokens":10,"output_tokens":2}}}`},
						"anthropic.messages":      {`{"type":"message_start","message":{"usage":{"input_tokens":8,"cache_read_input_tokens":2}}}`, `{"type":"content_block_delta","delta":{"type":"text_delta","text":"你好"}}`, `{"type":"message_delta","usage":{"output_tokens":2}}`, `{"type":"message_stop"}`},
						"gemini.generate_content": {sync["gemini.generate_content"]},
						"ollama.chat":             {`{"message":{"content":"你"},"done":false}`, `{"message":{"content":"好"},"done":true,"prompt_eval_count":10,"eval_count":2}`},
					}
					if mode == "request_response" {
						w.Header().Set("Content-Type", "application/json")
						fmt.Fprint(w, sync[protocol])
						return
					}
					if protocol == "ollama.chat" {
						w.Header().Set("Content-Type", "application/x-ndjson")
						for _, event := range streams[protocol] {
							fmt.Fprintln(w, event)
						}
						return
					}
					w.Header().Set("Content-Type", "text/event-stream")
					for _, event := range streams[protocol] {
						fmt.Fprintf(w, "data: %s\n\n", event)
					}
				}))
				defer server.Close()
				provider := NewCompatibleProvider()
				provider.ResolveSecret = func(string) string { return "test-key" }
				var usage UsageRecord
				provider.RecordUsage = func(_ context.Context, r UsageRecord) { usage = r }
				p := operationFixture(protocol, "vision", mode, server.URL)
				var text strings.Builder
				err := provider.StreamMultimodal(context.Background(), p, []ModelMessage{{Role: "system", Content: "系统"}, {Role: "user", Content: "看看", Images: []ImageInput{{ContentType: "image/png", Data: testPixel}}}}, func(d ProviderDelta) error { text.WriteString(d.Text); return nil })
				if err != nil || text.String() != "你好" {
					t.Fatal("generation failed", text.String(), err)
				}
				if usage.Input == nil || *usage.Input != 10 || usage.Output == nil || *usage.Output != 2 {
					t.Fatalf("native usage was not normalized: %+v", usage)
				}
			})
		}
	}
}
func TestGenerationRejectsMalformedAndUnfinishedResponses(t *testing.T) {
	for _, body := range []string{`not-json`, `data: {"type":"response.output_text.delta","delta":"partial"}` + "\n\n", `data: {"type":"response.failed"}` + "\n\n", `data: [DONE]` + "\n\n"} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, body)
		}))
		p := operationFixture("openai.responses", "chat", "server_stream", server.URL)
		err := NewCompatibleProvider().StreamMultimodal(context.Background(), p, nil, func(ProviderDelta) error { return nil })
		server.Close()
		if err == nil {
			t.Fatal("unfinished/bad response accepted", body)
		}
	}
}
func TestGenerationExecutionCancellation(t *testing.T) {
	stop := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-stop:
		}
	}))
	defer server.Close()
	defer close(stop)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	p := operationFixture("openai.responses", "chat", "request_response", server.URL)
	err := NewCompatibleProvider().StreamMultimodal(ctx, p, nil, func(ProviderDelta) error { return nil })
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("request ignored cancellation", err)
	}
}
