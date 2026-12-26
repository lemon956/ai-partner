package companion

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
)

func (s *Store) PinnedMemories(ctx context.Context) ([]Memory, error) { return s.pinnedFor(ctx, "") }

// 固定记忆也必须遵守当前机器人的可见范围，固定只改变优先级。
func (s *Store) pinnedFor(ctx context.Context, bot string) ([]Memory, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+memoryColumns+` FROM memories m LEFT JOIN messages s ON s.id=m.source_message_id
 WHERE (m.scope='personal' OR m.companion_id=$2) AND `+proactiveFilter+` AND m.pinned AND m.status='active' AND (m.valid_from IS NULL OR m.valid_from<=$1) AND (m.valid_to IS NULL OR m.valid_to>$1) ORDER BY m.importance DESC,m.updated_at DESC LIMIT 3`, s.clockNow(), bot)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Memory{}
	for rows.Next() {
		m, err := scanMemory(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, m)
	}
	return result, rows.Err()
}
func (s *Server) memoryJobStatus(w http.ResponseWriter, r *http.Request) error {
	value, err := s.Store.JobStatus(r.Context(), r.PathValue("id"))
	if errors.Is(err, sql.ErrNoRows) {
		return httpError{404, "记忆任务不存在"}
	}
	if err != nil {
		return err
	}
	writeJSON(w, 200, value)
	return nil
}
func (s *Server) conversationMemoryState(w http.ResponseWriter, r *http.Request) error {
	value, err := s.Store.ConversationMemoryState(r.Context(), r.PathValue("id"))
	if errors.Is(err, sql.ErrNoRows) {
		return httpError{404, "对话不存在"}
	}
	if err != nil {
		return err
	}
	writeJSON(w, 200, value)
	return nil
}

// 按会话查看实际召回历史，便于定位某轮回答引用了哪些个人信息。
func (s *Server) memoryRecallHistory(w http.ResponseWriter, r *http.Request) error {
	rows, err := s.Store.db.QueryContext(r.Context(), `SELECT relevance,confidence,decay,score,method,created_at FROM memory_recalls WHERE memory_id=$1 ORDER BY id DESC LIMIT 10`, r.PathValue("id"))
	if err != nil {
		return err
	}
	defer rows.Close()
	values := []map[string]any{}
	for rows.Next() {
		var relevance, confidence, decay, score float64
		var method string
		var at any
		if err := rows.Scan(&relevance, &confidence, &decay, &score, &method, &at); err != nil {
			return err
		}
		values = append(values, map[string]any{"relevance": relevance, "confidence": confidence, "decay": decay, "score": score, "method": method, "created_at": at})
	}
	if err := rows.Err(); err != nil {
		return err
	}
	writeJSON(w, 200, values)
	return nil
}
func (s *Server) memoryPolicy(w http.ResponseWriter, r *http.Request) error {
	var input struct {
		Pinned        bool    `json:"pinned"`
		Importance    float64 `json:"importance"`
		StabilityDays float64 `json:"stability_days"`
	}
	if err := readInput(w, r, &input); err != nil {
		return err
	}
	if !finite(input.Importance) || input.Importance < 0 || input.Importance > 1 || !finite(input.StabilityDays) || input.StabilityDays < 1 || input.StabilityDays > 36500 {
		return httpError{422, "重要性或稳定周期无效"}
	}
	result, err := s.Store.db.ExecContext(r.Context(), "UPDATE memories SET pinned=$2,importance=$3,stability_days=$4 WHERE id=$1", r.PathValue("id"), input.Pinned, input.Importance, input.StabilityDays)
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return httpError{404, "记忆不存在"}
	}
	writeJSON(w, 200, map[string]bool{"updated": true})
	return nil
}

// 重新调度失败任务前核对当前状态，避免把已完成的记忆变更重复执行。
func (s *Server) retryMemoryJobs(w http.ResponseWriter, r *http.Request) error {
	retried := 0
	err := s.Store.transaction(r.Context(), func(tx *sql.Tx) error {
		var epoch int64
		if err := tx.QueryRowContext(r.Context(), "SELECT epoch FROM memory_clock WHERE id=1 FOR UPDATE").Scan(&epoch); err != nil {
			return err
		}
		var locked int
		if err := tx.QueryRowContext(r.Context(), "SELECT count(*) FROM (SELECT id FROM conversations ORDER BY id FOR UPDATE) locked").Scan(&locked); err != nil {
			return err
		}
		rows, err := tx.QueryContext(r.Context(), `SELECT j.id FROM jobs j WHERE j.state='failed' AND (j.kind<>'periodic' OR (
   NOT EXISTS(SELECT 1 FROM jobs a WHERE a.kind='periodic' AND a.conversation_id=j.conversation_id AND a.state IN ('pending','running'))
   AND j.id=(SELECT f.id FROM jobs f WHERE f.kind='periodic' AND f.state='failed' AND f.conversation_id=j.conversation_id ORDER BY f.created_at DESC,f.id DESC LIMIT 1))) ORDER BY j.created_at DESC LIMIT 200`)
		if err != nil {
			return err
		}
		ids := []string{}
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return err
			}
			ids = append(ids, id)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		for _, id := range ids {
			if _, err := tx.ExecContext(r.Context(), "UPDATE jobs SET state='pending',attempts=0,error=NULL,available_at=now(),updated_at=now() WHERE id=$1", id); err != nil {
				return err
			}
			retried++
		}
		return nil
	})
	if err != nil {
		return err
	}
	writeJSON(w, 200, map[string]int{"retried": retried})
	return nil
}
