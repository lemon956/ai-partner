package companion

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream"
)

func bedrockAdapter() ProtocolAdapter {
	return ProtocolAdapter{Definition: ProtocolDefinition{ID: "bedrock.converse", Name: "文字对话与图片理解 · Bedrock Converse", Version: 1, Driver: "bedrock.converse", Capabilities: []string{"chat", "vision"}, Invocations: []string{"request_response", "server_stream"}, Transport: "http", Framing: "json / aws eventstream", ModelField: "model_id", Paths: map[string]string{"chat": "/model/{{model_id}}/converse", "stream": "/model/{{model_id}}/converse-stream"}}, LegacyAdapter: "explicit", Chat: runBedrockConverse}
}

// 适配 Bedrock 对话消息和工具结构，按调用方式选择解析完整响应或事件流。
func runBedrockConverse(ctx context.Context, p *CompatibleProvider, v Profile, messages []ModelMessage, emit func(ProviderDelta) error) (resultErr error) {
	meter := p.meter(ctx, v)
	defer func() { meter.err = resultErr; meter.finish() }()
	items, system := []any{}, []any{}
	for _, m := range messages {
		if m.Role == "system" || m.Role == "developer" {
			system = append(system, map[string]string{"text": m.Content})
			continue
		}
		content := []any{}
		if m.Content != "" {
			content = append(content, map[string]string{"text": m.Content})
		}
		for _, image := range m.Images {
			format := strings.TrimPrefix(image.ContentType, "image/")
			if format == "jpg" {
				format = "jpeg"
			}
			content = append(content, map[string]any{"image": map[string]any{"format": format, "source": map[string]string{"bytes": image.Data}}})
		}
		items = append(items, map[string]any{"role": m.Role, "content": content})
	}
	body := map[string]any{"messages": items, "inferenceConfig": map[string]any{"maxTokens": v.MaxOutputTokens, "temperature": v.Temperature}}
	if len(system) > 0 {
		body["system"] = system
	}
	stream := v.resolvedOperation.Invocation == "server_stream"
	path := v.apiPath("chat")
	if stream {
		path = v.definition().Paths["stream"]
		if override := v.resolvedOperation.Paths["stream"]; override != "" {
			path = override
		}
	}
	req, err := http.NewRequestWithContext(ctx, "POST", v.BaseURL, nil)
	if err != nil {
		return ProviderError("Bedrock 请求地址无效")
	}
	resolved, err := resolvePathTemplate(path, p.protocolBindings(v, req))
	if err != nil {
		return err
	}
	raw, _ := json.Marshal(body)
	req, err = http.NewRequestWithContext(ctx, "POST", v.requestURL(resolved), bytes.NewReader(raw))
	if err != nil {
		return ProviderError("Bedrock 请求地址无效")
	}
	req.Header.Set("Content-Type", "application/json")
	p.authorize(req, v)
	response, err := p.do(req)
	if err != nil {
		return requestFailure(ctx, err, "Bedrock 接口连接失败")
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return modelHTTPError(response.StatusCode)
	}
	if !stream {
		raw, err := io.ReadAll(io.LimitReader(response.Body, (2<<20)+1))
		if err != nil || len(raw) > 2<<20 {
			return ProviderError("Bedrock 响应中断或过大")
		}
		meter.observe(raw)
		observeGenerationUsage(meter, "bedrock.converse", raw)
		var result struct {
			Output struct {
				Message struct{ Content []struct{ Text string } }
			}
			StopReason string
		}
		if json.Unmarshal(raw, &result) != nil || result.StopReason == "" {
			return ProviderError("Bedrock 响应缺少结束状态")
		}
		if result.StopReason == "tool_use" {
			return ProviderError("Bedrock 返回工具调用，需要配置对应的原生工具执行流程")
		}
		hasText := false
		for _, block := range result.Output.Message.Content {
			if block.Text != "" {
				hasText = true
				if err := emit(ProviderDelta{Text: block.Text}); err != nil {
					return err
				}
			}
		}
		if !hasText {
			return ProviderError("Bedrock 未返回文字，请核对模型输出能力")
		}
		return nil
	}
	return consumeBedrockEvents(ctx, response.Body, v.definition().Wire.Response, func(raw []byte) { meter.observe(raw); observeGenerationUsage(meter, "bedrock.converse", raw) }, emit)
}

// Bound the complete frame before handing it to the SDK decoder. The SDK then
// verifies the prelude, headers and CRC rather than treating binary bytes as SSE.
// 按二进制事件帧的长度信息读取完整消息，避免把一次网络读取误当作一条事件。
func readAWSModelEvent(reader io.Reader) (eventstream.Message, error) {
	var prelude [12]byte
	if _, err := io.ReadFull(reader, prelude[:]); err != nil {
		return eventstream.Message{}, err
	}
	length := binary.BigEndian.Uint32(prelude[:4])
	headers := binary.BigEndian.Uint32(prelude[4:8])
	if length < 16 || length > 2<<20 || headers > length-16 {
		return eventstream.Message{}, ProviderError("EventStream 数据包长度无效或超过上限")
	}
	packet := make([]byte, int(length))
	copy(packet, prelude[:])
	if _, err := io.ReadFull(reader, packet[12:]); err != nil {
		return eventstream.Message{}, err
	}
	return eventstream.NewDecoder().Decode(bytes.NewReader(packet), nil)
}

func consumeBedrockEvents(ctx context.Context, reader io.Reader, mapping JSONTransform, observe func([]byte), emit func(ProviderDelta) error) error {
	stopped := false
	hasText := false
	for {
		message, err := readAWSModelEvent(reader)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err == io.EOF && stopped {
				if !hasText {
					return ProviderError("Bedrock 事件流未返回文字")
				}
				return nil
			}
			return ProviderError("Bedrock 事件流中断或数据校验失败，未获得完整结果")
		}
		kind, event := "", ""
		if h := message.Headers.Get(":message-type"); h != nil {
			kind = h.String()
		}
		if h := message.Headers.Get(":event-type"); h != nil {
			event = h.String()
		}
		if kind == "exception" || kind == "error" || strings.HasSuffix(event, "Exception") {
			return ProviderError("Bedrock 事件流返回错误，请检查模型权限、额度与服务状态")
		}
		if kind != "event" {
			return ProviderError("Bedrock 返回未知事件封装")
		}
		payload, err := transformJSON(message.Payload, mapping, nil)
		if err != nil {
			return err
		}
		observe(payload)
		switch event {
		case "contentBlockDelta":
			if stopped {
				return ProviderError("Bedrock 在结束状态之后返回了正文")
			}
			var delta struct {
				Delta struct {
					Text    string
					ToolUse json.RawMessage `json:"toolUse"`
				}
			}
			if json.Unmarshal(payload, &delta) != nil {
				return ProviderError("Bedrock 增量正文无效")
			}
			if len(delta.Delta.ToolUse) > 0 {
				return ProviderError("Bedrock 返回原生工具参数流，当前操作未配置工具执行流程")
			}
			if delta.Delta.Text != "" {
				hasText = true
				if err := emit(ProviderDelta{Text: delta.Delta.Text}); err != nil {
					return err
				}
			}
		case "messageStop":
			var end struct {
				StopReason string `json:"stopReason"`
			}
			if json.Unmarshal(payload, &end) != nil || end.StopReason == "" || end.StopReason == "tool_use" {
				return ProviderError("Bedrock 结束状态无效或需要原生工具执行")
			}
			stopped = true
		case "messageStart", "contentBlockStart", "contentBlockStop", "metadata":
			if !json.Valid(payload) {
				return ProviderError("Bedrock 事件正文无效")
			}
		default:
			return ProviderError("Bedrock 返回尚未支持的事件类型")
		}
	}
}
