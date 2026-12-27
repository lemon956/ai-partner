package companion

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strconv"
	"strings"
)

// 候选生成、写入前复查共用条件。只有已完成意图判断的普通用户轮次可以提供
// 待整理事实。已入库的事实仍走 M 编号，跨机器人、跳过、已隐藏及未决来源不可用。
const pendingEligibleSQL = `m.role='user' AND m.status='completed' AND m.turn_completed
 AND m.memory_allowed=1 AND NOT m.memory_hidden AND NOT m.memory_intent_pending
 AND m.sequence>(SELECT c.memory_checkpoint FROM conversations c WHERE c.id=m.conversation_id)
 AND EXISTS (SELECT 1 FROM jobs j WHERE j.source_message_id=m.id AND j.kind='intent'
    AND j.state='completed' AND j.result->>'outcome'='none')
 AND (m.memory_excerpt IS NOT NULL OR NOT EXISTS (SELECT 1 FROM memory_evidence e WHERE e.message_id=m.id))`

type pendingStatement struct {
	ID       string `json:"id"`
	Message  string `json:"message_id"`
	Text     string `json:"text"`
	original string
}

// 只按原文中已有的分隔符划分。保留片段原文，避免模型通过返回改写后的
// 文字、任意偏移或原始消息 ID 来指定需要移除的内容。
func statementParts(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool {
		return strings.ContainsRune("，；。！？;\n\r", r)
	})
}

func pendingStatements(job Job, messages []EvidenceMessage) []pendingStatement {
	intent := memoryJobIntent(job)
	if job.Kind != "explicit" || (intent != "update" && intent != "mute" && intent != "forget") {
		return nil
	}
	var items []pendingStatement
	for i := len(messages) - 1; i >= 0 && len(items) < 24; i-- {
		m := messages[i]
		if !m.pending || m.Role != "user" || m.ID == job.SourceMessageID {
			continue
		}
		for _, part := range statementParts(m.Content) {
			text := strings.TrimSpace(part)
			if !validLength(text, 1, 2000) {
				continue
			}
			items = append(items, pendingStatement{ID: "P" + strconv.Itoa(len(items)+1), Message: m.ID, Text: text, original: m.Content})
			if len(items) == 24 {
				break
			}
		}
	}
	return items
}

func resolvePending(out *MemoryExtraction, job Job, policy MemoryPolicy, items []pendingStatement) error {
	seen := map[string]bool{}
	intent := memoryJobIntent(job)
	for i := range out.Operations {
		op := &out.Operations[i]
		if !strings.HasPrefix(op.TargetID, "P") {
			continue
		}
		index := slices.IndexFunc(items, func(p pendingStatement) bool { return p.ID == op.TargetID })
		if index < 0 || job.Kind != "explicit" {
			return errors.New("待整理目标不在本轮候选范围内")
		}
		p := &items[index]
		if seen[p.ID] {
			return errors.New("不能重复操作同一待整理片段")
		}
		seen[p.ID] = true
		if (intent != "update" || op.Action != "upsert") && (intent != "mute" || op.Action != "mute") && (intent != "forget" || op.Action != "forget") {
			return errors.New("待整理操作与用户本轮意图不符")
		}
		if !finite(op.Confidence) || op.Confidence < policy.MinimumConfidence || op.Confidence > 1 || (op.Scope != "" && !validScope(op.Scope)) || op.ValidTo != nil {
			return errors.New("待整理目标不够明确，请返回空操作或有效的当前事实")
		}
		for _, id := range op.SourceIDs {
			if id != job.SourceMessageID && id != p.Message {
				return errors.New("待整理操作只允许引用当前请求和选中片段的来源")
			}
		}
		if !slices.Contains(op.SourceIDs, p.Message) {
			op.SourceIDs = append(op.SourceIDs, p.Message)
		}
		op.pending = p
		op.TargetID = "" // P 编号绝不进入已有记忆的修改、静默或删除 SQL。
	}
	return nil
}

var errPendingChanged = errors.New("待整理来源已变化")

// 在同一写事务中锁住原始用户来源。模型推理期间周期任务可能已提交，必须再检查
// 游标和片段快照，不能改到已处理或不再允许使用的内容。

func consumePending(ctx context.Context, tx *sql.Tx, job Job, selected []*pendingStatement) error {
	byMessage := map[string][]*pendingStatement{}
	for _, p := range selected {
		byMessage[p.Message] = append(byMessage[p.Message], p)
	}
	for id, targets := range byMessage {
		var text string
		err := tx.QueryRowContext(ctx, `SELECT COALESCE(m.memory_excerpt,m.content) FROM messages m
 WHERE m.id=$1 AND m.conversation_id=$2 AND m.sequence<$3 AND `+pendingEligibleSQL+` FOR UPDATE OF m`, id, job.ConversationID, job.EndSequence).Scan(&text)
		if errors.Is(err, sql.ErrNoRows) {
			return errPendingChanged
		}
		if err != nil {
			return err
		}
		parts := statementParts(text)
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		remove := map[string]bool{}
		for _, p := range targets {
			if p.original != text || p.Text == "" || !slices.Contains(parts, p.Text) {
				return errPendingChanged
			}
			remove[p.Text] = true
		}
		keep := slices.DeleteFunc(parts, func(part string) bool { return part == "" || remove[part] })
		// 不修改聊天历史。配对回复可能复述原事实，整条退出模型上下文。
		if _, err = tx.ExecContext(ctx, `UPDATE messages SET memory_information=NULL,memory_retry=NULL,memory_excerpt=CASE WHEN id=$1 THEN $2 ELSE '' END
 WHERE id=$1 OR turn_user_id=$1`, id, strings.Join(keep, "；")); err != nil {
			return err
		}
	}
	return nil
}
