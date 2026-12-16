package companion

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func nativeFixture() *ClientContext {
	p := map[string]ClientPermission{}
	actions := map[string]bool{}
	for name, spec := range deviceActionSpecs {
		actions[name] = true
		p[spec.Permission] = ClientPermission{State: "granted", Kind: "selection"}
	}
	return &ClientContext{Platform: "android", DeviceID: "phone-native", Permissions: p, Actions: actions}
}
func TestNativeActionParametersRejectInjectionsAndInvalidRanges(t *testing.T) {
	cases := []struct {
		name, raw string
		ok        bool
	}{
		{"device.create_alarm", `{"hour":0,"minute":0,"weekdays":[2,3]}`, true},
		{"device.create_alarm", `{"hour":24,"minute":0}`, false},
		{"device.create_alarm", `{"hour":7,"minute":0,"weekdays":[2,2]}`, false},
		{"device.start_timer", `{"seconds":60}`, true}, {"device.start_timer", `{"seconds":-1}`, false},
		{"device.open_map", `{"query":"街道 & q=other"}`, true},
		{"device.open_dialer", `{"phone":"+86 138-0000-0000"}`, true}, {"device.open_dialer", `{"phone":"*#06#"}`, false}, {"device.open_dialer", `{"phone":"tel:10086;999"}`, false},
		{"device.pick_contact", `{"purpose":"dial"}`, true}, {"device.pick_contact", `{"purpose":"dump_all"}`, false},
		{"device.open_settings", `{"section":"privacy"}`, true}, {"device.open_settings", `{"section":"home","intent":"evil"}`, false}, {"device.open_settings", `{"section":"arbitrary.component"}`, false},
	}
	for _, c := range cases {
		t.Run(c.name+c.raw, func(t *testing.T) {
			_, e := validateDeviceAction(c.name, json.RawMessage(c.raw))
			if (e == nil) != c.ok {
				t.Fatalf("valid=%v err=%v", c.ok, e)
			}
		})
	}
	ctx := withClientContext(context.Background(), nativeFixture())
	if len(deviceToolDefinitions(ctx)) != 7 || len(deviceToolDefinitions(context.Background())) != 0 {
		t.Fatal("native tools must depend on the current client")
	}
	v := nativeFixture()
	v.Actions["device.launch_arbitrary"] = true
	if v.validate() == nil {
		t.Fatal("arbitrary action accepted")
	}
}
func actionHTTP(t *testing.T, host, owner, path string, value any, want int) []byte {
	t.Helper()
	req, _ := http.NewRequest("POST", host+path, bytes.NewReader(mustJSON(value)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+owner)
	response, e := http.DefaultClient.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	defer response.Body.Close()
	raw, _ := io.ReadAll(response.Body)
	if response.StatusCode != want {
		t.Fatalf("%s got %d expected %d: %s", path, response.StatusCode, want, raw)
	}
	return raw
}
func TestNativeActionsRoundTripOwnerScopeIdempotencyAndHonestReceipts(t *testing.T) {
	store := testStore(t)
	app := NewServer(store, fixtureProvider(), Config{AccessToken: "native-root-test"})
	host := httptest.NewServer(app)
	defer host.Close()
	var loginA, loginB struct {
		Token string `json:"token"`
	}
	if e := json.Unmarshal(actionHTTP(t, host.URL, "native-root-test", "/api/auth/session", map[string]string{"mode": "device"}, 200), &loginA); e != nil {
		t.Fatal(e)
	}
	if e := json.Unmarshal(actionHTTP(t, host.URL, "native-root-test", "/api/auth/session", map[string]string{"mode": "device"}, 200), &loginB); e != nil {
		t.Fatal(e)
	}
	ownerA, ownerB := loginA.Token, loginB.Token
	ctx := withActionPrincipal(withClientContext(context.Background(), nativeFixture()), digest([]byte(ownerA)))
	conversation, e := store.CreateConversation(ctx)
	if e != nil {
		t.Fatal(e)
	}
	user, _, e := store.BeginTurn(ctx, conversation.ID, "设置三分钟倒计时", false)
	if e != nil {
		t.Fatal(e)
	}
	run, e := app.ExecuteTool(ctx, "device.start_timer", json.RawMessage(`{"seconds":180}`), "native-idempotent", conversation.ID, user.ID, DefaultSettings().Tools)
	if e != nil || run.State != "succeeded" {
		t.Fatal(run, e)
	}
	var action ClientAction
	if e = json.Unmarshal(run.Result, &action); e != nil || action.Status != "pending" {
		t.Fatal(action, e)
	}
	again, e := app.ExecuteTool(ctx, "device.start_timer", json.RawMessage(`{"seconds":180}`), "native-idempotent", conversation.ID, user.ID, DefaultSettings().Tools)
	if e != nil || again.ID != run.ID {
		t.Fatal("duplicate preparation", again, e)
	}
	path := "/api/conversations/" + conversation.ID + "/device-actions/" + action.ID
	body := map[string]any{"client_context": nativeFixture()}
	actionHTTP(t, host.URL, ownerB, path+"/claim", body, 403)
	other := nativeFixture()
	other.DeviceID = "other-phone"
	actionHTTP(t, host.URL, ownerA, path+"/claim", map[string]any{"client_context": other}, 403)
	denied := nativeFixture()
	denied.Permissions["clock"] = ClientPermission{State: "disabled", Kind: "selection"}
	actionHTTP(t, host.URL, ownerA, path+"/claim", map[string]any{"client_context": denied}, 403)
	var claim struct {
		Action ClientAction `json:"action"`
		Token  string       `json:"claim_token"`
	}
	if e = json.Unmarshal(actionHTTP(t, host.URL, ownerA, path+"/claim", body, 200), &claim); e != nil || claim.Token == "" {
		t.Fatal(claim, e)
	}
	actionHTTP(t, host.URL, ownerA, path+"/claim", body, 409)
	receipt := map[string]any{"client_context": nativeFixture(), "claim_token": "wrong", "status": "opened"}
	actionHTTP(t, host.URL, ownerA, path+"/receipt", receipt, 403)
	receipt["claim_token"] = claim.Token
	receipt["status"] = "completed"
	actionHTTP(t, host.URL, ownerA, path+"/receipt", receipt, 422)
	receipt["status"] = "opened"
	actionHTTP(t, host.URL, ownerA, path+"/receipt", receipt, 200)
	actionHTTP(t, host.URL, ownerA, path+"/receipt", receipt, 200)
	runs, e := store.ToolRuns(ctx, conversation.ID)
	var savedAction ClientAction
	if len(runs) == 1 {
		_ = json.Unmarshal(runs[0].Result, &savedAction)
	}
	if e != nil || len(runs) != 1 || savedAction.Status != "opened" {
		t.Fatal(runs, e)
	}
	if strings.Contains(string(runs[0].Result), claim.Token) || strings.Contains(string(runs[0].Result), digest([]byte(ownerA))) {
		t.Fatal("private execution proof leaked into chat history")
	}
	// Reconstruct the server: the action state survives, and cannot launch again.
	restarted := httptest.NewServer(NewServer(store, fixtureProvider(), Config{AccessToken: "native-root-test"}))
	defer restarted.Close()
	actionHTTP(t, restarted.URL, ownerA, path+"/claim", body, 409)
}
func TestNativeActionsConcurrentClaimsExpirationAndCancellation(t *testing.T) {
	store := testStore(t)
	clock := &scenarioClock{at: time.Now().UTC()}
	store.Clock = clock
	app := NewServer(store, fixtureProvider(), Config{})
	ctx := withClientContext(context.Background(), nativeFixture())
	conversation, _ := store.CreateConversation(ctx)
	user, _, _ := store.BeginTurn(ctx, conversation.ID, "打开地图", false)
	run, e := app.ExecuteTool(ctx, "device.open_map", json.RawMessage(`{"query":"集合地点"}`), "native-race", conversation.ID, user.ID, DefaultSettings().Tools)
	if e != nil {
		t.Fatal(e)
	}
	host := httptest.NewServer(app)
	defer host.Close()
	path := "/api/conversations/" + conversation.ID + "/device-actions/" + run.ID
	// This test uses the no-auth loopback principal, whose credential hash is SHA256(empty).
	var wg sync.WaitGroup
	codes := make(chan int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, _ := http.NewRequest("POST", host.URL+path+"/claim", bytes.NewReader(mustJSON(map[string]any{"client_context": nativeFixture()})))
			r.Header.Set("Content-Type", "application/json")
			v, err := http.DefaultClient.Do(r)
			if err != nil {
				codes <- 0
				return
			}
			defer v.Body.Close()
			codes <- v.StatusCode
		}()
	}
	wg.Wait()
	close(codes)
	counts := map[int]int{}
	for code := range codes {
		counts[code]++
	}
	if counts[200] != 1 || counts[409] != 1 {
		t.Fatal(counts)
	}
	expired, e := app.ExecuteTool(ctx, "device.open_map", json.RawMessage(`{"query":"旧地点"}`), "native-expired", conversation.ID, user.ID, DefaultSettings().Tools)
	if e != nil {
		t.Fatal(e)
	}
	clock.at = clock.at.Add(3 * time.Minute)
	actionHTTP(t, host.URL, "", "/api/conversations/"+conversation.ID+"/device-actions/"+expired.ID+"/claim", map[string]any{"client_context": nativeFixture()}, 409)
	var status string
	if e = store.db.QueryRow(`SELECT status FROM client_actions WHERE id=$1`, expired.ID).Scan(&status); e != nil || status != "expired" {
		t.Fatal(status, e)
	}
	cancelled, e := app.ExecuteTool(ctx, "device.open_settings", json.RawMessage(`{"section":"home"}`), "native-cancel", conversation.ID, user.ID, DefaultSettings().Tools)
	if e != nil {
		t.Fatal(e)
	}
	cancelPath := "/api/conversations/" + conversation.ID + "/device-actions/" + cancelled.ID
	actionHTTP(t, host.URL, "", cancelPath+"/receipt", map[string]any{"client_context": nativeFixture(), "status": "cancelled"}, 200)
	actionHTTP(t, host.URL, "", cancelPath+"/claim", map[string]any{"client_context": nativeFixture()}, 409)
}
func TestNativeActionsAvailableWithoutExternalToolsAndStayBoundToUserMessage(t *testing.T) {
	store := testStore(t)
	settings := DefaultSettings()
	settings.Tools.Enabled = false
	settings.Memory.Enabled = false
	settings.Profiles[0].BaseURL = "https://fixture.invalid"
	settings.Profiles[0].Model = "fixture"
	if e := store.SaveSettings(context.Background(), settings); e != nil {
		t.Fatal(e)
	}
	provider := providerFunc(func(ctx context.Context, p Profile, m []ModelMessage, emit func(string) error) error {
		if strings.HasPrefix(m[0].Content, toolPlannerPrompt) {
			var input struct {
				Tools  []ToolDefinition `json:"tools"`
				Client *ClientContext   `json:"client_device"`
			}
			if e := json.Unmarshal([]byte(m[1].Content), &input); e != nil || input.Client == nil || len(input.Tools) != 9 || input.Tools[8].Name != "report_missing_media" {
				t.Fatalf("native tools absent: %d %v", len(input.Tools), e)
			}
			return emit(`{"calls":[{"name":"device.open_settings","user_requested":true,"arguments":{"section":"wifi"}}]}`)
		}
		if p.purpose == "reply_planning" {
			return emit(`{"calls":[]}`)
		}
		if p.purpose == "capability_audit" {
			return emit(`{"capabilities":[]}`)
		}
		return emit("点击手机操作卡片打开 Wi-Fi 设置；尚未修改开关。")
	})
	app := NewServer(store, provider, Config{})
	host := httptest.NewServer(app)
	defer host.Close()
	client := testClient{t: t, url: host.URL}
	conversation := decoded[Conversation](t, client.request("POST", "/api/conversations", nil, 201))
	raw := client.request("POST", "/api/conversations/"+conversation.ID+"/messages", map[string]any{"content": "帮我打开Wi-Fi设置", "client_context": nativeFixture()}, 200)
	if !strings.Contains(string(raw), `device.open_settings`) || !strings.Contains(string(raw), `pending`) {
		t.Fatal(string(raw))
	}
	var count int
	if e := store.db.QueryRow(`SELECT count(*) FROM client_actions WHERE conversation_id=$1`, conversation.ID).Scan(&count); e != nil || count != 1 {
		t.Fatal(count, e)
	}
}

func TestMapReceiptsDistinguishPreviewFromLocationAndNavigation(t *testing.T) {
	if !strings.Contains(actionDetail("device.open_map", "opened"), "导航状态未知") {
		t.Fatal("opening a map cannot prove a successful search or navigation")
	}
	if !strings.Contains(actionDetail("device.get_location", "pending"), "尚未获取") {
		t.Fatal("a request is not a fix")
	}
	if !strings.Contains(actionDetail("device.open_map", "pending"), "不需要本机定位") {
		t.Fatal("a named place should not require a device fix")
	}
}

func TestClockReceiptDistinguishesHarmonyScheduleFromAndroidLaunch(t *testing.T) {
	for _, platform := range []string{"harmonyos", "android"} {
		t.Run(platform, func(t *testing.T) {
			store := testStore(t)
			app := NewServer(store, fixtureProvider(), Config{})
			host := httptest.NewServer(app)
			defer host.Close()
			device := nativeFixture()
			device.Platform = platform
			ctx := withClientContext(context.Background(), device)
			conversation, err := store.CreateConversation(ctx)
			if err != nil {
				t.Fatal(err)
			}
			user, _, err := store.BeginTurn(ctx, conversation.ID, "每周一早上七点叫我起床", false)
			if err != nil {
				t.Fatal(err)
			}
			run, err := app.ExecuteTool(ctx, "device.create_alarm", json.RawMessage(`{"label":"起床","hour":7,"minute":0,"weekdays":[2]}`), "test-alarm", conversation.ID, user.ID, DefaultSettings().Tools)
			if err != nil || run.State != "succeeded" {
				t.Fatal(run, err)
			}
			path := "/api/conversations/" + conversation.ID + "/device-actions/" + run.ID
			claim := voiceJSON(t, host, path+"/claim", "", map[string]any{"client_context": device})
			if claim["scheduled_receipt"] != (platform == "harmonyos") {
				t.Fatal("unexpected receipt type")
			}
			receipt := map[string]any{"client_context": device, "claim_token": claim["claim_token"], "status": "scheduled"}
			if platform == "android" {
				actionHTTP(t, host.URL, "", path+"/receipt", receipt, 422)
				receipt["status"] = "opened"
			}
			for range 2 {
				actionHTTP(t, host.URL, "", path+"/receipt", receipt, 200)
			}
			receipts := store.recentClientActionReceipts(ctx, conversation.ID)
			if len(receipts) != 1 || receipts[0].Status != receipt["status"] || *receipts[0].Parameters.Minute != 0 {
				t.Fatal(receipts)
			}
			actionHTTP(t, host.URL, "", path+"/claim", map[string]any{"client_context": device}, 409)
		})
	}
}
