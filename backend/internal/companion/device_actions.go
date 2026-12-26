package companion

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"regexp"
	"strings"
	"time"
)

type actionPrincipalKey struct{}

// 为设备操作绑定当前调用身份，领取和提交回执时都要保持一致。
func withActionPrincipal(ctx context.Context, value string) context.Context {
	return context.WithValue(ctx, actionPrincipalKey{}, value)
}
func actionPrincipal(ctx context.Context) string {
	if v, ok := ctx.Value(actionPrincipalKey{}).(string); ok {
		return v
	}
	return digest(nil)
}

type deviceActionSpec struct {
	Permission, Title string
	Fields            []string
}

var deviceActionSpecs = map[string]deviceActionSpec{
	"device.get_location":  {"location", "获取当前位置", []string{}},
	"device.create_alarm":  {"clock", "设置系统闹钟", []string{"hour", "minute", "label", "weekdays"}},
	"device.start_timer":   {"clock", "启动系统倒计时", []string{"seconds", "label"}},
	"device.open_map":      {"maps", "在地图查看地点", []string{"query"}},
	"device.pick_contact":  {"contacts", "选择联系人", []string{"purpose"}},
	"device.open_dialer":   {"dialer", "打开系统拨号器", []string{"phone"}},
	"device.open_settings": {"system_settings", "打开系统设置", []string{"section"}},
}
var deviceSettingsSections = []string{"home", "internet", "wifi", "bluetooth", "sound", "display", "notifications", "app_notifications", "app_permissions", "apps", "default_apps", "battery", "location", "date_time", "language", "keyboard", "storage", "accessibility", "nfc", "security", "privacy", "accounts", "device_info"}
var dialNumber = regexp.MustCompile(`^\+?[0-9][0-9 ()-]{1,39}$`)

type deviceActionParameters struct {
	Hour     *int   `json:"hour,omitempty"`
	Minute   *int   `json:"minute,omitempty"`
	Seconds  *int   `json:"seconds,omitempty"`
	Label    string `json:"label,omitempty"`
	Weekdays []int  `json:"weekdays,omitempty"`
	Query    string `json:"query,omitempty"`
	Purpose  string `json:"purpose,omitempty"`
	Phone    string `json:"phone,omitempty"`
	Section  string `json:"section,omitempty"`
}

// 按动作白名单校验参数。位置、闹钟、拨号等各有格式与取值限制，不能直接把模型输出交给系统。
func validateDeviceAction(name string, raw json.RawMessage) (deviceActionParameters, error) {
	var p deviceActionParameters
	spec, ok := deviceActionSpecs[name]
	if !ok {
		return p, httpError{422, "未知手机操作"}
	}
	var fields map[string]json.RawMessage
	if len(raw) > 4096 || json.Unmarshal(raw, &fields) != nil || fields == nil {
		return p, httpError{422, "手机操作参数无效"}
	}
	for key := range fields {
		found := false
		for _, v := range spec.Fields {
			found = found || v == key
		}
		if !found {
			return p, httpError{422, "手机操作包含未支持的参数"}
		}
	}
	if err := decodeObject(raw, &p); err != nil {
		return p, err
	}
	valid := true
	switch name {
	case "device.get_location":
		valid = true
	case "device.create_alarm":
		valid = p.Hour != nil && p.Minute != nil && *p.Hour >= 0 && *p.Hour <= 23 && *p.Minute >= 0 && *p.Minute <= 59 && validLength(p.Label, 0, 120) && len(p.Weekdays) <= 7
		seen := map[int]bool{}
		for _, d := range p.Weekdays {
			if d < 1 || d > 7 || seen[d] {
				valid = false
			}
			seen[d] = true
		}
	case "device.start_timer":
		valid = p.Seconds != nil && *p.Seconds >= 1 && *p.Seconds <= 86400 && validLength(p.Label, 0, 120)
	case "device.open_map":
		p.Query = strings.TrimSpace(p.Query)
		valid = validLength(p.Query, 1, 500)
	case "device.pick_contact":
		valid = p.Purpose == "chat" || p.Purpose == "dial"
	case "device.open_dialer":
		valid = dialNumber.MatchString(p.Phone) && len(strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}
			return -1
		}, p.Phone)) >= 2
	case "device.open_settings":
		valid = false
		for _, v := range deviceSettingsSections {
			valid = valid || p.Section == v
		}
	}
	if !valid {
		return p, httpError{422, "手机操作参数超出有效范围，请检查时间、号码或设置分类"}
	}
	return p, nil
}
func deviceToolDefinitions(ctx context.Context) []ToolDefinition {
	v := clientPermissions(ctx)
	if v == nil {
		return nil
	}
	out := []ToolDefinition{}
	definitions := []ToolDefinition{
		{"device.get_location", "用户询问自己在哪里或明确要定位时，向本机请求一次位置。用户点击并授权后才可获取，位置回执可用于展示地图，无需为同一定位再调用 device.open_map。不持续跟踪，不推测街道地址", schema(map[string]any{}), true},
		{"device.create_alarm", "准备当前手机的系统闹钟操作卡片；hour/minute为手机本地时间，weekdays为1=周日至7=周六，可省略；不支持指定日期，未来某天的日程用calendar。Android 点击后打开系统时钟确认，鸿蒙确认后由系统代理提醒调度。卡片本身不表示设置成功", schema(map[string]any{"hour": numberSchema(), "minute": numberSchema(), "label": textSchema(), "weekdays": map[string]any{"type": "array", "items": numberSchema()}}, "hour", "minute"), true},
		{"device.start_timer", "准备当前手机系统倒计时卡片，seconds为1至86400；等待用户点击后由 Android 系统时钟或鸿蒙系统代理提醒处理，卡片本身不表示已开始计时", schema(map[string]any{"seconds": numberSchema(), "label": textSchema()}, "seconds"), true},
		{"device.open_map", "用户想在地图查看指定地点时使用。query 传地点全名、地址或用户明确给出的 WGS84 纬度,经度。不要编造坐标，不读取 GPS。opened 只表示打开了地点查看界面，不能声称已找到地点或已导航", schema(map[string]any{"query": textSchema()}, "query"), true},
		{"device.pick_contact", "让用户在手机中单次选择一个电话号码；purpose为dial或chat；不读取整本通讯录，号码仅保留本机，用户另行决定是否加入聊天草稿", schema(map[string]any{"purpose": map[string]any{"type": "string", "enum": []string{"dial", "chat"}}}, "purpose"), true},
		{"device.open_dialer", "准备拨号器并填入用户提供的phone；仅打开界面，仍由用户按呼叫，不直接呼出", schema(map[string]any{"phone": textSchema()}, "phone"), true},
		{"device.open_settings", "准备打开系统设置首页或分类；不修改任何设置，不授予权限；本机无法直达时回退首页并明确说明", schema(map[string]any{"section": map[string]any{"type": "string", "enum": deviceSettingsSections}}, "section"), true},
	}
	for _, d := range definitions {
		if v.Actions[d.Name] {
			out = append(out, d)
		}
	}
	return out
}

type DeviceLocation struct {
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	Accuracy   float64 `json:"accuracy_meters"`
	MeasuredAt string  `json:"measured_at"`
}

func (v *DeviceLocation) valid(now time.Time) bool {
	if v == nil {
		return false
	}
	at, e := time.Parse(time.RFC3339Nano, v.MeasuredAt)
	return e == nil && !at.After(now.Add(time.Minute)) && !at.Before(now.Add(-2*time.Minute)) && !math.IsNaN(v.Latitude) && !math.IsNaN(v.Longitude) && v.Latitude >= -90 && v.Latitude <= 90 && v.Longitude >= -180 && v.Longitude <= 180 && v.Accuracy >= 0 && v.Accuracy <= 100000
}

type ClientAction struct {
	Location       *DeviceLocation        `json:"location,omitempty"`
	ID             string                 `json:"action_id"`
	DeviceID       string                 `json:"device_id"`
	ConversationID string                 `json:"conversation_id"`
	MessageID      string                 `json:"source_message_id"`
	Name           string                 `json:"action"`
	Title          string                 `json:"title"`
	Permission     string                 `json:"permission"`
	Parameters     deviceActionParameters `json:"parameters"`
	Status         string                 `json:"status"`
	ExpiresAt      string                 `json:"expires_at"`
	Detail         string                 `json:"detail"`
	Fallback       bool                   `json:"fallback,omitempty"`
}

// 将设备回报的状态翻译为用户可理解的结果，保留“已打开”和“已设置”的区别。
func actionDetail(name, status string) string {
	if name == "device.open_map" {
		switch status {
		case "pending":
			return "请点击查看地图，不需要本机定位"
		case "opened":
			return "已打开地图查看界面，地点匹配和导航状态未知"
		case "failed":
			return "未能打开地图查看界面"
		}
	}
	if name == "device.get_location" {
		switch status {
		case "pending":
			return "请在手机确认单次定位，尚未获取位置"
		case "failed":
			return "本次定位未成功，请检查系统定位与授权"
		}
	}
	switch status {
	case "pending":
		return "请在手机操作卡片查看并打开系统应用"
	case "claimed":
		return "手机已领取，尚无执行回执；请勿重复操作"
	case "opened":
		return "已打开系统界面，具体操作是否完成请在系统中确认"
	case "located":
		return "已获取本次位置；坐标与精度供当前对话使用，不持续追踪"
	case "scheduled":
		return "鸿蒙系统已接收定时任务，可在栖伴应用设置中查看或取消"
	case "selected":
		return "已选择联系人，内容保留在本机，未自动提供给助手"
	case "cancelled":
		return "用户已取消"
	case "expired":
		return "操作已过期，请重新提出请求"
	case "interrupted":
		return "执行期间应用被中断，未重新执行，请检查系统界面"
	default:
		return "系统应用未能打开，请检查本机支持情况或授权"
	}
}

// 生成带设备、会话和有效期的操作记录，让实际执行可以脱离当前对话请求。
func (s *Server) prepareClientAction(ctx context.Context, id, conversation, message, name string, raw json.RawMessage) (any, error) {
	p, err := validateDeviceAction(name, raw)
	if err != nil {
		return nil, err
	}
	v := clientPermissions(ctx)
	if v == nil || !v.Actions[name] {
		return nil, httpError{422, "当前客户端未报告支持此手机操作，请更新原生客户端或检查系统应用支持"}
	}
	spec := deviceActionSpecs[name]
	if _, ok := v.Permissions[spec.Permission]; !ok {
		return nil, httpError{422, "当前客户端未报告对应手机功能的授权状态"}
	}
	if conversation == "" || message == "" {
		return nil, httpError{422, "手机操作需要关联当前用户消息"}
	}
	a := ClientAction{ID: id, DeviceID: v.DeviceID, ConversationID: conversation, MessageID: message, Name: name, Title: spec.Title, Permission: spec.Permission, Parameters: p, Status: "pending", ExpiresAt: stamp(s.Store.clockNow().Add(2 * time.Minute)), Detail: actionDetail(name, "pending")}
	inserted, err := s.Store.db.ExecContext(ctx, `INSERT INTO client_actions(id,conversation_id,message_id,device_id,principal_hash,action,parameters,expires_at) SELECT $1,$2,$3,$4,$5,$6,$7,$8 WHERE EXISTS(SELECT 1 FROM messages WHERE id=$3 AND conversation_id=$2 AND role='user')`, id, conversation, message, v.DeviceID, actionPrincipal(ctx), name, string(mustJSON(p)), a.ExpiresAt)
	if err == nil {
		n, e := inserted.RowsAffected()
		if e != nil {
			return nil, e
		}
		if n != 1 {
			return nil, httpError{422, "手机操作的来源消息不匹配"}
		}
	}
	return a, err
}

const clientActionColumns = `id,device_id,conversation_id,message_id,action,parameters,status,expires_at,fallback,location`

func scanClientAction(row scanner) (ClientAction, error) {
	var a ClientAction
	var raw, location []byte
	var at time.Time
	err := row.Scan(&a.ID, &a.DeviceID, &a.ConversationID, &a.MessageID, &a.Name, &raw, &a.Status, &at, &a.Fallback, &location)
	if err != nil {
		return a, err
	}
	if err = json.Unmarshal(raw, &a.Parameters); err != nil {
		return a, err
	}
	if len(location) > 0 {
		if err = json.Unmarshal(location, &a.Location); err != nil {
			return a, err
		}
	}
	a.ExpiresAt = stamp(at)
	a.Title = deviceActionSpecs[a.Name].Title
	a.Permission = deviceActionSpecs[a.Name].Permission
	a.Detail = actionDetail(a.Name, a.Status)
	if a.Fallback {
		a.Detail = "本机无法直达该分类，已打开系统设置首页；尚未修改设置"
	}
	return a, nil
}
func (s *Server) clientActionReceipt(w http.ResponseWriter, r *http.Request) error {
	return s.mutateClientAction(w, r, false)
}
func (s *Server) claimClientAction(w http.ResponseWriter, r *http.Request) error {
	return s.mutateClientAction(w, r, true)
}

// 领取和回执共用状态变更入口，核对设备、授权主体和过期时间后才允许改变执行结果。
func (s *Server) mutateClientAction(w http.ResponseWriter, r *http.Request, claim bool) error {
	var input struct {
		Location *DeviceLocation `json:"location"`
		Client   *ClientContext  `json:"client_context"`
		Token    string          `json:"claim_token"`
		Status   string          `json:"status"`
		Fallback bool            `json:"fallback"`
	}
	if e := readInput(w, r, &input); e != nil {
		return e
	}
	if input.Client == nil {
		return httpError{422, "缺少当前手机状态"}
	}
	if e := input.Client.validate(); e != nil {
		return e
	}
	var result ClientAction
	var issued string
	var deferred error
	err := s.Store.transaction(r.Context(), func(tx *sql.Tx) error {
		var owner, claimHash string
		a, e := scanClientAction(tx.QueryRowContext(r.Context(), `SELECT `+clientActionColumns+` FROM client_actions WHERE id=$1 AND conversation_id=$2 FOR UPDATE`, r.PathValue("action"), r.PathValue("id")))
		if errors.Is(e, sql.ErrNoRows) {
			return httpError{404, "手机操作不存在"}
		}
		if e != nil {
			return e
		}
		if e = tx.QueryRowContext(r.Context(), `SELECT principal_hash,claim_hash FROM client_actions WHERE id=$1`, a.ID).Scan(&owner, &claimHash); e != nil {
			return e
		}
		if a.DeviceID != input.Client.DeviceID || owner != actionPrincipal(r.Context()) {
			return httpError{403, "此操作属于另一台设备或登录，请在发起请求的手机上处理"}
		}
		save := func() error {
			a.Detail = actionDetail(a.Name, a.Status)
			if a.Fallback {
				a.Detail = "本机无法直达该分类，已打开系统设置首页；尚未修改设置"
			}
			result = a
			if _, e = tx.ExecContext(r.Context(), `UPDATE client_actions SET status=$2,claim_hash=$3,fallback=$4,location=$5,updated_at=now() WHERE id=$1`, a.ID, a.Status, claimHash, a.Fallback, string(mustJSON(a.Location))); e != nil {
				return e
			}
			_, e = tx.ExecContext(r.Context(), `UPDATE tool_runs SET result=$2,updated_at=now() WHERE id=$1`, a.ID, string(mustJSON(a)))
			return e
		}
		if (a.Status == "pending" || a.Status == "claimed") && !s.Store.clockNow().Before(mustTime(a.ExpiresAt)) {
			a.Status = "expired"
			deferred = httpError{409, actionDetail(a.Name, "expired")}
			return save()
		}
		if claim {
			if a.Status != "pending" {
				return httpError{409, "这项操作已处理或已领取，不能重复打开系统应用"}
			}
			if input.Client.Permissions[a.Permission].State != "granted" {
				return httpError{403, "请先在本机允许此手机功能"}
			}
			if !input.Client.Actions[a.Name] {
				return httpError{422, "本机没有对应的系统应用入口"}
			}
			issued = identifier() + identifier()
			claimHash = digest([]byte(issued))
			a.Status = "claimed"
			return save()
		}
		if input.Status == "cancelled" && a.Status == "pending" {
			a.Status = "cancelled"
			return save()
		}
		if input.Token == "" || claimHash != digest([]byte(input.Token)) {
			return httpError{403, "手机操作回执凭据无效"}
		}
		if a.Status != "claimed" {
			if a.Status == input.Status {
				result = a
				return nil
			}
			return httpError{409, "此操作已有最终回执"}
		}
		// 安卓时钟通常只能确认打开了系统页面，鸿蒙在系统接受定时任务后能够返回提醒标识。
		// Android launches the clock app and only knows it opened. Harmony
		// receives a reminder ID after the system accepts a scheduled task.
		scheduled := input.Status == "scheduled" && input.Client.Platform == "harmonyos" && a.Permission == "clock"
		allowed := scheduled || input.Status == "opened" || input.Status == "cancelled" || input.Status == "failed" || input.Status == "interrupted" || input.Status == "selected" && a.Name == "device.pick_contact" || input.Status == "located" && a.Name == "device.get_location"
		if !allowed {
			return httpError{422, "不能把系统界面已打开报告为业务完成"}
		}
		if input.Status == "located" {
			// 定位结果还需检查授权、坐标范围和采样时间，避免使用已失效的位置。
			if input.Client.Permissions["location"].State != "granted" || !input.Location.valid(s.Store.clockNow()) {
				return httpError{422, "位置授权或坐标、精度与测量时间无效"}
			}
			a.Location = input.Location
		} else if input.Location != nil {
			return httpError{422, "此操作不能提交位置"}
		}
		a.Status = input.Status
		a.Fallback = input.Fallback && a.Name == "device.open_settings"
		return save()
	})
	if err != nil {
		return err
	}
	if deferred != nil {
		return deferred
	}
	receiptCtx := s.Store.resumeAgentTrace(r.Context(), "action:", result.ID)
	_, receipt := beginAgentSpan(receiptCtx, "device_receipt")
	receiptState := "ok"
	if result.Status == "failed" || result.Status == "denied" {
		receiptState = "failed"
	}
	receipt.end(receiptState, spanFields{"result": result.Status})
	if claim {
		writeJSON(w, 200, map[string]any{"action": result, "claim_token": issued, "scheduled_receipt": result.Permission == "clock" && input.Client.Platform == "harmonyos"})
	} else {
		writeJSON(w, 200, result)
	}
	return nil
}
func mustTime(value string) time.Time { at, _ := time.Parse(time.RFC3339Nano, value); return at }
func (s *Store) recentClientActionReceipts(ctx context.Context, conversation string) []ClientAction {
	rows, err := s.db.QueryContext(ctx, `SELECT `+clientActionColumns+` FROM client_actions WHERE conversation_id=$1 ORDER BY created_at DESC LIMIT 8`, conversation)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := []ClientAction{}
	for rows.Next() {
		a, e := scanClientAction(rows)
		if e == nil {
			out = append(out, a)
		}
	}
	return out
}
