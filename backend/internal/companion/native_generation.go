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
	"regexp"
	"strings"
	"unicode/utf8"
)

type NativeTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Schema      map[string]any `json:"schema"`
}
type NativeToolCall struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}
type NativeToolResult struct {
	ID      string          `json:"id"`
	Name    string          `json:"name"`
	Content json.RawMessage `json:"content"`
	Error   bool            `json:"error,omitempty"`
}

// NativeMessage 除普通内容外还要关联工具请求和结果，后续轮次依靠调用标识正确配对。
type NativeMessage struct {
	Role             string             `json:"role"`
	Text             string             `json:"text,omitempty"`
	Images           []ImageInput       `json:"images,omitempty"`
	Calls            []NativeToolCall   `json:"calls,omitempty"`
	Results          []NativeToolResult `json:"results,omitempty"`
	ProviderProtocol string             `json:"provider_protocol,omitempty"`
	ProviderData     json.RawMessage    `json:"provider_data,omitempty"`
}
type NativeRequest struct {
	Messages   []NativeMessage
	Tools      []NativeTool
	Choice     string
	Schema     map[string]any
	PreviousID string
}
type NativeResponse struct {
	routedID     string
	ID           string           `json:"id,omitempty"`
	Text         string           `json:"text,omitempty"`
	Calls        []NativeToolCall `json:"calls,omitempty"`
	StopReason   string           `json:"stop_reason,omitempty"`
	Protocol     string           `json:"protocol,omitempty"`
	ProviderData json.RawMessage  `json:"provider_data,omitempty"`
}

func (r NativeResponse) AssistantMessage() NativeMessage {
	return NativeMessage{Role: "assistant", Text: r.Text, Calls: r.Calls, ProviderProtocol: r.Protocol, ProviderData: r.ProviderData}
}

type NativeEvent struct {
	Type      string          `json:"type"`
	Index     string          `json:"index,omitempty"`
	ID        string          `json:"id,omitempty"`
	Name      string          `json:"name,omitempty"`
	Delta     string          `json:"delta,omitempty"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
}
type NativeChatProvider interface {
	GenerateNative(context.Context, Profile, NativeRequest, func(NativeEvent) error) (NativeResponse, error)
}

var nativeToolName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]{0,63}$`)

// GenerateNative 通过当前模型支持的原生协议发起请求，把实时事件和最终汇总结果分别交给调用者。
func (p *CompatibleProvider) GenerateNative(ctx context.Context, v Profile, input NativeRequest, emit func(NativeEvent) error) (NativeResponse, error) {
	if v.route != nil {
		in := routeInput{native: true, single: input.PreviousID != "", tokens: estimatedTokens(string(mustJSON(input.Tools)))}
		for _, msg := range input.Messages {
			if msg.Role == "user" {
				in.text = routeUserText(msg.Text)
			}
			in.tokens += estimatedTokens(msg.Text) + 4096*len(msg.Images)
			if len(msg.Results) > 0 {
				in.single = true
				in.tokens += estimatedTokens(string(mustJSON(msg.Results)))
			}
		}
		return routeCall(ctx, p, v, in, func(ctx context.Context, child Profile, a *routeAttempt) (NativeResponse, error) {
			var deliver func(NativeEvent) error
			if emit != nil {
				deliver = func(event NativeEvent) error { a.commit(); return emit(event) }
			}
			out, err := p.GenerateNative(ctx, child, input, deliver)
			out.routedID = child.ID
			return out, err
		})
	}
	v, a, err := p.operation(v, "chat")
	if err != nil {
		return NativeResponse{}, err
	}
	if a.Native == nil {
		return NativeResponse{}, unsupportedProtocol("原生工具调用")
	}
	if len(input.Tools) > 64 || len(input.Messages) == 0 || len(input.Messages) > 256 || !containsString([]string{"", "auto", "none", "required"}, input.Choice) {
		return NativeResponse{}, ProviderError("原生生成的消息、工具数量或工具选择方式无效")
	}
	seen := map[string]bool{}
	for _, tool := range input.Tools {
		if !nativeToolName.MatchString(tool.Name) || seen[tool.Name] || len(tool.Description) > 6000 || tool.Schema == nil {
			return NativeResponse{}, ProviderError("原生工具名称或输入 Schema 无效")
		}
		seen[tool.Name] = true
	}
	ctx, cancel := operationContext(ctx, v)
	defer cancel()
	if emit == nil {
		emit = func(NativeEvent) error { return nil }
	}
	inputUnits := map[string]float64{}
	for _, msg := range input.Messages {
		inputUnits["input_characters"] += float64(utf8.RuneCountInString(msg.Text))
		measurePictures(inputUnits, msg.Images, true)
	}
	ctx, capture := captureMedia(ctx, v, inputUnits)
	result, err := a.Native(ctx, p, v, input, emit)
	capture.complete(map[string]float64{"output_characters": float64(utf8.RuneCountInString(result.Text))}, err)
	return result, err
}

type nativePending struct {
	ID, Name, Arguments string
	ended               bool
	placeholder         bool
}

// 同一工具的参数可能分散在多个事件中，按工具索引分别累积，完成后才能校验整份参数。
type nativeCollector struct {
	response NativeResponse
	pending  map[string]*nativePending
	order    []string
	allowed  map[string]bool
	emit     func(NativeEvent) error
	done     bool
	required bool
	opaque   *nativeOpaque
}

func newNativeCollector(input NativeRequest, emit func(NativeEvent) error) *nativeCollector {
	if emit == nil {
		emit = func(NativeEvent) error { return nil }
	}
	c := &nativeCollector{pending: map[string]*nativePending{}, allowed: map[string]bool{}, emit: emit}
	c.required = input.Choice == "required"
	if input.Choice != "none" {
		for _, t := range input.Tools {
			c.allowed[t.Name] = true
		}
	}
	return c
}
func (c *nativeCollector) event(e NativeEvent) error {
	if c.done {
		return ProviderError("原生生成结束后仍返回正文或工具事件")
	}
	if e.Type == "text" {
		if len(c.response.Text)+len(e.Delta) > 2<<20 {
			return ProviderError("原生生成正文超过预算")
		}
		c.response.Text += e.Delta
		return c.emit(e)
	}
	if e.Type == "done" {
		c.done = true
		return c.emit(e)
	}
	if !containsString([]string{"tool.start", "tool.delta", "tool.end"}, e.Type) {
		return ProviderError("未知原生工具事件")
	}
	key := e.Index
	if key == "" {
		key = e.ID
	}
	if key == "" {
		return ProviderError("原生工具调用缺少索引")
	}
	call := c.pending[key]
	if call == nil {
		if len(c.pending) >= 32 {
			return ProviderError("原生工具调用数量超过预算")
		}
		call = &nativePending{}
		c.pending[key] = call
		c.order = append(c.order, key)
	}
	if e.ID != "" {
		if call.ID != "" && call.ID != e.ID {
			return ProviderError("原生工具调用标识发生冲突")
		}
		call.ID = e.ID
	}
	if e.Name != "" {
		if call.Name != "" && call.Name != e.Name {
			return ProviderError("原生工具名称发生冲突")
		}
		call.Name = e.Name
	}
	if call.ended && e.Type != "tool.end" {
		return ProviderError("工具参数结束后继续返回增量")
	}
	if len(e.Arguments) > 0 {
		call.Arguments = string(e.Arguments)
		call.placeholder = e.Type == "tool.start" && call.Arguments == "{}"
	} else {
		if e.Type == "tool.delta" && call.placeholder {
			call.Arguments = ""
			call.placeholder = false
		}
		call.Arguments += e.Delta
	}
	if len(call.Arguments) > 64<<10 {
		return ProviderError("原生工具参数超过 64 KiB")
	}
	if e.Type == "tool.end" {
		call.ended = true
	}
	return c.emit(e)
}

// 收尾时核对未完成的调用与结束原因，避免把截断的工具参数交给执行器。
func (c *nativeCollector) finish() (NativeResponse, error) {
	if c.required && len(c.order) == 0 {
		return NativeResponse{}, ProviderError("模型未返回要求的原生工具调用")
	}
	if !c.done {
		return NativeResponse{}, ProviderError("原生生成缺少协议结束事件")
	}
	ids := map[string]bool{}
	for _, key := range c.order {
		call := c.pending[key]
		if call.ID == "" {
			if c.response.Protocol != "" && !containsString([]string{"gemini.generate_content", "ollama.chat"}, c.response.Protocol) {
				return NativeResponse{}, ProviderError("原生工具协议缺少调用 ID，未执行该调用")
			}
			call.ID = "call_" + identifier()
		}
		if ids[call.ID] || !c.allowed[call.Name] {
			return NativeResponse{}, ProviderError("上游返回重复或未声明的工具调用")
		}
		ids[call.ID] = true
		var args map[string]any
		if json.Unmarshal([]byte(call.Arguments), &args) != nil || args == nil {
			return NativeResponse{}, ProviderError("原生工具参数未完整形成 JSON 对象")
		}
		c.response.Calls = append(c.response.Calls, NativeToolCall{ID: call.ID, Name: call.Name, Arguments: json.RawMessage(call.Arguments)})
	}
	if c.response.Text == "" && len(c.response.Calls) == 0 {
		return NativeResponse{}, ProviderError("原生生成没有返回文字或工具调用")
	}
	if c.opaque != nil {
		c.response.ProviderData = c.opaque.finish(c.response)
	}
	return c.response, nil
}

func nativeJSON(v any) json.RawMessage { raw, _ := json.Marshal(v); return raw }
func nativeTextParts(m NativeMessage, protocol string) []any {
	parts := []any{}
	if m.Text != "" {
		switch protocol {
		case "gemini.generate_content":
			parts = append(parts, map[string]any{"text": m.Text})
		default:
			parts = append(parts, map[string]any{"type": "text", "text": m.Text})
		}
	}
	for _, image := range m.Images {
		switch protocol {
		case "anthropic.messages":
			parts = append(parts, map[string]any{"type": "image", "source": map[string]any{"type": "base64", "media_type": image.ContentType, "data": image.Data}})
		case "gemini.generate_content":
			parts = append(parts, map[string]any{"inlineData": map[string]any{"mimeType": image.ContentType, "data": image.Data}})
		case "gemini.interactions":
			parts = append(parts, map[string]any{"type": "image", "mime_type": image.ContentType, "data": image.Data})
		default:
			parts = append(parts, map[string]any{"type": "image_url", "image_url": map[string]string{"url": "data:" + image.ContentType + ";base64," + image.Data}})
		}
	}
	return parts
}

// 将统一消息序列转换为各供应商接受的角色、内容块和工具调用格式。
func nativePayload(v Profile, input NativeRequest) (map[string]any, string, error) {
	protocol := v.driverID()
	stream := v.resolvedOperation.Invocation == "server_stream"
	body := map[string]any{"model": v.Model, "stream": stream}
	path := v.apiPath("chat")
	choice := input.Choice
	if choice == "" {
		choice = "auto"
	}
	systems := []string{}
	messages := []any{}
	tools := []any{}
	for _, tool := range input.Tools {
		switch protocol {
		case "openai.responses", "gemini.interactions":
			tools = append(tools, map[string]any{"type": "function", "name": tool.Name, "description": tool.Description, "parameters": tool.Schema})
		case "anthropic.messages":
			tools = append(tools, map[string]any{"name": tool.Name, "description": tool.Description, "input_schema": tool.Schema})
		case "gemini.generate_content":
			tools = append(tools, map[string]any{"name": tool.Name, "description": tool.Description, "parameters": tool.Schema})
		case "bedrock.converse":
			tools = append(tools, map[string]any{"toolSpec": map[string]any{"name": tool.Name, "description": tool.Description, "inputSchema": map[string]any{"json": tool.Schema}}})
		default:
			tools = append(tools, map[string]any{"type": "function", "function": map[string]any{"name": tool.Name, "description": tool.Description, "parameters": tool.Schema}})
		}
	}
	for _, m := range input.Messages {
		if len(m.ProviderData) > 0 {
			if m.Role != "assistant" || m.ProviderProtocol != protocol {
				return nil, "", ProviderError("原生上下文元数据只能回送给其原协议的 assistant 消息")
			}
			var original any
			if json.Unmarshal(m.ProviderData, &original) != nil {
				return nil, "", ProviderError("原生上下文元数据无效")
			}
			if items, ok := original.([]any); ok {
				messages = append(messages, items...)
			} else if item, ok := original.(map[string]any); ok {
				role := "assistant"
				if protocol == "gemini.generate_content" {
					role = "model"
				}
				item["role"] = role
				messages = append(messages, item)
			} else {
				return nil, "", ProviderError("原生上下文格式无效")
			}
			continue
		}
		if m.Role == "system" || m.Role == "developer" {
			systems = append(systems, m.Text)
			if protocol != "openai.chat_completions" && protocol != "openai.responses" && protocol != "ollama.chat" {
				continue
			}
		}
		switch protocol {
		// 不同协议对工具结果所在角色及关联字段的规定不同，转换时保留原调用标识。
		case "openai.chat_completions", "ollama.chat":
			if len(m.Results) > 0 {
				for _, r := range m.Results {
					item := map[string]any{"role": "tool", "content": string(r.Content)}
					if protocol == "ollama.chat" {
						item["tool_name"] = r.Name
					} else {
						item["tool_call_id"] = r.ID
					}
					messages = append(messages, item)
				}
				continue
			}
			item := map[string]any{"role": m.Role, "content": m.Text}
			if len(m.Images) > 0 {
				if protocol == "ollama.chat" {
					images := []string{}
					for _, im := range m.Images {
						images = append(images, im.Data)
					}
					item["images"] = images
				} else {
					item["content"] = nativeTextParts(m, protocol)
				}
			}
			if len(m.Calls) > 0 {
				calls := []any{}
				for _, call := range m.Calls {
					var args any = string(call.Arguments)
					if protocol == "ollama.chat" {
						args = json.RawMessage(call.Arguments)
					}
					calls = append(calls, map[string]any{"id": call.ID, "type": "function", "function": map[string]any{"name": call.Name, "arguments": args}})
				}
				item["tool_calls"] = calls
			}
			messages = append(messages, item)
		case "openai.responses":
			if m.Text != "" || len(m.Images) > 0 {
				content := []any{}
				kind := "input_text"
				if m.Role == "assistant" {
					kind = "output_text"
				}
				if m.Text != "" {
					content = append(content, map[string]any{"type": kind, "text": m.Text})
				}
				for _, im := range m.Images {
					content = append(content, map[string]any{"type": "input_image", "image_url": "data:" + im.ContentType + ";base64," + im.Data})
				}
				messages = append(messages, map[string]any{"role": m.Role, "content": content})
			}
			for _, call := range m.Calls {
				messages = append(messages, map[string]any{"type": "function_call", "call_id": call.ID, "name": call.Name, "arguments": string(call.Arguments)})
			}
			for _, r := range m.Results {
				messages = append(messages, map[string]any{"type": "function_call_output", "call_id": r.ID, "output": string(r.Content)})
			}
		case "anthropic.messages":
			content := nativeTextParts(m, protocol)
			for _, call := range m.Calls {
				content = append(content, map[string]any{"type": "tool_use", "id": call.ID, "name": call.Name, "input": json.RawMessage(call.Arguments)})
			}
			for _, r := range m.Results {
				content = append(content, map[string]any{"type": "tool_result", "tool_use_id": r.ID, "content": string(r.Content), "is_error": r.Error})
			}
			role := m.Role
			if role == "tool" {
				role = "user"
			}
			messages = append(messages, map[string]any{"role": role, "content": content})
		case "gemini.generate_content":
			parts := nativeTextParts(m, protocol)
			for _, call := range m.Calls {
				parts = append(parts, map[string]any{"functionCall": map[string]any{"id": call.ID, "name": call.Name, "args": json.RawMessage(call.Arguments)}})
			}
			for _, r := range m.Results {
				parts = append(parts, map[string]any{"functionResponse": map[string]any{"id": r.ID, "name": r.Name, "response": map[string]any{"result": json.RawMessage(r.Content), "is_error": r.Error}}})
			}
			role := m.Role
			if role == "assistant" {
				role = "model"
			}
			if role == "tool" {
				role = "user"
			}
			messages = append(messages, map[string]any{"role": role, "parts": parts})
		case "gemini.interactions":
			if m.Text != "" || len(m.Images) > 0 {
				kind := "user_input"
				if m.Role == "assistant" {
					kind = "model_output"
				}
				messages = append(messages, map[string]any{"type": kind, "content": nativeTextParts(m, protocol)})
			}
			for _, call := range m.Calls {
				messages = append(messages, map[string]any{"type": "function_call", "id": call.ID, "name": call.Name, "arguments": json.RawMessage(call.Arguments)})
			}
			for _, r := range m.Results {
				messages = append(messages, map[string]any{"type": "function_result", "call_id": r.ID, "name": r.Name, "result": json.RawMessage(r.Content), "is_error": r.Error})
			}
		case "bedrock.converse":
			content := []any{}
			if m.Text != "" {
				content = append(content, map[string]any{"text": m.Text})
			}
			for _, im := range m.Images {
				content = append(content, map[string]any{"image": map[string]any{"format": strings.TrimPrefix(im.ContentType, "image/"), "source": map[string]any{"bytes": im.Data}}})
			}
			for _, call := range m.Calls {
				content = append(content, map[string]any{"toolUse": map[string]any{"toolUseId": call.ID, "name": call.Name, "input": json.RawMessage(call.Arguments)}})
			}
			for _, r := range m.Results {
				status := "success"
				if r.Error {
					status = "error"
				}
				content = append(content, map[string]any{"toolResult": map[string]any{"toolUseId": r.ID, "content": []any{map[string]any{"json": json.RawMessage(r.Content)}}, "status": status}})
			}
			role := m.Role
			if role == "tool" {
				role = "user"
			}
			messages = append(messages, map[string]any{"role": role, "content": content})
		default:
			return nil, "", unsupportedProtocol("原生生成")
		}
	}
	system := strings.Join(systems, "\n")
	switch protocol {
	case "openai.chat_completions":
		body["messages"] = messages
		body["max_tokens"] = v.MaxOutputTokens
		body["temperature"] = v.Temperature
		if len(tools) > 0 {
			body["tools"] = tools
			body["tool_choice"] = choice
		}
		if input.Schema != nil {
			body["response_format"] = map[string]any{"type": "json_schema", "json_schema": map[string]any{"name": "response", "schema": input.Schema, "strict": true}}
		}
	case "openai.responses":
		body["input"] = messages
		body["max_output_tokens"] = v.MaxOutputTokens
		if len(tools) > 0 {
			body["tools"] = tools
			body["tool_choice"] = choice
		}
		if input.PreviousID != "" {
			body["previous_response_id"] = input.PreviousID
		}
		if input.Schema != nil {
			body["text"] = map[string]any{"format": map[string]any{"type": "json_schema", "name": "response", "schema": input.Schema, "strict": true}}
		}
	case "anthropic.messages":
		body["messages"] = messages
		body["system"] = system
		body["max_tokens"] = v.MaxOutputTokens
		if len(tools) > 0 {
			body["tools"] = tools
			mode := choice
			if mode == "required" {
				mode = "any"
			}
			body["tool_choice"] = map[string]any{"type": mode}
		}
		if input.Schema != nil {
			body["output_config"] = map[string]any{"format": map[string]any{"type": "json_schema", "schema": input.Schema}}
		}
	case "gemini.generate_content":
		delete(body, "model")
		delete(body, "stream")
		body["contents"] = messages
		if system != "" {
			body["systemInstruction"] = map[string]any{"parts": []any{map[string]string{"text": system}}}
		}
		config := map[string]any{"maxOutputTokens": v.MaxOutputTokens, "temperature": v.Temperature}
		if input.Schema != nil {
			config["responseMimeType"] = "application/json"
			config["responseJsonSchema"] = input.Schema
		}
		body["generationConfig"] = config
		if len(tools) > 0 {
			body["tools"] = []any{map[string]any{"functionDeclarations": tools}}
			mode := map[string]string{"auto": "AUTO", "none": "NONE", "required": "ANY"}[choice]
			body["toolConfig"] = map[string]any{"functionCallingConfig": map[string]any{"mode": mode}}
		}
		path = strings.TrimRight(path, "/") + "/" + url.PathEscape(v.Model)
		if stream {
			path += ":streamGenerateContent?alt=sse"
		} else {
			path += ":generateContent"
		}
	case "gemini.interactions":
		body["input"] = messages
		body["store"] = false
		if system != "" {
			body["system_instruction"] = system
		}
		config := map[string]any{"max_output_tokens": v.MaxOutputTokens, "temperature": v.Temperature, "stream_function_call_arguments": true}
		if len(tools) > 0 {
			body["tools"] = tools
			mode := choice
			if mode == "required" {
				mode = "any"
			}
			config["tool_choice"] = mode
		}
		body["generation_config"] = config
		if input.Schema != nil {
			body["response_format"] = map[string]any{"type": "text", "mime_type": "application/json", "schema": input.Schema}
		}
		if input.PreviousID != "" {
			body["previous_interaction_id"] = input.PreviousID
			body["store"] = true
		}
	case "ollama.chat":
		body["messages"] = messages
		body["options"] = map[string]any{"num_predict": v.MaxOutputTokens, "temperature": v.Temperature}
		if len(tools) > 0 && choice != "none" {
			body["tools"] = tools
		}
		if input.Schema != nil {
			body["format"] = input.Schema
		}
	case "bedrock.converse":
		delete(body, "model")
		delete(body, "stream")
		body["messages"] = messages
		body["inferenceConfig"] = map[string]any{"maxTokens": v.MaxOutputTokens, "temperature": v.Temperature}
		if system != "" {
			body["system"] = []any{map[string]string{"text": system}}
		}
		if len(tools) > 0 {
			mode := "auto"
			if choice == "required" {
				mode = "any"
			}
			config := map[string]any{"tools": tools}
			if choice != "none" {
				config["toolChoice"] = map[string]any{mode: map[string]any{}}
			}
			body["toolConfig"] = config
		}
		if input.Schema != nil {
			return nil, "", ProviderError("Bedrock 原生结构化输出需要在兼容映射中声明目标模型对应字段")
		}
		if stream {
			path = v.definition().Paths["stream"]
			if v.resolvedOperation.Paths["stream"] != "" {
				path = v.resolvedOperation.Paths["stream"]
			}
		}
		req, err := http.NewRequest("POST", v.BaseURL, nil)
		if err != nil {
			return nil, "", err
		}
		path, err = resolvePathTemplate(path, (&CompatibleProvider{}).protocolBindings(v, req))
		if err != nil {
			return nil, "", err
		}
	}
	return body, path, nil
}

// 选择流式或完整响应的读取方式，最终都交给同一套事件收集逻辑。
func runNativeGeneration(ctx context.Context, p *CompatibleProvider, v Profile, input NativeRequest, emit func(NativeEvent) error) (response NativeResponse, resultErr error) {
	meter := p.meter(ctx, v)
	defer func() { meter.err = resultErr; meter.finish() }()
	body, path, err := nativePayload(v, input)
	if err != nil {
		return response, err
	}
	raw, err := json.Marshal(body)
	if err != nil || len(raw) > 32<<20 {
		return response, ProviderError("原生请求参数无效或超过预算")
	}
	req, err := http.NewRequestWithContext(ctx, "POST", v.requestURL(path), bytes.NewReader(raw))
	if err != nil {
		return response, ProviderError("原生生成地址无效")
	}
	req.Header.Set("Content-Type", "application/json")
	p.authorize(req, v)
	if v.driverID() == "anthropic.messages" && req.Header.Get("anthropic-version") == "" {
		req.Header.Set("anthropic-version", "2023-06-01")
	}
	if v.auth == nil {
		if v.driverID() == "anthropic.messages" {
			req.Header.Del("Authorization")
			req.Header.Set("x-api-key", p.modelSecret(v))
		}
		if containsString([]string{"gemini.generate_content", "gemini.interactions"}, v.driverID()) {
			req.Header.Del("Authorization")
			req.Header.Set("x-goog-api-key", p.modelSecret(v))
		}
	}
	stream := v.resolvedOperation.Invocation == "server_stream"
	if stream {
		req.Header.Set("Accept", "text/event-stream")
	}
	httpResponse, err := p.do(req)
	if err != nil {
		return response, requestFailure(ctx, err, "原生生成连接失败")
	}
	defer httpResponse.Body.Close()
	if httpResponse.StatusCode < 200 || httpResponse.StatusCode >= 300 {
		return response, modelResponseError(httpResponse)
	}
	c := newNativeCollector(input, emit)
	c.response.Protocol = v.driverID()
	c.opaque = newNativeOpaque(v.driverID())
	consumed := 0
	// 同时采集协议保留字段和通用事件，前者用于下次调用，后者驱动当前聊天展示。
	consume := func(kind string, data []byte) error {
		consumed += len(data)
		if consumed > 32<<20 {
			return ProviderError("原生事件流超过输出预算")
		}
		meter.observe(data)
		observeGenerationUsage(meter, v.driverID(), data)
		if stream {
			data, err = transformJSON(data, v.definition().Wire.Response, nil)
			if err != nil {
				return err
			}
		}
		c.opaque.capture(kind, data, stream)
		return decodeNativeFrame(v.driverID(), kind, data, stream, c)
	}
	if !stream {
		data, e := io.ReadAll(io.LimitReader(httpResponse.Body, (8<<20)+1))
		if e != nil || len(data) > 8<<20 {
			return response, ProviderError("原生生成响应中断或过大")
		}
		if err := consume("", data); err != nil {
			return response, err
		}
		return c.finish()
	}
	if v.driverID() == "bedrock.converse" {
		for {
			message, e := readAWSModelEvent(httpResponse.Body)
			if e == io.EOF {
				break
			}
			if e != nil {
				return response, ProviderError("原生工具 EventStream 不完整或校验失败")
			}
			kind := ""
			if h := message.Headers.Get(":event-type"); h != nil {
				kind = h.String()
			}
			if h := message.Headers.Get(":message-type"); h == nil || h.String() != "event" {
				return response, ProviderError("原生工具 EventStream 返回错误")
			}
			if err := consume(kind, message.Payload); err != nil {
				return response, err
			}
		}
		return c.finish()
	}
	ndjson := v.driverID() == "ollama.chat"
	if !ndjson && !strings.Contains(strings.ToLower(httpResponse.Header.Get("Content-Type")), "text/event-stream") {
		return response, ProviderError("原生工具流未返回 SSE")
	}
	scanner := bufio.NewScanner(httpResponse.Body)
	scanner.Buffer(make([]byte, 4096), 2<<20)
	frame := []string{}
	size := 0
	// 先合并一个事件中的多行数据，再交给解码器，避免把单行当作完整 JSON 消息。
	dispatch := func() error {
		if len(frame) == 0 {
			return nil
		}
		data := strings.Join(frame, "\n")
		frame = nil
		size = 0
		if data == "[DONE]" {
			if v.driverID() != "openai.chat_completions" {
				return ProviderError("原生流需要其专用结束事件")
			}
			if !c.done {
				return c.event(NativeEvent{Type: "done"})
			}
			return nil
		}
		return consume("", []byte(data))
	}
	for scanner.Scan() {
		line := scanner.Text()
		if ndjson {
			if strings.TrimSpace(line) != "" {
				if err := consume("", []byte(line)); err != nil {
					return response, err
				}
			}
		} else if line == "" {
			if err := dispatch(); err != nil {
				return response, err
			}
		} else if strings.HasPrefix(line, "data:") {
			part := strings.TrimPrefix(line, "data:")
			size += len(part)
			if size > 2<<20 {
				return response, ProviderError("原生事件超过预算")
			}
			frame = append(frame, strings.TrimSpace(part))
		}
	}
	if scanner.Err() != nil {
		if ctx.Err() != nil {
			return response, ctx.Err()
		}
		return response, ProviderError("原生生成事件流中断")
	}
	if err := dispatch(); err != nil {
		return response, err
	}
	return c.finish()
}

func nativeCallEvent(c *nativeCollector, index, id, name string, args json.RawMessage) error {
	return c.event(NativeEvent{Type: "tool.end", Index: index, ID: id, Name: name, Arguments: args})
}

// 将各平台的文字增量、函数参数和终止原因归一化，调用方无需识别供应商事件名。
func decodeNativeFrame(protocol, kind string, data []byte, stream bool, c *nativeCollector) error {
	var object map[string]json.RawMessage
	if json.Unmarshal(data, &object) != nil {
		return ProviderError("原生生成事件不是 JSON 对象")
	}
	if v := object["error"]; len(v) > 0 && string(v) != "null" {
		return ProviderError("原生生成服务返回错误")
	}
	text := func(value string) error {
		if value == "" {
			return nil
		}
		return c.event(NativeEvent{Type: "text", Delta: value})
	}
	done := func(reason string) error {
		if containsString([]string{"length", "max_tokens", "content_filter", "max_output_tokens", "malformed_model_output", "guardrail_intervened", "content_filtered"}, reason) {
			return ProviderError("原生生成被截断或拦截，不执行未完成的工具调用")
		}
		c.response.StopReason = reason
		if c.done {
			return nil
		}
		return c.event(NativeEvent{Type: "done"})
	}
	switch protocol {
	case "openai.chat_completions", "ollama.chat":
		var v struct {
			Done    bool
			Message struct {
				Content string
				Calls   []struct {
					ID       string
					Function struct {
						Name      string
						Arguments json.RawMessage
					}
				} `json:"tool_calls"`
			}
			Choices []struct {
				Index int
				Delta struct {
					Content string
					Calls   []struct {
						Index    int
						ID       string
						Function struct{ Name, Arguments string }
					} `json:"tool_calls"`
				}
				Message struct {
					Content string
					Calls   []struct {
						ID       string
						Function struct{ Name, Arguments string }
					} `json:"tool_calls"`
				}
				FinishReason *string `json:"finish_reason"`
			}
		}
		if json.Unmarshal(data, &v) != nil {
			return ProviderError("原生 Chat 工具事件无效")
		}
		if protocol == "ollama.chat" {
			if err := text(v.Message.Content); err != nil {
				return err
			}
			for i, call := range v.Message.Calls {
				index := fmt.Sprint(i)
				if call.ID != "" {
					index = call.ID
				}
				if err := nativeCallEvent(c, index, call.ID, call.Function.Name, call.Function.Arguments); err != nil {
					return err
				}
			}
			if v.Done {
				return done("done")
			}
			return nil
		}
		if len(v.Choices) == 0 {
			return nil
		}
		choice := v.Choices[0]
		if stream {
			if err := text(choice.Delta.Content); err != nil {
				return err
			}
			for _, call := range choice.Delta.Calls {
				if err := c.event(NativeEvent{Type: "tool.delta", Index: fmt.Sprint(call.Index), ID: call.ID, Name: call.Function.Name, Delta: call.Function.Arguments}); err != nil {
					return err
				}
			}
			if choice.FinishReason != nil {
				return done(*choice.FinishReason)
			}
			return nil
		}
		if err := text(choice.Message.Content); err != nil {
			return err
		}
		for i, call := range choice.Message.Calls {
			if err := nativeCallEvent(c, fmt.Sprint(i), call.ID, call.Function.Name, json.RawMessage(call.Function.Arguments)); err != nil {
				return err
			}
		}
		return done("completed")
	case "openai.responses":
		var v struct {
			Type, ID, Status, Delta, ItemID, Arguments string
			OutputIndex                                int `json:"output_index"`
			Item                                       struct {
				Type, ID, Name, CallID, Arguments string
				Content                           []struct{ Type, Text string }
			}
			Output []struct {
				Type, ID, Name, Arguments string
				CallID                    string `json:"call_id"`
				Content                   []struct{ Type, Text string }
			}
			Response struct{ ID, Status string }
		}
		if json.Unmarshal(data, &v) != nil {
			return ProviderError("Responses 原生工具事件无效")
		}
		// Snake-case identifiers are deliberately decoded separately.
		_ = json.Unmarshal(object["item_id"], &v.ItemID)
		if item := object["item"]; len(item) > 0 {
			var names struct {
				CallID string `json:"call_id"`
			}
			_ = json.Unmarshal(item, &names)
			v.Item.CallID = names.CallID
		}
		if !stream {
			c.response.ID = v.ID
			for i, item := range v.Output {
				if item.Type == "function_call" {
					if err := nativeCallEvent(c, fmt.Sprint(i), item.CallID, item.Name, json.RawMessage(item.Arguments)); err != nil {
						return err
					}
				} else {
					for _, part := range item.Content {
						if part.Type == "output_text" {
							if err := text(part.Text); err != nil {
								return err
							}
						}
					}
				}
			}
			if v.Status != "completed" {
				return ProviderError("Responses 任务未完成")
			}
			return done(v.Status)
		}
		switch v.Type {
		case "response.output_item.added":
			if v.Item.Type == "function_call" {
				return c.event(NativeEvent{Type: "tool.start", Index: fmt.Sprint(v.OutputIndex), ID: v.Item.CallID, Name: v.Item.Name})
			}
		case "response.function_call_arguments.delta":
			return c.event(NativeEvent{Type: "tool.delta", Index: fmt.Sprint(v.OutputIndex), Delta: v.Delta})
		case "response.function_call_arguments.done":
			return c.event(NativeEvent{Type: "tool.end", Index: fmt.Sprint(v.OutputIndex), Arguments: json.RawMessage(v.Arguments)})
		case "response.output_text.delta":
			return text(v.Delta)
		case "response.completed":
			c.response.ID = v.Response.ID
			if v.Response.Status != "" && v.Response.Status != "completed" {
				return ProviderError("Responses 未完成")
			}
			return done("completed")
		case "response.failed", "response.incomplete", "error":
			return ProviderError("Responses 原生工具流未完成")
		}
		return nil
	case "anthropic.messages":
		var v struct {
			Type, ID   string
			StopReason string `json:"stop_reason"`
			Index      int
			Content    []struct {
				Type, ID, Name, Text string
				Input                json.RawMessage
			}
			Block struct {
				Type, ID, Name, Text string
				Input                json.RawMessage
			} `json:"content_block"`
			Delta struct {
				Type, Text  string
				PartialJSON string `json:"partial_json"`
				StopReason  string `json:"stop_reason"`
			}
		}
		if json.Unmarshal(data, &v) != nil {
			return ProviderError("Messages 原生工具事件无效")
		}
		if !stream {
			c.response.ID = v.ID
			for i, block := range v.Content {
				if block.Type == "tool_use" {
					if err := nativeCallEvent(c, fmt.Sprint(i), block.ID, block.Name, block.Input); err != nil {
						return err
					}
				} else if block.Type == "text" {
					if err := text(block.Text); err != nil {
						return err
					}
				}
			}
			return done(v.StopReason)
		}
		switch v.Type {
		case "content_block_start":
			if v.Block.Type == "tool_use" {
				return c.event(NativeEvent{Type: "tool.start", Index: fmt.Sprint(v.Index), ID: v.Block.ID, Name: v.Block.Name, Arguments: v.Block.Input})
			}
			if v.Block.Type == "text" {
				return text(v.Block.Text)
			}
		case "content_block_delta":
			if v.Delta.Type == "input_json_delta" {
				return c.event(NativeEvent{Type: "tool.delta", Index: fmt.Sprint(v.Index), Delta: v.Delta.PartialJSON})
			}
			if v.Delta.Type == "text_delta" {
				return text(v.Delta.Text)
			}
		case "content_block_stop":
			if c.pending[fmt.Sprint(v.Index)] != nil {
				return c.event(NativeEvent{Type: "tool.end", Index: fmt.Sprint(v.Index)})
			}
		case "message_delta":
			c.response.StopReason = v.Delta.StopReason
		case "message_stop":
			return done(c.response.StopReason)
		case "error":
			return ProviderError("Messages 工具流失败")
		}
		return nil
	case "gemini.generate_content":
		var v struct {
			Candidates []struct {
				Content struct {
					Parts []struct {
						Text    string
						Thought bool
						Call    *struct {
							Name, ID string
							Args     json.RawMessage
						} `json:"functionCall"`
					}
				}
				FinishReason string `json:"finishReason"`
			}
		}
		if json.Unmarshal(data, &v) != nil || len(v.Candidates) == 0 {
			return ProviderError("Gemini 原生工具响应缺少候选")
		}
		candidate := v.Candidates[0]
		for _, part := range candidate.Content.Parts {
			if part.Call != nil {
				key := part.Call.ID
				if key == "" {
					key = fmt.Sprintf("call-%d", len(c.order))
				}
				if err := nativeCallEvent(c, key, part.Call.ID, part.Call.Name, part.Call.Args); err != nil {
					return err
				}
			} else if !part.Thought {
				if err := text(part.Text); err != nil {
					return err
				}
			}
		}
		if candidate.FinishReason != "" && candidate.FinishReason != "STOP" {
			return ProviderError("Gemini 原生生成未正常结束")
		}
		if !stream || candidate.FinishReason == "STOP" {
			return done("STOP")
		}
		return nil
	case "gemini.interactions":
		return decodeInteractionsFrame(data, stream, c)
	case "bedrock.converse":
		if !stream {
			var v struct {
				Output struct {
					Message struct {
						Content []struct {
							Text    string
							ToolUse *struct {
								ID    string `json:"toolUseId"`
								Name  string
								Input json.RawMessage
							} `json:"toolUse"`
						}
					}
				}
				StopReason string
			}
			if json.Unmarshal(data, &v) != nil || v.StopReason == "" {
				return ProviderError("Converse 响应无结束状态")
			}
			for i, block := range v.Output.Message.Content {
				if block.ToolUse != nil {
					call := block.ToolUse
					if err := nativeCallEvent(c, fmt.Sprint(i), call.ID, call.Name, call.Input); err != nil {
						return err
					}
				} else if err := text(block.Text); err != nil {
					return err
				}
			}
			return done(v.StopReason)
		}
		var v struct {
			Index int `json:"contentBlockIndex"`
			Start struct {
				ToolUse *struct {
					ID   string `json:"toolUseId"`
					Name string
				} `json:"toolUse"`
			}
			Delta struct {
				Text    string
				ToolUse *struct{ Input string } `json:"toolUse"`
			}
			StopReason string
		}
		if json.Unmarshal(data, &v) != nil {
			return ProviderError("Converse 工具帧无效")
		}
		switch kind {
		case "contentBlockStart":
			if v.Start.ToolUse != nil {
				return c.event(NativeEvent{Type: "tool.start", Index: fmt.Sprint(v.Index), ID: v.Start.ToolUse.ID, Name: v.Start.ToolUse.Name})
			}
		case "contentBlockDelta":
			if v.Delta.ToolUse != nil {
				return c.event(NativeEvent{Type: "tool.delta", Index: fmt.Sprint(v.Index), Delta: v.Delta.ToolUse.Input})
			}
			return text(v.Delta.Text)
		case "contentBlockStop":
			if c.pending[fmt.Sprint(v.Index)] != nil {
				return c.event(NativeEvent{Type: "tool.end", Index: fmt.Sprint(v.Index)})
			}
		case "messageStop":
			if v.StopReason == "" {
				return ProviderError("Converse 工具流缺少结束原因")
			}
			return done(v.StopReason)
		case "metadata", "messageStart":
			return nil
		default:
			return ProviderError("Converse 返回错误或未知工具事件")
		}
		return nil
	}
	return unsupportedProtocol("原生工具解码")
}
