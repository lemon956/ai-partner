package companion

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"
)

type SubscriptionInput struct {
	Title    string          `json:"title"`
	Body     string          `json:"body"`
	Source   string          `json:"source"`
	Field    string          `json:"field"`
	Expected json.RawMessage `json:"expected,omitempty"`
	Repeat   bool            `json:"repeat"`
	Channels []string        `json:"channels"`
}

// CreateSubscription 记录外部事件来源、匹配条件及触发后的动作，供接收和轮询路径共用。
func (s *Store) CreateSubscription(ctx context.Context, v SubscriptionInput, key string, settings ToolSettings) (any, error) {
	found := false
	for _, src := range settings.EventSources {
		found = found || src.ID == v.Source
	}
	if !found {
		return nil, httpError{422, "事件源未配置，不能凭空监听外部事件"}
	}
	if len(v.Field) > 200 || strings.ContainsAny(v.Field, "[]$*/ ") || len(v.Expected) > 4096 || (v.Expected != nil && !json.Valid(v.Expected)) {
		return nil, httpError{422, "条件字段或比较值无效"}
	}
	r := ReminderInput{Title: v.Title, Body: v.Body, Timezone: settings.Timezone, Schedule: Schedule{Frequency: "event"}, Channels: v.Channels, IdempotencyKey: key}
	if err := r.Validate(settings, time.Now()); err != nil {
		return nil, err
	}
	var rid, id string
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		var err error
		rid, err = putReminderTx(ctx, tx, "", r, time.Now())
		if err != nil {
			return err
		}
		if err := tx.QueryRowContext(ctx, `SELECT id FROM event_subscriptions WHERE reminder_id=$1`, rid).Scan(&id); err == nil {
			return nil
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		var expected any
		if len(v.Expected) > 0 {
			expected = string(v.Expected)
		}
		id = identifier()
		err = tx.QueryRowContext(ctx, `INSERT INTO event_subscriptions(id,reminder_id,source,field,expected,repeat) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(reminder_id) DO UPDATE SET reminder_id=EXCLUDED.reminder_id RETURNING id`, id, rid, v.Source, v.Field, expected, v.Repeat).Scan(&id)
		return err
	})
	return map[string]string{"id": id, "reminder_id": rid, "source": v.Source}, err
}
func jsonEqual(a, b []byte) bool {
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	return reflect.DeepEqual(x, y)
}
func jsonField(value any, field string) (any, bool) {
	if field == "" {
		return value, true
	}
	for _, part := range strings.Split(field, ".") {
		switch v := value.(type) {
		case map[string]any:
			var ok bool
			value, ok = v[part]
			if !ok {
				return nil, false
			}
		case []any:
			i, e := strconv.Atoi(part)
			if e != nil || i < 0 || i >= len(v) {
				return nil, false
			}
			value = v[i]
		default:
			return nil, false
		}
	}
	return value, true
}

// ProcessEvent 按事件身份和订阅条件处理输入，重复送达的事件需要避免重复触发。
func (s *Store) ProcessEvent(ctx context.Context, source, eventID string, payload json.RawMessage, snapshot bool, at time.Time) (int, error) {
	if !validLength(eventID, 1, 200) || len(payload) > 1<<20 || !json.Valid(payload) {
		return 0, httpError{422, "事件标识或 JSON 数据无效"}
	}
	var data any
	_ = json.Unmarshal(payload, &data)
	triggered := 0
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, `INSERT INTO received_events(source,event_id) VALUES($1,$2) ON CONFLICT DO NOTHING`, source, eventID)
		if err != nil {
			return err
		}
		n, _ := result.RowsAffected()
		if n == 0 {
			return nil
		}
		rows, err := tx.QueryContext(ctx, `SELECT s.id,s.reminder_id,s.field,s.expected,s.repeat,s.checkpoint,s.initialized FROM event_subscriptions s JOIN reminders r ON r.id=s.reminder_id WHERE s.source=$1 AND s.state='active' AND r.status='active' FOR UPDATE OF s`, source)
		if err != nil {
			return err
		}
		type item struct {
			id, rid, field       string
			expected, checkpoint []byte
			repeat, initialized  bool
		}
		items := []item{}
		for rows.Next() {
			var v item
			if err := rows.Scan(&v.id, &v.rid, &v.field, &v.expected, &v.repeat, &v.checkpoint, &v.initialized); err != nil {
				rows.Close()
				return err
			}
			items = append(items, v)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		for _, v := range items {
			value, found := jsonField(data, v.field)
			if !found {
				_, err = tx.ExecContext(ctx, `UPDATE event_subscriptions SET error='事件数据中没有配置的字段',updated_at=now() WHERE id=$1`, v.id)
				if err != nil {
					return err
				}
				continue
			}
			current := mustJSON(value)
			if len(current) > 64<<10 {
				return httpError{422, "条件字段超过 64 KiB，请选择更具体的字段"}
			}
			fire := false
			if len(v.expected) > 0 {
				fire = jsonEqual(current, v.expected) && ((!snapshot && !v.initialized) || (v.initialized && !jsonEqual(v.checkpoint, v.expected)))
			} else {
				fire = (!snapshot && !v.initialized) || (v.initialized && !jsonEqual(current, v.checkpoint))
			}
			state := "active"
			if fire {
				reminder, err := scanReminder(tx.QueryRowContext(ctx, `SELECT `+reminderColumns+` FROM reminders WHERE id=$1 FOR UPDATE`, v.rid))
				if err != nil {
					return err
				}
				if reminder.Status == "active" {
					if err := queueOccurrence(ctx, tx, reminder, at, "queued", at); err != nil {
						return err
					}
					triggered++
				}
				if !v.repeat {
					state = "completed"
					if _, err := tx.ExecContext(ctx, `UPDATE reminders SET status='completed',updated_at=now() WHERE id=$1`, v.rid); err != nil {
						return err
					}
				}
			}
			if _, err := tx.ExecContext(ctx, `UPDATE event_subscriptions SET checkpoint=$2,initialized=true,state=$3,error='',updated_at=now() WHERE id=$1`, v.id, string(current), state); err != nil {
				return err
			}
		}
		return nil
	})
	return triggered, err
}

// 定期从已配置来源获取事件，后续交给统一的事件处理入口。
func (w *ToolWorker) pollSources(ctx context.Context, at time.Time, settings ToolSettings) error {
	for _, source := range settings.EventSources {
		if source.Kind != "json" {
			continue
		}
		var due bool
		if err := w.Store.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM event_subscriptions s JOIN reminders r ON r.id=s.reminder_id WHERE s.source=$1 AND s.state='active' AND r.status='active' AND s.next_check_at<=$2)`, source.ID, at).Scan(&due); err != nil {
			return err
		}
		if !due {
			continue
		}
		next := at.Add(time.Duration(source.IntervalSeconds) * time.Second)
		if _, err := w.Store.db.ExecContext(ctx, `UPDATE event_subscriptions SET next_check_at=$2 WHERE source=$1 AND state='active'`, source.ID, next); err != nil {
			return err
		}
		work, cancel := context.WithTimeout(ctx, 15*time.Second)
		request, err := http.NewRequestWithContext(work, "GET", source.URL, nil)
		if err == nil {
			if key := w.secret(source.APIKeyEnv); key != "" {
				request.Header.Set("Authorization", "Bearer "+key)
			}
			var response *http.Response
			response, err = outboundClient(15 * time.Second).Do(request)
			if err == nil {
				var raw []byte
				raw, err = io.ReadAll(io.LimitReader(response.Body, (1<<20)+1))
				response.Body.Close()
				if response.StatusCode != 200 {
					err = errors.New("事件源没有返回成功状态")
				}
				if err == nil {
					_, err = w.Store.ProcessEvent(work, source.ID, "poll:"+at.Format(time.RFC3339Nano), raw, true, at)
				}
			}
		}
		cancel()
		if err != nil {
			_, _ = w.Store.db.ExecContext(ctx, `UPDATE event_subscriptions SET error='事件源检测失败，请检查地址、凭据与 JSON 字段',updated_at=now() WHERE source=$1 AND state='active'`, source.ID)
		}
	}
	return nil
}
