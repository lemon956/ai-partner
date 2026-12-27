package companion

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
)

// 编号只在该批次内有效。位置指向 messages 中的 information 数组，不再复制一次用户原文。
type factRef struct {
	ID     string `json:"id"`
	Source string `json:"source_message_id"`
	Index  int    `json:"index"`
	Retry  bool   `json:"retry,omitempty"`
	span   informationSpan
}

// 诊断只带本批局部编号、处理次数和后端枚举，不输出原话、标签、模型响应或数据库主键。
type factTrace struct {
	Excerpt     string `json:"excerpt,omitempty"` // 仅隔离评测从虚构来源恢复，正式追踪留空。
	ID          string `json:"id"`
	Index       int    `json:"index"`
	Turn        int    `json:"turn,omitempty"`
	AttemptTurn int    `json:"attempt_turn,omitempty"`
	Retry       bool   `json:"retry,omitempty"`
	Status      string `json:"status"`
	Attempts    int    `json:"attempts"`
}

func (r factResult) trace() factTrace {
	return factTrace{ID: r.ID, Index: r.Index, Retry: r.Retry, Status: r.Status, Attempts: r.Attempts}
}

type factDecision struct {
	ID          string `json:"fact_id"`
	Disposition string `json:"disposition"`
}
type factResult struct {
	factRef
	Status   string `json:"status"`
	Attempts int    `json:"attempts"`
}

func indexFacts(messages []EvidenceMessage) []factRef {
	var refs []factRef
	for _, m := range messages {
		if m.Role != "user" {
			continue
		}
		for i, span := range informationSpans(m.Content, m.Information) {
			refs = append(refs, factRef{ID: "I" + strconv.Itoa(len(refs)+1), Source: m.ID, Index: i + 1, Retry: m.retry, span: span})
		}
	}
	return refs
}

// 将一条事实绑定到一个写入或一个明确的不写入原因。编号不能替代来源、目标、权限核验。
type factPlan struct {
	result  MemoryExtraction
	byID    map[string]*factResult
	keys    map[string]bool
	coupled bool
}

func newFactPlan(facts []factRef) *factPlan {
	p := &factPlan{byID: map[string]*factResult{}, keys: map[string]bool{}}
	p.result.Operations = []MemoryOperation{}
	p.result.facts = make([]factResult, len(facts))
	for i, f := range facts {
		r := &p.result.facts[i]
		*r = factResult{factRef: f, Status: "missing"}
		p.byID[f.ID] = r
	}
	return p
}

func (p *factPlan) pending() []string {
	var ids []string
	for _, r := range p.result.facts {
		switch r.Status {
		case "missing", "invalid", "conflict":
			ids = append(ids, r.ID)
		}
	}
	return ids
}

// 按事实、目标和语义键找冲突，不能用数组顺序决定谁覆盖谁。
func decisionKeys(op MemoryOperation) []string {
	var keys []string
	if op.TargetID != "" {
		keys = append(keys, "target:"+op.TargetID)
	}
	if op.Action == "upsert" && op.ValidTo == nil && op.Scope != "session" {
		scope := op.Scope
		if scope == "" {
			scope = "personal"
			if op.Kind == "episode" {
				scope = "relationship"
			}
		}
		keys = append(keys, scope+":"+strings.ToLower(strings.TrimSpace(op.Key)))
	}
	return keys
}

func (p *factPlan) accept(out MemoryExtraction, job Job, messages []EvidenceMessage, refs memoryReferences, policy MemoryPolicy, pending []pendingStatement) {
	allowed := map[string]bool{}
	second := false
	for _, id := range p.pending() {
		allowed[id] = true
		p.byID[id].Attempts++
		second = p.byID[id].Attempts > 1
	}
	counts := map[string]int{}
	for _, d := range out.Decisions {
		counts[d.ID]++
	}
	for i := range out.Operations {
		op := &out.Operations[i]
		if op.Sensitive || op.Scope == "private" || op.Action == "forget" || op.Action == "mute" || strings.HasPrefix(op.TargetID, "P") {
			p.coupled = true
		}
		// 兼容只会返回消息来源的旧模型。仅在单一来源、单一片段时可无歧义映射。
		if len(op.FactIDs) == 0 && len(op.SourceIDs) == 1 {
			for _, r := range p.result.facts {
				if r.Source == op.SourceIDs[0] {
					op.FactIDs = append(op.FactIDs, r.ID)
				}
			}
			if len(op.FactIDs) > 1 {
				op.FactIDs = nil
			}
		}
		for _, id := range op.FactIDs {
			counts[id]++
		}
		for _, k := range decisionKeys(*op) {
			counts[k]++
		}
	}
	for _, d := range out.Decisions {
		if !allowed[d.ID] {
			continue
		}
		r := p.byID[d.ID]
		if counts[d.ID] != 1 {
			r.Status = "conflict"
			continue
		}
		switch d.Disposition {
		case "temporary", "duplicate", "ignore":
			r.Status = d.Disposition
		case "defer":
			r.Status = "deferred"
		default:
			r.Status = "invalid"
		}
	}
	for _, op := range out.Operations {
		status := "ready"
		keys := decisionKeys(op)
		for _, k := range keys {
			if p.keys[k] || counts[k] > 1 {
				status = "conflict"
			}
		}
		for _, id := range op.FactIDs {
			if !allowed[id] || !slices.Contains(op.SourceIDs, p.byID[id].Source) {
				status = "invalid"
				break
			}
			if counts[id] > 1 {
				status = "conflict"
			}
		}
		for _, src := range op.SourceIDs {
			for _, r := range p.result.facts {
				if r.Source != src {
					continue
				}
				// 只允许整理被暂缓的片段，禁止以同一消息其他内容冒充重试。
				if len(op.FactIDs) == 0 || r.Retry && !slices.ContainsFunc(op.FactIDs, func(id string) bool { return p.byID[id] != nil && p.byID[id].Source == src }) {
					status = "invalid"
				}
			}
		}
		// 混合批次允许无标注的旧消息单独写入一次，补决策不能借它新增其他操作。
		if len(op.FactIDs) == 0 && (status != "ready" || second) {
			continue
		}
		single := MemoryExtraction{ExplicitIntent: out.ExplicitIntent, Operations: []MemoryOperation{op}}
		if status == "ready" {
			if op.invalid || len(p.result.Operations) >= 12 || validateExtraction(single, messages) != nil || resolvePending(&single, job, policy, pending) != nil || refs.resolve(&single, job, policy) != nil {
				status = "invalid"
			} else if op.Confidence < policy.MinimumConfidence {
				status = "deferred"
			}
		}
		if status == "ready" {
			for _, k := range keys {
				p.keys[k] = true
			}
			p.result.ExplicitIntent = out.ExplicitIntent
			p.result.Operations = append(p.result.Operations, single.Operations[0])
		}
		for _, id := range op.FactIDs {
			if allowed[id] {
				p.byID[id].Status = status
			}
		}
	}
}

func (out *MemoryExtraction) mark(op MemoryOperation, status string) {
	for i := range out.facts {
		if slices.Contains(op.FactIDs, out.facts[i].ID) {
			out.facts[i].Status = status
		}
	}
}

// 补决策只处理漏项/格式冲突，不让模型再次判断原文提取是否完整。低置信度等待后续语境。
// 同批涉及片段替换、隐私收紧时不部分放行，避免从一次失败中泄漏用户要求保护的信息。
func (p *factPlan) finish(job Job) MemoryExtraction {
	retry := job.Kind == "periodic" || memoryJobIntent(job) == "remember"
	for i := range p.result.facts {
		r := &p.result.facts[i]
		if r.Status == "deferred" && (!retry || r.Retry) {
			r.Status = "expired"
		}
	}
	if p.coupled && slices.ContainsFunc(p.result.facts, func(r factResult) bool {
		switch r.Status {
		case "expired", "deferred", "missing", "invalid", "conflict", "retry_failed":
			return true
		}
		return false
	}) {
		p.result.Operations = nil
		for i, r := range p.result.facts {
			if r.Status == "ready" || r.Status == "deferred" {
				p.result.facts[i].Status = "protected"
			}
		}
	}
	return p.result
}

func (out *MemoryExtraction) storeResults(ctx context.Context, tx *sql.Tx, job Job, restricted bool) error {
	if len(out.facts) == 0 {
		return nil
	}
	retry := map[string][]informationSpan{}
	for i := range out.facts {
		r := &out.facts[i]
		if r.Status == "ready" {
			r.Status = "skipped"
		}
		if r.Status == "deferred" {
			if restricted {
				r.Status = "protected"
				continue
			}
			retry[r.Source] = append(retry[r.Source], r.span)
		}
	}
	for id, spans := range retry {
		if _, err := tx.ExecContext(ctx, `UPDATE messages SET memory_retry=$1 WHERE id=$2 AND conversation_id=$3 AND memory_allowed=1 AND NOT memory_hidden AND memory_excerpt IS NULL`, string(mustJSON(spans)), id, job.ConversationID); err != nil {
			return err
		}
	}
	_, err := tx.ExecContext(ctx, `UPDATE jobs SET result=result||jsonb_build_object('facts',$2::jsonb) WHERE id=$1`, job.ID, string(mustJSON(out.facts)))
	return err
}

// PostgreSQL 一条语句失败后事务会进入异常态。只回滚独立条目的数据错误，连接、锁和系统错误仍交给队列重试。
func itemFailure(err error) bool {
	var state interface{ SQLState() string }
	return errors.Is(err, sql.ErrNoRows) || errors.Is(err, errRelatedMemory) || errors.As(err, &state) && (strings.HasPrefix(state.SQLState(), "22") || strings.HasPrefix(state.SQLState(), "23"))
}

var errRelatedMemory = errors.New("经历引用不可见或循环的记忆")

// 先严格解析外壳，再逐个解析操作。单项字段类型错误只提取其局部编号用于报错，
// 不把错误数据当作可执行操作。整个响应不是合法 JSON 时仍执行原格式纠正流程。
func decodeFactBatch(raw []byte, out *MemoryExtraction) error {
	var batch struct {
		Explicit   bool              `json:"explicit_intent"`
		Operations []json.RawMessage `json:"operations"`
		Decisions  []json.RawMessage `json:"decisions"`
	}
	if err := decodeObject(raw, &batch); err != nil {
		return err
	}
	if batch.Operations == nil {
		return errors.New("记忆输出缺少 operations 数组")
	}
	out.ExplicitIntent = batch.Explicit
	out.Operations = []MemoryOperation{}
	for _, data := range batch.Operations {
		var op MemoryOperation
		if err := decodeObject(data, &op); err != nil {
			var ref struct {
				IDs []string `json:"fact_ids"`
			}
			_ = json.Unmarshal(data, &ref)
			op = MemoryOperation{FactIDs: ref.IDs, invalid: true}
			// 结构损坏时无法确认原来是否需要隐私收紧，禁止不完整的敏感操作。
			var fields map[string]json.RawMessage
			if json.Unmarshal(data, &fields) == nil {
				op.Sensitive = fields["sensitive"] != nil && string(fields["sensitive"]) != "false" && string(fields["sensitive"]) != "null"
				_ = json.Unmarshal(fields["scope"], &op.Scope)
				_ = json.Unmarshal(fields["target_id"], &op.TargetID)
				_ = json.Unmarshal(fields["action"], &op.Action)
			}
		}
		out.Operations = append(out.Operations, op)
	}
	for _, data := range batch.Decisions {
		var d factDecision
		if decodeObject(data, &d) == nil {
			out.Decisions = append(out.Decisions, d)
		}
	}
	return nil
}

// 终端用户只需要知道结果，具体失败位置留在后台追踪。不能把部分写入显示成全部成功。
func memoryJobDetail(kind, state string, result []byte) string {
	switch state {
	case "pending", "running":
		return "正在整理记忆"
	case "failed":
		return "记忆整理未完成，可在记忆页重试"
	}
	var v struct {
		Outcome string       `json:"outcome"`
		Changed int          `json:"changed"`
		Facts   []factResult `json:"facts"`
	}
	if json.Unmarshal(result, &v) != nil {
		return "暂时没有整理详情"
	}
	switch v.Outcome {
	case "needs_clarification":
		return "还没确定是哪条记忆，请补充具体的人或事。"
	case "invalidated":
		return "原内容已变更，本次整理已取消"
	case "skip":
		return "这条消息不会写入长期记忆"
	}
	if kind == "intent" {
		return "信息提取已完成，无需立即更新长期记忆"
	}
	if kind == "summary" {
		return "摘要整理已完成"
	}
	var deferred, failed bool
	for _, f := range v.Facts {
		switch f.Status {
		case "deferred":
			deferred = true
		case "conflict", "write_failed", "source_unavailable", "invalid", "missing", "retry_failed", "unauthorized", "protected":
			failed = true
		}
	}
	if failed {
		if v.Changed > 0 {
			return "部分记忆已更新，其余内容未写入"
		}
		return "本次整理未能写入记忆"
	}
	if deferred {
		if v.Changed > 0 {
			return "部分记忆已更新，其余内容留到下一批整理"
		}
		return "信息还不够明确，留到下一批整理"
	}
	if v.Changed > 0 {
		return "记忆已更新"
	}
	return "未发现需要新增或修改的长期记忆"
}
