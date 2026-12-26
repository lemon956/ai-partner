package companion

import (
	"context"
	"database/sql"
	"strings"
	"time"
)

func restrictedMemory(m Memory) bool {
	return m.UsePolicy == "quiet" || m.Sensitive || m.Scope == "private"
}

// Only the current utterance can authorize a restricted fact, never a topic
// from a summary, an embedding match, or a pin.
// 判断用户是否直接询问这条记忆，作为允许明说受限事实的重要条件。
func directMemoryQuestion(query string, m Memory) bool {
	q := strings.ToLower(strings.TrimSpace(query))
	for _, veto := range []string{"别提", "不想聊", "不要提", "别主动", "不要主动", "不想谈", "别再说", "不许说", "忘掉", "忘记", "不要再", "don't mention", "do not mention", "forget "} {
		if strings.Contains(q, veto) {
			return false
		}
	}
	// A topic invitation alone, even with a question mark, does not ask for
	// a restricted detail. An explicit question ("哪", "谁", ...) still can.
	cues := []string{"什么", "哪", "几时", "多少", "谁", "还记得", "告诉我", "回忆", "remember", "tell me", "what ", "where ", "when "}
	invitation := false
	for _, word := range []string{"聊聊", "说说", "想谈", "想聊"} {
		if strings.Contains(q, word) {
			invitation = true
			break
		}
	}
	asked := !restrictedMemory(m) && invitation
	if !invitation {
		cues = append(cues, "?", "？", "吗", "呢")
	}
	for _, word := range cues {
		if strings.Contains(q, word) {
			asked = true
			break
		}
	}
	if !asked {
		return false
	}
	terms := map[string]bool{}
	for _, t := range searchTokens(m.Content) {
		terms[t] = true
	}
	for _, t := range searchTokens(q) {
		if !terms[t] || len([]rune(t)) < 2 {
			continue
		}
		switch t {
		case "记得", "我的", "我们", "什么", "用户", "还记", "之前", "那个", "这个", "喜欢", "个人", "是谁", "现在", "还是", "的是", "的事", "以前", "知道", "事情", "时候", "曾经", "一起", "上次", "可以", "今天", "明天", "昨天", "最近", "有关", "聊天", "有个", "说过", "那件", "件事", "the", "you", "my", "is", "me", "what", "remember":
			continue
		}
		return true
	}
	return false
}

// 结合使用策略、用户当前意图、最近提及情况和到期事件决定如何在对话中使用记忆。
func memoryDecision(m Memory, query string, recent, due bool) string {
	direct := directMemoryQuestion(query, m)
	if restrictedMemory(m) && !direct {
		return "ignore"
	}
	if m.Confidence < .80 {
		return "ask"
	}
	if direct {
		return "explicit"
	}
	if recent {
		return "implicit"
	}
	if due && m.Kind == "event" && m.Status == "active" && m.EventStatus == "open" {
		return "follow_up"
	}
	if m.Kind == "preference" || m.Kind == "agreement" || m.Relevance < .45 {
		return "implicit"
	}
	return "explicit"
}

func (s *Store) recentUses(ctx context.Context, bot string) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT u.memory_id FROM memory_uses u JOIN messages x ON x.id=u.message_id JOIN conversations c ON c.id=x.conversation_id
 WHERE c.companion_id=$1 AND x.status IN ('completed','interrupted') AND u.used_at>$2 AND u.decision<>'implicit'`, bot, s.clockNow().Add(-24*time.Hour))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			return nil, err
		}
		seen[id] = true
	}
	return seen, rows.Err()
}

// 记录实际使用情况供后续控制重复提及频率，这类记录不会增加事实证据。
func (s *Store) recordUses(ctx context.Context, message string, items []Memory) error {
	if len(items) == 0 {
		return nil
	}
	return s.transaction(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "SELECT epoch FROM memory_clock WHERE id=1 FOR SHARE"); err != nil {
			return err
		}
		for _, m := range items {
			r, err := tx.ExecContext(ctx, `INSERT INTO memory_uses(memory_id,message_id,decision,used_at)
 SELECT m.id,x.id,$3,$4 FROM memories m JOIN messages x ON x.id=$2 JOIN conversations c ON c.id=x.conversation_id
 WHERE m.id=$1 AND (m.scope='personal' OR m.companion_id=c.companion_id) AND m.use_policy=$5 AND m.sensitive=$6 AND m.scope=$7 AND m.version=$8 AND m.status=$9
 ON CONFLICT DO NOTHING`, m.ID, message, m.Decision, s.clockNow(), m.UsePolicy, m.Sensitive, m.Scope, m.Version, m.Status)
			if err != nil {
				return err
			}
			n, _ := r.RowsAffected()
			if n == 0 {
				return httpError{409, "记忆已变化，请重新发送"}
			}
			if restrictedMemory(m) {
				if err = hideMessages(ctx, tx, []string{message}); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func memoryPromptItem(m Memory) map[string]any {
	d := map[string]any{"id": m.ID, "scope": m.Scope, "kind": m.Kind, "decision": m.Decision}
	if m.Decision == "ask" {
		return d
	}
	d["content"] = m.Content
	d["confidence"] = m.Confidence
	d["occurred_at"] = m.OccurredAt
	d["valid_from"] = m.ValidFrom
	d["valid_to"] = m.ValidTo
	d["historical"] = m.Status != "active"
	if m.Episode != nil {
		d["episode"] = m.Episode
	}
	if m.Kind == "event" {
		d["event_status"] = m.EventStatus
	}
	return d
}

const usageGuidance = "personal 是用户资料，不能据此声称共同经历。relationship 只涉及你们双方，companion 是你的设定，private 仅回答本次提问。implicit 只默默适配，不提旧事；explicit 可自然引用；ask 只中性澄清，不猜细节；follow_up 可轻问一次进展，不预设结果。\n"
