package companion

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSpeechConfigurationDoesNotInferProviderFromHostOrResource(t *testing.T) {
	for _, p := range []Profile{
		{Adapter: "compatible", BaseURL: "https://openspeech.bytedance.com/api/v3", Model: "volc.bigasr.auc_turbo", Paths: map[string]string{"stt": "/auc/bigmodel/submit"}},
		{Adapter: "volcengine_asr", BaseURL: "https://openspeech.bytedance.com", Model: "volc.bigasr.auc_turbo", Paths: map[string]string{"stt": "/api/v3/auc/bigmodel/submit"}},
		{Adapter: "volcengine_asr", BaseURL: "https://openspeech.bytedance.com/api/v3", Model: "volc.bigasr.auc_turbo"},
		{Adapter: "volcengine_asr", BaseURL: "https://openspeech.bytedance.com", Model: "volc.seedasr.auc"},
	} {
		if err := requireAdapter(p, "stt"); err != nil {
			t.Errorf("framework inferred provider restrictions: %v", err)
		}
	}
	for _, p := range []Profile{
		{Adapter: "compatible", BaseURL: "https://gateway.example/v1", Model: "my-transcriber", Paths: map[string]string{"stt": "/custom/transcribe"}},
		{Adapter: "compatible", BaseURL: "https://gateway.example/api/v3", Model: "gateway-model", Paths: map[string]string{"stt": "/auc/bigmodel/submit"}},
		{Adapter: "volcengine_asr", BaseURL: "https://openspeech.bytedance.com", Model: "volc.bigasr.auc_turbo"},
	} {
		if err := requireAdapter(p, "stt"); err != nil {
			t.Errorf("rejected valid speech configuration: %v", err)
		}
	}
}

func TestSpeechConfigurationUsesConfiguredPathAndReturnsProviderError(t *testing.T) {
	calls := 0
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(400) }))
	defer remote.Close()
	p := Profile{Adapter: "volcengine_asr", BaseURL: remote.URL, Model: "volc.bigasr.auc_turbo", Paths: map[string]string{"stt": "/api/v3/auc/bigmodel/submit"}}
	_, err := NewCompatibleProvider().Transcribe(context.Background(), p, silentWAV(), "sample.wav")
	if err == nil || !strings.Contains(err.Error(), "400") || calls != 1 {
		t.Fatalf("configured request was overridden or provider error lost: calls=%d error=%v", calls, err)
	}
}

func TestCatalogSpeechValidationUsesEndpointConfiguration(t *testing.T) {
	c := catalogFromSettings(DefaultSettings())
	profile := DefaultSettings().Profiles[0]
	profile.ID, profile.Name, profile.EndpointID = "wrong-stt", "错误语音配置", "wrong-api"
	profile.Model, profile.Capabilities = "volc.bigasr.auc_turbo", []string{"stt"}
	c.Models = append(c.Models, profile)
	c.Endpoints = append(c.Endpoints, ModelEndpoint{ID: "wrong-api", Name: "错误语音服务", Adapter: "compatible", BaseURL: "https://openspeech.bytedance.com/api/v3", Paths: map[string]string{"stt": "/auc/bigmodel/submit"}, Enabled: true})
	if err := c.validate(); err != nil {
		t.Fatalf("catalog forced provider policy: %v", err)
	}
	c.Endpoints[len(c.Endpoints)-1].Adapter = "volcengine_asr"
	c.Endpoints[len(c.Endpoints)-1].BaseURL = "https://openspeech.bytedance.com"
	c.Endpoints[len(c.Endpoints)-1].Paths = nil
	if err := c.validate(); err != nil {
		t.Fatalf("catalog rejected repaired configuration: %v", err)
	}
}
