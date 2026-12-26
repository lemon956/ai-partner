package companion

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// ModelMessage 是业务层交给模型的统一输入，具体供应商的角色、媒体和字段格式由适配层转换。
type ModelMessage struct {
	Videos      []VideoInput        `json:"-"`
	Attachments []MessageAttachment `json:"-"`
	Role        string              `json:"role"`
	Content     string              `json:"content"`
	Images      []ImageInput        `json:"-"`
}

type ChatProvider interface {
	Stream(context.Context, Profile, []ModelMessage, func(string) error) error
}

type ProviderError string

func (e ProviderError) Error() string { return string(e) }

// CompatibleProvider 汇总协议执行、认证和任务管理依赖，多种模型可以共用网络与运行时资源。
type CompatibleProvider struct {
	routes        routeRuntime
	exam          *examMeter
	authMu        sync.Mutex
	tokens        map[string]cachedCredential
	refreshes     map[string]*credentialRefresh
	TaskStore     *Store
	Client        *http.Client
	ResolveSecret func(string) string
	RecordUsage   func(context.Context, UsageRecord)
	UsagePolicy   func(context.Context) UsagePolicy
}

func NewCompatibleProvider() *CompatibleProvider {
	return &CompatibleProvider{Client: &http.Client{Timeout: 90 * time.Second,
		Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, DialContext: (&net.Dialer{Timeout: 8 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
			TLSHandshakeTimeout: 8 * time.Second, ResponseHeaderTimeout: 45 * time.Second, IdleConnTimeout: 90 * time.Second}}}
}

func (p *CompatibleProvider) Stream(ctx context.Context, profile Profile, messages []ModelMessage, emit func(string) error) error {
	if p.exam != nil {
		if len(messages) > 0 {
			switch messages[0].Content {
			case memoryIntentPrompt:
				ctx = examStage(ctx, "intent")
			case automaticMemoryPrompt:
				ctx = examStage(ctx, "extract")
			case rewriteMemoryPrompt:
				ctx = examStage(ctx, "rewrite")
			}
		}
		ctx = withExamCall(ctx, profile)
	}
	textProfile := profile
	textProfile.Capabilities = []string{}
	for _, capability := range profile.Capabilities {
		if capability != "image" {
			textProfile.Capabilities = append(textProfile.Capabilities, capability)
		}
	}
	return p.StreamMultimodal(ctx, textProfile, messages, func(delta ProviderDelta) error {
		if len(delta.Images) > 0 || delta.Audio != nil {
			return ProviderError("该模型用途需要文字输出")
		}
		return emit(delta.Text)
	})
}

// 处理旧式多模态对话请求并把供应商返回的片段归一化，调用方通过回调消费增量。
func (p *CompatibleProvider) legacyStreamMultimodal(ctx context.Context, profile Profile, messages []ModelMessage, emit func(ProviderDelta) error) (resultErr error) {
	meter := p.meter(ctx, profile)
	defer func() { meter.err = resultErr; meter.finish() }()
	if err := requireAdapter(profile, "chat"); err != nil {
		return err
	}
	if profile.BaseURL == "" || profile.missingModelIdentifier() {
		return ProviderError("请先在设置中填写模型接口地址和模型标识。")
	}
	options := map[string]any{"model": profile.Model, "messages": messages, "stream": true, "temperature": profile.Temperature, "max_tokens": profile.MaxOutputTokens}
	if profile.StreamUsage == nil || *profile.StreamUsage {
		options["stream_options"] = map[string]bool{"include_usage": true}
	}
	if profile.Thinking != "" {
		options["thinking"] = map[string]string{"type": profile.Thinking}
	}
	if profile.structuredOutput && (profile.Adapter == "volcengine_ark" || profile.driverID() == "openai.chat_completions") {
		options["response_format"] = map[string]string{"type": "json_object"}
	}
	if profile.Supports("image") && profile.ImageAPI == "chat" {
		options["modalities"] = []string{"text", "image"}
	}
	payload, err := json.Marshal(options)
	if err != nil {
		return ProviderError("模型参数无效。")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, profile.requestURL(profile.apiPath("chat")), bytes.NewReader(payload))
	if err != nil {
		return ProviderError("模型接口地址无效。")
	}
	request.Header.Set("Accept", "text/event-stream")
	request.Header.Set("Content-Type", "application/json")
	p.authorize(request, profile)
	response, err := p.do(request)
	if err != nil {
		return requestFailure(ctx, err, "无法连接模型接口或请求超时，请检查地址和服务状态。")
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return modelResponseError(response)
	}
	if !strings.Contains(strings.ToLower(response.Header.Get("Content-Type")), "text/event-stream") {
		return ProviderError("模型接口未返回 SSE 流，请使用支持流式 chat/completions 的接口。")
	}
	reader := bufio.NewScanner(response.Body)
	reader.Buffer(make([]byte, 4096), 70<<20)
	var frame []string
	frameBytes := 0
	completed, terminal := false, false
	consume := func() error {
		if len(frame) == 0 {
			return nil
		}
		data := strings.Join(frame, "\n")
		frame = nil
		frameBytes = 0
		markers := profile.definition().Wire.DoneMarkers
		if len(markers) == 0 {
			markers = []string{"[DONE]"}
		}
		if containsString(markers, strings.TrimSpace(data)) {
			completed, terminal = true, true
			return nil
		}
		normalized, err := transformJSON([]byte(data), profile.definition().Wire.Response, nil)
		if err != nil {
			return err
		}
		data = string(normalized)
		meter.observe([]byte(data))
		var chunk struct {
			Error   json.RawMessage `json:"error"`
			Choices []struct {
				Delta struct {
					Content json.RawMessage   `json:"content"`
					Images  []json.RawMessage `json:"images"`
				} `json:"delta"`
				FinishReason *string `json:"finish_reason"`
			} `json:"choices"`
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return ProviderError("模型返回了无法解析的流式数据。")
		}
		if len(chunk.Error) > 0 && string(chunk.Error) != "null" {
			return ProviderError("模型服务在生成过程中报告错误，请检查服务状态。")
		}
		if len(chunk.Choices) == 0 {
			return nil
		}
		choice := chunk.Choices[0]
		delta := ProviderDelta{}
		if len(choice.Delta.Content) > 0 && string(choice.Delta.Content) != "null" {
			if json.Unmarshal(choice.Delta.Content, &delta.Text) != nil {
				var parts []struct {
					Type     string          `json:"type"`
					Text     string          `json:"text"`
					ImageURL json.RawMessage `json:"image_url"`
				}
				if json.Unmarshal(choice.Delta.Content, &parts) != nil {
					return ProviderError("模型返回了无效的多模态内容")
				}
				for _, part := range parts {
					switch part.Type {
					case "text", "output_text":
						delta.Text += part.Text
					case "image_url":
						raw, _ := json.Marshal(map[string]any{"image_url": part.ImageURL})
						choice.Delta.Images = append(choice.Delta.Images, raw)
					default:
						return ProviderError("模型返回了不支持的内容类型")
					}
				}
			}
		}
		for _, raw := range choice.Delta.Images {
			var part struct {
				ImageURL struct {
					URL string `json:"url"`
				} `json:"image_url"`
			}
			if json.Unmarshal(raw, &part) != nil || part.ImageURL.URL == "" {
				return ProviderError("模型图片字段无效")
			}
			image, err := resolveOutputImage(ctx, part.ImageURL.URL)
			if err != nil {
				return err
			}
			delta.Images = append(delta.Images, image)
		}
		if len(delta.Images) > 0 {
			meter.record.Units["images"] += float64(len(delta.Images))
		}
		if delta.Text != "" || len(delta.Images) > 0 {
			if err := emit(delta); err != nil {
				return err
			}
		}

		if choice.FinishReason != nil {
			switch *choice.FinishReason {
			case "stop":
				completed = true
			case "length", "content_filter":
				return ProviderError("回复未完整生成，请调整输出长度或换个方式表达。")
			}
		}
		return nil
	}
	for reader.Scan() {
		if err := ctx.Err(); err != nil {
			return err
		}
		line := reader.Text()
		if profile.definition().Wire.StreamFormat == "ndjson" {
			if strings.TrimSpace(line) == "" {
				continue
			}
			frame = []string{line}
			if err := consume(); err != nil {
				return err
			}
			if terminal {
				return nil
			}
			continue
		}
		if line == "" {
			if err := consume(); err != nil {
				return err
			}
			if terminal {
				return nil
			}
		} else if strings.HasPrefix(line, "data:") {
			frameBytes += len(line)
			if frameBytes > 70<<20 {
				return ProviderError("模型多模态事件超过大小上限")
			}
			frame = append(frame, strings.TrimPrefix(strings.TrimPrefix(line, "data:"), " "))
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err := reader.Err(); err != nil {
		return ProviderError("模型连接中断或响应过大，已收到的内容会保留。")
	}
	if err := consume(); err != nil {
		return err
	}
	if !completed {
		return ProviderError("模型连接提前结束，回复已保留为未完成状态。")
	}
	return nil
}

type modelServiceError struct{ message string }

func (e modelServiceError) Error() string { return e.message }
func (e modelServiceError) Unwrap() error { return ProviderError(e.message) }

// Read bounded diagnostics, but never echo upstream text: it can contain keys,
// request payloads, personal messages or signed URLs.
// 解析模型服务的失败响应，保留可定位配置问题的信息，避免直接将原始响应展示给用户。
func modelResponseError(response *http.Response) error {
	raw, _ := io.ReadAll(io.LimitReader(response.Body, 32<<10))
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
			Param   string `json:"param"`
		} `json:"error"`
	}
	_ = json.Unmarshal(raw, &body)
	code, message := strings.ToLower(body.Error.Code), strings.ToLower(body.Error.Message)
	detail := "请求参数被服务方拒绝，请在后台测试当前用途，核对协议、模型权限与输入类型。"
	switch {
	case response.StatusCode == 429:
		return modelHTTPError(429)
	case response.StatusCode == 401 || response.StatusCode == 403:
		detail = "鉴权或服务权限不足，请核对当前连接的密钥与模型开通状态。"
	case strings.Contains(code, "modelnotfound") || strings.Contains(code, "resourcenotfound"):
		detail = "模型或接入点不存在，请核对当前功能模型的模型标识与服务区域。"
	case strings.Contains(message, "context") && (strings.Contains(message, "length") || strings.Contains(message, "exceed")):
		detail = "输入上下文超出模型容量，请减少历史或附件，或调整模型上下文与输出上限。"
	case strings.Contains(message, "response_format") || strings.Contains(message, "json_object"):
		detail = "模型不接受当前结构化输出参数，请检查模型操作中的JSON输出设置。"
	case strings.Contains(message, "video"):
		detail = "模型拒绝视频输入或视频参数，请检查视频理解功能模型与视频协议。"
	case strings.Contains(message, "image"):
		detail = "模型拒绝图片输入或图片参数，请检查图片理解功能模型与图片协议。"
	case strings.Contains(message, "system") && strings.Contains(message, "message"):
		detail = "模型拒绝系统消息格式，请检查此模型的对话协议兼容性。"
	case response.StatusCode >= 500:
		detail = "模型服务暂时异常，请稍后重试。"
	}
	// Only recognized public error families are exposed, never arbitrary provider strings.
	suffix := ""
	for _, family := range []string{"InvalidParameter", "InvalidRequest", "ModelNotFound", "ResourceNotFound", "AccessDenied", "AuthenticationError", "QuotaExceeded", "invalid_request_error", "BadRequest"} {
		if strings.EqualFold(body.Error.Code, family) {
			suffix = "（" + family + "）"
			break
		}
	}
	return modelServiceError{fmt.Sprintf("模型接口返回 HTTP %d%s：%s", response.StatusCode, suffix, detail)}
}

func modelHTTPError(status int) error {
	if status == http.StatusTooManyRequests {
		return ProviderError("模型接口返回 HTTP 429：请求受到限流或额度不足，请稍后重试，并在服务控制台检查用量与配额。")
	}
	return ProviderError(fmt.Sprintf("模型接口返回 HTTP %d，请检查连接、模型标识和后端密钥。", status))
}

// 将流式输出收集为完整文本，适用于记忆提取等需要一次性解析结构化结果的场景。
func collect(ctx context.Context, provider ChatProvider, profile Profile, messages []ModelMessage) (string, error) {
	var result strings.Builder
	err := provider.Stream(ctx, profile, messages, func(text string) error {
		result.WriteString(text)
		if utf8.RuneCountInString(result.String()) > 16000 {
			return ProviderError("记忆提取结果过长，已停止处理。")
		}
		return nil
	})
	return result.String(), err
}

func providerMessage(err error) string {
	var known ProviderError
	if errors.As(err, &known) {
		return known.Error()
	}
	return "回复未完成，请稍后重试。"
}

type EmbeddingBatch struct {
	Model      string
	Version    string
	Dimensions int
	Vectors    [][]float32
}

type EmbeddingProvider interface {
	Embed(context.Context, Profile, []string) (EmbeddingBatch, error)
}
