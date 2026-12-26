package companion

import (
	"context"
	"time"
)

// Invocation policy bounds the whole operation, including reading a response stream.
// 生成单次协议调用使用的上下文，把供应商超时限制与上层请求取消信号结合。
func operationContext(ctx context.Context, p Profile) (context.Context, context.CancelFunc) {
	ctx = protocolContext(ctx, p)
	if p.resolvedOperation != nil && p.resolvedOperation.Execution.TimeoutSeconds > 0 {
		return context.WithTimeout(ctx, time.Duration(p.resolvedOperation.Execution.TimeoutSeconds)*time.Second)
	}
	return context.WithCancel(ctx)
}

// 把识别流和它的释放逻辑绑定，关闭会话时一并结束关联上下文。
type boundedASR struct {
	ASRStream
	cancel context.CancelFunc
	ctx    context.Context
}

func (s *boundedASR) Close() { s.ASRStream.Close(); s.cancel() }
func (s *boundedASR) Send(ctx context.Context, data []byte) error {
	ctx, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(s.ctx, cancel)
	defer stop()
	defer cancel()
	return s.ASRStream.Send(ctx, data)
}
func (s *boundedASR) Read(ctx context.Context) (ASREvent, error) {
	ctx, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(s.ctx, cancel)
	defer stop()
	defer cancel()
	return s.ASRStream.Read(ctx)
}

type boundedSpeech struct {
	SpeechStream
	profile Profile
}

func (s boundedSpeech) Run(ctx context.Context, text <-chan string, emit func([]byte) error) error {
	ctx, cancel := operationContext(ctx, s.profile)
	defer cancel()
	return s.SpeechStream.Run(ctx, text, emit)
}

func chatImages(ctx context.Context, p *CompatibleProvider, v Profile, prompt string, inputs []ImageInput) ([]ImageInput, error) {
	v.ImageAPI = "chat"
	var images []ImageInput
	err := p.legacyStreamMultimodal(ctx, v, []ModelMessage{{Role: "user", Content: prompt, Images: inputs}}, func(d ProviderDelta) error {
		images = append(images, d.Images...)
		if len(images) > 4 {
			return ProviderError("图片输出超过 4 张")
		}
		return nil
	})
	if err == nil && len(images) == 0 {
		err = ProviderError("聊天图片协议未返回图片")
	}
	return images, err
}
