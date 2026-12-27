package companion

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func purposeFixtureSettings(address string) Settings {
	s := invocationSettings(address)
	s.Voice.Transport = "vad_http"
	s.Memory.Enabled, s.Memory.SummaryEnabled, s.Tools.Enabled = true, true, true
	for _, capability := range []string{"vision", "image", "stt", "tts", "embedding", "rerank"} {
		p := s.Profiles[0]
		p.ID, p.Name, p.Kind = "purpose-"+capability, "合成"+capability, operationKind(capability)
		p.Operations = map[string]ModelOperation{capability: {Capability: capability, Protocol: "generic.http_json", Version: 1, Invocation: "request_response", Paths: map[string]string{capability: "/" + capability}, Parameters: OperationParameters{ModelID: "fixture-" + capability}}}
		s.Bindings[capability] = ModelBinding{ModelID: p.ID, Operation: capability, Invocation: "request_response"}
		s.Profiles = append(s.Profiles, p)
	}
	for _, spec := range []struct{ role, capability, protocol string }{{"realtime_stt", "stt_stream", "openai.realtime.transcription"}, {"realtime_tts", "tts_stream", "volc.tts.websocket"}} {
		p := s.Profiles[0]
		p.ID, p.Name, p.Kind = "purpose-"+spec.role, spec.role, operationKind(spec.capability)
		parameters := OperationParameters{ModelID: "fixture", ResourceID: "fixture-resource"}
		if spec.capability == "tts_stream" {
			parameters.Speech = &SpeechOptions{VoiceID: "fixture-voice"}
		}
		p.Operations = map[string]ModelOperation{"stream": {Capability: spec.capability, Protocol: spec.protocol, Version: 1, Invocation: "duplex_stream", Parameters: parameters}}
		s.Profiles = append(s.Profiles, p)
		s.Bindings[spec.role] = ModelBinding{ModelID: p.ID, Operation: "stream", Invocation: "duplex_stream"}
	}
	return s
}

func purposeFixtureRemote(t *testing.T) *httptest.Server {
	t.Helper()
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/image":
			writeJSON(w, 200, map[string]any{"images": []ImageInput{{Name: "fixture", ContentType: "image/png", Data: testPixel}}})
		case "/stt":
			writeJSON(w, 200, map[string]string{"text": "你好，请和我聊聊"})
		case "/tts":
			writeJSON(w, 200, map[string]any{"audio": map[string]string{"content_type": "audio/wav", "data": base64.StdEncoding.EncodeToString(pcmWAV(make([]byte, 16000)))}})
		case "/embedding":
			writeJSON(w, 200, map[string]any{"vectors": [][]float64{{1, 0}, {.9, .1}, {0, 1}}})
		case "/rerank":
			writeJSON(w, 200, map[string]any{"scores": []float64{.9, .1}})
		default:
			t.Errorf("unexpected upstream request %s", r.URL.Path)
			http.Error(w, "unexpected", 500)
		}
	}))
	t.Cleanup(remote.Close)
	return remote
}

func purposeFixtureText(ctx context.Context, p Profile, messages []ModelMessage, emit func(string) error) error {
	switch messages[0].Content {
	case memoryIntentPrompt:
		return emit(`{"action":"remember","confidence":1,"information":[{"category":"饮品偏好","quote":"我更喜欢无糖茶"}]}`)
	case automaticMemoryPrompt:
		return emit(`{"explicit_intent":true,"operations":[{"action":"upsert","key":"user.drink","content":"用户更喜欢无糖茶","kind":"preference","source_message_ids":["purpose-user"],"confidence":0.98,"importance":0.6}]}`)
	case conversationSummaryPrompt:
		return emit(`{"summary":"安排盆栽青岚浇水","working_state":{"goal":"给青岚浇水","constraints":["不要安排在周末"],"open_questions":[]}}`)
	case toolPlannerPrompt:
		return emit(`{"calls":[{"name":"clock.now","arguments":{}}],"question":""}`)
	}
	return emit("青岚。你好，很高兴和你聊聊。")
}

func purposeFixtureApp(t *testing.T, provider ChatProvider) (*Server, testClient, Settings) {
	t.Helper()
	store := testStore(t)
	s := purposeFixtureSettings(purposeFixtureRemote(t).URL)
	if e := s.Validate(); e != nil {
		t.Fatal(e)
	}
	if e := store.SaveSettings(context.Background(), s); e != nil {
		t.Fatal(e)
	}
	if e := store.BootstrapCatalog(context.Background(), s); e != nil {
		t.Fatal(e)
	}
	app := NewServer(store, provider, Config{AccessToken: "purpose-test-owner"})
	host := httptest.NewServer(app)
	t.Cleanup(func() { _ = app.Shutdown(context.Background()); host.Close() })
	return app, testClient{t: t, url: host.URL, token: "purpose-test-owner"}.withAdmin(store), s
}

func purposeStatuses(t *testing.T, client testClient) map[string]CapabilityStatus {
	t.Helper()
	var out struct {
		Statuses map[string]CapabilityStatus `json:"statuses"`
	}
	if e := json.Unmarshal(client.request("GET", "/api/capabilities?platform=desktop_web", nil, 200), &out); e != nil {
		t.Fatal(e)
	}
	return out.Statuses
}

// 验证使用真实用途绑定，但只向模型发出预设业务样例，不应写入日常聊天或个人记忆。
func TestPurposeSamplesUseActualBindingsWithoutPersonalWrites(t *testing.T) {
	var calls atomic.Int32
	app, client, _ := purposeFixtureApp(t, providerFunc(func(ctx context.Context, p Profile, m []ModelMessage, emit func(string) error) error {
		if p.purpose != "purpose_validation" {
			t.Error("wrong usage purpose", p.purpose)
		}
		if (m[0].Content == automaticMemoryPrompt || m[0].Content == conversationSummaryPrompt) && p.resolvedOperation.Invocation != "request_response" {
			t.Error("ignored inherited purpose invocation")
		}
		calls.Add(1)
		return purposeFixtureText(ctx, p, m, emit)
	}))
	app.VoiceProvider = purposeVoice{asr: &purposeASR{final: true}}
	for _, role := range []string{"chat", "information", "memory", "summary", "tools", "vision", "image", "stt", "tts", "embedding", "rerank", "realtime_stt", "realtime_tts", "realtime"} {
		t.Run(role, func(t *testing.T) {
			payload := map[string]any{"verification_key": purposeStatuses(t, client)[role].VerificationKey}
			if role == "stt" || role == "realtime_stt" || role == "realtime" {
				payload["audio"] = diagnosticAudio{Name: "human.wav", ContentType: "audio/wav", Data: base64.StdEncoding.EncodeToString(pcmWAV(make([]byte, 320000)))}
			}
			result := decoded[purposeCheckResult](t, client.request("POST", "/api/admin/purposes/"+role+"/verify", payload, 200))
			if !result.OK || result.Stale || len(result.Steps) < 3 {
				t.Fatalf("%+v", result)
			}
			if got := purposeStatuses(t, client)[role]; got.State != "available" || got.Scope != "purpose_sample" {
				t.Fatal(got)
			}
		})
	}
	if calls.Load() < 6 {
		t.Fatal("sample paths weren't executed")
	}
	settings, e := app.currentSettings(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	settings.Voice.Transport = "streaming"
	if e = app.Store.SaveSettings(context.Background(), settings); e != nil {
		t.Fatal(e)
	}
	if purposeStatuses(t, client)["realtime"].State != "unverified" {
		t.Fatal("changing call transport inherited old purpose success")
	}
	streamResult := decoded[purposeCheckResult](t, client.request("POST", "/api/admin/purposes/realtime/verify", map[string]any{"audio": diagnosticAudio{Name: "human.wav", ContentType: "audio/wav", Data: base64.StdEncoding.EncodeToString(pcmWAV(make([]byte, 16000)))}}, 200))
	if !streamResult.OK || streamResult.Audio == nil || !strings.Contains(strings.Join(streamResult.Steps, " "), "不包含本机麦克风") {
		t.Fatal(streamResult)
	}
	for _, table := range []string{"conversations", "messages", "memories", "reminders", "tool_runs", "message_audio"} {
		var n int
		if e := app.Store.db.QueryRow("SELECT count(*) FROM " + table).Scan(&n); e != nil || n != 0 {
			t.Fatal("sample wrote personal data", table, n, e)
		}
	}
	// A model test does not run a business sample, and vice versa.
	var n int
	if e := app.Store.db.QueryRow("SELECT count(*) FROM model_checks").Scan(&n); e != nil || n != 0 {
		t.Fatal("purpose checks polluted model diagnostics", n, e)
	}
}

func TestPurposeBindingsRequireReverificationEvenWhenRestored(t *testing.T) {
	_, client, _ := purposeFixtureApp(t, providerFunc(purposeFixtureText))
	modelResult := decoded[modelTestResult](t, client.request("POST", "/api/admin/models/binding-model/test?capability=chat&operation=chat&invocation=server_stream", map[string]any{}, 200))
	if !modelResult.OK || purposeStatuses(t, client)["chat"].State != "unverified" {
		t.Fatal("model diagnostics verified a purpose", modelResult)
	}
	for _, role := range []string{"chat", "memory"} {
		client.request("POST", "/api/admin/purposes/"+role+"/verify", map[string]any{}, 200)
	}
	initial := purposeStatuses(t, client)
	catalog := decoded[ModelCatalog](t, client.request("GET", "/api/admin/catalog", nil, 200))
	catalog = decoded[ModelCatalog](t, client.request("PUT", "/api/admin/catalog", catalog, 200))
	if purposeStatuses(t, client)["chat"].State != "available" {
		t.Fatal("no-op save invalidated result")
	}
	old := catalog.Bindings["chat"]
	b := old
	b.Invocation = "request_response"
	catalog.Bindings["chat"] = b
	catalog = decoded[ModelCatalog](t, client.request("PUT", "/api/admin/catalog", catalog, 200))
	changed := purposeStatuses(t, client)
	if changed["chat"].State != "unverified" || changed["chat"].VerificationKey == initial["chat"].VerificationKey || changed["memory"].State != "available" {
		t.Fatal("incorrect purpose invalidation", changed)
	}
	client.request("POST", "/api/admin/purposes/chat/verify", map[string]any{"verification_key": initial["chat"].VerificationKey}, 409)
	catalog.Bindings["chat"] = old
	client.request("PUT", "/api/admin/catalog", catalog, 200)
	if purposeStatuses(t, client)["chat"].State != "unverified" {
		t.Fatal("A→B→A revived old success")
	}
	client.request("POST", "/api/admin/purposes/chat/verify", map[string]any{}, 200)
	if purposeStatuses(t, client)["chat"].State != "available" {
		t.Fatal("could not reverify")
	}
}

func TestPurposeChangesDuringVerificationCannotVerifyNewBinding(t *testing.T) {
	started, resume := make(chan struct{}), make(chan struct{})
	app, client, _ := purposeFixtureApp(t, providerFunc(func(ctx context.Context, p Profile, m []ModelMessage, emit func(string) error) error {
		close(started)
		select {
		case <-resume:
		case <-ctx.Done():
			return ctx.Err()
		}
		return emit("青岚")
	}))
	done := make(chan purposeCheckResult, 1)
	go func() {
		done <- decoded[purposeCheckResult](t, client.request("POST", "/api/admin/purposes/chat/verify", map[string]any{}, 200))
	}()
	<-started
	client.request("POST", "/api/admin/purposes/chat/verify", map[string]any{}, 409)
	catalog := decoded[ModelCatalog](t, client.request("GET", "/api/admin/catalog", nil, 200))
	b := catalog.Bindings["chat"]
	b.Invocation = "request_response"
	catalog.Bindings["chat"] = b
	client.request("PUT", "/api/admin/catalog", catalog, 200)
	close(resume)
	result := <-done
	if !result.Stale || purposeStatuses(t, client)["chat"].State != "unverified" {
		t.Fatal(result)
	}
	var n int
	_ = app.Store.db.QueryRow("SELECT count(*) FROM purpose_checks").Scan(&n)
	if n != 0 {
		t.Fatal("stale check persisted")
	}
}

func TestPurposeFailureExpiryAuthenticationAndSampleValidation(t *testing.T) {
	app, client, _ := purposeFixtureApp(t, providerFunc(func(_ context.Context, _ Profile, _ []ModelMessage, emit func(string) error) error {
		return emit("不知道")
	}))
	result := decoded[purposeCheckResult](t, client.request("POST", "/api/admin/purposes/chat/verify", map[string]any{}, 200))
	if result.OK || purposeStatuses(t, client)["chat"].State != "failed" {
		t.Fatal("empty semantic validation", result)
	}
	anonymous := client
	anonymous.token = ""
	anonymous.request("POST", "/api/admin/purposes/chat/verify", map[string]any{}, 401)
	client.request("POST", "/api/admin/purposes/unknown/verify", map[string]any{}, 422)
	client.request("POST", "/api/admin/purposes/stt/verify", map[string]any{}, 422)
	client.request("POST", "/api/admin/purposes/realtime/verify", map[string]any{"audio": diagnosticAudio{Name: "fake.wav", ContentType: "audio/wav", Data: base64.StdEncoding.EncodeToString([]byte("RIFF"))}}, 422)
	_, e := app.Store.db.Exec("UPDATE purpose_checks SET success=true,checked_at=$1", time.Now().Add(-25*time.Hour))
	if e != nil {
		t.Fatal(e)
	}
	if got := purposeStatuses(t, client)["chat"]; got.State != "unverified" || !strings.Contains(got.Reason, "24小时") {
		t.Fatal(got)
	}
}

type purposeASR struct {
	final bool
	sent  atomic.Int64
}

func (a *purposeASR) Send(_ context.Context, b []byte) error { a.sent.Add(int64(len(b))); return nil }
func (a *purposeASR) Read(ctx context.Context) (ASREvent, error) {
	if a.final {
		return ASREvent{Type: "final", Text: "请和我聊天"}, nil
	}
	<-ctx.Done()
	return ASREvent{}, ctx.Err()
}
func (a *purposeASR) Close() {}

type purposeSpeech struct{}

func (purposeSpeech) Run(ctx context.Context, input <-chan string, emit func([]byte) error) error {
	for range input {
		if e := emit(make([]byte, 1920)); e != nil {
			return e
		}
	}
	return nil
}

type purposeVoice struct{ asr *purposeASR }

func (v purposeVoice) OpenASR(context.Context, Profile, VoiceSettings) (ASRStream, error) {
	return v.asr, nil
}
func (v purposeVoice) OpenTTS(context.Context, Profile) (SpeechStream, error) {
	return purposeSpeech{}, nil
}

func TestPurposeStreamingRequiresTranscriptAndActualAudio(t *testing.T) {
	s := &Server{VoiceProvider: purposeVoice{asr: &purposeASR{}}}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, e := s.checkStreamingASR(ctx, Profile{}, VoiceSettings{}, pcmWAV(make([]byte, 8000))); e == nil {
		t.Fatal("handshake-only marked verified")
	}
	asr := &purposeASR{final: true}
	s.VoiceProvider = purposeVoice{asr: asr}
	text, e := s.checkStreamingASR(context.Background(), Profile{}, VoiceSettings{}, pcmWAV(make([]byte, 8000)))
	if e != nil || text == "" || asr.sent.Load() != 40000 {
		t.Fatal(text, e, asr.sent.Load())
	}
	result := purposeCheckResult{}
	if e = s.checkStreamingTTS(context.Background(), Profile{}, []string{"你好", "再见"}, &result); e != nil || result.Audio == nil {
		t.Fatal(result, e)
	}
	data, _ := base64.StdEncoding.DecodeString(result.Audio.Data)
	if e = validateReplyAudio(data, "audio/wav"); e != nil {
		t.Fatal(e)
	}
	if fmt.Sprint(result.Audio.Name) != "purpose-stream.wav" {
		t.Fatal(result.Audio)
	}
}

func TestPurposeFingerprintIncludesGenerationBudgetAndFallbackDependencies(t *testing.T) {
	settings := invocationSettings("http://fixture")
	app := &Server{Provider: NewCompatibleProvider()}
	versions := map[string]int64{"chat": 1, "memory": 1, "summary": 1, "tools": 1}
	before := app.purposeFingerprint(settings, "chat", versions)
	settings.Profiles[0].MaxOutputTokens++
	if app.purposeFingerprint(settings, "chat", versions) == before {
		t.Fatal("changed output budget reused purpose verification")
	}
	before = app.purposeFingerprint(settings, "summary", versions)
	versions["memory"]++
	if app.purposeFingerprint(settings, "summary", versions) == before {
		t.Fatal("summary fallback lost dependency revision")
	}
	before = app.purposeFingerprint(settings, "tools", versions)
	versions["chat"]++
	if app.purposeFingerprint(settings, "tools", versions) == before {
		t.Fatal("tool fallback lost dependency revision")
	}
}
