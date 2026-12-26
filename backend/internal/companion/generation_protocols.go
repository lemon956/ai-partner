package companion

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

func generationProtocolDefinitions() []ProtocolDefinition {
	modes := []string{"request_response", "server_stream"}
	caps := []string{"chat", "vision"}
	return []ProtocolDefinition{
		{ID: "openai.responses", Name: "文字对话与图片理解 · Responses", Version: 1, Capabilities: caps, Invocations: modes, Transport: "http", Framing: "json / typed sse", ModelField: "model_id", Paths: map[string]string{"chat": "/responses"}},
		{ID: "anthropic.messages", Name: "文字对话与图片理解 · Messages", Version: 1, Capabilities: caps, Invocations: modes, Transport: "http", Framing: "json / content block sse", ModelField: "model_id", Paths: map[string]string{"chat": "/v1/messages"}},
		{ID: "gemini.generate_content", Name: "文字对话与图片理解 · generateContent", Version: 1, Capabilities: caps, Invocations: modes, Transport: "http", Framing: "json / sse", ModelField: "model_id", Paths: map[string]string{"chat": "/v1beta/models"}},
		{ID: "ollama.chat", Name: "文字对话与图片理解 · Ollama", Version: 1, Capabilities: caps, Invocations: modes, Transport: "http", Framing: "json / ndjson", ModelField: "model_id", Paths: map[string]string{"chat": "/api/chat"}},
	}
}

// 组装不同文本生成协议的请求，完整响应和流式响应共用增量回调接口。
func runGenerationProtocol(ctx context.Context, p *CompatibleProvider, profile Profile, messages []ModelMessage, emit func(ProviderDelta) error) (resultErr error) {
	meter := p.meter(ctx, profile)
	defer func() { meter.err = resultErr; meter.finish() }()
	stream := profile.resolvedOperation.Invocation == "server_stream"
	protocol := profile.driverID()
	if profile.missingModelIdentifier() || profile.BaseURL == "" {
		return ProviderError("请配置模型标识与服务地址")
	}
	payload := map[string]any{"model": profile.Model, "stream": stream}
	path := profile.apiPath("chat")
	switch protocol {
	case "openai.chat_completions", "volc.video_understanding":
		payload["messages"] = messages
		payload["max_tokens"] = profile.MaxOutputTokens
		payload["temperature"] = profile.Temperature
		if profile.Thinking != "" {
			payload["thinking"] = map[string]string{"type": profile.Thinking}
		}
	case "openai.responses":
		inputs := []any{}
		for _, m := range messages {
			content := []any{map[string]string{"type": "input_text", "text": m.Content}}
			if m.Role == "assistant" {
				content = []any{map[string]string{"type": "output_text", "text": m.Content}}
			}
			for _, im := range m.Images {
				content = append(content, map[string]string{"type": "input_image", "image_url": "data:" + im.ContentType + ";base64," + im.Data})
			}
			inputs = append(inputs, map[string]any{"role": m.Role, "content": content})
		}
		payload["input"] = inputs
		payload["max_output_tokens"] = profile.MaxOutputTokens
		payload["temperature"] = profile.Temperature
	case "anthropic.messages":
		values := []any{}
		system := []string{}
		for _, m := range messages {
			if m.Role == "system" || m.Role == "developer" {
				system = append(system, m.Content)
				continue
			}
			blocks := []any{}
			if m.Content != "" {
				blocks = append(blocks, map[string]string{"type": "text", "text": m.Content})
			}
			for _, im := range m.Images {
				blocks = append(blocks, map[string]any{"type": "image", "source": map[string]string{"type": "base64", "media_type": im.ContentType, "data": im.Data}})
			}
			values = append(values, map[string]any{"role": m.Role, "content": blocks})
		}
		payload["messages"] = values
		payload["system"] = strings.Join(system, "\n")
		payload["max_tokens"] = profile.MaxOutputTokens
		payload["temperature"] = profile.Temperature
	case "gemini.generate_content":
		delete(payload, "model")
		delete(payload, "stream")
		contents := []any{}
		system := []any{}
		for _, m := range messages {
			parts := []any{map[string]string{"text": m.Content}}
			for _, im := range m.Images {
				parts = append(parts, map[string]any{"inlineData": map[string]string{"mimeType": im.ContentType, "data": im.Data}})
			}
			if m.Role == "system" || m.Role == "developer" {
				system = append(system, parts...)
				continue
			}
			role := m.Role
			if role == "assistant" {
				role = "model"
			}
			contents = append(contents, map[string]any{"role": role, "parts": parts})
		}
		payload["contents"] = contents
		payload["generationConfig"] = map[string]any{"maxOutputTokens": profile.MaxOutputTokens, "temperature": profile.Temperature}
		if len(system) > 0 {
			payload["systemInstruction"] = map[string]any{"parts": system}
		}
		path = strings.TrimRight(path, "/") + "/" + url.PathEscape(profile.Model)
		if stream {
			path += ":streamGenerateContent?alt=sse"
		} else {
			path += ":generateContent"
		}
	case "ollama.chat":
		values := []any{}
		for _, m := range messages {
			item := map[string]any{"role": m.Role, "content": m.Content}
			if len(m.Images) > 0 {
				images := []string{}
				for _, im := range m.Images {
					images = append(images, im.Data)
				}
				item["images"] = images
			}
			values = append(values, item)
		}
		payload["messages"] = values
		payload["options"] = map[string]any{"temperature": profile.Temperature, "num_predict": profile.MaxOutputTokens}
	default:
		return ProviderError("未注册的文字生成协议")
	}
	if profile.structuredOutput {
		switch protocol {
		case "openai.chat_completions", "volc.video_understanding":
			payload["response_format"] = map[string]string{"type": "json_object"}
		case "openai.responses":
			payload["text"] = map[string]any{"format": map[string]string{"type": "json_object"}}
		case "gemini.generate_content":
			payload["generationConfig"].(map[string]any)["responseMimeType"] = "application/json"
		case "ollama.chat":
			payload["format"] = "json"
		}
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return ProviderError("生成请求参数无效")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, profile.requestURL(path), bytes.NewReader(raw))
	if err != nil {
		return ProviderError("生成接口地址无效")
	}
	request.Header.Set("Content-Type", "application/json")
	if stream {
		request.Header.Set("Accept", "text/event-stream")
	}
	p.authorize(request, profile)
	if protocol == "anthropic.messages" {
		if request.Header.Get("anthropic-version") == "" {
			request.Header.Set("anthropic-version", "2023-06-01")
		}
		if profile.auth == nil {
			request.Header.Del("Authorization")
			request.Header.Set("x-api-key", p.modelSecret(profile))
		}
	}
	if protocol == "gemini.generate_content" && profile.auth == nil {
		request.Header.Del("Authorization")
		request.Header.Set("x-goog-api-key", p.modelSecret(profile))
	}
	response, err := p.do(request)
	if err != nil {
		return requestFailure(ctx, err, "生成接口连接失败或超时")
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return modelResponseError(response)
	}
	hasText := false
	consume := func(data []byte) (bool, error) {
		meter.observe(data)
		observeGenerationUsage(meter, protocol, data)
		if stream {
			var err error
			data, err = transformJSON(data, profile.definition().Wire.Response, nil)
			if err != nil {
				return false, err
			}
		}
		text, done, err := decodeGenerationEvent(protocol, data, stream)
		if err != nil {
			return false, err
		}
		if text != "" {
			hasText = hasText || strings.TrimSpace(text) != ""
			if err = emit(ProviderDelta{Text: text}); err != nil {
				return false, err
			}
		}
		return done, nil
	}
	if !stream {
		body, e := io.ReadAll(io.LimitReader(response.Body, (8<<20)+1))
		if e != nil || len(body) > 8<<20 {
			return ProviderError("生成响应中断或过大")
		}
		done, e := consume(body)
		if e == nil && !done {
			return ProviderError("生成响应没有正常结束")
		}
		if e == nil && !hasText {
			return ProviderError("所选生成操作未返回文字，请核对模型能力与协议")
		}
		return e
	}
	contentType := strings.ToLower(response.Header.Get("Content-Type"))
	ndjson := protocol == "ollama.chat"
	if !ndjson && !strings.Contains(contentType, "text/event-stream") {
		return ProviderError("所选流式模式没有返回 SSE 事件")
	}
	if ndjson && !strings.Contains(contentType, "ndjson") && !strings.Contains(contentType, "json") {
		return ProviderError("Ollama 未返回 JSON 事件流")
	}
	scanner := bufio.NewScanner(response.Body)
	scanner.Buffer(make([]byte, 4096), 8<<20)
	var frame []string
	frameBytes := 0
	done := false
	dispatch := func() error {
		if len(frame) == 0 {
			return nil
		}
		data := strings.Join(frame, "\n")
		frame = nil
		frameBytes = 0
		if data == "[DONE]" {
			return ProviderError("此协议需要专用的结束事件，不能使用通用 DONE 标记")
		}
		terminal, e := consume([]byte(data))
		done = done || terminal
		return e
	}
	for scanner.Scan() {
		line := scanner.Text()
		if ndjson {
			if strings.TrimSpace(line) == "" {
				continue
			}
			terminal, e := consume([]byte(line))
			if e != nil {
				return e
			}
			done = done || terminal
		} else if line == "" {
			if e := dispatch(); e != nil {
				return e
			}
		} else if strings.HasPrefix(line, "data:") {
			part := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			frameBytes += len(part)
			if frameBytes > 8<<20 {
				return ProviderError("生成事件过大")
			}
			frame = append(frame, part)
		}
		if done {
			break
		}
	}
	if !done {
		if e := dispatch(); e != nil {
			return e
		}
	}
	if scanner.Err() != nil || !done {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return ProviderError("生成事件流未正常结束")
	}
	if !hasText {
		return ProviderError("生成事件流没有文字输出，请核对模型能力与协议")
	}
	return nil
}

// 处理各平台响应结构的差异，提取模型文字及结束信号，避免将协议控制信息送进聊天正文。
func decodeGenerationEvent(protocol string, data []byte, stream bool) (string, bool, error) {
	var value map[string]json.RawMessage
	if json.Unmarshal(data, &value) != nil {
		return "", false, ProviderError("生成协议返回无效 JSON")
	}
	if e := value["error"]; len(e) > 0 && string(e) != "null" {
		return "", false, ProviderError("生成服务返回错误事件")
	}
	switch protocol {
	case "openai.chat_completions", "volc.video_understanding":
		var v struct {
			Choices []struct {
				Message      struct{ Content string }
				Delta        struct{ Content string }
				FinishReason *string `json:"finish_reason"`
			}
		}
		if json.Unmarshal(data, &v) != nil || len(v.Choices) == 0 {
			return "", false, ProviderError("Chat Completions 响应缺少结果")
		}
		if stream {
			return v.Choices[0].Delta.Content, v.Choices[0].FinishReason != nil, nil
		}
		return v.Choices[0].Message.Content, true, nil
	case "openai.responses":
		var v struct {
			Type   string
			Delta  string
			Output []struct {
				Content []struct {
					Type    string
					Text    string
					Refusal string
				}
			}
			Status string
		}
		if json.Unmarshal(data, &v) != nil {
			return "", false, ProviderError("Responses 事件无效")
		}
		if stream {
			switch v.Type {
			case "response.output_text.delta", "response.refusal.delta":
				return v.Delta, false, nil
			case "response.completed":
				return "", true, nil
			case "response.failed", "response.incomplete", "error":
				return "", false, ProviderError("Responses 未正常完成")
			}
			return "", false, nil
		}
		if v.Status != "completed" {
			return "", false, ProviderError("Responses 未完成；后台任务需使用异步适配器")
		}
		var text strings.Builder
		for _, o := range v.Output {
			for _, c := range o.Content {
				if c.Type == "output_text" {
					text.WriteString(c.Text)
				}
				if c.Type == "refusal" {
					text.WriteString(c.Refusal)
				}
			}
		}
		return text.String(), true, nil
	case "anthropic.messages":
		var v struct {
			Type  string
			Delta struct {
				Type string
				Text string
			}
			ContentBlock struct {
				Type string
				Text string
			} `json:"content_block"`
			Content []struct {
				Type string
				Text string
			}
		}
		if json.Unmarshal(data, &v) != nil {
			return "", false, ProviderError("Messages 事件无效")
		}
		if v.Type == "error" {
			return "", false, ProviderError("Messages 返回错误事件")
		}
		if stream {
			if v.Type == "message_stop" {
				return "", true, nil
			}
			if v.Type == "content_block_delta" && v.Delta.Type == "text_delta" {
				return v.Delta.Text, false, nil
			}
			if v.Type == "content_block_start" && v.ContentBlock.Type == "text" {
				return v.ContentBlock.Text, false, nil
			}
			return "", false, nil
		}
		var text strings.Builder
		if len(v.Content) == 0 {
			return "", false, ProviderError("Messages 响应缺少文本内容")
		}
		for _, c := range v.Content {
			if c.Type == "text" {
				text.WriteString(c.Text)
			}
		}
		return text.String(), true, nil
	case "gemini.generate_content":
		var v struct {
			Candidates []struct {
				Content struct {
					Parts []struct {
						Text    string
						Thought bool
					}
				}
				FinishReason string
			}
		}
		if json.Unmarshal(data, &v) != nil || len(v.Candidates) == 0 {
			return "", false, ProviderError("Gemini 响应缺少候选结果")
		}
		var text strings.Builder
		for _, part := range v.Candidates[0].Content.Parts {
			if !part.Thought {
				text.WriteString(part.Text)
			}
		}
		reason := v.Candidates[0].FinishReason
		if reason != "" && reason != "STOP" {
			return "", false, ProviderError(fmt.Sprintf("Gemini 生成未正常完成（%s）", safeFinishReason(reason)))
		}
		return text.String(), !stream || reason == "STOP", nil
	case "ollama.chat":
		var v struct {
			Message struct{ Content string }
			Done    bool
		}
		if json.Unmarshal(data, &v) != nil {
			return "", false, ProviderError("Ollama 事件无效")
		}
		return v.Message.Content, v.Done, nil
	}
	return "", false, ProviderError("未知生成事件协议")
}
func safeFinishReason(v string) string {
	for _, known := range []string{"MAX_TOKENS", "SAFETY", "RECITATION", "BLOCKLIST", "PROHIBITED_CONTENT", "OTHER"} {
		if v == known {
			return v
		}
	}
	return "UNKNOWN"
}
