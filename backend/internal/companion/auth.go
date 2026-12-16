package companion

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

const sessionCookie = "partner_session"
const adminSessionCookie = "partner_admin_session"
const sessionLifetime = 30 * 24 * time.Hour

func (s *Server) ownerHash() string {
	return digest([]byte("partner-owner-session\x00" + s.Config.AccessToken))
}

func credential(r *http.Request) string {
	if header := r.Header.Get("Authorization"); header != "" {
		if !strings.HasPrefix(header, "Bearer ") {
			return ""
		}
		return strings.TrimPrefix(header, "Bearer ")
	}
	if r.Header.Get("X-Partner-Client") == "admin" {
		if cookie, err := r.Cookie(adminSessionCookie); err == nil {
			return cookie.Value
		}
		return ""
	}
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		return cookie.Value
	}
	return ""
}

func adminCredential(r *http.Request) string {
	if r.Header.Get("Authorization") != "" {
		return credential(r)
	}
	if cookie, err := r.Cookie(adminSessionCookie); err == nil {
		return cookie.Value
	}
	return credential(r)
}

func (s *Server) validAdminCredential(ctx context.Context, value string) (bool, error) {
	if s.Config.AccessToken != "" && subtle.ConstantTimeCompare([]byte(value), []byte(s.Config.AccessToken)) == 1 {
		return true, nil
	}
	if !strings.HasPrefix(value, "ps_") || len(value) != 67 {
		return false, nil
	}
	if s.Store == nil {
		return false, httpError{503, sessionStoreUnavailable}
	}
	work, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var valid bool
	err := s.Store.db.QueryRowContext(work, "SELECT EXISTS(SELECT 1 FROM auth_sessions WHERE token_hash=$1 AND owner_hash=$2 AND kind='admin' AND expires_at>now())", digest([]byte(value)), s.ownerHash()).Scan(&valid)
	return valid, err
}

const sessionStoreUnavailable = "登录状态暂时无法验证，数据库服务不可用。请稍后重试，无需重新输入访问令牌。"

func (s *Server) validCredential(ctx context.Context, value string) (bool, error) {
	if s.Config.AccessToken != "" && subtle.ConstantTimeCompare([]byte(value), []byte(s.Config.AccessToken)) == 1 {
		return true, nil
	}
	if !strings.HasPrefix(value, "ps_") || len(value) != 67 {
		return false, nil
	}
	if s.Store == nil {
		return false, httpError{503, sessionStoreUnavailable}
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var valid bool
	err := s.Store.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM auth_sessions WHERE token_hash=$1 AND owner_hash=$2 AND kind IN ('browser','device','admin') AND expires_at>now())", digest([]byte(value)), s.ownerHash()).Scan(&valid)
	if err != nil {
		return false, httpError{503, sessionStoreUnavailable}
	}
	return valid, nil
}

func (s *Server) localWithoutToken(r *http.Request) bool {
	peer, _, err := net.SplitHostPort(r.RemoteAddr)
	return s.Config.AccessToken == "" && err == nil && net.ParseIP(peer).IsLoopback()
}

func (s *Server) sessionCookie(w http.ResponseWriter, r *http.Request, value string, expires time.Time) {
	s.setSessionCookie(w, r, sessionCookie, value, expires)
}
func (s *Server) setSessionCookie(w http.ResponseWriter, r *http.Request, name, value string, expires time.Time) {
	age := int(time.Until(expires).Seconds())
	if value == "" {
		age = -1
		expires = time.Unix(1, 0)
	}
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/", HttpOnly: true, Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https", SameSite: http.SameSiteStrictMode, MaxAge: age, Expires: expires})
}

func newSessionToken(prefix string) (string, error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return prefix + hex.EncodeToString(raw[:]), nil
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) error {
	if s.Store == nil {
		return httpError{503, "登录存储暂不可用。"}
	}
	w.Header().Set("Cache-Control", "no-store")
	var input struct {
		Mode string `json:"mode"`
	}
	if err := readInput(w, r, &input); err != nil {
		return err
	}
	if input.Mode != "browser" && input.Mode != "device" && input.Mode != "admin" {
		return httpError{422, "请选择浏览器或设备登录方式。"}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	value := credential(r)
	if input.Mode == "admin" {
		value = adminCredential(r)
	}
	bridge := strings.HasPrefix(value, "pb_") && len(value) == 67
	if bridge && input.Mode == "admin" {
		return httpError{401, "客户端桥接凭据不能用于管理登录。"}
	}
	if !bridge && !s.localWithoutToken(r) {
		valid, err := s.validCredential(ctx, value)
		if input.Mode == "admin" {
			valid, err = s.validAdminCredential(ctx, value)
		}
		if err != nil {
			return err
		}
		if !valid {
			return httpError{401, "首次连接需要验证个人访问令牌；管理登录需要管理访问令牌。"}
		}
	}
	token, err := newSessionToken("ps_")
	if err != nil {
		return err
	}
	expires := time.Now().Add(sessionLifetime)
	err = s.Store.transaction(ctx, func(tx *sql.Tx) error {
		if bridge {
			result, err := tx.ExecContext(ctx, "DELETE FROM auth_sessions WHERE token_hash=$1 AND owner_hash=$2 AND kind='bridge' AND expires_at>now()", digest([]byte(value)), s.ownerHash())
			if err != nil {
				return err
			}
			n, err := result.RowsAffected()
			if err != nil {
				return err
			}
			if n != 1 {
				return httpError{401, "连接凭据已失效，请重新打开管理后台。"}
			}
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM auth_sessions WHERE expires_at<=now() OR owner_hash<>$1", s.ownerHash()); err != nil {
			return err
		}
		// Logging in again replaces this client's previous session, rather than accumulating cookies.
		if strings.HasPrefix(value, "ps_") {
			if _, err := tx.ExecContext(ctx, "DELETE FROM auth_sessions WHERE token_hash=$1 AND kind=$2", digest([]byte(value)), input.Mode); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO auth_sessions(token_hash,owner_hash,kind,expires_at) VALUES($1,$2,$3,$4)", digest([]byte(token)), s.ownerHash(), input.Mode, expires)
		return err
	})
	if err != nil {
		var known httpError
		if errors.As(err, &known) {
			return err
		}
		return httpError{503, sessionStoreUnavailable}
	}
	result := map[string]any{"authenticated": true, "expires_at": stamp(expires)}
	if input.Mode == "admin" {
		s.setSessionCookie(w, r, adminSessionCookie, token, expires)
	} else if input.Mode == "browser" {
		s.sessionCookie(w, r, token, expires)
	} else {
		result["token"] = token
	}
	writeJSON(w, 200, result)
	return nil
}

func (s *Server) adminLogin(w http.ResponseWriter, r *http.Request) error {
	// The separate endpoint cannot be used to issue a client session by accident.
	var input struct {
		Mode string `json:"mode"`
	}
	if err := readInput(w, r, &input); err != nil {
		return err
	}
	if input.Mode != "admin" {
		return httpError{422, "请选择管理登录"}
	}
	r.Body = io.NopCloser(strings.NewReader(`{"mode":"admin"}`))
	r.ContentLength = int64(len(`{"mode":"admin"}`))
	return s.login(w, r)
}

func (s *Server) adminLogout(w http.ResponseWriter, r *http.Request) error {
	value := adminCredential(r)
	if strings.HasPrefix(value, "ps_") && s.Store != nil {
		if _, err := s.Store.db.ExecContext(r.Context(), "DELETE FROM auth_sessions WHERE token_hash=$1 AND owner_hash=$2 AND kind='admin'", digest([]byte(value)), s.ownerHash()); err != nil {
			return err
		}
	}
	s.setSessionCookie(w, r, adminSessionCookie, "", time.Time{})
	w.WriteHeader(204)
	return nil
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Cache-Control", "no-store")
	values := []string{credential(r)}
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		values = append(values, cookie.Value)
	}
	for _, value := range values {
		if strings.HasPrefix(value, "ps_") && s.Store != nil {
			if _, err := s.Store.db.ExecContext(r.Context(), "DELETE FROM auth_sessions WHERE token_hash=$1 AND owner_hash=$2", digest([]byte(value)), s.ownerHash()); err != nil {
				return err
			}
		}
	}
	s.sessionCookie(w, r, "", time.Time{})
	w.WriteHeader(204)
	return nil
}

func (s *Server) bridgeLogin(w http.ResponseWriter, r *http.Request) error {
	token, err := newSessionToken("pb_")
	if err != nil {
		return err
	}
	_, err = s.Store.db.ExecContext(r.Context(), "INSERT INTO auth_sessions(token_hash,owner_hash,kind,expires_at) VALUES($1,$2,'bridge',now()+interval '60 seconds')", digest([]byte(token)), s.ownerHash())
	if err != nil {
		return err
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, map[string]string{"ticket": token})
	return nil
}
