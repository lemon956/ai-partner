package companion

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// generic.http_json uses a documented normalized document and configurable mappings.
// No hostname, model name, resource identifier or provider-specific field is assumed.
// 从统一操作参数构造 JSON 请求，把供应商的字段差异交给协议转换层处理。
func genericJSONCall(ctx context.Context, p *CompatibleProvider, v Profile, input map[string]any, emit func(map[string]any) error) (resultErr error) {
	meter := p.meter(ctx, v)
	defer func() { meter.err = resultErr; meter.finish() }()
	input["model_id"] = v.resolvedOperation.Parameters.ModelID
	input["resource_id"] = v.resolvedOperation.Parameters.ResourceID
	input["parameters"] = v.resolvedOperation.Parameters
	input["stream"] = v.resolvedOperation.Invocation == "server_stream"
	raw, _ := json.Marshal(input)
	path := v.apiPath(v.resolvedOperation.Capability)
	if path == "" {
		path = v.apiPath("chat")
	}
	request, err := http.NewRequestWithContext(ctx, "POST", v.requestURL(path), bytes.NewReader(raw))
	if err != nil {
		return ProviderError("协议请求地址无效")
	}
	request.Header.Set("Content-Type", "application/json")
	p.authorize(request, v)
	response, err := p.do(request)
	if err != nil {
		return requestFailure(ctx, err, "运营商接口连接失败")
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return modelResponseError(response)
	}
	consume := func(raw []byte, mapped bool) error {
		if !mapped {
			var e error
			raw, e = transformJSON(raw, v.definition().Wire.Response, nil)
			if e != nil {
				return e
			}
		}
		var result map[string]any
		if json.Unmarshal(raw, &result) != nil {
			return ProviderError("兼容响应不是有效 JSON 对象")
		}
		meter.observe(raw)
		return emit(result)
	}
	if v.resolvedOperation.Invocation != "server_stream" {
		raw, err := io.ReadAll(io.LimitReader(response.Body, (32<<20)+1))
		if err != nil || len(raw) > 32<<20 {
			return ProviderError("兼容响应中断或过大")
		}
		return consume(raw, true)
	}
	format := v.definition().Wire.StreamFormat
	if format == "" {
		format = "sse"
	}
	scanner := bufio.NewScanner(response.Body)
	scanner.Buffer(make([]byte, 4096), 16<<20)
	frame := []string{}
	done := false
	dispatch := func() error {
		if len(frame) == 0 {
			return nil
		}
		raw := strings.Join(frame, "\n")
		frame = nil
		markers := v.definition().Wire.DoneMarkers
		if len(markers) == 0 {
			markers = []string{"[DONE]"}
		}
		if containsString(markers, raw) {
			done = true
			return nil
		}
		var value map[string]any
		mapped, err := transformJSON([]byte(raw), v.definition().Wire.Response, nil)
		if err != nil {
			return err
		}
		if json.Unmarshal(mapped, &value) != nil {
			return ProviderError("兼容事件无效")
		}
		if value["done"] == true {
			done = true
		}
		return consume(mapped, true)
	}
	for scanner.Scan() {
		line := scanner.Text()
		if format == "ndjson" {
			if strings.TrimSpace(line) != "" {
				frame = []string{line}
				if err = dispatch(); err != nil {
					return err
				}
			}
		} else if line == "" {
			if err = dispatch(); err != nil {
				return err
			}
		} else if strings.HasPrefix(line, "data:") {
			frame = append(frame, strings.TrimSpace(strings.TrimPrefix(line, "data:")))
		}
		if done {
			return nil
		}
	}
	if err = dispatch(); err != nil {
		return err
	}
	if scanner.Err() != nil || !done {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return ProviderError("兼容事件流缺少声明的结束标识")
	}
	return nil
}

type normalizedModelCall func(context.Context, *CompatibleProvider, Profile, map[string]any, func(map[string]any) error) error

func genericJSONAdapter() ProtocolAdapter {
	return normalizedProtocolAdapter(ProtocolDefinition{ID: "generic.http_json", Driver: "generic.http_json", Name: "多能力接入 · 通用 HTTP JSON", Version: 1, Transport: "http", Framing: "json / sse / ndjson", Capabilities: []string{"chat", "vision", "image", "stt", "tts", "embedding", "rerank"}, Invocations: []string{"request_response", "server_stream"}, CapabilityInvocations: map[string][]string{"image": {"request_response"}, "stt": {"request_response"}, "tts": {"request_response"}, "embedding": {"request_response"}, "rerank": {"request_response"}}, Paths: map[string]string{"chat": "/", "vision": "/", "image": "/", "stt": "/", "tts": "/", "embedding": "/", "rerank": "/"}}, genericJSONCall)
}

// 为多项能力复用相同的网络调用过程，输入编码和输出校验则按具体能力区分。
func normalizedProtocolAdapter(definition ProtocolDefinition, call normalizedModelCall) ProtocolAdapter {
	a := ProtocolAdapter{Definition: definition, LegacyAdapter: "explicit"}
	a.Chat = func(ctx context.Context, p *CompatibleProvider, v Profile, m []ModelMessage, emit func(ProviderDelta) error) error {
		return call(ctx, p, v, map[string]any{"messages": m}, func(out map[string]any) error {
			text, textPresent := out["text"].(string)
			delta := ProviderDelta{Text: text}
			if images, ok := out["images"]; ok {
				raw, _ := json.Marshal(images)
				if json.Unmarshal(raw, &delta.Images) != nil || len(delta.Images) > 4 {
					return ProviderError("图片回复结构无效或超过4张")
				}
				for _, im := range delta.Images {
					if e := validateOutputImage(im); e != nil {
						return e
					}
				}
			}
			if audio, ok := out["audio"]; ok {
				raw, _ := json.Marshal(audio)
				var part struct {
					Data           string `json:"data"`
					ContentType    string `json:"content_type"`
					Name           string `json:"name"`
					TranscriptOnly bool   `json:"transcript_only"`
				}
				if json.Unmarshal(raw, &part) != nil {
					return ProviderError("音频回复结构无效")
				}
				data, e := base64.StdEncoding.DecodeString(part.Data)
				if e != nil {
					return ProviderError("音频回复编码无效")
				}
				if e = validateReplyAudio(data, part.ContentType); e != nil {
					return e
				}
				delta.Audio = &ReplyAudio{Data: data, ContentType: part.ContentType, Name: part.Name, TranscriptOnly: part.TranscriptOnly}
			}
			if !textPresent && len(delta.Images) == 0 && delta.Audio == nil {
				if out["done"] == true {
					return nil
				}
				return ProviderError("请将模型回复映射到 /text、/images 或 /audio")
			}
			return emit(delta)
		})
	}
	a.Transcribe = func(ctx context.Context, p *CompatibleProvider, v Profile, data []byte, name string) (string, error) {
		text := ""
		err := call(ctx, p, v, map[string]any{"audio": map[string]any{"data": base64.StdEncoding.EncodeToString(data), "name": name}}, func(out map[string]any) error {
			value, ok := out["text"].(string)
			if !ok {
				return ProviderError("请将转写响应映射到 /text")
			}
			text = value
			return nil
		})
		return text, err
	}
	a.Speech = func(ctx context.Context, p *CompatibleProvider, v Profile, text string) ([]byte, string, error) {
		var data []byte
		var mime string
		err := call(ctx, p, v, map[string]any{"text": text, "voice_id": v.Voice}, func(out map[string]any) error {
			raw, _ := json.Marshal(out["audio"])
			var audio struct {
				Data        string `json:"data"`
				ContentType string `json:"content_type"`
			}
			if json.Unmarshal(raw, &audio) != nil || !strings.HasPrefix(audio.ContentType, "audio/") {
				return ProviderError("请将合成响应映射到 /audio/data 与 /audio/content_type")
			}
			var err error
			data, err = base64.StdEncoding.DecodeString(audio.Data)
			mime = audio.ContentType
			if err != nil || len(data) == 0 || len(data) > maxAudioBytes {
				return ProviderError("合成音频编码无效或超过大小上限")
			}
			return nil
		})
		return data, mime, err
	}
	a.Images = func(ctx context.Context, p *CompatibleProvider, v Profile, text string, images []ImageInput) ([]ImageInput, error) {
		var result []ImageInput
		err := call(ctx, p, v, map[string]any{"text": text, "images": images}, func(out map[string]any) error {
			raw, _ := json.Marshal(out["images"])
			if json.Unmarshal(raw, &result) != nil || len(result) == 0 || len(result) > 4 {
				return ProviderError("请将图片响应映射到 /images")
			}
			for _, im := range result {
				if err := validateOutputImage(im); err != nil {
					return err
				}
			}
			return nil
		})
		return result, err
	}
	a.Embed = func(ctx context.Context, p *CompatibleProvider, v Profile, text []string) (EmbeddingBatch, error) {
		var batch EmbeddingBatch
		err := call(ctx, p, v, map[string]any{"inputs": text}, func(out map[string]any) error {
			raw, _ := json.Marshal(out["vectors"])
			if json.Unmarshal(raw, &batch.Vectors) != nil || len(batch.Vectors) == 0 {
				return ProviderError("请将向量响应映射到 /vectors")
			}
			batch.Dimensions = len(batch.Vectors[0])
			var err error
			batch, err = validateEmbeddingBatch(batch, len(text), v.EmbeddingDimensions)
			return err
		})
		return batch, err
	}
	a.Rerank = func(ctx context.Context, p *CompatibleProvider, v Profile, q string, docs []string) ([]float64, error) {
		var scores []float64
		err := call(ctx, p, v, map[string]any{"query": q, "documents": docs}, func(out map[string]any) error {
			raw, _ := json.Marshal(out["scores"])
			if json.Unmarshal(raw, &scores) != nil || len(scores) != len(docs) {
				return ProviderError("请将重排响应映射到 /scores，按输入文档顺序返回")
			}
			for _, score := range scores {
				if !finite(score) || score < 0 || score > 1 {
					return ProviderError("归一化重排分值须为 0–1")
				}
			}
			return nil
		})
		return scores, err
	}
	return a
}
