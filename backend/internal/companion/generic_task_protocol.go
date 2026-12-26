package companion

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

type genericTaskProtocol struct{}

// 提交与查询可能使用不同路径和请求方法，分阶段派生配置以免互相覆盖。
func taskPhaseProfile(v Profile, phase string) Profile {
	a, _ := v.adapter(v.resolvedOperation.Protocol)
	wire := a.Definition.Wire
	if spec := a.Definition.Task; spec != nil {
		extra := spec.Submit
		if phase == "query" {
			extra = spec.Query
		}
		first, _ := json.Marshal(wire)
		second, _ := json.Marshal(extra)
		var base, patch map[string]any
		_ = json.Unmarshal(first, &base)
		_ = json.Unmarshal(second, &patch)
		raw, _ := json.Marshal(mergeJSONObject(base, patch))
		_ = json.Unmarshal(raw, &wire)
	}
	a.Definition.Wire = wire
	v.adapters = map[string]ProtocolAdapter{v.resolvedOperation.Protocol: a}
	return v
}
func genericTaskCall(ctx context.Context, p *CompatibleProvider, v Profile, id, url, phase string) (map[string]json.RawMessage, error) {
	v = taskPhaseProfile(v, phase)
	ctx = protocolContext(ctx, v)
	format, _ := ctx.Value(audioFormatContextKey{}).(string)
	input := map[string]any{"task_id": id, "audio_url": url, "audio_format": format, "model_id": v.resolvedOperation.Parameters.ModelID, "resource_id": v.resolvedOperation.Parameters.ResourceID, "parameters": v.resolvedOperation.Parameters}
	raw, _ := json.Marshal(input)
	path := v.apiPath("stt")
	if phase == "query" {
		path = v.definition().Paths["query"]
	}
	request, err := http.NewRequestWithContext(ctx, "POST", v.requestURL(path), bytes.NewReader(raw))
	if err != nil {
		return nil, ProviderError("任务接口地址无效")
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Api-Request-Id", id)
	p.authorize(request, v)
	response, err := p.do(request)
	if err != nil {
		var known ProviderError
		if errors.As(err, &known) {
			return nil, err
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, retryableModelTaskError("任务接口连接暂时失败")
	}
	defer response.Body.Close()
	if response.StatusCode == 429 || response.StatusCode >= 500 {
		return nil, retryableModelTaskError("任务服务暂时不可用，将保留已提交任务状态")
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, modelResponseError(response)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, (1<<20)+1))
	if err != nil || len(body) > 1<<20 {
		return nil, ProviderError("任务响应中断或过大")
	}
	var result map[string]json.RawMessage
	if json.Unmarshal(body, &result) != nil {
		return nil, ProviderError("请将任务响应映射为 JSON 对象")
	}
	return result, nil
}

// Submit 发起一次远程任务并提取后续查询必需的标识。
func (genericTaskProtocol) Submit(ctx context.Context, p *CompatibleProvider, v Profile, id, url string) (string, error) {
	result, err := genericTaskCall(ctx, p, v, id, url, "submit")
	callerID := v.definition().Task != nil && v.definition().Task.IDSource == "caller"
	if err != nil {
		if !callerID {
			return "", ProviderError("任务提交结果未确认，尚未取得远端任务 ID；请向运营商核对，框架不会盲目重复提交")
		}
		return "", err
	}
	var remote string
	_ = json.Unmarshal(result["task_id"], &remote)
	if remote == "" && callerID {
		remote = id
	}
	if remote == "" || len(remote) > 4096 {
		return "", ProviderError("请将服务端任务 ID 映射到 /task_id，或声明任务使用 caller ID")
	}
	return remote, nil
}

// Query 用已有任务标识获取进展，轮询过程不能再次提交原始工作。
func (genericTaskProtocol) Query(ctx context.Context, p *CompatibleProvider, v Profile, id string) (string, bool, error) {
	result, err := genericTaskCall(ctx, p, v, id, "", "query")
	if err != nil {
		return "", false, err
	}
	var state, text string
	_ = json.Unmarshal(result["state"], &state)
	_ = json.Unmarshal(result["text"], &text)
	switch state {
	case "pending", "queued", "running":
		return "", false, nil
	case "succeeded":
		if meter, _ := ctx.Value(taskMetricsKey{}).(*usageMeter); meter != nil {
			meter.observe(mustJSON(result))
		}
		return text, true, nil
	case "failed", "canceled":
		return "", false, ProviderError("运营商报告任务失败或已取消，请核对输入与该兼容配置")
	}
	return "", false, ProviderError("请将任务状态映射为 pending、running、succeeded、failed 或 canceled")
}
func genericTaskAdapter() ProtocolAdapter {
	a := ProtocolAdapter{Definition: ProtocolDefinition{ID: "generic.http_task", Driver: "generic.http_task", Name: "录音转文字 · 异步任务 · 通用 JSON", Version: 1, Transport: "http", Framing: "json tasks", Capabilities: []string{"stt"}, Invocations: []string{"async_poll"}, InputSources: []string{"accessible_url"}, Paths: map[string]string{"stt": "/tasks", "query": "/tasks/query"}}, Tasks: genericTaskProtocol{}, LegacyAdapter: "explicit"}
	a.Transcribe = func(ctx context.Context, p *CompatibleProvider, v Profile, data []byte, name string) (string, error) {
		if p.TaskStore == nil {
			return "", ProviderError("异步任务需要持久化任务存储")
		}
		source, _ := ctx.Value(remoteAudioContextKey{}).(string)
		task, err := p.createModelTask(ctx, v, source, data, name)
		if err != nil {
			return "", err
		}
		return p.waitModelTask(ctx, task.ID)
	}
	return a
}
