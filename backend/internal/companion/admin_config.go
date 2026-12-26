package companion

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Deliberately outside RuntimeDocument, Settings, and model secret references.
// Only the deployment operator can configure the administrator.
type adminConfig struct {
	Username     string `json:"username"`
	Password     string `json:"password,omitempty"`
	PasswordHash string `json:"password_hash,omitempty"`
}

// 解析部署提供的管理账号与密码来源，避免把账号初始化变成面向公网的首次访问操作。
func configuredAdmin(file *adminConfig) adminConfig {
	env := adminConfig{
		Username:     os.Getenv("PARTNER_ADMIN_USERNAME"),
		Password:     os.Getenv("PARTNER_ADMIN_PASSWORD"),
		PasswordHash: os.Getenv("PARTNER_ADMIN_PASSWORD_HASH"),
	}
	// Never mix a username from one source with a password from another.
	if env != (adminConfig{}) || file == nil {
		return env
	}
	return *file
}

func validateAdminPassword(password []byte) error {
	if n := utf8.RuneCount(password); n < 8 || n > 128 || !utf8.Valid(password) ||
		strings.TrimSpace(string(password)) == "" || strings.ContainsAny(string(password), "\r\n\x00") {
		return errors.New("管理员密码应为 8 至 128 个字符，不能全为空白或包含换行")
	}
	return nil
}

// Fixed parameters, matching adminHash. Never derive memory or CPU limits from input.
const adminHashPrefix = "$argon2id$v=19$m=65536,t=3,p=1$"

// HashAdminPassword 用于离线生成可保存的密码摘要，校验时从中读取对应的算法参数。
func HashAdminPassword(password []byte) (string, error) {
	if err := validateAdminPassword(password); err != nil {
		return "", err
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	return adminHashPrefix + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(adminHash(password, salt)), nil
}

func parseAdminHash(value string) ([]byte, []byte, error) {
	invalid := errors.New("管理员密码哈希格式无效，请用 hash-admin-password 生成，并在配置文件中用单引号包围")
	encoded, ok := strings.CutPrefix(value, adminHashPrefix)
	left, right, found := strings.Cut(encoded, "$")
	if !ok || !found || len(left) != 22 || len(right) != 43 {
		return nil, nil, invalid
	}
	b64 := base64.RawStdEncoding.Strict()
	salt, err := b64.DecodeString(left)
	if err != nil || len(salt) != 16 {
		return nil, nil, invalid
	}
	hash, err := b64.DecodeString(right)
	if err != nil || len(hash) != 32 {
		return nil, nil, invalid
	}
	return salt, hash, nil
}

func (a adminConfig) validate(clientToken string) error {
	if a == (adminConfig{}) {
		return nil
	}
	if a.Username == "" || utf8.RuneCountInString(a.Username) > 64 || !utf8.ValidString(a.Username) ||
		strings.IndexFunc(a.Username, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) >= 0 {
		return errors.New("请配置 1 至 64 个字符的管理员账号，不能含空白或控制字符")
	}
	if (a.Password == "") == (a.PasswordHash == "") {
		return errors.New("请同时配置管理员账号和密码。密码与密码哈希只能填写一项")
	}
	if a.PasswordHash != "" {
		_, _, err := parseAdminHash(a.PasswordHash)
		return err
	}
	if err := validateAdminPassword([]byte(a.Password)); err != nil {
		return err
	}
	if strings.EqualFold(a.Username, a.Password) || a.Password == clientToken {
		return errors.New("管理员密码不能与账号或客户端令牌相同")
	}
	return nil
}

// SyncAdminAccount runs before the HTTP listener starts. An unchanged deployment
// must keep its sessions, failed-attempt counter, and cooldown across restarts.
// SyncAdminAccount 在启动时将部署中的管理员配置与数据库状态对齐，处理已有账号的凭据变更。
func (m *ConfigManager) SyncAdminAccount(ctx context.Context, store *Store) error {
	m.mu.RLock()
	account := configuredAdmin(m.document.Admin)
	token := m.active.AccessToken
	m.mu.RUnlock()
	return store.syncAdminAccount(ctx, account, token)
}

func (s *Store) syncAdminAccount(ctx context.Context, a adminConfig, token string) error {
	if err := a.validate(token); err != nil {
		return err
	}
	return s.transaction(ctx, func(tx *sql.Tx) error {
		// Serialize provisioning across replicas, including the first insert.
		if _, err := tx.ExecContext(ctx, "LOCK TABLE admin_account IN EXCLUSIVE MODE"); err != nil {
			return err
		}
		var username string
		var salt, hash []byte
		var managed bool
		err := tx.QueryRowContext(ctx, "SELECT username,salt,argon2id_v1,config_managed FROM admin_account WHERE singleton").Scan(&username, &salt, &hash, &managed)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if a == (adminConfig{}) {
			// Keep accounts predating file configuration until the operator opts in.
			if !managed {
				return nil
			}
			if _, err = tx.ExecContext(ctx, "DELETE FROM admin_account WHERE singleton"); err != nil {
				return err
			}
		} else {
			same := false
			if a.PasswordHash != "" {
				newSalt, newHash, err := parseAdminHash(a.PasswordHash)
				if err != nil {
					return err
				}
				for _, disallowed := range []string{a.Username, token} {
					if disallowed != "" && subtle.ConstantTimeCompare(adminHash([]byte(disallowed), newSalt), newHash) == 1 {
						return errors.New("管理员密码不能与账号或客户端令牌相同")
					}
				}
				same = username == a.Username && subtle.ConstantTimeCompare(hash, newHash) == 1 && subtle.ConstantTimeCompare(salt, newSalt) == 1
				salt, hash = newSalt, newHash
			} else {
				same = username == a.Username && subtle.ConstantTimeCompare(hash, adminHash([]byte(a.Password), salt)) == 1
				if !same {
					salt = make([]byte, 16)
					if _, err = rand.Read(salt); err != nil {
						return err
					}
					hash = adminHash([]byte(a.Password), salt)
				}
			}
			if same {
				if !managed {
					_, err = tx.ExecContext(ctx, "UPDATE admin_account SET config_managed=true WHERE singleton")
				}
				return err
			}
			if _, err = tx.ExecContext(ctx, `INSERT INTO admin_account(username,salt,argon2id_v1,config_managed)
				VALUES($1,$2,$3,true) ON CONFLICT(singleton) DO UPDATE SET username=EXCLUDED.username,
				salt=EXCLUDED.salt,argon2id_v1=EXCLUDED.argon2id_v1,config_managed=true,
				failures=0,last_failure=NULL,retry_at=NULL`, a.Username, salt, hash); err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx, "DELETE FROM auth_sessions WHERE kind IN ('admin','bridge')")
		return err
	})
}
