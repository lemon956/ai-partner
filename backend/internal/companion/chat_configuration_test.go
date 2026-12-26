package companion

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAssistantMediaHistoryUsesInputReferencesWithoutChangingAttribution(t *testing.T) {
	source := []ModelMessage{{Role: "system", Content: "system"}, {Role: "assistant", Content: "给你画好了", Images: []ImageInput{{ContentType: "image/png", Data: testPixel}}}, {Role: "user", Content: "明天提醒我睡觉"}}
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []struct {
				Role    string          `json:"role"`
				Content json.RawMessage `json:"content"`
			} `json:"messages"`
		}
		if e := json.NewDecoder(r.Body).Decode(&body); e != nil {
			t.Fatal(e)
		}
		if len(body.Messages) != 4 {
			t.Errorf("media was lost or merged: %d", len(body.Messages))
		}
		for _, m := range body.Messages {
			if m.Role == "assistant" && strings.Contains(string(m.Content), "image_url") {
				t.Error("provider rejects assistant image content")
				http.Error(w, "unsupported", 400)
				return
			}
		}
		if body.Messages[1].Role != "assistant" || !strings.Contains(string(body.Messages[2].Content), "不是用户上传") {
			t.Error("reference origin lost")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"收到\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n"))
	}))
	defer remote.Close()
	provider := NewCompatibleProvider()
	if e := provider.Stream(context.Background(), Profile{BaseURL: remote.URL, Model: "fixture"}, source, func(string) error { return nil }); e != nil {
		t.Fatal(e)
	}
	if source[1].Role != "assistant" || len(source[1].Images) != 1 {
		t.Fatal("original history mutated")
	}
}

// 未配置视频模型时应定位到缺失能力，避免把可修复的设置问题笼统归为远端请求失败。
func TestMissingVideoRequestUsesSemanticConfigurationDiagnosis(t *testing.T) {
	for _, tc := range []struct {
		name, plan string
		missing    bool
	}{{"contextual-request", `{"calls":[{"name":"generate_video","user_requested":true,"arguments":{"prompt":"把先前的晚霞做成一段动态短片"}}]}`, true}, {"discussion", `{"calls":[]}`, false}} {
		t.Run(tc.name, func(t *testing.T) {
			store := testStore(t)
			settings := DefaultSettings()
			settings.Profiles[0].BaseURL = "http://fixture.invalid"
			settings.Profiles[0].Model = "fixture"
			settings.Tools.Enabled = true
			if e := store.SaveSettings(context.Background(), settings); e != nil {
				t.Fatal(e)
			}
			finalCalls, toolCalls := 0, 0
			provider := providerFunc(func(ctx context.Context, p Profile, m []ModelMessage, emit func(string) error) error {
				if m[0].Content == toolPlannerPrompt {
					toolCalls++
					return emit(tc.plan)
				}
				if strings.Contains(m[0].Content, "仅做语义分类") {
					return emit(`{"capabilities":[]}`)
				}
				finalCalls++
				return emit("视频编码把画面压缩成数据。")
			})
			host := httptest.NewServer(NewServer(store, provider, Config{}))
			defer host.Close()
			client := testClient{t: t, url: host.URL}
			c := decoded[Conversation](t, client.request("POST", "/api/conversations", nil, 201))
			body := string(client.request("POST", "/api/conversations/"+c.ID+"/messages", map[string]string{"content": "关于刚才的内容"}, 200))
			if tc.missing {
				if !strings.Contains(body, "capability_diagnosis") || !strings.Contains(body, "video") || !strings.Contains(body, "尚未配置") || finalCalls != 0 || toolCalls != 1 {
					t.Fatal(body, finalCalls, toolCalls)
				}
			} else if finalCalls != 1 {
				t.Fatal("ordinary video discussion blocked", body, finalCalls)
			}
		})
	}
}

func TestCalendarReceiptReplacesPendingReplyWithoutDuplicateExecution(t *testing.T) {
	store := testStore(t)
	target := systemCalendarTarget(t, store)
	settings := DefaultSettings()
	settings.Profiles[0].BaseURL = "http://fixture.invalid"
	settings.Profiles[0].Model = "fixture"
	settings.Tools.Enabled = true
	if e := store.SaveSettings(context.Background(), settings); e != nil {
		t.Fatal(e)
	}
	provider := providerFunc(func(ctx context.Context, p Profile, m []ModelMessage, emit func(string) error) error {
		if p.purpose == "reply_planning" {
			return emit(`{"calls":[]}`)
		}
		if m[0].Content == toolPlannerPrompt {
			return emit(string(mustJSON(ToolPlan{Calls: []PlannedCall{{Name: "calendar.create", UserRequested: true, Arguments: mustJSON(CalendarInput{Title: "睡觉", StartsAt: stamp(store.clockNow().Add(5 * time.Minute)), EndsAt: stamp(store.clockNow().Add(6 * time.Minute)), Timezone: "Asia/Shanghai", Target: target})}}})))
		}
		return ProviderError("模型接口返回 HTTP 400：合成失败")
	})
	host := httptest.NewServer(NewServer(store, provider, Config{}))
	defer host.Close()
	client := testClient{t: t, url: host.URL}.withAdmin(store)
	c := decoded[Conversation](t, client.request("POST", "/api/conversations", nil, 201))
	body := string(client.request("POST", "/api/conversations/"+c.ID+"/messages", map[string]string{"content": "五分钟后提醒我睡觉"}, 200))
	if !strings.Contains(body, "event: operation") || strings.Contains(body, "event: delta") || strings.Contains(body, "event: error") {
		t.Fatal(body)
	}
	reminders, e := store.CalendarEvents(context.Background(), store.clockNow(), store.clockNow().Add(time.Hour))
	if e != nil || len(reminders) != 1 {
		t.Fatal(reminders, e)
	}
	messages, e := store.Messages(context.Background(), c.ID)
	if e != nil || len(messages) != 2 || messages[1].Operation == nil || messages[1].Content != "" {
		t.Fatal(messages, e)
	}
	ctx := context.Background()
	pending := store.recentToolFacts(ctx, c.ID, messages[1].Sequence+1)
	if len(pending) == 0 || pending[0].State != "pending" {
		t.Fatal("queue admission is not completion", pending)
	}
	cmd, e := store.ClaimDeviceCommand(ctx, "system-fixture")
	if e != nil || cmd == nil {
		t.Fatal(cmd, e)
	}
	if e = store.AckDeviceCommand(ctx, cmd.DeviceID, cmd.ID, DeviceAck{LeaseToken: cmd.LeaseToken, Success: true, ExternalID: "device-1"}); e != nil {
		t.Fatal(e)
	}
	for range 2 {
		if e = store.settleOperations(ctx); e != nil {
			t.Fatal(e)
		}
	}
	history, e := store.Messages(ctx, c.ID)
	if e != nil || len(history) != 2 || history[1].ID != messages[1].ID || history[1].Operation != nil || history[1].Content != "系统日历已添加日程「睡觉」。" {
		t.Fatal(history, e)
	}
	facts := store.recentToolFacts(ctx, c.ID, history[1].Sequence+1)
	if len(facts) == 0 || facts[0].State != "succeeded" {
		t.Fatal("missing calendar receipt in follow-up", facts)
	}
	if next, e := store.ClaimDeviceCommand(ctx, cmd.DeviceID); e != nil || next != nil {
		t.Fatal(next, e)
	}
	body = string(client.request("POST", "/api/conversations/"+c.ID+"/operations", operationCheck{IDs: []string{messages[1].ID}}, 200))
	if !strings.Contains(body, history[1].Content) || strings.Contains(body, "external_id") {
		t.Fatal(body)
	}
}

func TestModelDiagnosticsExplain400WithoutEchoingSecrets(t *testing.T) {
	response := &http.Response{StatusCode: 400, Body: io.NopCloser(strings.NewReader(`{"error":{"code":"InvalidParameter","message":"Images in assistant messages are not supported. sk-private https://private/?token=private"}}`))}
	got := modelResponseError(response).Error()
	if !strings.Contains(got, "HTTP 400") || !strings.Contains(got, "图片") || strings.Contains(got, "sk-private") || strings.Contains(got, "https://") {
		t.Fatal(got)
	}
}

func TestBatchVideoPurposeExecutorsUseSamplesAndPersistentJobs(t *testing.T) {
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "chat/completions") {
			var payload map[string]any
			if e := json.NewDecoder(r.Body).Decode(&payload); e != nil {
				t.Error(e)
			}
			if !strings.Contains(string(mustJSON(payload)), "video_url") {
				t.Error("original video not sent")
			}
			writeJSON(w, 200, map[string]any{"choices": []any{map[string]any{"message": map[string]string{"role": "assistant", "content": "视频样例已读取。"}, "finish_reason": "stop"}}})
			return
		}
		writeJSON(w, 200, map[string]any{"id": "diagnostic-video", "status": "succeeded", "content": map[string]string{"video_url": "data:video/mp4;base64," + base64.StdEncoding.EncodeToString(fixtureMP4())}})
	}))
	defer remote.Close()
	app, client := testServer(t, NewCompatibleProvider(), "test-owner")
	settings := mediaSettings(remote.URL)
	if e := app.Store.SaveSettings(context.Background(), settings); e != nil {
		t.Fatal(e)
	}
	client.request("POST", "/api/admin/purposes/video_understanding/verify", map[string]any{}, 422)
	sample := VideoInput{Name: "sample.mp4", ContentType: "video/mp4", Data: base64.StdEncoding.EncodeToString(fixtureMP4())}
	result := decoded[purposeCheckResult](t, client.request("POST", "/api/admin/purposes/video_understanding/verify", map[string]any{"videos": []VideoInput{sample}}, 200))
	if !result.OK || !strings.Contains(result.Text, "已读取") {
		t.Fatal(result)
	}
	result = decoded[purposeCheckResult](t, client.request("POST", "/api/admin/purposes/video/verify", map[string]any{}, 200))
	if !result.OK || !strings.Contains(result.Text, "已完成") {
		t.Fatal(result)
	}
	var n int
	if e := app.Store.db.QueryRow("SELECT count(*) FROM messages").Scan(&n); e != nil || n != 0 {
		t.Fatal("diagnostics wrote chat messages", n, e)
	}
}
