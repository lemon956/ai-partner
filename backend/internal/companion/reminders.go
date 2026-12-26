package companion

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

type ReminderInput struct {
	Title          string   `json:"title"`
	Body           string   `json:"body"`
	Timezone       string   `json:"timezone"`
	Schedule       Schedule `json:"schedule"`
	Channels       []string `json:"channels"`
	EventID        string   `json:"event_id,omitempty"`
	OffsetMinutes  int      `json:"offset_minutes"`
	IdempotencyKey string   `json:"idempotency_key"`
	Version        int      `json:"version"`
}
type Reminder struct {
	ID string `json:"id"`
	ReminderInput
	NextRunAt *string `json:"next_run_at"`
	Status    string  `json:"status"`
	CreatedAt string  `json:"created_at"`
}

func (v *ReminderInput) Validate(settings ToolSettings, at time.Time) error {
	v.Title = strings.TrimSpace(v.Title)
	v.Body = strings.TrimSpace(v.Body)
	if !validLength(v.Title, 1, 200) || !validLength(v.Body, 0, 4000) || !validLength(v.IdempotencyKey, 1, 160) {
		return httpError{422, "标题、内容或幂等标识无效"}
	}
	if v.Timezone == "" {
		v.Timezone = settings.Timezone
	}
	if v.EventID != "" {
		v.Schedule = Schedule{Frequency: "event"}
	}
	if err := v.Schedule.Validate(v.Timezone, at); err != nil {
		return httpError{422, err.Error()}
	}
	if v.OffsetMinutes < 0 || v.OffsetMinutes > 10080 {
		return httpError{422, "提前提醒最多为 7 天"}
	}
	if len(v.Channels) == 0 {
		v.Channels = []string{"in_app"}
	}
	if len(v.Channels) > 3 {
		return httpError{422, "提醒渠道过多"}
	}
	seen := map[string]bool{}
	for _, c := range v.Channels {
		if seen[c] {
			return httpError{422, "提醒渠道重复"}
		}
		seen[c] = true
		switch c {
		case "in_app":
		case "webhook":
			if settings.Notifications.WebhookURL == "" {
				return httpError{422, "请先配置页面外通知的 Webhook 地址"}
			}
		case "web_push":
			if settings.Notifications.PushPublicKey == "" {
				return httpError{422, "请先配置 Web Push 并在设备启用通知"}
			}
		default:
			return httpError{422, "通知渠道无效"}
		}
	}
	return nil
}

const reminderColumns = `id,title,body,timezone,schedule,channels,COALESCE(event_id,''),offset_minutes,idempotency_key,version,next_run_at,status,created_at`

func scanReminder(row scanner) (Reminder, error) {
	var v Reminder
	var schedule, channels []byte
	var due sql.NullTime
	var created time.Time
	err := row.Scan(&v.ID, &v.Title, &v.Body, &v.Timezone, &schedule, &channels, &v.EventID, &v.OffsetMinutes, &v.IdempotencyKey, &v.Version, &due, &v.Status, &created)
	if err != nil {
		return v, err
	}
	if err = json.Unmarshal(schedule, &v.Schedule); err != nil {
		return v, err
	}
	if err = json.Unmarshal(channels, &v.Channels); err != nil {
		return v, err
	}
	if due.Valid {
		s := stamp(due.Time)
		v.NextRunAt = &s
	}
	v.CreatedAt = stamp(created)
	return v, nil
}
func (s *Store) Reminder(ctx context.Context, id string) (Reminder, error) {
	return scanReminder(s.db.QueryRowContext(ctx, `SELECT `+reminderColumns+` FROM reminders WHERE id=$1`, id))
}
func (s *Store) Reminders(ctx context.Context) ([]Reminder, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+reminderColumns+` FROM reminders WHERE origin='user' ORDER BY CASE WHEN status='active' THEN 0 ELSE 1 END,next_run_at NULLS LAST,created_at DESC LIMIT 500`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Reminder{}
	for rows.Next() {
		v, e := scanReminder(rows)
		if e != nil {
			return nil, e
		}
		result = append(result, v)
	}
	return result, rows.Err()
}
func reminderDue(ctx context.Context, tx *sql.Tx, v ReminderInput, at time.Time) (time.Time, error) {
	if v.EventID != "" {
		var starts time.Time
		var state string
		if err := tx.QueryRowContext(ctx, `SELECT starts_at,status FROM calendar_events WHERE id=$1 FOR SHARE`, v.EventID).Scan(&starts, &state); err != nil {
			return time.Time{}, httpError{422, "关联日历事件不存在"}
		}
		if state != "active" {
			return time.Time{}, httpError{422, "日历事件已取消"}
		}
		return starts.Add(-time.Duration(v.OffsetMinutes) * time.Minute), nil
	}
	return v.Schedule.Next(at, v.Timezone)
}

// 在调用方的事务内写入计划，便于与来源事件的处理结果一起提交。
func putReminderTx(ctx context.Context, tx *sql.Tx, id string, v ReminderInput, at time.Time) (string, error) {
	if id == "" {
		var existing string
		err := tx.QueryRowContext(ctx, `SELECT id FROM reminders WHERE idempotency_key=$1`, v.IdempotencyKey).Scan(&existing)
		if err == nil {
			return existing, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return "", err
		}
	}
	for _, channel := range v.Channels {
		if channel == "web_push" {
			var subscribed bool
			if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM push_subscriptions)`).Scan(&subscribed); err != nil {
				return "", err
			}
			if !subscribed {
				return "", httpError{422, "尚无启用 Web 通知的设备，请先在客户端设备页启用"}
			}
		}
	}
	due, err := reminderDue(ctx, tx, v, at)
	if err != nil {
		return "", err
	}
	if v.Schedule.Frequency != "event" && (due.IsZero() || !due.After(at)) {
		return "", httpError{422, "提醒时间必须在未来；请明确日期、时间与时区"}
	}
	var next any
	if !due.IsZero() {
		next = due
	}
	schedule, _ := json.Marshal(v.Schedule)
	channels, _ := json.Marshal(v.Channels)
	if id == "" {
		id = identifier()
		// The unique key also serializes concurrent retries of the same request.
		err = tx.QueryRowContext(ctx, `INSERT INTO reminders(id,title,body,timezone,schedule,channels,event_id,offset_minutes,idempotency_key,next_run_at)
   VALUES($1,$2,$3,$4,$5,$6,NULLIF($7,''),$8,$9,$10) ON CONFLICT(idempotency_key) DO UPDATE SET idempotency_key=EXCLUDED.idempotency_key RETURNING id`, id, v.Title, v.Body, v.Timezone, string(schedule), string(channels), v.EventID, v.OffsetMinutes, v.IdempotencyKey, next).Scan(&id)
	} else {
		result, e := tx.ExecContext(ctx, `UPDATE reminders SET title=$2,body=$3,timezone=$4,schedule=$5,channels=$6,event_id=NULLIF($7,''),offset_minutes=$8,next_run_at=$9,version=version+1,status='active',updated_at=now() WHERE id=$1 AND version=$10`, id, v.Title, v.Body, v.Timezone, string(schedule), string(channels), v.EventID, v.OffsetMinutes, next, v.Version)
		err = e
		if e == nil {
			n, _ := result.RowsAffected()
			if n == 0 {
				return "", httpError{409, "提醒已被修改，请刷新后重试"}
			}
		}
		if err == nil {
			_, err = tx.ExecContext(ctx, `UPDATE notification_outbox SET state='cancelled',lease_token=NULL,lease_until=NULL,updated_at=now() WHERE notification_id IN (SELECT id FROM notifications WHERE reminder_id=$1) AND state IN ('pending','sending')`, id)
		}
	}
	return id, err
}
func (s *Store) PutReminder(ctx context.Context, id string, v ReminderInput, settings ToolSettings) (Reminder, error) {
	at := s.clockNow()
	if err := v.Validate(settings, at); err != nil {
		return Reminder{}, err
	}
	var saved string
	err := s.transaction(ctx, func(tx *sql.Tx) error { var e error; saved, e = putReminderTx(ctx, tx, id, v, at); return e })
	if err != nil {
		return Reminder{}, err
	}
	return s.Reminder(ctx, saved)
}
func (s *Store) CancelReminder(ctx context.Context, id string, version int) error {
	return s.transaction(ctx, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, `UPDATE reminders SET status='cancelled',version=version+1,updated_at=now() WHERE id=$1 AND version=$2`, id, version)
		if err != nil {
			return err
		}
		n, _ := result.RowsAffected()
		if n == 0 {
			return httpError{409, "提醒已被修改或不存在，请刷新"}
		}
		_, err = tx.ExecContext(ctx, `UPDATE notification_outbox SET state='cancelled',lease_token=NULL,lease_until=NULL,updated_at=now() WHERE notification_id IN (SELECT id FROM notifications WHERE reminder_id=$1) AND state IN ('pending','sending')`, id)
		return err
	})
}

type Notification struct {
	Origin         string           `json:"origin"`
	ConversationID string           `json:"conversation_id"`
	ID             string           `json:"id"`
	ReminderID     string           `json:"reminder_id"`
	Title          string           `json:"title"`
	Body           string           `json:"body"`
	ScheduledAt    string           `json:"scheduled_at"`
	CreatedAt      string           `json:"created_at"`
	Read           bool             `json:"read"`
	Delayed        bool             `json:"delayed"`
	Deliveries     []map[string]any `json:"deliveries"`
}

func (s *Store) Notifications(ctx context.Context) ([]Notification, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT n.id,n.conversation_id,COALESCE(n.reminder_id,''),n.title,n.body,n.scheduled_at,n.created_at,n.read_at IS NOT NULL,n.delayed,
  COALESCE((SELECT jsonb_agg(jsonb_build_object('id',o.id,'channel',o.channel,'state',o.state,'attempts',o.attempts,'error',o.error)) FROM notification_outbox o WHERE o.notification_id=n.id),'[]'),COALESCE((SELECT r.origin FROM reminders r WHERE r.id=n.reminder_id),'system')
  FROM notifications n ORDER BY n.created_at DESC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Notification{}
	for rows.Next() {
		var v Notification
		var due, created time.Time
		var deliveries []byte
		if err := rows.Scan(&v.ID, &v.ConversationID, &v.ReminderID, &v.Title, &v.Body, &due, &created, &v.Read, &v.Delayed, &deliveries, &v.Origin); err != nil {
			return nil, err
		}
		v.ScheduledAt = stamp(due)
		v.CreatedAt = stamp(created)
		_ = json.Unmarshal(deliveries, &v.Deliveries)
		result = append(result, v)
	}
	return result, rows.Err()
}

// 把计划的一次触发转换为通知及投递任务。生成记录和送达终端是两个独立阶段。
func queueOccurrence(ctx context.Context, tx *sql.Tx, r Reminder, due time.Time, state string, at time.Time) error {
	var oid string
	err := tx.QueryRowContext(ctx, `INSERT INTO reminder_occurrences(id,reminder_id,scheduled_at,version,state) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING RETURNING id`, identifier(), r.ID, due, r.Version, state).Scan(&oid)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if state == "missed" {
		return nil
	}
	nid := identifier()
	if _, err := tx.ExecContext(ctx, `INSERT INTO notifications(id,occurrence_id,reminder_id,title,body,scheduled_at,delayed,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, nid, oid, r.ID, r.Title, r.Body, due, at.Sub(due) > time.Minute, at); err != nil {
		return err
	}
	for _, channel := range r.Channels {
		if channel == "in_app" {
			continue
		}
		if channel == "web_push" {
			_, err = tx.ExecContext(ctx, `INSERT INTO notification_outbox(id,notification_id,reminder_version,channel,target,available_at) SELECT $1||'-'||id,$2,$3,$4,id,$5 FROM push_subscriptions ON CONFLICT DO NOTHING`, identifier(), nid, r.Version, channel, at)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO notification_outbox(id,notification_id,reminder_version,channel,available_at) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`, identifier(), nid, r.Version, channel, at)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// ScheduleDue 检查已到期计划并推进下一次触发时间，避免同一触发时刻反复入队。
func (s *Store) ScheduleDue(ctx context.Context, at time.Time, settings ToolSettings) (int, error) {
	count := 0
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `SELECT `+reminderColumns+` FROM reminders WHERE status='active' AND next_run_at<=$1 ORDER BY next_run_at FOR UPDATE SKIP LOCKED LIMIT 100`, at)
		if err != nil {
			return err
		}
		values := []Reminder{}
		for rows.Next() {
			v, e := scanReminder(rows)
			if e != nil {
				rows.Close()
				return e
			}
			values = append(values, v)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		for _, v := range values {
			due, _ := time.Parse(time.RFC3339Nano, *v.NextRunAt)
			state := "queued"
			if at.Sub(due) > time.Duration(settings.CatchUpSeconds)*time.Second {
				state = "missed"
			}
			if err := queueOccurrence(ctx, tx, v, due, state, at); err != nil {
				return err
			}
			next, e := v.Schedule.Next(at, v.Timezone)
			if e != nil {
				return e
			}
			var nextValue any
			status := "completed"
			if !next.IsZero() && v.EventID == "" {
				nextValue = next
				status = "active"
			}
			if _, err := tx.ExecContext(ctx, `UPDATE reminders SET next_run_at=$2,status=$3,updated_at=$4 WHERE id=$1`, v.ID, nextValue, status, at); err != nil {
				return err
			}
			count++
		}
		return nil
	})
	return count, err
}
