package companion

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func permissionFixture() *ClientContext {
	return &ClientContext{Platform: "android", DeviceID: "fixture-device", Permissions: map[string]ClientPermission{"calendar": {State: "denied", Kind: "runtime"}, "photos": {State: "granted", Kind: "selection"}}}
}
func TestClientPermissionsAreBoundedAndCannotRequestUnknownCapabilities(t *testing.T) {
	c := permissionFixture()
	if err := c.validate(); err != nil {
		t.Fatal(err)
	}
	args := mustJSON(map[string]string{"permission": "calendar", "reason": "把日程写入本机日历"})
	if _, e := requestClientPermission(context.Background(), args); httpStatus(e) != 409 {
		t.Fatal(e)
	}
	ctx := withClientContext(context.Background(), c)
	raw, e := requestClientPermission(ctx, args)
	if e != nil {
		t.Fatal(e)
	}
	result := raw.(map[string]any)
	if result["granted"] != false || result["status"] != "permission_required" || result["device_id"] != "fixture-device" {
		t.Fatal(result)
	}
	if _, e = requestClientPermission(ctx, mustJSON(map[string]string{"permission": "contacts", "reason": "读取联系人"})); httpStatus(e) != 422 {
		t.Fatal(e)
	}
	c.Permissions["calendar"] = ClientPermission{State: "granted", Kind: "runtime"}
	raw, e = requestClientPermission(ctx, args)
	if e != nil || raw.(map[string]any)["status"] != "already_granted" {
		t.Fatal(raw, e)
	}
	c.Permissions["contacts_all"] = ClientPermission{State: "granted", Kind: "runtime"}
	if c.validate() == nil {
		t.Fatal("unknown device data accepted")
	}
}
func TestChatCanOfferPermissionWithoutEnablingOtherToolsOrExecutingWrites(t *testing.T) {
	for _, platform := range []string{"android", "harmonyos"} {
		t.Run(platform, func(t *testing.T) { testPermissionOffer(t, platform) })
	}
}

func testPermissionOffer(t *testing.T, platform string) {
	store := testStore(t)
	ctx := context.Background()
	settings := DefaultSettings()
	settings.Memory.Enabled = false
	settings.Tools.Enabled = false
	settings.Profiles[0].BaseURL = "https://fixture.invalid"
	settings.Profiles[0].Model = "fixture"
	if e := store.SaveSettings(ctx, settings); e != nil {
		t.Fatal(e)
	}
	planning, final := 0, 0
	provider := providerFunc(func(_ context.Context, p Profile, m []ModelMessage, emit func(string) error) error {
		if strings.HasPrefix(m[0].Content, toolPlannerPrompt) {
			planning++
			var input struct {
				Tools  []ToolDefinition `json:"tools"`
				Client *ClientContext   `json:"client_device"`
			}
			if e := json.Unmarshal([]byte(m[1].Content), &input); e != nil || input.Client == nil || len(input.Tools) != 2 || input.Tools[0].Name != "device.request_permission" || input.Tools[1].Name != "report_missing_media" {
				t.Fatal(input, e)
			}
			// A mixed proposal must not execute the extra write or duplicate permission requests.
			return emit(`{"calls":[{"name":"device.request_permission","arguments":{"permission":"calendar","reason":"允许日历访问后安排本机日程"}},{"name":"calendar.create","user_requested":true,"arguments":{}}]}`)
		}
		if p.purpose == "reply_planning" {
			return emit(`{"calls":[]}`)
		}
		if p.purpose == "capability_audit" {
			return emit(`{"capabilities":[]}`)
		}
		final++
		if !strings.Contains(string(mustJSON(m)), "fixture-device") {
			t.Error("device context absent from reply")
		}
		return emit("系统询问日历权限时，请选择是否允许。")
	})
	app := NewServer(store, provider, Config{})
	host := httptest.NewServer(app)
	defer host.Close()
	client := testClient{t: t, url: host.URL}
	c := decoded[Conversation](t, client.request("POST", "/api/conversations", nil, 201))
	device := permissionFixture()
	device.Platform = platform
	raw := client.request("POST", "/api/conversations/"+c.ID+"/messages", map[string]any{"content": "今晚八点在手机日历安排休息", "client_context": device}, 200)
	if planning != 1 || final != 0 || !strings.Contains(string(raw), "permission_required") || !strings.Contains(string(raw), "event: operation") {
		t.Fatal(planning, final, string(raw))
	}
	runs, e := store.ToolRuns(ctx, c.ID)
	if e != nil || len(runs) != 1 || runs[0].Name != "device.request_permission" || runs[0].State != "succeeded" {
		t.Fatal(runs, e)
	}
	var binding struct {
		Device string `json:"device_id"`
		Chat   string `json:"conversation_id"`
		Source string `json:"source_message_id"`
	}
	if err := json.Unmarshal(runs[0].Result, &binding); err != nil || binding.Device != device.DeviceID || binding.Chat != c.ID || binding.Source == "" {
		t.Fatal("native dialog requires a device-bound live turn", binding, err)
	}
	msgs, e := store.Messages(ctx, c.ID)
	if e != nil || len(msgs) != 2 || msgs[1].Operation == nil || msgs[1].Operation.Phase != "approval" {
		t.Fatal(msgs, e)
	}
	device.Permissions["calendar"] = ClientPermission{State: "granted", Kind: "runtime"}
	probe := func() string {
		return string(client.request("POST", "/api/conversations/"+c.ID+"/operations", map[string]any{"ids": []string{msgs[1].ID}, "client_context": device}, 200))
	}
	device.DeviceID = "another-device"
	if result := probe(); !strings.Contains(result, "approval") {
		t.Fatal(result)
	}
	device.DeviceID = binding.Device
	if result := probe(); !strings.Contains(result, "已获得系统日历授权") || strings.Contains(result, "owner") {
		t.Fatal(result)
	}
	var count int
	_ = store.db.QueryRowContext(ctx, "SELECT count(*) FROM calendar_events").Scan(&count)
	if count != 0 {
		t.Fatal("calendar write ran before permission", count)
	}
}

func TestNativeClientPlatforms(t *testing.T) {
	for _, platform := range []string{"android", "harmonyos", "web", ""} {
		v := ClientContext{Platform: platform, DeviceID: "phone_123", Permissions: map[string]ClientPermission{"calendar": {State: "granted", Kind: "runtime"}}}
		if (v.validate() == nil) != (platform == "android" || platform == "harmonyos") {
			t.Errorf("unexpected client platform validation: %q", platform)
		}
		v.Permissions["calendar"] = ClientPermission{State: "maybe", Kind: "runtime"}
		if v.validate() == nil {
			t.Errorf("invalid permission accepted for %q", platform)
		}
	}
}
