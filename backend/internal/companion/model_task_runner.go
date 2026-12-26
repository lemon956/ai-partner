package companion

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type ModelTaskProgress struct {
	ID    string `json:"id"`
	State string `json:"state"`
	Text  string `json:"text,omitempty"`
}

// PollingProtocol 提交一次任务，后续用远端标识查询进度。调度、超时与取消交给上层统一控制。
type PollingProtocol interface {
	Submit(context.Context, *CompatibleProvider, Profile, string, string) (string, error)
	Query(context.Context, *CompatibleProvider, Profile, string) (string, bool, error)
}
type standardASRTaskProtocol struct{}
type retryableModelTaskError string

func (e retryableModelTaskError) Error() string { return string(e) }
func standardTaskResponseError(profile Profile, response *http.Response, secret string) error {
	err := volcASRError(profile, response, secret)
	if response.StatusCode == 429 || response.StatusCode >= 500 || strings.HasPrefix(response.Header.Get("X-Api-Status-Code"), "550") {
		return retryableModelTaskError(err.Error())
	}
	return err
}

func (standardASRTaskProtocol) Submit(ctx context.Context, p *CompatibleProvider, profile Profile, id, audioURL string) (string, error) {
	format, _ := ctx.Value(audioFormatContextKey{}).(string)
	if format == "" {
		format = profile.resolvedOperation.Media.Container
	}
	if format == "" {
		format = "wav"
	}
	audio := map[string]string{"url": audioURL, "format": format}
	if format == "ogg" {
		audio["codec"] = "opus"
	}
	if profile.Language != "" {
		audio["language"] = profile.Language
	}
	body, _ := json.Marshal(map[string]any{"audio": audio, "request": map[string]any{"model_name": "bigmodel", "enable_itn": true, "enable_punc": true}})
	response, err := standardASRRequest(ctx, p, profile, profile.apiPath("stt"), id, body)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	status := response.Header.Get("X-Api-Status-Code")
	if response.StatusCode != 200 || status != "20000000" {
		return "", standardTaskResponseError(profile, response, p.modelSecret(profile))
	}
	return id, nil
}
func (standardASRTaskProtocol) Query(ctx context.Context, p *CompatibleProvider, profile Profile, id string) (string, bool, error) {
	path := profile.resolvedOperation.Paths["query"]
	if path == "" {
		path = profile.definition().Paths["query"]
	}
	response, err := standardASRRequest(ctx, p, profile, path, id, []byte("{}"))
	if err != nil {
		return "", false, err
	}
	defer response.Body.Close()
	status := response.Header.Get("X-Api-Status-Code")
	if response.StatusCode == 200 && (status == "20000001" || status == "20000002") {
		return "", false, nil
	}
	if response.StatusCode != 200 || status != "20000000" {
		return "", false, standardTaskResponseError(profile, response, p.modelSecret(profile))
	}
	raw, err := io.ReadAll(io.LimitReader(response.Body, (256<<10)+1))
	if err != nil || len(raw) > 256<<10 {
		return "", false, ProviderError("异步识别结果中断或过大")
	}
	var result struct {
		Result struct {
			Text *string `json:"text"`
		} `json:"result"`
	}
	if json.Unmarshal(raw, &result) != nil || result.Result.Text == nil || !validLength(*result.Result.Text, 0, 12000) {
		return "", false, ProviderError("异步识别结果缺少有效文本")
	}
	if meter, _ := ctx.Value(taskMetricsKey{}).(*usageMeter); meter != nil {
		meter.observe(raw)
	}
	return strings.TrimSpace(*result.Result.Text), true, nil
}
func standardASRRequest(ctx context.Context, p *CompatibleProvider, profile Profile, path, id string, body []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, profile.requestURL(path), bytes.NewReader(body))
	if err != nil {
		return nil, ProviderError("异步识别地址无效")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Api-Resource-Id", profile.Model)
	req.Header.Set("X-Api-Request-Id", id)
	req.Header.Set("X-Api-Sequence", "-1")
	p.authorize(req, profile)
	response, err := p.do(req)
	if err != nil {
		var known ProviderError
		if errors.As(err, &known) {
			return nil, err
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, retryableModelTaskError("异步识别连接暂时失败，将按已保存任务标识继续核对")
	}
	return response, nil
}

// The runner owns waiting and cancellation. The protocol only implements wire semantics.
// 按模型执行模式启动轮询任务，把异步供应商接口衔接到需要等待最终结果的业务流程。
func runPollingTask(ctx context.Context, p *CompatibleProvider, profile Profile, protocol PollingProtocol, id, audioURL string) (string, error) {
	if _, err := protocol.Submit(ctx, p, profile, id, audioURL); err != nil {
		return "", err
	}
	interval := time.Second
	if n := profile.resolvedOperation.Execution.PollIntervalMS; n > 0 {
		interval = time.Duration(n) * time.Millisecond
	}
	maxInterval := 5 * time.Second
	if n := profile.resolvedOperation.Execution.MaxPollIntervalMS; n > 0 {
		maxInterval = time.Duration(n) * time.Millisecond
	}
	for {
		text, done, err := protocol.Query(ctx, p, profile, id)
		if err != nil || done {
			return text, err
		}
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return "", ctx.Err()
		case <-timer.C:
		}
		if interval < maxInterval {
			interval = min(interval*2, maxInterval)
		}
	}
}
func (p *CompatibleProvider) standardTranscribe(ctx context.Context, profile Profile, data []byte, name string) (string, error) {
	source, _ := ctx.Value(remoteAudioContextKey{}).(string)
	if p.TaskStore != nil {
		task, err := p.createModelTask(ctx, profile, source, data, name)
		if err != nil {
			return "", err
		}
		return p.waitModelTask(ctx, task.ID)
	}
	if source == "" {
		return "", ProviderError("所选驱动通过 URL 读取音频，请提交服务方可访问的音频 URL 或配置暂存根地址。")
	}
	u, err := url.Parse(source)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil {
		return "", ProviderError("音频 URL 须为无凭据的 HTTP(S) 地址")
	}
	timeout := 300 * time.Second
	if n := profile.resolvedOperation.Execution.TimeoutSeconds; n > 0 {
		timeout = time.Duration(n) * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return runPollingTask(ctx, p, profile, standardASRTaskProtocol{}, modelTaskRequestID(), source)
}

type remoteAudioContextKey struct{}
type audioFormatContextKey struct{}
