package companion

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVolcenginePresetUsesPairedFileTaskProtocol(t *testing.T) {
	catalog, err := VolcengineStrongCatalog(catalogFromSettings(DefaultSettings()))
	if err != nil {
		t.Fatal(err)
	}
	settings := catalog.apply(DefaultSettings())
	if err := settings.Validate(); err != nil {
		t.Fatal(err)
	}
	var taskProfile Profile
	for _, p := range settings.Profiles {
		if p.ID == "volc-asr-task" {
			taskProfile = p
		}
	}
	profile, err := taskProfile.forOperation("stt")
	if err != nil {
		t.Fatal(err)
	}
	if profile.resolvedOperation.Protocol != "volc.asr.standard" || profile.resolvedOperation.Invocation != "async_poll" || profile.Model != "volc.seedasr.auc" {
		t.Fatal("new installation selected the legacy synchronous resource", profile.resolvedOperation)
	}
	calls := []string{}
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.URL.Path)
		if r.Header.Get("X-Api-Resource-Id") != "volc.seedasr.auc" || r.Header.Get("X-Api-Key") != "fixture-key" {
			t.Error("preset lost its resource or credential reference")
		}
		w.Header().Set("X-Api-Status-Code", "20000000")
		switch r.URL.Path {
		case "/api/v3/auc/bigmodel/submit":
			var input struct{ Audio map[string]string }
			if json.NewDecoder(r.Body).Decode(&input) != nil || input.Audio["url"] != "https://audio.example/fixture.wav" || input.Audio["data"] != "" {
				t.Error("async preset did not use its URL input contract")
			}
			writeJSON(w, 200, map[string]any{})
		case "/api/v3/auc/bigmodel/query":
			writeJSON(w, 200, map[string]any{"result": map[string]string{"text": "测试识别"}})
		default:
			t.Error("unpaired interface", r.URL.Path)
		}
	}))
	defer remote.Close()
	profile.BaseURL = remote.URL
	provider := NewCompatibleProvider()
	provider.ResolveSecret = func(string) string { return "fixture-key" }
	ctx := context.WithValue(context.Background(), remoteAudioContextKey{}, "https://audio.example/fixture.wav")
	text, err := provider.Transcribe(ctx, profile, nil, "")
	if err != nil || text != "测试识别" || strings.Join(calls, ",") != "/api/v3/auc/bigmodel/submit,/api/v3/auc/bigmodel/query" {
		t.Fatal(text, err, calls)
	}
	// The legacy synchronous protocol remains an explicit optional choice.
	if _, ok := protocolRegistry["volc.asr.flash"]; !ok {
		t.Fatal("removed a configurable legacy driver")
	}
}
