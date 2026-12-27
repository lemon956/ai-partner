package companion

import (
	"encoding/json"
	"strings"
	"unicode/utf8"
)

// category 是开放标签，与数据库中有限的记忆 kind 分开。标签本身不能触发写入、遗忘或扩大共享范围。
type turnInformation struct {
	Category string `json:"category"`
	Quote    string `json:"quote"`
}

type informationSpan struct {
	Category string `json:"category"`
	Start    int    `json:"start"`
	End      int    `json:"end"`
}

// 只为本轮原话建立定位。重复片段可以标注多种信息，找不到逐字引用时保留原消息走既有流程。
func informationSpans(content string, items []turnInformation) []informationSpan {
	var spans []informationSpan
	seen := make(map[informationSpan]bool)
	for _, item := range items {
		quote := strings.TrimSpace(item.Quote)
		if quote == "" {
			continue
		}
		start := strings.Index(content, quote)
		if start < 0 {
			continue
		}
		label := strings.TrimSpace(item.Category)
		if label == "" || utf8.RuneCountInString(label) > 24 || strings.ContainsAny(label, "\x00\n\r") {
			label = "其他"
		}
		span := informationSpan{label, start, start + len(quote)}
		if !seen[span] {
			spans = append(spans, span)
			seen[span] = true
		}
	}
	return spans
}

// 只在记忆整理时按当前可见原文恢复片段，摘要、对话和之后的意图判断不附带这些中间结果。
func turnInformationFor(content string, raw []byte) []turnInformation {
	var spans []informationSpan
	if len(raw) == 0 || json.Unmarshal(raw, &spans) != nil {
		return nil
	}
	var items []turnInformation
	for _, s := range spans {
		if s.Start < 0 || s.Start >= s.End || s.End > len(content) || !utf8.ValidString(content[s.Start:s.End]) {
			continue
		}
		items = append(items, turnInformation{Category: s.Category, Quote: content[s.Start:s.End]})
	}
	return items
}
