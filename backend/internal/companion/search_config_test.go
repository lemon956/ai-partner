package companion

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestTavilyConfigurationSavesKeyWithoutCallingProvider(t *testing.T) {
	t.Setenv("PARTNER_TOOL_SEARCH_KEY", "")
	manager := testManager(t)
	before := manager.Snapshot()
	if path := os.Getenv("PARTNER_ADMIN_UI_FIXTURE"); path != "" {
		raw, err := json.Marshal(map[string]any{"snapshot": before, "catalog": catalogFromSettings(before.Settings), "services": serviceOptions()})
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	key := "tvly-synthetic-private-fixture"
	before.Settings.Tools.Enabled = true
	before.Settings.Tools.Search = SearchSettings{Enabled: true, Provider: "tavily", BaseURL: "  https://api.tavily.com  ", Path: " /search ", APIKeyEnv: " PARTNER_TOOL_SEARCH_KEY ", MaxResults: 5}
	err := manager.Update(AdminUpdate{Revision: before.Revision, Settings: before.Settings, Runtime: before.Runtime, Secrets: map[string]*string{"PARTNER_TOOL_SEARCH_KEY": &key}})
	if err != nil {
		t.Fatal(err)
	}
	after := manager.Snapshot()
	search := after.Settings.Tools.Search
	if search.BaseURL != "https://api.tavily.com" || search.Path != "/search" || search.APIKeyEnv != "PARTNER_TOOL_SEARCH_KEY" || manager.ResolveSecret(search.APIKeyEnv) != key {
		t.Fatal("saved search configuration does not match normalized input")
	}
	raw, _ := json.Marshal(after)
	if strings.Contains(string(raw), key) {
		t.Fatal("key appeared in admin snapshot")
	}
	settings, e := manager.Settings(context.Background())
	if e != nil || !settings.Tools.Search.Enabled {
		t.Fatal("saved search not applied", e)
	}
}
func TestSearchConfigurationErrorsNameTheInvalidFieldWithoutLeakingKey(t *testing.T) {
	tools := DefaultToolSettings()
	tools.Search.Provider = "tavily"
	tools.Search.Strategy = "api_only"
	tools.Search.Enabled = true
	if e := tools.Validate(); e == nil || !strings.Contains(e.Error(), "服务地址") {
		t.Fatal(e)
	}
	tools.Search.BaseURL = "https://api.tavily.com"
	tools.Search.APIKeyEnv = "tvly-private-mistaken-for-reference"
	if e := tools.Validate(); e == nil || !strings.Contains(e.Error(), "密钥保存名称") || strings.Contains(e.Error(), tools.Search.APIKeyEnv) {
		t.Fatal("invalid reference not explained or echoed secret", e)
	}
	tools.Search.APIKeyEnv = "PARTNER_TOOL_SEARCH_KEY"
	tools.Search.Path = "https://api.tavily.com/search"
	if e := tools.Validate(); e == nil || !strings.Contains(e.Error(), "搜索请求路径") {
		t.Fatal(e)
	}
}
