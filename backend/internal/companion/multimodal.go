package companion

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"time"
)

const maxImageBytes = 2 << 20
const maxAudioBytes = 20 << 20

// Original image bytes belong to authenticated conversation data; remote URLs are not accepted.
type ImageInput struct {
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	Data        string `json:"data"`
}

// 对输入图片统一检查媒体类型、数量和编码后的数据，防止无效输入进入模型调用。
func validateImages(images []ImageInput) error {
	if len(images) > 4 {
		return httpError{422, "每轮最多添加 4 张图片。"}
	}
	for _, v := range images {
		if !validLength(v.Name, 0, 120) || len(v.Data) > base64.StdEncoding.EncodedLen(maxImageBytes) {
			return httpError{422, "图片名称过长或超过单张 2 MiB。"}
		}
		data, err := base64.StdEncoding.DecodeString(v.Data)
		if err != nil || len(data) == 0 || len(data) > maxImageBytes {
			return httpError{422, "图片编码无效或超过单张 2 MiB。"}
		}
		mime := http.DetectContentType(data)
		if (mime != "image/png" && mime != "image/jpeg") || mime != v.ContentType {
			return httpError{422, "请使用内容与格式一致的 PNG 或 JPEG 图片。"}
		}
		config, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || config.Width <= 0 || config.Height <= 0 || config.Width > 8192 || config.Height > 8192 || int64(config.Width)*int64(config.Height) > 24000000 {
			return httpError{422, "图片尺寸无效，最多 2400 万像素且单边不超过 8192。"}
		}
	}
	return nil
}

func (m ModelMessage) MarshalJSON() ([]byte, error) {
	var content any = m.Content
	if len(m.Images) > 0 || len(m.Videos) > 0 {
		parts := []any{}
		if m.Content != "" {
			parts = append(parts, map[string]string{"type": "text", "text": m.Content})
		}
		for _, image := range m.Images {
			parts = append(parts, map[string]any{"type": "image_url", "image_url": map[string]string{"url": "data:" + image.ContentType + ";base64," + image.Data}})
		}
		for _, v := range m.Videos {
			parts = append(parts, map[string]any{"type": "video_url", "video_url": map[string]any{"url": "data:" + v.ContentType + ";base64," + v.Data, "fps": 1}})
		}
		content = parts
	}
	return json.Marshal(map[string]any{"role": m.Role, "content": content})
}

func (p *CompatibleProvider) modelSecret(profile Profile) string {
	if profile.APIKeyEnv == "" {
		return ""
	}
	key := os.Getenv(profile.APIKeyEnv)
	if p.ResolveSecret != nil {
		key = p.ResolveSecret(profile.APIKeyEnv)
	}
	return key
}

// 按当前端点要求附加认证信息，调用方只负责构造业务请求。
func (p *CompatibleProvider) authorize(request *http.Request, profile Profile) {
	profile.applyConnectionHeaders(request)
	if profile.auth != nil {
		a := profile.auth
		if a.Type == "none" {
			return
		}
		key := p.modelSecret(profile)
		if key != "" {
			key = a.Prefix + key
			if a.Type == "bearer" {
				request.Header.Set("Authorization", "Bearer "+key)
			} else if a.Type == "query_api_key" {
				q := request.URL.Query()
				q.Set(a.Name, key)
				request.URL.RawQuery = q.Encode()
			} else if a.Type == "header_api_key" {
				request.Header.Set(a.Header, key)
			}
		}
		return
	}
	key := p.modelSecret(profile)
	if profile.APIKeyEnv != "" && key != "" {
		switch profile.Adapter {
		case "volcengine_asr", "volcengine_tts":
			request.Header.Set("X-Api-Key", key)
		case "azure_speech":
			request.Header.Set("Ocp-Apim-Subscription-Key", key)
		case "elevenlabs":
			request.Header.Set("xi-api-key", key)
		default:
			request.Header.Set("Authorization", "Bearer "+key)
		}
	}
}

type protocolHTTPTimeoutKey struct{}

// 统一处理模型 HTTP 请求的超时、取消与网络响应，具体协议再负责解码业务字段。
func (p *CompatibleProvider) do(request *http.Request) (*http.Response, error) {
	client := *p.Client
	if timeout, ok := request.Context().Value(protocolHTTPTimeoutKey{}).(time.Duration); ok {
		client.Timeout = timeout
	}
	// Custom API key headers must never follow a redirect to another service.
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	rules, err := p.prepareProtocolRequest(request)
	if err != nil {
		return nil, err
	}
	response, err := client.Do(request)
	if a, ok := request.Context().Value(routeAttemptKey{}).(*routeAttempt); ok {
		if err != nil {
			a.status.Store(-1)
		} else {
			a.status.Store(int32(response.StatusCode))
		}
	}
	if err != nil {
		return nil, err
	}
	return normalizeProtocolResponse(response, rules)
}

func (p *CompatibleProvider) call(ctx context.Context, profile Profile, path, contentType string, body io.Reader, limit int64) ([]byte, error) {
	return p.callHeaders(ctx, profile, path, contentType, body, nil, limit)
}

func (p *CompatibleProvider) callHeaders(ctx context.Context, profile Profile, path, contentType string, body io.Reader, headers map[string]string, limit int64) (result []byte, resultErr error) {
	meter := p.meter(ctx, profile)
	defer func() { meter.err = resultErr; meter.finish() }()
	if profile.BaseURL == "" || profile.missingModelIdentifier() {
		return nil, ProviderError("请先配置该能力的接口地址和模型标识。")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, profile.requestURL(path), body)
	if err != nil {
		return nil, ProviderError("模型接口地址无效。")
	}
	request.Header.Set("Content-Type", contentType)
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	p.authorize(request, profile)
	response, err := p.do(request)
	if err != nil {
		return nil, requestFailure(ctx, err, "无法连接模型接口或请求超时。")
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, modelResponseError(response)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, ProviderError("模型响应中断或超过大小上限。")
	}
	meter.observe(data)
	return data, nil
}

func (p *CompatibleProvider) legacyTranscribe(ctx context.Context, profile Profile, audio []byte, filename string) (string, error) {
	if err := requireAdapter(profile, "stt"); err != nil {
		return "", err
	}
	if profile.Adapter == "volcengine_asr" {
		return p.volcTranscribe(ctx, profile, audio, filename)
	}
	if profile.Adapter == "azure_speech" {
		return p.azureTranscribe(ctx, profile, audio)
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	_ = writer.WriteField("model", profile.Model)
	if profile.Adapter != "siliconflow" {
		_ = writer.WriteField("response_format", "json")
	}
	if profile.Language != "" && profile.Adapter != "siliconflow" {
		_ = writer.WriteField("language", profile.Language)
	}
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return "", ProviderError("录音文件无法读取。")
	}
	_, _ = part.Write(audio)
	_ = writer.Close()
	data, err := p.call(ctx, profile, profile.apiPath("stt"), writer.FormDataContentType(), &body, 256<<10)
	if err != nil {
		return "", err
	}
	var result struct {
		Text *string `json:"text"`
	}
	if json.Unmarshal(data, &result) != nil || result.Text == nil || !validLength(strings.TrimSpace(*result.Text), 0, 12000) {
		return "", ProviderError("识别接口没有返回有效文字，或转写超过 12000 个字符。")
	}
	return strings.TrimSpace(*result.Text), nil
}

func (p *CompatibleProvider) legacySynthesize(ctx context.Context, profile Profile, text string) ([]byte, string, error) {
	if err := requireAdapter(profile, "tts"); err != nil {
		return nil, "", err
	}
	format := profile.ResponseFormat
	if format == "" {
		format = "mp3"
	}
	var data []byte
	var err error
	switch profile.Adapter {
	case "volcengine_tts":
		data, err = p.volcSynthesize(ctx, profile, text, format)
	case "azure_speech":
		data, err = p.azureSynthesize(ctx, profile, text, format)
	case "elevenlabs":
		data, err = p.elevenSynthesize(ctx, profile, text, format)
	default:
		body, _ := json.Marshal(map[string]string{"model": profile.Model, "input": text, "voice": profile.Voice, "response_format": format})
		data, err = p.call(ctx, profile, profile.apiPath("tts"), "application/json", bytes.NewReader(body), maxAudioBytes)
	}
	if err != nil {
		return nil, "", err
	}
	mime := "audio/mpeg"
	valid := bytes.HasPrefix(data, []byte("ID3")) || (len(data) > 1 && data[0] == 0xff && data[1]&0xe0 == 0xe0)
	if format == "wav" {
		mime = "audio/wav"
		valid = len(data) > 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WAVE"
	}
	if !valid {
		return nil, "", ProviderError("合成接口没有返回所选格式的音频。")
	}
	return data, mime, nil
}

func (p *CompatibleProvider) legacyEmbed(ctx context.Context, profile Profile, texts []string) (EmbeddingBatch, error) {
	if err := requireAdapter(profile, "embedding"); err != nil {
		return EmbeddingBatch{}, err
	}
	if profile.Adapter == "volcengine_ark" {
		batch, err := p.volcEmbed(ctx, profile, texts)
		if err != nil {
			return EmbeddingBatch{}, err
		}
		return validateEmbeddingBatch(batch, len(texts), profile.EmbeddingDimensions)
	}
	options := map[string]any{"model": profile.Model, "input": texts, "encoding_format": "float"}
	if profile.EmbeddingDimensions > 0 {
		options["dimensions"] = profile.EmbeddingDimensions
	}
	body, _ := json.Marshal(options)
	data, err := p.call(ctx, profile, profile.apiPath("embedding"), "application/json", bytes.NewReader(body), 2<<20)
	if err != nil {
		return EmbeddingBatch{}, err
	}
	var result struct {
		Data []struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if json.Unmarshal(data, &result) != nil || len(result.Data) != len(texts) || len(result.Data) == 0 {
		return EmbeddingBatch{}, ProviderError("向量接口返回了无效结果。")
	}
	batch := EmbeddingBatch{Model: profile.Model, Dimensions: len(result.Data[0].Embedding), Vectors: make([][]float32, len(texts))}
	for _, item := range result.Data {
		if item.Index < 0 || item.Index >= len(texts) || batch.Vectors[item.Index] != nil || len(item.Embedding) == 0 || len(item.Embedding) != batch.Dimensions {
			return EmbeddingBatch{}, ProviderError("向量维度或序号无效。")
		}
		batch.Vectors[item.Index] = item.Embedding
	}
	return validateEmbeddingBatch(batch, len(texts), profile.EmbeddingDimensions)
}

// Reject unusable vectors at the adapter boundary, before diagnostics or RAG
// can mistake a protocol response for a valid embedding.
// 核对向量数量和维度，防止向量与提交文本的顺序关系在批处理时被破坏。
func validateEmbeddingBatch(batch EmbeddingBatch, count, requestedDimensions int) (EmbeddingBatch, error) {
	if count == 0 || len(batch.Vectors) != count || batch.Dimensions <= 0 || batch.Dimensions > 65536 || (requestedDimensions > 0 && requestedDimensions != batch.Dimensions) {
		return EmbeddingBatch{}, ProviderError("向量数量或维度与模型配置不一致。")
	}
	for _, vector := range batch.Vectors {
		if len(vector) != batch.Dimensions {
			return EmbeddingBatch{}, ProviderError("向量维度不一致。")
		}
		var norm float64
		for _, value := range vector {
			if !finite(float64(value)) {
				return EmbeddingBatch{}, ProviderError("向量包含无效数值。")
			}
			norm += float64(value) * float64(value)
		}
		if norm == 0 {
			return EmbeddingBatch{}, ProviderError("向量接口返回了全零向量，请检查模型。")
		}
	}
	return batch, nil
}
