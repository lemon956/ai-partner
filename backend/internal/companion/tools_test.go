package companion

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// 以夏令时为边界验证当地钟表时间，防止直接加固定小时数造成重复或错过触发时刻。
func TestSchedulesUseLocalWallTimeAndDST(t *testing.T) {
	cases := []struct {
		zone, after, want string
		schedule          Schedule
	}{
		{"America/New_York", "2026-03-08T00:00:00Z", "2026-03-09T06:30:00Z", Schedule{Frequency: "daily", Time: "02:30", Anchor: "2026-03-01", Interval: 1}},
		{"America/New_York", "2026-11-01T00:00:00Z", "2026-11-01T05:30:00Z", Schedule{Frequency: "daily", Time: "01:30", Anchor: "2026-10-01", Interval: 1}},
		{"America/New_York", "2026-11-01T05:31:00Z", "2026-11-02T06:30:00Z", Schedule{Frequency: "daily", Time: "01:30", Anchor: "2026-10-01", Interval: 1}},
		{"Asia/Shanghai", "2026-02-01T00:00:00Z", "2026-03-31T01:00:00Z", Schedule{Frequency: "monthly", Time: "09:00", Day: 31, Anchor: "2026-01-01", Interval: 1}},
		{"Asia/Shanghai", "2026-11-30T02:00:00Z", "2026-12-07T01:00:00Z", Schedule{Frequency: "weekly", Time: "09:00", Weekdays: []int{1}, Anchor: "2026-11-30", Interval: 1}},
	}
	for _, c := range cases {
		after, _ := time.Parse(time.RFC3339, c.after)
		if err := c.schedule.Validate(c.zone, after); err != nil {
			t.Fatal(err)
		}
		next, err := c.schedule.Next(after, c.zone)
		if err != nil || next.Format(time.RFC3339) != c.want {
			t.Errorf("%s after %s: %s %v, want %s", c.zone, c.after, next, err, c.want)
		}
	}
}
func futureReminder(title, key string) ReminderInput {
	return ReminderInput{Title: title, Timezone: "Asia/Shanghai", Schedule: Schedule{Frequency: "once", At: time.Now().Add(time.Hour).UTC().Format(time.RFC3339)}, Channels: []string{"in_app"}, IdempotencyKey: key}
}
func TestReminderIdempotencyConcurrentSchedulingAndCancellation(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	settings := DefaultToolSettings()
	input := futureReminder("提交报告", "same-request")
	first, err := store.PutReminder(ctx, "", input, settings)
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.PutReminder(ctx, "", input, settings)
	if err != nil || first.ID != second.ID {
		t.Fatal("idempotency failed", err)
	}
	due, _ := time.Parse(time.RFC3339, *first.NextRunAt)
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := store.ScheduleDue(ctx, due.Add(time.Second), settings); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	notices, err := store.Notifications(ctx)
	if err != nil || len(notices) != 1 {
		t.Fatalf("duplicate/missing occurrence: %d %v", len(notices), err)
	}
	next, err := store.PutReminder(ctx, "", futureReminder("取消的任务", "cancel-request"), settings)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CancelReminder(ctx, next.ID, next.Version); err != nil {
		t.Fatal(err)
	}
	if err := store.CancelReminder(ctx, next.ID, next.Version); httpStatus(err) != 409 {
		t.Fatal("stale cancellation accepted", err)
	}
	if _, err := store.ScheduleDue(ctx, due.Add(2*time.Hour), settings); err != nil {
		t.Fatal(err)
	}
	notices, _ = store.Notifications(ctx)
	if len(notices) != 1 {
		t.Fatal("cancelled task was delivered")
	}
}
func TestWebhookDeliveryRetriesAndVersionFences(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	var calls atomic.Int32
	var deliveryID string
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		id := r.Header.Get("Idempotency-Key")
		if id == "" {
			t.Error("missing dedupe key")
		}
		if deliveryID != "" && deliveryID != id {
			t.Error("retry identity changed")
		}
		deliveryID = id
		if calls.Load() == 1 {
			w.WriteHeader(503)
		} else {
			w.WriteHeader(204)
		}
	}))
	defer receiver.Close()
	settings := DefaultToolSettings()
	settings.Notifications.WebhookURL = receiver.URL
	input := futureReminder("提醒", "webhook")
	input.Channels = []string{"in_app", "webhook"}
	reminder, err := store.PutReminder(ctx, "", input, settings)
	if err != nil {
		t.Fatal(err)
	}
	due, _ := time.Parse(time.RFC3339, *reminder.NextRunAt)
	if _, err := store.ScheduleDue(ctx, due.Add(time.Second), settings); err != nil {
		t.Fatal(err)
	}
	worker := ToolWorker{Store: store}
	if _, err := worker.deliverOne(ctx, due.Add(time.Second), settings); err != nil {
		t.Fatal(err)
	}
	if _, err := worker.deliverOne(ctx, due.Add(time.Minute), settings); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatal("retry failed", calls.Load())
	}
	notices, _ := store.Notifications(ctx)
	if notices[0].Deliveries[0]["state"] != "sent" {
		t.Fatal(notices)
	}
	input.IdempotencyKey = "another"
	reminder, err = store.PutReminder(ctx, "", input, settings)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = store.ScheduleDue(ctx, due.Add(time.Second), settings)
	if err := store.CancelReminder(ctx, reminder.ID, reminder.Version); err != nil {
		t.Fatal(err)
	}
	_, _ = worker.deliverOne(ctx, due.Add(time.Minute), settings)
	if calls.Load() != 2 {
		t.Fatal("old cancelled outbox sent")
	}
}
func TestExpiredRemindersDoNotFloodOnRestart(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	settings := DefaultToolSettings()
	v, err := store.PutReminder(ctx, "", futureReminder("旧任务", "expired"), settings)
	if err != nil {
		t.Fatal(err)
	}
	due, _ := time.Parse(time.RFC3339, *v.NextRunAt)
	if _, err := store.ScheduleDue(ctx, due.Add(8*24*time.Hour), settings); err != nil {
		t.Fatal(err)
	}
	notices, _ := store.Notifications(ctx)
	if len(notices) != 0 {
		t.Fatal("expired notification was replayed")
	}
	var state string
	_ = store.db.QueryRow(`SELECT state FROM reminder_occurrences WHERE reminder_id=$1`, v.ID).Scan(&state)
	if state != "missed" {
		t.Fatal(state)
	}
}

// 领取日历命令只代表设备开始处理，最终成功状态必须来自有效回执。
func TestDeviceCalendarRequiresActualAcknowledgement(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	settings := DefaultToolSettings()
	if err := store.RegisterDevice(ctx, Device{ID: "android-test", Name: "测试手机", Platform: "android", Calendars: []DeviceCalendar{{ID: "1", Name: "本地日历", Writable: true}}}); err != nil {
		t.Fatal(err)
	}
	input := CalendarInput{Title: "项目会议", StartsAt: time.Now().Add(2 * time.Hour).UTC().Format(time.RFC3339), EndsAt: time.Now().Add(3 * time.Hour).UTC().Format(time.RFC3339), Timezone: "Asia/Shanghai", Target: "device:android-test/1", IdempotencyKey: "calendar-request"}
	event, err := store.PutCalendarEvent(ctx, "", input, settings)
	if err != nil {
		t.Fatal(err)
	}
	if event.SyncState != "pending" {
		t.Fatal("pretended native write succeeded")
	}
	command, err := store.ClaimDeviceCommand(ctx, "android-test")
	if err != nil || command == nil {
		t.Fatal(err)
	}
	again, err := store.ClaimDeviceCommand(ctx, "android-test")
	if err != nil || again != nil {
		t.Fatal("device lease allowed concurrent delivery", err)
	}
	if err := store.AckDeviceCommand(ctx, "android-test", command.ID, DeviceAck{LeaseToken: "stale", Success: true}); httpStatus(err) != 409 {
		t.Fatal("stale lease accepted", err)
	}
	if err := store.AckDeviceCommand(ctx, "android-test", command.ID, DeviceAck{LeaseToken: command.LeaseToken, Success: true, ExternalID: "native-42"}); err != nil {
		t.Fatal(err)
	}
	event, _ = store.CalendarEvent(ctx, event.ID)
	if event.SyncState != "synced" || event.ExternalID != "native-42" {
		t.Fatal(event)
	}
	if err := store.CancelCalendarEvent(ctx, event.ID, event.Version); err != nil {
		t.Fatal(err)
	}
	command, err = store.ClaimDeviceCommand(ctx, "android-test")
	if err != nil || command == nil || command.Action != "delete" {
		t.Fatal("native deletion missing", err)
	}
}

// 验证条件从不满足到满足时才触发，并检查重复事件不会多次产生相同效果。
func TestEventConditionsUseTransitionsAndWebhookDeduplication(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	settings := DefaultToolSettings()
	settings.EventSources = []EventSource{{ID: "release", Kind: "json", URL: "https://example.com/version", IntervalSeconds: 60}}
	result, err := store.CreateSubscription(ctx, SubscriptionInput{Title: "新版本提醒", Source: "release", Field: "version", Repeat: true}, "watch-version", settings)
	if err != nil {
		t.Fatal(err)
	}
	_ = result
	at := time.Now()
	if count, err := store.ProcessEvent(ctx, "release", "one", json.RawMessage(`{"version":"v1"}`), true, at); err != nil || count != 0 {
		t.Fatal("snapshot must establish baseline", count, err)
	}
	for i, body := range []string{`{"version":"v1"}`, `{"version":"v2"}`, `{"version":"v2"}`, `{"version":"v1"}`} {
		count, err := store.ProcessEvent(ctx, "release", string(rune('a'+i)), json.RawMessage(body), true, at.Add(time.Duration(i+1)*time.Second))
		want := 0
		if i == 1 || i == 3 {
			want = 1
		}
		if err != nil || count != want {
			t.Fatal("transition error", i, count, err)
		}
	}
	if count, err := store.ProcessEvent(ctx, "release", "b", json.RawMessage(`{"version":"different"}`), false, at.Add(time.Minute)); err != nil || count != 0 {
		t.Fatal("webhook event duplicated", count, err)
	}
	notices, _ := store.Notifications(ctx)
	if len(notices) != 2 {
		t.Fatal("repeated state flooded notifications", len(notices))
	}
}
func TestSemanticChatExecutesAuthorizedToolsAndReportsActualResult(t *testing.T) {
	store := testStore(t)
	target := systemCalendarTarget(t, store)
	settings := DefaultSettings()
	settings.Profiles[0].BaseURL = "https://fixture.example/v1"
	settings.Profiles[0].Model = "fixture"
	settings.Tools.Enabled = true
	if err := store.SaveSettings(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
	provider := providerFunc(func(ctx context.Context, p Profile, messages []ModelMessage, emit func(string) error) error {
		if p.purpose == "reply_planning" {
			return emit(`{"calls":[]}`)
		}
		if messages[0].Content == toolPlannerPrompt {
			return emit(string(mustJSON(ToolPlan{Calls: []PlannedCall{{Name: "calendar.create", UserRequested: true, Arguments: mustJSON(CalendarInput{Title: "周报", StartsAt: stamp(store.clockNow().Add(time.Hour)), EndsAt: stamp(store.clockNow().Add(2 * time.Hour)), Timezone: "Asia/Shanghai", Target: target})}}})))
		}
		if !strings.Contains(messages[len(messages)-1].Content, "succeeded") {
			t.Error("reply did not receive real execution state")
		}
		return emit("已提交目标日历，等待设备同步。")
	})
	app := httptest.NewServer(NewServer(store, provider, Config{}))
	defer app.Close()
	client := testClient{t: t, url: app.URL}
	conversation := decoded[Conversation](t, client.request("POST", "/api/conversations", nil, 201))
	response := client.request("POST", "/api/conversations/"+conversation.ID+"/messages", map[string]string{"content": "以后周一早上九点叫我交周报"}, 200)
	if !strings.Contains(string(response), "event: tool") || !strings.Contains(string(response), "succeeded") {
		t.Fatal("tool execution feedback missing", string(response))
	}
	reminders, err := store.CalendarEvents(context.Background(), store.clockNow(), store.clockNow().Add(3*time.Hour))
	if err != nil || len(reminders) != 1 || reminders[0].Title != "周报" {
		t.Fatal(reminders, err)
	}
}

// 设备上传的旧快照不能覆盖尚在执行的新写入，需核对同步过程中的事件版本。
func TestCalendarSnapshotsFencePendingWritesAndRescheduleLinkedReminders(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	settings := DefaultToolSettings()
	if err := store.RegisterDevice(ctx, Device{ID: "gnome-fixture", Name: "GNOME", Platform: "linux", Calendars: []DeviceCalendar{{ID: "local", Name: "Local", Writable: true}}}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	start := now.Add(2 * time.Hour).Truncate(time.Second)
	end := start.Add(time.Hour)
	before := 10
	input := CalendarInput{Title: "会议", StartsAt: stamp(start), EndsAt: stamp(end), Timezone: "Asia/Shanghai", Target: "device:gnome-fixture/local", IdempotencyKey: "snapshot", RemindBeforeMinutes: &before}
	event, err := store.PutCalendarEvent(ctx, "", input, settings)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := CalendarSnapshot{CalendarID: "local", From: stamp(now.Add(-time.Hour)), To: stamp(now.Add(24 * time.Hour)), CapturedAt: time.Now().Format(time.RFC3339Nano), Complete: true, Events: []CalendarSnapshotEvent{}}
	if err = store.ImportCalendarSnapshot(ctx, "gnome-fixture", snapshot, settings); err != nil {
		t.Fatal(err)
	}
	current, _ := store.CalendarEvent(ctx, event.ID)
	if current.Status != "active" || current.SyncState != "pending" {
		t.Fatal("empty old snapshot cancelled pending write", current)
	}
	cmd, _ := store.ClaimDeviceCommand(ctx, "gnome-fixture")
	if err = store.AckDeviceCommand(ctx, "gnome-fixture", cmd.ID, DeviceAck{LeaseToken: cmd.LeaseToken, Success: true, ExternalID: "os-1"}); err != nil {
		t.Fatal(err)
	}
	// A snapshot started before the acknowledgement cannot delete the newly synced event.
	if err = store.ImportCalendarSnapshot(ctx, "gnome-fixture", snapshot, settings); err != nil {
		t.Fatal(err)
	}
	current, _ = store.CalendarEvent(ctx, event.ID)
	if current.Status != "active" {
		t.Fatal("stale read deleted new write")
	}
	shifted := start.Add(time.Hour)
	snapshot.CapturedAt = time.Now().Format(time.RFC3339Nano)
	snapshot.Events = []CalendarSnapshotEvent{{ExternalID: "os-1", Marker: "partner:" + event.ID, Title: "改期会议", StartsAt: stamp(shifted), EndsAt: stamp(end.Add(time.Hour)), Timezone: "Asia/Shanghai"}}
	if err = store.ImportCalendarSnapshot(ctx, "gnome-fixture", snapshot, settings); err != nil {
		t.Fatal(err)
	}
	current, _ = store.CalendarEvent(ctx, event.ID)
	if current.StartsAt != stamp(shifted) || current.Title != "改期会议" {
		t.Fatal(current)
	}
	reminders, _ := store.Reminders(ctx)
	if len(reminders) != 0 {
		t.Fatal(reminders)
	}
	// App writes pending on the server take priority over an older native read.
	input = current.CalendarInput
	input.Title = "最新修改"
	input.StartsAt = stamp(shifted.Add(time.Hour))
	input.EndsAt = stamp(end.Add(2 * time.Hour))
	current, err = store.PutCalendarEvent(ctx, current.ID, input, settings)
	if err != nil {
		t.Fatal(err)
	}
	snapshot.CapturedAt = time.Now().Format(time.RFC3339Nano)
	if err = store.ImportCalendarSnapshot(ctx, "gnome-fixture", snapshot, settings); err != nil {
		t.Fatal(err)
	}
	current, _ = store.CalendarEvent(ctx, event.ID)
	if current.Title != "最新修改" || current.SyncState != "pending" {
		t.Fatal("snapshot replaced pending app mutation", current)
	}
	cmd, _ = store.ClaimDeviceCommand(ctx, "gnome-fixture")
	var args struct {
		Event CalendarEvent `json:"event"`
	}
	_ = json.Unmarshal(cmd.Arguments, &args)
	if args.Event.ExternalID != "os-1" || args.Event.RemindBeforeMinutes == nil || *args.Event.RemindBeforeMinutes != 10 {
		t.Fatal("retry lost native mapping or alarm", args)
	}
	if err = store.AckDeviceCommand(ctx, "gnome-fixture", cmd.ID, DeviceAck{LeaseToken: cmd.LeaseToken, Success: true, ExternalID: "os-1"}); err != nil {
		t.Fatal(err)
	}
	snapshot.CapturedAt = time.Now().Format(time.RFC3339Nano)
	snapshot.Events = []CalendarSnapshotEvent{}
	if err = store.ImportCalendarSnapshot(ctx, "gnome-fixture", snapshot, settings); err != nil {
		t.Fatal(err)
	}
	current, _ = store.CalendarEvent(ctx, event.ID)
	reminders, _ = store.Reminders(ctx)
	if current.Status != "cancelled" || len(reminders) != 0 {
		t.Fatal("native deletion did not cancel linked reminder")
	}
}

func TestSearchFiltersUnsafeResultLinksAndUsesConfiguredProvider(t *testing.T) {
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search" || r.URL.Query().Get("q") != "今日天气" || r.URL.Query().Get("format") != "json" {
			t.Error("bad search request", r.URL)
		}
		writeJSON(w, 200, map[string]any{"results": []map[string]string{{"title": "bad", "url": "javascript:alert(1)"}, {"title": "good", "url": "https://example.com/source", "content": "<b>资料</b>"}}})
	}))
	defer remote.Close()
	s := &Server{}
	result, err := s.webSearch(context.Background(), SearchSettings{Enabled: true, Provider: "searxng", BaseURL: remote.URL, MaxResults: 5}, "今日天气")
	if err != nil {
		t.Fatal(err)
	}
	raw := string(mustJSON(result))
	if strings.Contains(raw, "javascript:") || strings.Contains(raw, "<b>") || !strings.Contains(raw, "https://example.com/source") {
		t.Fatal(raw)
	}
}

// 外部 MCP 工具同时受明确授权与持久化幂等约束，重复请求不能再次执行业务写入。
func TestMCPUsesExplicitAllowlistAndDurableIdempotency(t *testing.T) {
	store := testStore(t)
	var calls atomic.Int32
	remote := mcp.NewServer(&mcp.Implementation{Name: "fixture", Version: "1"}, nil)
	type args struct {
		Title string `json:"title"`
	}
	mcp.AddTool(remote, &mcp.Tool{Name: "calendar_add", Description: "fixture write"}, func(ctx context.Context, request *mcp.CallToolRequest, v args) (*mcp.CallToolResult, any, error) {
		calls.Add(1)
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "stored " + v.Title}}}, nil, nil
	})
	mcp.AddTool(remote, &mcp.Tool{Name: "forbidden", Description: "must not be available"}, func(ctx context.Context, request *mcp.CallToolRequest, v args) (*mcp.CallToolResult, any, error) {
		t.Error("forbidden called")
		return nil, nil, nil
	})
	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return remote }, nil)
	t.Setenv("PARTNER_TOOL_FIXTURE", "fixture-secret")
	host := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer fixture-secret" {
			t.Error("missing MCP authorization")
		}
		handler.ServeHTTP(w, r)
	}))
	defer host.Close()
	server := &Server{Store: store}
	settings := DefaultToolSettings()
	settings.MCP = []MCPConnection{{ID: "calendar", Enabled: true, URL: host.URL, APIKeyEnv: "PARTNER_TOOL_FIXTURE", AllowedTools: []string{"calendar_add"}}}
	definitions := server.ToolDefinitions(context.Background(), settings)
	found := false
	for _, definition := range definitions {
		if definition.Name == "mcp.calendar.forbidden" {
			t.Fatal("allowlist bypass")
		}
		found = found || definition.Name == "mcp.calendar.calendar_add"
	}
	if !found {
		t.Fatal("MCP discovery failed")
	}
	first, err := server.ExecuteTool(context.Background(), "mcp.calendar.calendar_add", json.RawMessage(`{"title":"meeting"}`), "same-mcp-call", "", "", settings)
	if err != nil || first.State != "succeeded" {
		t.Fatal(first, err)
	}
	second, err := server.ExecuteTool(context.Background(), "mcp.calendar.calendar_add", json.RawMessage(`{"title":"meeting"}`), "same-mcp-call", "", "", settings)
	if err != nil || second.ID != first.ID || calls.Load() != 1 {
		t.Fatal("duplicate MCP write", second, err, calls.Load())
	}
}

func TestCalendarMetadataEditKeepsSystemAlarmWithoutApplicationTimer(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	v := systemCalendarInput(t, store)
	event, e := store.PutCalendarEvent(ctx, "", v, DefaultToolSettings())
	if e != nil {
		t.Fatal(e)
	}
	v.Version = event.Version
	v.Title = "修改标题"
	v.RemindBeforeMinutes = nil
	event, e = store.PutCalendarEvent(ctx, event.ID, v, DefaultToolSettings())
	if e != nil {
		t.Fatal(e)
	}
	rows, e := store.Reminders(ctx)
	if e != nil || len(rows) != 0 || event.RemindBeforeMinutes == nil || *event.RemindBeforeMinutes != 0 {
		t.Fatal(event, rows, e)
	}
}
