package companion

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestArkDiscoveryMapsDeclaredCapabilitiesWithoutGuessingPermissions(t *testing.T) {
	var metadata arkModelMetadata
	if err := json.Unmarshal([]byte(`{"id":"text-new","name":"新模型","status":"Published","api_supported":{"chat_completions":true},"modalities":{"input_modalities":["text","image"],"output_modalities":["text"]},"token_limits":{"context_window":131072,"max_output_token_length":16384},"features":{"structured_outputs":{"json_object":true}}}`), &metadata); err != nil {
		t.Fatal(err)
	}
	candidate, p := arkCandidateProfile(metadata, ModelEndpoint{ID: "ark"})
	if !candidate.Addable || candidate.Permission != "unverified" || !p.Supports("chat") || !p.Supports("vision") || p.ContextWindow != 131072 || p.StructuredOutput == nil || !*p.StructuredOutput {
		t.Fatal(candidate, p)
	}
	if p.Operations["chat"].EndpointID != "ark" || p.Operations["vision"].Protocol != "openai.chat_completions" {
		t.Fatal(p.Operations)
	}
	c, _ := arkCandidateProfile(arkModelMetadata{ID: "doubao-imaginary-vision-chat"}, ModelEndpoint{ID: "ark"})
	if c.Addable {
		t.Fatal("guessed capability from a model name")
	}
	metadata.APIs = map[string]json.RawMessage{"chat_completions": json.RawMessage(`false`)}
	c, _ = arkCandidateProfile(metadata, ModelEndpoint{ID: "ark"})
	if c.Addable {
		t.Fatal("ignored an explicit disabled API")
	}
}

func TestArkProbeImportPreservesModelsBindingsAndRejectsChangedCredentials(t *testing.T) {
	var calls atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/api/v3/models" || r.Header.Get("Authorization") != "Bearer fixture-ark-key" {
			t.Error("wrong discovery request")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"fixture-old","api_supported":{"chat_completions":true}},{"id":"new-text","name":"New Text","status":"Published","api_supported":{"chat_completions":true},"context_window":65536},{"id":"new-image","name":"New Image","api_supported":{"images_generations":true}},{"id":"new-embed","api_supported":{"embeddings":true}},{"id":"video-only","api_supported":{"videos_generations":true}}]}`))
	}))
	defer remote.Close()
	t.Setenv("PARTNER_MODEL_ARK_FIXTURE", "fixture-ark-key")
	s, client := testServer(t, fixtureProvider(), "")
	settings := DefaultSettings()
	settings.Endpoints = []ModelEndpoint{{ID: "ark", Name: "Ark fixture", BaseURL: remote.URL + "/api/v3", Adapter: "volcengine_ark", APIKeyEnv: "PARTNER_MODEL_ARK_FIXTURE", Enabled: true}}
	settings.Profiles[0].EndpointID = "ark"
	settings.Profiles[0].Model = "fixture-old"
	if err := s.Store.BootstrapCatalog(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
	before, err := s.Store.Catalog(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var report arkDiscovery
	raw := client.request("POST", "/api/admin/volcengine/models/discover", map[string]string{"endpoint_id": "ark"}, 200)
	if err = json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "fixture-ark-key") || calls.Load() != 1 || len(report.Models) != 5 || !report.Models[0].AlreadyAdded || !report.Models[4].Addable || !containsString(report.Models[4].Capabilities,"video") {
		t.Fatal("unsafe or incorrect discovery", string(raw))
	}
	input := map[string]any{"discovery_id": report.ID, "revision": report.Revision, "ids": []string{"new-text", "new-image", "new-embed", "new-text"}}
	client.request("POST", "/api/admin/volcengine/models/import", input, 200)
	after, err := s.Store.Catalog(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Models) != len(before.Models)+3 || after.Bindings["chat"].ModelID != before.Bindings["chat"].ModelID || after.Bindings["memory"].ModelID != before.Bindings["memory"].ModelID {
		t.Fatal("import altered existing assignments", after)
	}
	input["revision"] = after.Revision
	client.request("POST", "/api/admin/volcengine/models/import", input, 200)
	again, _ := s.Store.Catalog(context.Background())
	if again.Revision != after.Revision || len(again.Models) != len(after.Models) {
		t.Fatal("import replay created duplicates")
	}
	t.Setenv("PARTNER_MODEL_ARK_FIXTURE", "new-fixture-key")
	client.request("POST", "/api/admin/volcengine/models/import", input, 409)
	input["revision"] = before.Revision
	client.request("POST", "/api/admin/volcengine/models/import", input, 409)
}

func TestArkProbeFailureDoesNotEchoProviderBodyOrCredentials(t *testing.T) {
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "provider-secret-body", 403) }))
	defer remote.Close()
	t.Setenv("PARTNER_MODEL_ARK_FIXTURE", "provider-secret-body")
	s, client := testServer(t, fixtureProvider(), "")
	settings := DefaultSettings()
	settings.Endpoints = []ModelEndpoint{{ID: "ark", Name: "Ark", Adapter: "volcengine_ark", BaseURL: remote.URL, APIKeyEnv: "PARTNER_MODEL_ARK_FIXTURE", Enabled: true}}
	settings.Profiles[0].EndpointID = "ark"
	if err := s.Store.BootstrapCatalog(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
	data := client.request("POST", "/api/admin/volcengine/models/discover", map[string]string{"endpoint_id": "ark"}, 502)
	if strings.Contains(string(data), "provider-secret-body") {
		t.Fatal("provider secret leaked")
	}
}

func biographyTestContent(name string) BiographyContent {
	return BiographyContent{Name: name, Gender: "男性", Age: 30, Occupation: "插画师", Background: "虚构的海边成长经历", Traits: []string{"温和"}, Milestones: []BiographyMilestone{{Period: "成年后", Event: "学习绘画", Impact: "更关注生活细节"}}}
}
func setupBiographyManager(t *testing.T, s *Server) *ConfigManager {
	t.Helper()
	m := testManager(t)
	snap := m.Snapshot()
	v := snap.Settings
	v.Profiles[0].BaseURL = "http://fixture.invalid/v1"
	v.Profiles[0].Model = "fixture-text"
	if err := m.UpdateSettings(v, snap.Revision); err != nil {
		t.Fatal(err)
	}
	s.Manager = m
	return m
}
func TestBiographyReviewActivationSwitchAndFilePersistence(t *testing.T) {
	s, client := testServer(t, fixtureProvider(), "")
	m := setupBiographyManager(t, s)
	mutate := func(action, id, name string, status int) {
		client.request("POST", "/api/admin/biographies", map[string]any{"revision": m.Snapshot().Revision, "action": action, "id": id, "title": id + "方案", "content": biographyTestContent(name)}, status)
	}
	mutate("save_draft", "first", "角色甲", 200)
	mutate("activate", "first", "", 422)
	mutate("approve_activate", "first", "角色甲", 200)
	mutate("save_draft", "second", "角色乙", 200)
	if m.Snapshot().Settings.Biographies.ActiveID != "first" {
		t.Fatal("saving a draft replaced the active biography")
	}
	mutate("approve_activate", "second", "角色乙", 200)
	settings := m.Snapshot().Settings
	if len(settings.Biographies.Profiles) != 2 || settings.Biographies.ActiveID != "second" {
		t.Fatal(settings.Biographies)
	}
	conversation, err := s.Store.CreateConversation(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	messages, _, err := BuildContext(context.Background(), s.Store, settings, conversation.ID, "你好")
	if err != nil || len(messages) == 0 || !strings.Contains(messages[0].Content, "角色乙") || strings.Contains(messages[0].Content, "角色甲") {
		t.Fatal("active biography missing from actual chat context", err)
	}
	prompt := companionPersona(settings)
	if !strings.Contains(prompt, "角色乙") || strings.Contains(prompt, "角色甲") || !strings.Contains(prompt, "不能当作用户事实") {
		t.Fatal("inactive biography leaked into persona")
	}
	mutate("save_draft", "second", "未审核改动", 422)
	mutate("delete", "second", "", 422)
	client.request("POST", "/api/admin/biographies", map[string]any{"revision": "old", "action": "deactivate", "id": "second"}, 409)
	previous := m.Snapshot().Settings.Biographies.Profiles[0]
	mutate("save_draft", "first", "其他页面已修改", 200)
	client.request("POST", "/api/admin/biographies", map[string]any{"revision": m.Snapshot().Revision, "action": "approve_activate", "id": "first", "title": previous.Title, "content": previous.Content, "expected": previous}, 409)
	if m.Snapshot().Settings.Biographies.ActiveID != "second" || m.Snapshot().Settings.Biographies.Profiles[0].Content.Name != "其他页面已修改" {
		t.Fatal("stale per-biography edit overwrote newer content despite a current global revision")
	}
	restarted, err := NewConfigManager(m.path, DefaultSettings(), m.active)
	if err != nil {
		t.Fatal(err)
	}
	if restarted.Snapshot().Settings.Biographies.ActiveID != "second" {
		t.Fatal("active biography did not persist")
	}
	mutate("deactivate", "second", "", 200)
	if strings.Contains(companionPersona(m.Snapshot().Settings), "角色乙") {
		t.Fatal("deactivated biography still affects chat")
	}
}

func TestBiographyGenerationKeepsPartialDraftsAndDoesNotPersistOrUseUserHistory(t *testing.T) {
	var calls int
	provider := providerFunc(func(ctx context.Context, p Profile, messages []ModelMessage, emit func(string) error) error {
		calls++
		if p.purpose != "biography" || messages[0].Content != biographyGenerationPrompt || strings.Contains(messages[1].Content, "私人会话标记") {
			t.Error("generation used wrong purpose or user history")
		}
		if calls == 2 {
			return emit(`{"profiles":[]}`)
		}
		return emit(string(mustJSON(map[string]any{"profiles": []any{map[string]any{"title": "生成候选", "content": biographyTestContent("新角色")}}})))
	})
	s, client := testServer(t, provider, "")
	m := setupBiographyManager(t, s)
	conversation, err := s.Store.CreateConversation(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = s.Store.BeginTurn(context.Background(), conversation.ID, "私人会话标记", false); err != nil {
		t.Fatal(err)
	}
	before := m.Snapshot().Revision
	var result struct {
		Profiles []CompanionBiography `json:"profiles"`
		Warnings []string             `json:"warnings"`
	}
	if err := json.Unmarshal(client.request("POST", "/api/admin/biographies/generate", map[string]any{"count": 3, "brief": "海边长大，温柔幽默"}, 200), &result); err != nil {
		t.Fatal(err)
	}
	if calls != 2 || len(result.Profiles) != 1 || result.Profiles[0].Reviewed || len(result.Warnings) != 1 || m.Snapshot().Revision != before || len(m.Snapshot().Settings.Biographies.Profiles) != 0 {
		t.Fatal("generation persisted, approved, or lost successful candidates", result)
	}
	client.request("POST", "/api/admin/biographies/generate", map[string]any{"count": 4}, 422)
}

func TestBiographyValidationRejectsUnreviewedActiveAndDuplicateIDs(t *testing.T) {
	a := CompanionBiography{ID: "one", Title: "候选", Content: biographyTestContent("角色")}
	v := BiographyLibrary{Profiles: []CompanionBiography{a}, ActiveID: "one"}
	if v.Validate() == nil {
		t.Fatal("unreviewed biography became active")
	}
	a.Reviewed = true
	v = BiographyLibrary{Profiles: []CompanionBiography{a, a}}
	if v.Validate() == nil {
		t.Fatal("duplicate biography ids allowed")
	}
}

func TestBiographyGenerationResolvesSelectedOperationOnlyModel(t *testing.T) {
	called := false
	s, client := testServer(t, providerFunc(func(ctx context.Context, p Profile, messages []ModelMessage, emit func(string) error) error {
		called = true
		if p.Model != "operation-only-text" || p.BaseURL != "http://fixture.invalid/explicit" || p.resolvedOperation == nil || p.purpose != "biography" {
			t.Fatal("selected explicit model was not resolved before generation", p)
		}
		return emit(string(mustJSON(map[string]any{"profiles": []any{map[string]any{"title": "操作模型候选", "content": biographyTestContent("角色")}}})))
	}), "")
	m := setupBiographyManager(t, s)
	snap := m.Snapshot()
	v := snap.Settings
	v.Endpoints = append(v.Endpoints, ModelEndpoint{ID: "explicit-bio", Name: "明确操作", Adapter: "explicit", BaseURL: "http://fixture.invalid/explicit", Enabled: true})
	p := DefaultSettings().Profiles[0]
	p.ID, p.Name, p.Adapter = "explicit-bio", "明确操作模型", "explicit"
	p.Kind = "generation"
	p.Model, p.BaseURL, p.EndpointID = "", "", ""
	p.Operations = map[string]ModelOperation{"chat": {Capability: "chat", Protocol: "openai.chat_completions", Version: 1, Invocation: "request_response", EndpointID: "explicit-bio", Parameters: OperationParameters{ModelID: "operation-only-text"}}}
	v.Profiles = append(v.Profiles, p)
	if err := m.UpdateSettings(v, snap.Revision); err != nil {
		t.Fatal(err)
	}
	client.request("POST", "/api/admin/biographies/generate", map[string]any{"count": 1, "model_id": p.ID}, 200)
	if !called {
		t.Fatal("explicit operation-only model was rejected before calling provider")
	}
}
