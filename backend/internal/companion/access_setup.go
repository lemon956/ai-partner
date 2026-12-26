package companion

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/x509"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"

	qrcode "github.com/skip2/go-qrcode"
)

//go:embed web/access-setup.html
var accessSetupHTML []byte

// 证书信息可供状态查询和下载接口复用，避免手机反复检查时每次都访问证书来源。
type accessCertificateCache struct {
	checked time.Time
	cert    *x509.Certificate
	err     error
}

type accessCertificateInfo struct {
	Fingerprint string    `json:"sha256"`
	Subject     string    `json:"subject"`
	Expires     time.Time `json:"expires_at"`
}

type accessDescription struct {
	Reason         string                 `json:"reason,omitempty"`
	Mode           string                 `json:"mode"`
	Status         string                 `json:"status"`
	Message        string                 `json:"message"`
	HTTPSURL       string                 `json:"https_url,omitempty"`
	SetupURL       string                 `json:"setup_url"`
	CertificateURL string                 `json:"certificate_url,omitempty"`
	IOSProfileURL  string                 `json:"ios_profile_url,omitempty"`
	Certificate    *accessCertificateInfo `json:"certificate,omitempty"`
	QR             map[string]string      `json:"qr"`
}

type accessCertificateError struct{ code, message string }

func (e accessCertificateError) Error() string { return e.message }
func certificateFailure(code, message string) error {
	return accessCertificateError{code: code, message: message}
}

// 登录前安装证书需要少量公开路径，扩展此处会影响未认证用户能访问的资源范围。
func publicAccessPath(path string) bool {
	switch path {
	case "/api/access/setup", "/api/access/certificate", "/api/access/ios-profile", "/api/access/qr", "/api/access/check":
		return true
	}
	return false
}

func (s *Server) registerAccessRoutes() {
	s.mux.HandleFunc("GET /setup/voice", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Frame-Options", "DENY")
		_, _ = w.Write(accessSetupHTML)
	})
	s.route("GET /api/access/setup", func(w http.ResponseWriter, r *http.Request) error {
		value, err := s.describeAccess(r)
		if err != nil {
			return err
		}
		writeJSON(w, 200, value)
		return nil
	})
	s.route("GET /api/access/check", func(w http.ResponseWriter, r *http.Request) error {
		writeJSON(w, 200, map[string]bool{"reachable": true})
		return nil
	})
	s.route("GET /api/access/certificate", s.downloadAccessCertificate)
	s.route("GET /api/access/ios-profile", s.downloadAccessProfile)
	s.route("GET /api/access/qr", s.accessQR)
}

func (s *Server) accessMode() string {
	v := s.accessOptions()
	if v.Mode == "disabled" {
		return "disabled"
	}
	if v.HTTPSURL == "" {
		return "unconfigured"
	}
	if v.Mode == "public_https" {
		return "public_https"
	}
	if v.Mode == "local_ca" || v.CertificateURL != "" {
		return "local_ca"
	}
	return "public_https"
}

func (s *Server) loadAccessCertificate(ctx context.Context) (*x509.Certificate, error) {
	if s.accessMode() != "local_ca" || s.accessOptions().CertificateURL == "" {
		return nil, certificateFailure("certificate_source_unconfigured", "本部署尚未配置公开根证书来源，请管理员完成安全访问设置。")
	}
	s.accessMu.Lock()
	defer s.accessMu.Unlock()
	now := time.Now()
	if cached := s.accessCertificate; cached != nil {
		ttl := time.Minute
		if cached.err != nil {
			ttl = 5 * time.Second
		}
		valid := cached.cert == nil || (!now.Before(cached.cert.NotBefore) && now.Before(cached.cert.NotAfter))
		if now.Sub(cached.checked) < ttl && valid {
			return cached.cert, cached.err
		}
	}
	cert, err := fetchAccessCertificate(ctx, s.accessOptions().CertificateURL)
	s.accessCertificate = &accessCertificateCache{checked: now, cert: cert, err: err}
	return cert, err
}

// 从配置指定的位置读取证书并检查内容，只有可用的证书资料才能用于安装引导。
func fetchAccessCertificate(ctx context.Context, source string) (*x509.Certificate, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return nil, errors.New("证书来源配置无效")
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	defer transport.CloseIdleConnections()
	client := &http.Client{Timeout: 3 * time.Second, Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		var dns *net.DNSError
		var network net.Error
		switch {
		case errors.As(err, &dns):
			return nil, certificateFailure("gateway_dns", "无法找到 HTTPS 网关。请管理员确认网关服务已启动，并与应用处于同一网络。")
		case errors.Is(err, syscall.ECONNREFUSED):
			return nil, certificateFailure("gateway_not_listening", "HTTPS 网关尚未启用证书分发接口。请管理员更新网关配置并重新部署。")
		case errors.As(err, &network) && network.Timeout():
			return nil, certificateFailure("gateway_timeout", "读取 HTTPS 网关的公开证书超时，请管理员检查网关连接。")
		default:
			return nil, certificateFailure("gateway_unreachable", "无法连接 HTTPS 网关的证书接口，请管理员检查网关状态。")
		}
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		if res.StatusCode == 404 {
			return nil, certificateFailure("certificate_missing", "HTTPS 网关尚未提供公开根证书。请管理员检查证书分发配置和证书存储。")
		}
		return nil, certificateFailure("certificate_http_error", fmt.Sprintf("HTTPS 证书接口返回 HTTP %d，请管理员检查网关状态。", res.StatusCode))
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 65537))
	if err != nil || len(raw) > 65536 || bytes.Contains(raw, []byte("PRIVATE KEY")) {
		return nil, certificateFailure("certificate_invalid", "HTTPS 网关返回的证书内容无效。")
	}
	der := raw
	if block, rest := pem.Decode(raw); block != nil {
		if block.Type != "CERTIFICATE" || len(bytes.TrimSpace(rest)) != 0 {
			return nil, certificateFailure("certificate_invalid", "证书来源必须提供单个公开 CA 根证书。")
		}
		der = block.Bytes
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil || !cert.IsCA || !cert.BasicConstraintsValid || cert.KeyUsage&x509.KeyUsageCertSign == 0 || cert.CheckSignatureFrom(cert) != nil {
		return nil, certificateFailure("certificate_invalid", "证书来源未返回有效的 CA 根证书。")
	}
	if time.Now().Before(cert.NotBefore) || time.Now().After(cert.NotAfter) {
		return nil, certificateFailure("certificate_expired", "本地 CA 根证书已过期或尚未生效，请管理员检查证书和服务器时间。")
	}
	return cert, nil
}

func accessOrigin(r *http.Request, httpsURL string) (string, error) {
	u, err := url.Parse("http://" + r.Host)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || strings.ContainsAny(r.Host, "\\\r\n") {
		return "", httpError{400, "访问主机无效"}
	}
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	host := r.Host
	// A desktop localhost entry must produce a QR that another device can reach.
	if scheme == "http" && (u.Hostname() == "localhost" || net.ParseIP(u.Hostname()).IsLoopback()) && httpsURL != "" {
		target, _ := url.Parse(httpsURL)
		if target != nil && target.Hostname() != "" && target.Hostname() != "localhost" && !net.ParseIP(target.Hostname()).IsLoopback() {
			host = target.Hostname()
			if u.Port() != "" {
				host = net.JoinHostPort(host, u.Port())
			}
		}
	}
	return (&url.URL{Scheme: scheme, Host: host}).String(), nil
}

// 综合访问模式、外部地址和证书状态，生成当前设备可以使用的引导信息。
func (s *Server) describeAccess(r *http.Request) (accessDescription, error) {
	v := accessDescription{Mode: s.accessMode(), HTTPSURL: s.accessOptions().HTTPSURL, QR: map[string]string{}}
	origin, err := accessOrigin(r, v.HTTPSURL)
	if err != nil {
		return v, err
	}
	v.SetupURL = origin + "/setup/voice"
	if phoneReachableOrigin(v.SetupURL) {
		v.QR["setup"] = origin + "/api/access/qr?target=setup"
	}
	if v.HTTPSURL != "" {
		v.QR["https"] = origin + "/api/access/qr?target=https"
	}
	switch v.Mode {
	case "disabled":
		v.Status = "disabled"
		v.Message = "本部署关闭了安全访问引导。"
	case "unconfigured":
		v.Status = "unconfigured"
		v.Message = "管理员尚未配置 HTTPS 入口。可启用内置局域网 HTTPS，或配置已有的受信任域名入口。"
	case "public_https":
		v.Status = "ready"
		v.Message = "本部署使用域名 HTTPS，请直接打开安全入口，无需安装本地根证书。"
		v.SetupURL = v.HTTPSURL + "/setup/voice"
	case "local_ca":
		if !phoneReachableOrigin(v.HTTPSURL) {
			v.Status = "local_only"
			v.Message = "当前 HTTPS 地址仅指向服务器本机。请管理员配置手机可达的局域网 IP 或域名，再使用扫码引导。"
			break
		}
		cert, e := s.loadAccessCertificate(r.Context())
		if e != nil {
			v.Status = "pending"
			v.Message = "本地 HTTPS 证书尚未就绪，请稍后刷新；管理员可在安全访问设置查看部署说明。"
			var problem accessCertificateError
			if errors.As(e, &problem) {
				v.Reason = problem.code
				v.Message = problem.message
			}
			break
		}
		fp := sha256.Sum256(cert.Raw)
		v.Status = "ready"
		v.Message = "公开根证书已就绪。安装并信任后，请单独检查 HTTPS 连接；证书可下载不代表 HTTPS 已通过。移动网页版暂未开放实时语音通话。"
		v.Certificate = &accessCertificateInfo{Fingerprint: strings.ToUpper(hex.EncodeToString(fp[:])), Subject: cert.Subject.CommonName, Expires: cert.NotAfter}
		v.CertificateURL = origin + "/api/access/certificate"
		v.IOSProfileURL = origin + "/api/access/ios-profile"
		v.QR["certificate"] = origin + "/api/access/qr?target=certificate"
		v.QR["ios_profile"] = origin + "/api/access/qr?target=ios_profile"
	}
	return v, nil
}

// 手机扫描二维码后会从自己的网络环境访问，不能把服务器的回环地址当作手机入口。
func phoneReachableOrigin(value string) bool {
	u, err := url.Parse(value)
	if err != nil || u.Hostname() == "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return false
	}
	ip := net.ParseIP(host)
	return ip == nil || (!ip.IsLoopback() && !ip.IsUnspecified())
}

func (s *Server) downloadAccessCertificate(w http.ResponseWriter, r *http.Request) error {
	cert, err := s.loadAccessCertificate(r.Context())
	if err != nil {
		return httpError{503, "本地 HTTPS 证书尚未就绪，请稍后重试。"}
	}
	w.Header().Set("Content-Type", "application/x-x509-ca-cert")
	w.Header().Set("Content-Disposition", `attachment; filename="partner-local-ca.crt"`)
	_, err = w.Write(cert.Raw)
	return err
}

func profileUUID(raw []byte, label string) string {
	hash := sha256.Sum256(append(append([]byte{}, raw...), []byte(label)...))
	hash[6] = (hash[6] & 15) | 80
	hash[8] = (hash[8] & 63) | 128
	return fmt.Sprintf("%x-%x-%x-%x-%x", hash[:4], hash[4:6], hash[6:8], hash[8:10], hash[10:16])
}

// 将证书封装成系统可识别的描述文件，供需要通过描述文件安装的设备使用。
func (s *Server) downloadAccessProfile(w http.ResponseWriter, r *http.Request) error {
	cert, err := s.loadAccessCertificate(r.Context())
	if err != nil {
		return httpError{503, "本地 HTTPS 证书尚未就绪，请稍后重试。"}
	}
	fp := sha256.Sum256(cert.Raw)
	identifier := "app.partner.localca." + hex.EncodeToString(fp[:8])
	w.Header().Set("Content-Type", "application/x-apple-aspen-config")
	w.Header().Set("Content-Disposition", `attachment; filename="partner-local-ca.mobileconfig"`)
	_, err = fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>PayloadType</key><string>Configuration</string>
<key>PayloadVersion</key><integer>1</integer>
<key>PayloadIdentifier</key><string>%s</string>
<key>PayloadUUID</key><string>%s</string>
<key>PayloadDisplayName</key><string>Partner 局域网 HTTPS</string>
<key>PayloadDescription</key><string>信任你自己的 Partner 部署。安装后请在证书信任设置中开启完全信任。</string>
<key>PayloadRemovalDisallowed</key><false/>
<key>PayloadContent</key><array><dict>
<key>PayloadType</key><string>com.apple.security.root</string>
<key>PayloadVersion</key><integer>1</integer>
<key>PayloadIdentifier</key><string>%s.root</string>
<key>PayloadUUID</key><string>%s</string>
<key>PayloadDisplayName</key><string>Partner 本地 CA 根证书</string>
<key>PayloadCertificateFileName</key><string>partner-local-ca.cer</string>
<key>PayloadContent</key><data>%s</data>
</dict></array></dict></plist>`, identifier, profileUUID(cert.Raw, "profile"), identifier, profileUUID(cert.Raw, "certificate"), base64.StdEncoding.EncodeToString(cert.Raw))
	return err
}

func (s *Server) accessQR(w http.ResponseWriter, r *http.Request) error {
	info, err := s.describeAccess(r)
	if err != nil {
		return err
	}
	target := ""
	switch r.URL.Query().Get("target") {
	case "setup":
		target = info.SetupURL
	case "https":
		if info.HTTPSURL != "" {
			target = info.HTTPSURL + "/"
		}
	case "certificate":
		target = info.CertificateURL
	case "ios_profile":
		target = info.IOSProfileURL
	default:
		return httpError{422, "二维码类型无效"}
	}
	if target == "" {
		return httpError{503, "此部署入口尚未就绪"}
	}
	raw, err := qrcode.Encode(target, qrcode.Medium, 320)
	if err != nil {
		return httpError{422, "入口地址过长，无法生成二维码"}
	}
	w.Header().Set("Content-Type", "image/png")
	_, err = w.Write(raw)
	return err
}
