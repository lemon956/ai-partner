package companion

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const maxOutputImageBytes = 12 << 20

// ProviderDelta 描述模型一次增量，有可能只包含媒体而没有正文，消费端需分别处理。
type ProviderDelta struct {
	avatarActions []avatarAction
	Audio         *ReplyAudio
	Text          string
	Images        []ImageInput
}
type MultimodalChatProvider interface {
	StreamMultimodal(context.Context, Profile, []ModelMessage, func(ProviderDelta) error) error
}

func validateOutputImage(v ImageInput) error {
	if len(v.Data) > base64.StdEncoding.EncodedLen(maxOutputImageBytes) {
		return ProviderError("返回图片超过 12 MiB")
	}
	raw, e := base64.StdEncoding.DecodeString(v.Data)
	if e != nil || len(raw) == 0 {
		return ProviderError("返回图片编码无效")
	}
	actual := http.DetectContentType(raw)
	if (actual != "image/png" && actual != "image/jpeg") || actual != v.ContentType {
		return ProviderError("返回图片须为有效 PNG/JPEG")
	}
	size, _, e := image.DecodeConfig(bytes.NewReader(raw))
	if e != nil || size.Width < 1 || size.Height < 1 || size.Width > 8192 || size.Height > 8192 || int64(size.Width)*int64(size.Height) > 24000000 {
		return ProviderError("返回图片超过尺寸限制")
	}
	return nil
}

// Never forward model API credentials to image URLs returned by an upstream service.
// 把远程地址或内嵌图片转换为可保存的输出，统一检查类型和大小。
func resolveOutputImage(ctx context.Context, value string) (ImageInput, error) {
	var data []byte
	mime := ""
	if strings.HasPrefix(value, "data:") {
		header, raw, ok := strings.Cut(value, ",")
		if !ok || !strings.HasSuffix(header, ";base64") {
			return ImageInput{}, ProviderError("图片 data URL 无效")
		}
		mime = strings.TrimSuffix(strings.TrimPrefix(header, "data:"), ";base64")
		v := ImageInput{Name: "assistant-image", ContentType: mime, Data: raw}
		return v, validateOutputImage(v)
	}
	u, e := url.Parse(value)
	if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return ImageInput{}, ProviderError("图片链接须为不含登录信息的公网 HTTPS 地址")
	}
	client := &http.Client{Timeout: 20 * time.Second, Transport: &http.Transport{DialContext: publicDialContext, TLSHandshakeTimeout: 8 * time.Second, ResponseHeaderTimeout: 15 * time.Second}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	req, e := http.NewRequestWithContext(ctx, "GET", u.String(), nil)
	if e != nil {
		return ImageInput{}, e
	}
	res, e := client.Do(req)
	if e != nil {
		return ImageInput{}, ProviderError("返回图片无法安全下载；可让提供商返回 base64 图片")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return ImageInput{}, ProviderError("返回图片下载失败")
	}
	data, e = io.ReadAll(io.LimitReader(res.Body, maxOutputImageBytes+1))
	if e != nil || len(data) > maxOutputImageBytes {
		return ImageInput{}, ProviderError("图片下载中断或超过 12 MiB")
	}
	mime = http.DetectContentType(data)
	v := ImageInput{Name: "assistant-image", ContentType: mime, Data: base64.StdEncoding.EncodeToString(data)}
	return v, validateOutputImage(v)
}
func (p *CompatibleProvider) legacyGenerateImages(ctx context.Context, profile Profile, prompt string, inputs []ImageInput) ([]ImageInput, error) {
	if err := requireAdapter(profile, "image"); err != nil {
		return nil, err
	}
	if profile.Adapter == "volcengine_ark" {
		return p.volcImages(ctx, profile, prompt, inputs)
	}
	if profile.Adapter == "siliconflow" {
		return p.siliconImages(ctx, profile, prompt, inputs)
	}
	var body io.Reader
	contentType := "application/json"
	path := profile.apiPath("image")
	if len(inputs) > 0 {
		path = profile.apiPath("image_edit")
		var buffer bytes.Buffer
		writer := multipart.NewWriter(&buffer)
		_ = writer.WriteField("model", profile.Model)
		_ = writer.WriteField("prompt", prompt)
		_ = writer.WriteField("n", "1")
		_ = writer.WriteField("size", profile.ImageSize)
		for i, input := range inputs {
			part, e := writer.CreateFormFile(map[bool]string{true: "image", false: "image[]"}[len(inputs) == 1], fmt.Sprintf("input-%d.%s", i, map[string]string{"image/png": "png", "image/jpeg": "jpg"}[input.ContentType]))
			if e != nil {
				return nil, e
			}
			raw, e := base64.StdEncoding.DecodeString(input.Data)
			if e != nil {
				return nil, e
			}
			_, _ = part.Write(raw)
		}
		_ = writer.Close()
		contentType = writer.FormDataContentType()
		body = &buffer
	} else {
		raw, _ := json.Marshal(map[string]any{"model": profile.Model, "prompt": prompt, "n": 1, "size": profile.ImageSize})
		body = bytes.NewReader(raw)
	}
	ctx = context.WithValue(ctx, protocolHTTPTimeoutKey{}, 180*time.Second)
	raw, e := p.call(ctx, profile, path, contentType, body, 70<<20)
	if e != nil {
		return nil, e
	}
	return decodeGeneratedImages(ctx, raw)
}

func decodeGeneratedImages(ctx context.Context, raw []byte) ([]ImageInput, error) {
	var result struct {
		Data []struct {
			B64 string `json:"b64_json"`
			URL string `json:"url"`
		}
	}
	if json.Unmarshal(raw, &result) != nil || len(result.Data) < 1 || len(result.Data) > 4 {
		return nil, ProviderError("生图接口没有返回 1–4 张图片")
	}
	images := []ImageInput{}
	for _, item := range result.Data {
		link := item.URL
		if item.B64 != "" {
			link = "data:" + http.DetectContentType(decodeImagePrefix(item.B64)) + ";base64," + item.B64
		}
		v, e := resolveOutputImage(ctx, link)
		if e != nil {
			return nil, e
		}
		images = append(images, v)
	}
	return images, nil
}
func decodeImagePrefix(raw string) []byte {
	if len(raw) > 256 {
		raw = raw[:256]
	}
	v, _ := base64.StdEncoding.DecodeString(raw)
	return v
}

// SaveAssistantImages 按助手消息保存当前累计的图片，保证刷新会话后仍能查看已生成的内容。
func (s *Store) SaveAssistantImages(ctx context.Context, id string, images []ImageInput) error {
	if len(images) > 4 {
		return ProviderError("助手每轮最多返回 4 张图片")
	}
	for _, v := range images {
		if e := validateOutputImage(v); e != nil {
			return e
		}
	}
	_, err := s.db.ExecContext(ctx, `UPDATE messages SET images=$2 WHERE id=$1 AND role='assistant' AND status='streaming'`, id, string(mustJSON(images)))
	return err
}
