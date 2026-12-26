package companion

import (
	"net/http"
	"path/filepath"
	"strings"
)

// Desktop and admin have independent assets. Retired mobile paths never serve stale bundles.
// 处理前端静态资源和单页应用路由回退，刷新子页面时仍能加载对应前端入口。
func frontendHandler(config Config) http.Handler {
	desktop := http.FileServer(http.Dir(config.FrontendDir))
	admin := http.StripPrefix("/admin/", http.FileServer(http.Dir(config.AdminDir)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			writeJSON(w, http.StatusNotFound, map[string]string{"detail": "接口不存在。"})
			return
		}
		if r.URL.Path == "/admin" || strings.HasPrefix(r.URL.Path, "/admin/") {
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
			w.Header().Set("Referrer-Policy", "no-referrer")
			if config.AdminDir == "" {
				http.NotFound(w, r)
				return
			}
			if r.URL.Path == "/admin" {
				target := *r.URL
				target.Path = "/admin/"
				http.Redirect(w, r, target.String(), http.StatusTemporaryRedirect)
				return
			}
			if r.URL.Path == "/admin/" {
				http.ServeFile(w, r, filepath.Join(config.AdminDir, "index.html"))
				return
			}
			admin.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == "/client" || strings.HasPrefix(r.URL.Path, "/client/") {
			http.Error(w, "移动网页已退役，请使用 Android 原生客户端或 PC 网页。", http.StatusGone)
			return
		}

		switch strings.TrimSuffix(r.URL.Path, "/") {
		case "/settings", "/usage", "/agenda", "/memories":
			http.ServeFile(w, r, filepath.Join(config.FrontendDir, "index.html"))
		default:
			desktop.ServeHTTP(w, r)
		}
	})
}
