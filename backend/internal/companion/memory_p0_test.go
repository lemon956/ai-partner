package companion

import (
	"context"
	"strings"
	"testing"
)

func p0Chat(t *testing.T, s *Store, bot string) Conversation {
	t.Helper()
	c, err := s.createCompanionConversation(context.Background(), "chat", bot, nil)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestMemoryP0ScopesAndVersionBoundaries(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	cfg := DefaultSettings()
	a, b := p0Chat(t, s, "robot_a"), p0Chat(t, s, "robot_b")
	save := func(c Conversation, value string) Memory {
		user := v2Turn(t, s, c.ID, "请记住"+value, "completed")
		op := operation(user, "our.password", value)
		op.Scope = "relationship"
		op.Kind = "agreement"
		if applyV2(t, s, *claimV2(t, s), op) != 1 {
			t.Fatal("write failed")
		}
		rows, err := s.Memories(ctx, value, "active")
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range rows {
			if m.Content == value {
				return m
			}
		}
		t.Fatal("memory missing")
		return Memory{}
	}
	ma := save(a, "银杉暗号是小船")
	mb := save(b, "银杉暗号是秋叶")
	if ma.CompanionID != "robot_a" || mb.CompanionID != "robot_b" {
		t.Fatal("incorrect binding")
	}
	shared, err := s.AddMemory(ctx, "银杉书店只在周末开门", "fact", "", "active")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec("UPDATE memories SET pinned=true"); err != nil {
		t.Fatal(err)
	}
	for _, v := range []struct{ bot, include, exclude string }{{"robot_a", ma.ID, mb.ID}, {"robot_b", mb.ID, ma.ID}} {
		c := p0Chat(t, s, v.bot)
		_, items, err := BuildContext(ctx, s, cfg, c.ID, "银杉暗号是什么？")
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]bool{}
		for _, m := range items {
			got[m.ID] = true
		}
		if !got[v.include] || got[v.exclude] || !got[shared.ID] {
			t.Fatalf("scope %v", items)
		}
	}
	if _, err = s.ChangeMemory(ctx, ma.ID, nil); err != nil {
		t.Fatal(err)
	}
	rows, err := s.Memories(ctx, "", "active")
	if err != nil || len(rows) != 2 {
		t.Fatal("cross-bot forget", rows, err)
	}
}

func TestMemoryP0EpisodeAndForgetting(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	cfg := DefaultSettings()
	c := p0Chat(t, s, "robot_a")
	u := v2Turn(t, s, c.ID, "请记住夜航计划的代号是栀子", "completed")
	op := operation(u, "code", "夜航计划的代号是栀子")
	op.Kind = "fact"
	applyV2(t, s, *claimV2(t, s), op)
	rows, _ := s.Memories(ctx, "", "active")
	parent := rows[0]
	u = v2Turn(t, s, c.ID, "请记住夜航计划那天我们一起写了诗，我好开心", "completed")
	op = operation(u, "story", "夜航计划共同写诗")
	op.Kind = "episode"
	op.Episode = &Episode{Title: "夜航", Summary: "一起写诗", Participants: []string{"用户", "助手"}, Feeling: "很沮丧", RelatedIDs: []string{parent.ID}}
	messages := []EvidenceMessage{{ID: u.ID, Role: "user", Content: u.Content}}
	if validateExtraction(MemoryExtraction{Operations: []MemoryOperation{op}}, messages) == nil {
		t.Fatal("invented emotion")
	}
	op.Episode.Feeling = "好开心"
	if err := validateExtraction(MemoryExtraction{Operations: []MemoryOperation{op}}, messages); err != nil {
		t.Fatal(err)
	}
	applyV2(t, s, *claimV2(t, s), op)
	rows, _ = s.Memories(ctx, "", "active")
	if len(rows) != 2 || rows[0].Episode == nil || rows[0].Scope != "relationship" || rows[0].Episode.Feeling != "好开心" {
		t.Fatal(rows)
	}
	other := p0Chat(t, s, "robot_b")
	user, assistant, err := s.BeginTurn(ctx, other.ID, "代号是什么？", false)
	if err != nil {
		t.Fatal(err)
	}
	parent.Decision = "explicit"
	if err = s.recordUses(ctx, assistant.ID, []Memory{parent}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.FinishTurn(ctx, assistant.ID, "栀子", "completed", user.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec("UPDATE conversations SET summary='栀子',working_state='{\"topic\":\"夜航\"}'"); err != nil {
		t.Fatal(err)
	}
	if changed, err := s.ChangeMemory(ctx, parent.ID, nil); !changed || err != nil {
		t.Fatal(changed, err)
	}
	if all, _ := s.Memories(ctx, "", "all"); len(all) != 0 {
		t.Fatal("orphaned episode", all)
	}
	raw, _ := s.Messages(ctx, c.ID)
	if len(raw) != 4 {
		t.Fatal("owner transcript lost")
	}
	for _, id := range []string{c.ID, other.ID} {
		model, _, err := BuildContext(ctx, s, cfg, id, "最近怎么样")
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range model {
			if strings.Contains(m.Content, "栀子") || strings.Contains(m.Content, "夜航") {
				t.Fatal("leaked forgotten data")
			}
		}
	}
}

func TestMemoryP0OwnerPolicyPurgeAndCall(t *testing.T) {
	ctx := context.Background()
	app, client := testServer(t, fixtureProvider(), "p0")
	s := app.Store
	cfg := DefaultSettings()
	c := p0Chat(t, s, "default")
	call, err := s.CreateConversationKind(ctx, "call")
	if err != nil {
		t.Fatal(err)
	}
	u := v2Turn(t, s, c.ID, "请记住珊瑚计划是蓝鲸", "completed")
	op := operation(u, "code", "珊瑚计划是蓝鲸")
	op.Kind = "fact"
	applyV2(t, s, *claimV2(t, s), op)
	rows, _ := s.Memories(ctx, "", "active")
	id := rows[0].ID
	path := "/api/memories/" + id
	if _, err = s.db.Exec("UPDATE memories SET pinned=true"); err != nil {
		t.Fatal(err)
	}
	opening, err := app.callOpeningContext(ctx, cfg, call.ID)
	if err != nil || !strings.Contains(opening, "蓝鲸") {
		t.Fatal("unrestricted opening", opening, err)
	}
	client.request("PATCH", path+"/visibility", map[string]any{"use_policy": "quiet"}, 200)
	opening, err = app.callOpeningContext(ctx, cfg, call.ID)
	if err != nil || strings.Contains(opening, "蓝鲸") {
		t.Fatal("quiet opening", opening, err)
	}
	msgs, hits, err := BuildContext(ctx, s, cfg, c.ID, "今天路过珊瑚计划的展台")
	if err != nil || len(hits) != 0 {
		t.Fatal(hits, err)
	}
	for _, m := range msgs {
		if strings.Contains(m.Content, "蓝鲸") {
			t.Fatal("original text leaked")
		}
	}
	_, hits, err = BuildContext(ctx, s, cfg, c.ID, "还记得珊瑚计划是什么吗？")
	if err != nil || len(hits) != 1 || hits[0].Decision != "explicit" {
		t.Fatal(hits, err)
	}
	path += "/purge"
	p := decoded[memoryImpact](t, client.request("GET", path, nil, 200))
	if p.MemoryCount != 1 || p.MessageCount != 2 || p.Confirmation == "" {
		t.Fatal(p)
	}
	client.request("POST", path, map[string]string{"confirmation": "stale"}, 409)
	raw, _ := s.Messages(ctx, c.ID)
	if len(raw) != 2 {
		t.Fatal("unconfirmed deletion")
	}
	client.request("POST", path, map[string]string{"confirmation": p.Confirmation}, 200)
	raw, _ = s.Messages(ctx, c.ID)
	if len(raw) != 0 {
		t.Fatal("not purged")
	}
	value := decoded[Memory](t, client.request("POST", "/api/memories", map[string]any{"content": "铃兰花园", "scope": "private", "companion_id": "default"}, 201))
	if value.Scope != "private" || value.CompanionID != "default" {
		t.Fatal(value)
	}
	client.request("POST", "/api/memories", map[string]any{"content": "铃兰花园", "scope": "relationship"}, 422)
}

func TestMemoryP0Decision(t *testing.T) {
	m := Memory{Kind: "event", Content: "海岛展览", Status: "active", EventStatus: "open", Confidence: .95, Relevance: .82}
	if memoryDecision(m, "海岛展览", false, true) != "follow_up" || memoryDecision(m, "海岛展览", true, true) != "implicit" {
		t.Fatal("cooldown")
	}
	m.Sensitive = true
	if memoryDecision(m, "今天路过海岛展览", false, true) != "ignore" {
		t.Fatal("sensitive")
	}
	m.Confidence = .5
	m.Episode = &Episode{Title: "保密"}
	m.Decision = memoryDecision(m, "海岛展览在哪里？", false, true)
	d := memoryPromptItem(m)
	if m.Decision != "ask" || d["content"] != nil || d["episode"] != nil {
		t.Fatal(d)
	}
}

func TestMemoryP0LabBotAndMute(t *testing.T) {
	s := testStore(t)
	body := labRequest{User: "测试", Mode: "mock", Policy: DefaultSettings().Memory, Steps: []labStep{
		{Text: "记住我们一起办过银杉读书会朗读节。", Action: "remember", Kind: "episode", Scope: "relationship", Key: "club.read", Value: "一起办过银杉读书会朗读节"},
		{Day: 1, Bot: "b", Fresh: true, Text: "银杉读书会办过什么活动？", Forbidden: "朗读节"},
		{Day: 2, Fresh: true, Text: "银杉读书会办过什么活动？", Expected: "朗读节"},
		{Day: 3, Text: "朗读节这件事留着，以后不要主动聊。", Action: "mute", Key: "club.read"},
		{Day: 4, Fresh: true, Text: "路过银杉读书会朗读节的场地。", Forbidden: "朗读节"},
		{Day: 5, Fresh: true, Text: "银杉读书会办过什么活动？", Expected: "朗读节"},
	}}
	report := labFixtureReport(t, s, body)
	if len(report.Turns) != 6 {
		t.Fatal(report.Turns)
	}
	for _, i := range []int{1, 2, 4, 5} {
		if report.Turns[i].Status != "pass" {
			t.Fatal(report.Turns)
		}
	}
}

func TestMemoryP0RestrictionsNeverEscape(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	client := labClient(t, s)
	a, b := p0Chat(t, s, "default"), p0Chat(t, s, "other")
	user := v2Turn(t, s, a.ID, "请记住蓝鲸代号是珊瑚", "completed")
	op := operation(user, "our.code", "蓝鲸代号是珊瑚")
	op.Scope = "private"
	op.Sensitive = true
	if applyV2(t, s, *claimV2(t, s), op) != 1 {
		t.Fatal("private write")
	}
	rows, _ := s.Memories(ctx, "", "active")
	m := rows[0]
	if !m.Sensitive || m.CompanionID != "default" || m.Scope != "private" {
		t.Fatal(m)
	}
	if msgs, err := s.ContextMessages(ctx, a.ID, 12); err != nil || len(msgs) != 0 {
		t.Fatal("private raw context", msgs, err)
	}
	query := "蓝鲸代号是什么？"
	if hits, err := s.RecallRanked(ctx, DefaultSettings(), b.ID, query, nil); err != nil || len(hits) > 0 {
		t.Fatal("cross-bot query", hits, err)
	}
	if hits, err := s.RecallRanked(ctx, DefaultSettings(), a.ID, query, nil); err != nil || len(hits) != 1 {
		t.Fatal("owner query", hits, err)
	}
	if _, err := s.db.Exec("UPDATE conversations SET working_state='{\"topic\":\"蓝鲸代号\"}' WHERE id=$1", a.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddMemory(ctx, "公开活动在南站", "fact", "", "active"); err != nil {
		t.Fatal(err)
	}
	plan := &recallDecision{Mode: "reference", Targets: []string{query}}
	if _, hits, err := BuildContextWithProvider(withDecision(ctx, plan), s, DefaultSettings(), a.ID, "说说这个？", NewCompatibleProvider()); err != nil || len(hits) > 0 {
		t.Fatal("summary bypass", hits, err)
	}
	client.request("PATCH", "/api/memories/"+m.ID+"/visibility", map[string]any{"scope": "personal", "sensitive": false}, 200)
	if hits, err := s.RecallRanked(ctx, DefaultSettings(), b.ID, query, nil); err != nil || len(hits) != 1 {
		t.Fatal("owner scope change", hits, err)
	}
	client.request("PATCH", "/api/memories/"+m.ID+"/visibility", map[string]any{"scope": "relationship", "companion_id": "default"}, 200)
	if hits, err := s.RecallRanked(ctx, DefaultSettings(), b.ID, query, nil); err != nil || len(hits) > 0 {
		t.Fatal("scope not narrowed", hits, err)
	}
	user = v2Turn(t, s, b.ID, "请忘记蓝鲸代号", "completed")
	j := claimV2(t, s)
	_, err := s.ApplyMemoryJob(ctx, *j, MemoryExtraction{ExplicitIntent: true, Operations: []MemoryOperation{{Action: "forget", TargetID: m.ID, SourceIDs: []string{user.ID}, Confidence: 1}}}, nil, DefaultSettings().Memory)
	if err == nil {
		t.Fatal("forged target accepted")
	}
	all, err := s.Memories(ctx, "", "active")
	if err != nil || len(all) != 2 || (all[0].ID != m.ID && all[1].ID != m.ID) {
		t.Fatal("cross-bot deletion", all, err)
	}
}

func TestMemoryP0PeriodicExcludesLastHiddenRequest(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	c := p0Chat(t, s, "default")
	for range chatExtractionTurns - 1 {
		v2Turn(t, s, c.ID, "随便聊聊", "completed")
	}
	u := v2Turn(t, s, c.ID, "隐藏的代号金盏花", "completed")
	if _, err := s.db.Exec("UPDATE messages SET memory_hidden=true,memory_allowed=0 WHERE id=$1 OR turn_user_id=$1", u.ID); err != nil {
		t.Fatal(err)
	}
	j := claimV2(t, s)
	if j.Kind != "periodic" || j.Content != "" {
		t.Fatalf("periodic batch retained hidden request: %+v", j)
	}
	j.Content = u.Content // A worker could have leased the job before the boundary changed.
	w := MemoryWorker{Store: s, Provider: providerFunc(func(_ context.Context, _ Profile, in []ModelMessage, emit func(string) error) error {
		for _, m := range in {
			if strings.Contains(m.Content, "金盏花") {
				t.Fatal("sent hidden content to model")
			}
		}
		if in[0].Content == automaticMemoryPrompt {
			return emit(`{"operations":[]}`)
		}
		return emit(`{"summary":"闲聊","working_state":{}}`)
	})}
	if _, err := w.runMemoryJob(ctx, *j, DefaultSettings()); err != nil {
		t.Fatal(err)
	}
}

func TestMemoryP0EventToolsAndQuiet(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	client := labClient(t, s)
	a, b := p0Chat(t, s, "default"), p0Chat(t, s, "other")
	u := v2Turn(t, s, a.ID, "请记住海岛展览", "completed")
	op := operation(u, "trip", "海岛展览")
	op.Kind = "event"
	op.Scope = "relationship"
	applyV2(t, s, *claimV2(t, s), op)
	if err := s.syncLifeEvents(ctx, DefaultSettings().Followup, s.clockNow()); err != nil {
		t.Fatal(err)
	}
	events, err := s.conversationEvents(ctx, a.ID)
	if err != nil || len(events) != 1 {
		t.Fatal("event missing", events, err)
	}
	if other, err := s.conversationEvents(ctx, b.ID); err != nil || len(other) != 0 {
		t.Fatal("planner leaked event", other, err)
	}
	client.request("PATCH", "/api/memories/"+events[0].ID+"/visibility", map[string]string{"use_policy": "quiet"}, 200)
	if after, err := s.conversationEvents(ctx, a.ID); err != nil || len(after) != 0 {
		t.Fatal("quiet event leaked", after, err)
	}
	if owner, err := s.LifeEvents(ctx); err != nil || len(owner) != 1 {
		t.Fatal("owner event missing", owner, err)
	}
}

func TestMemoryP0PrivateCorrectionAndDeletingOldChat(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	a, b := p0Chat(t, s, "default"), p0Chat(t, s, "default")
	user := v2Turn(t, s, a.ID, "请记住我的信号是风筝", "completed")
	op := operation(user, "signal", "我的信号是风筝")
	op.Scope = "private"
	applyV2(t, s, *claimV2(t, s), op)
	user = v2Turn(t, s, b.ID, "请记住信号改成雨伞", "completed")
	correction := operation(user, "signal", "信号改成雨伞")
	applyV2(t, s, *claimV2(t, s), correction)
	if err := s.DeleteConversation(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	rows, err := s.Memories(ctx, "", "all")
	if err != nil || len(rows) != 1 || rows[0].Scope != "private" || rows[0].Content != "信号改成雨伞" {
		t.Fatal("lost correction or widened scope", rows, err)
	}
}
