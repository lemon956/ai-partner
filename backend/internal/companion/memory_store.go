package companion

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

const memoryColumns = `m.id,m.content,m.kind,m.status,m.source_message_id,m.created_at,m.updated_at,COALESCE(s.memory_excerpt,s.content),s.conversation_id,
 m.semantic_key,m.confidence,m.importance,m.stability_days,m.pinned,m.last_confirmed_at,m.occurred_at,m.valid_from,m.valid_to,m.version,m.scope,m.companion_id,m.use_policy,m.sensitive,m.episode,COALESCE((SELECT e.status FROM life_events e WHERE e.id=m.id AND e.memory_version=m.version),m.event_status)`

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// 将用户消息和意图判断任务关联，后续可据此区分立即处理与周期批处理。
func enqueueMemoryIntent(ctx context.Context, tx *sql.Tx, user Message) (string, error) {
	id := identifier()
	if _, err := tx.ExecContext(ctx, "UPDATE messages SET memory_intent_pending=TRUE WHERE id=$1", user.ID); err != nil {
		return "", err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO jobs(id,source_message_id,conversation_id,kind,start_sequence,end_sequence,epoch,priority,job_key,available_at,created_at)
 SELECT $1,$2,$3,'intent',$4,$4,epoch,100,$5,now(),now() FROM memory_clock WHERE id=1`, id, user.ID, user.ConversationID, user.Sequence, "intent:"+user.ID)
	return id, err
}

// 锁住会话的提取进度，从上次检查点开始选取连续批次。单个会话同时只能推进一份进度。
func enqueuePeriodic(ctx context.Context, tx *sql.Tx, conversationID string, interval int) (bool, error) {
	var checkpoint int64
	if err := tx.QueryRowContext(ctx, "SELECT memory_checkpoint FROM conversations WHERE id=$1 FOR UPDATE", conversationID).Scan(&checkpoint); err != nil {
		return false, err
	}
	// 已完成的静默、遗忘和跳过请求也占一轮。计数与提取权限分开，不把指令正文交给周期任务。
	var count, unresolved int
	var end int64
	if err := tx.QueryRowContext(ctx, `SELECT count(*),COALESCE(max(sequence),0),count(*) FILTER (WHERE memory_intent_pending) FROM (SELECT sequence,memory_intent_pending FROM messages m WHERE conversation_id=$1 AND role='user' AND turn_completed AND sequence>$2
 AND (memory_allowed=1 OR EXISTS (SELECT 1 FROM jobs j WHERE j.source_message_id=m.id AND j.state='completed'
  AND ((j.kind='intent' AND j.result->>'outcome'='skip') OR (j.kind='explicit' AND j.payload->>'action' IN ('forget','mute')
  AND j.result->>'outcome' IN ('applied','needs_clarification')))))
 ORDER BY sequence LIMIT $3) pending`, conversationID, checkpoint, interval).Scan(&count, &end, &unresolved); err != nil {
		return false, err
	}
	// 轮数不足或窗口中仍有待判断的消息时先等待，避免显式的遗忘指令晚于批量入库。
	if count < interval || unresolved > 0 {
		return false, nil
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO jobs(id,source_message_id,conversation_id,kind,start_sequence,end_sequence,epoch,priority,job_key,available_at,created_at)
	 SELECT $1,id,$2,'periodic',$3,COALESCE((SELECT max(a.sequence) FROM messages a WHERE a.turn_user_id=messages.id),$4),(SELECT epoch FROM memory_clock WHERE id=1),10,$5,now(),now() FROM messages WHERE conversation_id=$2 AND sequence=$4
 ON CONFLICT DO NOTHING`, identifier(), conversationID, checkpoint, end, fmt.Sprintf("periodic:%s:%d", conversationID, end))
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n > 0, err
}

func (s *Store) FinishMemoryTurn(ctx context.Context, assistantID, content, status, sourceID string, policy MemoryPolicy) (bool, error) {
	return s.finishMemoryTurn(ctx, assistantID, content, status, sourceID, policy, nil)
}

// 结束回复时一起更新轮次和记忆队列，异步工具尚未给出结果时保留跟踪关系。
func (s *Store) finishMemoryTurn(ctx context.Context, assistantID, content, status, sourceID string, policy MemoryPolicy, watch *operationWatch) (bool, error) {
	var data any
	if watch != nil {
		data = string(mustJSON(watch))
	}
	queued := false
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, "UPDATE messages SET content=$1,status=$2,operation=$4 WHERE id=$3 AND status='streaming'", content, status, assistantID, data)
		if err != nil {
			return err
		}
		n, _ := result.RowsAffected()
		if n == 0 {
			return nil
		}
		if status != "completed" {
			return nil
		}
		var conversationID string
		if err := tx.QueryRowContext(ctx, "UPDATE messages SET turn_completed=TRUE WHERE id=$1 RETURNING conversation_id", sourceID).Scan(&conversationID); err != nil {
			return err
		}
		if policy.Enabled {
			queued, err = enqueuePeriodic(ctx, tx, conversationID, policy.ExtractionInterval)
		}
		return err
	})
	return queued, err
}

// 原始证据的可见范围改变后，旧摘要和其他派生产物需要失效，避免间接泄露已隐藏的内容。
func invalidateMemoryDerivations(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx, "UPDATE memory_clock SET epoch=epoch+1 WHERE id=1"); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, "UPDATE conversations SET summary='',working_state='{}',summary_through=0")
	return err
}

type WorkingState struct {
	Topic         string   `json:"topic"`
	Goal          string   `json:"goal"`
	Constraints   []string `json:"constraints"`
	OpenQuestions []string `json:"open_questions"`
}
type ConversationMemoryState struct {
	Summary    string       `json:"summary"`
	State      WorkingState `json:"working_state"`
	Through    int64        `json:"summary_through"`
	Checkpoint int64        `json:"memory_checkpoint"`
}

func (s *Store) ConversationMemoryState(ctx context.Context, id string) (ConversationMemoryState, error) {
	var state ConversationMemoryState
	var raw []byte
	err := s.db.QueryRowContext(ctx, "SELECT summary,working_state,summary_through,memory_checkpoint FROM conversations WHERE id=$1", id).Scan(&state.Summary, &raw, &state.Through, &state.Checkpoint)
	if err == nil {
		err = json.Unmarshal(raw, &state.State)
	}
	return state, err
}

type EvidenceMessage struct {
	ID          string            `json:"id"`
	Role        string            `json:"role"`
	Content     string            `json:"content"`
	CreatedAt   string            `json:"created_at"`
	Sequence    int64             `json:"sequence"`
	Information []turnInformation `json:"information,omitempty"`
	retry       bool
	pending     bool // 仅服务端认定可操作的、尚未被整理的用户原话
}

func (s *Store) memoryJobMessages(ctx context.Context, job Job) ([]EvidenceMessage, error) {
	return s.memoryJobMessagesFor(ctx, job, false)
}

// Long-term opt-out still permits the current session's short-term state.
// Forgotten/edited sources have no skip outcome and stay excluded.
func (s *Store) memorySummaryMessages(ctx context.Context, job Job) ([]EvidenceMessage, error) {
	return s.memoryJobMessagesFor(ctx, job, true)
}

// 根据任务类型与序号窗口获取证据，提取事实和整理对话摘要需要的消息范围不同。
func (s *Store) memoryJobMessagesFor(ctx context.Context, job Job, summary bool) ([]EvidenceMessage, error) {
	start := job.StartSequence
	// Explicit requests may refer to a preceding user statement. All evidence remains linked to its actual source.
	if job.Kind == "explicit" || job.Kind == "intent" {
		if err := s.db.QueryRowContext(ctx, `SELECT COALESCE(min(sequence),$2) FROM (SELECT sequence FROM messages WHERE conversation_id=$1 AND sequence<$2 ORDER BY sequence DESC LIMIT 12) x`, job.ConversationID, job.EndSequence).Scan(&start); err != nil {
			return nil, err
		}
		start--
	}
	rows, err := s.db.QueryContext(ctx, `SELECT m.id,m.role,COALESCE(m.memory_excerpt,m.content),m.created_at,m.sequence,
 CASE WHEN NOT $5 AND m.role='user' AND m.memory_excerpt IS NULL AND ($4='periodic' OR ($4='explicit' AND m.id=$6)) THEN CASE WHEN $4='periodic' THEN COALESCE(m.memory_retry,m.memory_information) ELSE m.memory_information END END,
 ($4='periodic' AND NOT $5 AND m.memory_retry IS NOT NULL),
 ($4='explicit' AND m.sequence<$3 AND `+pendingEligibleSQL+`) FROM messages m
 LEFT JOIN messages u ON u.id=m.turn_user_id WHERE m.conversation_id=$1 AND (m.sequence>$2 OR ($4='periodic' AND NOT $5 AND m.memory_retry IS NOT NULL AND m.memory_excerpt IS NULL)) AND m.sequence<=$3
 AND NOT m.memory_hidden AND m.status IN ('completed','interrupted') AND COALESCE(m.memory_excerpt,m.content)<>''
	 AND ((m.role='user' AND (m.memory_allowed=1 OR ($5 AND EXISTS(SELECT 1 FROM jobs j WHERE j.source_message_id=m.id AND j.kind='intent' AND j.state='completed' AND j.result->>'outcome'='skip'))) AND ($4='intent' OR ($4='explicit' AND m.sequence=$3) OR NOT m.memory_intent_pending)) OR (m.role='assistant' AND (u.memory_allowed=1 OR ($5 AND EXISTS(SELECT 1 FROM jobs j WHERE j.source_message_id=u.id AND j.kind='intent' AND j.state='completed' AND j.result->>'outcome'='skip'))) AND ($4='intent' OR NOT u.memory_intent_pending)))
	 AND ($4<>'intent' OR m.id=$6 OR EXISTS (
	  SELECT FROM messages u WHERE u.id=COALESCE(m.turn_user_id,m.id) AND NOT u.memory_hidden AND `+safeSemanticTurn+`
	 ))
	 AND ($4 IN ('explicit','intent') OR (m.role='user' AND m.turn_completed) OR (m.role='assistant' AND u.turn_completed))
	 AND ($5 OR $4<>'periodic' OR m.memory_retry IS NOT NULL OR NOT EXISTS (
	  SELECT 1 FROM jobs handled WHERE handled.source_message_id=COALESCE(m.turn_user_id,m.id)
	  AND handled.kind='explicit' AND handled.state='completed' AND handled.result->>'outcome' IN ('applied','needs_clarification')
	 )) ORDER BY m.sequence`, job.ConversationID, start, job.EndSequence, job.Kind, summary, job.SourceMessageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	messages := []EvidenceMessage{}
	for rows.Next() {
		var m EvidenceMessage
		var at time.Time
		var information []byte
		if err := rows.Scan(&m.ID, &m.Role, &m.Content, &at, &m.Sequence, &information, &m.retry, &m.pending); err != nil {
			return nil, err
		}
		m.CreatedAt = stamp(at)
		m.Information = turnInformationFor(m.Content, information)
		// Assistant text only supplies referents; user evidence is never truncated.
		if m.Role == "assistant" && len([]rune(m.Content)) > 600 {
			m.Content = string([]rune(m.Content)[:600]) + "[回复节选]"
		}
		messages = append(messages, m)
	}
	return messages, rows.Err()
}

// MemoryOperation 描述一次候选变更。指向已有事实时还要核对目标标识、所属角色和证据来源。
type MemoryOperation struct {
	invalid     bool
	FactIDs     []string          `json:"fact_ids,omitempty"`
	pending     *pendingStatement // 只能由本轮候选表解析，模型不能指定数据库标识或改写原文。
	Hints       MemoryHints       `json:"hints,omitempty"`
	Scope       string            `json:"scope,omitempty"`
	Sensitive   bool              `json:"sensitive,omitempty"`
	Episode     *Episode          `json:"episode,omitempty"`
	EventStatus string            `json:"event_status,omitempty"`
	Action      string            `json:"action"`
	TargetID    string            `json:"target_id,omitempty"`
	Key         string            `json:"key"`
	Content     string            `json:"content"`
	Kind        string            `json:"kind"`
	SourceIDs   []string          `json:"source_message_ids"`
	Confidence  float64           `json:"confidence"`
	Importance  float64           `json:"importance"`
	OccurredAt  *string           `json:"occurred_at,omitempty"`
	ValidFrom   *string           `json:"valid_from,omitempty"`
	ValidTo     *string           `json:"valid_to,omitempty"`
}
type MemoryExtraction struct {
	enqueueSummary bool
	facts          []factResult
	Decisions      []factDecision    `json:"decisions,omitempty"`
	ExplicitIntent bool              `json:"explicit_intent"`
	Operations     []MemoryOperation `json:"operations"`
}
type SummaryResult struct {
	Summary string       `json:"summary"`
	State   WorkingState `json:"working_state"`
}

// 先校验整批模型输出，再进入写事务，避免只应用一半更新就遇到无效字段。
func validateExtraction(output MemoryExtraction, messages []EvidenceMessage) error {
	if output.Operations == nil {
		return errors.New("记忆输出缺少 operations 数组")
	}
	if len(output.Operations) > 12 {
		return errors.New("记忆操作超过上限")
	}
	sources := map[string]bool{}
	for _, m := range messages {
		if m.Role == "user" {
			sources[m.ID] = true
		}
	}
	for _, op := range output.Operations {
		if op.EventStatus != "" && op.EventStatus != "open" && op.EventStatus != "resolved" && op.EventStatus != "cancelled" {
			return errors.New("事件状态无效")
		}
		if op.Action != "upsert" && op.Action != "forget" && op.Action != "mute" {
			return errors.New("记忆操作无效")
		}
		if op.Action == "forget" || op.Action == "mute" {
			if !validLength(op.TargetID, 1, 64) {
				return errors.New("遗忘缺少目标")
			}
		} else {
			if err := op.validateScope(messages); err != nil {
				return err
			}
			input := MemoryInput{Content: op.Content, Kind: op.Kind}
			if err := input.Validate(); err != nil {
				return err
			}
			if !validLength(op.Key, 1, 120) || !finite(op.Confidence) || op.Confidence < 0 || op.Confidence > 1 || !finite(op.Importance) || op.Importance < 0 || op.Importance > 1 {
				return errors.New("记忆键或评分无效")
			}
		}
		if len(op.SourceIDs) < 1 || len(op.SourceIDs) > 10 {
			return errors.New("记忆缺少用户来源")
		}
		for _, id := range op.SourceIDs {
			if !sources[id] {
				return errors.New("记忆引用了不属于该批次的用户来源")
			}
		}
		for _, at := range []*string{op.OccurredAt, op.ValidFrom, op.ValidTo} {
			if at != nil {
				if _, err := time.Parse(time.RFC3339, *at); err != nil {
					return errors.New("记忆时间须为 RFC3339")
				}
			}
		}
		if op.ValidFrom != nil && op.ValidTo != nil {
			a, _ := time.Parse(time.RFC3339, *op.ValidFrom)
			b, _ := time.Parse(time.RFC3339, *op.ValidTo)
			if !b.After(a) {
				return errors.New("记忆有效期无效")
			}
		}
	}
	return nil
}

// All operations, evidence, summary and batch progress commit together. Failed/retried jobs cannot partly update memory.
// ApplyMemoryJob 原子提交事实、证据、摘要和队列进度。事务失败时保留原进度，便于安全重试。
func (s *Store) ApplyMemoryJob(ctx context.Context, job Job, output MemoryExtraction, summary *SummaryResult, policy MemoryPolicy) (int, error) {
	changed := 0
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		var epoch int64
		if err := tx.QueryRowContext(ctx, "SELECT epoch FROM memory_clock WHERE id=1 FOR UPDATE").Scan(&epoch); err != nil {
			return err
		}
		var state string
		if err := tx.QueryRowContext(ctx, "SELECT state FROM jobs WHERE id=$1 FOR UPDATE", job.ID).Scan(&state); errors.Is(err, sql.ErrNoRows) {
			return nil
		} else if err != nil {
			return err
		}
		if state != "running" {
			return nil
		}
		if epoch != job.Epoch {
			if err := finishMemoryJob(ctx, tx, job.ID, 0, "invalidated"); err != nil {
				return err
			}
			if job.Kind == "periodic" && policy.Enabled {
				// 遗忘使正在推理的结果失效，重新从仍然允许的来源生成，不能等下一条消息来唤醒。
				_, err := enqueuePeriodic(ctx, tx, job.ConversationID, policy.ExtractionInterval)
				return err
			}
			return releaseExplicitIntent(ctx, tx, job, policy)
		}
		var exists bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM conversations WHERE id=$1)", job.ConversationID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return nil
		}
		var bot string
		if err := tx.QueryRowContext(ctx, "SELECT companion_id FROM conversations WHERE id=$1", job.ConversationID).Scan(&bot); err != nil {
			return err
		}
		restricted := []string{}
		// 将本次提取与先前确认的用户意图关联，限制模型能够执行的变更范围。
		intent := memoryJobIntent(job)
		var selected []*pendingStatement
		for _, op := range output.Operations {
			if op.pending != nil {
				selected = append(selected, op.pending)
			}
		}
		// 和后面的目标写入共用事务。即使第一个片段已处理，第二个失败也要全部回滚。
		if len(selected) > 0 {
			if job.Kind != "explicit" || !output.ExplicitIntent || !policy.Enabled {
				return errPendingChanged
			}
			if err := consumePending(ctx, tx, job, selected); err != nil {
				return err
			}
		}
		pendingApplied := 0
		applyOne := func(op MemoryOperation) error {
			if op.Confidence < policy.MinimumConfidence {
				output.mark(op, "deferred")
				return nil
			}
			var maxSeq int64
			var latestAt time.Time
			sourceID := ""
			for _, id := range op.SourceIDs {
				var seq int64
				var at time.Time
				var allowed int
				err := tx.QueryRowContext(ctx, "SELECT sequence,created_at,memory_allowed FROM messages WHERE id=$1 AND role='user' AND conversation_id=$2 AND NOT memory_hidden FOR UPDATE", id, job.ConversationID).Scan(&seq, &at, &allowed)
				if err != nil && !errors.Is(err, sql.ErrNoRows) {
					return err
				}
				if err != nil || allowed == 0 {
					sourceID = ""
					break
				}
				if seq > maxSeq {
					maxSeq, latestAt, sourceID = seq, at, id
				}
			}
			if sourceID == "" {
				output.mark(op, "source_unavailable")
				return nil
			}
			historical := false
			if op.ValidTo != nil {
				until, _ := time.Parse(time.RFC3339, *op.ValidTo)
				historical = !until.After(latestAt)
			}
			if op.ValidFrom != nil {
				from, _ := time.Parse(time.RFC3339, *op.ValidFrom)
				if from.After(latestAt) && op.Kind != "event" && op.Kind != "episode" {
					op.Kind = "event"
					op.Key += ".planned." + from.Format("20060102")
					op.Content = "计划：" + op.Content
					op.TargetID = ""
					op.OccurredAt = op.ValidFrom
					op.ValidFrom = nil
				}
			}
			if job.Kind == "explicit" && (!output.ExplicitIntent || memoryJobIntent(job) == "" || ((intent == "forget" || intent == "mute") && op.Action != intent)) {
				output.mark(op, "unauthorized")
				return nil
			}
			if op.pending != nil {
				if sourceID != job.SourceMessageID || op.TargetID != "" {
					return errPendingChanged
				}
				switch {
				case intent == "forget" && op.Action == "forget":
					// 没有入库的片段只需从后续上下文排除，不创建再删除，也不碰其他记忆。
					pendingApplied++
					changed++
					output.mark(op, "applied")
					return nil
				case intent == "mute" && op.Action == "mute":
					// 静默保存只能使用被选中的原话，不采用模型填充的内容、提示或关联。
					scope := op.Scope
					if scope == "" {
						scope = "personal"
					}
					op = MemoryOperation{Action: "upsert", Key: "pending." + identifier(), Kind: "fact", Content: op.pending.Text,
						Scope: scope, Sensitive: op.Sensitive, Confidence: op.Confidence, Importance: .7, SourceIDs: op.SourceIDs, pending: op.pending}
				case intent == "update" && op.Action == "upsert":
				default:
					return errPendingChanged
				}
			}
			if op.Action == "upsert" && op.Scope == "session" {
				output.mark(op, "temporary")
				return nil
			}
			if op.Action == "upsert" {
				var seen bool
				if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM memories m WHERE m.content=$1 AND (m.source_message_id=$2 OR EXISTS(SELECT 1 FROM memory_evidence e WHERE e.memory_id=m.id AND e.message_id=$2)))`, strings.TrimSpace(op.Content), sourceID).Scan(&seen); err != nil {
					return err
				}
				if seen {
					output.mark(op, "duplicate")
					return nil
				}
			}
			if op.Action == "forget" || op.Action == "mute" {
				if job.Kind != "explicit" || memoryJobIntent(job) != op.Action {
					output.mark(op, "unauthorized")
					return nil
				}
				if _, _, err := bindOperation(ctx, tx, &op, bot); err != nil {
					return err
				}
				if op.Action == "mute" {
					if err := changeVisibilityTx(ctx, tx, op.TargetID, visibilityChange{UsePolicy: "quiet"}); err != nil {
						return err
					}
					changed++
				} else {
					n, err := forgetMemoryTx(ctx, tx, op.TargetID)
					if err != nil {
						return err
					}
					changed += n
				}
				output.mark(op, "applied")
				return nil
			}
			owner, usePolicy, err := bindOperation(ctx, tx, &op, bot)
			if err != nil {
				return err
			}
			if op.pending != nil && intent == "mute" {
				usePolicy = "quiet"
			}
			// 周期任务重新表述旧事实时，不能扩大原始证据允许使用的机器人范围。
			// A periodic rephrasing must not republish evidence confined to a single bot.
			if op.Scope == "personal" {
				var blocked bool
				if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM memory_evidence e JOIN memories m ON m.id=e.memory_id WHERE e.message_id=ANY($1) AND m.scope<>'personal')`, op.SourceIDs).Scan(&blocked); err != nil {
					return err
				}
				if blocked {
					output.mark(op, "protected")
					return nil
				}
			}
			var existingID, existingContent string
			var lastSeq int64
			var existingPinned bool
			var existingImportance float64
			var existingSensitive bool
			var existingUse, priorEventStatus string
			query := `SELECT id,content,last_source_sequence,pinned,importance,sensitive,use_policy,
			COALESCE((SELECT e.status FROM life_events e WHERE e.id=memories.id AND e.memory_version=memories.version), event_status) FROM memories WHERE status='active' AND scope=$4 AND companion_id=$5 AND (semantic_key=$1 OR content=$2 OR ($3<>'' AND id=$3)) ORDER BY (id=$3) DESC,(semantic_key=$1) DESC,last_source_sequence DESC LIMIT 1 FOR UPDATE`
			err = tx.QueryRowContext(ctx, query, strings.ToLower(strings.TrimSpace(op.Key)), strings.TrimSpace(op.Content), op.TargetID, op.Scope, owner).Scan(&existingID, &existingContent, &lastSeq, &existingPinned, &existingImportance, &existingSensitive, &existingUse, &priorEventStatus)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			if op.pending != nil && existingID != "" {
				// 片段授权只能处理未入库原话，不能借同名语义键间接覆盖其他记忆。
				return errPendingChanged
			}
			if existingSensitive {
				op.Sensitive = true
			}
			if existingUse == "quiet" {
				usePolicy = "quiet"
			}
			if existingID != "" && lastSeq > maxSeq {
				output.mark(op, "stale")
				return nil
			}
			// 事件详情变化不能顺便把“已结束”重置成进行中。明确状态变动也要留存旧版本。
			stateChanged := op.Kind == "event" && op.EventStatus != "" && op.EventStatus != priorEventStatus
			if op.Kind == "event" && op.EventStatus == "" && !historical {
				op.EventStatus = priorEventStatus
			}
			id := existingID
			if historical && existingContent != strings.TrimSpace(op.Content) {
				existingID = ""
				id = ""
			}
			if existingID != "" && existingContent == strings.TrimSpace(op.Content) && !historical && !stateChanged {
				// 重试产生的重复来源不算再次确认。只有新证据才能提高稳定性，避免反复读取强化错误记忆。
				// A duplicate source does not rehearse itself. Only genuinely new evidence refreshes stability.
				var novel bool
				if err := tx.QueryRowContext(ctx, "SELECT NOT EXISTS(SELECT 1 FROM memory_evidence WHERE memory_id=$1 AND message_id=$2)", id, sourceID).Scan(&novel); err != nil {
					return err
				}
				if novel {
					if _, err := tx.ExecContext(ctx, `UPDATE memories SET last_confirmed_at=GREATEST(last_confirmed_at,$2),last_source_sequence=$3,
     stability_days=LEAST(stability_days*1.25,36500),confidence=GREATEST(confidence,$4),updated_at=now() WHERE id=$1`, id, latestAt, maxSeq, op.Confidence); err != nil {
						return err
					}
					changed++
				}
			} else {
				if existingID != "" {
					if _, err := tx.ExecContext(ctx, "UPDATE memories SET status='superseded',valid_to=COALESCE($2::timestamptz,$3),updated_at=now() WHERE id=$1", existingID, op.ValidFrom, latestAt); err != nil {
						return err
					}
				}
				id = identifier()
				stability := policy.EventStabilityDays
				if op.Kind == "preference" {
					stability *= 2
				}
				if op.Kind == "fact" {
					stability *= 4
				}
				importance := op.Importance
				if existingID != "" && existingPinned {
					importance = math.Max(importance, existingImportance)
				}
				status := "active"
				if historical {
					status = "superseded"
				}
				if job.Kind == "explicit" {
					importance = math.Max(importance, .7)
				}
				_, err := tx.ExecContext(ctx, `INSERT INTO memories(id,content,kind,status,source_message_id,created_at,updated_at,search_tokens,semantic_key,confidence,importance,stability_days,last_confirmed_at,occurred_at,valid_from,valid_to,last_source_sequence,supersedes_id,pinned,scope,companion_id,use_policy,sensitive,episode)
     VALUES($1,$2,$3,$16,$4,now(),now(),$5,$6,$7,$8,$9,$10,$11,COALESCE($12::timestamptz,$10),$13,$14,NULLIF($15,''),$17,$18,$19,$20,$21,$22)`, id, strings.TrimSpace(op.Content), op.Kind, sourceID, strings.Join(searchTokens(op.Content), " "), strings.ToLower(strings.TrimSpace(op.Key)), op.Confidence, importance, stability, latestAt, op.OccurredAt, op.ValidFrom, op.ValidTo, maxSeq, existingID, status, existingID != "" && existingPinned, op.Scope, owner, usePolicy, op.Sensitive, encodeEpisode(op.Episode))
				if err != nil {
					return err
				}
				// 禁止将受限事实的派生文本存成可供增强向量使用的线索。
				if !policy.EnhancedVectors || op.Sensitive || op.Scope == "private" || usePolicy != "normal" || historical {
					op.Hints.Semantic = nil
				}
				if err := saveHints(ctx, tx, id, op.Content, op.Kind, op.Hints); err != nil {
					return err
				}
				changed++
			}
			if op.pending != nil {
				pendingApplied++
				// 这是新建的记录，权限已随 INSERT 写入。原消息只移除选中的片段。
				if op.Sensitive || op.Scope == "private" || usePolicy == "quiet" {
					restricted = append(restricted, job.SourceMessageID)
				}
			} else if op.Sensitive || op.Scope == "private" || usePolicy == "quiet" {
				restricted = append(restricted, op.SourceIDs...)
				tighten := visibilityChange{}
				if op.Sensitive {
					tighten.Sensitive = &op.Sensitive
				}
				if usePolicy == "quiet" {
					tighten.UsePolicy = "quiet"
				}
				if err := changeVisibilityTx(ctx, tx, id, tighten); err != nil {
					return err
				}
			}
			if op.Kind == "event" && op.EventStatus != "" {
				if _, err := tx.ExecContext(ctx, "UPDATE memories SET event_status=$2,version=version+CASE WHEN event_status<>$2 THEN 1 ELSE 0 END WHERE id=$1", id, op.EventStatus); err != nil {
					return err
				}
			}
			for _, source := range op.SourceIDs {
				if _, err := tx.ExecContext(ctx, "INSERT INTO memory_evidence(memory_id,message_id) VALUES($1,$2) ON CONFLICT DO NOTHING", id, source); err != nil {
					return err
				}
			}

			output.mark(op, "applied")
			return nil
		}
		// 只有彼此独立的普通事实允许局部回滚。遗忘、静默、片段替换和关系收紧仍为整体事务。
		independent := len(output.facts) > 0 && len(selected) == 0 && intent != "forget" && intent != "mute"
		for _, op := range output.Operations {
			if op.Sensitive || op.Scope == "private" || op.Episode != nil {
				independent = false
			}
		}
		for _, op := range output.Operations {
			if !independent {
				if err := applyOne(op); err != nil {
					return err
				}
				continue
			}
			before, n := changed, len(restricted)
			if _, err := tx.ExecContext(ctx, "SAVEPOINT memory_item"); err != nil {
				return err
			}
			if err := applyOne(op); err != nil {
				if !itemFailure(err) {
					return err
				}
				if _, err = tx.ExecContext(ctx, "ROLLBACK TO SAVEPOINT memory_item"); err != nil {
					return err
				}
				changed, restricted = before, restricted[:n]
				output.mark(op, "write_failed")
			}
			if _, err := tx.ExecContext(ctx, "RELEASE SAVEPOINT memory_item"); err != nil {
				return err
			}
		}
		if pendingApplied != len(selected) {
			return errPendingChanged
		}
		if job.Kind == "explicit" && (intent == "forget" || intent == "mute") {
			restricted = append(restricted, job.SourceMessageID)
		}
		if len(restricted) > 0 {
			if err := hideMessages(ctx, tx, restricted); err != nil {
				return err
			}
			summary = nil
		}
		if pendingApplied > 0 && pendingApplied == len(output.Operations) {
			// 待整理来源位于检查点之后，旧摘要中没有它。仅取消可能已读到该原话的
			// 在途周期任务，释放任务键后由 releaseExplicitIntent 重新排队。
			ids := make([]string, 0, len(selected))
			for _, p := range selected {
				ids = append(ids, p.Message)
			}
			if _, err := tx.ExecContext(ctx, `UPDATE jobs j SET state='completed',error=NULL,job_key=NULL,
 result='{"outcome":"invalidated","changed":0}',updated_at=now()
 WHERE j.conversation_id=$1 AND j.kind='periodic' AND j.state='running'
 AND EXISTS (SELECT 1 FROM messages m WHERE m.id=ANY($2) AND m.sequence>j.start_sequence AND m.sequence<=j.end_sequence)`, job.ConversationID, ids); err != nil {
				return err
			}
		} else if len(restricted) > 0 && changed > 0 {
			if err := invalidateMemoryDerivations(ctx, tx); err != nil {
				return err
			}
		}
		if job.Kind == "periodic" {
			if output.enqueueSummary && len(restricted) == 0 {
				if err := enqueueSummary(ctx, tx, job); err != nil {
					return err
				}
			}
			if summary != nil {
				raw, _ := json.Marshal(summary.State)
				if _, err := tx.ExecContext(ctx, `UPDATE conversations SET summary=$2,working_state=$3,summary_through=$4 WHERE id=$1 AND summary_through<=$4`, job.ConversationID, summary.Summary, string(raw), job.EndSequence); err != nil {
					return err
				}
			}
			// 只在提交实际批次时清除中间结果，失败重试仍能读取同一份标注。
			if _, err := tx.ExecContext(ctx, `UPDATE messages SET memory_information=NULL,memory_retry=NULL WHERE conversation_id=$1 AND sequence<=$2 AND (memory_information IS NOT NULL OR memory_retry IS NOT NULL)`, job.ConversationID, job.EndSequence); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "UPDATE conversations SET memory_checkpoint=GREATEST(memory_checkpoint,$2) WHERE id=$1", job.ConversationID, job.EndSequence); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `UPDATE jobs SET state='completed',error=NULL,job_key=NULL,result='{"outcome":"replaced"}',updated_at=now() WHERE conversation_id=$1 AND kind='periodic' AND state='failed' AND end_sequence<=$2`, job.ConversationID, job.EndSequence); err != nil {
				return err
			}
		}
		// 事实和相关索引处理完毕后再结束任务，让进度推进和内容写入同生效。
		outcome := "applied"
		if job.Kind == "explicit" && changed == 0 && (intent == "update" || intent == "mute" || intent == "forget") {
			outcome = "needs_clarification"
		}
		if err := finishMemoryJob(ctx, tx, job.ID, changed, outcome); err != nil {
			return err
		}
		if err := output.storeResults(ctx, tx, job, len(restricted) > 0); err != nil {
			return err
		}
		if job.Kind == "explicit" {
			return releaseExplicitIntent(ctx, tx, job, policy)
		}
		if job.Kind == "periodic" && policy.Enabled {
			_, err := enqueuePeriodic(ctx, tx, job.ConversationID, policy.ExtractionInterval)
			return err
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return changed, nil
}

func releaseExplicitIntent(ctx context.Context, tx *sql.Tx, job Job, policy MemoryPolicy) error {
	if job.Kind != "explicit" {
		return nil
	}
	if _, err := tx.ExecContext(ctx, "UPDATE messages SET memory_intent_pending=FALSE,memory_information=NULL WHERE id=$1", job.SourceMessageID); err != nil {
		return err
	}
	if policy.Enabled {
		_, err := enqueuePeriodic(ctx, tx, job.ConversationID, policy.ExtractionInterval)
		return err
	}
	return nil
}

func finishMemoryJob(ctx context.Context, tx *sql.Tx, id string, count int, outcome string) error {
	result, _ := json.Marshal(map[string]any{"changed": count, "outcome": outcome})
	_, err := tx.ExecContext(ctx, "UPDATE jobs SET state='completed',error=NULL,result=$2,updated_at=now(),job_key=CASE WHEN $3='invalidated' THEN NULL ELSE job_key END WHERE id=$1", id, string(result), outcome)
	return err
}

func (s *Store) JobStatus(ctx context.Context, id string) (map[string]any, error) {
	var state, kind string
	var result []byte
	var message sql.NullString
	var attempts int
	if err := s.db.QueryRowContext(ctx, "SELECT state,kind,result,error,attempts FROM jobs WHERE id=$1", id).Scan(&state, &kind, &result, &message, &attempts); err != nil {
		return nil, err
	}
	var detail any
	_ = json.Unmarshal(result, &detail)
	return map[string]any{"id": id, "state": state, "kind": kind, "result": detail, "detail": memoryJobDetail(kind, state, result), "error": message.String, "attempts": attempts}, nil
}
