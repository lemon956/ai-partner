package companion

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func companionFixtureSettings() Settings {
	v := DefaultSettings()
	v.Profiles[0].BaseURL = "https://fixture.invalid"
	v.Profiles[0].Model = "fixture"
	v.Tools.Enabled = false
	v.Biographies = BiographyLibrary{Profiles: []CompanionBiography{{ID: "qinglan", Title: "安静的读书伙伴", Reviewed: true, Content: BiographyContent{Name: "青岚", Background: "在山城的书店长大", SpeakingStyle: "先倾听再自然接话"}}, {ID: "beiyu", Title: "喜欢户外的朋友", Reviewed: true, Content: BiographyContent{Name: "北屿", Background: "喜欢沿海散步", SpeakingStyle: "轻松直接"}}, {ID: "draft", Title: "待审核", Reviewed: false, Content: BiographyContent{Name: "草稿人物"}}}}
	return v
}
func TestCompanionIdentitySeparatesHistoryAndPersonaWhileSharingPersonalMemory(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	settings := companionFixtureSettings()
	settings.Memory.Enabled = true
	if e := store.SaveSettings(ctx, settings); e != nil {
		t.Fatal(e)
	}
	prompts := []string{}
	provider := providerFunc(func(_ context.Context, p Profile, m []ModelMessage, emit func(string) error) error {
		if p.purpose == "reply_planning" {
			return emit(`{"calls":[]}`)
		}
		if p.purpose == "capability_audit" {
			return emit(`{"capabilities":[]}`)
		}
		prompts = append(prompts, string(mustJSON(m)))
		return emit("我在听，慢慢说。")
	})
	app := NewServer(store, provider, Config{})
	host := httptest.NewServer(app)
	defer host.Close()
	client := testClient{t: t, url: host.URL}
	bots := decoded[[]Companion](t, client.request("GET", "/api/companions", nil, 200))
	if len(bots) != 3 {
		t.Fatal(bots)
	}
	client.request("POST", "/api/conversations", map[string]string{"companion_id": "bio_draft"}, 422)
	a := decoded[Conversation](t, client.request("POST", "/api/conversations", map[string]string{"companion_id": "bio_qinglan"}, 201))
	b := decoded[Conversation](t, client.request("POST", "/api/conversations", map[string]string{"companion_id": "bio_beiyu"}, 201))
	if a.CompanionName != "青岚" || b.CompanionName != "北屿" || a.CompanionID == b.CompanionID {
		t.Fatal(a, b)
	}
	for _, c := range []Conversation{a, b} {
		client.request("POST", "/api/conversations/"+c.ID+"/messages", map[string]string{"content": "今天想聊聊散步"}, 200)
	}
	if len(prompts) != 2 || !strings.Contains(prompts[0], "青岚") || strings.Contains(prompts[0], "北屿") || !strings.Contains(prompts[1], "北屿") || strings.Contains(prompts[1], "青岚") {
		t.Fatal(prompts)
	}
	aMessages, _ := store.Messages(ctx, a.ID)
	bMessages, _ := store.Messages(ctx, b.ID)
	if len(aMessages) != 2 || len(bMessages) != 2 || aMessages[0].ID == bMessages[0].ID {
		t.Fatal(aMessages, bMessages)
	}
	// Both characters recall the same user fact without sharing short-term transcripts.
	memory, e := store.AddMemory(ctx, "用户喜欢乌龙茶", "preference", aMessages[0].ID, "active")
	if e != nil {
		t.Fatal(e)
	}
	settings.Memory.Enabled = true
	for _, c := range []Conversation{a, b} {
		effective, e := app.companionSettings(ctx, c.ID, settings)
		if e != nil {
			t.Fatal(e)
		}
		_, recalled, e := BuildContext(ctx, store, effective, c.ID, "乌龙茶")
		if e != nil {
			t.Fatal(e)
		}
		found := false
		for _, m := range recalled {
			found = found || m.ID == memory.ID
		}
		if !found {
			t.Fatal("shared user memory missing", c.ID, recalled)
		}
	}
	call := decoded[Conversation](t, client.request("POST", "/api/conversations", map[string]string{"kind": "call", "companion_id": a.CompanionID}, 201))
	if call.CompanionID != a.CompanionID || call.CompanionName != "青岚" {
		t.Fatal(call)
	}
	// Removing a configured biography archives its row and retains the existing identity.
	settings.Biographies.Profiles = settings.Biographies.Profiles[1:]
	if e = store.SaveSettings(ctx, settings); e != nil {
		t.Fatal(e)
	}
	bots = decoded[[]Companion](t, client.request("GET", "/api/companions", nil, 200))
	archived := false
	for _, bot := range bots {
		if bot.ID == a.CompanionID {
			archived = bot.Archived && bot.ConversationID == a.ID && bot.CallCount == 1
		}
	}
	if !archived {
		t.Fatal(bots)
	}
	effective, e := app.companionSettings(ctx, a.ID, settings)
	if e != nil || effective.CompanionName != "青岚" || !strings.Contains(effective.Persona, "山城") {
		t.Fatal(effective.CompanionName, e)
	}
	raw := client.request("GET", "/api/conversations/"+a.ID, nil, 200)
	var public map[string]any
	_ = json.Unmarshal(raw, &public)
	if _, ok := public["companion_snapshot"]; ok {
		t.Fatal("raw system persona exposed")
	}
}
func TestLegacyConversationsRemainWithOriginalCompanion(t *testing.T) {
	s := testStore(t)
	c, e := s.CreateConversation(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	loaded, e := s.Conversation(context.Background(), c.ID)
	if e != nil || loaded.CompanionID != "default" {
		t.Fatal(loaded, e)
	}
}

func TestBiographyCanBecomeACompanionWithoutChangingTheDefault(t *testing.T) {
	app, client := testServer(t, fixtureProvider(), "")
	manager := setupBiographyManager(t, app)
	for _, v := range []struct{ action, id, name string }{{"approve_activate", "original", "原角色"}, {"approve", "new", "新朋友"}} {
		client.request("POST", "/api/admin/biographies", map[string]any{"revision": manager.Snapshot().Revision, "action": v.action, "id": v.id, "title": v.name, "content": biographyTestContent(v.name)}, 200)
	}
	if manager.Snapshot().Settings.Biographies.ActiveID != "original" {
		t.Fatal("review changed default role")
	}
	bots := decoded[[]Companion](t, client.request("GET", "/api/companions", nil, 200))
	found := false
	for _, b := range bots {
		found = found || b.ID == "bio_new" && b.Name == "新朋友"
	}
	if !found {
		t.Fatal(bots)
	}
}

func TestGlobalConversationStyleCanChangeWithoutReplacingTheCompanion(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	original := companionFixtureSettings()
	original.Persona = "旧的全局交流方式"
	identity, err := resolveCompanion(original, "bio_qinglan")
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.createCompanionConversation(ctx, "chat", "bio_qinglan", mustJSON(identity))
	if err != nil {
		t.Fatal(err)
	}
	latest := original
	latest.Persona = "新的全局交流方式"
	app := NewServer(s, fixtureProvider(), Config{})
	effective, err := app.companionSettings(ctx, c.ID, latest)
	if err != nil || !strings.Contains(effective.Persona, "新的全局交流方式") || strings.Contains(effective.Persona, "旧的全局交流方式") || !strings.Contains(effective.Persona, "山城") || effective.CompanionName != "青岚" {
		t.Fatal(effective.Persona, err)
	}
}

func TestCompanionThreadLatestHeadHistoryAndPersonalStats(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	settings := companionFixtureSettings()
	settings.UserName = "小栖"
	if err := store.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	_, err := store.db.Exec(`INSERT INTO conversations(id,title,created_at,updated_at,kind,companion_id)
	VALUES('old','old',now(),now() - interval '1 day','chat','default'),('head','head',now(),now(),'chat','default'),
	('other','other',now(),now(),'chat','bio_beiyu'),('call','call',now(),now(),'call','default');
	UPDATE conversations SET connected_at=now() WHERE id='call';
	INSERT INTO messages(id,conversation_id,role,content,status,created_at) VALUES
	('one','old','user','第一条','completed',now()),('two','head','user','第二条','completed',now()),
	('other-user','other','user','另一个人','completed',now()),('phone','call','user','通话字幕','completed',now());
	INSERT INTO model_usage(id,conversation_id,purpose,model_id,model,provider,started_at,duration_ms,status)
    VALUES ('usage1','old','chat','test','test','fixture',now()-interval '1 minute',1,'completed'),
           ('usage2','head','chat','test','test','fixture',now()-interval '1 minute',1,'completed');
    DELETE FROM schema_migrations WHERE version>=21`)
	if err != nil {
		t.Fatal(err)
	}
	if err = store.migrate(ctx); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(NewServer(store, fixtureProvider(), Config{}))
	defer srv.Close()
	client := testClient{t: t, url: srv.URL}
	head := decoded[Conversation](t, client.request("POST", "/api/conversations", map[string]string{"companion_id": "default"}, 201))
	if head.ID != "head" {
		t.Fatal(head)
	}
	for _, id := range []string{"head", "old"} {
		m := decoded[[]Message](t, client.request("GET", "/api/conversations/"+id+"/messages", nil, 200))
		if len(m) != 2 || m[0].ID != "one" || m[1].ID != "two" {
			t.Fatal(m)
		}
	}
	contextRows, err := store.ContextMessages(ctx, "head", 2)
	if err != nil || len(contextRows) != 2 || contextRows[0].ID != "one" {
		t.Fatal(contextRows, err)
	}
	var report struct {
		Groups []UsageGroup `json:"groups"`
	}
	if err := json.Unmarshal(client.request("GET", "/api/usage?group=conversation&conversation_id=head", nil, 200), &report); err != nil || len(report.Groups) != 1 || report.Groups[0].Key != "head" || report.Groups[0].Requests != 2 {
		t.Fatal("usage did not follow the visible thread", report, err)
	}
	client.request("DELETE", "/api/conversations/head", nil, 409)
	summary := decoded[map[string]any](t, client.request("GET", "/api/me", nil, 200))
	if summary["user_name"] != "小栖" || summary["messages"] != float64(3) || summary["calls"] != float64(1) || summary["first_chat_at"] == "" {
		t.Fatal(summary)
	}
	chats := decoded[[]Conversation](t, client.request("GET", "/api/conversations", nil, 200))
	if len(chats) != 2 {
		t.Fatal(chats)
	}
	client.request("DELETE", "/api/conversations/head?scope=companion", nil, 204)
	if m, e := store.Messages(ctx, "other"); e != nil || len(m) != 1 {
		t.Fatal(m, e)
	}
	if m, e := store.Messages(ctx, "call"); e != nil || len(m) != 1 {
		t.Fatal(m, e)
	}
}

func TestOneCompanionThreadConcurrentFirstMessage(t *testing.T) {
	store := testStore(t)
	out := make(chan string, 12)
	for i := 0; i < cap(out); i++ {
		go func() {
			v, e := store.createCompanionConversation(context.Background(), "chat", "default", mustJSON(companionIdentity{Name: "栖伴"}))
			if e != nil {
				t.Error(e)
			}
			out <- v.ID
		}()
	}
	first := <-out
	for i := 1; i < cap(out); i++ {
		if id := <-out; id == "" || id != first {
			t.Fatal("split thread", id, first)
		}
	}
	for i := 0; i < 2; i++ {
		if _, e := store.CreateConversationKind(context.Background(), "call"); e != nil {
			t.Fatal(e)
		}
	}
	calls, e := store.ConversationsByKind(context.Background(), "call")
	if e != nil || len(calls) != 2 {
		t.Fatal(calls, e)
	}
}
