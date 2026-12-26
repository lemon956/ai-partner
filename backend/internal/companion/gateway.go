package companion

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// GatewayOptions 描述网关对外提供的地址和转发方式，和应用内部监听端口分别校验。
type GatewayOptions struct {
	Mode         string `json:"mode"`
	Host         string `json:"host"`
	Upstream     string `json:"upstream"`
	HTTPPort     int    `json:"http_port"`
	HTTPSPort    int    `json:"https_port"`
	RedirectHTTP bool   `json:"redirect_http"`
}

func gatewayPort(name string, fallback int) int {
	v, err := strconv.Atoi(os.Getenv(name))
	if err != nil || v < 1 || v > 65535 {
		return fallback
	}
	return v
}
func validGatewayHost(host string) bool {
	if host == "" || len(host) > 253 || strings.ContainsAny(host, "\r\n\t /\\{}#$`\"'@?*") {
		return false
	}
	if ip := net.ParseIP(host); ip != nil {
		return !ip.IsUnspecified() && !ip.IsMulticast()
	}
	for _, label := range strings.Split(host, ".") {
		if len(label) < 1 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, r := range label {
			if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
				return false
			}
		}
	}
	return true
}
func (g *GatewayOptions) Validate() error {
	if g.Mode == "" {
		g.Mode = "http"
	}
	if g.Upstream == "" {
		g.Upstream = "partner:8000"
	}
	if g.HTTPPort == 0 {
		g.HTTPPort = gatewayPort("PARTNER_GATEWAY_HTTP_PORT", 8080)
	}
	if g.HTTPSPort == 0 {
		g.HTTPSPort = gatewayPort("PARTNER_GATEWAY_HTTPS_PORT", 9443)
	}
	g.Host = strings.ToLower(strings.TrimSpace(g.Host))
	g.Upstream = strings.ToLower(strings.TrimSpace(g.Upstream))
	if g.Mode != "http" && g.Mode != "local_ca" && g.Mode != "public_https" {
		return errors.New("网关模式须为 HTTP、本地证书或域名 HTTPS")
	}
	if g.Host != "" && !validGatewayHost(g.Host) {
		return errors.New("网关主机须为有效域名或 IP，不含协议、端口或路径")
	}
	if g.Mode != "http" && g.Host == "" {
		return errors.New("HTTPS 网关需要填写域名或 IP")
	}
	if g.Mode == "public_https" && (net.ParseIP(g.Host) != nil || !strings.Contains(g.Host, ".") || strings.HasSuffix(g.Host, ".localhost") || strings.HasSuffix(g.Host, ".local")) {
		return errors.New("公有证书模式请填写可验证的公网域名")
	}
	host, port, err := net.SplitHostPort(g.Upstream)
	p, _ := strconv.Atoi(port)
	if err != nil || !validGatewayHost(host) || p < 1 || p > 65535 {
		return errors.New("转发目标须为主机:端口，例如 partner:8000")
	}
	if g.HTTPPort < 1 || g.HTTPPort > 65535 || g.HTTPSPort < 1 || g.HTTPSPort > 65535 || g.HTTPPort == g.HTTPSPort {
		return errors.New("网关对外端口须为不同的 1–65535 端口")
	}
	return nil
}
func (g GatewayOptions) publicURL() string {
	if err := g.Validate(); err != nil {
		return ""
	}
	if g.Host == "" {
		return ""
	}
	scheme, port := "http", g.HTTPPort
	if g.Mode != "http" {
		scheme, port = "https", g.HTTPSPort
	}
	host := net.JoinHostPort(g.Host, strconv.Itoa(port))
	if scheme == "http" && port == 80 || scheme == "https" && port == 443 {
		host = g.Host
		if strings.Contains(host, ":") {
			host = "[" + host + "]"
		}
	}
	return scheme + "://" + host
}
func gatewayAdminURL() string {
	u, err := url.Parse(os.Getenv("PARTNER_GATEWAY_ADMIN_URL"))
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return ""
	}
	return strings.TrimRight(u.String(), "/")
}

// 预览与实际应用共用相同的配置渲染逻辑，便于管理员在生效前检查转发目标。
func renderGateway(g GatewayOptions) (string, error) {
	if err := g.Validate(); err != nil {
		return "", err
	}
	origin := gatewayAdminURL()
	if origin == "" {
		origin = "http://gateway:2019"
	}
	// All inserted site/upstream tokens are validated; the admin origin is deployment-only.
	var b strings.Builder
	fmt.Fprintf(&b, "{\n admin :2019 {\n  origins %s\n  enforce_origin\n }\n auto_https disable_redirects\n skip_install_trust\n}\n\n", origin)
	b.WriteString("http://:8080 {\n handle /root.crt {\n  root * /data/caddy/pki/authorities/local\n  file_server\n }\n handle {\n  respond 404\n }\n}\n\n")
	siteHost := g.Host
	if strings.Contains(siteHost, ":") {
		siteHost = "[" + siteHost + "]"
	}
	proxy := fmt.Sprintf("reverse_proxy %s {\n  flush_interval -1\n }", g.Upstream)
	if g.Mode == "http" {
		fmt.Fprintf(&b, "http://%s:80 {\n %s\n}\n", siteHost, proxy)
		return b.String(), nil
	}
	if g.RedirectHTTP {
		fmt.Fprintf(&b, "http://%s:80 {\n redir %s{uri} 308\n}\n", siteHost, g.publicURL())
	} else {
		fmt.Fprintf(&b, "http://%s:80 {\n %s\n}\n", siteHost, proxy)
	}
	fmt.Fprintf(&b, "https://%s:443 {\n", siteHost)
	if g.Mode == "local_ca" {
		b.WriteString(" tls internal\n")
	}
	fmt.Fprintf(&b, " %s\n}\n", proxy)
	return b.String(), nil
}

type gatewayReceipt struct {
	Options   GatewayOptions `json:"options"`
	AppliedAt string         `json:"applied_at"`
	Hash      string         `json:"hash"`
}

func readGatewayReceipt(path string) *gatewayReceipt {
	data, err := os.ReadFile(path + ".gateway.json")
	if err != nil || len(data) > 8192 {
		return nil
	}
	var v gatewayReceipt
	if json.Unmarshal(data, &v) != nil {
		return nil
	}
	config, err := renderGateway(v.Options)
	if err != nil || digest([]byte(config)) != v.Hash {
		return nil
	}
	return &v
}
func (s *Server) gatewayReceipt() *gatewayReceipt {
	if s.Manager == nil {
		return nil
	}
	return readGatewayReceipt(s.Manager.path)
}
func gatewayAccess(receipt *gatewayReceipt) AccessOptions {
	g := receipt.Options
	if g.Mode == "http" {
		return AccessOptions{Mode: "disabled"}
	}
	v := AccessOptions{Mode: g.Mode, HTTPSURL: g.publicURL()}
	if g.Mode == "local_ca" {
		v.CertificateURL = "http://gateway:8080/root.crt"
	}
	return v
}
func managedAccessAllowed(mode string) bool {
	if mode != "auto" {
		return false
	}
	if v := os.Getenv("PARTNER_ACCESS_MODE"); v != "" && v != "auto" {
		return false
	}
	return os.Getenv("PARTNER_PUBLIC_URL") == "" && os.Getenv("PARTNER_CERTIFICATE_URL") == ""
}
func (s *Server) accessOptions() AccessOptions {
	if s.Manager != nil && !managedAccessAllowed(s.Manager.Snapshot().Runtime.Server.Access.Mode) {
		return s.Config.Access
	}
	if receipt := s.gatewayReceipt(); receipt != nil {
		return gatewayAccess(receipt)
	}
	return s.Config.Access
}
func gatewayRequest(ctx context.Context, method, path, contentType string, body []byte) ([]byte, error) {
	base := gatewayAdminURL()
	if base == "" {
		return nil, errors.New("managed gateway is not configured")
	}
	req, err := http.NewRequestWithContext(ctx, method, base+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Origin", base)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, errors.New("gateway rejected request")
	}
	return data, nil
}
func (s *Server) registerGatewayRoutes() {
	s.route("GET /api/admin/gateway", s.gatewayStatusAPI)
	s.route("POST /api/admin/gateway/preview", s.gatewayPreviewAPI)
	s.route("POST /api/admin/gateway/apply", s.gatewayApplyAPI)
	s.route("POST /api/admin/gateway/bundle", s.gatewayBundleAPI)
}
func (s *Server) gatewayStatusAPI(w http.ResponseWriter, r *http.Request) error {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	ready := false
	if gatewayAdminURL() != "" {
		data, err := gatewayRequest(ctx, "GET", "/config/", "", nil)
		ready = err == nil && json.Valid(data)
	}
	writeJSON(w, 200, map[string]any{"configured": gatewayAdminURL() != "", "reachable": ready, "http_port": gatewayPort("PARTNER_GATEWAY_HTTP_PORT", 8080), "https_port": gatewayPort("PARTNER_GATEWAY_HTTPS_PORT", 9443), "applied": s.gatewayReceipt()})
	return nil
}
func (s *Server) gatewayPreviewAPI(w http.ResponseWriter, r *http.Request) error {
	var g GatewayOptions
	if err := readInput(w, r, &g); err != nil {
		return err
	}
	config, err := renderGateway(g)
	if err != nil {
		return httpError{422, err.Error()}
	}
	writeJSON(w, 200, map[string]string{"caddyfile": config, "public_url": g.publicURL(), "hash": digest([]byte(config))})
	return nil
}

// 应用网关设置时区分配置请求与执行回执，只有实际执行得到的状态才能用于展示部署结果。
func (s *Server) gatewayApplyAPI(w http.ResponseWriter, r *http.Request) error {
	if s.Manager == nil {
		return httpError{503, "请先启用文件配置管理。"}
	}
	var input struct {
		Revision string `json:"revision"`
	}
	if err := readInput(w, r, &input); err != nil {
		return err
	}
	s.gatewayMu.Lock()
	defer s.gatewayMu.Unlock()
	snapshot := s.Manager.Snapshot()
	if snapshot.Revision != input.Revision || snapshot.ExternalChanges {
		return httpError{409, "配置已变化，请同步并保存网关设置后再发布。"}
	}
	g := snapshot.Runtime.Server.Gateway
	if !managedAccessAllowed(snapshot.Runtime.Server.Access.Mode) {
		return httpError{422, "请将设备引导设为自动；若入口由 PARTNER_ACCESS_MODE / PARTNER_PUBLIC_URL / PARTNER_CERTIFICATE_URL 固定，请先在部署环境解除覆盖。"}
	}
	config, err := renderGateway(g)
	if err != nil {
		return httpError{422, err.Error()}
	}
	if g.HTTPPort != gatewayPort("PARTNER_GATEWAY_HTTP_PORT", 8080) || g.HTTPSPort != gatewayPort("PARTNER_GATEWAY_HTTPS_PORT", 9443) {
		return httpError{409, "对外端口与部署映射不同，请先按部署文件更新网关端口，再发布。"}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	previous, err := gatewayRequest(ctx, "GET", "/config/", "", nil)
	if err != nil {
		return httpError{503, "尚未连接内置网关。请先按页面命令启动 gateway 服务，再重试。"}
	}
	if !json.Valid(previous) {
		return httpError{502, "网关未返回有效配置，已停止发布。"}
	}
	if _, err = gatewayRequest(ctx, "POST", "/load", "text/caddyfile", []byte(config)); err != nil {
		rollback, cancelRollback := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancelRollback()
		if _, rollbackErr := gatewayRequest(rollback, "POST", "/load", "application/json", previous); rollbackErr != nil {
			return httpError{502, "网关发布结果未确认，恢复请求也未完成，请检查网关实际状态。"}
		}
		return httpError{502, "网关发布失败，已恢复原配置。请检查域名、端口和转发目标。"}
	}
	receipt := gatewayReceipt{Options: g, AppliedAt: stamp(time.Now()), Hash: digest([]byte(config))}
	if err = atomicConfigWrite(s.Manager.path+".gateway.json", mustJSON(receipt)); err != nil {
		rollback, cancelRollback := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancelRollback()
		if _, rollbackErr := gatewayRequest(rollback, "POST", "/load", "application/json", previous); rollbackErr != nil {
			return httpError{500, "网关已应用，但发布记录写入失败且回滚未完成，请检查网关实际状态。"}
		}
		return httpError{500, "发布记录写入失败，网关已恢复原配置。"}
	}
	s.accessMu.Lock()
	s.accessCertificate = nil
	s.accessMu.Unlock()
	writeJSON(w, 200, map[string]any{"applied": receipt, "public_url": g.publicURL(), "message": "网关配置已发布；HTTPS 证书和外部访问仍需检查。"})
	return nil
}
func (s *Server) gatewayBundleAPI(w http.ResponseWriter, r *http.Request) error {
	var g GatewayOptions
	if err := readInput(w, r, &g); err != nil {
		return err
	}
	config, err := renderGateway(g)
	if err != nil {
		return httpError{422, err.Error()}
	}
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	files := []struct{ name, content string }{{"Caddyfile", config}, {"gateway.env", fmt.Sprintf("PARTNER_GATEWAY_HTTP_PORT=%d\nPARTNER_GATEWAY_HTTPS_PORT=%d\n", g.HTTPPort, g.HTTPSPort)}, {"README.txt", "在项目根目录合并 gateway.env 到部署环境，保留原有密钥配置。\n运行 sudo docker compose --profile gateway up -d --build partner gateway\n随后在后台保存并发布网关配置。Caddyfile 可用于独立部署参考。\n仅发布网关端口 80/443 的映射，不发布管理端口 2019 或证书内网端口 8080。\n公网域名证书需要 DNS 和证书验证流量可达。\n"}}
	for _, file := range files {
		entry, err := archive.Create(file.name)
		if err != nil {
			return err
		}
		if _, err = io.WriteString(entry, file.content); err != nil {
			return err
		}
	}
	if err = archive.Close(); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="partner-gateway.zip"`)
	_, err = w.Write(buffer.Bytes())
	return err
}
