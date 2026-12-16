package companion

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestExplicitRobotsEnableSeveralIndependentIdentitiesWithBoundBiographies(t *testing.T) {
	settings := companionFixtureSettings()
	settings.Biographies.ActiveID = "qinglan"
	settings.Robots = []RobotProfile{{ID: "a", Name: "青岚", Enabled: true, BiographyID: "qinglan", Persona: "讲话简短，喜欢读书"}, {ID: "b", Name: "北屿", Enabled: true, BiographyID: "beiyu", Persona: "轻松幽默"}, {ID: "c", Name: "休息中", Enabled: false}}
	if e := settings.Validate(); e != nil {
		t.Fatal(e)
	}
	if settings.Biographies.ActiveID != "" {
		t.Fatal("legacy single-active binding remains")
	}
	options := companionOptions(settings)
	if len(options) != 2 || options[0].ID != "a" || options[1].ID != "b" {
		t.Fatal(options)
	}
	if _, e := resolveCompanion(settings, "c"); e == nil {
		t.Fatal("disabled robot can start new chats")
	}
	if _, e := resolveCompanion(settings, "default"); e == nil {
		t.Fatal("legacy identity silently re-enabled")
	}
	invalid := settings
	invalid.Robots = append([]RobotProfile(nil), settings.Robots...)
	invalid.Robots[0].BiographyID = "draft"
	if invalid.Validate() == nil {
		t.Fatal("unreviewed biography bound")
	}
	for i := range invalid.Robots {
		invalid.Robots[i].Enabled = false
	}
	if invalid.Validate() == nil {
		t.Fatal("all robots disabled")
	}
	store := testStore(t)
	if e := store.SaveSettings(context.Background(), settings); e != nil {
		t.Fatal(e)
	}
	app := NewServer(store, fixtureProvider(), Config{})
	h := httptest.NewServer(app)
	defer h.Close()
	c := testClient{t: t, url: h.URL}
	a := decoded[Conversation](t, c.request("POST", "/api/conversations", map[string]string{"companion_id": "a"}, 201))
	b := decoded[Conversation](t, c.request("POST", "/api/conversations", map[string]string{"companion_id": "b"}, 201))
	fallback := decoded[Conversation](t, c.request("POST", "/api/conversations", nil, 201))
	if fallback.CompanionID != "a" {
		t.Fatal(fallback)
	}
	for _, v := range []struct {
		c            Conversation
		want, absent string
	}{{a, "讲话简短", "轻松幽默"}, {b, "轻松幽默", "讲话简短"}} {
		effective, e := app.companionSettings(context.Background(), v.c.ID, settings)
		if e != nil || !strings.Contains(effective.Persona, v.want) || strings.Contains(effective.Persona, v.absent) {
			t.Fatal(e, effective.Persona)
		}
	}
	settings.Robots[1].Enabled = false
	if e := store.SaveSettings(context.Background(), settings); e != nil {
		t.Fatal(e)
	}
	bots := decoded[[]Companion](t, c.request("GET", "/api/companions", nil, 200))
	archived := false
	for _, bot := range bots {
		if bot.ID == "b" {
			archived = bot.Archived && bot.ConversationID == b.ID
		}
	}
	if !archived {
		t.Fatal(bots)
	}
	c.request("POST", "/api/conversations", map[string]string{"companion_id": "b"}, 422)
}
func TestLocationActionValidatesConsentFreshnessAndCoordinates(t *testing.T) {
	store := testStore(t)
	app := NewServer(store, fixtureProvider(), Config{})
	h := httptest.NewServer(app)
	defer h.Close()
	client := nativeFixture()
	ctx := withClientContext(context.Background(), client)
	conversation, _ := store.CreateConversation(ctx)
	user, _, _ := store.BeginTurn(ctx, conversation.ID, "我在哪里", false)
	run, e := app.ExecuteTool(ctx, "device.get_location", json.RawMessage(`{}`), "location-once", conversation.ID, user.ID, DefaultSettings().Tools)
	if e != nil {
		t.Fatal(e)
	}
	path := "/api/conversations/" + conversation.ID + "/device-actions/" + run.ID
	var claim struct {
		Token string `json:"claim_token"`
	}
	_ = json.Unmarshal(actionHTTP(t, h.URL, "", path+"/claim", map[string]any{"client_context": client}, 200), &claim)
	location := &DeviceLocation{Latitude: 31.23, Longitude: 121.47, Accuracy: 900, MeasuredAt: stamp(time.Now())}
	body := map[string]any{"client_context": client, "claim_token": claim.Token, "status": "located", "location": location}
	location.Latitude = 200
	actionHTTP(t, h.URL, "", path+"/receipt", body, 422)
	location.Latitude = 31.23
	location.MeasuredAt = stamp(time.Now().Add(-3 * time.Minute))
	actionHTTP(t, h.URL, "", path+"/receipt", body, 422)
	location.MeasuredAt = stamp(time.Now())
	client.Permissions["location"] = ClientPermission{State: "disabled", Kind: "runtime"}
	actionHTTP(t, h.URL, "", path+"/receipt", body, 422)
	client.Permissions["location"] = ClientPermission{State: "granted", Kind: "runtime"}
	var result ClientAction
	_ = json.Unmarshal(actionHTTP(t, h.URL, "", path+"/receipt", body, 200), &result)
	if result.Status != "located" || result.Location == nil || result.Location.Accuracy != 900 {
		t.Fatal(result)
	}
	actionHTTP(t, h.URL, "", path+"/claim", map[string]any{"client_context": client}, 409)
}
func TestSharedMessageReceiptsPreventResendAndGenericFilesStayUnparsed(t *testing.T) {
	app, c := testServer(t, fixtureProvider(), "")
	settings := DefaultSettings()
	settings.Profiles[0].BaseURL = "https://fixture.invalid"
	settings.Profiles[0].Model = "fixture"
	settings.Tools.Enabled = false
	settings.Memory.Enabled = false
	if e := app.Store.SaveSettings(context.Background(), settings); e != nil {
		t.Fatal(e)
	}
	conversation := decoded[Conversation](t, c.request("POST", "/api/conversations", nil, 201))
	data := []byte("%PDF-1.7\x00synthetic only")
	file, e := app.Store.saveAttachment(context.Background(), "合成附件.pdf", "application/pdf", data, "")
	if e != nil || file.Kind != "file" {
		t.Fatal(file, e)
	}
	body := map[string]any{"content": "看看这个文件", "attachments": []string{file.ID}, "client_message_id": "share-id-once"}
	c.request("POST", "/api/conversations/"+conversation.ID+"/messages", body, 200)
	c.request("GET", "/api/conversations/"+conversation.ID+"/message-receipts/share-id-once", nil, 200)
	c.request("POST", "/api/conversations/"+conversation.ID+"/messages", body, 409)
	messages, e := app.Store.Messages(context.Background(), conversation.ID)
	if e != nil || len(messages) != 2 || len(messages[0].Attachments) != 1 {
		t.Fatal(messages, e)
	}
	contextMessages := []ModelMessage{{Role: "user", Attachments: messages[0].Attachments}}
	if e = app.Store.hydrateAttachmentContext(context.Background(), contextMessages, false); e != nil || !strings.Contains(contextMessages[0].Content, "未解析") || strings.Contains(contextMessages[0].Content, "synthetic only") {
		t.Fatal(contextMessages, e)
	}
	req := c.request("GET", "/api/attachments/"+file.ID, nil, 200)
	if string(req) != string(data) {
		t.Fatal("file bytes changed")
	}
	c.request("DELETE", "/api/conversations/"+conversation.ID, nil, 204)
	c.request("GET", "/api/attachments/"+file.ID, nil, 404)
}

func TestReviewingAnArchiveDoesNotSilentlyEnableAnotherRobot(t *testing.T) {
	app, c := testServer(t, fixtureProvider(), "")
	manager := setupBiographyManager(t, app)
	c.request("POST", "/api/admin/biographies", map[string]any{"revision": manager.Snapshot().Revision, "action": "approve_profile", "id": "new-archive", "title": "人物档案", "content": biographyTestContent("新朋友")}, 200)
	settings := manager.Snapshot().Settings
	if settings.Robots == nil || len(settings.Robots) != 1 || settings.Robots[0].BiographyID != "" {
		t.Fatal(settings.Robots)
	}
	bots := decoded[[]Companion](t, c.request("GET", "/api/companions", nil, 200))
	if len(bots) != 1 || bots[0].ID != "default" {
		t.Fatal(bots)
	}
	settings.Robots = append(settings.Robots, RobotProfile{ID: "friend", Name: "新朋友", Enabled: true, BiographyID: "new-archive"})
	if e := manager.UpdateSettings(settings, manager.Snapshot().Revision); e != nil {
		t.Fatal(e)
	}
	bots = decoded[[]Companion](t, c.request("GET", "/api/companions", nil, 200))
	if len(bots) != 2 {
		t.Fatal(bots)
	}
	c.request("POST", "/api/admin/biographies", map[string]any{"revision": manager.Snapshot().Revision, "action": "delete", "id": "new-archive"}, 422)
}
