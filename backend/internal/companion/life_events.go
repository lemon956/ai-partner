package companion

import (
	"context"
	"database/sql"
	"net/http"
	"time"
)

// LifeEvent 为可持续跟进的事件附加进度、跟进时间和开关，底层事实仍由记忆记录维护。
type LifeEvent struct {
	ID              string  `json:"id"`
	ConversationID  string  `json:"conversation_id"`
	Content         string  `json:"content"`
	OccurredAt      *string `json:"occurred_at"`
	FollowupAt      *string `json:"followup_at"`
	FollowupSentAt  *string `json:"followup_sent_at"`
	FollowupEnabled bool    `json:"followup_enabled"`
	Status          string  `json:"status"`
	Version         int     `json:"version"`
}

func (s *Store) LifeEvents(ctx context.Context) ([]LifeEvent, error) {
	return s.lifeEvents(ctx, ` ORDER BY e.updated_at DESC LIMIT 200`)
}
func (s *Store) lifeEvents(ctx context.Context, filter string, args ...any) ([]LifeEvent, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT e.id,e.conversation_id,e.content,e.occurred_at,e.followup_at,e.followup_sent_at,e.followup_enabled,e.status,e.version FROM life_events e JOIN memories m ON m.id=e.id WHERE m.status='active'`+filter, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []LifeEvent{}
	for rows.Next() {
		var v LifeEvent
		var at, follow, sent sql.NullTime
		if err = rows.Scan(&v.ID, &v.ConversationID, &v.Content, &at, &follow, &sent, &v.FollowupEnabled, &v.Status, &v.Version); err != nil {
			return nil, err
		}
		if at.Valid {
			a := stamp(at.Time)
			v.OccurredAt = &a
		}
		if follow.Valid {
			a := stamp(follow.Time)
			v.FollowupAt = &a
		}
		if sent.Valid {
			a := stamp(sent.Time)
			v.FollowupSentAt = &a
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

type LifeEventUpdate struct {
	ID              string `json:"id,omitempty"`
	Version         int    `json:"version"`
	Status          string `json:"status"`
	FollowupEnabled bool   `json:"followup_enabled"`
}

func (s *Store) updateLifeEvent(ctx context.Context, id string, v LifeEventUpdate) error {
	if v.Status != "open" && v.Status != "resolved" && v.Status != "cancelled" {
		return httpError{422, "事件状态无效"}
	}
	return s.transaction(ctx, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, `UPDATE life_events SET status=$2,followup_enabled=$3,version=version+1,updated_at=$5 WHERE id=$1 AND version=$4`, id, v.Status, v.FollowupEnabled, v.Version, s.clockNow())
		if err != nil {
			return err
		}
		n, _ := result.RowsAffected()
		if n == 0 {
			return httpError{409, "事件已修改或不存在，请刷新"}
		}
		if v.Status != "open" || !v.FollowupEnabled {
			_, err = tx.ExecContext(ctx, `UPDATE reminders SET status='cancelled',version=version+1 WHERE life_event_id=$1`, id)
		}
		return err
	})
}
func (s *Server) lifeEventsAPI(w http.ResponseWriter, r *http.Request) error {
	settings, err := s.currentSettings(r.Context())
	if err != nil {
		return err
	}
	if err = s.Store.syncLifeEvents(r.Context(), settings.Followup, s.Store.clockNow()); err != nil {
		return err
	}
	v, err := s.Store.LifeEvents(r.Context())
	if err == nil {
		writeJSON(w, 200, v)
	}
	return err
}
func (s *Server) updateLifeEventAPI(w http.ResponseWriter, r *http.Request) error {
	var v LifeEventUpdate
	if err := readInput(w, r, &v); err != nil {
		return err
	}
	if err := s.Store.updateLifeEvent(r.Context(), r.PathValue("id"), v); err != nil {
		return err
	}
	writeJSON(w, 200, map[string]bool{"updated": true})
	return nil
}

// 把记忆变化映射到相应的生活事件，供用户查看进展及决定是否继续跟进。
func (s *Store) syncLifeEvents(ctx context.Context, policy FollowupPolicy, at time.Time) error {
	policy.normalize()
	return s.transaction(ctx, func(tx *sql.Tx) error {
		// Derive from user-evidenced memories; this creates no extra model request and
		// does not refresh confidence, last_confirmed_at, or memory stability.
		_, err := tx.ExecContext(ctx, `INSERT INTO life_events(id,conversation_id,content,occurred_at,memory_version,status,followup_at,created_at,updated_at)
   SELECT m.id,COALESCE(u.conversation_id,''),m.content,m.occurred_at,m.version,m.event_status,
    CASE WHEN m.occurred_at>COALESCE(u.created_at,m.created_at) THEN m.occurred_at+($1*interval '1 hour') ELSE NULL END,m.created_at,$2
   FROM memories m LEFT JOIN messages u ON u.id=m.source_message_id WHERE m.kind='event' AND m.status='active'
   ON CONFLICT(id) DO UPDATE SET content=EXCLUDED.content,occurred_at=EXCLUDED.occurred_at,memory_version=EXCLUDED.memory_version,
    status=CASE WHEN life_events.memory_version<>EXCLUDED.memory_version THEN EXCLUDED.status ELSE life_events.status END,
    followup_at=CASE WHEN life_events.occurred_at IS DISTINCT FROM EXCLUDED.occurred_at THEN EXCLUDED.followup_at ELSE life_events.followup_at END,
    version=life_events.version+1,updated_at=$2
   WHERE life_events.memory_version<>EXCLUDED.memory_version OR life_events.content<>EXCLUDED.content OR life_events.occurred_at IS DISTINCT FROM EXCLUDED.occurred_at`, policy.AfterHours, at)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE reminders r SET status='cancelled',version=r.version+1 WHERE r.life_event_id IS NOT NULL AND r.status<>'cancelled' AND EXISTS(SELECT 1 FROM life_events e JOIN memories m ON m.id=e.id WHERE e.id=r.life_event_id AND (m.status<>'active' OR m.scope<>'personal' OR m.sensitive OR m.use_policy='quiet' OR e.status<>'open' OR NOT e.followup_enabled OR e.occurred_at IS DISTINCT FROM (r.schedule->>'anchor')::timestamptz))`)
		return err
	})
}

// 根据跟进策略检查到期事件，避免把所有仍然开放的事件都当成本轮需要主动询问的话题。
func (s *Store) runFollowups(ctx context.Context, settings Settings, at time.Time) error {
	if err := s.syncLifeEvents(ctx, settings.Followup, at); err != nil {
		return err
	}
	if !settings.Followup.Enabled || !quietUntil(at, settings.Tools).IsZero() {
		return nil
	}
	start := periodStart(at, "day", settings.Tools.Timezone)
	var count int
	var last sql.NullTime
	err := s.db.QueryRowContext(ctx, `SELECT count(*) FILTER(WHERE created_at>=$1),max(created_at) FROM notifications WHERE reminder_id IN(SELECT id FROM reminders WHERE origin='followup')`, start).Scan(&count, &last)
	if err != nil {
		return err
	}
	if count >= settings.Followup.MaxPerDay || (last.Valid && at.Sub(last.Time) < time.Duration(settings.Followup.CooldownHours)*time.Hour) {
		return nil
	}
	events, err := s.lifeEvents(ctx, ` AND m.scope='personal' AND `+proactiveFilter+` AND e.status='open' AND e.followup_enabled AND e.followup_sent_at IS NULL AND e.followup_at<=$1 AND e.followup_at>=$2 AND NOT EXISTS(SELECT 1 FROM memory_evidence x JOIN messages u ON u.id=x.message_id WHERE x.memory_id=e.id AND u.created_at>e.occurred_at) ORDER BY e.followup_at LIMIT 10`, at, at.Add(-time.Duration(settings.Followup.ExpiryDays)*24*time.Hour))
	if err != nil {
		return err
	}
	for _, v := range events {
		if v.Status != "open" || !v.FollowupEnabled || v.FollowupAt == nil || v.FollowupSentAt != nil {
			continue
		}
		due, err := time.Parse(time.RFC3339Nano, *v.FollowupAt)
		if err != nil || due.After(at) || at.Sub(due) > time.Duration(settings.Followup.ExpiryDays)*24*time.Hour {
			continue
		}
		// A new user message after the event supplies fresh context. Do not send a stale check-in.
		var updated bool
		if v.OccurredAt != nil {
			err = s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM memory_evidence e JOIN messages m ON m.id=e.message_id WHERE e.memory_id=$1 AND m.created_at>$2)`, v.ID, *v.OccurredAt).Scan(&updated)
			if err != nil {
				return err
			}
		}
		if updated {
			continue
		}
		if err = s.queueSystemNotice(ctx, "followup:"+v.ID, "生活事件跟进", v.Content, v.ConversationID, v.ID, at, settings.Tools); err != nil {
			return err
		}
		_, err = s.db.ExecContext(ctx, `UPDATE life_events SET followup_sent_at=$2 WHERE id=$1 AND followup_sent_at IS NULL`, v.ID, at)
		return err
	}
	return nil
}

func (s *Store) conversationEvents(ctx context.Context, id string) ([]LifeEvent, error) {
	return s.lifeEvents(ctx, ` AND `+proactiveFilter+` AND (m.scope='personal' OR m.companion_id=(SELECT companion_id FROM conversations WHERE id=$1)) AND (m.valid_from IS NULL OR m.valid_from<=$2) AND (m.valid_to IS NULL OR m.valid_to>$2) ORDER BY e.updated_at DESC LIMIT 200`, id, s.clockNow())
}
