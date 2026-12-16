package companion

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCompatibleProviderUnicodeErrorsAndTruncation(t *testing.T) {
	for _, test := range []struct {
		name, body, contentType string
		status                  int
		expected                string
		fail                    bool
	}{
		{"unicode", "data: {\"choices\":[{\"delta\":{\"content\":\"你好，世界\"},\"finish_reason\":null}]}\n\ndata: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n", "text/event-stream", 200, "你好，世界", false},
		{"truncated", "data: {\"choices\":[{\"delta\":{\"content\":\"半句话\"}}]}\n\n", "text/event-stream", 200, "半句话", true},
		{"upstream-auth", "private-upstream-secret", "application/json", 401, "", true},
		{"not-streaming", "{}", "application/json", 200, "", true},
		{"malformed", "data: not-json\n\n", "text/event-stream", 200, "", true},
		{"upstream-error", "data: {\"error\":{\"message\":\"private-upstream-secret\"}}\n\n", "text/event-stream", 200, "", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("PARTNER_MODEL_TEST_KEY", "test-provider-key")
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer test-provider-key" {
					t.Error("provider request headers or path changed")
				}
				w.Header().Set("Content-Type", test.contentType)
				w.WriteHeader(test.status)
				_, _ = io.WriteString(w, test.body)
			}))
			defer upstream.Close()
			profile := DefaultSettings().Profiles[0]
			profile.BaseURL, profile.Model, profile.APIKeyEnv = upstream.URL+"/v1", "fixture", "PARTNER_MODEL_TEST_KEY"
			var text strings.Builder
			err := NewCompatibleProvider().Stream(context.Background(), profile, nil, func(delta string) error { text.WriteString(delta); return nil })
			if (err != nil) != test.fail || text.String() != test.expected {
				t.Fatalf("unexpected result %q, %v", text.String(), err)
			}
			if err != nil && strings.Contains(err.Error(), "private-upstream-secret") {
				t.Fatal("upstream secret leaked")
			}
		})
	}
}

func TestCompatibleProviderCancellation(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"片段\"}}]}\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer upstream.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	profile := DefaultSettings().Profiles[0]
	profile.BaseURL, profile.Model = upstream.URL, "fixture"
	err := NewCompatibleProvider().Stream(ctx, profile, nil, func(delta string) error { cancel(); return nil })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation was lost: %v", err)
	}
}

func TestInputValidationAndUnicodeTokenization(t *testing.T) {
	for _, value := range []string{"null", "[]", `{"unknown":true}`, `{} {}`} {
		input := MemoryInput{}
		if err := decodeObject([]byte(value), &input); err == nil {
			t.Fatalf("invalid JSON accepted: %s", value)
		}
	}
	settings := DefaultSettings()
	settings.Profiles[0].BaseURL = "https://user:password@example.test/v1"
	if settings.Validate() == nil {
		t.Fatal("inline credentials accepted")
	}
	settings = DefaultSettings()
	settings.CompanionName = strings.Repeat("伴", 49)
	if settings.Validate() == nil {
		t.Fatal("character length limit ignored")
	}
	if tokens := strings.Join(searchTokens("咖啡 coffee COFFEE"), " "); tokens != "咖啡 coffee" {
		t.Fatalf("tokenization changed: %q", tokens)
	}
}
