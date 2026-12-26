package companion

import (
	"crypto/elliptic"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type SearchSettings struct {
	Strategy        string `json:"strategy"`
	Engine          string `json:"engine"`
	ReadMode        string `json:"read_mode"`
	Browser         string `json:"browser"`
	CDPURL          string `json:"cdp_url,omitempty"`
	MCPTool         string `json:"mcp_tool,omitempty"`
	DisableFallback bool   `json:"disable_fallback"`
	SkipAPI         bool   `json:"skip_api,omitempty"`
	Interactions    bool   `json:"interactions,omitempty"`
	recent          bool
	Path            string `json:"path,omitempty"`
	Enabled         bool   `json:"enabled"`
	Provider        string `json:"provider"`
	BaseURL         string `json:"base_url"`
	APIKeyEnv       string `json:"api_key_env"`
	MaxResults      int    `json:"max_results"`
}
type NotificationSettings struct {
	WebhookURL        string `json:"webhook_url"`
	WebhookKeyEnv     string `json:"webhook_key_env"`
	PushPublicKey     string `json:"push_public_key"`
	PushPrivateKeyEnv string `json:"push_private_key_env"`
	PushSubject       string `json:"push_subject"`
	QuietStart        string `json:"quiet_start"`
	QuietEnd          string `json:"quiet_end"`
}
type MCPConnection struct {
	ID           string   `json:"id"`
	URL          string   `json:"url"`
	APIKeyEnv    string   `json:"api_key_env"`
	Enabled      bool     `json:"enabled"`
	AllowedTools []string `json:"allowed_tools"`
}
type EventSource struct {
	ID              string `json:"id"`
	Kind            string `json:"kind"`
	URL             string `json:"url"`
	APIKeyEnv       string `json:"api_key_env"`
	IntervalSeconds int    `json:"interval_seconds"`
}

// ToolSettings 把搜索、事件来源、通知与外部服务配置集中管理，密钥通过引用获取。
type ToolSettings struct {
	Enabled        bool                 `json:"enabled"`
	Timezone       string               `json:"timezone"`
	MaxCalls       int                  `json:"max_calls"`
	TimeoutSeconds int                  `json:"timeout_seconds"`
	CatchUpSeconds int                  `json:"catch_up_seconds"`
	Maps           MapSettings          `json:"maps"`
	Search         SearchSettings       `json:"search"`
	Notifications  NotificationSettings `json:"notifications"`
	MCP            []MCPConnection      `json:"mcp"`
	EventSources   []EventSource        `json:"event_sources"`
}

func DefaultToolSettings() ToolSettings {
	return ToolSettings{Timezone: "Asia/Shanghai", MaxCalls: 4, TimeoutSeconds: 30, CatchUpSeconds: 86400,
		Search: SearchSettings{Enabled: true, Provider: "searxng", MaxResults: 5, Strategy: "auto", Engine: "bing", ReadMode: "auto", Browser: "auto"}, MCP: []MCPConnection{}, EventSources: []EventSource{}}
}

var toolKeyPattern = regexp.MustCompile(`^PARTNER_TOOL_[A-Z0-9_]+$`)

func serviceURL(value string, required bool) error {
	if value == "" && !required {
		return nil
	}
	u, err := url.Parse(value)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("工具地址须为不含凭据、查询参数或片段的 HTTP(S) 地址")
	}
	return nil
}

// Validate 对工具名称、地址、依赖及参数范围做统一检查，在执行前发现无效配置。
func (v *ToolSettings) Validate() error {
	// Older files and database snapshots omit this optional section.
	if v.Timezone == "" {
		v.Timezone = "Asia/Shanghai"
	}
	if v.MaxCalls == 0 {
		v.MaxCalls = 4
	}
	if v.TimeoutSeconds == 0 {
		v.TimeoutSeconds = 30
	}
	if v.CatchUpSeconds == 0 {
		v.CatchUpSeconds = 86400
	}
	if _, err := time.LoadLocation(v.Timezone); err != nil {
		return errors.New("工具时区须为 IANA 时区，例如 Asia/Shanghai")
	}
	if v.MaxCalls < 1 || v.MaxCalls > 8 || v.TimeoutSeconds < 3 || v.TimeoutSeconds > 120 || v.CatchUpSeconds < 60 || v.CatchUpSeconds > 604800 {
		return errors.New("工具调用次数、超时或逾期补发窗口无效")
	}
	if err := v.Maps.validate(); err != nil {
		return err
	}
	v.Search.BaseURL = strings.TrimSpace(v.Search.BaseURL)
	v.Search.Path = strings.TrimSpace(v.Search.Path)
	v.Search.APIKeyEnv = strings.TrimSpace(v.Search.APIKeyEnv)
	if v.Search.Provider == "" {
		v.Search.Provider = "searxng"
	}
	if v.Search.MaxResults == 0 {
		v.Search.MaxResults = 5
	}
	if v.Search.Provider != "searxng" && v.Search.Provider != "tavily" && v.Search.Provider != "compatible" {
		return errors.New("搜索协议须为 compatible、searxng 或 tavily")
	}
	if err := validateAPIPaths(map[string]string{"chat": v.Search.Path}); err != nil {
		return fmt.Errorf("搜索请求路径：%w", err)
	}
	if v.Search.MaxResults < 1 || v.Search.MaxResults > 10 {
		return errors.New("搜索结果数量须为 1–10")
	}
	if err := v.Search.validateWeb(); err != nil {
		return err
	}
	if err := serviceURL(v.Notifications.WebhookURL, false); err != nil {
		return err
	}
	if v.Notifications.PushPublicKey != "" {
		key, err := base64.RawURLEncoding.DecodeString(v.Notifications.PushPublicKey)
		if err != nil || len(key) != 65 {
			return errors.New("Web Push 公钥格式无效")
		}
		x, y := elliptic.Unmarshal(elliptic.P256(), key)
		if x == nil || y == nil {
			return errors.New("Web Push 公钥不是有效的 P-256 点")
		}
		if v.Notifications.PushPrivateKeyEnv == "" {
			return errors.New("Web Push 需要私钥引用")
		}
	}
	if v.Notifications.PushSubject != "" {
		u, err := url.Parse(v.Notifications.PushSubject)
		if err != nil || !((u.Scheme == "mailto" && strings.Contains(u.Opaque, "@")) || (u.Scheme == "https" && u.Hostname() != "" && u.User == nil)) {
			return errors.New("VAPID 联系地址须为 mailto:邮箱 或 HTTPS URL")
		}
	}
	for _, value := range []string{v.Notifications.QuietStart, v.Notifications.QuietEnd} {
		if value != "" {
			if _, err := time.Parse("15:04", value); err != nil {
				return errors.New("免打扰时刻须为 HH:mm")
			}
		}
	}
	if (v.Notifications.QuietStart == "") != (v.Notifications.QuietEnd == "") {
		return errors.New("免打扰开始与结束须同时设置")
	}
	if len(v.MCP) > 10 || len(v.EventSources) > 20 {
		return errors.New("外部工具连接最多 10 个，事件源最多 20 个")
	}
	ids := map[string]bool{}
	for _, c := range v.MCP {
		if !profileIDPattern.MatchString(c.ID) || ids[c.ID] || len(c.AllowedTools) > 50 {
			return errors.New("MCP 标识须唯一，允许的工具最多 50 个")
		}
		ids[c.ID] = true
		if err := validateMCP(c, c.Enabled); err != nil {
			return err
		}
		for _, name := range c.AllowedTools {
			if !validLength(name, 1, 128) {
				return errors.New("MCP 工具名无效")
			}
		}
	}
	ids = map[string]bool{}
	for _, c := range v.EventSources {
		if !profileIDPattern.MatchString(c.ID) || ids[c.ID] || (c.Kind != "webhook" && c.Kind != "json") {
			return errors.New("事件源标识须唯一，类型须为 webhook 或 json")
		}
		ids[c.ID] = true
		if c.Kind == "json" {
			if c.IntervalSeconds < 60 || c.IntervalSeconds > 86400 {
				return errors.New("条件检测间隔须为 60–86400 秒")
			}
			if err := serviceURL(c.URL, true); err != nil {
				return err
			}
		}
	}
	if v.Search.APIKeyEnv != "" && !toolKeyPattern.MatchString(v.Search.APIKeyEnv) {
		return errors.New("搜索密钥保存名称须以 PARTNER_TOOL_ 开头，例如 PARTNER_TOOL_SEARCH_KEY；实际 API Key 请填在密钥输入框")
	}
	for _, key := range v.SecretReferences() {
		if key != "" && !toolKeyPattern.MatchString(key) {
			return errors.New("工具密钥引用须以 PARTNER_TOOL_ 开头")
		}
	}
	if v.MCP == nil {
		v.MCP = []MCPConnection{}
	}
	if v.EventSources == nil {
		v.EventSources = []EventSource{}
	}
	return nil
}

// SecretReferences 收集当前工具依赖的密钥名称，供配置检查使用，不返回密钥值。
func (v ToolSettings) SecretReferences() []string {
	keys := []string{tiandituKey, v.Search.APIKeyEnv, v.Notifications.WebhookKeyEnv, v.Notifications.PushPrivateKeyEnv}
	for _, c := range v.MCP {
		keys = append(keys, c.APIKeyEnv)
	}
	for _, c := range v.EventSources {
		keys = append(keys, c.APIKeyEnv)
	}
	return keys
}
func cleanToolError(err error) string {
	if err == nil {
		return ""
	}
	var service modelServiceError
	if errors.As(err, &service) {
		return service.Error()
	}
	var h httpError
	if errors.As(err, &h) {
		return h.detail
	}
	return "操作未完成，请检查服务配置与连接后重试。"
}
func boundedText(value string, n int) string {
	r := []rune(strings.TrimSpace(value))
	if len(r) > n {
		return string(r[:n])
	}
	return string(r)
}

func enabledMCPCount(v ToolSettings) int {
	n := 0
	for _, c := range v.MCP {
		if c.Enabled && len(c.AllowedTools) > 0 {
			n++
		}
	}
	return n
}
