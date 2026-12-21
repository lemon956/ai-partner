package companion

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/coder/websocket"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func compatibleFixture(t *testing.T, compat ProtocolCompatibility, cap, mode, address string) Profile {
	t.Helper()
	p := operationFixture(compat.ID, cap, mode, address)
	adapters, err := resolveCompatibilities([]ProtocolCompatibility{compat})
	if err != nil {
		t.Fatal(err)
	}
	p.adapters = adapters
	return p
}
func TestCompatibilityJSONPointerTransformIsDeterministic(t *testing.T) {
	raw := []byte(`{"source":{"text":"hello","status":"DONE"},"secret":"drop","list":[{"v":1},{"v":2}]}`)
	result, err := transformJSON(raw, JSONTransform{OnlyMapped: true, Copy: map[string]string{"/text": "/source/text", "/done": "/source/status", "/vectors": "/list/*/v"}, Values: map[string]map[string]any{"/done": {"DONE": true}}, Set: map[string]any{"/tenant": "{{parameters.extra.tenant}}"}}, map[string]any{"parameters": map[string]any{"extra": map[string]any{"tenant": "one"}}})
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	_ = json.Unmarshal(result, &out)
	if out["text"] != "hello" || out["done"] != true || out["tenant"] != "one" || out["secret"] != nil {
		t.Fatal(string(result))
	}
	if _, err = transformJSON(raw, JSONTransform{Set: map[string]any{"/bad": "{{missing}}"}}, nil); err == nil {
		t.Fatal("unknown binding was silently ignored")
	}
}
func TestCustomCompatibilityChatRequestAndResponse(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/custom/chat" || r.URL.Query().Get("region") != "custom" || r.Header.Get("X-Custom-Resource") != "tenant-resource-999" {
			t.Error("configured routing/headers lost", r.URL)
		}
		var input map[string]json.RawMessage
		_ = json.NewDecoder(r.Body).Decode(&input)
		if input["temperature"] != nil || input["stream_options"] != nil || input["max_tokens"] != nil || !strings.Contains(string(input["generation"]), "50000") {
			t.Error("request mapping ignored", input)
		}
		if string(input["tenant"]) != `"custom-tenant"` {
			t.Error("extra parameter binding ignored")
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"answer":{"message":"兼容响应"}}`)
	}))
	defer upstream.Close()
	fields := []ProtocolField{}
	compat := ProtocolCompatibility{ID: "operator.chat", Name: "自定义运营商", Driver: "openai.chat_completions", Version: 1, Fields: &fields, Paths: map[string]string{"chat": "/custom/chat"}, Wire: WireCompatibility{Headers: map[string]string{"X-Custom-Resource": "{{resource_id}}"}, Query: map[string]string{"region": "custom"}, Request: JSONTransform{Move: map[string]string{"/max_tokens": "/generation/max_new_tokens"}, Remove: []string{"/temperature", "/stream_options"}, Set: map[string]any{"/tenant": "{{parameters.extra.tenant}}"}}, Response: JSONTransform{OnlyMapped: true, Copy: map[string]string{"/choices/0/message/content": "/answer/message"}}}}
	p := compatibleFixture(t, compat, "chat", "request_response", upstream.URL)
	op := p.Operations["selected"]
	temperature := 7.5
	op.Parameters.Generation = &GenerationOptions{Temperature: &temperature, MaxOutputTokens: 50000, ContextWindow: 100000}
	op.Parameters.ResourceID = "tenant-resource-999"
	op.Parameters.Extra = map[string]any{"tenant": "custom-tenant"}
	p.Operations["selected"] = op
	if err := validateOperation("selected", op, p); err != nil {
		t.Fatal("framework forced a provider limit", err)
	}
	provider := NewCompatibleProvider()
	var text strings.Builder
	err := provider.StreamMultimodal(context.Background(), p, []ModelMessage{{Role: "user", Content: "测试"}}, func(d ProviderDelta) error { text.WriteString(d.Text); return nil })
	if err != nil || text.String() != "兼容响应" {
		t.Fatal(text.String(), err)
	}
	if protocolRegistry["openai.chat_completions"].Definition.Paths["chat"] != "/chat/completions" {
		t.Fatal("custom configuration mutated builtin driver")
	}
}
func TestGenericJSONCompatibilityCanAdaptProviderWithoutModel(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/asr" || r.URL.Query().Get("token") != "query-secret" {
			t.Error("query authentication lost")
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["sample"] != base64.StdEncoding.EncodeToString([]byte("test")) || body["model_id"] != nil {
			t.Error("generic input mapping lost", body)
		}
		writeJSON(w, 200, map[string]any{"data": map[string]string{"sentence": "自定义转写"}})
	}))
	defer upstream.Close()
	empty := ""
	compat := ProtocolCompatibility{ID: "private.asr", Name: "自托管识别", Driver: "generic.http_json", Version: 1, ModelField: &empty, Paths: map[string]string{"stt": "/v2/asr"}, Wire: WireCompatibility{Request: JSONTransform{OnlyMapped: true, Copy: map[string]string{"/sample": "/audio/data"}}, Response: JSONTransform{OnlyMapped: true, Copy: map[string]string{"/text": "/data/sentence"}}}}
	p := compatibleFixture(t, compat, "stt", "request_response", upstream.URL)
	op := p.Operations["selected"]
	op.Parameters.ModelID = ""
	p.Operations["selected"] = op
	e := p.connections[p.EndpointID]
	e.Auth = &EndpointAuth{Type: "query_api_key", Name: "token", SecretRef: "PARTNER_MODEL_TEST"}
	p.connections[p.EndpointID] = e
	provider := NewCompatibleProvider()
	provider.ResolveSecret = func(string) string { return "query-secret" }
	text, err := provider.Transcribe(context.Background(), p, []byte("test"), "any.audio")
	if err != nil || text != "自定义转写" {
		t.Fatal(text, err)
	}
}
func TestGenericJSONBodyAuthenticationAndMultimodalResults(t *testing.T) {
	wav := base64.StdEncoding.EncodeToString(silentWAV())
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["credential"] != "body-secret" {
			t.Error("body auth missing")
		}
		switch r.URL.Path {
		case "/image":
			writeJSON(w, 200, map[string]any{"images": []ImageInput{{Name: "sample", ContentType: "image/png", Data: testPixel}}})
		case "/tts":
			writeJSON(w, 200, map[string]any{"audio": map[string]string{"data": wav, "content_type": "audio/wav"}})
		case "/embedding":
			writeJSON(w, 200, map[string]any{"vectors": [][]float64{{1, 0}, {0, 1}}})
		case "/rerank":
			writeJSON(w, 200, map[string]any{"scores": []float64{.1, .9}})
		}
	}))
	defer upstream.Close()
	for _, cap := range []string{"image", "tts", "embedding", "rerank"} {
		t.Run(cap, func(t *testing.T) {
			compat := ProtocolCompatibility{ID: "custom." + cap, Name: cap, Driver: "generic.http_json", Version: 1, Paths: map[string]string{cap: "/" + cap}}
			p := compatibleFixture(t, compat, cap, "request_response", upstream.URL)
			e := p.connections[p.EndpointID]
			e.Auth = &EndpointAuth{Type: "body_api_key", Name: "/credential", SecretRef: "PARTNER_MODEL_TEST"}
			p.connections[p.EndpointID] = e
			provider := NewCompatibleProvider()
			provider.ResolveSecret = func(string) string { return "body-secret" }
			var err error
			switch cap {
			case "image":
				_, err = provider.GenerateImages(context.Background(), p, "test", nil)
			case "tts":
				_, _, err = provider.Synthesize(context.Background(), p, "test")
			case "embedding":
				_, err = provider.Embed(context.Background(), p, []string{"one", "two"})
			case "rerank":
				_, err = provider.Rerank(context.Background(), p, "query", []string{"one", "two"})
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
func TestGenericJSONSSEMappingAndTermination(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"fragment\":\"你好\",\"phase\":\"done\"}\n\n")
	}))
	defer upstream.Close()
	compat := ProtocolCompatibility{ID: "custom.sse", Name: "自定义事件", Driver: "generic.http_json", Version: 1, Wire: WireCompatibility{StreamFormat: "sse", Response: JSONTransform{OnlyMapped: true, Copy: map[string]string{"/text": "/fragment", "/done": "/phase"}, Values: map[string]map[string]any{"/done": {"done": true}}}}}
	p := compatibleFixture(t, compat, "chat", "server_stream", upstream.URL)
	text := ""
	err := NewCompatibleProvider().StreamMultimodal(context.Background(), p, nil, func(d ProviderDelta) error { text += d.Text; return nil })
	if err != nil || text != "你好" {
		t.Fatal(text, err)
	}
}
func TestGenericAsyncProviderAssignedTaskIDAndSnapshotRecovery(t *testing.T) {
	s := testStore(t)
	var submits, queries atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if r.URL.Path == "/submit-task" {
			submits.Add(1)
			if body["source"] != "http://intranet.example/audio.mp3" {
				t.Error("URL mapping lost", body)
			}
			writeJSON(w, 200, map[string]string{"provider_job": "remote-job-123"})
			return
		}
		if body["job"] != "remote-job-123" {
			t.Error("provider assigned ID lost", body)
		}
		if queries.Add(1) == 1 {
			writeJSON(w, 200, map[string]string{"phase": "WORKING"})
			return
		}
		writeJSON(w, 200, map[string]string{"phase": "FINISHED", "result": "异步兼容成功"})
	}))
	defer upstream.Close()
	compat := ProtocolCompatibility{ID: "custom.tasks", Name: "自定义异步服务", Driver: "generic.http_task", Version: 1, Paths: map[string]string{"stt": "/submit-task", "query": "/query-task"}, Task: &TaskCompatibility{IDSource: "server", Submit: WireCompatibility{Request: JSONTransform{OnlyMapped: true, Copy: map[string]string{"/source": "/audio_url"}}, Response: JSONTransform{OnlyMapped: true, Copy: map[string]string{"/task_id": "/provider_job"}}}, Query: WireCompatibility{Request: JSONTransform{OnlyMapped: true, Copy: map[string]string{"/job": "/task_id"}}, Response: JSONTransform{OnlyMapped: true, Copy: map[string]string{"/state": "/phase", "/text": "/result"}, Values: map[string]map[string]any{"/state": {"WORKING": "running", "FINISHED": "succeeded"}}}}}}
	profile := compatibleFixture(t, compat, "stt", "async_poll", upstream.URL)
	profile, _ = profile.forOperation("stt")
	provider := NewCompatibleProvider()
	provider.TaskStore = s
	task, err := provider.createModelTask(context.Background(), profile, "http://intranet.example/audio.mp3", nil, "")
	if err != nil || task.State != "submitted" {
		t.Fatal(task, err)
	}
	// Recover with only the DB snapshot. No current custom registry is required and submit must not run again.
	fresh := NewCompatibleProvider()
	fresh.TaskStore = s
	forceTaskPoll(t, s, task.ID)
	pending, err := fresh.advanceModelTask(context.Background(), task.ID)
	if err != nil || pending.State != "submitted" {
		t.Fatal(pending, err)
	}
	forceTaskPoll(t, s, task.ID)
	finished, err := fresh.advanceModelTask(context.Background(), task.ID)
	if err != nil || finished.State != "succeeded" || finished.Text != "异步兼容成功" || submits.Load() != 1 {
		t.Fatal(finished, err)
	}
}
func TestCompatibilityCatalogDatabaseAndYAMLRoundTrip(t *testing.T) {
	s := testStore(t)
	settings := DefaultSettings()
	empty := []ProtocolField{}
	settings.ProtocolCompatibilities = []ProtocolCompatibility{{ID: "company.chat", Name: "企业网关", Driver: "openai.chat_completions", Version: 1, Fields: &empty, Wire: WireCompatibility{Request: JSONTransform{Remove: []string{"/thinking"}}}}}
	c := catalogFromSettings(settings)
	if err := s.BootstrapCatalog(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
	stored, err := s.Catalog(context.Background())
	if err != nil || len(stored.ProtocolCompatibilities) != 1 {
		t.Fatal(stored, err)
	}
	stored.Models[0].Kind = "generation"
	stored.Models[0].Operations = map[string]ModelOperation{"chat": {Capability: "chat", Protocol: "company.chat", Version: 1, Invocation: "server_stream", Parameters: OperationParameters{ModelID: "company-model"}}}
	if err = s.SaveCatalog(context.Background(), *stored); err != nil {
		t.Fatal(err)
	}
	reloaded, err := s.Catalog(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	effective := reloaded.apply(DefaultSettings())
	if effective.Profile("chat").driverID() != "openai.chat_completions" {
		t.Fatal("compatibility registry was not restored")
	}
	manager := testManager(t)
	data, err := manager.ExportWithModels(effective)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := decodeDocument(data, DefaultSettings())
	if err != nil || len(doc.Settings.ProtocolCompatibilities) != 1 {
		t.Fatal("YAML lost compatibilities", err)
	}
	c.Revision = reloaded.Revision
	c.ProtocolCompatibilities = nil
	c.Models = reloaded.Models
	if err = s.SaveCatalog(context.Background(), c); err == nil {
		t.Fatal("deleting a referenced compatibility was accepted")
	}
}
func TestCompatibilitySchemaOverrideAndFingerprint(t *testing.T) {
	p := operationFixture("openai.chat_completions", "chat", "server_stream", "https://same.example")
	op := p.Operations["selected"]
	op.Parameters.ResourceID = "any-resource"
	op.Parameters.ModelID = "any-model"
	op.Execution.TimeoutSeconds = 86400
	op.Media.SampleRate = 44100
	// These identifiers and execution/media preferences are not provider product whitelists.
	if err := validateOperation("selected", op, p); err != nil {
		t.Fatal(err)
	}
	empty := []ProtocolField{}
	compat := ProtocolCompatibility{ID: "custom.schema", Name: "可配置限制", Driver: "openai.chat_completions", Version: 1, Fields: &empty}
	p = compatibleFixture(t, compat, "chat", "request_response", "https://same.example")
	p, _ = p.forOperation("chat")
	first := profileFingerprint(p, "")
	a := p.adapters[compat.ID]
	a.Definition.Wire.Request = JSONTransform{Set: map[string]any{"/organization": "other"}}
	p.adapters[compat.ID] = a
	if first == profileFingerprint(p, "") {
		t.Fatal("compatibility changes reuse stale capability checks")
	}
}

func TestCompatibilityTemplatesStayLiteralAndTransformsHaveStableOrder(t *testing.T) {
	bindings := map[string]any{"id": "{{id}}", "other": "a/b?c#d"}
	value, err := resolveTemplate("prefix-{{id}}-suffix", bindings)
	if err != nil || value != "prefix-{{id}}-suffix" {
		t.Fatal(value, err)
	}
	path, err := resolvePathTemplate("/tasks/{{other}}", bindings)
	if err != nil || path != "/tasks/a%2Fb%3Fc%23d" {
		t.Fatal(path, err)
	}
	transform := JSONTransform{Move: map[string]string{"/a": "/b", "/b": "/a"}, Set: map[string]any{"/nested": map[string]any{"first": 1}, "/nested/second": 2}}
	for range 20 {
		raw, err := transformJSON([]byte(`{"a":1,"b":2}`), transform, nil)
		if err != nil || string(raw) != `{"a":2,"b":1,"nested":{"first":1,"second":2}}` {
			t.Fatal(string(raw), err)
		}
	}
	for _, bad := range []ProtocolCompatibility{
		{ID: "custom.bad", Name: "bad", Driver: "not.installed", Version: 1},
		{ID: "custom.bad", Name: "bad", Driver: "generic.http_json", Version: 1, Invocations: []string{"duplex_stream"}},
		{ID: "custom.bad", Name: "bad", Driver: "generic.http_task", Version: 1, Task: &TaskCompatibility{IDSource: "guess"}},
	} {
		if _, err := resolveCompatibilities([]ProtocolCompatibility{bad}); err == nil {
			t.Fatal("unsupported implementation accepted", bad.ID)
		}
	}
}
func TestCompatibilityDeclaredConstraintsCanBeReplaced(t *testing.T) {
	limit := 3.0
	fields := []ProtocolField{{Path: "parameters.extra.retries", Label: "retries", Type: "number", Max: &limit, Required: true}}
	spec := ProtocolCompatibility{ID: "custom.schema", Name: "custom", Driver: "generic.http_json", Version: 1, Fields: &fields}
	p := compatibleFixture(t, spec, "chat", "request_response", "https://custom.example")
	op := p.Operations["selected"]
	op.Parameters.Extra = map[string]any{"retries": 4}
	if err := validateOperation("selected", op, p); err == nil {
		t.Fatal("declared constraint ignored")
	}
	op.Parameters.Extra["retries"] = 2
	if err := validateOperation("selected", op, p); err != nil {
		t.Fatal(err)
	}
	fields = []ProtocolField{}
	p.adapters, _ = resolveCompatibilities([]ProtocolCompatibility{spec})
	op.Parameters.Extra["retries"] = 99
	if err := validateOperation("selected", op, p); err != nil {
		t.Fatal("cleared fields still forced a provider rule", err)
	}
}
func TestCompatibilityMultipartFieldMapping(t *testing.T) {
	var called atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called.Add(1)
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Error(err)
		}
		file, header, err := r.FormFile("sample")
		if err != nil {
			t.Error(err)
		} else {
			defer file.Close()
			if header.Filename != "sample.m4a" {
				t.Error(header.Filename)
			}
		}
		if r.FormValue("selected_model") != "explicit-model" {
			t.Error("model rename lost")
		}
		writeJSON(w, 200, map[string]string{"text": "mapped multipart"})
	}))
	defer upstream.Close()
	spec := ProtocolCompatibility{ID: "custom.multipart", Name: "custom", Driver: "openai.transcription", Version: 1, Wire: WireCompatibility{MultipartFields: map[string]string{"file": "sample", "model": "selected_model"}}}
	p := compatibleFixture(t, spec, "stt", "request_response", upstream.URL)
	value, err := NewCompatibleProvider().Transcribe(context.Background(), p, []byte("test"), "sample.m4a")
	if err != nil || value != "mapped multipart" || called.Load() != 1 {
		t.Fatal(value, err)
	}
}
func TestCompatibilityPCMChunkBoundaries(t *testing.T) {
	input := make([]byte, 1280)
	for i := range 640 {
		input[i*2] = byte(i)
		input[i*2+1] = byte(i >> 8)
	}
	whole, err := newProtocolPCM(16000, 44100, 1, 2).convert(input)
	if err != nil {
		t.Fatal(err)
	}
	bridge := newProtocolPCM(16000, 44100, 1, 2)
	var chunks []byte
	for start := 0; start < len(input); {
		end := min(start+37, len(input))
		part, err := bridge.convert(input[start:end])
		if err != nil {
			t.Fatal(err)
		}
		chunks = append(chunks, part...)
		start = end
	}
	if !bytes.Equal(whole, chunks) {
		t.Fatalf("chunking changed PCM: whole=%d chunks=%d", len(whole), len(chunks))
	}
	if len(whole) < 7000 || len(whole) > 7100 {
		t.Fatal("incorrect resampling size", len(whole))
	}
	if _, err := newProtocolPCM(16000, 44100, 0, 1).convert(input); err == nil {
		t.Fatal("invalid PCM budget accepted")
	}
}
func TestCompatibilityWebSocketEventMappingAndAudioRate(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/custom/live" || r.URL.Query().Get("token") != "socket-secret" {
			t.Error("configured handshake lost", r.URL.Path)
		}
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		var init map[string]any
		if wsRead(ctx, conn, &init) != nil {
			return
		}
		session, _ := jsonPointer(init, "/session/audio/input/format/rate")
		if init["event"] != "start" || init["type"] != nil || session != float64(48000) {
			t.Error("init transform/rate lost", init)
		}
		_ = wsWrite(ctx, conn, map[string]string{"event": "ready"})
		var event map[string]string
		if wsRead(ctx, conn, &event) != nil {
			return
		}
		audio, err := base64.StdEncoding.DecodeString(event["audio"])
		if err != nil || event["event"] != "audio" || len(audio) < 3800 || len(audio) > 3840 {
			t.Error("audio bridge lost", len(audio), err)
		}
		_ = wsWrite(ctx, conn, map[string]string{"event": "finished", "transcript": "custom subtitles"})
		_, _, _ = conn.Read(ctx)
	}))
	defer upstream.Close()
	spec := ProtocolCompatibility{ID: "custom.ws", Name: "custom", Driver: "volc.asr.realtime", Version: 1, Defaults: map[string]any{"media": map[string]any{"sample_rate": 48000}}, Wire: WireCompatibility{Path: "/custom/live", OutgoingEvents: JSONTransform{Move: map[string]string{"/type": "/event"}, Values: map[string]map[string]any{"/event": {"session.create": "start", "input_audio_buffer.append": "audio"}}}, IncomingEvents: JSONTransform{Move: map[string]string{"/event": "/type"}, Values: map[string]map[string]any{"/type": {"ready": "session.created", "finished": "conversation.item.input_audio_transcription.completed"}}}}}
	p := compatibleFixture(t, spec, "stt_stream", "duplex_stream", upstream.URL)
	e := p.connections[p.EndpointID]
	e.Auth = &EndpointAuth{Type: "query_api_key", Name: "token", SecretRef: "PARTNER_MODEL_TEST"}
	p.connections[p.EndpointID] = e
	provider := NewCompatibleProvider()
	provider.ResolveSecret = func(string) string { return "socket-secret" }
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	stream, err := provider.OpenASR(ctx, p, DefaultVoiceSettings())
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	if err = stream.Send(ctx, make([]byte, 1280)); err != nil {
		t.Fatal(err)
	}
	event, err := stream.Read(ctx)
	if err != nil || event.Text != "custom subtitles" || event.Type != "final" {
		t.Fatal(event, err)
	}
}

func TestCompatibilityFrameworkExampleYAML(t *testing.T) {
	data, err := os.ReadFile("../../../config/protocol-compatibilities.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	document, err := decodeDocument(data, DefaultSettings())
	if err != nil {
		t.Fatal(err)
	}
	if len(document.Settings.ProtocolCompatibilities) != 3 {
		t.Fatal("example lost declarations")
	}
	if err := document.Settings.Validate(); err != nil {
		t.Fatal(err)
	}
	resolved := document.Settings.Profile("stt")
	if resolved.driverID() != "generic.http_json" {
		t.Fatal("example didn't select custom profile", resolved.driverID())
	}
}

func TestCompatibilityAdminAPIUsesSavedRegistry(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	if err := store.BootstrapCatalog(ctx, DefaultSettings()); err != nil {
		t.Fatal(err)
	}
	app := httptest.NewServer(NewServer(store, nil, Config{AccessToken: "framework-admin-test"}))
	defer app.Close()
	client := testClient{t: t, url: app.URL, token: "framework-admin-test"}.withAdmin(store)
	var catalog ModelCatalog
	if err := json.Unmarshal(client.request("GET", "/api/admin/catalog", nil, 200), &catalog); err != nil {
		t.Fatal(err)
	}
	fields := []ProtocolField{}
	catalog.ProtocolCompatibilities = []ProtocolCompatibility{{ID: "tenant.chat", Name: "API saved profile", Driver: "openai.chat_completions", Version: 3, Fields: &fields, Paths: map[string]string{"chat": "/tenant/infer"}}}
	client.request("PUT", "/api/admin/catalog", catalog, 200)
	var result struct{ Adapters, Drivers []ProtocolDefinition }
	if err := json.Unmarshal(client.request("GET", "/api/admin/protocols", nil, 200), &result); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, d := range result.Adapters {
		if d.ID == "tenant.chat" {
			found = d.Version == 3 && d.Paths["chat"] == "/tenant/infer" && len(d.Fields) == 0
		}
	}
	if !found || len(result.Drivers) != len(protocolRegistry) {
		t.Fatal("API did not resolve saved compatibility")
	}
	var options ServiceOptions
	if err := json.Unmarshal(client.request("GET", "/api/admin/service-presets", nil, 200), &options); err != nil {
		t.Fatal(err)
	}
	if len(options.Adapters) != len(protocolRegistry)+1 || len(options.Drivers) != len(protocolRegistry) {
		t.Fatal("admin model options lost custom profile")
	}
}

func TestCompatibilityChatAndRAGSupportServicesWithoutModelID(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("unconfigured auth forced")
		}
		if r.URL.Path == "/chat" {
			writeJSON(w, 200, map[string]string{"text": "no-model chat"})
			return
		}
		var input struct{ Inputs []string }
		_ = json.NewDecoder(r.Body).Decode(&input)
		vectors := [][]float32{}
		for range input.Inputs {
			vectors = append(vectors, []float32{1, 0, 0})
		}
		writeJSON(w, 200, map[string]any{"vectors": vectors})
	}))
	defer upstream.Close()
	store := testStore(t)
	settings := DefaultSettings()
	settings.Memory.Enabled = false
	settings.Memory.SummaryEnabled = false
	settings.ProtocolCompatibilities = []ProtocolCompatibility{{ID: "private.chat", Name: "no-model chat", Driver: "generic.http_json", Version: 1, Capabilities: []string{"chat"}, Paths: map[string]string{"chat": "/chat"}}, {ID: "private.embed", Name: "no-model embedding", Driver: "generic.http_json", Version: 1, Capabilities: []string{"embedding"}, Paths: map[string]string{"embedding": "/embed"}}}
	settings.Endpoints = []ModelEndpoint{{ID: "local", Name: "local", Adapter: "explicit", BaseURL: upstream.URL, Enabled: true, Auth: &EndpointAuth{Type: "none"}}}
	chat := settings.Profiles[0]
	chat.EndpointID = "local"
	chat.Model = ""
	chat.Kind = "generation"
	chat.Capabilities = []string{"chat"}
	chat.Operations = map[string]ModelOperation{"chat": {Capability: "chat", Protocol: "private.chat", Version: 1, Invocation: "request_response", Parameters: OperationParameters{}}}
	embed := chat
	embed.ID = "private-embedding"
	embed.Kind = "embedding"
	embed.Capabilities = []string{"embedding"}
	embed.Operations = map[string]ModelOperation{"embed": {Capability: "embedding", Protocol: "private.embed", Version: 1, Invocation: "request_response", Parameters: OperationParameters{}}}
	settings.Profiles = []Profile{chat, embed}
	settings.Bindings = map[string]ModelBinding{"chat": {ModelID: chat.ID, Operation: "chat"}, "embedding": {ModelID: embed.ID, Operation: "embed"}}
	settings.ChatProfileID = chat.ID
	settings.MemoryProfileID = chat.ID
	settings.EmbeddingProfileID = embed.ID
	ctx := context.Background()
	if err := store.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	server := NewServer(store, nil, Config{AccessToken: "optional-model-test"})
	app := httptest.NewServer(server)
	defer app.Close()
	client := testClient{t: t, url: app.URL, token: "optional-model-test"}
	conversation := decoded[Conversation](t, client.request("POST", "/api/conversations", map[string]string{}, 201))
	result := client.request("POST", "/api/conversations/"+conversation.ID+"/messages", map[string]string{"content": "hello"}, 200)
	if !bytes.Contains(result, []byte("no-model chat")) {
		t.Fatal("chat rejected optional model", string(result))
	}
	settings.Memory.Enabled = true
	if err := store.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	_, err := store.AddMemory(ctx, "偏爱乌龙茶", "preference", "", "active")
	if err != nil {
		t.Fatal(err)
	}
	worker := MemoryWorker{Store: store, Provider: server.Provider}
	if done, err := worker.RunOnce(ctx); err != nil || !done {
		t.Fatal("model-free embedding was not queued", done, err)
	}
	effective, err := store.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	memories, err := store.RecallRanked(ctx, effective, conversation.ID, "unrelated semantic query", NewCompatibleProvider())
	if err != nil || len(memories) != 1 {
		t.Fatal("model-free RAG unavailable", len(memories), err)
	}
}
func TestCompatibilityStreamingProfilesAllowDeclaredNoAuth(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/direct/tts" || r.Header.Get("Authorization") != "" || r.Header.Get("X-Api-Key") != "" {
			t.Error("declared no-auth/path was overridden")
		}
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		var init map[string]any
		if wsRead(ctx, conn, &init) != nil {
			return
		}
		_ = wsWrite(ctx, conn, map[string]string{"event": "ready"})
		for {
			var event map[string]string
			if wsRead(ctx, conn, &event) != nil {
				return
			}
			switch event["event"] {
			case "flush":
				_ = wsWrite(ctx, conn, map[string]string{"event": "audio", "audio": "AAA="})
				_ = wsWrite(ctx, conn, map[string]any{"event": "final", "is_final": true, "reason": "TTS_STREAM_FINAL_REASON_FLUSHED"})
			case "close":
				_ = wsWrite(ctx, conn, map[string]any{"event": "final", "is_final": true, "reason": "TTS_STREAM_FINAL_REASON_CLOSED"})
				return
			}
		}
	}))
	defer upstream.Close()
	store := testStore(t)
	settings := DefaultSettings()
	settings.Voice.Transport = "streaming"
	settings.Bindings = map[string]ModelBinding{}
	fields := []ProtocolField{}
	empty := ""
	settings.Endpoints = []ModelEndpoint{{ID: "local-stream", Name: "local", Adapter: "explicit", BaseURL: upstream.URL, Enabled: true, Auth: &EndpointAuth{Type: "none"}}}
	for _, c := range []struct{ id, driver, role, cap string }{{"custom.asr", "volc.asr.realtime", "realtime_stt", "stt_stream"}, {"custom.tts", "volc.tts.websocket", "realtime_tts", "tts_stream"}} {
		settings.ProtocolCompatibilities = append(settings.ProtocolCompatibilities, ProtocolCompatibility{ID: c.id, Name: c.id, Driver: c.driver, Version: 1, ModelField: &empty, Fields: &fields, Wire: WireCompatibility{Path: "/direct/tts"}})
		p := DefaultSettings().Profiles[0]
		p.ID = strings.ReplaceAll(c.id, ".", "-")
		p.Kind = operationKind(c.cap)
		p.EndpointID = "local-stream"
		p.Model = ""
		p.Capabilities = []string{c.cap}
		p.Operations = map[string]ModelOperation{"stream": {Capability: c.cap, Protocol: c.id, Version: 1, Invocation: "duplex_stream", Parameters: OperationParameters{}}}
		settings.Profiles = append(settings.Profiles, p)
		settings.Bindings[c.role] = ModelBinding{ModelID: p.ID, Operation: "stream"}
	}
	if err := store.SaveSettings(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
	server := NewServer(store, nil, Config{})
	configured, err := server.voiceProfiles(context.Background())
	if err != nil {
		t.Fatal("global call gate forced provider identity/key", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	stream, err := server.mediaProvider().OpenTTS(ctx, configured.Profile("realtime_tts"))
	if err != nil {
		t.Fatal("driver forced voice/model/key despite explicit compatibility", err)
	}
	texts := make(chan string, 1)
	texts <- "hello"
	close(texts)
	var audio []byte
	if err := stream.Run(ctx, texts, func(data []byte) error { audio = append(audio, data...); return nil }); err != nil || len(audio) != 2 {
		t.Fatal("configured no-auth TTS failed", len(audio), err)
	}
}
