package companion

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestVolcASRPermissionFailureExplainsActualResourceAndDoesNotRetry(t *testing.T) {
	var calls atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("X-Api-Resource-Id") != "volc.bigasr.custom" || r.Header.Get("X-Api-Key") != "synthetic-voice-secret" {
			t.Error("wrong configured resource/auth")
		}
		w.Header().Set("X-Api-Status-Code", "45000030")
		w.Header().Set("X-Api-Message", "sensitive raw server response")
		w.Header().Set("X-Tt-Logid", "20261205ASRTEST123")
		w.WriteHeader(403)
		fmt.Fprint(w, `{"error":"private body"}`)
	}))
	defer remote.Close()
	p := NewCompatibleProvider()
	p.ResolveSecret = func(string) string { return "synthetic-voice-secret" }
	_, err := p.Transcribe(context.Background(), Profile{Adapter: "volcengine_asr", Model: "volc.bigasr.custom", BaseURL: remote.URL, APIKeyEnv: "PARTNER_MODEL_VOICE_TEST"}, []byte("fixture"), "test.wav")
	if err == nil {
		t.Fatal("permission denial accepted")
	}
	message := err.Error()
	for _, want := range []string{"403", "45000030", "volc.bigasr.custom", "流式识别", "录音文件识别", "服务连接与密钥", "20261205ASRTEST123"} {
		if !strings.Contains(message, want) {
			t.Fatal("missing actionable diagnosis", message, want)
		}
	}
	for _, blocked := range []string{"synthetic-voice-secret", "sensitive raw server response", "private body", "volc.bigasr.auc_turbo"} {
		if strings.Contains(message, blocked) {
			t.Fatal("leaked value or hardcoded wrong resource", message)
		}
	}
	if calls.Load() != 1 {
		t.Fatal("permission error retried or changed provider", calls.Load())
	}
}
func TestVolcASRErrorsDoNotMisdiagnoseAudioAndRejectUnsafeDiagnostics(t *testing.T) {
	for _, test := range []struct{ code, want string }{{"20000003", "人声"}, {"45000002", "录音为空"}, {"45000151", "格式"}, {"45000001", "参数"}, {"55000031", "繁忙"}} {
		r := &http.Response{StatusCode: 200, Header: http.Header{}}
		r.Header.Set("X-Api-Status-Code", test.code)
		message := volcASRError(Profile{Model: "volc.bigasr.auc_turbo"}, r, "").Error()
		if !strings.Contains(message, test.want) || strings.Contains(message, "未获得访问授权") {
			t.Fatal(test.code, message)
		}
	}
	r := &http.Response{StatusCode: 403, Header: http.Header{}}
	r.Header.Set("X-Api-Status-Code", "45000030")
	r.Header.Set("X-Tt-Logid", "synthetic-secret")
	message := volcASRError(Profile{Model: "synthetic-secret"}, r, "synthetic-secret").Error()
	if strings.Contains(message, "synthetic-secret") {
		t.Fatal("secret in diagnostic labels", message)
	}
	r.Header.Set("X-Tt-Logid", "https://unsafe.example/?key=secret")
	r.Header.Set("X-Api-Status-Code", "unexpected-private-status")
	message = volcASRError(Profile{}, r, "").Error()
	if strings.Contains(message, "unsafe.example") || strings.Contains(message, "unexpected-private-status") {
		t.Fatal("untrusted diagnostics echoed", message)
	}
}
