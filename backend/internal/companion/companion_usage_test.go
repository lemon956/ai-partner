package companion

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type scenarioClock struct{ at time.Time }

func (c *scenarioClock) Now() time.Time { return c.at }

func TestUsageCacheAndUnknownAccounting(t *testing.T) {
	provider := NewCompatibleProvider()
	meter := provider.meter(context.Background(), Profile{ID: "test", purpose: "chat"})
	meter.observe([]byte(`{"usage":{"prompt_tokens":100,"completion_tokens":50,"prompt_tokens_details":{"cached_tokens":20},"total_tokens":150}}`))
	calculateUsageCost(&meter.record, UsagePolicy{Prices: []UsagePrice{{ModelID: "test", Currency: "CNY", Input: 10, Output: 20, Cached: 1}}})
	if meter.record.Total == nil || *meter.record.Total != 150 || meter.record.Cost == nil || math.Abs(*meter.record.Cost-.00182) > 1e-12 {
		t.Fatalf("cache accounting: %+v", meter.record)
	}
	unknown := provider.meter(context.Background(), Profile{ID: "test", purpose: "chat"})
	unknown.observe([]byte(`{"usage":{"prompt_tokens":-1}}`))
	calculateUsageCost(&unknown.record, UsagePolicy{Prices: []UsagePrice{{ModelID: "test", Currency: "CNY", Input: 10}}})
	if unknown.record.Total != nil || unknown.record.Cost != nil {
		t.Fatal("missing/invalid usage must stay unknown")
	}
	meter.record.Input = nil
	meter.record.Output = nil
	meter.record.Units["characters"] = 12
	meter.record.Cost = nil
	calculateUsageCost(&meter.record, UsagePolicy{Prices: []UsagePrice{{ModelID: "test", Currency: "CNY", Unit: "characters", UnitPrice: .01}}})
	if meter.record.Cost == nil || math.Abs(*meter.record.Cost-.12) > 1e-12 {
		t.Fatal("character pricing not recorded")
	}
}

func TestUsageStreamCapturesTrailingUsageAndCancellation(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"hi\"},\"finish_reason\":\"stop\"}]}\n\ndata: {\"choices\":[],\"usage\":{\"prompt_tokens\":10,\"completion_tokens\":2,\"total_tokens\":12}}\n\ndata: [DONE]\n\n"))
	}))
	defer upstream.Close()
	provider := NewCompatibleProvider()
	records := []UsageRecord{}
	provider.RecordUsage = func(_ context.Context, v UsageRecord) { records = append(records, v) }
	profile := Profile{ID: "test", Adapter: "compatible", BaseURL: upstream.URL, Model: "model", purpose: "chat"}
	policy := UsagePolicy{Prices: []UsagePrice{{ModelID: "test", Currency: "CNY", Input: 10, Output: 20, Cached: 1}}}
	provider.UsagePolicy = func(context.Context) UsagePolicy { return policy }
	ctx := usageConversation(context.Background(), "conversation")
	if err := provider.Stream(ctx, profile, []ModelMessage{{Role: "user", Content: "hello"}}, func(string) error { policy.Prices[0].Input = 100; return nil }); err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].Total == nil || *records[0].Total != 12 || records[0].ConversationID != "conversation" {
		t.Fatalf("trailing usage lost: %+v", records)
	}
	if records[0].Price == nil || records[0].Price.Input != 10 {
		t.Fatal("a price edit during generation changed an in-flight call's price")
	}
	err := provider.Stream(ctx, profile, []ModelMessage{{Role: "user", Content: "hello"}}, func(string) error { return context.Canceled })
	if err == nil || len(records) != 2 || records[1].Status != "interrupted" || records[1].Total != nil {
		t.Fatal("cancelled attempts must remain visible with unknown totals")
	}
}

func TestVoiceDrainTracksPlaybackWithoutConsumingNewCredit(t *testing.T) {
	window := newPCMWindow()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := window.wait(ctx, 48000); err != nil {
		t.Fatal(err)
	}
	for range 6 {
		window.ack(7680)
	}
	window.ack(1920)
	if err := window.drained(ctx); err != nil {
		t.Fatal(err)
	}
	if err := window.drained(ctx); err != nil {
		t.Fatal("drain consumed audio credit", err)
	}
	sent, acked := window.progress()
	if sent != 48000 || acked != 48000 {
		t.Fatalf("incorrect playback counters %d/%d", sent, acked)
	}
	if err := window.wait(ctx, 1920); err != nil {
		t.Fatal(err)
	}
	sent, acked = window.progress()
	if sent != 49920 || acked != 48000 {
		t.Fatal("new playback was not isolated from drained buffers")
	}
}

func TestCompanionVirtualDaysLifecycle(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	clock := &scenarioClock{time.Date(2031, 1, 1, 9, 0, 0, 0, time.UTC)}
	store.Clock = clock
	settings := DefaultSettings()
	if err := settings.Validate(); err != nil {
		t.Fatal(err)
	}
	settings.Followup.Enabled = true
	settings.Tools.Notifications.WebhookURL = "https://must-not-be-called.invalid"
	conversation, err := store.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	user, _, err := store.BeginTurn(ctx, conversation.ID, "下周有面试", false)
	if err != nil {
		t.Fatal(err)
	}
	memoryID := identifier()
	eventAt := clock.at.AddDate(0, 0, 7)
	_, err = store.db.ExecContext(ctx, `INSERT INTO memories(id,content,kind,status,source_message_id,created_at,updated_at,occurred_at,semantic_key,search_tokens) VALUES($1,'用户有面试','event','active',$2,$3,$3,$4,'event.interview','面试')`, memoryID, user.ID, clock.at, eventAt)
	if err != nil {
		t.Fatal(err)
	}
	if err = store.runFollowups(ctx, settings, clock.at); err != nil {
		t.Fatal(err)
	}
	events, err := store.LifeEvents(ctx)
	if err != nil || len(events) != 1 {
		t.Fatalf("events: %v %v", events, err)
	}
	// Day 3: reschedule; the old date must never create a check-in.
	clock.at = clock.at.AddDate(0, 0, 2)
	eventAt = eventAt.AddDate(0, 0, 2)
	_, err = store.db.ExecContext(ctx, `UPDATE memories SET occurred_at=$2,version=version+1 WHERE id=$1`, memoryID, eventAt)
	if err != nil {
		t.Fatal(err)
	}
	clock.at = eventAt.Add(-24 * time.Hour)
	if err = store.runFollowups(ctx, settings, clock.at); err != nil {
		t.Fatal(err)
	}
	notices, _ := store.Notifications(ctx)
	if len(notices) != 0 {
		t.Fatal("old event date triggered")
	}
	// Day 11: a single free in-app notice; repeated scheduler execution is idempotent.
	clock.at = eventAt.Add(24 * time.Hour)
	for range 3 {
		if err = store.runFollowups(ctx, settings, clock.at); err != nil {
			t.Fatal(err)
		}
	}
	notices, err = store.Notifications(ctx)
	if err != nil || len(notices) != 1 || notices[0].ConversationID != conversation.ID {
		t.Fatalf("notice missing/duplicated: %+v %v", notices, err)
	}
	var paid int
	if err = store.db.QueryRowContext(ctx, `SELECT count(*) FROM notification_outbox WHERE channel='webhook'`).Scan(&paid); err != nil || paid != 0 {
		t.Fatal("automated care used a third-party webhook")
	}
	events, _ = store.LifeEvents(ctx)
	if err = store.updateLifeEvent(ctx, memoryID, LifeEventUpdate{Version: events[0].Version, Status: "cancelled", FollowupEnabled: false}); err != nil {
		t.Fatal(err)
	}
	clock.at = clock.at.AddDate(0, 0, 30)
	if err = store.runFollowups(ctx, settings, clock.at); err != nil {
		t.Fatal(err)
	}
	notices, _ = store.Notifications(ctx)
	if len(notices) != 1 {
		t.Fatal("cancelled event repeated")
	}
	if _, err = store.db.ExecContext(ctx, `DELETE FROM memories WHERE id=$1`, memoryID); err != nil {
		t.Fatal(err)
	}
	notices, _ = store.Notifications(ctx)
	if len(notices) != 0 {
		t.Fatal("forgotten event retained its automatic notification")
	}
}

func TestDelayedEventExtractionUsesUserEvidenceTime(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	clock := &scenarioClock{time.Date(2031, 5, 1, 9, 0, 0, 0, time.UTC)}
	store.Clock = clock
	settings := DefaultSettings()
	if err := settings.Validate(); err != nil {
		t.Fatal(err)
	}
	settings.Followup.Enabled = true
	conversation, err := store.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	user, _, err := store.BeginTurn(ctx, conversation.ID, "下周有面试", false)
	if err != nil {
		t.Fatal(err)
	}
	occurred := clock.at.AddDate(0, 0, 7)
	clock.at = occurred.Add(24 * time.Hour)
	// Simulate a delayed memory worker: extraction happens after the planned event,
	// but the original user evidence clearly described a future plan.
	_, err = store.db.ExecContext(ctx, `INSERT INTO memories(id,content,kind,status,source_message_id,created_at,updated_at,occurred_at,semantic_key,search_tokens) VALUES($1,'用户有面试','event','active',$2,$3,$3,$4,'event.interview','面试')`, identifier(), user.ID, clock.at, occurred)
	if err != nil {
		t.Fatal(err)
	}
	if err = store.runFollowups(ctx, settings, clock.at); err != nil {
		t.Fatal(err)
	}
	notices, err := store.Notifications(ctx)
	if err != nil || len(notices) != 1 {
		t.Fatalf("delayed extraction lost a recent plan: %+v %v", notices, err)
	}
}

func TestFollowupSchedulerDoesNotUseThePageLimit(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	clock := &scenarioClock{time.Date(2031, 6, 2, 9, 0, 0, 0, time.UTC)}
	store.Clock = clock
	settings := DefaultSettings()
	if err := settings.Validate(); err != nil {
		t.Fatal(err)
	}
	settings.Followup.Enabled = true
	dueID := identifier()
	created := clock.at.AddDate(0, -3, 0)
	occurred := clock.at.Add(-24 * time.Hour)
	_, err := store.db.ExecContext(ctx, `INSERT INTO memories(id,content,kind,status,created_at,updated_at,occurred_at,semantic_key,search_tokens) VALUES($1,'较早记录的近期面试','event','active',$2,$2,$3,'event.old-interview','面试')`, dueID, created, occurred)
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.db.ExecContext(ctx, `INSERT INTO memories(id,content,kind,status,created_at,updated_at,occurred_at,semantic_key,search_tokens) SELECT 'newer-event-'||i,'更晚的计划','event','active',$1,$1,$2,'event.newer.'||i,'计划' FROM generate_series(1,201) i`, clock.at.Add(-time.Hour), clock.at.AddDate(0, 1, 0))
	if err != nil {
		t.Fatal(err)
	}
	if err = store.syncLifeEvents(ctx, settings.Followup, clock.at); err != nil {
		t.Fatal(err)
	}
	_, err = store.db.ExecContext(ctx, `UPDATE life_events SET updated_at=$2 WHERE id=$1`, dueID, created)
	if err != nil {
		t.Fatal(err)
	}
	page, err := store.LifeEvents(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range page {
		if v.ID == dueID {
			t.Fatal("fixture must place due event outside the UI page")
		}
	}
	if err = store.runFollowups(ctx, settings, clock.at); err != nil {
		t.Fatal(err)
	}
	notices, err := store.Notifications(ctx)
	if err != nil || len(notices) != 1 || notices[0].Body != "较早记录的近期面试" {
		t.Fatalf("due event was lost behind UI pagination: %+v %v", notices, err)
	}
}

func TestUsageReportsPricesAndMonthlyThreshold(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	clock := &scenarioClock{time.Date(2032, 2, 3, 10, 0, 0, 0, time.UTC)}
	store.Clock = clock
	settings := DefaultSettings()
	settings.Usage = UsagePolicy{Prices: []UsagePrice{{ModelID: "default", Currency: "CNY", Input: 10, Output: 20, Cached: 1}}, Limits: []UsageLimit{{ID: "monthly", Period: "month", Scope: "all", Tokens: 100, Currency: "CNY"}}}
	if err := store.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	input, output, total := int64(100), int64(50), int64(150)
	record := UsageRecord{ID: identifier(), Purpose: "memory", ConversationID: "deleted-conversation", ModelID: "default", Model: "example", Provider: "example-api", StartedAt: clock.at, Status: "completed", Input: &input, Output: &output, Total: &total, Units: map[string]float64{"requests": 1}}
	calculateUsageCost(&record, settings.Usage)
	record.pricingResolved = true
	store.recordUsage(nil)(ctx, record)
	// A subsequent tariff refresh must not reprice the first record.
	settings.Usage.Prices[0].Input = 100
	if err := store.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	record.ID = identifier()
	record.Purpose = "chat"
	calculateUsageCost(&record, settings.Usage)
	store.recordUsage(nil)(ctx, record)
	for range 2 {
		if err := store.checkUsageLimits(ctx, settings, clock.at); err != nil {
			t.Fatal(err)
		}
	}
	notices, err := store.Notifications(ctx)
	if err != nil || len(notices) != 1 {
		t.Fatalf("threshold repeated: %d %v", len(notices), err)
	}
	server := NewServer(store, fixtureProvider(), Config{})
	request := httptest.NewRequest("GET", "/api/usage?group=purpose&from=2032-02-01T00:00:00Z&to=2032-03-01T00:00:00Z", nil)
	response := httptest.NewRecorder()
	if err = server.usageReport(response, request); err != nil {
		t.Fatal(err)
	}
	var report struct {
		Groups []UsageGroup  `json:"groups"`
		Calls  []UsageRecord `json:"calls"`
	}
	if err = json.Unmarshal(response.Body.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if len(report.Groups) != 2 || len(report.Calls) != 2 {
		t.Fatalf("unexpected report %s", response.Body.String())
	}
	costs := map[float64]bool{}
	for _, r := range report.Calls {
		if r.Cost == nil {
			t.Fatal("known usage cost missing")
		}
		costs[*r.Cost] = true
	}
	if len(costs) != 2 {
		t.Fatal("historical price changed")
	}
	// The same rule can notify again in a later natural month.
	clock.at = clock.at.AddDate(0, 1, 0)
	record.ID = identifier()
	record.StartedAt = clock.at
	store.recordUsage(nil)(ctx, record)
	if err = store.checkUsageLimits(ctx, settings, clock.at); err != nil {
		t.Fatal(err)
	}
	notices, _ = store.Notifications(ctx)
	if len(notices) != 2 {
		t.Fatal("new monthly threshold not delivered")
	}
}

func TestCapabilityStatusDoesNotClaimUnverifiedAvailability(t *testing.T) {
	store := testStore(t)
	server := NewServer(store, fixtureProvider(), Config{})
	settings := DefaultSettings()
	settings.Profiles[0].BaseURL = "http://localhost:9191"
	settings.Profiles[0].Model = "example"
	states, err := server.capabilityStatuses(context.Background(), settings, "mobile_web")
	if err != nil {
		t.Fatal(err)
	}
	if states["chat"].State != "unverified" || states["realtime"].Configured || states["realtime"].State != "disabled" {
		t.Fatalf("incorrect availability %+v", states)
	}
	fingerprint := server.modelFingerprint(settings.Profile("chat"))
	_, err = store.db.Exec(`INSERT INTO model_checks(fingerprint,capability,success,scope,checked_at) VALUES($1,'chat',true,'sample',$2)`, fingerprint, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	states, err = server.capabilityStatuses(context.Background(), settings, "desktop_web")
	if err != nil || states["chat"].State != "unverified" {
		t.Fatalf("model diagnostics must not verify a purpose: %+v %v", states, err)
	}
	versions, _ := store.purposeVersions(context.Background())
	key := server.purposeFingerprint(settings, "chat", versions)
	_, err = store.db.Exec(`INSERT INTO purpose_checks(role,fingerprint,success,scope,detail,checked_at) VALUES('chat',$1,true,'purpose_sample','用途样例通过',$2)`, key, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	states, err = server.capabilityStatuses(context.Background(), settings, "desktop_web")
	if err != nil || states["chat"].State != "available" {
		t.Fatal(states, err)
	}
	settings.Profiles[0].Model = "changed"
	states, err = server.capabilityStatuses(context.Background(), settings, "desktop_web")
	if err != nil || states["chat"].State != "unverified" {
		t.Fatal("changed model inherited stale success")
	}
}

func TestCompanionLocalDayBoundary(t *testing.T) {
	// Local dates use the configured timezone, including DST boundaries.
	at := time.Date(2031, 3, 9, 12, 0, 0, 0, time.UTC)
	start := periodStart(at, "day", "America/New_York")
	if start.Hour() != 0 || start.In(time.UTC).Hour() != 5 {
		t.Fatal("local-day boundary incorrect")
	}
}
