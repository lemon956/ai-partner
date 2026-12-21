package companion

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/argon2"
)

// This singleton belongs to the deployment, not the model catalog or exported YAML.
// Keep password format parameters fixed for v1 and version any future changes.
const adminAccountSchema = `CREATE TABLE IF NOT EXISTS admin_account (
	singleton BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (singleton),
	username TEXT NOT NULL,
	salt BYTEA NOT NULL CHECK (octet_length(salt)=16),
	argon2id_v1 BYTEA NOT NULL CHECK (octet_length(argon2id_v1)=32),
	failures INTEGER NOT NULL DEFAULT 0,
	last_failure TIMESTAMPTZ,
	retry_at TIMESTAMPTZ
)`

const adminLifetime = 12 * time.Hour

func adminHash(password, salt []byte) []byte {
	return argon2.IDKey(password, salt, 3, 64*1024, 1, 32)
}

// SetAdminAccount is only called from the operator CLI. Never allow the first
// visitor (or an existing client access token) to claim a new installation.
func (s *Store) SetAdminAccount(ctx context.Context, username string, password []byte) error {
	if username == "" || utf8.RuneCountInString(username) > 64 || !utf8.ValidString(username) ||
		strings.IndexFunc(username, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) >= 0 {
		return errors.New("管理员账号需要 1 至 64 个字符，不能含空白或控制字符")
	}
	if n := utf8.RuneCount(password); n < 15 || n > 128 || !utf8.Valid(password) || len(strings.TrimSpace(string(password))) == 0 || strings.EqualFold(username, string(password)) {
		return errors.New("请使用 15 至 128 个字符的独立密码，不能与账号相同或全为空格")
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	hash := adminHash(password, salt)
	return s.transaction(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO admin_account(username,salt,argon2id_v1) VALUES($1,$2,$3)
			ON CONFLICT(singleton) DO UPDATE SET username=EXCLUDED.username, salt=EXCLUDED.salt,
			argon2id_v1=EXCLUDED.argon2id_v1, failures=0,last_failure=NULL,retry_at=NULL`, username, salt, hash); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "DELETE FROM auth_sessions WHERE kind IN ('admin','bridge')")
		return err
	})
}

func adminTransportAllowed(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	peer, _, err := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(peer)
	if err != nil || (!ip.IsPrivate() && !ip.IsLoopback()) {
		return false
	}
	// Caddy and Nginx must overwrite this header. Never trust it on the public listener.
	if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
		return proto == "https"
	}
	host := (&url.URL{Host: r.Host}).Hostname()
	return host == "localhost" || net.ParseIP(host).IsLoopback()
}

func (s *Server) adminStatus(w http.ResponseWriter, r *http.Request) error {
	if s.Store == nil {
		return httpError{503, sessionStoreUnavailable}
	}
	var configured bool
	if err := s.Store.db.QueryRowContext(r.Context(), "SELECT EXISTS(SELECT 1 FROM admin_account)").Scan(&configured); err != nil {
		return httpError{503, sessionStoreUnavailable}
	}
	valid, err := s.validAdminCredential(r.Context(), adminCredential(r))
	if err != nil {
		return httpError{503, sessionStoreUnavailable}
	}
	writeJSON(w, 200, map[string]bool{"configured": configured, "authenticated": configured && valid})
	return nil
}

func adminSlowDown(w http.ResponseWriter, seconds int) error {
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	return httpError{429, "登录尝试过于频繁，请在 " + strconv.Itoa(seconds) + " 秒后重试。"}
}

func (s *Server) adminLogin(w http.ResponseWriter, r *http.Request) error {
	if s.Store == nil {
		return httpError{503, sessionStoreUnavailable}
	}
	if r.Header.Get("Authorization") != "" {
		return httpError{401, "请使用管理员账号和密码登录。"}
	}
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if err := readInput(w, r, &input); err != nil {
		return err
	}
	invalid := httpError{401, "账号或密码不正确。"}
	if strings.TrimSpace(input.Username) == "" || input.Password == "" || utf8.RuneCountInString(input.Password) > 128 {
		return invalid
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	tx, err := s.Store.db.BeginTx(ctx, nil)
	if err != nil {
		return httpError{503, sessionStoreUnavailable}
	}
	defer tx.Rollback()
	var username string
	var salt, expected []byte
	var failures, wait int
	// One concurrent hash for the whole account across replicas. The counter
	// covers invalid usernames too, and cannot be reset by rotating source IPs.
	err = tx.QueryRowContext(ctx, `SELECT username,salt,argon2id_v1,
		CASE WHEN last_failure < now()-interval '30 minutes' THEN 0 ELSE failures END,
		GREATEST(0,ceil(extract(epoch from retry_at-now())))::int
		FROM admin_account WHERE singleton FOR UPDATE NOWAIT`).Scan(&username, &salt, &expected, &failures, &wait)
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return httpError{409, "请先在部署主机上设置管理员账号。"}
	case errors.As(err, &pgErr) && pgErr.Code == "55P03":
		return adminSlowDown(w, 1)
	case err != nil:
		return httpError{503, sessionStoreUnavailable}
	case wait > 0:
		return adminSlowDown(w, wait)
	}
	match := subtle.ConstantTimeCompare(adminHash([]byte(input.Password), salt), expected)
	if match != 1 || strings.TrimSpace(input.Username) != username {
		failures = min(10, failures+1)
		if failures >= 5 {
			wait = min(900, 30<<(failures-5))
		}
		_, err = tx.ExecContext(ctx, `UPDATE admin_account SET failures=$1,last_failure=clock_timestamp(),retry_at=clock_timestamp()+$2*interval '1 second' WHERE singleton`, failures, wait)
		if err != nil || tx.Commit() != nil {
			return httpError{503, sessionStoreUnavailable}
		}
		if wait > 0 {
			return adminSlowDown(w, wait)
		}
		return invalid
	}
	token, err := newSessionToken("pa_")
	if err != nil {
		return err
	}
	expires := time.Now().Add(adminLifetime)
	if _, err = tx.ExecContext(ctx, "UPDATE admin_account SET failures=0,last_failure=NULL,retry_at=NULL WHERE singleton"); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM auth_sessions WHERE kind='admin' AND (expires_at<=now() OR token_hash=$1 OR owner_hash<>$2)`, digest([]byte(adminCredential(r))), s.ownerHash()); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO auth_sessions(token_hash,owner_hash,kind,expires_at) VALUES($1,$2,'admin',$3)`, digest([]byte(token)), s.ownerHash(), expires); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return httpError{503, sessionStoreUnavailable}
	}
	s.setSessionCookie(w, r, adminSessionCookie, token, expires)
	writeJSON(w, 200, map[string]bool{"authenticated": true})
	return nil
}
