//go:build acceptance

package companion

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRound1ToolLimitsAndUnavailableSource(t *testing.T) {
	for _, scenario := range []string{"over_limit", "blocked_timeout", "unconfigured_source"} {
		t.Run(scenario, func(t *testing.T) {
			s := testStore(t)
			ctx := context.Background()
			settings := DefaultSettings()
			settings.Tools.Enabled = true
			settings.Tools.MaxCalls = 1
			settings.Tools.TimeoutSeconds = 1
			plan := `{"calls":[{"name":"clock.now","arguments":{}},{"name":"clock.now","arguments":{}}]}`
			if scenario == "blocked_timeout" {
				upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
				defer upstream.Close()
				settings.Tools.Search.Enabled = true
				settings.Tools.Search.Provider = "searxng"
				settings.Tools.Search.BaseURL = upstream.URL
				plan = `{"calls":[{"name":"search.web","arguments":{"query":"TEST-MAP"}}]}`
			}
			if scenario == "unconfigured_source" {
				plan = `{"calls":[{"name":"subscription.create","arguments":{"title":"TEST-MAP签收提醒","source":"not-configured","field":"status","expected":"delivered"},"user_requested":true}]}`
			}
			provider := providerFunc(func(_ context.Context, _ Profile, _ []ModelMessage, emit func(string) error) error { return emit(plan) })
			app := NewServer(s, provider, Config{})
			c, _ := s.CreateConversation(ctx)
			u := r1Turn(t, s, c.ID, "TEST-MAP签收后提醒我", "completed", "none", settings.Memory)
			at := time.Now()
			runs, hint := app.runChatTools(ctx, settings, settings.Profiles[0], c.ID, u, nil, func(string, any) error { return nil })
			if scenario == "over_limit" {
				if len(runs) != 0 || !strings.Contains(hint, "超出限制") {
					t.Fatal(runs, hint)
				}
				return
			}
			if len(runs) != 1 || runs[0].State != "failed" {
				raw, _ := json.Marshal(runs)
				t.Fatal(string(raw), hint)
			}
			if scenario == "blocked_timeout" && time.Since(at) > 3*time.Second {
				t.Fatal("tool exceeded timeout", time.Since(at))
			}
			if scenario == "unconfigured_source" {
				if !strings.Contains(runs[0].Error, "事件源未配置") {
					t.Fatal(runs[0])
				}
				var count int
				if err := s.db.QueryRow("SELECT count(*) FROM event_subscriptions").Scan(&count); err != nil || count != 0 {
					t.Fatal(count, err)
				}
			}
		})
	}
}

func TestRound1IncompleteCalendarSnapshot(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	p := DefaultToolSettings()
	if err := s.RegisterDevice(ctx, Device{ID: "round1-calendar", Name: "TEST-MAP", Platform: "linux", Calendars: []DeviceCalendar{{ID: "local", Name: "TEST-MAP", Writable: true}}}); err != nil {
		t.Fatal(err)
	}
	at := time.Now().UTC().Truncate(time.Second)
	v := CalendarSnapshot{CalendarID: "local", From: stamp(at), To: stamp(at.Add(48 * time.Hour)), CapturedAt: time.Now().Format(time.RFC3339Nano), Complete: true}
	for i := range 3 {
		v.Events = append(v.Events, CalendarSnapshotEvent{ExternalID: fmt.Sprint("os-", i), Title: fmt.Sprint("TEST-MAP-", i), StartsAt: stamp(at.Add(time.Duration(i+1) * time.Hour)), EndsAt: stamp(at.Add(time.Duration(i+2) * time.Hour)), Timezone: "Asia/Shanghai"})
	}
	if err := s.ImportCalendarSnapshot(ctx, "round1-calendar", v, p); err != nil {
		t.Fatal(err)
	}
	v.Events = v.Events[:2]
	v.Complete = false
	v.CapturedAt = time.Now().Format(time.RFC3339Nano)
	if err := s.ImportCalendarSnapshot(ctx, "round1-calendar", v, p); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := s.db.QueryRow("SELECT count(*) FROM calendar_events WHERE status='active'").Scan(&count); err != nil || count != 3 {
		t.Fatal("CAL-09 incomplete snapshot deleted event", count, err)
	}
	v.Complete = true
	v.CapturedAt = time.Now().Format(time.RFC3339Nano)
	if err := s.ImportCalendarSnapshot(ctx, "round1-calendar", v, p); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRow("SELECT count(*) FROM calendar_events WHERE status='active'").Scan(&count); err != nil || count != 2 {
		t.Fatal("CAL-09 complete snapshot did not cancel missing event", count, err)
	}
}

func TestRound1ReminderBeforeDueAndMemoryIndependence(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	p := DefaultToolSettings()
	m, err := s.AddMemory(ctx, "TEST-MAP独立偏好", "preference", "", "active")
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.PutReminder(ctx, "", futureReminder("TEST-MAP独立提醒", "round1-independent"), p)
	if err != nil {
		t.Fatal(err)
	}
	due, _ := time.Parse(time.RFC3339, *r.NextRunAt)
	if _, err = s.ScheduleDue(ctx, due.Add(-time.Second), p); err != nil {
		t.Fatal(err)
	}
	notices, _ := s.Notifications(ctx)
	if len(notices) != 0 {
		t.Fatal("REM-01 fired before due")
	}
	if _, err = s.ChangeMemory(ctx, m.ID, nil); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err = s.ScheduleDue(ctx, due.Add(time.Second), p); err != nil {
			t.Fatal(err)
		}
	}
	notices, _ = s.Notifications(ctx)
	if len(notices) != 1 {
		t.Fatal("REM-01 REM-04 expected one notice despite forgetting", len(notices))
	}
}

func TestRound1QuietHoursBoundaries(t *testing.T) {
	p := DefaultToolSettings()
	p.Timezone = "Asia/Shanghai"
	p.Notifications.QuietStart, p.Notifications.QuietEnd = "22:00", "08:00"
	for _, c := range []struct{ at, end string }{
		{"2026-12-02T21:59:00+08:00", ""},
		{"2026-12-02T22:00:00+08:00", "2026-12-03T08:00:00+08:00"},
		{"2026-12-03T07:59:00+08:00", "2026-12-03T08:00:00+08:00"},
		{"2026-12-03T08:00:00+08:00", ""},
	} {
		at, _ := time.Parse(time.RFC3339, c.at)
		got := quietUntil(at, p)
		if c.end == "" {
			if !got.IsZero() {
				t.Fatal(c.at, got)
			}
		} else if got.Format(time.RFC3339) != c.end {
			t.Fatal(c.at, got, c.end)
		}
	}
}
