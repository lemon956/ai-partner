package companion

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

type ServerOptions struct {
	Gateway        GatewayOptions `json:"gateway"`
	Access         AccessOptions  `json:"access"`
	Address        string         `json:"address"`
	FrontendDir    string         `json:"frontend_dir"`
	AdminDir       string         `json:"admin_dir"`
	AllowedOrigins []string       `json:"allowed_origins"`
}
type DatabaseOptions struct {
	URL         string `json:"url"`
	PasswordEnv string `json:"password_env"`
}
type SecurityOptions struct {
	AccessTokenEnv string `json:"access_token_env"`
}
type RuntimeDocument struct {
	Server   ServerOptions   `json:"server"`
	Database DatabaseOptions `json:"database"`
	Security SecurityOptions `json:"security"`
}

// FileDocument 对应磁盘文件的完整结构。运行参数、业务设置与密钥引用在加载时分别处理。
type FileDocument struct {
	Admin   *adminConfig `json:"admin,omitempty"`
	Version int          `json:"version"`
	RuntimeDocument
	Settings Settings          `json:"settings"`
	Secrets  map[string]string `json:"secrets,omitempty"`
}

func DefaultDocument(settings Settings) FileDocument {
	return FileDocument{Version: 1, Settings: settings, Secrets: map[string]string{}, RuntimeDocument: RuntimeDocument{
		Server:   ServerOptions{Address: "127.0.0.1:8000", FrontendDir: "frontend/dist", AdminDir: "admin/dist", AllowedOrigins: []string{"http://127.0.0.1:5173", "http://localhost:5173", "http://127.0.0.1:5175", "http://localhost:5175"}},
		Database: DatabaseOptions{URL: "postgresql://partner@127.0.0.1:5432/partner?sslmode=disable", PasswordEnv: "POSTGRES_PASSWORD"},
		Security: SecurityOptions{AccessTokenEnv: "PARTNER_ACCESS_TOKEN"},
	}}
}

func allowedSecret(name string) bool {
	return name == "PARTNER_ACCESS_TOKEN" || name == "POSTGRES_PASSWORD" || name == "PGPASSWORD" || keyReferencePattern.MatchString(name) || toolKeyPattern.MatchString(name) || billingKey.MatchString(name)
}

// Validate 在配置进入运行环境前检查跨字段约束，文件导入和后台保存应遵循同样的规则。
func (d *FileDocument) Validate() error {
	if d.Version != 1 {
		return errors.New("配置文件版本无效，当前只支持 version: 1")
	}
	d.Settings.Usage.Legacy = nil
	if err := d.Settings.Validate(); err != nil {
		return err
	}
	if err := d.Server.Access.Validate(); err != nil {
		return err
	}
	if err := d.Server.Gateway.Validate(); err != nil {
		return err
	}
	d.Server.Address = strings.TrimSpace(d.Server.Address)
	host, port, err := net.SplitHostPort(d.Server.Address)
	_ = host
	if err != nil {
		return errors.New("监听地址须采用 host:port 格式")
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		return errors.New("监听端口须为 1–65535")
	}
	if len(d.Server.AdminDir) > 4096 {
		return errors.New("管理后台目录长度无效")
	}
	if !validLength(strings.TrimSpace(d.Server.FrontendDir), 1, 4096) {
		return errors.New("前端文件目录无效")
	}
	if len(d.Server.AllowedOrigins) > 30 {
		return errors.New("允许的前端来源最多为 30 项")
	}
	if d.Server.AllowedOrigins == nil {
		d.Server.AllowedOrigins = []string{}
	}
	for i, origin := range d.Server.AllowedOrigins {
		origin = strings.TrimRight(strings.TrimSpace(origin), "/")
		parsed, err := url.Parse(origin)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" || parsed.Path != "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
			return errors.New("允许的前端来源须为完整的 HTTP(S) 来源地址")
		}
		d.Server.AllowedOrigins[i] = origin
	}
	parsed, err := url.Parse(d.Database.URL)
	if err != nil || (parsed.Scheme != "postgres" && parsed.Scheme != "postgresql") || parsed.Hostname() == "" {
		return errors.New("数据库地址须为 PostgreSQL 连接 URL")
	}
	if parsed.User != nil {
		if _, present := parsed.User.Password(); present {
			return errors.New("配置文件的数据库 URL 不应包含密码，请使用 secrets 或密码环境变量")
		}
	}
	for key := range parsed.Query() {
		if strings.EqualFold(key, "password") || strings.EqualFold(key, "sslpassword") || strings.EqualFold(key, "passfile") {
			return errors.New("数据库 URL 中的凭据请移至密钥配置")
		}
	}
	if d.Database.PasswordEnv != "POSTGRES_PASSWORD" && d.Database.PasswordEnv != "PGPASSWORD" {
		return errors.New("数据库密码引用须为 POSTGRES_PASSWORD 或 PGPASSWORD")
	}
	if d.Security.AccessTokenEnv != "PARTNER_ACCESS_TOKEN" {
		return errors.New("个人访问令牌引用须为 PARTNER_ACCESS_TOKEN")
	}
	if len(d.Secrets) > 64 {
		return errors.New("密钥配置最多为 64 项")
	}
	for name, value := range d.Secrets {
		if !allowedSecret(name) || len(value) > 8192 || strings.ContainsAny(value, "\r\n\x00") {
			return errors.New("密钥名称或内容格式无效")
		}
	}
	effective := effectiveRuntime(*d, "")
	if err := configuredAdmin(d.Admin).validate(effective.AccessToken); err != nil {
		return err
	}
	if err := effective.Access.Validate(); err != nil {
		return err
	}
	listenHost, _, listenErr := net.SplitHostPort(effective.ListenAddr)
	if listenErr != nil {
		return errors.New("实际监听地址格式无效，请检查环境覆盖项")
	}
	if effective.AccessToken == "" && listenHost != "localhost" && !net.ParseIP(listenHost).IsLoopback() {
		return errors.New("非回环监听需要配置个人访问令牌")
	}
	return nil
}

// decodeDocument 统一解析配置文件，避免管理后台与服务启动对同一份配置产生不同解释。
func decodeDocument(data []byte, initial Settings) (FileDocument, error) {
	if len(data) > 1<<20 {
		return FileDocument{}, errors.New("配置文件超过 1 MiB 上限")
	}
	var value any
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&value); err != nil {
		return FileDocument{}, errors.New("配置文件 YAML 格式错误，请检查缩进和重复字段")
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return FileDocument{}, errors.New("配置文件只允许一个 YAML 文档")
	}
	// Old deployments remain loadable; the removed mobile entry is not exported.
	if object, ok := value.(map[string]any); ok {
		if server, ok := object["server"].(map[string]any); ok {
			delete(server, "mobile_dir")
		}
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return FileDocument{}, errors.New("配置字段名称必须是字符串")
	}
	document := DefaultDocument(initial)
	if err := decodeObject(raw, &document); err != nil {
		return FileDocument{}, errors.New("配置文件存在未知字段或字段类型错误")
	}
	if err := document.Validate(); err != nil {
		return FileDocument{}, err
	}
	return document, nil
}

func encodeDocument(document FileDocument) ([]byte, error) {
	raw, err := json.Marshal(document)
	if err != nil {
		return nil, err
	}
	var object map[string]any
	if err := json.Unmarshal(raw, &object); err != nil {
		return nil, err
	}
	// 旧文件仍可读取，重新导出时省去由程序统一计算的窗口参数。
	if settings, ok := object["settings"].(map[string]any); ok {
		if memory, ok := settings["memory"].(map[string]any); ok {
			delete(memory, "extraction_interval")
			delete(memory, "history_messages")
		}
	}
	var output bytes.Buffer
	encoder := yaml.NewEncoder(&output)
	encoder.SetIndent(2)
	if err := encoder.Encode(object); err != nil {
		return nil, err
	}
	return output.Bytes(), encoder.Close()
}

func resolveSecret(document FileDocument, name string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return document.Secrets[name]
}

func secretEnvironmentOverride(document FileDocument, name string) string {
	if name == document.Database.PasswordEnv {
		if parsed, err := url.Parse(os.Getenv("PARTNER_DATABASE_URL")); err == nil && parsed.User != nil {
			if _, exists := parsed.User.Password(); exists {
				return "PARTNER_DATABASE_URL"
			}
		}
		if os.Getenv("PGPASSWORD") != "" {
			return "PGPASSWORD"
		}
	}
	if os.Getenv(name) != "" {
		return name
	}
	return ""
}

// effectiveRuntime 计算环境变量覆盖后的实际值，保留文件内的原始设置以便后续编辑。
func effectiveRuntime(document FileDocument, path string) Config {
	config := Config{DatabaseURL: document.Database.URL, DatabasePassword: resolveSecret(document, document.Database.PasswordEnv),
		Access:      effectiveAccess(document.Server.Access),
		AccessToken: resolveSecret(document, document.Security.AccessTokenEnv), ListenAddr: document.Server.Address,
		FrontendDir: document.Server.FrontendDir, AdminDir: document.Server.AdminDir, AllowedOrigins: append([]string{}, document.Server.AllowedOrigins...), ConfigFile: path}
	if value := os.Getenv("PGPASSWORD"); value != "" {
		config.DatabasePassword = value
	}
	for name, target := range map[string]*string{"PARTNER_DATABASE_URL": &config.DatabaseURL, "PARTNER_ADDR": &config.ListenAddr, "PARTNER_FRONTEND_DIR": &config.FrontendDir, "PARTNER_ADMIN_DIR": &config.AdminDir} {
		if value := os.Getenv(name); value != "" {
			*target = value
		}
	}
	if value := os.Getenv("PARTNER_ALLOWED_ORIGINS"); value != "" {
		config.AllowedOrigins = strings.Split(value, ",")
	}
	if parsed, err := url.Parse(config.DatabaseURL); err == nil && parsed.User != nil {
		if password, ok := parsed.User.Password(); ok {
			config.DatabasePassword = password
		}
	}
	return config
}

func LoadDeploymentConfig(path string) (Config, error) {
	document := DefaultDocument(DefaultSettings())
	data, err := os.ReadFile(path)
	if err == nil {
		document, err = decodeDocument(data, DefaultSettings())
	} else if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	if err != nil {
		return Config{}, err
	}
	return effectiveRuntime(document, path), nil
}

func digest(data []byte) string { value := sha256.Sum256(data); return hex.EncodeToString(value[:]) }

type ConfigConflictError struct{}

func (ConfigConflictError) Error() string {
	return "配置已被其他页面或文件修改，请先从文件重载后再保存。"
}

// ConfigManager 在内存中维护配置文档及其版本。读者获取快照，写者在锁内校验版本并替换文档。
type ConfigManager struct {
	mu           sync.RWMutex
	path         string
	document     FileDocument
	revision     string
	active       Config
	initialAdmin *adminConfig
}

// NewConfigManager only uses the PostgreSQL settings row to bootstrap a missing file.
// Once created, the file and its validated in-memory snapshot are authoritative.
func NewConfigManager(path string, initial Settings, active Config) (*ConfigManager, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	document := DefaultDocument(initial)
	data, err := os.ReadFile(absolute)
	if errors.Is(err, os.ErrNotExist) {
		if err := document.Validate(); err != nil {
			return nil, err
		}
		data, err = encodeDocument(document)
		if err == nil {
			err = atomicConfigWrite(absolute, data)
		}
	} else if err == nil {
		document, err = decodeDocument(data, DefaultSettings())
	}
	if err != nil {
		return nil, errors.New("无法读取或初始化配置文件，请检查文件内容和目录权限")
	}
	return &ConfigManager{path: absolute, document: document, revision: digest(data), active: active, initialAdmin: document.Admin}, nil
}

// atomicConfigWrite 在目标目录中先写入受限权限的临时文件，再用重命名替换原文件。
// 中途写入失败时仍可读取上一份完整配置。
func atomicConfigWrite(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".partner-config-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err := file.Chmod(0600); err != nil {
		file.Close()
		return err
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

// cloneDocument 复制嵌套的集合与引用字段，防止尚未通过校验的修改影响正在服务的配置。
func cloneDocument(document FileDocument) FileDocument {
	raw, _ := json.Marshal(document)
	var clone FileDocument
	_ = json.Unmarshal(raw, &clone)
	if clone.Secrets == nil {
		clone.Secrets = map[string]string{}
	}
	return clone
}

func (m *ConfigManager) Settings(context.Context) (Settings, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return cloneDocument(m.document).Settings, nil
}

func (m *ConfigManager) ResolveSecret(name string) string {
	if name == "PARTNER_ADMIN_PASSWORD" || name == "PARTNER_ADMIN_PASSWORD_HASH" {
		return ""
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return resolveSecret(m.document, name)
}

func (m *ConfigManager) saveLocked(document FileDocument, expected string) error {
	data, err := os.ReadFile(m.path)
	if err != nil || digest(data) != m.revision || (expected != "" && expected != m.revision) {
		return ConfigConflictError{}
	}
	if err := document.Validate(); err != nil {
		return err
	}
	encoded, err := encodeDocument(document)
	if err != nil {
		return errors.New("无法编码配置文件")
	}
	if err := atomicConfigWrite(m.path, encoded); err != nil {
		return errors.New("无法保存配置文件，请检查配置目录的写入权限")
	}
	m.document, m.revision = cloneDocument(document), digest(encoded)
	return nil
}

func (m *ConfigManager) UpdateSettings(value Settings, expected string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	document := cloneDocument(m.document)
	document.Settings = value
	return m.saveLocked(document, expected)
}

type AdminUpdate struct {
	Revision string             `json:"revision"`
	Settings Settings           `json:"settings"`
	Runtime  RuntimeDocument    `json:"runtime"`
	Secrets  map[string]*string `json:"secrets"`
}

// Update 保存管理端提交的整份修改。版本校验、环境覆盖检查和写盘需要在同一个临界区内完成。
func (m *ConfigManager) Update(input AdminUpdate) error {
	if len(input.Settings.Usage.Legacy) > 0 {
		return errors.New("单价由计费平台提供，不接受手动定价")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	// 两个页面可能同时编辑同一份配置。旧快照提交时返回冲突，由客户端重新加载后再编辑。
	if input.Revision == "" || input.Revision != m.revision {
		return ConfigConflictError{}
	}
	document := cloneDocument(m.document)
	for _, field := range []struct {
		variable, label string
		changed         bool
	}{
		{"PARTNER_ADDR", "监听地址", input.Runtime.Server.Address != document.Server.Address},
		{"PARTNER_FRONTEND_DIR", "PC 前端目录", input.Runtime.Server.FrontendDir != document.Server.FrontendDir},
		{"PARTNER_ADMIN_DIR", "管理后台目录", input.Runtime.Server.AdminDir != document.Server.AdminDir},
		{"PARTNER_ALLOWED_ORIGINS", "允许的前端来源", !reflect.DeepEqual(input.Runtime.Server.AllowedOrigins, document.Server.AllowedOrigins)},
		{"PARTNER_DATABASE_URL", "数据库连接", input.Runtime.Database.URL != document.Database.URL},
		{"PARTNER_ACCESS_MODE", "安全访问模式", input.Runtime.Server.Access.Mode != document.Server.Access.Mode},
		{"PARTNER_PUBLIC_URL", "HTTPS 入口", input.Runtime.Server.Access.HTTPSURL != document.Server.Access.HTTPSURL},
		{"PARTNER_CERTIFICATE_URL", "证书来源", input.Runtime.Server.Access.CertificateURL != document.Server.Access.CertificateURL},
	} {
		if field.changed && os.Getenv(field.variable) != "" {
			return fmt.Errorf("%s由环境变量覆盖，请在部署环境修改", field.label)
		}
	}
	if input.Runtime.Database.PasswordEnv != document.Database.PasswordEnv && secretEnvironmentOverride(document, document.Database.PasswordEnv) != "" {
		return errors.New("数据库密码由部署环境提供，不能从后台改变引用")
	}
	document.Settings, document.RuntimeDocument = input.Settings, input.Runtime
	for name, value := range input.Secrets {
		if !allowedSecret(name) {
			return errors.New("密钥名称无效")
		}
		if secretEnvironmentOverride(document, name) != "" {
			return errors.New("此密钥由环境变量覆盖，请在部署环境修改")
		}
		if value == nil {
			delete(document.Secrets, name)
		} else {
			if *value == "" {
				return errors.New("新密钥不能为空；删除请使用清除操作")
			}
			document.Secrets[name] = *value
		}
	}
	return m.saveLocked(document, input.Revision)
}

// Reload 重新读取部署文件，让直接编辑文件的用户也能通过管理接口加载最新设置。
func (m *ConfigManager) Reload(expected string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if expected != m.revision {
		return ConfigConflictError{}
	}
	data, err := os.ReadFile(m.path)
	if err != nil {
		return errors.New("无法读取配置文件")
	}
	document, err := decodeDocument(data, DefaultSettings())
	if err != nil {
		return err
	}
	m.document, m.revision = document, digest(data)
	return nil
}

func sanitizedDatabaseURL(value string) string {
	parsed, err := url.Parse(value)
	if err != nil || (parsed.Scheme != "postgres" && parsed.Scheme != "postgresql") {
		return "（由部署环境提供）"
	}
	if parsed.User != nil {
		parsed.User = url.User(parsed.User.Username())
	}
	query := parsed.Query()
	for _, key := range []string{"password", "sslpassword", "passfile"} {
		query.Del(key)
	}
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

type SecretStatus struct {
	Name       string `json:"name"`
	Configured bool   `json:"configured"`
	Source     string `json:"source"`
}

type AdminSnapshot struct {
	Settings        Settings          `json:"settings"`
	Runtime         RuntimeDocument   `json:"runtime"`
	ActiveRuntime   map[string]any    `json:"active_runtime"`
	Overrides       map[string]string `json:"overrides"`
	PendingRestart  []string          `json:"pending_restart"`
	Secrets         []SecretStatus    `json:"secrets"`
	KeyStatus       map[string]bool   `json:"key_status"`
	Revision        string            `json:"revision"`
	FilePath        string            `json:"file_path"`
	ExternalChanges bool              `json:"external_changes"`
}

// Snapshot 生成面向管理页面的可编辑视图。密钥只暴露配置状态，数据库连接中的敏感部分需单独处理。
func (m *ConfigManager) Snapshot() AdminSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	document := cloneDocument(m.document)
	// JSON cloning omits the resolved connection/auth fields. Rebuild them
	// before computing availability, including all dynamic credential refs.
	_ = document.Settings.resolveEndpoints()
	current := effectiveRuntime(document, m.path)
	result := AdminSnapshot{Settings: document.Settings, Runtime: document.RuntimeDocument,
		Revision: m.revision, FilePath: m.path, PendingRestart: []string{}, Secrets: []SecretStatus{}, KeyStatus: map[string]bool{}, Overrides: map[string]string{},
		ActiveRuntime: map[string]any{"address": m.active.ListenAddr, "frontend_dir": m.active.FrontendDir, "admin_dir": m.active.AdminDir,
			"access":       m.active.Access,
			"database_url": sanitizedDatabaseURL(m.active.DatabaseURL), "access_token_configured": m.active.AccessToken != ""},
	}
	data, err := os.ReadFile(m.path)
	result.ExternalChanges = err != nil || digest(data) != m.revision
	for field, variable := range map[string]string{"server.address": "PARTNER_ADDR", "server.frontend_dir": "PARTNER_FRONTEND_DIR", "server.admin_dir": "PARTNER_ADMIN_DIR", "server.allowed_origins": "PARTNER_ALLOWED_ORIGINS", "database.url": "PARTNER_DATABASE_URL"} {
		if os.Getenv(variable) != "" {
			result.Overrides[field] = variable
		}
	}
	for field, variable := range map[string]string{"server.access.mode": "PARTNER_ACCESS_MODE", "server.access.https_url": "PARTNER_PUBLIC_URL", "server.access.certificate_url": "PARTNER_CERTIFICATE_URL"} {
		if os.Getenv(variable) != "" {
			result.Overrides[field] = variable
		}
	}
	managedAccess := false
	if managedAccessAllowed(document.Server.Access.Mode) {
		if receipt := readGatewayReceipt(m.path); receipt != nil {
			result.ActiveRuntime["access"] = gatewayAccess(receipt)
			managedAccess = true
		}
	}
	if current.Access != m.active.Access && !managedAccess {
		result.PendingRestart = append(result.PendingRestart, "server.access")
	}
	if current.ListenAddr != m.active.ListenAddr {
		result.PendingRestart = append(result.PendingRestart, "server.address")
	}
	if current.FrontendDir != m.active.FrontendDir {
		result.PendingRestart = append(result.PendingRestart, "server.frontend_dir")
	}
	if current.AdminDir != m.active.AdminDir {
		result.PendingRestart = append(result.PendingRestart, "server.admin_dir")
	}
	if !reflect.DeepEqual(current.AllowedOrigins, m.active.AllowedOrigins) {
		result.PendingRestart = append(result.PendingRestart, "server.allowed_origins")
	}
	if current.DatabaseURL != m.active.DatabaseURL {
		result.PendingRestart = append(result.PendingRestart, "database.url")
	}
	if current.DatabasePassword != m.active.DatabasePassword {
		result.PendingRestart = append(result.PendingRestart, "database.password")
	}
	if configuredAdmin(nil) == (adminConfig{}) && !reflect.DeepEqual(m.initialAdmin, document.Admin) {
		result.PendingRestart = append(result.PendingRestart, "admin.account")
	}
	if current.AccessToken != m.active.AccessToken {
		result.PendingRestart = append(result.PendingRestart, "security.access_token")
	}
	names := map[string]bool{document.Database.PasswordEnv: true, document.Security.AccessTokenEnv: true}
	for _, c := range document.Settings.ProtocolCompatibilities {
		if c.Task != nil && c.Task.Callback != nil {
			names[c.Task.Callback.SecretRef] = true
		}
	}
	for _, name := range document.Settings.Tools.SecretReferences() {
		if name != "" {
			names[name] = true
		}
	}
	for name := range document.Secrets {
		names[name] = true
	}
	for _, endpoint := range document.Settings.Endpoints {
		for _, ref := range endpointCredentialReferences(endpoint) {
			names[ref] = true
		}
	}
	for _, profile := range document.Settings.Profiles {
		if profile.APIKeyEnv != "" {
			names[profile.APIKeyEnv] = true
		}
		result.KeyStatus[profile.ID] = (&CompatibleProvider{ResolveSecret: func(ref string) string { return resolveSecret(document, ref) }}).modelKeyConfigured(profile)
	}
	keys := make([]string, 0, len(names))
	for name := range names {
		keys = append(keys, name)
	}
	sort.Strings(keys)
	for _, name := range keys {
		source := "unset"
		if document.Secrets[name] != "" {
			source = "file"
		}
		if variable := secretEnvironmentOverride(document, name); variable != "" {
			source = "environment"
			if name == document.Database.PasswordEnv {
				result.Overrides["database.password_env"] = variable
			}
		}
		configured := resolveSecret(document, name) != ""
		if name == document.Database.PasswordEnv && source == "environment" {
			configured = current.DatabasePassword != ""
		}
		result.Secrets = append(result.Secrets, SecretStatus{name, configured, source})
	}
	return result
}

func (m *ConfigManager) ExportRedacted() ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	document := cloneDocument(m.document)
	document.Admin = nil
	document.Secrets = nil
	return encodeDocument(document)
}

// ExportWithModels 把独立维护的模型目录纳入导出结果，供另一套部署恢复用途绑定。
func (m *ConfigManager) ExportWithModels(settings Settings) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	document := cloneDocument(m.document)
	document.Settings.ProtocolCompatibilities = settings.ProtocolCompatibilities
	document.Settings.Endpoints = settings.Endpoints
	document.Settings.Bindings = settings.Bindings
	document.Settings.Routers = settings.Routers
	document.Settings.GlobalRouting = settings.GlobalRouting
	document.Settings.Profiles = settings.Profiles
	document.Settings.ChatProfileID = settings.ChatProfileID
	document.Settings.MemoryProfileID = settings.MemoryProfileID
	document.Settings.SummaryProfileID = settings.SummaryProfileID
	document.Settings.RerankProfileID = settings.RerankProfileID
	document.Settings.VisionProfileID = settings.VisionProfileID
	document.Settings.STTProfileID = settings.STTProfileID
	document.Settings.TTSProfileID = settings.TTSProfileID
	document.Settings.EmbeddingProfileID = settings.EmbeddingProfileID
	document.Admin = nil
	document.Secrets = nil
	return encodeDocument(document)
}

func (m *ConfigManager) ReadImportSettings(expected string) (Settings, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if expected == "" || expected != m.revision {
		return Settings{}, ConfigConflictError{}
	}
	data, err := os.ReadFile(m.path)
	if err != nil {
		return Settings{}, errors.New("无法读取模型导入文件")
	}
	doc, err := decodeDocument(data, DefaultSettings())
	return doc.Settings, err
}

func configError(err error) error {
	var conflict ConfigConflictError
	if errors.As(err, &conflict) {
		return httpError{409, err.Error()}
	}
	return httpError{422, fmt.Sprintf("配置未应用：%s", err.Error())}
}
