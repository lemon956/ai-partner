package companion

import "encoding/json"

// Each protocol normalizes its own usage envelope. Missing counts stay unknown.
// 将不同文本协议返回的用量字段归一到同一计量器，流式响应也可能只在结束帧给出统计值。
func observeGenerationUsage(m *usageMeter, protocol string, raw []byte) {
	var frame map[string]json.RawMessage
	if json.Unmarshal(raw, &frame) != nil {
		return
	}
	switch protocol {
	case "gemini.interactions":
		data := frame["usage"]
		if nested := frame["interaction"]; len(nested) > 0 {
			var item map[string]json.RawMessage
			_ = json.Unmarshal(nested, &item)
			if item["usage"] != nil {
				data = item["usage"]
			}
		}
		var u struct {
			Input  *int64 `json:"total_input_tokens"`
			Output *int64 `json:"total_output_tokens"`
			Cached *int64 `json:"total_cached_tokens"`
		}
		if json.Unmarshal(data, &u) == nil {
			normalized, _ := json.Marshal(map[string]any{"usage": map[string]any{"input_tokens": u.Input, "output_tokens": u.Output, "input_tokens_details": map[string]any{"cached_tokens": u.Cached}}})
			m.observe(normalized)
		}
	case "bedrock.converse":
		var usage struct {
			Input  *int64 `json:"inputTokens"`
			Output *int64 `json:"outputTokens"`
			Total  *int64 `json:"totalTokens"`
			Cached *int64 `json:"cacheReadInputTokens"`
		}
		if json.Unmarshal(frame["usage"], &usage) != nil {
			return
		}
		normalized, _ := json.Marshal(map[string]any{"usage": map[string]any{"input_tokens": usage.Input, "output_tokens": usage.Output, "total_tokens": usage.Total, "input_tokens_details": map[string]any{"cached_tokens": usage.Cached}}})
		m.observe(normalized)
	case "openai.responses":
		if nested := frame["response"]; len(nested) > 0 {
			m.observe(nested)
		}
	case "anthropic.messages":
		if nested := frame["message"]; len(nested) > 0 {
			m.observe(nested)
		}
		var usage struct {
			Input    *int64 `json:"input_tokens"`
			Output   *int64 `json:"output_tokens"`
			Read     *int64 `json:"cache_read_input_tokens"`
			Creation *int64 `json:"cache_creation_input_tokens"`
		}
		data := frame["usage"]
		if len(frame["message"]) > 0 {
			var message map[string]json.RawMessage
			_ = json.Unmarshal(frame["message"], &message)
			data = message["usage"]
		}
		if json.Unmarshal(data, &usage) != nil || usage.Input == nil {
			return
		}
		total := *usage.Input
		if usage.Read != nil {
			total += *usage.Read
		}
		if usage.Creation != nil {
			total += *usage.Creation
		}
		normalized, _ := json.Marshal(map[string]any{"usage": map[string]any{"input_tokens": total, "output_tokens": usage.Output, "input_tokens_details": map[string]any{"cached_tokens": usage.Read}}})
		m.observe(normalized)
	case "gemini.generate_content":
		var usage struct {
			Input  *int64 `json:"promptTokenCount"`
			Output *int64 `json:"candidatesTokenCount"`
			Total  *int64 `json:"totalTokenCount"`
			Cached *int64 `json:"cachedContentTokenCount"`
		}
		if json.Unmarshal(frame["usageMetadata"], &usage) != nil {
			return
		}
		normalized, _ := json.Marshal(map[string]any{"usage": map[string]any{"input_tokens": usage.Input, "output_tokens": usage.Output, "total_tokens": usage.Total, "input_tokens_details": map[string]any{"cached_tokens": usage.Cached}}})
		m.observe(normalized)
	case "ollama.chat":
		var usage struct {
			Input  *int64 `json:"prompt_eval_count"`
			Output *int64 `json:"eval_count"`
		}
		if json.Unmarshal(raw, &usage) != nil {
			return
		}
		normalized, _ := json.Marshal(map[string]any{"usage": map[string]any{"input_tokens": usage.Input, "output_tokens": usage.Output}})
		m.observe(normalized)
	}
}
