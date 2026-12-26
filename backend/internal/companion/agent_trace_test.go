package companion

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type traceTestDetail struct {
	Trace traceSummary `json:"trace"`
	Spans []spanDetail `json:"spans"`
}

// 对整棵链路检查父子关系，避免只统计节点数量而漏掉孤立或错误关联的阶段。
func verifyTraceTree(t *testing.T, d traceTestDetail) map[string]int {
	t.Helper()
	kinds := map[string]int{}
	ids := map[string]string{d.Trace.Root: "root"}
	for _, v := range d.Spans {
		if len(v.ID) != 16 || ids[v.ID] != "" || v.State == "running" || v.Duration < 0 {
			t.Fatalf("bad span %+v", v)
		}
		ids[v.ID] = v.Parent
		kinds[v.Kind]++
	}
	for _, v := range d.Spans {
		for parent, n := v.Parent, 0; parent != d.Trace.Root; n++ {
			if n > len(d.Spans) || ids[parent] == "" {
				t.Fatalf("invalid parent on %+v", v)
			}
			parent = ids[parent]
		}
	}
	if d.Trace.Spans != len(d.Spans) || d.Trace.Running != 0 {
		t.Fatal(d.Trace)
	}
	return kinds
}

// 结合异步任务、访问权限和敏感信息检查，验证后台继续工作时链路仍可定位且不会暴露原始内容。
func TestAgentTraceChatAsyncPrivacyAndAuthorization(t *testing.T) {
	app, c := testServer(t, fixtureProvider(), "fake-owner")
	ctx := context.Background()
	chat := decoded[Conversation](t, c.request("POST", "/api/conversations", nil, 201))
	events := parseEvents(t, c.request("POST", "/api/conversations/"+chat.ID+"/messages", map[string]string{"content": "请记住，我不喝咖啡"}, 200))
	start := decoded[struct {
		ID string `json:"trace_id"`
	}](t, events[0].Data)
	if len(start.ID) != 32 {
		t.Fatal(start)
	}
	worker := MemoryWorker{Store: app.Store, Provider: fixtureProvider()}
	for range 2 {
		if worked, err := worker.RunOnce(ctx); !worked || err != nil {
			t.Fatal(worked, err)
		}
	}
	path := "/api/admin/traces/" + start.ID
	anon := c
	anon.token = ""
	anon.request("GET", path, nil, 401)
	anon.request("GET", "/api/admin/traces", nil, 401)
	raw := c.request("GET", path, nil, 200)
	if strings.Contains(string(raw), "咖啡") || strings.Contains(string(raw), "慢慢聊") || strings.Contains(string(raw), "fake-owner") {
		t.Fatal("chat payload exposed")
	}
	d := decoded[traceTestDetail](t, raw)
	kinds := verifyTraceTree(t, d)
	if d.Trace.State != "ok" || kinds["memory_job"] != 2 {
		t.Fatal(d.Trace, kinds)
	}
	for _, k := range []string{"receive", "save", "context", "reply", "lexical", "recall", "intent", "extract", "memory_write"} {
		if kinds[k] == 0 {
			t.Fatal(k, kinds)
		}
	}
	c.request("GET", "/api/admin/traces?offset=-1", nil, 422)
	c.request("GET", "/api/admin/traces?id=not-an-id", nil, 422)
	c.request("GET", "/api/admin/traces?status=xxx", nil, 422)
	list := decoded[struct {
		Items []traceSummary `json:"items"`
	}](t, c.request("GET", "/api/admin/traces?id="+start.ID[:10], nil, 200))
	if len(list.Items) != 1 || list.Items[0].ID != start.ID {
		t.Fatal(list)
	}
	if err := app.Store.DeleteConversation(ctx, chat.ID); err != nil {
		t.Fatal(err)
	}
	c.request("GET", path, nil, 404)
}
func TestAgentTraceRouteRetryUsageAndExpiry(t *testing.T) {
	app, c := testServer(t, fixtureProvider(), "")
	cat := catalogFromSettings(invocationSettings("http://fixture.invalid"))
	r := sampleRouter()
	r.Publish = true
	cat.Routers = []ModelRouter{r}
	cat.Bindings["chat"] = sampleBinding()
	if err := cat.validate(); err != nil {
		t.Fatal(err)
	}
	v := cat.apply(DefaultSettings()).Profile("chat")
	provider := NewCompatibleProvider()
	ctx, root := app.Store.beginAgentTrace(context.Background(), "chat", "")
	if root == nil {
		t.Fatal("root")
	}
	calls := 0
	_, err := routeCall(ctx, provider, v, routeInput{text: "你好"}, func(sub context.Context, p Profile, a *routeAttempt) (string, error) {
		calls++
		m := provider.meter(sub, p)
		tokens := int64(12)
		m.record.Total = &tokens
		if calls == 1 {
			a.status.Store(503)
			m.err = errors.New("PRIVATE upstream error")
		}
		m.finish()
		return p.Model, m.err
	})
	root.finish(err, nil)
	if err != nil || calls != 2 {
		t.Fatal(calls, err)
	}
	path := "/api/admin/traces/" + root.trace
	raw := c.request("GET", path, nil, 200)
	d := decoded[traceTestDetail](t, raw)
	kinds := verifyTraceTree(t, d)
	if strings.Contains(string(raw), "PRIVATE") || !strings.Contains(string(raw), "unavailable") || d.Trace.State != "ok" || d.Trace.Issues < 1 || d.Trace.Tokens == nil || *d.Trace.Tokens != 24 || kinds["attempt"] != 2 || kinds["model"] != 2 || kinds["decision"] != 1 {
		t.Fatal(string(raw))
	}
	if !strings.Contains(string(c.request("GET", "/api/admin/traces?status=issues", nil, 200)), root.trace) {
		t.Fatal("recovered failure hidden")
	}
	if _, err := app.Store.db.Exec("UPDATE agent_traces SET started_at=now()-interval '15 days'"); err != nil {
		t.Fatal(err)
	}
	if err := app.Store.expireAgentTraces(ctx); err != nil {
		t.Fatal(err)
	}
	c.request("GET", path, nil, 404)
	var count int
	if err := app.Store.db.QueryRow("SELECT count(*) FROM agent_spans").Scan(&count); err != nil || count != 0 {
		t.Fatal(err, count)
	}
}
func TestAgentTraceCancellationAndResumedTask(t *testing.T) {
	app, c := testServer(t, fixtureProvider(), "")
	ctx, root := app.Store.beginAgentTrace(context.Background(), "chat", "")
	if root == nil {
		t.Fatal("no trace")
	}
	job, step := beginAgentSpan(ctx, "tool")
	bindAgentTrace(job, "task:", "fixture")
	step.end("ok", nil)
	root.end("ok", nil)
	fresh := app.Store.resumeAgentTrace(context.Background(), "task:", "fixture")
	child, cancel := context.WithCancel(fresh)
	_, poll := beginAgentSpan(child, "model_task")
	cancel()
	poll.finish(child.Err(), nil)
	raw := c.request("GET", "/api/admin/traces/"+root.trace, nil, 200)
	d := decoded[traceTestDetail](t, raw)
	verifyTraceTree(t, d)
	if len(d.Spans) != 2 || d.Spans[1].Parent != step.id || d.Spans[1].State != "cancelled" {
		t.Fatal(d)
	}
}
func TestAgentTraceCalendarReceiptAfterRequest(t *testing.T) {
	app, c := testServer(t, fixtureProvider(), "")
	ctx := context.Background()
	err := app.Store.RegisterDevice(ctx, Device{ID: "calendar-test", Name: "合成手机", Platform: "android", Calendars: []DeviceCalendar{{ID: "main", Name: "测试", Writable: true}}})
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now().Add(time.Hour).UTC()
	event := CalendarInput{Title: "PRIVATE-CALENDAR", StartsAt: start.Format(time.RFC3339), EndsAt: start.Add(time.Hour).Format(time.RFC3339), Timezone: "Asia/Shanghai", Target: "device:calendar-test/main", IdempotencyKey: "trace-fixture"}
	c.request("POST", "/api/calendar/events", event, 200)
	list := decoded[struct {
		Items []traceSummary `json:"items"`
	}](t, c.request("GET", "/api/admin/traces", nil, 200))
	if len(list.Items) != 1 || list.Items[0].State != "ok" {
		t.Fatal(list)
	}
	cmd, err := app.Store.ClaimDeviceCommand(ctx, "calendar-test")
	if err != nil || cmd == nil {
		t.Fatal(cmd, err)
	}
	if err = app.Store.AckDeviceCommand(ctx, "calendar-test", cmd.ID, DeviceAck{LeaseToken: cmd.LeaseToken, Success: false, Error: "PRIVATE-ERROR"}); err != nil {
		t.Fatal(err)
	}
	raw := c.request("GET", "/api/admin/traces/"+list.Items[0].ID, nil, 200)
	d := decoded[traceTestDetail](t, raw)
	k := verifyTraceTree(t, d)
	if k["calendar_claim"] != 1 || k["calendar_receipt"] != 1 || d.Trace.State != "ok" || d.Trace.Issues != 1 || strings.Contains(string(raw), "PRIVATE") || strings.Contains(string(raw), cmd.LeaseToken) {
		t.Fatal(k, d.Trace)
	}
}
func TestAgentTraceRecovery(t *testing.T) {
	app, c := testServer(t, fixtureProvider(), "")
	ctx, root := app.Store.beginAgentTrace(context.Background(), "chat", "")
	if root == nil {
		t.Fatal("no trace")
	}
	_, _ = beginAgentSpan(ctx, "reply")
	if err := app.Store.migrate(ctx); err != nil {
		t.Fatal(err)
	}
	raw := c.request("GET", "/api/admin/traces/"+root.trace, nil, 200)
	d := decoded[traceTestDetail](t, raw)
	verifyTraceTree(t, d)
	if d.Trace.State != "cancelled" || d.Spans[0].State != "cancelled" || !strings.Contains(string(raw), "restart") {
		t.Fatal(d)
	}
}
