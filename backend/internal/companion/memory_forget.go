package companion

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"net/http"
)

// Follow replacements in both directions, but follow derived experiences only
// downstream. A shared semantic key in another bot is never a version.
const lineageSQL = `WITH RECURSIVE edges(parent,child) AS (
 SELECT b.id,m.id FROM memories b JOIN memories m USING(scope,companion_id,semantic_key) WHERE $3 AND b.semantic_key<>''
 UNION ALL SELECT id,supersedes_id FROM memories WHERE $3 AND supersedes_id IS NOT NULL
 UNION ALL SELECT supersedes_id,id FROM memories WHERE $3 AND supersedes_id IS NOT NULL
 UNION ALL SELECT jsonb_array_elements_text(NULLIF(episode->'related_ids','null'::jsonb)),id FROM memories WHERE episode IS NOT NULL
 UNION ALL SELECT x.memory_id,y.memory_id FROM memory_evidence x JOIN memory_evidence y USING(message_id)
 JOIN memories m ON m.id=y.memory_id WHERE m.kind='episode' OR $2
), affected(id) AS (
 SELECT id FROM memories WHERE id=ANY($1)
 UNION SELECT e.child FROM affected a JOIN edges e ON e.parent=a.id
) SELECT id FROM affected ORDER BY id`

type memoryImpact struct {
	memories, messages []string
	MemoryCount        int    `json:"memory_count"`
	MessageCount       int    `json:"message_count"`
	Confirmation       string `json:"confirmation"`
}

func collectIDs(ctx context.Context, tx *sql.Tx, query string, args ...any) ([]string, error) {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// 在修改前计算记忆及其来源的关联影响，便于用户了解隐藏或清除会波及哪些内容。
func impactTx(ctx context.Context, tx *sql.Tx, id string, purge bool) (memoryImpact, error) {
	return memoryImpactFor(ctx, tx, []string{id}, purge, true)
}

func memoryImpactFor(ctx context.Context, tx *sql.Tx, roots []string, purge, versions bool) (memoryImpact, error) {
	var p memoryImpact
	ids, err := collectIDs(ctx, tx, lineageSQL, roots, purge, versions)
	if err != nil || len(ids) == 0 {
		return p, err
	}
	messages, err := collectIDs(ctx, tx, `WITH sources(id) AS (
 SELECT message_id FROM memory_evidence WHERE memory_id=ANY($1)
 UNION SELECT source_message_id FROM memories WHERE id=ANY($1)
 UNION SELECT message_id FROM memory_uses WHERE memory_id=ANY($1))
 SELECT id FROM messages WHERE id IN (SELECT id FROM sources) OR turn_user_id IN (SELECT id FROM sources) ORDER BY id`, ids)
	if err != nil {
		return p, err
	}
	p.memories, p.messages = ids, messages
	p.MemoryCount, p.MessageCount = len(ids), len(messages)
	if purge {
		var revisions string
		if err = tx.QueryRowContext(ctx, `SELECT string_agg(id||':'||version::text,',' ORDER BY id) FROM memories WHERE id=ANY($1)`, ids).Scan(&revisions); err != nil {
			return p, err
		}
		p.Confirmation = fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprint(roots, revisions, messages))))
	}
	return p, nil
}

// 隐藏作为证据的原始消息，防止后续周期提取又把刚忘记的内容重新写回。
func hideMessages(ctx context.Context, tx *sql.Tx, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := tx.ExecContext(ctx, `UPDATE messages SET memory_hidden=true,memory_allowed=0,memory_information=NULL,memory_retry=NULL WHERE id=ANY($1) OR turn_user_id=ANY($1)`, ids)
	return err
}

func forgetMemoryTx(ctx context.Context, tx *sql.Tx, id string) (int, error) {
	p, err := impactTx(ctx, tx, id, false)
	if err != nil || p.MemoryCount == 0 {
		return 0, err
	}
	if err = hideMessages(ctx, tx, p.messages); err != nil {
		return 0, err
	}
	_, err = tx.ExecContext(ctx, "DELETE FROM memories WHERE id=ANY($1)", p.memories)
	return p.MemoryCount, err
}

type visibilityChange struct {
	Scope       string `json:"scope,omitempty"`
	CompanionID string `json:"companion_id,omitempty"`
	UsePolicy   string `json:"use_policy,omitempty"`
	Sensitive   *bool  `json:"sensitive,omitempty"`
}

// 调整可见范围和使用方式时在事务中同步处理关联数据，避免新旧策略混用。
func changeVisibilityTx(ctx context.Context, tx *sql.Tx, id string, v visibilityChange) error {
	p, err := impactTx(ctx, tx, id, false)
	if err != nil {
		return err
	}
	if p.MemoryCount == 0 {
		return httpError{404, "记忆不存在"}
	}
	if v.UsePolicy != "" && v.UsePolicy != "quiet" && v.UsePolicy != "normal" {
		return httpError{422, "记忆使用策略无效"}
	}
	if v.Scope != "" {
		if !validScope(v.Scope) || (v.Scope == "personal") != (v.CompanionID == "") {
			return httpError{422, "请指定有效的共享范围与机器人"}
		}
		// Do not silently broaden a dependent episode or expose a restricted parent.
		var conflict bool
		err = tx.QueryRowContext(ctx, `SELECT EXISTS(
 SELECT 1 FROM memories m JOIN memories b ON b.id=$1 WHERE m.id=ANY($2)
 AND ((m.scope,m.companion_id)<>(b.scope,b.companion_id)
 OR EXISTS(SELECT 1 FROM memories parent WHERE m.episode->'related_ids' ? parent.id AND NOT(parent.id=ANY($2))
 AND parent.scope<>'personal' AND (parent.companion_id<>$4 OR (parent.scope='private' AND $3<>'private')))
 OR EXISTS(SELECT 1 FROM memories d WHERE d.status='active' AND d.semantic_key<>'' AND d.semantic_key=m.semantic_key AND d.scope=$3 AND d.companion_id=$4 AND NOT(d.id=ANY($2)))))`, id, p.memories, v.Scope, v.CompanionID).Scan(&conflict)
		if err != nil {
			return err
		}
		if conflict {
			return httpError{409, "存在不同范围的关联经历或同名记忆，请先处理关联记忆"}
		}
	} else if v.CompanionID != "" {
		return httpError{422, "请指定共享范围"}
	}
	if v.UsePolicy == "quiet" || v.Scope != "" || (v.Sensitive != nil && *v.Sensitive) {
		if _, err := tx.ExecContext(ctx, `UPDATE reminders SET status='cancelled',version=version+1 WHERE life_event_id=ANY($1) AND status<>'cancelled'`, p.memories); err != nil {
			return err
		}
		if err = hideMessages(ctx, tx, p.messages); err != nil {
			return err
		}
	}
	// Restriction travels down the dependency graph. Relaxing a rule only
	// affects the selected fact and its versions, never a separate experience.
	_, err = tx.ExecContext(ctx, `UPDATE memories m SET
 scope=COALESCE(NULLIF($2,''),m.scope),companion_id=CASE WHEN $2='' THEN m.companion_id ELSE $3 END,
 use_policy=CASE WHEN $4='quiet' OR m.id=$6 OR (b.semantic_key<>'' AND (m.scope,m.companion_id,m.semantic_key)=(b.scope,b.companion_id,b.semantic_key)) THEN COALESCE(NULLIF($4,''),m.use_policy) ELSE m.use_policy END,
 sensitive=CASE WHEN $5::boolean OR m.id=$6 OR (b.semantic_key<>'' AND (m.scope,m.companion_id,m.semantic_key)=(b.scope,b.companion_id,b.semantic_key)) THEN COALESCE($5,m.sensitive) ELSE m.sensitive END,
 updated_at=now() FROM memories b WHERE b.id=$6 AND m.id=ANY($1)`, p.memories, v.Scope, v.CompanionID, v.UsePolicy, v.Sensitive, id)
	return err
}

func (s *Server) memoryVisibility(w http.ResponseWriter, r *http.Request) error {
	var v visibilityChange
	if err := readInput(w, r, &v); err != nil {
		return err
	}
	if v.CompanionID != "" {
		settings, err := s.currentSettings(r.Context())
		if err != nil {
			return err
		}
		if _, err = resolveCompanion(settings, v.CompanionID); err != nil {
			return err
		}
	}
	if v.Scope == "" && v.UsePolicy == "" && v.Sensitive == nil {
		return httpError{422, "缺少设置"}
	}
	ctx := r.Context()
	err := s.Store.transaction(ctx, func(tx *sql.Tx) error {
		if err := invalidateMemoryDerivations(ctx, tx); err != nil {
			return err
		}
		return changeVisibilityTx(ctx, tx, r.PathValue("id"), v)
	})
	if err != nil {
		return err
	}
	writeJSON(w, 200, map[string]bool{"updated": true})
	return nil
}

// The extraction worker has no path to this operation. Confirmation is bound
// to the exact set shown to the owner. A changed set needs a fresh preview.
// 永久清除与普通可见性修改的影响不同，入口需要单独处理。
func (s *Server) purgeMemory(w http.ResponseWriter, r *http.Request) error {
	var req struct {
		Confirmation string `json:"confirmation"`
	}
	remove := r.Method == http.MethodPost
	if remove {
		if err := readInput(w, r, &req); err != nil {
			return err
		}
	}
	ctx := r.Context()
	var p memoryImpact
	err := s.Store.transaction(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "SELECT epoch FROM memory_clock WHERE id=1 FOR UPDATE"); err != nil {
			return err
		}
		var err error
		p, err = impactTx(ctx, tx, r.PathValue("id"), true)
		if err != nil {
			return err
		}
		if p.MemoryCount == 0 {
			return httpError{404, "记忆不存在"}
		}
		if !remove {
			return nil
		}
		if p.Confirmation != req.Confirmation {
			return httpError{409, "删除范围已变化，请重新预览并确认"}
		}
		if err = invalidateMemoryDerivations(ctx, tx); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "DELETE FROM memories WHERE id=ANY($1)", p.memories); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `UPDATE conversations SET title='新的对话' WHERE id IN (SELECT conversation_id FROM messages WHERE id=ANY($1)) AND EXISTS(SELECT 1 FROM messages x WHERE x.conversation_id=conversations.id AND x.id=ANY($1) AND x.role='user' AND left(x.content,24)=conversations.title)`, p.messages); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM tool_runs WHERE message_id=ANY($1)`, p.messages); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `DELETE FROM model_tasks WHERE id IN (SELECT task_id FROM video_generations WHERE assistant_id=ANY($1))`, p.messages); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "DELETE FROM messages WHERE id=ANY($1)", p.messages)
		return err
	})
	if err != nil {
		return err
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, p)
	return nil
}
