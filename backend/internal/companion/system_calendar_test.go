package companion

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func systemCalendarTarget(t *testing.T, s *Store) string {
	t.Helper()
	enabled := true
	if e := s.RegisterDevice(context.Background(), Device{ID: "system-fixture", Name: "目标手机", Platform: "android", Calendars: []DeviceCalendar{{ID: "1", Name: "本地日历", Writable: true, SupportsReminders: &enabled, Default: true}}}); e != nil {
		t.Fatal(e)
	}
	return "device:system-fixture/1"
}
func systemCalendarInput(t *testing.T, s *Store) CalendarInput {
	return CalendarInput{Title: "去睡觉", StartsAt: stamp(s.clockNow().Add(5 * time.Minute)), EndsAt: stamp(s.clockNow().Add(6 * time.Minute)), Timezone: "Asia/Shanghai", Target: systemCalendarTarget(t, s), IdempotencyKey: identifier()}
}

// 系统日历接管到点提示后，不具备设备目标的请求不能回退创建应用内部定时任务。
func TestSystemCalendarRejectsLocalOnlyTargetsAndDoesNotCreateAppTimers(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	settings := DefaultToolSettings()
	input := systemCalendarInput(t, store)
	for _, target := range []string{"", "partner"} {
		bad := input
		bad.Target = target
		if _, e := store.PutCalendarEvent(ctx, "", bad, settings); httpStatus(e) != 422 {
			t.Fatal(target, e)
		}
	}
	e, err := store.PutCalendarEvent(ctx, "", input, settings)
	if err != nil {
		t.Fatal(err)
	}
	if e.SyncState != "pending" || e.RemindBeforeMinutes == nil || *e.RemindBeforeMinutes != 0 {
		t.Fatal(e)
	}
	rows, _ := store.Reminders(ctx)
	if len(rows) != 0 {
		t.Fatal("system event created an application timer", rows)
	}
	cmd, err := store.ClaimDeviceCommand(ctx, "system-fixture")
	if err != nil || cmd == nil {
		t.Fatal(cmd, err)
	}
	var command struct {
		Event CalendarEvent `json:"event"`
	}
	if err = json.Unmarshal(cmd.Arguments, &command); err != nil || command.Event.RemindBeforeMinutes == nil || *command.Event.RemindBeforeMinutes != 0 {
		t.Fatal(command, err)
	}
	if e := store.AckDeviceCommand(ctx, "system-fixture", cmd.ID, DeviceAck{LeaseToken: cmd.LeaseToken, Success: true}); httpStatus(e) != 422 {
		t.Fatal("empty device write receipt accepted", e)
	}

	if err = store.AckDeviceCommand(ctx, "system-fixture", cmd.ID, DeviceAck{LeaseToken: cmd.LeaseToken, Success: true, ExternalID: "native-1"}); err != nil {
		t.Fatal(err)
	}
	e, _ = store.CalendarEvent(ctx, e.ID)
	if e.SyncState != "synced" {
		t.Fatal(e)
	}
	disabled := false
	if err = store.RegisterDevice(ctx, Device{ID: "system-fixture", Name: "账户提醒能力已变更", Platform: "android", Calendars: []DeviceCalendar{{ID: "1", Name: "本地日历", Writable: true, SupportsReminders: &disabled}}}); err != nil {
		t.Fatal(err)
	}
	if err = store.CancelCalendarEvent(ctx, e.ID, e.Version); err != nil {
		t.Fatal(err)
	}
	cmd, err = store.ClaimDeviceCommand(ctx, "system-fixture")
	if err != nil || cmd == nil || cmd.Action != "delete" {
		t.Fatal(cmd, err)
	}
	e, _ = store.CalendarEvent(ctx, e.ID)
	if e.SyncState != "pending" {
		t.Fatal("cancellation claimed device success before ack", e)
	}
}
func TestSystemCalendarRetiresOldOperationsAndRejectsAccountsWithoutAlarms(t *testing.T) {
	app, client := testServer(t, fixtureProvider(), "owner")
	for _, method := range []string{"GET", "POST", "PUT", "DELETE"} {
		path := "/api/reminders"
		if method == "PUT" || method == "DELETE" {
			path += "/old"
		}
		client.request(method, path, map[string]any{}, 410)
	}
	for _, d := range builtinTools(DefaultToolSettings()) {
		if strings.HasPrefix(d.Name, "reminder.") || d.Name == "subscription.create" {
			t.Fatal("retired tool exposed", d)
		}
	}
	ctx := context.Background()
	no := false
	if e := app.Store.RegisterDevice(ctx, Device{ID: "no-alarm", Name: "只可写不可提醒", Platform: "android", Calendars: []DeviceCalendar{{ID: "1", Name: "无闹铃账户", Writable: true, SupportsReminders: &no}}}); e != nil {
		t.Fatal(e)
	}
	v := systemCalendarInput(t, app.Store)
	v.Target = "device:no-alarm/1"
	if _, e := app.Store.PutCalendarEvent(ctx, "", v, DefaultToolSettings()); httpStatus(e) != 422 {
		t.Fatal(e)
	}
}

// 查询操作可以给后续写入提供参数，但写入请求仍需保持待确认状态直至设备回报。
func TestSystemCalendarWorkflowContinuesReadAndPreservesPendingState(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	settings := DefaultSettings()
	settings.Tools.Enabled = true
	settings.Profiles[0].BaseURL = "https://fixture.invalid"
	settings.Profiles[0].Model = "fixture"
	settings.Memory.Enabled = false
	target := systemCalendarTarget(t, store)
	calls := 0
	provider := providerFunc(func(_ context.Context, _ Profile, m []ModelMessage, emit func(string) error) error {
		calls++
		if calls == 1 {
			return emit(`{"calls":[{"name":"clock.now","arguments":{}}]}`)
		}
		var in struct {
			Completed []ToolRun `json:"completed_calls"`
		}
		if e := json.Unmarshal([]byte(m[1].Content), &in); e != nil || len(in.Completed) != 1 {
			t.Fatal("read result lost", e, m[1].Content)
		}
		return emit(string(mustJSON(ToolPlan{Calls: []PlannedCall{{Name: "calendar.create", UserRequested: true, Arguments: mustJSON(CalendarInput{Title: "去睡觉", StartsAt: stamp(store.clockNow().Add(5 * time.Minute)), EndsAt: stamp(store.clockNow().Add(6 * time.Minute)), Timezone: "Asia/Shanghai", Target: target})}}})))
	})
	app := NewServer(store, provider, Config{})
	c, _ := store.CreateConversation(ctx)
	u, _, _ := store.BeginMemoryTurn(ctx, c.ID, "五分钟后叫我去睡觉", nil, settings.Memory)
	runs, note := app.runChatTools(ctx, settings, settings.Profile("chat"), c.ID, u, nil, func(string, any) error { return nil })
	if note != "" || len(runs) != 2 || runs[1].State != "succeeded" {
		t.Fatal(runs, note)
	}
	var e CalendarEvent
	_ = json.Unmarshal(runs[1].Result, &e)
	if e.SyncState != "pending" {
		t.Fatal(e)
	}
	if toolCompletionReceipt(runs) != "" {
		t.Fatal(toolCompletionReceipt(runs))
	}
}

// 升级后停用旧定时任务的同时保留用户可查看的历史数据。
func TestSystemCalendarUpgradeRetiresTimersWithoutDeletingHistory(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	v, e := store.PutReminder(ctx, "", futureReminder("旧提醒", "old-timer"), DefaultToolSettings())
	if e != nil {
		t.Fatal(e)
	}
	if _, e = store.db.ExecContext(ctx, systemCalendarOnlySchema); e != nil {
		t.Fatal(e)
	}
	r, e := store.Reminder(ctx, v.ID)
	if e != nil || r.Status != "cancelled" || r.NextRunAt != nil {
		t.Fatal(r, e)
	}
}

func TestSystemCalendarLegacyEventCanMoveIntoAuthorizedCalendar(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	input := systemCalendarInput(t, s)
	id := identifier()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO calendar_events(id,title,starts_at,ends_at,timezone,target,idempotency_key) VALUES($1,$2,$3,$4,$5,'partner',$6)`, id, input.Title, input.StartsAt, input.EndsAt, input.Timezone, identifier()); err != nil {
		t.Fatal(err)
	}
	input.Version = 1
	event, err := s.PutCalendarEvent(ctx, id, input, DefaultToolSettings())
	if err != nil || event.Target != input.Target || event.SyncState != "pending" {
		t.Fatal(event, err)
	}
	command, err := s.ClaimDeviceCommand(ctx, "system-fixture")
	if err != nil || command == nil {
		t.Fatal(command, err)
	}
}
