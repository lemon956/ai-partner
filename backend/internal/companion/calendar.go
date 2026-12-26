package companion

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

type CalendarInput struct {
	Title               string `json:"title"`
	Description         string `json:"description"`
	StartsAt            string `json:"starts_at"`
	EndsAt              string `json:"ends_at"`
	Timezone            string `json:"timezone"`
	Location            string `json:"location"`
	Target              string `json:"target"`
	IdempotencyKey      string `json:"idempotency_key"`
	Version             int    `json:"version"`
	RemindBeforeMinutes *int   `json:"remind_before_minutes,omitempty"`
}

// CalendarEvent 保存服务端事件及版本信息。目标为系统日历时还需独立跟踪设备同步状态。
type CalendarEvent struct {
	ID string `json:"id"`
	CalendarInput
	ExternalID string `json:"external_id"`
	SyncState  string `json:"sync_state"`
	SyncError  string `json:"sync_error"`
	Status     string `json:"status"`
}

const calendarColumns = `id,title,description,starts_at,ends_at,timezone,location,target,idempotency_key,version,external_id,sync_state,sync_error,status,native_remind_minutes`

func scanCalendar(row scanner) (CalendarEvent, error) {
	var v CalendarEvent
	var a, b time.Time
	err := row.Scan(&v.ID, &v.Title, &v.Description, &a, &b, &v.Timezone, &v.Location, &v.Target, &v.IdempotencyKey, &v.Version, &v.ExternalID, &v.SyncState, &v.SyncError, &v.Status, &v.RemindBeforeMinutes)
	v.StartsAt = stamp(a)
	v.EndsAt = stamp(b)
	return v, err
}
func (s *Store) CalendarEvent(ctx context.Context, id string) (CalendarEvent, error) {
	return scanCalendar(s.db.QueryRowContext(ctx, `SELECT `+calendarColumns+` FROM calendar_events WHERE id=$1`, id))
}
func (s *Store) CalendarEvents(ctx context.Context, from, to time.Time) ([]CalendarEvent, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+calendarColumns+` FROM calendar_events WHERE ends_at>$1 AND starts_at<$2 ORDER BY starts_at LIMIT 500`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []CalendarEvent{}
	for rows.Next() {
		v, e := scanCalendar(rows)
		if e != nil {
			return nil, e
		}
		result = append(result, v)
	}
	return result, rows.Err()
}
func (v *CalendarInput) Validate(settings ToolSettings) error {
	v.Title = strings.TrimSpace(v.Title)
	if v.Timezone == "" {
		v.Timezone = settings.Timezone
	}
	if !strings.HasPrefix(v.Target, "device:") {
		return httpError{422, "请选择已连接的系统日历；不再创建仅保存在应用内的日程"}
	}
	if v.RemindBeforeMinutes == nil {
		zero := 0
		v.RemindBeforeMinutes = &zero
	}
	if !validLength(v.Title, 1, 200) || !validLength(v.Description, 0, 4000) || !validLength(v.Location, 0, 300) || !validLength(v.Target, 1, 512) || !validLength(v.IdempotencyKey, 1, 160) {
		return httpError{422, "日历事件字段无效"}
	}
	if _, err := time.LoadLocation(v.Timezone); err != nil {
		return httpError{422, "日历时区无效"}
	}
	a, err := time.Parse(time.RFC3339, v.StartsAt)
	if err != nil {
		return httpError{422, "日历开始时间须包含时区偏移"}
	}
	b, err := time.Parse(time.RFC3339, v.EndsAt)
	if err != nil || !b.After(a) || b.Sub(a) > 366*24*time.Hour {
		return httpError{422, "结束时间须晚于开始时间，跨度最多一年"}
	}
	if v.RemindBeforeMinutes != nil && (*v.RemindBeforeMinutes < 0 || *v.RemindBeforeMinutes > 10080) {
		return httpError{422, "日历提前提醒须为 0–10080 分钟"}
	}
	return nil
}

// 从目标字段解析设备和日历标识，核对该设备最近登记的日历列表后再排队。
func queueCalendarDevice(ctx context.Context, tx *sql.Tx, id string, version int, target, action string, value any) error {
	if target == "partner" {
		return nil
	}
	if !strings.HasPrefix(target, "device:") {
		return httpError{422, "请选择已连接设备中的系统日历"}
	}
	parts := strings.SplitN(strings.TrimPrefix(target, "device:"), "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return httpError{422, "设备日历目标无效"}
	}
	var calendars []byte
	if err := tx.QueryRowContext(ctx, `SELECT calendars FROM devices WHERE id=$1`, parts[0]).Scan(&calendars); err != nil {
		return httpError{422, "日历设备不存在，请先从设备连接"}
	}
	var list []DeviceCalendar
	_ = json.Unmarshal(calendars, &list)
	found := false
	for _, c := range list {
		found = found || (c.ID == parts[1] && c.Writable && (action == "delete" || c.SupportsReminders == nil || *c.SupportsReminders))
	}
	if !found {
		return httpError{422, "设备日历不存在或不可写，请刷新设备授权"}
	}
	args, _ := json.Marshal(map[string]any{"event": value, "calendar_id": parts[1], "marker": "partner:" + id})
	if _, err := tx.ExecContext(ctx, `UPDATE device_commands SET state='superseded',updated_at=now() WHERE event_id=$1 AND state IN ('pending','running')`, id); err != nil {
		return err
	}
	commandID := identifier()
	bindAgentTrace(ctx, "calendar:", commandID)
	_, err := tx.ExecContext(ctx, `INSERT INTO device_commands(id,device_id,event_id,event_version,action,arguments) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT DO NOTHING`, commandID, parts[0], id, version, action, string(args))
	return err
}

// PutCalendarEvent 将事件版本变更和对应设备命令放在一个事务里，避免一方写入成功另一方丢失。
func (s *Store) PutCalendarEvent(ctx context.Context, id string, v CalendarInput, settings ToolSettings) (CalendarEvent, error) {
	if err := v.Validate(settings); err != nil {
		return CalendarEvent{}, err
	}
	saved := id
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		var existing string
		if id == "" {
			err := tx.QueryRowContext(ctx, `SELECT id FROM calendar_events WHERE idempotency_key=$1`, v.IdempotencyKey).Scan(&existing)
			if err == nil {
				saved = existing
				return nil
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
		}
		a, _ := time.Parse(time.RFC3339, v.StartsAt)
		b, _ := time.Parse(time.RFC3339, v.EndsAt)
		sync := "local"
		if v.Target != "partner" {
			sync = "pending"
		}
		version := 1
		externalID := ""
		if id == "" {
			saved = identifier()
			if err := tx.QueryRowContext(ctx, `INSERT INTO calendar_events(id,title,description,starts_at,ends_at,timezone,location,target,idempotency_key,sync_state,native_remind_minutes) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) ON CONFLICT(idempotency_key) DO NOTHING RETURNING id`, saved, v.Title, v.Description, a, b, v.Timezone, v.Location, v.Target, v.IdempotencyKey, sync, v.RemindBeforeMinutes).Scan(&saved); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return tx.QueryRowContext(ctx, `SELECT id FROM calendar_events WHERE idempotency_key=$1`, v.IdempotencyKey).Scan(&saved)
				}
				return err
			}
		} else {
			var oldTarget string
			if err := tx.QueryRowContext(ctx, `SELECT target,external_id FROM calendar_events WHERE id=$1 FOR UPDATE`, id).Scan(&oldTarget, &externalID); err != nil {
				return err
			}
			if oldTarget != v.Target && oldTarget != "partner" {
				return httpError{422, "编辑时不能迁移目标日历，请在原日历取消后新建"}
			}
			err := tx.QueryRowContext(ctx, `UPDATE calendar_events SET title=$2,description=$3,starts_at=$4,ends_at=$5,timezone=$6,location=$7,sync_state=$8,sync_error='',status='active',native_remind_minutes=$10,target=$11,version=version+1,updated_at=now() WHERE id=$1 AND version=$9 RETURNING version`, id, v.Title, v.Description, a, b, v.Timezone, v.Location, sync, v.Version, v.RemindBeforeMinutes, v.Target).Scan(&version)
			if errors.Is(err, sql.ErrNoRows) {
				return httpError{409, "日历事件已被修改，请刷新"}
			}
			if err != nil {
				return err
			}
			if _, err = tx.ExecContext(ctx, `UPDATE reminders SET status='cancelled',next_run_at=NULL,version=version+1,updated_at=now() WHERE event_id=$1 AND status<>'cancelled'`, id); err != nil {
				return err
			}
			if _, err = tx.ExecContext(ctx, `UPDATE notification_outbox SET state='cancelled',lease_token=NULL,lease_until=NULL WHERE state IN ('pending','sending') AND notification_id IN (SELECT n.id FROM notifications n JOIN reminders r ON n.reminder_id=r.id WHERE r.event_id=$1)`, id); err != nil {
				return err
			}
		}
		event := CalendarEvent{ID: saved, CalendarInput: v, ExternalID: externalID, SyncState: sync, Status: "active"}
		event.Version = version
		if err := queueCalendarDevice(ctx, tx, saved, version, v.Target, "upsert", event); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return CalendarEvent{}, err
	}
	return s.CalendarEvent(ctx, saved)
}

// CancelCalendarEvent 按调用方所见版本取消，避免旧页面误删其他端刚刚改过的事件。
func (s *Store) CancelCalendarEvent(ctx context.Context, id string, version int) error {
	return s.transaction(ctx, func(tx *sql.Tx) error {
		var target string
		var current int
		err := tx.QueryRowContext(ctx, `UPDATE calendar_events SET status='cancelled',sync_state=CASE WHEN target='partner' THEN 'local' ELSE 'pending' END,version=version+1,updated_at=now() WHERE id=$1 AND version=$2 RETURNING target,version`, id, version).Scan(&target, &current)
		if errors.Is(err, sql.ErrNoRows) {
			return httpError{409, "日历事件已改变，请刷新"}
		}
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE reminders SET status='cancelled',version=version+1,updated_at=now() WHERE event_id=$1`, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE notification_outbox SET state='cancelled',lease_token=NULL,lease_until=NULL WHERE state IN ('pending','sending') AND notification_id IN (SELECT n.id FROM notifications n JOIN reminders r ON n.reminder_id=r.id WHERE r.event_id=$1)`, id); err != nil {
			return err
		}
		event, err := scanCalendar(tx.QueryRowContext(ctx, `SELECT `+calendarColumns+` FROM calendar_events WHERE id=$1`, id))
		if err != nil {
			return err
		}
		return queueCalendarDevice(ctx, tx, id, current, target, "delete", event)
	})
}

type DeviceCalendar struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Writable          bool   `json:"writable"`
	SupportsReminders *bool  `json:"supports_reminders,omitempty"`
	Default           bool   `json:"default,omitempty"`
	AccountType       string `json:"account_type,omitempty"`
}
type Device struct {
	ID           string           `json:"id"`
	Name         string           `json:"name"`
	Platform     string           `json:"platform"`
	Capabilities []string         `json:"capabilities"`
	Calendars    []DeviceCalendar `json:"calendars"`
	LastSeenAt   string           `json:"last_seen_at"`
}

func (s *Store) RegisterDevice(ctx context.Context, v Device) error {
	if !profileIDPattern.MatchString(v.ID) || !validLength(v.Name, 1, 100) || !validLength(v.Platform, 1, 30) || len(v.Capabilities) > 20 || len(v.Calendars) > 100 {
		return httpError{422, "设备信息无效"}
	}
	for _, c := range v.Calendars {
		if !validLength(c.ID, 1, 300) || !validLength(c.Name, 1, 200) {
			return httpError{422, "设备日历信息无效"}
		}
	}
	capabilities, _ := json.Marshal(v.Capabilities)
	calendars, _ := json.Marshal(v.Calendars)
	_, err := s.db.ExecContext(ctx, `INSERT INTO devices(id,name,platform,capabilities,calendars) VALUES($1,$2,$3,$4,$5) ON CONFLICT(id) DO UPDATE SET name=$2,platform=$3,capabilities=$4,calendars=$5,last_seen_at=now()`, v.ID, v.Name, v.Platform, string(capabilities), string(calendars))
	return err
}
func (s *Store) Devices(ctx context.Context) ([]Device, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,name,platform,capabilities,calendars,last_seen_at FROM devices ORDER BY last_seen_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Device{}
	for rows.Next() {
		var v Device
		var caps, cals []byte
		var seen time.Time
		if err := rows.Scan(&v.ID, &v.Name, &v.Platform, &caps, &cals, &seen); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(caps, &v.Capabilities)
		_ = json.Unmarshal(cals, &v.Calendars)
		v.LastSeenAt = stamp(seen)
		result = append(result, v)
	}
	return result, rows.Err()
}

type DeviceCommand struct {
	ID           string          `json:"id"`
	DeviceID     string          `json:"device_id"`
	EventID      string          `json:"event_id"`
	EventVersion int             `json:"event_version"`
	Action       string          `json:"action"`
	Arguments    json.RawMessage `json:"arguments"`
	LeaseToken   string          `json:"lease_token"`
	Attempts     int             `json:"attempts"`
}

// ClaimDeviceCommand 为当前设备领取一条可执行命令，租约用于处理领取后应用异常退出的情况。
func (s *Store) ClaimDeviceCommand(ctx context.Context, device string) (*DeviceCommand, error) {
	var value *DeviceCommand
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		var found string
		if err := tx.QueryRowContext(ctx, `UPDATE devices SET last_seen_at=now() WHERE id=$1 RETURNING id`, device).Scan(&found); err != nil {
			return err
		}
		// 先检查有效租约，设备串行处理日历变更，防止同一事件的多个版本乱序执行。
		// A device processes one command at a time. Expired leases are reclaimable.
		var busy bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM device_commands WHERE device_id=$1 AND state='running' AND lease_until>now())`, device).Scan(&busy); err != nil {
			return err
		}
		if busy {
			return nil
		}
		v := DeviceCommand{}
		var args []byte
		err := tx.QueryRowContext(ctx, `UPDATE device_commands SET state='running',attempts=attempts+1,lease_until=now()+interval '60 seconds',lease_token=$2,updated_at=now() WHERE id=(SELECT id FROM device_commands WHERE device_id=$1 AND attempts<5 AND (state='pending' OR (state='running' AND lease_until<now())) ORDER BY created_at FOR UPDATE SKIP LOCKED LIMIT 1) RETURNING id,device_id,event_id,event_version,action,arguments,lease_token,attempts`, device, identifier()).Scan(&v.ID, &v.DeviceID, &v.EventID, &v.EventVersion, &v.Action, &args, &v.LeaseToken, &v.Attempts)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		v.Arguments = args
		value = &v
		return nil
	})
	if err == nil && value != nil {
		_, claim := beginAgentSpan(s.resumeAgentTrace(ctx, "calendar:", value.ID), "calendar_claim")
		claim.end("ok", spanFields{"number": value.Attempts})
	}
	return value, err
}

type DeviceAck struct {
	LeaseToken string `json:"lease_token"`
	Success    bool   `json:"success"`
	ExternalID string `json:"external_id"`
	Error      string `json:"error"`
}

// AckDeviceCommand 把设备执行结果关联到原命令和事件版本，供聊天回执与日程页共同读取。
func (s *Store) AckDeviceCommand(ctx context.Context, device, id string, v DeviceAck) error {
	if !validLength(v.LeaseToken, 1, 100) || !validLength(v.ExternalID, 0, 512) || !validLength(v.Error, 0, 1000) {
		return httpError{422, "设备回执无效"}
	}
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		if v.Success {
			var action string
			err := tx.QueryRowContext(ctx, "SELECT action FROM device_commands WHERE id=$1 AND device_id=$2 AND lease_token=$3 AND state='running' AND lease_until>now() FOR UPDATE", id, device, v.LeaseToken).Scan(&action)
			if errors.Is(err, sql.ErrNoRows) {
				return httpError{409, "设备命令已过期或被替代，请重新同步"}
			}
			if err != nil {
				return err
			}
			if action == "upsert" && strings.TrimSpace(v.ExternalID) == "" {
				return httpError{422, "目标日历写入回执缺少系统日程标识，不能标记已同步"}
			}
		}
		var eventID string
		var version int
		state := "failed"
		sync := "failed"
		if v.Success {
			state = "succeeded"
			sync = "synced"
		}
		err := tx.QueryRowContext(ctx, `UPDATE device_commands SET state=$4,error=$5,result=$6,lease_until=NULL,lease_token=NULL,updated_at=now() WHERE id=$1 AND device_id=$2 AND lease_token=$3 AND state='running' AND lease_until>now() RETURNING event_id,event_version`, id, device, v.LeaseToken, state, v.Error, `{"external_id":`+string(mustJSON(v.ExternalID))+`}`).Scan(&eventID, &version)
		if errors.Is(err, sql.ErrNoRows) {
			return httpError{409, "设备命令已过期或被替代，请重新同步"}
		}
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE calendar_events SET sync_state=$3,sync_error=$4,external_id=CASE WHEN $5<>'' THEN $5 ELSE external_id END,updated_at=now() WHERE id=$1 AND version=$2`, eventID, version, sync, v.Error, v.ExternalID)
		return err
	})
	if err == nil {
		_, ack := beginAgentSpan(s.resumeAgentTrace(ctx, "calendar:", id), "calendar_receipt")
		if v.Success {
			ack.end("ok", nil)
		} else {
			ack.end("failed", nil)
		}
	}
	return err
}
func mustJSON(v any) []byte { raw, _ := json.Marshal(v); return raw }
