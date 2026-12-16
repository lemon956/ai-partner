package companion

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestCapabilityDiagnosisDistinguishesMissingDisabledAndUnimplemented(t *testing.T) {
	store := testStore(t)
	app := NewServer(store, fixtureProvider(), Config{})
	settings := DefaultSettings()
	reports, e := app.diagnoseCapabilities(context.Background(), settings, []string{"search", "reminder", "image", "external", "realtime"}, "mobile_web")
	if e != nil {
		t.Fatal(e)
	}
	if len(reports) != 5 || reports[0].State != "needs_configuration" || strings.Contains(strings.Join(reports[0].Blockers, ","), "search.base_url") || !containsString(reports[0].Blockers, "settings.tools.enabled") || reports[3].Implemented || reports[3].State != "not_builtin" || !strings.Contains(strings.Join(reports[4].Blockers, ","), "client.platform") {
		t.Fatal(reports)
	}
	t.Setenv("PARTNER_TOOL_SEARCH_FIXTURE", "should-never-appear-in-report")
	settings.Tools.Enabled = true
	settings.Tools.Search.Enabled = true
	settings.Tools.Search.BaseURL = "http://private-search.example"
	settings.Tools.Search.APIKeyEnv = "PARTNER_TOOL_SEARCH_FIXTURE"
	reports, e = app.diagnoseCapabilities(context.Background(), settings, []string{"search"}, "")
	raw, _ := json.Marshal(reports)
	if e != nil || reports[0].State != "configured_unverified" || strings.Contains(string(raw), "should-never") || strings.Contains(string(raw), "private-search.example") {
		t.Fatal(string(raw), e)
	}
}
func TestCapabilityStreamMarkerIsHiddenAcrossEveryDeltaBoundary(t *testing.T) {
	input := `目前无法联网。<capability-check>["search"]</capability-check>`
	for size := 1; size < len(input); size++ {
		var f capabilityStreamFilter
		out := ""
		for pos := 0; pos < len(input); pos += size {
			out += f.write(input[pos:min(pos+size, len(input))], false)
		}
		out += f.write("", true)
		if out != "目前无法联网。" || len(f.names) != 1 || f.names[0] != "search" {
			t.Fatal(size, out, f.names)
		}
	}
}
func TestCapabilityDenialRechecksLatestSettingsAndPersistsAdvice(t *testing.T) {
	store := testStore(t)
	settings := DefaultSettings()
	settings.Profiles[0].BaseURL = "http://fixture"
	settings.Profiles[0].Model = "fixture"
	settings.Profiles[0].APIKeyEnv = ""
	if e := store.SaveSettings(context.Background(), settings); e != nil {
		t.Fatal(e)
	}
	var calls atomic.Int32
	app := NewServer(store, providerFunc(func(ctx context.Context, p Profile, m []ModelMessage, emit func(string) error) error {
		if p.purpose == "reply_planning" {
			return emit(`{"calls":[]}`)
		}
		calls.Add(1)
		found := false
		for _, v := range m {
			found = found || strings.Contains(v.Content, capabilitySelfCheckGuidance)
		}
		if !found {
			t.Error("missing live capability guidance")
		}
		// An administrator changes settings while the model is streaming.
		latest := settings
		latest.Tools.Enabled = true
		latest.Tools.Search.Enabled = true
		latest.Tools.Search.BaseURL = "http://search.fixture"
		if e := store.SaveSettings(ctx, latest); e != nil {
			return e
		}
		for _, part := range []string{"我暂时不能搜索。<capab", "ility-check>[\"search\"]</capability-check>"} {
			if e := emit(part); e != nil {
				return e
			}
		}
		return nil
	}), Config{})
	c, _ := store.CreateConversation(context.Background())
	r := httptest.NewRequest("POST", "/", nil)
	r.SetPathValue("id", c.ID)
	var reports []CapabilityDiagnosis
	var streamed strings.Builder
	e := app.chatTurn(httptest.NewRecorder(), r, chatTurnInput{Content: "查一下最新天气"}, func(event string, v any) error {
		raw, _ := json.Marshal(v)
		if event == "capability_diagnosis" {
			var body struct {
				Reports []CapabilityDiagnosis `json:"reports"`
			}
			_ = json.Unmarshal(raw, &body)
			reports = body.Reports
		}
		if event == "delta" {
			var body struct {
				Text string `json:"text"`
			}
			_ = json.Unmarshal(raw, &body)
			streamed.WriteString(body.Text)
		}
		return nil
	})
	if e != nil || len(reports) != 1 || reports[0].State != "configured_unverified" || calls.Load() != 1 || strings.Contains(streamed.String(), "capability-check") {
		t.Fatal(e, reports, calls.Load(), streamed.String())
	}
	rows, e := store.Messages(context.Background(), c.ID)
	if e != nil || !strings.Contains(rows[1].Content, "已重新核对当前配置") {
		t.Fatal("advice not persisted", e, rows)
	}
}
func TestCapabilityFallbackReviewUsesSemanticResultAndRejectsOrdinaryLimits(t *testing.T) {
	app := NewServer(testStore(t), providerFunc(func(_ context.Context, p Profile, m []ModelMessage, emit func(string) error) error {
		if p.purpose != "capability_audit" {
			t.Error(p.purpose)
		}
		if strings.Contains(m[1].Content, "预知未来") {
			return emit(`{"capabilities":[]}`)
		}
		return emit(`{"capabilities":["search"]}`)
	}), Config{})
	settings := DefaultSettings()
	names := app.capabilityDenials(context.Background(), settings, "找资料", "这会儿我没法替你检索，因为不能访问网络")
	if len(names) != 1 || names[0] != "search" {
		t.Fatal(names)
	}
	if names = app.capabilityDenials(context.Background(), settings, "明天会发生什么", "我不能预知未来"); len(names) != 0 {
		t.Fatal(names)
	}
}
