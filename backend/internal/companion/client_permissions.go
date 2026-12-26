package companion

import (
	"context"
	"encoding/json"
	"net/http"
)

type ClientPermission struct {
	State string `json:"state"`
	Kind  string `json:"kind"`
}

// ClientContext 描述本次请求来自哪台设备及其报告的权限，不能直接沿用上次聊天的授权状态。
type ClientContext struct {
	Actions          map[string]bool             `json:"actions,omitempty"`
	CalendarDeviceID string                      `json:"calendar_device_id,omitempty"`
	Platform         string                      `json:"platform"`
	DeviceID         string                      `json:"device_id"`
	Permissions      map[string]ClientPermission `json:"permissions"`
}
type clientContextKey struct{}

var clientPermissionNames = map[string]string{"microphone": "麦克风", "calendar": "系统日历", "notifications": "本机通知", "bluetooth": "蓝牙音频", "camera": "系统相机", "photos": "所选照片", "files": "所选文件", "clock": "系统时钟", "maps": "地图", "contacts": "联系人选择", "dialer": "拨号器", "system_settings": "系统设置", "share": "分享接收", "location": "当前位置"}

func (v *ClientContext) validate() error {
	if v == nil {
		return nil
	}
	if v.CalendarDeviceID != "" && !profileIDPattern.MatchString(v.CalendarDeviceID) {
		return httpError{422, "当前日历设备标识无效"}
	}
	if (v.Platform != "android" && v.Platform != "harmonyos") || !profileIDPattern.MatchString(v.DeviceID) || len(v.DeviceID) > 80 || len(v.Permissions) > len(clientPermissionNames) {
		return httpError{422, "客户端权限状态无效"}
	}
	if len(v.Actions) > len(deviceActionSpecs) {
		return httpError{422, "手机操作能力过多"}
	}
	for name := range v.Actions {
		if _, ok := deviceActionSpecs[name]; !ok {
			return httpError{422, "未知手机操作能力"}
		}
	}
	for id, p := range v.Permissions {
		if clientPermissionNames[id] == "" || (p.State != "granted" && p.State != "denied" && p.State != "disabled" && p.State != "unavailable") || (p.Kind != "runtime" && p.Kind != "selection") {
			return httpError{422, "客户端权限字段无效"}
		}
	}
	return nil
}
func clientPermissions(ctx context.Context) *ClientContext {
	v, _ := ctx.Value(clientContextKey{}).(*ClientContext)
	return v
}
func withClientContext(ctx context.Context, v *ClientContext) context.Context {
	if v == nil {
		return ctx
	}
	return context.WithValue(ctx, clientContextKey{}, v)
}

// 将当前可申请的权限整理为工具定义，规划器据此判断是否需要先请求用户授权。
func permissionToolDefinitions(ctx context.Context) []ToolDefinition {
	if clientPermissions(ctx) == nil {
		return nil
	}
	return []ToolDefinition{{"device.request_permission", "仅当本轮client_device.permissions中所需权限尚未授予时请求授权，状态为granted时直接使用对应功能，只请求所需的一项权限；permission为microphone/calendar/notifications/bluetooth/camera/photos/files/clock/maps/contacts/dialer/system_settings/share/location。前台客户端会尝试直接请求系统授权。不要声称已授权，收到新的权限状态前不能继续执行依赖此权限的操作。", schema(map[string]any{"permission": textSchema(), "reason": textSchema()}, "permission", "reason"), false}}
}

// 本步骤发起授权请求，最终状态由设备侧系统弹窗和后续权限快照决定。
func requestClientPermission(ctx context.Context, args json.RawMessage) (any, error) {
	var input struct {
		Permission string `json:"permission"`
		Reason     string `json:"reason"`
	}
	if err := decodeObject(args, &input); err != nil {
		return nil, err
	}
	v := clientPermissions(ctx)
	if v == nil {
		return nil, httpError{http.StatusConflict, "当前请求没有原生客户端权限状态，不能远程授予设备权限"}
	}
	p, ok := v.Permissions[input.Permission]
	if !ok || clientPermissionNames[input.Permission] == "" || !validLength(input.Reason, 1, 240) {
		return nil, httpError{422, "请仅请求当前客户端报告的一项有效权限，并说明用途"}
	}
	state := "permission_required"
	if p.State == "granted" {
		state = "already_granted"
	}
	if p.State == "unavailable" {
		state = "unavailable"
	}
	return map[string]any{"status": state, "permission": input.Permission, "reason": input.Reason, "device_id": v.DeviceID, "name": clientPermissionNames[input.Permission], "user_action_required": state == "permission_required", "granted": p.State == "granted"}, nil
}

const clientPermissionGuidance = `每一轮都以最新client_device为准，忽略过去的授权提示。state=granted时不再索要该权限。日历已授权但尚未登记时，说明正在等待本机日历连接，不要反复请求系统权限。设备权限由本轮client_device报告，属于当前设备的声明，不是服务器已核验的操作系统授权，也不能推断其他设备权限。calendar_device_id如提供，表示当前手机在设备日历列表中的标识。手机用户未指定其他设备时，优先使用该设备下唯一default的可写且支持提醒的日历，其次仅有的一份可用日历；其他设备存在default不应导致再次询问。没有calendar_device_id或当前手机还未注册可用日历时，如果日历未授权先调用device.request_permission申请calendar，并等待本机连接日历，不能擅自改用其他设备。用户明确指定其他设备时仍可使用已授权的该设备日历，且不需要本手机的日历权限。需要访问该设备麦克风、系统日历、蓝牙或用户选择的媒体时，先核对对应state；granted以外表示未可用。若用户的当前任务确实需要该权限，调用device.request_permission申请权限。客户端会在支持时直接唤起系统授权弹窗，未出现时可在我的→隐私设置手动开启。不能声称已经授权，也不能在新一轮状态确认前继续对应设备操作。只请求完成当前任务所需权限，不为普通聊天、联网搜索或长期记忆索要传感器权限。photos/files/camera的selection表示系统选择器或相机单次访问与应用内开关，不代表读取整部手机图库或直接使用相机传感器。后台工具关闭时，仍可展示客户端授权和手机操作卡片，但不能执行日历写入、联网搜索或MCP。手机操作需要用户点击，不能声称已执行。用户要定位自己时仅使用device.get_location，想查看已知地点时使用device.open_map，不为一次定位同时请求两个操作或重复申请权限。查看地点无需获取用户位置。系统闹钟和倒计时仅在用户明确要求时使用device.create_alarm/start_timer；普通未来日程继续使用系统日历。location仅用于用户明确要求的本机一次定位，使用device.get_location卡片并等待本机授权及located回执；不能根据IP猜测当前位置，也不能把坐标说成已确认街道地址。device.open_settings可打开系统设置首页与分类，不会更改开关。device.pick_contact不读取整本通讯录，不自动把选中联系人上传。鸿蒙闹钟和倒计时通过系统代理提醒调度，只有当前操作的scheduled回执表示系统已接收定时任务，不代表已经响铃。设备操作result.status=pending/claimed/opened均不代表闹钟已设置、电话已呼出或设置已更改；selected只代表本机选择完成。缺少对应actions能力时请说明需要原生客户端或兼容的系统应用。`

func clientToolPlannerPrompt(ctx context.Context) string {
	if clientPermissions(ctx) != nil {
		return toolPlannerPrompt + "\n" + clientPermissionGuidance
	}
	return toolPlannerPrompt
}
