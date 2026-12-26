package companion

import (
	"encoding/json"
	"sort"
)

// Preserve provider-issued signatures/reasoning blocks for the next tool turn.
// These opaque values never authorize a tool or replace the checked arguments.
// 保存供应商要求在下一轮工具交互中原样带回的字段，和面向用户展示的正文分开管理。
type nativeOpaque struct {
	protocol  string
	complete  json.RawMessage
	blocks    map[int]map[string]any
	parts     []any
	reasoning string
	extras    map[string]any
}

func newNativeOpaque(protocol string) *nativeOpaque {
	return &nativeOpaque{protocol: protocol, blocks: map[int]map[string]any{}, extras: map[string]any{}}
}

// 按协议收集整包或分块结果，在工具执行结束后重建供应商需要的原始结构。
func (o *nativeOpaque) capture(kind string, raw []byte, stream bool) {
	var v map[string]any
	if json.Unmarshal(raw, &v) != nil {
		return
	}
	if !stream {
		switch o.protocol {
		case "openai.chat_completions":
			if choices, ok := v["choices"].([]any); ok && len(choices) > 0 {
				if choice, ok := choices[0].(map[string]any); ok {
					o.complete = nativeJSON(choice["message"])
				}
			}
		case "openai.responses":
			o.complete = nativeJSON(v["output"])
		case "anthropic.messages":
			o.complete = nativeJSON(map[string]any{"role": "assistant", "content": v["content"]})
		case "gemini.generate_content":
			if candidates, ok := v["candidates"].([]any); ok && len(candidates) > 0 {
				if candidate, ok := candidates[0].(map[string]any); ok {
					o.complete = nativeJSON(candidate["content"])
				}
			}
		case "gemini.interactions":
			o.complete = nativeJSON(v["steps"])
		case "bedrock.converse":
			if output, ok := v["output"].(map[string]any); ok {
				o.complete = nativeJSON(output["message"])
			}
		case "ollama.chat":
			o.complete = nativeJSON(v["message"])
		}
		return
	}
	switch o.protocol {
	case "openai.chat_completions", "ollama.chat":
		var message map[string]any
		if o.protocol == "ollama.chat" {
			message, _ = v["message"].(map[string]any)
		} else if choices, ok := v["choices"].([]any); ok && len(choices) > 0 {
			if c, ok := choices[0].(map[string]any); ok {
				message, _ = c["delta"].(map[string]any)
			}
		}
		for _, field := range []string{"reasoning_content", "thinking"} {
			if delta, ok := message[field].(string); ok {
				old, _ := o.extras[field].(string)
				o.extras[field] = old + delta
			}
		}
	case "openai.responses":
		if response, ok := v["response"].(map[string]any); ok && response["output"] != nil {
			o.complete = nativeJSON(response["output"])
		}
	case "anthropic.messages":
		index, _ := v["index"].(float64)
		i := int(index)
		event, _ := v["type"].(string)
		if event == "content_block_start" {
			if block, ok := v["content_block"].(map[string]any); ok {
				o.blocks[i] = block
			}
		}
		if event == "content_block_delta" {
			delta, _ := v["delta"].(map[string]any)
			block := o.blocks[i]
			if block != nil {
				for _, name := range []string{"text", "thinking", "signature"} {
					if value, ok := delta[name].(string); ok {
						old, _ := block[name].(string)
						block[name] = old + value
					}
				}
			}
		}
	case "gemini.generate_content":
		if candidates, ok := v["candidates"].([]any); ok && len(candidates) > 0 {
			if candidate, ok := candidates[0].(map[string]any); ok {
				if content, ok := candidate["content"].(map[string]any); ok {
					if parts, ok := content["parts"].([]any); ok {
						o.parts = append(o.parts, parts...)
					}
				}
			}
		}
	case "gemini.interactions":
		index, _ := v["index"].(float64)
		event, _ := v["event_type"].(string)
		i := int(index)
		if event == "step.start" {
			if step, ok := v["step"].(map[string]any); ok {
				o.blocks[i] = step
			}
		}
		if event == "step.delta" {
			delta, _ := v["delta"].(map[string]any)
			if block := o.blocks[i]; block != nil {
				if delta["type"] == "text" {
					parts, _ := block["content"].([]any)
					parts = append(parts, map[string]any{"type": "text", "text": delta["text"]})
					block["content"] = parts
				}
			}
		}
	case "bedrock.converse":
		index, _ := v["contentBlockIndex"].(float64)
		i := int(index)
		if kind == "contentBlockStart" {
			if start, ok := v["start"].(map[string]any); ok {
				o.blocks[i] = start
			}
		}
		if kind == "contentBlockDelta" {
			delta, _ := v["delta"].(map[string]any)
			block := o.blocks[i]
			if block == nil {
				block = map[string]any{}
				o.blocks[i] = block
			}
			if text, ok := delta["text"].(string); ok {
				old, _ := block["text"].(string)
				block["text"] = old + text
			}
			if reasoning, ok := delta["reasoningContent"].(map[string]any); ok {
				value, _ := block["reasoningContent"].(map[string]any)
				if value == nil {
					value = map[string]any{"reasoningText": map[string]any{}}
					block["reasoningContent"] = value
				}
				text, _ := value["reasoningText"].(map[string]any)
				if text == nil {
					text = map[string]any{}
					value["reasoningText"] = text
				}
				for _, field := range []string{"text", "signature"} {
					if part, ok := reasoning[field].(string); ok {
						old, _ := text[field].(string)
						text[field] = old + part
					}
				}
			}
		}
	}
}
func (o *nativeOpaque) finish(response NativeResponse) json.RawMessage {
	if len(o.complete) > 0 && string(o.complete) != "null" {
		if o.protocol == "gemini.generate_content" {
			var content map[string]any
			if json.Unmarshal(o.complete, &content) == nil {
				if parts, ok := content["parts"].([]any); ok {
					n := 0
					for _, raw := range parts {
						if part, ok := raw.(map[string]any); ok {
							if call, ok := part["functionCall"].(map[string]any); ok && n < len(response.Calls) {
								call["id"] = response.Calls[n].ID
								n++
							}
						}
					}
					return nativeJSON(content)
				}
			}
		}
		return o.complete
	}
	switch o.protocol {
	case "openai.chat_completions", "ollama.chat":
		if len(o.extras) == 0 {
			return nil
		}
		o.extras["role"] = "assistant"
		o.extras["content"] = response.Text
		calls := []any{}
		for _, call := range response.Calls {
			var args any = string(call.Arguments)
			if o.protocol == "ollama.chat" {
				args = call.Arguments
			}
			calls = append(calls, map[string]any{"id": call.ID, "type": "function", "function": map[string]any{"name": call.Name, "arguments": args}})
		}
		o.extras["tool_calls"] = calls
		return nativeJSON(o.extras)
	case "gemini.generate_content":
		if len(o.parts) == 0 {
			return nil
		}
		n := 0
		for _, raw := range o.parts {
			if part, ok := raw.(map[string]any); ok {
				if call, ok := part["functionCall"].(map[string]any); ok && n < len(response.Calls) {
					call["id"] = response.Calls[n].ID
					n++
				}
			}
		}
		return nativeJSON(map[string]any{"role": "model", "parts": o.parts})
	case "anthropic.messages", "gemini.interactions", "bedrock.converse":
		keys := []int{}
		for i := range o.blocks {
			keys = append(keys, i)
		}
		sort.Ints(keys)
		callIndex := 0
		blocks := []any{}
		for _, i := range keys {
			block := o.blocks[i]
			if o.protocol == "anthropic.messages" && block["type"] == "tool_use" && callIndex < len(response.Calls) {
				call := response.Calls[callIndex]
				block["input"] = call.Arguments
				block["id"] = call.ID
				callIndex++
			}
			if o.protocol == "gemini.interactions" && block["type"] == "function_call" && callIndex < len(response.Calls) {
				call := response.Calls[callIndex]
				block["arguments"] = call.Arguments
				block["id"] = call.ID
				callIndex++
			}
			if o.protocol == "bedrock.converse" {
				if use, ok := block["toolUse"].(map[string]any); ok && callIndex < len(response.Calls) {
					use["input"] = response.Calls[callIndex].Arguments
					use["toolUseId"] = response.Calls[callIndex].ID
					callIndex++
				}
			}
			blocks = append(blocks, block)
		}
		if len(blocks) == 0 {
			return nil
		}
		if o.protocol == "gemini.interactions" {
			return nativeJSON(blocks)
		}
		return nativeJSON(map[string]any{"role": "assistant", "content": blocks})
	}
	return nil
}
