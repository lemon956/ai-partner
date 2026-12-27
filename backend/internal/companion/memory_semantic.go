package companion

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"time"
	"unicode"
)

const maxRecallTargets = 4

var recallModes = []string{"none", "lookup", "reference", "complex", "multi"}

// 这是本轮检索信号。它没有写入权限，不能改变记忆范围、可见性或原始问题。
type recallDecision struct {
	Mode    string   `json:"mode"`
	Targets []string `json:"targets"`
}

// 兼容只能输出 JSON 的模型。错误的可选字段只会跳过增强，不影响信息提取。
func (d *recallDecision) UnmarshalJSON(data []byte) error {
	type plain recallDecision
	var v plain
	if json.Unmarshal(data, &v) == nil {
		*d = recallDecision(v)
	}
	return nil
}

// 只接受结构完整的检索计划。短追问的主体往往只存在于上文，不能要求它在原话里逐字出现。
func (i MemoryIntent) recallFor(policy MemoryPolicy) *recallDecision {
	if i.Action != "none" || i.Confidence < policy.MinimumConfidence {
		return &recallDecision{Mode: "none"}
	}
	if i.Recall == nil {
		return nil
	}
	d := &recallDecision{Mode: i.Recall.Mode}
	targets := i.Recall.Targets
	switch d.Mode {
	case "none", "lookup", "complex":
		return d
	case "reference":
		// 仅显式空数组表示模型无法唯一确定指代对象。字段缺失时回退原句。
		if targets == nil || len(targets) > 1 {
			return nil
		}
	case "multi":
		if len(targets) < 2 || len(targets) > maxRecallTargets {
			return nil
		}
	default:
		return nil
	}
	for _, target := range targets {
		target = strings.TrimSpace(target)
		if !validLength(target, 1, 160) || strings.IndexFunc(target, unicode.IsControl) >= 0 {
			return nil
		}
		for _, prev := range d.Targets {
			if strings.EqualFold(prev, target) {
				return nil
			}
		}
		d.Targets = append(d.Targets, target)
	}
	return d
}

type semanticKey struct{}
type semanticTurn struct {
	ready          chan *recallDecision
	messageID      string
	probe, clarify bool
	summary        string
}

func semanticFor(ctx context.Context) *semanticTurn {
	t, _ := ctx.Value(semanticKey{}).(*semanticTurn)
	return t
}

// 先订阅再提交用户消息。前台超时或离开后，后台仍可正常完成记忆维护。
// 传递的是一次性结果，不需要把查询词保存到消息或数据库。
func (s *Store) watchRecall(ctx context.Context) (context.Context, func()) {
	t := &semanticTurn{ready: make(chan *recallDecision, 1)}
	return context.WithValue(ctx, semanticKey{}, t), func() { s.intentWaiters.Delete(t.messageID) }
}
func (s *Store) deliverRecall(id string, d *recallDecision) {
	if ch, ok := s.intentWaiters.LoadAndDelete(id); ok {
		ch.(chan *recallDecision) <- d
	}
}

type semanticResult struct {
	Cues    []string `json:"cues"`
	Clarify bool     `json:"needs_clarification"`
}

// u 是该轮的用户消息。只读评测和正式对话都排除基于受限记忆的上下文，
// 避免补全后的检索目标将它们转发给向量或重排服务。
const safeSemanticTurn = `NOT EXISTS (SELECT FROM memory_evidence e JOIN memories m ON e.memory_id=m.id WHERE e.message_id=u.id AND NOT (` + proactiveFilter + `))
 AND NOT EXISTS (SELECT FROM memory_uses r JOIN memories m ON r.memory_id=m.id WHERE r.message_id IN
 (SELECT x.id FROM messages x WHERE x.turn_user_id=u.id) AND NOT (` + proactiveFilter + `))`

// 只取当前对话已完成且允许使用的轮次。跳过包含受限证据、引用过受限记忆的消息。
// 若摘要覆盖范围可能包含受限事实，则整段省略，避免从压缩后的文字猜测来源。
func (s *Store) semanticHistory(ctx context.Context, id string, t *semanticTurn) ([]EvidenceMessage, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT m.role,COALESCE(m.memory_excerpt,m.content) FROM messages m
 JOIN messages u ON u.id=COALESCE(m.turn_user_id,m.id)
 WHERE m.conversation_id=$1 AND u.turn_completed AND u.memory_allowed=1 AND NOT u.memory_intent_pending
 AND NOT u.memory_hidden AND NOT m.memory_hidden AND m.operation IS NULL AND m.status='completed' AND COALESCE(m.memory_excerpt,m.content)<>''
 AND `+safeSemanticTurn+`
 ORDER BY m.sequence DESC LIMIT 6`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	history := []EvidenceMessage{}
	for rows.Next() {
		var m EvidenceMessage
		if err := rows.Scan(&m.Role, &m.Content); err != nil {
			return nil, err
		}
		m.Content = boundedText(m.Content, 240)
		history = append(history, m)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	for l, r := 0, len(history)-1; l < r; l, r = l+1, r-1 {
		history[l], history[r] = history[r], history[l]
	}
	if t.summary != "" {
		var blocked bool
		err = s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM messages x WHERE x.conversation_id=$1 AND
   (x.memory_hidden OR (x.role='user' AND x.memory_allowed=0 AND x.turn_completed)
   OR EXISTS (SELECT FROM memory_evidence e JOIN memories m ON e.memory_id=m.id WHERE e.message_id=x.id AND NOT (`+proactiveFilter+`))
   OR EXISTS (SELECT FROM memory_uses r JOIN memories m ON r.memory_id=m.id WHERE r.message_id=x.id AND NOT (`+proactiveFilter+`))))`, id).Scan(&blocked)
		if err != nil {
			return nil, err
		}
		if blocked {
			t.summary = ""
		}
	}
	return history, nil
}

// 只有只读评测缺少正在执行的意图任务，它不提交写入操作。
func (t *semanticTurn) decision(ctx context.Context, cfg Settings, provider *CompatibleProvider, q string, history []EvidenceMessage, call bool) *recallDecision {
	if t.probe {
		p, input := intentInput(cfg, q, "", history)
		if p.BaseURL == "" || !p.Enabled || p.missingModelIdentifier() {
			return nil
		}
		var out MemoryIntent
		if collectStructured(ctx, provider, p, memoryIntentPrompt, input, &out) != nil || out.validate() != nil {
			return nil
		}
		return out.recallFor(cfg.Memory)
	}
	wait := 1500 * time.Millisecond
	if call {
		wait = 450 * time.Millisecond
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case d := <-t.ready:
		return d
	case <-ctx.Done():
		return nil
	case <-timer.C:
		return nil
	}
}

// 为复杂问题提供少量可见候选作为参考，不用词面匹配判断是否需要进一步理解。
func semanticEvidence(candidates map[string]*recallCandidate, policy MemoryPolicy) []string {
	var list []*recallCandidate
	for _, c := range candidates {
		if c.Memory.Status == "active" && c.Memory.Confidence >= policy.MinimumConfidence && !restrictedMemory(c.Memory) && c.scores["anchor"] == 0 && c.Relevance >= policy.RecallThreshold {
			list = append(list, c)
		}
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Relevance == list[j].Relevance {
			return list[i].Memory.ID < list[j].Memory.ID
		}
		return list[i].Relevance > list[j].Relevance
	})
	var facts []string
	for _, v := range list[:min(len(list), policy.MaxRecalled, 4)] {
		facts = append(facts, boundedText(v.Memory.Content, 200))
	}
	return facts
}
