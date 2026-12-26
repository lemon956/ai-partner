package companion

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
)

// 工具相关接口在这里统一注册。直接调用、设备回执和外部事件入口各自有不同的身份要求。
func (s *Server) registerToolRoutes() {
	s.route("POST /api/time/resolve", s.resolveTimeAPI)
	s.route("GET /api/tools", s.toolsList)
	s.route("POST /api/tools/execute", s.tracedOperation("manual_tool", s.executeToolAPI))
	s.route("GET /api/conversations/{id}/tool-runs", s.toolRunsAPI)
	s.route("GET /api/reminders", s.retiredReminderAPI)
	s.route("POST /api/reminders", s.retiredReminderAPI)
	s.route("PUT /api/reminders/{id}", s.retiredReminderAPI)
	s.route("DELETE /api/reminders/{id}", s.retiredReminderAPI)
	s.route("GET /api/notifications", s.notificationsAPI)
	s.route("POST /api/notifications/{id}/read", s.readNotificationAPI)
	s.route("POST /api/notifications/{id}/retry", s.retryNotificationAPI)
	s.route("GET /api/calendar/events", s.calendarEventsAPI)
	s.route("POST /api/calendar/events", s.tracedOperation("calendar_create", s.createCalendarAPI))
	s.route("PUT /api/calendar/events/{id}", s.tracedOperation("calendar_update", s.updateCalendarAPI))
	s.route("DELETE /api/calendar/events/{id}", s.tracedOperation("calendar_cancel", s.cancelCalendarAPI))
	s.route("POST /api/calendar/events/{id}/retry", s.tracedOperation("calendar_retry", s.retryCalendarAPI))
	s.route("POST /api/devices/{id}/calendar/snapshot", s.calendarSnapshotAPI)
	s.route("GET /api/devices", s.devicesAPI)
	s.route("POST /api/devices", s.registerDeviceAPI)
	s.route("POST /api/devices/{id}/commands/claim", s.claimDeviceAPI)
	s.route("POST /api/devices/{id}/commands/{command}/ack", s.ackDeviceAPI)
	s.route("POST /api/events/{source}", s.receiveEventAPI)
	s.route("GET /api/event-subscriptions", s.subscriptionsAPI)
	s.route("GET /api/push/config", s.pushConfigAPI)
	s.route("POST /api/push/subscriptions", s.subscribePushAPI)
	s.route("DELETE /api/push/subscriptions", s.unsubscribePushAPI)
	s.route("POST /api/admin/push/keys", s.generatePushAPI)
	s.route("POST /api/admin/mcp/discover", s.discoverMCPAPI)
	s.route("POST /api/admin/browser/check", s.checkBrowserAPI)
}

// This check launches a blank temporary tab with the saved runtime. It never
// visits an external page or accepts a connection address from a tool call.
func (s *Server) checkBrowserAPI(w http.ResponseWriter, r *http.Request) error {
	settings, e := s.currentSettings(r.Context())
	if e != nil {
		return e
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	run, e := browserChoice(settings.Tools.Search)
	if e == nil && withBrowser(ctx, run, s.interceptWeb) != nil {
		e = httpError{422, "浏览器未就绪。请确认容器已启动、本机安装了 Chrome 或远程 CDP 可用。"}
	}
	if r.Context().Err() == nil {
		if saveErr := s.Store.saveCheckpoint(r.Context(), "browser", browserCheckKey(settings.Tools.Search, run), s.Store.clockNow(), map[string]bool{"ok": e == nil}); saveErr != nil {
			return saveErr
		}
	}
	if e != nil {
		return e
	}
	writeJSON(w, 200, map[string]any{"runtime": run.kind, "ready": true})
	return nil
}

func (s *Server) resolveTimeAPI(w http.ResponseWriter, r *http.Request) error {
	var v struct {
		Date     string `json:"date"`
		Time     string `json:"time"`
		Timezone string `json:"timezone"`
	}
	if err := readInput(w, r, &v); err != nil {
		return err
	}
	loc, err := time.LoadLocation(v.Timezone)
	if err != nil {
		return httpError{422, "时区无效"}
	}
	day, err := time.ParseInLocation("2006-01-02", v.Date, loc)
	if err != nil {
		return httpError{422, "日期无效"}
	}
	if _, err := time.Parse("15:04", v.Time); err != nil {
		return httpError{422, "时刻无效"}
	}
	at := wallTime(day, v.Time, loc)
	if at.IsZero() {
		return httpError{422, "该当地时刻因夏令时切换不存在，请选择其他时间"}
	}
	writeJSON(w, 200, map[string]string{"at": at.In(loc).Format(time.RFC3339), "timezone": v.Timezone})
	return nil
}
func (s *Server) toolsList(w http.ResponseWriter, r *http.Request) error {
	settings, err := s.currentSettings(r.Context())
	if err != nil {
		return err
	}
	var media []ToolDefinition
	if settings.Bindings["tools"].Mode != "off" {
		for _, d := range s.newMediaTurn(settings).definitions() {
			if generationRole(d.Name) != "" {
				media = append(media, d)
			}
		}
	}
	writeJSON(w, 200, map[string]any{"enabled": settings.Tools.Enabled, "tools": s.ToolDefinitions(r.Context(), settings.Tools), "chat_media_tools": media, "timezone": settings.Tools.Timezone})
	return nil
}
func (s *Server) executeToolAPI(w http.ResponseWriter, r *http.Request) error {
	var v struct {
		Name           string          `json:"name"`
		Arguments      json.RawMessage `json:"arguments"`
		IdempotencyKey string          `json:"idempotency_key"`
	}
	if err := readInput(w, r, &v); err != nil {
		return err
	}
	if !validLength(v.Name, 1, 200) || !validLength(v.IdempotencyKey, 1, 160) {
		return httpError{422, "工具名和请求幂等标识不能为空"}
	}
	settings, err := s.currentSettings(r.Context())
	if err != nil {
		return err
	}
	run, err := s.ExecuteTool(r.Context(), v.Name, v.Arguments, "manual:"+v.IdempotencyKey, "", "", settings.Tools)
	if err != nil {
		return err
	}
	writeJSON(w, 200, run)
	return nil
}
func (s *Server) toolRunsAPI(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	v, err := s.Store.ToolRuns(r.Context(), id)
	if err == nil {
		// Display past maps in the unified timeline; never rebind a pending action.
		for i, run := range v {
			if run.Name != "device.get_location" && run.Name != "device.open_map" {
				continue
			}
			var result map[string]any
			if json.Unmarshal(run.Result, &result) == nil && (result["status"] == "located" || result["status"] == "opened") && result["conversation_id"] != id {
				result["conversation_id"] = id
				v[i].Result = mustJSON(result)
			}
		}
		writeJSON(w, 200, v)
	}
	return err
}

// 读取客户端所见的资源版本，用于避免旧请求覆盖新的日程状态。
func readVersion(w http.ResponseWriter, r *http.Request) (int, error) {
	var v struct {
		Version int `json:"version"`
	}
	err := readInput(w, r, &v)
	if err == nil && v.Version < 1 {
		err = httpError{422, "须提供当前版本"}
	}
	return v.Version, err
}
func (s *Server) notificationsAPI(w http.ResponseWriter, r *http.Request) error {
	v, err := s.Store.Notifications(r.Context())
	if err == nil {
		writeJSON(w, 200, v)
	}
	return err
}
func (s *Server) readNotificationAPI(w http.ResponseWriter, r *http.Request) error {
	_, err := s.Store.db.ExecContext(r.Context(), `UPDATE notifications SET read_at=COALESCE(read_at,now()) WHERE id=$1`, r.PathValue("id"))
	if err == nil {
		writeJSON(w, 200, map[string]bool{"read": true})
	}
	return err
}
func (s *Server) retryNotificationAPI(w http.ResponseWriter, r *http.Request) error {
	var retired bool
	if err := s.Store.db.QueryRowContext(r.Context(), `SELECT EXISTS(SELECT 1 FROM notifications n JOIN reminders r ON r.id=n.reminder_id WHERE n.id=$1 AND r.origin='user')`, r.PathValue("id")).Scan(&retired); err != nil {
		return err
	}
	if retired {
		return httpError{410, "独立提醒已停用，历史通知不能重新投递；请在系统日历安排日程"}
	}
	_, err := s.Store.db.ExecContext(r.Context(), `UPDATE notification_outbox o SET state='pending',attempts=0,available_at=now(),error='' FROM notifications n JOIN reminders r ON r.id=n.reminder_id WHERE o.notification_id=n.id AND n.id=$1 AND o.state='failed' AND o.reminder_version=r.version AND r.status<>'cancelled'`, r.PathValue("id"))
	if err == nil {
		writeJSON(w, 200, map[string]bool{"queued": true})
	}
	return err
}
func (s *Server) calendarEventsAPI(w http.ResponseWriter, r *http.Request) error {
	from, to := time.Now().AddDate(0, -1, 0), time.Now().AddDate(0, 3, 0)
	var err error
	if v := r.URL.Query().Get("from"); v != "" {
		from, err = time.Parse(time.RFC3339, v)
		if err != nil {
			return httpError{422, "开始时间无效"}
		}
	}
	if v := r.URL.Query().Get("to"); v != "" {
		to, err = time.Parse(time.RFC3339, v)
		if err != nil {
			return httpError{422, "结束时间无效"}
		}
	}
	if !to.After(from) || to.Sub(from) > 366*24*time.Hour {
		return httpError{422, "查询范围须为一年以内"}
	}
	v, err := s.Store.CalendarEvents(r.Context(), from, to)
	if err == nil {
		writeJSON(w, 200, v)
	}
	return err
}
func (s *Server) createCalendarAPI(w http.ResponseWriter, r *http.Request) error {
	return s.putCalendarAPI(w, r, "")
}
func (s *Server) updateCalendarAPI(w http.ResponseWriter, r *http.Request) error {
	return s.putCalendarAPI(w, r, r.PathValue("id"))
}
func (s *Server) putCalendarAPI(w http.ResponseWriter, r *http.Request, id string) error {
	var v CalendarInput
	if err := readInput(w, r, &v); err != nil {
		return err
	}
	settings, err := s.currentSettings(r.Context())
	if err != nil {
		return err
	}
	value, err := s.Store.PutCalendarEvent(r.Context(), id, v, settings.Tools)
	if err == nil {
		writeJSON(w, 200, value)
	}
	return err
}
func (s *Server) cancelCalendarAPI(w http.ResponseWriter, r *http.Request) error {
	v, err := readVersion(w, r)
	if err != nil {
		return err
	}
	err = s.Store.CancelCalendarEvent(r.Context(), r.PathValue("id"), v)
	if err == nil {
		w.WriteHeader(204)
	}
	return err
}
func (s *Server) retryCalendarAPI(w http.ResponseWriter, r *http.Request) error {
	v, err := s.Store.CalendarEvent(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	v.IdempotencyKey = "retry:" + identifier()
	if v.Status == "cancelled" {
		err = s.Store.CancelCalendarEvent(r.Context(), v.ID, v.Version)
	} else {
		settings, e := s.currentSettings(r.Context())
		if e != nil {
			return e
		}
		_, err = s.Store.PutCalendarEvent(r.Context(), v.ID, v.CalendarInput, settings.Tools)
	}
	if err == nil {
		writeJSON(w, 200, map[string]bool{"queued": true})
	}
	return err
}
func (s *Server) devicesAPI(w http.ResponseWriter, r *http.Request) error {
	v, err := s.Store.Devices(r.Context())
	if err == nil {
		writeJSON(w, 200, v)
	}
	return err
}
func (s *Server) registerDeviceAPI(w http.ResponseWriter, r *http.Request) error {
	var v Device
	if err := readInput(w, r, &v); err != nil {
		return err
	}
	if err := s.Store.RegisterDevice(r.Context(), v); err != nil {
		return err
	}
	writeJSON(w, 200, map[string]bool{"registered": true})
	return nil
}
func (s *Server) claimDeviceAPI(w http.ResponseWriter, r *http.Request) error {
	v, err := s.Store.ClaimDeviceCommand(r.Context(), r.PathValue("id"))
	if err == nil {
		writeJSON(w, 200, v)
	}
	return err
}
func (s *Server) ackDeviceAPI(w http.ResponseWriter, r *http.Request) error {
	var v DeviceAck
	if err := readInput(w, r, &v); err != nil {
		return err
	}
	err := s.Store.AckDeviceCommand(r.Context(), r.PathValue("id"), r.PathValue("command"), v)
	if err == nil {
		writeJSON(w, 200, map[string]bool{"acknowledged": true})
	}
	return err
}

// 外部系统回调不依赖浏览器登录会话，需单独验证来源凭据。
func (s *Server) eventWebhookAuthorized(r *http.Request) bool {
	if r.Method != "POST" || !strings.HasPrefix(r.URL.Path, "/api/events/") {
		return false
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/events/")
	if !profileIDPattern.MatchString(id) {
		return false
	}
	settings, err := s.currentSettings(r.Context())
	if err != nil {
		return false
	}
	for _, source := range settings.Tools.EventSources {
		if source.ID == id && source.Kind == "webhook" {
			key := s.toolSecret(source.APIKeyEnv)
			return len(key) >= 16 && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+key)) == 1
		}
	}
	return false
}
func (s *Server) receiveEventAPI(w http.ResponseWriter, r *http.Request) error {
	var v struct {
		ID   string          `json:"id"`
		Data json.RawMessage `json:"data"`
	}
	if err := readInput(w, r, &v); err != nil {
		return err
	}
	settings, err := s.currentSettings(r.Context())
	if err != nil {
		return err
	}
	found := false
	for _, source := range settings.Tools.EventSources {
		found = found || (source.ID == r.PathValue("source") && source.Kind == "webhook")
	}
	if !found {
		return httpError{404, "事件源不存在"}
	}
	n, err := s.Store.ProcessEvent(r.Context(), r.PathValue("source"), v.ID, v.Data, false, time.Now())
	if err == nil {
		writeJSON(w, 200, map[string]int{"triggered": n})
	}
	return err
}
func (s *Server) subscriptionsAPI(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.Store.db.QueryContext(r.Context(), `SELECT s.id,s.reminder_id,s.source,s.field,s.expected,s.repeat,s.initialized,s.state,s.error,s.next_check_at FROM event_subscriptions s ORDER BY s.updated_at DESC LIMIT 200`)
	if err != nil {
		return err
	}
	defer rows.Close()
	values := []map[string]any{}
	for rows.Next() {
		var id, rid, source, field, state, errorText string
		var expected []byte
		var repeat, initialized bool
		var next time.Time
		if err := rows.Scan(&id, &rid, &source, &field, &expected, &repeat, &initialized, &state, &errorText, &next); err != nil {
			return err
		}
		var value any
		if expected != nil {
			_ = json.Unmarshal(expected, &value)
		}
		values = append(values, map[string]any{"id": id, "reminder_id": rid, "source": source, "field": field, "expected": value, "repeat": repeat, "initialized": initialized, "state": state, "error": errorText, "next_check_at": stamp(next)})
	}
	if rows.Err() != nil {
		return rows.Err()
	}
	writeJSON(w, 200, values)
	return nil
}
func (s *Server) pushConfigAPI(w http.ResponseWriter, r *http.Request) error {
	v, err := s.currentSettings(r.Context())
	if err == nil {
		writeJSON(w, 200, map[string]string{"public_key": v.Tools.Notifications.PushPublicKey})
	}
	return err
}
func (s *Server) subscribePushAPI(w http.ResponseWriter, r *http.Request) error {
	var v webpush.Subscription
	if err := readInput(w, r, &v); err != nil {
		return err
	}
	if err := s.Store.SavePushSubscription(r.Context(), v); err != nil {
		return err
	}
	writeJSON(w, 200, map[string]bool{"subscribed": true})
	return nil
}
func (s *Server) unsubscribePushAPI(w http.ResponseWriter, r *http.Request) error {
	var v struct {
		Endpoint string `json:"endpoint"`
	}
	if err := readInput(w, r, &v); err != nil {
		return err
	}
	_, err := s.Store.db.ExecContext(r.Context(), `DELETE FROM push_subscriptions WHERE endpoint=$1`, v.Endpoint)
	if err == nil {
		w.WriteHeader(204)
	}
	return err
}
func (s *Server) generatePushAPI(w http.ResponseWriter, r *http.Request) error {
	var v struct {
		Revision string `json:"revision"`
	}
	if err := readInput(w, r, &v); err != nil {
		return err
	}
	if err := s.GeneratePushKeys(v.Revision); err != nil {
		return err
	}
	return s.adminConfig(w, r)
}

func (s *Server) calendarSnapshotAPI(w http.ResponseWriter, r *http.Request) error {
	var v CalendarSnapshot
	// Calendar windows can contain many events; keep this independent of the small tool payload limit.
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&v); err != nil {
		return httpError{422, "日历快照无效或超过 2 MiB"}
	}
	settings, err := s.currentSettings(r.Context())
	if err != nil {
		return err
	}
	if err = s.Store.ImportCalendarSnapshot(r.Context(), r.PathValue("id"), v, settings.Tools); err != nil {
		return err
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
	return nil
}

// 保留旧客户端入口的明确提示，防止继续通过旧提醒路径创建记录。
func (s *Server) retiredReminderAPI(w http.ResponseWriter, r *http.Request) error {
	return httpError{410, "独立提醒已移除，请使用系统日历日程；请更新客户端并连接可写的系统日历"}
}
