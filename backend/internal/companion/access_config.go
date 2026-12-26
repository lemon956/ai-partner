package companion

import (
	"errors"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// Public onboarding data is separate from credentials and model configuration.
// AccessOptions 定义用户能访问的外部入口及证书来源，和后端进程实际绑定的监听地址分开配置。
type AccessOptions struct {
	Mode           string `json:"mode"`
	HTTPSURL       string `json:"https_url"`
	CertificateURL string `json:"certificate_url"`
}

func (v *AccessOptions) Validate() error {
	if v.Mode == "" {
		v.Mode = "auto"
	}
	if v.Mode != "auto" && v.Mode != "local_ca" && v.Mode != "public_https" && v.Mode != "disabled" {
		return errors.New("安全访问模式须为 auto、local_ca、public_https 或 disabled")
	}
	v.HTTPSURL = strings.TrimRight(strings.TrimSpace(v.HTTPSURL), "/")
	if v.HTTPSURL != "" {
		u, e := url.Parse(v.HTTPSURL)
		if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || len(v.HTTPSURL) > 512 || u.Hostname() == "0.0.0.0" || u.Hostname() == "::" {
			return errors.New("HTTPS 入口须为不含路径、凭据或参数的有效 HTTPS 根地址")
		}
		if u.Port() != "" {
			p, e := strconv.Atoi(u.Port())
			if e != nil || p < 1 || p > 65535 {
				return errors.New("HTTPS 入口端口无效")
			}
		}
	}
	v.CertificateURL = strings.TrimSpace(v.CertificateURL)
	if v.CertificateURL != "" {
		u, e := url.Parse(v.CertificateURL)
		if e != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || len(v.CertificateURL) > 1024 {
			return errors.New("证书来源须为不含凭据和参数的 HTTP(S) 地址")
		}
	}
	return nil
}

func effectiveAccess(v AccessOptions) AccessOptions {
	if v.Mode == "" {
		v.Mode = "auto"
	}
	for name, target := range map[string]*string{"PARTNER_ACCESS_MODE": &v.Mode, "PARTNER_PUBLIC_URL": &v.HTTPSURL, "PARTNER_CERTIFICATE_URL": &v.CertificateURL} {
		if value := os.Getenv(name); value != "" {
			*target = value
		}
	}
	// The bundled gateway supplies deployment defaults. YAML/admin values take precedence.
	if host := os.Getenv("PARTNER_BUILTIN_HTTPS_HOST"); host != "" && v.Mode != "disabled" {
		port := os.Getenv("PARTNER_BUILTIN_HTTPS_PORT")
		if port == "" {
			port = "8443"
		}
		builtinURL := "https://" + net.JoinHostPort(host, port)
		if v.HTTPSURL == "" {
			v.HTTPSURL = builtinURL
		}
		if v.CertificateURL == "" && v.Mode != "public_https" && (v.HTTPSURL == builtinURL || v.Mode == "local_ca") {
			v.CertificateURL = "http://https:8080/root.crt"
		}
	}
	return v
}
