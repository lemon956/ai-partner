package companion

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// 电话与文字聊天的记录分开保存，助手主动开场不能凭空创建一条可供记忆提取的用户证据。
func TestCallConversationTypesAndOpeningDoNotInventUserEvidence(t *testing.T) {
	var openings atomic.Int32
	app, remote := voiceTestApp(t, providerFunc(func(_ context.Context, _ Profile, m []ModelMessage, emit func(string) error) error {
		found := false
		for _, v := range m {
			if strings.Contains(v.Content, callOpeningGuidance) {
				found = true
			}
		}
		if found {
			openings.Add(1)
		}
		return emit("今天过得怎么样？")
	}))
	text := voiceJSON(t, remote, "/api/conversations", "owner-fixture", nil)["id"].(string)
	call := voiceJSON(t, remote, "/api/conversations", "owner-fixture", map[string]string{"kind": "call"})["id"].(string)
	if text == call {
		t.Fatal("call reused text ID")
	}
	if err := app.Store.CallState(context.Background(), call, "connected"); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", "/api/conversations/"+call+"/call-opening", strings.NewReader("{}"))
	r.SetPathValue("id", call)
	if e := app.chatTurn(httptest.NewRecorder(), r, chatTurnInput{opening: true}, func(string, any) error { return nil }); e != nil {
		t.Fatal(e)
	}
	rows, e := app.Store.Messages(context.Background(), call)
	if e != nil || len(rows) != 1 || rows[0].Role != "assistant" || rows[0].Status != "completed" {
		t.Fatal("opening transcript", rows, e)
	}
	var jobs int
	_ = app.Store.db.QueryRow("SELECT count(*) FROM jobs").Scan(&jobs)
	if jobs != 0 {
		t.Fatal("assistant opening created memory evidence", jobs)
	}
	r2 := r.Clone(context.Background())
	if e := app.chatTurn(httptest.NewRecorder(), r2, chatTurnInput{opening: true}, func(string, any) error { return nil }); e == nil {
		t.Fatal("opening ran twice")
	}
	if openings.Load() != 1 {
		t.Fatal("unexpected opening calls", openings.Load())
	}
	textRows, _ := app.Store.Messages(context.Background(), text)
	if len(textRows) != 0 {
		t.Fatal("opening polluted text")
	}
	for _, kind := range []string{"chat", "call"} {
		items, e := app.Store.ConversationsByKind(context.Background(), kind)
		if e != nil || len(items) != 1 || items[0].Kind != kind {
			t.Fatal("kind filter", kind, items, e)
		}
	}
	if e := app.Store.CallState(context.Background(), call, "ended"); e != nil {
		t.Fatal(e)
	}
	v, _ := app.Store.Conversation(context.Background(), call)
	if v.EndedAt == nil || v.ConnectedAt == nil || v.CallStatus != "ended" {
		t.Fatal(v)
	}
	if e := app.Store.CallState(context.Background(), call, "connected"); e == nil {
		t.Fatal("ended call reconnected")
	}
}

func TestLegacyVoiceTicketAllocatesIndependentRecord(t *testing.T) {
	app, remote := voiceTestApp(t, fixtureProvider())
	text := voiceJSON(t, remote, "/api/conversations", "owner-fixture", nil)["id"].(string)
	result := voiceJSON(t, remote, "/api/voice/sessions", "owner-fixture", map[string]string{"conversation_id": text})
	call := result["conversation_id"].(string)
	if call == text {
		t.Fatal("voice ticket shares text ID")
	}
	v, e := app.Store.Conversation(context.Background(), call)
	if e != nil || v.Kind != "call" {
		t.Fatal(v, e)
	}
}

func TestRealtimeSilenceStartsOneOpeningAfterFiveSeconds(t *testing.T) {
	var calls atomic.Int32
	app, remote := voiceTestApp(t, providerFunc(func(_ context.Context, _ Profile, _ []ModelMessage, emit func(string) error) error {
		calls.Add(1)
		return emit("想聊聊今天吗？")
	}))
	id := voiceJSON(t, remote, "/api/conversations", "owner-fixture", map[string]string{"kind": "call"})["id"].(string)
	ticket := voiceJSON(t, remote, "/api/voice/sessions", "owner-fixture", map[string]string{"conversation_id": id})["ticket"].(string)
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	conn, _, e := websocket.Dial(ctx, strings.Replace(remote.URL, "http:", "ws:", 1)+"/api/voice/realtime?ticket="+ticket, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer conn.CloseNow()
	readVoice(t, ctx, conn, "session.ready")
	started := time.Now()
	readVoice(t, ctx, conn, "response.done")
	if time.Since(started) < 4900*time.Millisecond || calls.Load() != 1 {
		t.Fatal("opening timing/count", time.Since(started), calls.Load())
	}
	messages, e := app.Store.Messages(ctx, id)
	if e != nil || len(messages) != 1 || messages[0].Role != "assistant" {
		t.Fatal(messages, e)
	}
	_ = wsWrite(ctx, conn, map[string]string{"type": "session.stop"})
}

func TestCallOpeningUsesScheduleAndSearchOnlyWhenPersonalTopicsAreMissing(t *testing.T) {
	s := testStore(t)
	settings := DefaultSettings()
	settings.Tools.Enabled = true
	settings.Tools.Search.Enabled = true
	settings.Tools.Search.Provider = "compatible"
	settings.Tools.Search.MaxResults = 3
	var searches atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		searches.Add(1)
		_ = json.NewEncoder(w).Encode(map[string]any{"results": []map[string]string{{"title": "近期阅读活动", "url": "https://example.test/news", "content": "有日期的真实测试搜索条目", "published_date": time.Now().UTC().Format(time.RFC3339)}}})
	}))
	defer remote.Close()
	settings.Tools.Search.BaseURL = remote.URL
	app := NewServer(s, providerFunc(func(_ context.Context, _ Profile, m []ModelMessage, emit func(string) error) error {
		if m[0].Content == callTopicSearchPrompt {
			return emit(`{"query":"阅读"}`)
		}
		return emit("开场")
	}), Config{AccessToken: "fixture"})
	call, e := s.CreateConversationKind(context.Background(), "call")
	if e != nil {
		t.Fatal(e)
	}
	_, e = s.AddMemory(context.Background(), "喜欢阅读", "preference", "", "active")
	if e != nil {
		t.Fatal(e)
	}
	contextText, e := app.callOpeningContext(context.Background(), settings, call.ID)
	if e != nil || !strings.Contains(contextText, "近期阅读活动") || searches.Load() != 1 {
		t.Fatal("search fallback", contextText, e, searches.Load())
	}
	_, e = s.PutReminder(context.Background(), "", ReminderInput{Title: "周末去散步", Schedule: Schedule{Frequency: "once", At: stamp(s.clockNow().Add(time.Hour))}, IdempotencyKey: "call-topic-reminder"}, settings.Tools)
	if e != nil {
		t.Fatal(e)
	}
	contextText, e = app.callOpeningContext(context.Background(), settings, call.ID)
	if e != nil || !strings.Contains(contextText, "周末去散步") || searches.Load() != 1 {
		t.Fatal("schedule priority", contextText, e, searches.Load())
	}
}

func TestRecentSearchDiscardsUnknownAndOldPublicationDates(t *testing.T) {
	s := testStore(t)
	at := s.clockNow()
	var requested bool
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("time_range") != "week" || r.URL.Query().Get("categories") != "news" {
			t.Error("missing news time filter")
		}
		requested = true
		_ = json.NewEncoder(w).Encode(map[string]any{"results": []map[string]string{{"title": "旧闻", "url": "https://example.test/old", "publishedDate": at.Add(-30 * 24 * time.Hour).Format(time.RFC3339)}, {"title": "日期未知", "url": "https://example.test/unknown"}, {"title": "近期报道", "url": "https://example.test/recent", "publishedDate": at.Add(-time.Hour).Format(time.RFC3339)}}})
	}))
	defer remote.Close()
	app := NewServer(s, fixtureProvider(), Config{})
	result, e := app.webSearch(context.Background(), SearchSettings{Enabled: true, Provider: "searxng", BaseURL: remote.URL, MaxResults: 5, recent: true}, "阅读")
	if e != nil {
		t.Fatal(e)
	}
	raw, _ := json.Marshal(result)
	if !requested || !strings.Contains(string(raw), "近期报道") || strings.Contains(string(raw), "旧闻") || strings.Contains(string(raw), "日期未知") {
		t.Fatal(string(raw))
	}
}
func TestUsageBreakdownPreservesUnknownColumns(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	total := int64(120)
	s.recordUsage(nil)(ctx, UsageRecord{ID: identifier(), Purpose: "chat", ModelID: "default", Model: "fixture", Provider: "fixture", StartedAt: s.clockNow(), Status: "completed", Total: &total, Units: map[string]float64{"requests": 1}})
	app := NewServer(s, fixtureProvider(), Config{})
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/api/usage?group=model", nil)
	if e := app.usageReport(w, r); e != nil {
		t.Fatal(e)
	}
	var report struct {
		Groups []UsageGroup `json:"groups"`
	}
	if e := json.Unmarshal(w.Body.Bytes(), &report); e != nil {
		t.Fatal(e)
	}
	if len(report.Groups) != 1 {
		t.Fatal(w.Body.String())
	}
	v := report.Groups[0]
	if v.Total != 120 || v.UnknownTokens != 0 || v.UnknownInput != 1 || v.UnknownOutput != 1 || v.UnknownCached != 1 || v.UnknownCost != 1 {
		t.Fatal(v)
	}
}

func TestEarlySpeechPreventsTheAutomaticOpening(t *testing.T) {
	var calls atomic.Int32
	app, remote := voiceTestApp(t, providerFunc(func(_ context.Context, _ Profile, _ []ModelMessage, emit func(string) error) error {
		calls.Add(1)
		return emit("我在听。 ")
	}))
	id := voiceJSON(t, remote, "/api/conversations", "owner-fixture", map[string]string{"kind": "call"})["id"].(string)
	ticket := voiceJSON(t, remote, "/api/voice/sessions", "owner-fixture", map[string]string{"conversation_id": id})["ticket"].(string)
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, strings.Replace(remote.URL, "http:", "ws:", 1)+"/api/voice/realtime?ticket="+ticket, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	readVoice(t, ctx, conn, "session.ready")
	asr := <-(app.VoiceProvider.(*fixtureVoiceProvider)).opened
	asr.events <- ASREvent{Type: "speech", ItemID: "hello"}
	asr.events <- ASREvent{Type: "final", ItemID: "hello", Text: "想先说说今天的事"}
	readVoice(t, ctx, conn, "response.done")
	timer := time.NewTimer(5200 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	_ = wsWrite(ctx, conn, map[string]string{"type": "ping"})
	readVoice(t, ctx, conn, "pong")
	messages, _ := app.Store.Messages(ctx, id)
	if calls.Load() != 1 || len(messages) != 2 || messages[0].Role != "user" {
		t.Fatal("unexpected unsolicited opening", calls.Load(), messages)
	}
	_ = wsWrite(ctx, conn, map[string]string{"type": "session.stop"})
}

func TestInitialVoiceActivitySuppressesOpeningBeforeASRTextArrives(t *testing.T) {
	var calls atomic.Int32
	app, remote := voiceTestApp(t, providerFunc(func(_ context.Context, _ Profile, _ []ModelMessage, emit func(string) error) error {
		calls.Add(1)
		return emit("不应发起开场")
	}))
	id := voiceJSON(t, remote, "/api/conversations", "owner-fixture", map[string]string{"kind": "call"})["id"].(string)
	ticket := voiceJSON(t, remote, "/api/voice/sessions", "owner-fixture", map[string]string{"conversation_id": id})["ticket"].(string)
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	conn, _, e := websocket.Dial(ctx, strings.Replace(remote.URL, "http:", "ws:", 1)+"/api/voice/realtime?ticket="+ticket, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer conn.CloseNow()
	readVoice(t, ctx, conn, "session.ready")
	// Recognizer intentionally sends no partial, speech, or final events.
	raw := make([]byte, 3200)
	for i := 0; i < len(raw); i += 2 {
		binary.LittleEndian.PutUint16(raw[i:i+2], 4000)
	}
	for i := 0; i < 4; i++ {
		if e = conn.Write(ctx, websocket.MessageBinary, raw); e != nil {
			t.Fatal(e)
		}
	}
	select {
	case <-time.After(5200 * time.Millisecond):
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	_ = wsWrite(ctx, conn, map[string]string{"type": "ping"})
	readVoice(t, ctx, conn, "pong")
	rows, e := app.Store.Messages(ctx, id)
	if e != nil || len(rows) != 0 || calls.Load() != 0 {
		t.Fatal("opening interrupted pre-transcript speech", e, rows, calls.Load())
	}
	_ = wsWrite(ctx, conn, map[string]string{"type": "session.stop"})
}
