package companion

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// 将通用图像生成参数转换为服务端要求的字段，并复用统一的图片结果处理。
func (p *CompatibleProvider) siliconImages(ctx context.Context, profile Profile, prompt string, inputs []ImageInput) ([]ImageInput, error) {
	if len(inputs) > 3 {
		return nil, ProviderError("硅基流动图片接口每次最多接收 3 张参考图片，请按所选模型的支持范围上传。")
	}
	size := profile.ImageSize
	if size == "" {
		size = "1024x1024"
	}
	options := map[string]any{"model": profile.Model, "prompt": prompt}
	// Edit models choose their resolution from the reference; other models require image_size.
	if len(inputs) == 0 || (profile.Model != "Qwen/Qwen-Image-Edit" && profile.Model != "Qwen/Qwen-Image-Edit-2509") {
		if size == "auto" {
			return nil, ProviderError("硅基流动图片尺寸请填写 1024x1024 等明确尺寸。")
		}
		options["image_size"] = size
	}
	for i, image := range inputs {
		key := "image"
		if i > 0 {
			key = fmt.Sprintf("image%d", i+1)
		}
		options[key] = "data:" + image.ContentType + ";base64," + image.Data
	}
	body, _ := json.Marshal(options)
	path := profile.apiPath("image")
	if len(inputs) > 0 && profile.Paths["image_edit"] != "" {
		path = profile.Paths["image_edit"]
	}
	ctx = context.WithValue(ctx, protocolHTTPTimeoutKey{}, 180*time.Second)
	raw, err := p.call(ctx, profile, path, "application/json", bytes.NewReader(body), 70<<20)
	if err != nil {
		return nil, err
	}
	var result struct {
		Images []struct {
			URL string `json:"url"`
		} `json:"images"`
	}
	if json.Unmarshal(raw, &result) != nil || len(result.Images) < 1 || len(result.Images) > 4 {
		return nil, ProviderError("硅基流动没有返回 1–4 张有效图片。")
	}
	images := make([]ImageInput, 0, len(result.Images))
	for _, item := range result.Images {
		image, err := resolveOutputImage(ctx, item.URL)
		if err != nil {
			return nil, err
		}
		images = append(images, image)
	}
	return images, nil
}
