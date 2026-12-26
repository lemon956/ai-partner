package companion

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func storeWatch(t *testing.T, s *Store, ctx context.Context, user, assistant Message, runs ...ToolRun) {
	t.Helper()
	w := watchForTools(ctx, runs)
	if w == nil {
		t.Fatal("no watch")
	}
	w.OperationStatus = OperationStatus{w.Items[0].Label, "listening", w.Items[0].Kind}
	if _, err := s.finishMemoryTurn(ctx, assistant.ID, "", "completed", user.ID, MemoryPolicy{}, w); err != nil {
		t.Fatal(err)
	}
}

// 故意让系统日历确认晚于操作时限，确保过期回执无法把原来的失败结果改成成功。
func TestCalendarOperationRejectsLateConfirmation(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	c, _ := s.CreateConversation(ctx)
	for _, scenario := range []string{"failed", "timeout", "superseded"} {
		t.Run(scenario, func(t *testing.T) {
			u, a, e := s.BeginTurn(ctx, c.ID, "提醒", false)
			if e != nil {
				t.Fatal(e)
			}
			input := systemCalendarInput(t, s)
			event, e := s.PutCalendarEvent(ctx, "", input, DefaultToolSettings())
			if e != nil {
				t.Fatal(e)
			}
			storeWatch(t, s, ctx, u, a, ToolRun{Name: "calendar.create", State: "succeeded", Result: mustJSON(event)})
			want := "失败"
			switch scenario {
			case "timeout":
				_, e = s.db.ExecContext(ctx, `UPDATE device_commands SET created_at=now()-interval '3 minutes' WHERE event_id=$1`, event.ID)
				want = "超时"
			case "superseded":
				e = s.CancelCalendarEvent(ctx, event.ID, event.Version)
				want = "替代"
			case "failed":
				cmd, err := s.ClaimDeviceCommand(ctx, "system-fixture")
				if err != nil || cmd == nil {
					t.Fatal(err)
				}
				e = s.AckDeviceCommand(ctx, cmd.DeviceID, cmd.ID, DeviceAck{LeaseToken: cmd.LeaseToken, Error: "private detail"})
			}
			if e != nil {
				t.Fatal(e)
			}
			if e = s.settleOperations(ctx); e != nil {
				t.Fatal(e)
			}
			out, e := s.checkOperation(ctx, a.ID, c.ID, &operationCheck{})
			if e != nil || out.Operation != nil || !strings.Contains(out.Content, want) || strings.Contains(out.Content, "private detail") {
				t.Fatal(e, out)
			}
			if scenario == "timeout" {
				if cmd, e := s.ClaimDeviceCommand(ctx, "system-fixture"); e != nil || cmd != nil {
					t.Fatal(cmd, e)
				}
			}
		})
	}
}

// 核对定位、系统页面和授权等不同结果的表达，还要保证其他会话不能读取这条操作的状态。
func TestOperationWatchNativeActionsAndIsolation(t *testing.T) {
	s := testStore(t)
	server := NewServer(s, fixtureProvider(), Config{})
	host := httptest.NewServer(server)
	defer host.Close()
	ctx := withClientContext(context.Background(), nativeFixture())
	c, _ := s.CreateConversation(ctx)
	other, _ := s.CreateConversation(ctx)
	client := testClient{t: t, url: host.URL}
	for _, v := range []struct{ name, args, state, want string }{
		{"device.open_settings", `{"section":"wifi"}`, "opened", "未修改"},
		{"device.open_dialer", `{"phone":"1234567"}`, "opened", "尚未拨出"},
		{"device.open_map", `{"query":"街道"}`, "opened", "已打开地图"},
		{"device.create_alarm", `{"hour":7,"minute":30}`, "opened", "没有返回"},
		{"device.start_timer", `{"seconds":60}`, "scheduled", "已接收"},
		{"device.get_location", `{}`, "failed", "失败"},
		{"device.pick_contact", `{"purpose":"chat"}`, "selected", "本机"},
		{"device.get_location", `{}`, "cancelled", "取消"},
		{"device.start_timer", `{"seconds":60}`, "expired", "已过期"},
	} {
		t.Run(v.name+"-"+v.state, func(t *testing.T) {
			u, a, e := s.BeginTurn(ctx, c.ID, "操作", false)
			if e != nil {
				t.Fatal(e)
			}
			run, e := server.ExecuteTool(ctx, v.name, json.RawMessage(v.args), identifier(), c.ID, u.ID, DefaultToolSettings())
			if e != nil || run.State != "succeeded" {
				t.Fatal(run, e)
			}
			storeWatch(t, s, ctx, u, a, run)
			body := operationCheck{IDs: []string{a.ID}}
			if result := client.request("POST", "/api/conversations/"+other.ID+"/operations", body, 200); strings.Contains(string(result), a.ID) {
				t.Fatal(string(result))
			}
			if out, e := s.checkOperation(ctx, a.ID, c.ID, &body); e != nil || out.Operation == nil || out.Operation.Phase != "approval" {
				t.Fatal(out, e)
			}
			if v.state == "expired" {
				_, e = s.db.ExecContext(ctx, "UPDATE client_actions SET expires_at=now()-interval '5 minutes' WHERE id=$1", run.ID)
			} else {
				_, e = s.db.ExecContext(ctx, "UPDATE client_actions SET status=$2 WHERE id=$1", run.ID, v.state)
			}
			if e != nil {
				t.Fatal(e)
			}
			if e = s.settleOperations(ctx); e != nil {
				t.Fatal(e)
			}
			for range 2 {
				out, e := s.checkOperation(ctx, a.ID, c.ID, &body)
				if e != nil || out.Operation != nil || !strings.Contains(out.Content, v.want) {
					t.Fatal(out, e)
				}
			}
		})
	}
}

// 模拟外部工具比聊天短等待窗口更慢，持续查看结果期间外部执行次数仍应为一次。
func TestSlowExternalToolWatchRunsOnlyOnce(t *testing.T) {
	s := testStore(t)
	var calls atomic.Int32
	gate := make(chan struct{})
	remote := mcp.NewServer(&mcp.Implementation{Name: "fixture", Version: "1"}, nil)
	mcp.AddTool(remote, &mcp.Tool{Name: "store_item"}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		calls.Add(1)
		select {
		case <-gate:
		case <-ctx.Done():
			return nil, nil, ctx.Err()
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "stored"}}}, nil, nil
	})
	host := httptest.NewServer(mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return remote }, nil))
	defer host.Close()
	server := NewServer(s, fixtureProvider(), Config{})
	settings := DefaultToolSettings()
	settings.TimeoutSeconds = 12
	settings.MCP = []MCPConnection{{ID: "fixture", Enabled: true, URL: host.URL, AllowedTools: []string{"store_item"}}}
	ctx := context.Background()
	c, _ := s.CreateConversation(ctx)
	u, a, _ := s.BeginTurn(ctx, c.ID, "使用工具", false)
	call := PlannedCall{Name: "mcp.fixture.store_item", Arguments: json.RawMessage(`{}`), UserRequested: true}
	run, e := server.chatExternalTool(ctx, call, identifier(), c.ID, u.ID, settings)
	close(gate)
	if e != nil || run.State != "running" {
		t.Fatal(run, e)
	}
	storeWatch(t, s, ctx, u, a, run)
	server.turns.Wait()
	if e = s.settleOperations(ctx); e != nil {
		t.Fatal(e)
	}
	out, e := s.checkOperation(ctx, a.ID, c.ID, &operationCheck{})
	if e != nil || out.Operation != nil || !strings.Contains(out.Content, "stored") || calls.Load() != 1 {
		t.Fatal(out, calls.Load(), e)
	}
	if !mcpNonfinal([]byte(`{"structuredContent":{"status":"queued"}}`)) || !mcpNonfinal([]byte(`{"structuredContent":{"state":"failed"}}`)) {
		t.Error("transport success must not confirm a queued or failed operation")
	}
}

// 保存一轮包含多个待确认项目的回复后模拟重启，恢复时必须保留每项真实结果。
func TestPendingReplySurvivesRestartAndKeepsEachOutcome(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	c, e := s.CreateConversation(ctx)
	if e != nil {
		t.Fatal(e)
	}
	_, reply, e := s.BeginTurn(ctx, c.ID, "调整安排", false)
	if e != nil {
		t.Fatal(e)
	}
	event, e := s.PutCalendarEvent(ctx, "", systemCalendarInput(t, s), DefaultToolSettings())
	if e != nil {
		t.Fatal(e)
	}
	watch := watchForTools(ctx, []ToolRun{
		{Name: "life_event.update", State: "succeeded"},
		{Name: "calendar.create", State: "succeeded", Result: mustJSON(event)},
	})
	if e = s.registerOperation(ctx, reply.ID, watch); e != nil {
		t.Fatal(e)
	}
	cmd, e := s.ClaimDeviceCommand(ctx, "system-fixture")
	if e != nil || cmd == nil {
		t.Fatal(e)
	}
	if e = s.AckDeviceCommand(ctx, cmd.DeviceID, cmd.ID, DeviceAck{LeaseToken: cmd.LeaseToken, Success: true, ExternalID: "test-calendar"}); e != nil {
		t.Fatal(e)
	}
	if e = s.settleOperations(ctx); e != nil {
		t.Fatal(e)
	}
	during, e := s.Messages(ctx, c.ID)
	if e != nil || len(during) != 2 || during[1].Status != "streaming" {
		t.Fatal(e, during)
	}
	// Startup recovery must retain the watch and resolve it without the SSE client.
	if e = s.migrate(ctx); e != nil {
		t.Fatal(e)
	}
	if e = s.settleOperations(ctx); e != nil {
		t.Fatal(e)
	}
	after, e := s.Messages(ctx, c.ID)
	if e != nil || len(after) != 2 || after[1].Operation != nil || after[1].Status != "completed" || !strings.Contains(after[1].Content, "已添加日程") || !strings.Contains(after[1].Content, "已更新事件") {
		t.Fatal(e, after)
	}
}
