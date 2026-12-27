package companion

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// 每次提取只给模型本轮候选的短编号。原始消息 ID 只用于标注来源，不是可更改的记忆 ID。
// 这些编号仅在当前请求有效，进入写事务前必须还原并再次核对可见范围。
type memoryReferences map[string]string

func indexMemoryTargets(known []Memory) memoryReferences {
	refs := make(memoryReferences, len(known))
	for i := range known {
		key := "M" + strconv.Itoa(i+1)
		refs[key] = known[i].ID
		known[i].ID = key
		known[i].SourceContent = nil
		known[i].SourceConversationID = nil
		known[i].SourceMessageID = nil
		if known[i].Episode != nil {
			episode := *known[i].Episode
			episode.RelatedIDs = nil
			known[i].Episode = &episode
		}
	}
	return refs
}

func (refs memoryReferences) resolve(out *MemoryExtraction, job Job, policy MemoryPolicy) error {
	seen := map[string]bool{}
	keys := map[string]bool{}
	intent := memoryJobIntent(job)
	if job.Kind == "explicit" && len(out.Operations) > 0 && (!out.ExplicitIntent || intent == "") {
		return errors.New("即时更新的操作与意图不一致，没有明确意图时应返回空操作数组")
	}
	for i := range out.Operations {
		op := &out.Operations[i]
		if (intent == "forget" || intent == "mute") && op.Action != intent {
			return errors.New("此请求只允许对应的遗忘或静默操作")
		}
		// 明确更正必须指向本轮提供的目标，不能绕开编号核验再凭语义键猜中数据库记录。
		if intent == "update" && op.Action == "upsert" && op.TargetID == "" && op.pending == nil {
			return errors.New("更正必须选取本轮已有记忆或待整理原话，无法确认时返回空操作")
		}
		if op.Action == "upsert" && op.Scope != "session" && op.ValidTo == nil {
			// 多条不同属性落在同一键会互相覆盖。要求整批改正，避免只留下第一条或最后一条。
			scope := op.Scope
			if scope == "" {
				scope = "personal"
				if op.Kind == "episode" {
					scope = "relationship"
				}
			}
			key := scope + "/" + strings.ToLower(strings.TrimSpace(op.Key))
			if keys[key] {
				return errors.New("同一范围的记忆键重复，合并同一属性，其他属性使用独立键")
			}
			keys[key] = true
		}
		if op.Episode != nil {
			for k, key := range op.Episode.RelatedIDs {
				id, ok := refs[key]
				if !ok {
					return errors.New("经历关联目标不在本次可见范围内")
				}
				op.Episode.RelatedIDs[k] = id
			}
		}
		if op.TargetID != "" {
			id, ok := refs[op.TargetID]
			if !ok {
				return errors.New("记忆目标不在本次可更新范围内")
			}
			if seen[id] {
				return errors.New("同一记忆不能重复修改，请合并为一个操作")
			}
			seen[id] = true
			op.TargetID = id
		}
		if job.Kind == "explicit" && !slices.Contains(op.SourceIDs, job.SourceMessageID) {
			return errors.New("显式记忆操作缺少请求来源")
		}
		if op.Action == "forget" || op.Action == "mute" {
			if job.Kind != "explicit" || memoryJobIntent(job) != op.Action {
				return errors.New("本轮没有对应的遗忘或静默授权")
			}
			if !finite(op.Confidence) || op.Confidence < policy.MinimumConfidence || op.Confidence > 1 {
				return errors.New("遗忘目标不够明确")
			}
		}
	}
	return nil
}

// 仅纠正本地格式或证据校验失败。网络错误交给原有路由和任务队列；失败响应不进入下一次提示。
func (w *MemoryWorker) extract(ctx context.Context, settings Settings, job Job, messages []EvidenceMessage, known []Memory, input map[string]any) (MemoryExtraction, string, error) {
	facts := indexFacts(messages)
	refs := indexMemoryTargets(known)
	input["existing_memories"] = known
	pending := pendingStatements(job, messages)
	if len(pending) > 0 {
		input["pending_statements"] = pending
	}
	if job.Kind == "explicit" && len(refs) == 0 && len(pending) == 0 {
		switch memoryJobIntent(job) {
		case "update", "forget", "mute":
			// 空候选集合不可能产生有效修改。省去一次模型调用，仍由写事务完成状态与进度。
			out := MemoryExtraction{Operations: []MemoryOperation{}}
			for _, f := range facts {
				out.facts = append(out.facts, factResult{factRef: f, Status: "no_target"})
			}
			return out, "提取校验", nil
		}
	}
	plan := newFactPlan(facts)
	if len(facts) > 0 {
		input["facts"] = facts
	}
	profile := settings.Profile("memory")
	// 中间标注重复引用了原文。小窗口优先保留完整消息，绝不为标签截断用户证据。
	window := profile.ContextWindow
	if window == 0 {
		window = 32768
	}
	if estimatedTokens(automaticMemoryPrompt)+estimatedTokens(string(mustJSON(input)))+profile.MaxOutputTokens > window {
		// 小窗口仍保留每个编号和对应的原文位置。将引用替换为字符区间，避免丢失覆盖检查。
		if len(facts) > 0 {
			offsets := map[string][]int{}
			for _, f := range facts {
				for _, m := range messages {
					if m.ID == f.Source {
						offsets[f.ID] = []int{len([]rune(m.Content[:f.span.Start])), len([]rune(m.Content[:f.span.End]))}
						break
					}
				}
			}
			input["fact_offsets"] = offsets
		}
		plain := slices.Clone(messages)
		for i := range plain {
			plain[i].Information = nil
		}
		input["messages"] = plain
	}
	for attempt := 0; ; attempt++ {
		var out MemoryExtraction
		stage := "记忆提取"
		err := collectStructured(ctx, w.Provider, profile, automaticMemoryPrompt, input, &out)
		if attempt > 0 && input["retry_fact_ids"] != nil && (err != nil || out.Operations == nil) && ctx.Err() == nil {
			for _, id := range plan.pending() {
				plan.byID[id].Attempts++
				plan.byID[id].Status = "retry_failed"
			}
			return plan.finish(job), stage, nil
		}
		if err != nil && !memoryFormatError(err) {
			return MemoryExtraction{}, stage, err
		}
		if err == nil {
			stage = "提取校验"
			if len(facts) > 0 && out.Operations != nil {
				plan.accept(out, job, messages, refs, settings.Memory, pending)
				left := plan.pending()
				if len(left) == 0 || attempt > 0 {
					return plan.finish(job), stage, nil
				}
				input["retry_fact_ids"] = left
				input["correction"] = "只补充 retry_fact_ids 中遗漏、冲突或字段无效的决定。逐条核对来源编号、目标与键，不重做已完成的决定。"
				continue
			}
			err = validateExtraction(out, messages)
			if err == nil {
				err = resolvePending(&out, job, settings.Memory, pending)
			}
			if err == nil {
				err = refs.resolve(&out, job, settings.Memory)
			}
		}
		if err == nil {
			return out, stage, nil
		}
		if attempt != 0 || ctx.Err() != nil {
			return MemoryExtraction{}, stage, err
		}
		input["correction"] = "上次输出未通过校验：" + err.Error() + "。请重新按字段规范返回完整对象。target_id 只能从 existing_memories 或本轮提供的 pending_statements 的 id 中选取。没有对应目标时新事实省略 target_id，不能确定的修改、遗忘或静默不执行。"
	}
}

func memoryFormatError(err error) bool {
	switch err.Error() {
	case "JSON 字段或格式无效", "请求内容必须是 JSON 对象", "只允许一个 JSON 对象", "记忆输出缺少 operations 数组":
		return true
	}
	return errors.Is(err, invalidRouteResponse)
}

// 由内存结构生成严格的字段集合。每层对象关闭额外字段，非必填项允许返回 null。
// 只用于下方列举的记忆协议，避免把普通聊天也约束成 JSON。
func memorySchema(t reflect.Type, key string, targets, sources, factIDs []string, pending []pendingStatement) map[string]any {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.Struct:
		props := map[string]any{}
		keys := []string{}
		for i := 0; i < t.NumField(); i++ {
			field := t.Field(i)
			name, opts, _ := strings.Cut(field.Tag.Get("json"), ",")
			if name == "" || name == "-" {
				continue
			}
			v := memorySchema(field.Type, name, targets, sources, factIDs, pending)
			if opts == "omitempty" || field.Type.Kind() == reflect.Pointer {
				v = map[string]any{"anyOf": []any{v, map[string]string{"type": "null"}}}
			}
			keys = append(keys, name)
			props[name] = v
		}
		return map[string]any{"type": "object", "additionalProperties": false, "properties": props, "required": keys}
	case reflect.Slice:
		return map[string]any{"type": "array", "items": memorySchema(t.Elem(), key, targets, sources, factIDs, pending)}
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Float64:
		return map[string]any{"type": "number"}
	}
	v := map[string]any{"type": "string"}
	switch key {
	case "dimensions":
		v["enum"] = semanticDimensions
	case "mode":
		v["enum"] = recallModes
	case "fact_ids", "fact_id":
		if len(factIDs) > 0 {
			v["enum"] = factIDs
		}
	case "disposition":
		v["enum"] = []string{"temporary", "duplicate", "ignore", "defer"}
	case "target_id":
		allowed := slices.Clone(targets)
		for _, p := range pending {
			allowed = append(allowed, p.ID)
		}
		v["enum"] = allowed
	case "related_ids":
		v["enum"] = targets
	case "source_message_ids":
		v["enum"] = sources
	case "action":
		v["enum"] = []string{"upsert", "forget", "mute"}
	case "kind":
		v["enum"] = []string{"fact", "preference", "event", "agreement", "episode"}
	case "scope":
		v["enum"] = []string{"personal", "relationship", "companion", "private", "session"}
	case "event_status":
		v["enum"] = []string{"open", "resolved", "cancelled"}
	case "answer":
		v["enum"] = []string{"pass", "fail", "na"}
	}
	return v
}

func responseSchema(output, input any) map[string]any {
	switch output.(type) {
	case *MemoryExtraction, *MemoryIntent, *SummaryResult, *examAnswerBatch, *semanticResult:
	default:
		return nil
	}
	values, _ := input.(map[string]any)
	known, _ := values["existing_memories"].([]Memory)
	messages, _ := values["messages"].([]EvidenceMessage)
	targets := []string{""}
	sources := []string{}
	for _, m := range known {
		targets = append(targets, m.ID)
	}
	for _, m := range messages {
		if m.Role == "user" {
			sources = append(sources, m.ID)
		}
	}
	// 待整理片段只能作为本次操作的目标，不能被经历当成持久记忆链接。
	pending, _ := values["pending_statements"].([]pendingStatement)
	var factIDs []string
	if facts, ok := values["facts"].([]factRef); ok {
		for _, f := range facts {
			factIDs = append(factIDs, f.ID)
		}
	}
	if retry, ok := values["retry_fact_ids"].([]string); ok {
		factIDs = retry
	}
	schema := memorySchema(reflect.TypeOf(output), "", targets, sources, factIDs, pending)
	if _, ok := output.(*MemoryIntent); ok {
		schema["properties"].(map[string]any)["action"] = map[string]any{"type": "string", "enum": []string{"none", "remember", "update", "mute", "forget", "skip"}}
	}
	return schema
}

// 路由选择后按实际供应商的协议发送。仅对已明确声明支持 json_schema 的操作启用严格模式。
func (p Profile) memoryResponseFormat(responses bool) map[string]any {
	if p.memorySchema == nil || p.resolvedOperation == nil || p.resolvedOperation.Parameters.Generation == nil ||
		p.resolvedOperation.Parameters.Generation.StructuredOutput != "json_schema" {
		return map[string]any{"type": "json_object"}
	}
	body := map[string]any{"name": "partner_memory", "strict": true, "schema": p.memorySchema}
	if responses {
		body["type"] = "json_schema"
		return body
	}
	return map[string]any{"type": "json_schema", "json_schema": body}
}
