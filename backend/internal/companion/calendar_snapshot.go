package companion

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// Snapshots are explicit, bounded windows. A failed or truncated read never deletes events.
// CalendarSnapshot 表示一次从设备读取的日历视图，事件身份必须结合来源设备和日历判断。
type CalendarSnapshot struct {
	CalendarID string                  `json:"calendar_id"`
	From       string                  `json:"from"`
	To         string                  `json:"to"`
	CapturedAt string                  `json:"captured_at"`
	Complete   bool                    `json:"complete"`
	Events     []CalendarSnapshotEvent `json:"events"`
}
type CalendarSnapshotEvent struct {
	ExternalID  string `json:"external_id"`
	Marker      string `json:"marker"`
	Title       string `json:"title"`
	Description string `json:"description"`
	StartsAt    string `json:"starts_at"`
	EndsAt      string `json:"ends_at"`
	Timezone    string `json:"timezone"`
	Location    string `json:"location"`
}

// ImportCalendarSnapshot 对齐设备主动读取的事件和服务端记录，处理本机增删改时需保留已有映射。
func (s *Store) ImportCalendarSnapshot(ctx context.Context, device string, v CalendarSnapshot, settings ToolSettings) error {
	from, e := time.Parse(time.RFC3339, v.From)
	if e != nil {
		return httpError{422, "同步窗口起点无效"}
	}
	to, e := time.Parse(time.RFC3339, v.To)
	if e != nil || !to.After(from) || to.Sub(from) > 180*24*time.Hour || len(v.Events) > 2000 {
		return httpError{422, "同步窗口最多 180 天、2000 个日程"}
	}
	captured, e := time.Parse(time.RFC3339Nano, v.CapturedAt)
	if e != nil || captured.After(time.Now().Add(time.Minute)) || captured.Before(time.Now().Add(-10*time.Minute)) {
		return httpError{422, "快照时间无效或已过期，请重新读取系统日历"}
	}
	return s.transaction(ctx, func(tx *sql.Tx) error {
		var raw []byte
		if err := tx.QueryRowContext(ctx, `SELECT calendars FROM devices WHERE id=$1 FOR UPDATE`, device).Scan(&raw); err != nil {
			return err
		}
		var calendars []DeviceCalendar
		if err := json.Unmarshal(raw, &calendars); err != nil {
			return err
		}
		allowed := false
		for _, c := range calendars {
			allowed = allowed || c.ID == v.CalendarID
		}
		if !allowed {
			return httpError{422, "日历不属于此已授权设备"}
		}
		target := "device:" + device + "/" + v.CalendarID
		seen := []string{}
		for _, item := range v.Events {
			if !validLength(item.ExternalID, 1, 512) {
				return httpError{422, "系统日程标识无效"}
			}
			input := CalendarInput{Title: item.Title, Description: item.Description, StartsAt: item.StartsAt, EndsAt: item.EndsAt, Timezone: item.Timezone, Location: item.Location, Target: target, IdempotencyKey: "native:" + digest([]byte(target+"\x00"+item.ExternalID))}
			if input.Title == "" {
				input.Title = "无标题日程"
			}
			if err := input.Validate(settings); err != nil {
				return err
			}
			start, _ := time.Parse(time.RFC3339, input.StartsAt)
			end, _ := time.Parse(time.RFC3339, input.EndsAt)
			if !end.After(from) || !start.Before(to) {
				return httpError{422, "日程不在声明的同步窗口内"}
			}
			var id, state, status string
			var oldStart, oldEnd, updated time.Time
			query := `SELECT id,sync_state,status,starts_at,ends_at,updated_at FROM calendar_events WHERE target=$1 AND external_id=$2 FOR UPDATE`
			args := []any{target, item.ExternalID}
			// 栖伴创建的日程可以按附带标记找回原记录，其他日程按目标日历和外部事件标识匹配。
			if strings.HasPrefix(item.Marker, "partner:") {
				query = `SELECT id,sync_state,status,starts_at,ends_at,updated_at FROM calendar_events WHERE target=$1 AND id=$2 FOR UPDATE`
				args = []any{target, strings.TrimPrefix(item.Marker, "partner:")}
			}
			err := tx.QueryRowContext(ctx, query, args...).Scan(&id, &state, &status, &oldStart, &oldEnd, &updated)
			if errors.Is(err, sql.ErrNoRows) {
				id = identifier()
				err = tx.QueryRowContext(ctx, `INSERT INTO calendar_events(id,title,description,starts_at,ends_at,timezone,location,target,external_id,sync_state,idempotency_key) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,'synced',$10) ON CONFLICT(idempotency_key) DO UPDATE SET idempotency_key=EXCLUDED.idempotency_key RETURNING id`, id, input.Title, input.Description, start, end, input.Timezone, input.Location, target, item.ExternalID, input.IdempotencyKey).Scan(&id)
			} else if err == nil && state == "synced" && status == "active" && !updated.After(captured) {
				// 快照只允许更新已经同步且采集后未被修改的事件，避免较早采集的设备数据覆盖用户的新操作。
				_, err = tx.ExecContext(ctx, `UPDATE calendar_events SET title=$2,description=$3,starts_at=$4,ends_at=$5,timezone=$6,location=$7,external_id=$8,version=version+1,updated_at=now() WHERE id=$1 AND (title,description,starts_at,ends_at,timezone,location) IS DISTINCT FROM ($2,$3,$4,$5,$6,$7)`, id, input.Title, input.Description, start, end, input.Timezone, input.Location, item.ExternalID)
				if err == nil && !oldStart.Equal(start) {
					_, err = tx.ExecContext(ctx, `UPDATE reminders SET status='cancelled',next_run_at=NULL,version=version+1,updated_at=now() WHERE event_id=$1 AND status<>'cancelled'`, id)
					if err == nil {
						_, err = tx.ExecContext(ctx, `UPDATE notification_outbox SET state='cancelled',lease_token=NULL,lease_until=NULL WHERE state IN ('pending','sending') AND notification_id IN(SELECT n.id FROM notifications n JOIN reminders r ON r.id=n.reminder_id WHERE r.event_id=$1)`, id)
					}
				}
			}
			if err != nil {
				return err
			}
			seen = append(seen, id)
		}
		if v.Complete {
			// Only synced records fully inside the read window are authoritative for deletions.
			rows, err := tx.QueryContext(ctx, `SELECT id FROM calendar_events WHERE target=$1 AND sync_state='synced' AND status='active' AND starts_at>=$2 AND ends_at<=$3 AND NOT(id=ANY($4::text[])) AND updated_at<=$5 FOR UPDATE`, target, from, to, seen, captured)
			if err != nil {
				return err
			}
			missing := []string{}
			for rows.Next() {
				var id string
				if err := rows.Scan(&id); err != nil {
					rows.Close()
					return err
				}
				missing = append(missing, id)
			}
			err = rows.Err()
			rows.Close()
			if err != nil {
				return err
			}
			for _, id := range missing {
				if _, err = tx.ExecContext(ctx, `UPDATE calendar_events SET status='cancelled',version=version+1,updated_at=now() WHERE id=$1`, id); err != nil {
					return err
				}
				if _, err = tx.ExecContext(ctx, `UPDATE reminders SET status='cancelled',version=version+1,updated_at=now() WHERE event_id=$1`, id); err != nil {
					return err
				}
				if _, err = tx.ExecContext(ctx, `UPDATE notification_outbox SET state='cancelled',lease_token=NULL,lease_until=NULL WHERE state IN('pending','sending') AND notification_id IN(SELECT n.id FROM notifications n JOIN reminders r ON r.id=n.reminder_id WHERE r.event_id=$1)`, id); err != nil {
					return err
				}
			}
		}
		_, err := tx.ExecContext(ctx, `UPDATE devices SET last_seen_at=now() WHERE id=$1`, device)
		return err
	})
}
