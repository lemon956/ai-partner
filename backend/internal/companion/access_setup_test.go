package companion

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"encoding/xml"
	"image/png"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func accessTestCA(t *testing.T, expired bool) (*x509.Certificate, []byte) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	template := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Partner Test Root"}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign}
	if expired {
		template.NotAfter = now.Add(-time.Minute)
	}
	raw, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(raw)
	if err != nil {
		t.Fatal(err)
	}
	return cert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: raw})
}

func accessTestRequest(s *Server, path string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", "http://192.168.50.12:8000"+path, nil)
	r.Header.Set("Origin", "http://device.example")
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

func TestAccessPublicOnboardingAndDeviceDownloads(t *testing.T) {
	cert, root := accessTestCA(t, false)
	var calls atomic.Int32
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1); _, _ = w.Write(root) }))
	defer source.Close()
	s := NewServer(nil, nil, Config{AccessToken: "owner-secret-must-not-leak", Access: AccessOptions{Mode: "local_ca", HTTPSURL: "https://192.168.50.12:8443", CertificateURL: source.URL + "/root.crt"}})
	w := accessTestRequest(s, "/api/access/setup")
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var info accessDescription
	if err := json.Unmarshal(w.Body.Bytes(), &info); err != nil {
		t.Fatal(err)
	}
	if info.Status != "ready" || info.Certificate == nil || !strings.HasPrefix(info.SetupURL, "http://192.168.50.12:8000/") {
		t.Fatal(info)
	}
	if strings.Contains(w.Body.String(), source.URL) || strings.Contains(w.Body.String(), s.Config.AccessToken) || strings.Contains(w.Body.String(), "PRIVATE KEY") {
		t.Fatal("onboarding exposed deployment internals or credentials")
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "*" || w.Header().Get("Access-Control-Allow-Credentials") != "" {
		t.Fatal("public readiness checks must not require credentials")
	}
	fingerprint := sha256.Sum256(cert.Raw)
	if info.Certificate.Fingerprint != strings.ToUpper(hex.EncodeToString(fingerprint[:])) {
		t.Fatal("wrong certificate fingerprint")
	}
	w = accessTestRequest(s, "/api/access/certificate")
	if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), cert.Raw) {
		t.Fatal("download did not contain the same public certificate")
	}
	w = accessTestRequest(s, "/api/access/ios-profile")
	if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), "aspen-config") {
		t.Fatal("missing iOS profile")
	}
	decoder := xml.NewDecoder(bytes.NewReader(w.Body.Bytes()))
	found := false
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if el, ok := token.(xml.StartElement); ok && el.Name.Local == "data" {
			var value string
			if err = decoder.DecodeElement(&value, &el); err != nil {
				t.Fatal(err)
			}
			decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(value))
			if err != nil || !bytes.Equal(decoded, cert.Raw) {
				t.Fatal("profile root certificate differs")
			}
			found = true
		}
	}
	if !found {
		t.Fatal("iOS profile missing certificate payload")
	}
	for _, kind := range []string{"setup", "https", "certificate", "ios_profile"} {
		w = accessTestRequest(s, "/api/access/qr?target="+kind)
		img, err := png.Decode(bytes.NewReader(w.Body.Bytes()))
		if w.Code != 200 || err != nil || img.Bounds().Dx() != 320 {
			t.Fatalf("invalid %s QR: %d %v", kind, w.Code, err)
		}
	}
	if calls.Load() != 1 {
		t.Fatal("certificate source was fetched repeatedly instead of using the shared cache")
	}
	w = accessTestRequest(s, "/api/access/qr?target=https://attacker.example")
	if w.Code != 422 {
		t.Fatal("arbitrary QR payload accepted")
	}
	w = accessTestRequest(s, "/api/conversations")
	if w.Code != 403 && w.Code != 401 {
		t.Fatal("private API unexpectedly became public", w.Code)
	}
	w = accessTestRequest(s, "/setup/voice")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "下载 CA 根证书") || strings.Contains(w.Body.String(), s.Config.AccessToken) {
		t.Fatal("public device guide unavailable")
	}
}

func TestAccessCertificateSourceRejectsRedirectsKeysAndInvalidRoots(t *testing.T) {
	_, valid := accessTestCA(t, false)
	_, expired := accessTestCA(t, true)
	for _, tc := range []struct {
		name string
		body []byte
	}{
		{"private-key", append(append([]byte{}, valid...), []byte("-----BEGIN PRIVATE KEY-----")...)},
		{"expired", expired}, {"not-certificate", []byte("ok")}, {"oversized", bytes.Repeat([]byte("a"), 65537)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(tc.body) }))
			defer source.Close()
			if _, err := fetchAccessCertificate(context.Background(), source.URL); err == nil {
				t.Fatal("invalid certificate accepted")
			}
		})
	}
	var followed atomic.Bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { followed.Store(true); _, _ = w.Write(valid) }))
	defer target.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.URL, 302) }))
	defer redirect.Close()
	if _, err := fetchAccessCertificate(context.Background(), redirect.URL); err == nil || followed.Load() {
		t.Fatal("certificate fetch followed a redirect")
	}
}

func TestAccessReadinessPublicHTTPSAndLocalhostQR(t *testing.T) {
	s := NewServer(nil, nil, Config{AccessToken: "owner", Access: AccessOptions{Mode: "local_ca", HTTPSURL: "https://192.168.50.12:8443", CertificateURL: "http://127.0.0.1:1/root.crt"}})
	w := accessTestRequest(s, "/api/access/setup")
	var info accessDescription
	_ = json.Unmarshal(w.Body.Bytes(), &info)
	if info.Status != "pending" || info.Reason != "gateway_not_listening" || info.CertificateURL != "" || info.IOSProfileURL != "" || info.Certificate != nil {
		t.Fatal("unready certificate presented as downloadable")
	}
	w = accessTestRequest(s, "/api/access/certificate")
	if w.Code != 503 {
		t.Fatal(w.Code)
	}
	r := httptest.NewRequest("GET", "http://localhost:8000/api/access/setup", nil)
	origin, err := accessOrigin(r, s.Config.Access.HTTPSURL)
	if err != nil || origin != "http://192.168.50.12:8000" {
		t.Fatal("localhost QR does not point to a phone-reachable address", origin, err)
	}
	// Domain HTTPS must never distribute a stale local CA, even if a source was configured.
	s.Config.Access.Mode = "public_https"
	w = accessTestRequest(s, "/api/access/setup")
	_ = json.Unmarshal(w.Body.Bytes(), &info)
	if info.Status != "ready" || info.Mode != "public_https" || info.SetupURL != "https://192.168.50.12:8443/setup/voice" {
		t.Fatal(info)
	}
	w = accessTestRequest(s, "/api/access/certificate")
	if w.Code != 503 {
		t.Fatal("public HTTPS exposed a local CA")
	}
}

func TestAccessGatewayHTTPFailuresHaveActionableReasons(t *testing.T) {
	for _, tc := range []struct {
		status int
		reason string
	}{{404, "certificate_missing"}, {503, "certificate_http_error"}} {
		t.Run(tc.reason, func(t *testing.T) {
			source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte("internal details must not leak"))
			}))
			defer source.Close()
			s := NewServer(nil, nil, Config{Access: AccessOptions{Mode: "local_ca", HTTPSURL: "https://192.168.50.12:8443", CertificateURL: source.URL}})
			w := accessTestRequest(s, "/api/access/setup")
			var info accessDescription
			if err := json.Unmarshal(w.Body.Bytes(), &info); err != nil {
				t.Fatal(err)
			}
			if info.Status != "pending" || info.Reason != tc.reason || strings.Contains(w.Body.String(), "internal details") || strings.Contains(w.Body.String(), source.URL) {
				t.Fatal(info)
			}
		})
	}
}

func TestAccessDeploymentDefaultsAndValidation(t *testing.T) {
	for _, name := range []string{"PARTNER_ACCESS_MODE", "PARTNER_PUBLIC_URL", "PARTNER_CERTIFICATE_URL"} {
		t.Setenv(name, "")
	}
	t.Setenv("PARTNER_BUILTIN_HTTPS_HOST", "192.168.50.12")
	t.Setenv("PARTNER_BUILTIN_HTTPS_PORT", "8443")
	got := effectiveAccess(AccessOptions{})
	if got.HTTPSURL != "https://192.168.50.12:8443" || got.CertificateURL != "http://https:8080/root.crt" {
		t.Fatal(got)
	}
	got = effectiveAccess(AccessOptions{Mode: "public_https", HTTPSURL: "https://partner.example"})
	if got.HTTPSURL != "https://partner.example" || got.CertificateURL != "" {
		t.Fatal("domain HTTPS ignored file settings", got)
	}
	for _, bad := range []string{"http://example.com", "https://user:secret@example.com", "https://example.com/path", "https://example.com?token=secret", "https://0.0.0.0:8443"} {
		value := AccessOptions{HTTPSURL: bad}
		if value.Validate() == nil {
			t.Fatal("unsafe root URL accepted", bad)
		}
	}
}
