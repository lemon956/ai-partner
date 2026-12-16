package companion

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func authFixture(address string, auth EndpointAuth) Profile {
	p := operationFixture("generic.http_json", "chat", "request_response", address)
	e := p.connections[p.EndpointID]
	e.Auth = &auth
	p.connections[p.EndpointID] = e
	return p
}

func TestOAuthClientCredentialsCacheRotationAndRefresh(t *testing.T) {
	var calls atomic.Int32
	var id atomic.Value
	id.Store("client-one")
	token := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		client, secret, ok := r.BasicAuth()
		if !ok || client != id.Load().(string) || secret != "client-secret" {
			t.Error("OAuth Basic credentials not applied")
		}
		_ = r.ParseForm()
		if r.Form.Get("grant_type") != "client_credentials" || r.Form.Get("scope") != "inference.read inference.write" {
			t.Error("OAuth grant or scopes lost")
		}
		n := calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"access_token":"token-%d","token_type":"Bearer","expires_in":120}`, n)
	}))
	defer token.Close()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer token-") {
			t.Error("cached token not sent")
		}
		writeJSON(w, 200, map[string]string{"text": "ok"})
	}))
	defer upstream.Close()
	p := NewCompatibleProvider()
	p.ResolveSecret = func(ref string) string {
		if ref == "PARTNER_MODEL_CLIENT_ID" {
			return id.Load().(string)
		}
		return "client-secret"
	}
	auth := EndpointAuth{Type: "oauth2_client_credentials", SecretRef: "PARTNER_MODEL_SECRET", ClientIDRef: "PARTNER_MODEL_CLIENT_ID", TokenURL: token.URL, Scopes: []string{"inference.read", "inference.write"}}
	profile := authFixture(upstream.URL, auth)
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := p.Stream(context.Background(), profile, []ModelMessage{{Role: "user", Content: "hello"}}, func(string) error { return nil }); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatal("concurrent requests fetched duplicate tokens", calls.Load())
	}
	p.authMu.Lock()
	for key, entry := range p.tokens {
		entry.refreshAt = time.Now().Add(-time.Minute)
		p.tokens[key] = entry
	}
	p.authMu.Unlock()
	if _, err := p.clientCredentialToken(context.Background(), auth); err != nil || calls.Load() != 2 {
		t.Fatal("expired token not refreshed", calls.Load(), err)
	}
	before := p.credentialIdentity(Profile{auth: &auth, APIKeyEnv: auth.SecretRef})
	id.Store("client-two")
	if _, err := p.clientCredentialToken(context.Background(), auth); err != nil || calls.Load() != 3 {
		t.Fatal("rotated ID reused old token", calls.Load(), err)
	}
	if before == p.credentialIdentity(Profile{auth: &auth, APIKeyEnv: auth.SecretRef}) {
		t.Fatal("secondary credential rotation did not invalidate identity")
	}
}

func TestOAuthFailureDoesNotLeakRedirectOrCallModel(t *testing.T) {
	var received, modelCalls atomic.Int32
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { received.Add(1) }))
	defer redirect.Close()
	token := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, redirect.URL, 307) }))
	defer token.Close()
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { modelCalls.Add(1) }))
	defer model.Close()
	p := NewCompatibleProvider()
	p.ResolveSecret = func(string) string { return "sensitive-client-credential" }
	auth := EndpointAuth{Type: "oauth2_client_credentials", SecretRef: "PARTNER_MODEL_SECRET", ClientIDRef: "PARTNER_MODEL_ID", TokenURL: token.URL}
	err := p.Stream(context.Background(), authFixture(model.URL, auth), nil, func(string) error { return nil })
	if err == nil || received.Load() != 0 || modelCalls.Load() != 0 || strings.Contains(err.Error(), "sensitive-client-credential") || strings.Contains(err.Error(), redirect.URL) {
		t.Fatal("OAuth failure leaked or continued", err, received.Load(), modelCalls.Load())
	}
	auth.ClientAuth = "body"
	bodyToken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.Form.Get("client_id") != "sensitive-client-credential" || r.Form.Get("client_secret") != "sensitive-client-credential" || r.Header.Get("Authorization") != "" {
			t.Error("body credential style changed")
		}
		writeJSON(w, 200, map[string]any{"access_token": "body-token", "expires_in": 120})
	}))
	defer bodyToken.Close()
	auth.TokenURL = bodyToken.URL
	if value, err := p.clientCredentialToken(context.Background(), auth); err != nil || value != "body-token" {
		t.Fatal(value, err)
	}
}

func TestOAuthTokenCacheIsSharedWithConcurrentImageRequests(t *testing.T) {
	var tokens atomic.Int32
	issuer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokens.Add(1)
		writeJSON(w, 200, map[string]any{"access_token": "shared-image-token", "token_type": "Bearer", "expires_in": 120})
	}))
	defer issuer.Close()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer shared-image-token" {
			t.Error("image request lost dynamic auth")
		}
		if strings.HasSuffix(r.URL.Path, "/images/generations") {
			writeJSON(w, 200, map[string]any{"data": []map[string]string{{"b64_json": testPixel}}})
			return
		}
		writeJSON(w, 200, map[string]string{"text": "text-response"})
	}))
	defer upstream.Close()
	p := NewCompatibleProvider()
	p.ResolveSecret = func(string) string { return "synthetic-client" }
	text := authFixture(upstream.URL, EndpointAuth{Type: "oauth2_client_credentials", TokenURL: issuer.URL, ClientIDRef: "PARTNER_MODEL_ID", SecretRef: "PARTNER_MODEL_SECRET"})
	image := text
	image.Kind = "image"
	image.Capabilities = []string{"image"}
	op := text.Operations["selected"]
	op.Protocol = "openai.images"
	op.Capability = "image"
	op.Parameters.Image = &ImageOptions{Size: "1024x1024"}
	image.Operations = map[string]ModelOperation{"selected": op}
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(imageRequest bool) {
			defer wg.Done()
			var err error
			if imageRequest {
				_, err = p.GenerateImages(context.Background(), image, "synthetic image", nil)
			} else {
				err = p.Stream(context.Background(), text, nil, func(string) error { return nil })
			}
			if err != nil {
				t.Error(err)
			}
		}(i%2 == 0)
	}
	wg.Wait()
	if tokens.Load() != 1 {
		t.Fatal("image requests copied the auth cache", tokens.Load())
	}
}

func TestDynamicCredentialReadinessAndWriteOnlyConfiguration(t *testing.T) {
	for _, name := range []string{"PARTNER_MODEL_AUTH_SECRET", "PARTNER_MODEL_AUTH_ID", "PARTNER_MODEL_AUTH_SESSION"} {
		t.Setenv(name, "")
	}
	manager := testManager(t)
	snapshot := manager.Snapshot()
	s := snapshot.Settings
	s.Endpoints = []ModelEndpoint{{ID: "signed", Name: "Synthetic signed API", Adapter: "explicit", BaseURL: "https://example.invalid", Enabled: true, Auth: &EndpointAuth{Type: "aws_sigv4", SecretRef: "PARTNER_MODEL_AUTH_SECRET", AccessKeyRef: "PARTNER_MODEL_AUTH_ID", SessionTokenRef: "PARTNER_MODEL_AUTH_SESSION", Region: "us-east-1", Service: "bedrock"}}}
	s.Profiles[0].EndpointID = "signed"
	s.Profiles[0].Kind = "generation"
	s.Profiles[0].Operations = map[string]ModelOperation{"chat": {Capability: "chat", Protocol: "bedrock.converse", Version: 1, Invocation: "request_response", Parameters: OperationParameters{ModelID: "synthetic-model"}}}
	secret, id, session := "synthetic-private-signing-secret", "synthetic-private-access-id", "synthetic-private-session-token"
	if err := manager.Update(AdminUpdate{Revision: snapshot.Revision, Runtime: snapshot.Runtime, Settings: s, Secrets: map[string]*string{"PARTNER_MODEL_AUTH_SECRET": &secret, "PARTNER_MODEL_AUTH_ID": &id}}); err != nil {
		t.Fatal(err)
	}
	snapshot = manager.Snapshot()
	if snapshot.KeyStatus["default"] {
		t.Fatal("missing secondary credential reported configured")
	}
	var missingSession bool
	for _, status := range snapshot.Secrets {
		if status.Name == "PARTNER_MODEL_AUTH_SESSION" {
			missingSession = !status.Configured && status.Source == "unset"
		}
	}
	if !missingSession {
		t.Fatal("secondary secret reference absent from snapshot")
	}
	if err := manager.Update(AdminUpdate{Revision: snapshot.Revision, Runtime: snapshot.Runtime, Settings: snapshot.Settings, Secrets: map[string]*string{"PARTNER_MODEL_AUTH_SESSION": &session}}); err != nil {
		t.Fatal(err)
	}
	snapshot = manager.Snapshot()
	if !snapshot.KeyStatus["default"] {
		t.Fatal("all configured credentials not recognized")
	}
	public, _ := json.Marshal(snapshot)
	exported, err := manager.ExportRedacted()
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{secret, id, session} {
		if strings.Contains(string(public), value) || strings.Contains(string(exported), value) {
			t.Fatal("secondary credential value leaked to snapshot or export")
		}
	}
}

func TestDynamicSignatureForWebSocketHandshake(t *testing.T) {
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mac := hmac.New(sha256.New, []byte("synthetic-websocket-key"))
		_, _ = mac.Write([]byte(r.Method + " " + r.URL.EscapedPath()))
		if r.Method != "GET" || r.Header.Get("X-Signature") != hex.EncodeToString(mac.Sum(nil)) {
			t.Error("WebSocket signature used different method or path than the actual handshake")
		}
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		var init struct {
			Header struct {
				ID string `json:"task_id"`
			}
		}
		if wsRead(r.Context(), conn, &init) != nil {
			return
		}
		_ = wsWrite(r.Context(), conn, map[string]any{"header": map[string]string{"event": "task-started", "task_id": init.Header.ID}})
		_, _, _ = conn.Read(r.Context())
	}))
	defer remote.Close()
	p := NewCompatibleProvider()
	p.ResolveSecret = func(string) string { return "synthetic-websocket-key" }
	profile := dashscopeFixture(remote.URL, "stt_stream", "duplex_stream")
	e := profile.connections[profile.EndpointID]
	e.Auth = &EndpointAuth{Type: "hmac", Header: "X-Signature", SecretRef: "PARTNER_MODEL_WS_KEY", HMAC: &HMACAuth{Canonical: "{{method}} {{path}}", Encoding: "hex"}}
	profile.connections[profile.EndpointID] = e
	op := profile.Operations["selected"]
	op.Paths = map[string]string{"stt_stream": "/custom/native-task"}
	profile.Operations["selected"] = op
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	stream, err := p.OpenASR(ctx, profile, DefaultVoiceSettings())
	if err != nil {
		t.Fatal(err)
	}
	stream.Close()
}

func TestDynamicSignaturesUseMappedBodyAndKeepCredentialsReferenced(t *testing.T) {
	var authHeader, body string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body = string(raw)
		authHeader = r.Header.Get("Authorization")
		if r.Header.Get("X-Amz-Security-Token") != "session-token" {
			t.Error("session credentials not used")
		}
		writeJSON(w, 200, map[string]string{"text": "ok"})
	}))
	defer upstream.Close()
	compat := ProtocolCompatibility{ID: "signed.json", Name: "signed", Driver: "generic.http_json", Version: 1, Wire: WireCompatibility{Path: "/signed/request", Request: JSONTransform{OnlyMapped: true, Set: map[string]any{"/message": "mapped"}}}}
	profile := compatibleFixture(t, compat, "chat", "request_response", upstream.URL)
	e := profile.connections[profile.EndpointID]
	e.Auth = &EndpointAuth{Type: "aws_sigv4", AccessKeyRef: "PARTNER_MODEL_ACCESS", SecretRef: "PARTNER_MODEL_SECRET", SessionTokenRef: "PARTNER_MODEL_SESSION", Region: "us-east-1", Service: "bedrock"}
	profile.connections[profile.EndpointID] = e
	p := NewCompatibleProvider()
	p.ResolveSecret = func(ref string) string {
		switch ref {
		case "PARTNER_MODEL_ACCESS":
			return "SYNTHETICACCESS"
		case "PARTNER_MODEL_SESSION":
			return "session-token"
		default:
			return "signing-secret"
		}
	}
	if err := p.Stream(context.Background(), profile, nil, func(string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if body != `{"message":"mapped"}` || !strings.HasPrefix(authHeader, "AWS4-HMAC-SHA256 Credential=SYNTHETICACCESS/") || !strings.Contains(authHeader, "/us-east-1/bedrock/aws4_request") || strings.Contains(authHeader, "signing-secret") {
		t.Fatal("signing or final request mapping failed", body, authHeader)
	}
	// RFC 4231 HMAC-SHA256 test case 1, independently fixed expected digest.
	key := strings.Repeat(string([]byte{0x0b}), 20)
	p.ResolveSecret = func(string) string { return key }
	a := EndpointAuth{Type: "hmac", Header: "X-Signature", SecretRef: "PARTNER_MODEL_SECRET", HMAC: &HMACAuth{Canonical: "Hi There", Encoding: "hex"}}
	req, _ := http.NewRequest("POST", "https://api.example/test", strings.NewReader("payload"))
	if err := p.signHMAC(req, a, time.Unix(0, 0)); err != nil {
		t.Fatal(err)
	}
	if req.Header.Get("X-Signature") != "b0344c61d8db38535ca8afceaf0bf12b881dc200c9833da726e9376c2e32cff7" {
		t.Fatal("HMAC vector mismatch")
	}
	raw, _ := io.ReadAll(req.Body)
	if string(raw) != "payload" {
		t.Fatal("signing consumed request body")
	}
	a.HMAC.Target = "query"
	a.Name = "authorization"
	a.HMAC.Value = "sig={{signature}}"
	a.HMAC.ValueEncoding = "base64"
	a.HMAC.DateQuery = "date"
	a.HMAC.DateFormat = "unix"
	if err := p.signHMAC(req, a, time.Unix(123, 0)); err != nil {
		t.Fatal(err)
	}
	value, _ := base64.StdEncoding.DecodeString(req.URL.Query().Get("authorization"))
	if !strings.HasPrefix(string(value), "sig=b0344") || req.URL.Query().Get("date") != "123" {
		t.Fatal("query signature envelope failed")
	}
	a.HMAC.Canonical = "{{unix}}"
	if err := p.signHMAC(req, a, time.Unix(123, 0)); err == nil {
		t.Fatal("non-text canonical template accepted")
	}
}
