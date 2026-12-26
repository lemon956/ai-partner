package companion

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"strings"
	"time"
)

type ModelJobMessage struct {
	Role    string       `json:"role"`
	Content string       `json:"content"`
	Images  []ImageInput `json:"images,omitempty"`
}
type ModelJobInput struct {
	RequestID string            `json:"request_id,omitempty"`
	Text      string            `json:"text,omitempty"`
	Messages  []ModelJobMessage `json:"messages,omitempty"`
	Images    []ImageInput      `json:"images,omitempty"`
	Audio     []byte            `json:"audio,omitempty"`
	AudioName string            `json:"audio_name,omitempty"`
	AudioURL  string            `json:"audio_url,omitempty"`
	Inputs    []string          `json:"inputs,omitempty"`
	Query     string            `json:"query,omitempty"`
	Documents []string          `json:"documents,omitempty"`
}
type ModelJobOutput struct {
	VideoURL    string       `json:"video_url,omitempty"`
	Text        string       `json:"text,omitempty"`
	Images      []ImageInput `json:"images,omitempty"`
	Audio       []byte       `json:"audio,omitempty"`
	ContentType string       `json:"content_type,omitempty"`
	Vectors     [][]float32  `json:"vectors,omitempty"`
	Scores      []float64    `json:"scores,omitempty"`
}
type JobUpdate struct {
	Usage      json.RawMessage `json:"usage,omitempty"`
	mediaUnits map[string]float64
	ID         string         `json:"task_id"`
	State      string         `json:"state"`
	Output     ModelJobOutput `json:"output,omitempty"`
}

// JobProtocol 约定通用异步模型的提交、查询与取消接口，用统一结果描述任务进度。
type JobProtocol interface {
	SubmitJob(context.Context, *CompatibleProvider, Profile, string, ModelJobInput, string) (JobUpdate, error)
	QueryJob(context.Context, *CompatibleProvider, Profile, string) (JobUpdate, error)
	CancelJob(context.Context, *CompatibleProvider, Profile, string) error
}
type genericHTTPJob struct{}

func genericJobAdapter() ProtocolAdapter {
	paths := map[string]string{"chat": "/tasks", "vision": "/tasks", "image": "/tasks", "stt": "/tasks", "tts": "/tasks", "embedding": "/tasks", "rerank": "/tasks", "video": "/tasks", "query": "/tasks/query", "cancel": "/tasks/cancel"}
	a := ProtocolAdapter{Definition: ProtocolDefinition{ID: "generic.http_job", Driver: "generic.http_job", Name: "多模态任务 · JSON 轮询与签名回调", Version: 1, Transport: "http", Framing: "json job / signed callback", ModelField: "model_id", Capabilities: []string{"chat", "vision", "image", "stt", "tts", "embedding", "rerank", "video"}, Invocations: []string{"async_poll", "async_callback"}, InputSources: []string{"inline", "upload", "accessible_url"}, Paths: paths, Description: "将服务方请求和结果映射到统一任务结构；支持持久化、取消、超时和验签回调。"}, LegacyAdapter: "explicit", Jobs: genericHTTPJob{}}
	run := func(ctx context.Context, p *CompatibleProvider, v Profile, in ModelJobInput) (ModelJobOutput, error) {
		task, e := p.createModelJob(ctx, v, in)
		if e != nil {
			return ModelJobOutput{}, e
		}
		return p.waitModelJob(ctx, task.ID)
	}
	a.Chat = func(ctx context.Context, p *CompatibleProvider, v Profile, m []ModelMessage, emit func(ProviderDelta) error) error {
		messages := []ModelJobMessage{}
		for _, item := range m {
			messages = append(messages, ModelJobMessage{Role: item.Role, Content: item.Content, Images: item.Images})
		}
		o, e := run(ctx, p, v, ModelJobInput{Messages: messages})
		if e != nil {
			return e
		}
		return emit(ProviderDelta{Text: o.Text})
	}
	a.Images = func(ctx context.Context, p *CompatibleProvider, v Profile, text string, images []ImageInput) ([]ImageInput, error) {
		o, e := run(ctx, p, v, ModelJobInput{Text: text, Images: images})
		return o.Images, e
	}
	a.Transcribe = func(ctx context.Context, p *CompatibleProvider, v Profile, data []byte, name string) (string, error) {
		url, _ := ctx.Value(remoteAudioContextKey{}).(string)
		o, e := run(ctx, p, v, ModelJobInput{Audio: data, AudioName: name, AudioURL: url})
		return o.Text, e
	}
	a.Speech = func(ctx context.Context, p *CompatibleProvider, v Profile, text string) ([]byte, string, error) {
		o, e := run(ctx, p, v, ModelJobInput{Text: text})
		return o.Audio, o.ContentType, e
	}
	a.Embed = func(ctx context.Context, p *CompatibleProvider, v Profile, in []string) (EmbeddingBatch, error) {
		o, e := run(ctx, p, v, ModelJobInput{Inputs: in})
		dim := 0
		if len(o.Vectors) > 0 {
			dim = len(o.Vectors[0])
		}
		return EmbeddingBatch{Model: v.Model, Version: v.EmbeddingVersion, Dimensions: dim, Vectors: o.Vectors}, e
	}
	a.Rerank = func(ctx context.Context, p *CompatibleProvider, v Profile, q string, docs []string) ([]float64, error) {
		o, e := run(ctx, p, v, ModelJobInput{Query: q, Documents: docs})
		return o.Scores, e
	}
	return a
}
func jobPhaseProfile(v Profile, phase string) Profile {
	v = taskPhaseProfile(v, phase)
	if phase == "cancel" {
		a, _ := v.adapter(v.resolvedOperation.Protocol)
		if a.Definition.Task != nil && a.Definition.Task.Cancel != nil {
			a.Definition.Wire = *a.Definition.Task.Cancel
			v.adapters = map[string]ProtocolAdapter{v.resolvedOperation.Protocol: a}
		}
	}
	return v
}
func genericJobCall(ctx context.Context, p *CompatibleProvider, v Profile, phase, id string, in ModelJobInput, callback string) (JobUpdate, error) {
	v = jobPhaseProfile(v, phase)
	input := map[string]any{"task_id": id, "input": in, "model_id": v.resolvedOperation.Parameters.ModelID, "resource_id": v.resolvedOperation.Parameters.ResourceID, "capability": v.resolvedOperation.Capability, "parameters": v.resolvedOperation.Parameters, "callback_url": callback}
	raw, e := json.Marshal(input)
	if e != nil {
		return JobUpdate{}, ProviderError("任务参数无效")
	}
	if len(raw) > 32<<20 {
		return JobUpdate{}, ProviderError("任务输入超过预算")
	}
	path := v.apiPath(v.resolvedOperation.Capability)
	if phase != "submit" {
		path = v.resolvedOperation.Paths[phase]
		if path == "" {
			path = v.definition().Paths[phase]
		}
	}
	req, e := http.NewRequestWithContext(protocolContext(ctx, v), "POST", v.requestURL(path), bytes.NewReader(raw))
	if e != nil {
		return JobUpdate{}, e
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", id)
	req.Header.Set("X-Api-Request-Id", id)
	p.authorize(req, v)
	res, e := p.do(req)
	if e != nil {
		return JobUpdate{}, requestFailure(ctx, e, "模型任务连接失败，已保留任务状态")
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return JobUpdate{}, modelResponseError(res)
	}
	body, e := io.ReadAll(io.LimitReader(res.Body, (32<<20)+1))
	if e != nil || len(body) > 32<<20 {
		return JobUpdate{}, ProviderError("模型任务响应中断或过大")
	}
	if phase == "cancel" {
		return JobUpdate{ID: id, State: "canceled"}, nil
	}
	var result JobUpdate
	if json.Unmarshal(body, &result) != nil {
		return result, ProviderError("请把任务响应映射为 task_id、state 和 output")
	}
	if result.ID == "" && phase != "submit" {
		result.ID = id
	}
	if result.ID == "" && v.definition().Task != nil && v.definition().Task.IDSource == "caller" {
		result.ID = id
	}
	if phase == "submit" && result.State == "" {
		result.State = "pending"
	}
	if result.ID == "" || len(result.ID) > 4096 || !containsString([]string{"pending", "queued", "running", "succeeded", "failed", "canceled"}, result.State) {
		return result, ProviderError("任务 ID 或状态映射无效")
	}
	if phase != "submit" && result.ID != id {
		return result, ProviderError("任务查询返回其他任务的标识")
	}
	return result, nil
}
func (genericHTTPJob) SubmitJob(ctx context.Context, p *CompatibleProvider, v Profile, id string, in ModelJobInput, callback string) (JobUpdate, error) {
	return genericJobCall(ctx, p, v, "submit", id, in, callback)
}
func (genericHTTPJob) QueryJob(ctx context.Context, p *CompatibleProvider, v Profile, id string) (JobUpdate, error) {
	return genericJobCall(ctx, p, v, "query", id, ModelJobInput{}, "")
}
func (genericHTTPJob) CancelJob(ctx context.Context, p *CompatibleProvider, v Profile, id string) error {
	if v.definition().Task == nil || v.definition().Task.Cancel == nil {
		return nil
	}
	_, e := genericJobCall(ctx, p, v, "cancel", id, ModelJobInput{}, "")
	return e
}

// 根据目标能力检查最终产物类型和内容，防止远程状态成功但下游无法使用结果。
func validateJobOutput(cap string, in ModelJobInput, o ModelJobOutput) error {
	switch cap {
	case "chat", "vision", "stt":
		if !validLength(o.Text, 0, 500000) {
			return ProviderError("任务文本结果过大")
		}
	case "video":
		if e := publicVideoURL(o.VideoURL); e != nil {
			return e
		}
	case "image":
		if len(o.Images) == 0 || len(o.Images) > 4 {
			return ProviderError("任务图片数量无效")
		}
		for _, im := range o.Images {
			if e := validateOutputImage(im); e != nil {
				return e
			}
		}
	case "tts":
		if len(o.Audio) == 0 || len(o.Audio) > maxAudioBytes || !strings.HasPrefix(o.ContentType, "audio/") {
			return ProviderError("任务音频格式或大小无效")
		}
	case "embedding":
		if len(o.Vectors) != len(in.Inputs) || len(o.Vectors) == 0 {
			return ProviderError("任务向量数量不匹配")
		}
		n := len(o.Vectors[0])
		if n == 0 || n > 65536 {
			return ProviderError("任务向量维度无效")
		}
		for _, vec := range o.Vectors {
			if len(vec) != n {
				return ProviderError("任务向量维度不一致")
			}
			for _, v := range vec {
				if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
					return ProviderError("任务向量含非有限值")
				}
			}
		}
	case "rerank":
		if len(o.Scores) != len(in.Documents) {
			return ProviderError("任务重排分值数量不匹配")
		}
		for _, v := range o.Scores {
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
				return ProviderError("任务重排分值无效")
			}
		}
	default:
		return ProviderError("任务能力无效")
	}
	return nil
}
func (p *CompatibleProvider) waitModelJob(ctx context.Context, id string) (ModelJobOutput, error) {
	for {
		task, e := p.advanceModelTask(ctx, id)
		if e != nil {
			return ModelJobOutput{}, e
		}
		switch task.State {
		case "succeeded":
			return task.Output, nil
		case "failed", "canceled", "timed_out":
			return ModelJobOutput{}, ProviderError(task.Error)
		}
		timer := time.NewTimer(time.Duration(task.NextPollMS) * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ModelJobOutput{}, ctx.Err()
		case <-timer.C:
		}
	}
}
