package companion

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
)

// 将通用模型输入转换为 Gemini 交互协议，文本、媒体和工具部分各自编码。
func interactionsAdapter() ProtocolAdapter {
	d := ProtocolDefinition{ID: "gemini.interactions", Driver: "gemini.interactions", Name: "文字、图片与音频 · Gemini Interactions", Version: 1, Transport: "http", Framing: "json / typed step sse", ModelField: "model_id", NativeTools: true, Capabilities: []string{"chat", "vision", "image", "stt", "tts"}, Invocations: []string{"request_response", "server_stream"}, CapabilityInvocations: map[string][]string{"image": {"request_response"}, "stt": {"request_response"}, "tts": {"request_response"}}, InputSources: []string{"inline", "upload"}, Paths: map[string]string{"chat": "/v1beta/interactions", "vision": "/v1beta/interactions", "image": "/v1beta/interactions", "stt": "/v1beta/interactions", "tts": "/v1beta/interactions"}, Description: "原生 Step、工具参数增量及 function_result。音频/图片与文字操作独立配置，默认 store=false；背景任务使用任务驱动。"}
	a := ProtocolAdapter{Definition: d, LegacyAdapter: "explicit", Native: runNativeGeneration}
	a.Chat = func(ctx context.Context, p *CompatibleProvider, v Profile, messages []ModelMessage, emit func(ProviderDelta) error) error {
		input := NativeRequest{}
		for _, m := range messages {
			input.Messages = append(input.Messages, NativeMessage{Role: m.Role, Text: m.Content, Images: m.Images})
		}
		if v.structuredOutput {
			input.Schema = map[string]any{"type": "object"}
		}
		_, err := runNativeGeneration(ctx, p, v, input, func(e NativeEvent) error {
			if e.Type == "text" {
				return emit(ProviderDelta{Text: e.Delta})
			}
			return nil
		})
		return err
	}
	a.Images = func(ctx context.Context, p *CompatibleProvider, v Profile, prompt string, images []ImageInput) ([]ImageInput, error) {
		content := nativeTextParts(NativeMessage{Text: prompt, Images: images}, "gemini.interactions")
		out, err := interactionsMedia(ctx, p, v, content, []string{"image"})
		if err != nil {
			return nil, err
		}
		result := []ImageInput{}
		for _, part := range out {
			if part.Type != "image" {
				continue
			}
			image := ImageInput{Name: "generated.png", ContentType: part.MIME, Data: part.Data}
			if image.Data == "" && part.URI != "" {
				image, err = resolveOutputImage(ctx, part.URI)
				if err != nil {
					return nil, err
				}
			}
			if err := validateOutputImage(image); err != nil {
				return nil, err
			}
			result = append(result, image)
		}
		if len(result) == 0 || len(result) > 4 {
			return nil, ProviderError("Interactions 未返回有效图片")
		}
		return result, nil
	}
	a.Transcribe = func(ctx context.Context, p *CompatibleProvider, v Profile, data []byte, name string) (string, error) {
		if len(data) == 0 || len(data) > maxAudioBytes {
			return "", ProviderError("录音大小无效")
		}
		mime := http.DetectContentType(data)
		ext := strings.ToLower(filepath.Ext(name))
		if ext == ".mp3" {
			mime = "audio/mpeg"
		} else if ext == ".ogg" {
			mime = "audio/ogg"
		} else if ext == ".wav" {
			mime = "audio/wav"
		} else if ext == ".pcm" {
			mime = "audio/pcm"
		}
		out, err := interactionsMedia(ctx, p, v, []any{map[string]any{"type": "audio", "mime_type": mime, "data": base64.StdEncoding.EncodeToString(data)}}, []string{"text"})
		if err != nil {
			return "", err
		}
		var text strings.Builder
		for _, part := range out {
			if part.Type == "text" {
				text.WriteString(part.Text)
			}
		}
		if !validLength(text.String(), 0, 12000) {
			return "", ProviderError("Interactions 转写正文过长")
		}
		return text.String(), nil
	}
	a.Speech = func(ctx context.Context, p *CompatibleProvider, v Profile, text string) ([]byte, string, error) {
		out, err := interactionsMedia(ctx, p, v, []any{map[string]any{"type": "text", "text": text}}, []string{"audio"})
		if err != nil {
			return nil, "", err
		}
		for _, part := range out {
			if part.Type != "audio" {
				continue
			}
			raw, err := base64.StdEncoding.DecodeString(part.Data)
			if err != nil || len(raw) == 0 || len(raw) > maxAudioBytes || !strings.HasPrefix(part.MIME, "audio/") {
				return nil, "", ProviderError("Interactions 音频编码、格式或大小无效")
			}
			return raw, part.MIME, nil
		}
		return nil, "", ProviderError("Interactions 未返回音频")
	}
	return a
}

type interactionPart struct {
	Type, Text, Data string
	MIME             string `json:"mime_type"`
	URI              string `json:"uri"`
}

func interactionsMedia(ctx context.Context, p *CompatibleProvider, v Profile, input []any, modalities []string) (parts []interactionPart, resultErr error) {
	meter := p.meter(ctx, v)
	defer func() { meter.err = resultErr; meter.finish() }()
	formats := []any{}
	for _, kind := range modalities {
		format := map[string]any{"type": kind}
		if kind == "audio" {
			format["mime_type"] = "audio/wav"
			format["delivery"] = "inline"
		}
		formats = append(formats, format)
	}
	body := map[string]any{"model": v.Model, "input": input, "store": false, "response_format": formats}
	if extra, ok := v.resolvedOperation.Parameters.Extra["interaction"].(map[string]any); ok {
		body = mergeJSONObject(body, extra)
	}
	path := v.apiPath(v.resolvedOperation.Capability)
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, ProviderError("Interactions 参数无效")
	}
	req, err := http.NewRequestWithContext(ctx, "POST", v.requestURL(path), bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	p.authorize(req, v)
	if v.auth == nil {
		req.Header.Del("Authorization")
		req.Header.Set("x-goog-api-key", p.modelSecret(v))
	}
	res, err := p.do(req)
	if err != nil {
		return nil, requestFailure(ctx, err, "Interactions 媒体接口连接失败")
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, modelResponseError(res)
	}
	raw, err = io.ReadAll(io.LimitReader(res.Body, (32<<20)+1))
	if err != nil || len(raw) > 32<<20 {
		return nil, ProviderError("Interactions 媒体响应中断或过大")
	}
	meter.observe(raw)
	observeGenerationUsage(meter, "gemini.interactions", raw)
	var result struct {
		Status string
		Steps  []struct {
			Type    string
			Content []interactionPart
		}
	}
	if json.Unmarshal(raw, &result) != nil || result.Status != "completed" {
		return nil, ProviderError("Interactions 媒体任务未完成；背景模式须使用异步任务协议")
	}
	for _, step := range result.Steps {
		if step.Type == "model_output" {
			parts = append(parts, step.Content...)
		}
	}
	return parts, nil
}

// 从响应帧中提取可消费的增量，流式调用需保留跨帧的上下文。
func decodeInteractionsFrame(data []byte, stream bool, c *nativeCollector) error {
	var v struct {
		Event      string `json:"event_type"`
		ID, Status string
		Index      int
		Step       struct {
			Type, ID, Name string
			Arguments      json.RawMessage
			Content        []interactionPart
		}
		Delta       struct{ Type, Text, Arguments string }
		Interaction struct{ ID, Status string }
		Steps       []struct {
			Type, ID, Name string
			Arguments      json.RawMessage
			Content        []interactionPart
		}
	}
	if json.Unmarshal(data, &v) != nil {
		return ProviderError("Interactions 事件无效")
	}
	finish := func(status string) error {
		if status != "completed" && !(status == "requires_action" && len(c.pending) > 0) {
			return ProviderError("Interactions 未完成或需要未支持的继续令牌")
		}
		c.response.StopReason = status
		return c.event(NativeEvent{Type: "done"})
	}
	if !stream {
		c.response.ID = v.ID
		for i, step := range v.Steps {
			if step.Type == "function_call" {
				if err := nativeCallEvent(c, fmt.Sprint(i), step.ID, step.Name, step.Arguments); err != nil {
					return err
				}
			} else if step.Type == "model_output" {
				for _, part := range step.Content {
					if part.Type == "text" {
						if err := c.event(NativeEvent{Type: "text", Delta: part.Text}); err != nil {
							return err
						}
					}
				}
			}
		}
		return finish(v.Status)
	}
	switch v.Event {
	case "interaction.created":
		c.response.ID = v.Interaction.ID
	case "step.start":
		if v.Step.Type == "function_call" {
			return c.event(NativeEvent{Type: "tool.start", Index: fmt.Sprint(v.Index), ID: v.Step.ID, Name: v.Step.Name, Arguments: v.Step.Arguments})
		}
	case "step.delta":
		switch v.Delta.Type {
		case "text":
			return c.event(NativeEvent{Type: "text", Delta: v.Delta.Text})
		case "arguments_delta":
			return c.event(NativeEvent{Type: "tool.delta", Index: fmt.Sprint(v.Index), Delta: v.Delta.Arguments})
		}
	case "step.stop":
		if c.pending[fmt.Sprint(v.Index)] != nil {
			return c.event(NativeEvent{Type: "tool.end", Index: fmt.Sprint(v.Index)})
		}
	case "interaction.completed":
		c.response.ID = v.Interaction.ID
		return finish(v.Interaction.Status)
	case "interaction.status_update":
		if containsString([]string{"failed", "cancelled", "incomplete"}, v.Interaction.Status) {
			return ProviderError("Interactions 报告失败、取消或结果不完整")
		}
	case "error":
		return ProviderError("Interactions 返回错误")
	default:
		return ProviderError("Interactions 返回未知事件；请核对协议版本或配置映射")
	}
	return nil
}
