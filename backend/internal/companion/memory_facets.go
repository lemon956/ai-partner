package companion

import (
	"encoding/json"
	"slices"
	"strings"
)

// 整理索引词供不同检索视角使用，避免重复词项占用有限的候选空间。
func (h MemoryHints) indexTerms(text string) []string {
	var result []string
	for _, field := range []struct {
		name   string
		values []string
	}{
		{"entity", h.Entities}, {"condition", h.Conditions}, {"constraint", h.Constraints},
		{"related", []string{h.RelatedEvent}}, {"trigger", []string{h.Trigger}}, {"support", []string{h.Support}},
		{"avoid", []string{h.Avoid}}, {"helpful", []string{h.Helpful}}, {"initiative", []string{h.Initiative}},
	} {
		for _, v := range cleanCues(field.values, 3) {
			if strings.Contains(text, v) {
				result = append(result, field.name+":"+v)
			}
		}
	}
	return result
}

// 维度仅描述检索视角。模型可同时选择多个维度，仍只生成一份索引。
// 保留 other 供未预见的表达使用，避免按语言、类别或关键字猜测用户意图。
var semanticDimensions = []string{"preference", "episodic", "emotional", "relationship", "goal", "habit", "identity", "shared", "other"}

type semanticHint struct {
	Enhance       bool     `json:"enhance"`
	Dimensions    []string `json:"dimensions"`
	RetrievalText string   `json:"retrieval_text"`
}

// 附加索引无效时仍允许保存通过事实核验的正文。
func (h *semanticHint) UnmarshalJSON(data []byte) error {
	type plain semanticHint
	var v plain
	if json.Unmarshal(data, &v) == nil {
		*h = semanticHint(v)
	}
	return nil
}

func (h *semanticHint) index(content string) ([]string, string) {
	if h == nil || !h.Enhance {
		return nil, ""
	}
	text := strings.Join(strings.Fields(h.RetrievalText), " ")
	if strings.ContainsRune(text, 0) || !validLength(text, 2, 240) || strings.EqualFold(text, strings.TrimSpace(content)) {
		return nil, ""
	}
	var tags []string
	for _, v := range h.Dimensions {
		if !slices.Contains(semanticDimensions, v) {
			v = "other"
		}
		if !slices.Contains(tags, "semantic:"+v) {
			tags = append(tags, "semantic:"+v)
		}
	}
	if len(tags) == 0 {
		return nil, ""
	}
	// 只送给向量模型。前缀标签在私有索引中区分旧版场景向量，不参与本地词项匹配。
	return tags, text + "\n" + boundedText(content, 240)
}
