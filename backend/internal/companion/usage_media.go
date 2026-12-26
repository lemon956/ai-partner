package companion

import (
	"context"
	"encoding/base64"
	"image"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"
)

// Hold the transport's meter until the synchronous adapter has decoded its
// actual output. No response body or media is attached to the usage record.
type mediaCaptureKey struct{}
type mediaCapture struct {
	mu      sync.Mutex
	pending *usageMeter
	done    bool
}

// 建立一次媒体生成的计量范围，使模型网络调用和产物测量可以在不同阶段完成。
func captureMedia(ctx context.Context, v Profile, units map[string]float64) (context.Context, *mediaCapture) {
	ctx = usageUnits(ctx, units)
	if op := v.resolvedOperation; op != nil && strings.HasPrefix(op.Invocation, "async_") {
		return ctx, nil
	}
	c := &mediaCapture{}
	return context.WithValue(ctx, mediaCaptureKey{}, c), c
}

// 同步请求在解码媒体前暂缓持久化。如果期间发生另一次请求，先在锁外保存前一份计量记录。
func (c *mediaCapture) hold(m *usageMeter) bool {
	c.mu.Lock()
	if c.done {
		c.mu.Unlock()
		return false
	}
	prev := c.pending
	c.pending = m
	c.mu.Unlock()
	if prev != nil {
		prev.persist()
	}
	return true
}

// 取得实际产物后补齐计量并释放暂存记录，避免提前保存一条缺少媒体用量的调用。
func (c *mediaCapture) complete(extra map[string]float64, err error) {
	if c == nil {
		return
	}
	c.mu.Lock()
	m := c.pending
	c.pending = nil
	c.done = true
	c.mu.Unlock()
	if m == nil {
		return
	}
	for k, v := range extra {
		m.record.Units[k] = v
	}
	if m.err == nil {
		m.err = err
	}
	m.persist()
}

func audioMeasurement(b []byte, input bool) map[string]float64 {
	units := map[string]float64{}
	if len(b) == 0 {
		return units
	}
	prefix := "audio_output_"
	if input {
		prefix = "audio_input_"
	}
	units[prefix+"bytes"] = float64(len(b))
	if d := probeMedia(b).seconds; d > 0 {
		units[prefix+"seconds"] = d
		if input {
			units["audio_seconds"] = d
		}
	}
	return units
}

func measurePictures(units map[string]float64, images []ImageInput, input bool) {
	prefix := "image"
	if input {
		prefix = "input_image"
	}
	key := prefix + "s"
	for _, im := range images {
		units[key]++
		if units[key] > 16 {
			continue
		}
		cfg, _, err := image.DecodeConfig(base64.NewDecoder(base64.StdEncoding, strings.NewReader(im.Data)))
		if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 65535 || cfg.Height > 65535 {
			continue
		}
		name := prefix + "_" + strconv.Itoa(int(units[key])) + "_"
		units[name+"width"] = float64(cfg.Width)
		units[name+"height"] = float64(cfg.Height)
		units[prefix+"_pixels"] += float64(cfg.Width) * float64(cfg.Height)
	}
}
func measureVideo(units map[string]float64, prefix string, data []byte) {
	m := probeMedia(data)
	units[prefix+"bytes"] = float64(len(data))
	if m.seconds > 0 {
		units[prefix+"seconds"] = m.seconds
	}
	if m.width > 0 && m.height > 0 {
		units[prefix+"width"] = float64(m.width)
		units[prefix+"height"] = float64(m.height)
	}
	if m.fps > 0 {
		units[prefix+"fps"] = m.fps
	}
	if m.tracksKnown {
		units[prefix+"has_audio"] = 0
		if m.audio {
			units[prefix+"has_audio"] = 1
		}
	}
}

// 按输入消息中实际携带的媒体计算用量，区分消息文字与多模态附件。
func measureMessages(messages []ModelMessage) map[string]float64 {
	units := map[string]float64{}
	for _, msg := range messages {
		units["input_characters"] += float64(utf8.RuneCountInString(msg.Content))
		measurePictures(units, msg.Images, true)
		for _, video := range msg.Videos {
			units["input_videos"]++
			if units["input_videos"] > 4 || len(video.Data) > base64.StdEncoding.EncodedLen(maxAttachmentBytes) {
				continue
			}
			if b, err := base64.StdEncoding.DecodeString(video.Data); err == nil {
				measureVideo(units, "input_video_"+strconv.Itoa(int(units["input_videos"]))+"_", b)
			}
		}
	}
	return units
}

func measureChat(ctx context.Context, v Profile, m []ModelMessage, emit func(ProviderDelta) error, run func(context.Context, func(ProviderDelta) error) error) error {
	ctx, c := captureMedia(ctx, v, measureMessages(m))
	if c == nil {
		return run(ctx, emit)
	}
	output := map[string]float64{}
	err := run(ctx, func(d ProviderDelta) error {
		if d.Text != "" {
			output["output_characters"] += float64(utf8.RuneCountInString(d.Text))
		}
		if len(d.Images) > 0 {
			measurePictures(output, d.Images, false)
		}
		if d.Audio != nil {
			for k, n := range audioMeasurement(d.Audio.Data, false) {
				output[k] += n
			}
		}
		return emit(d)
	})
	c.complete(output, err)
	return err
}

// Streaming speech emitters use 24 kHz mono signed 16-bit PCM, including
// after resampling. The Volcengine reader and the sender can run concurrently.
func meteredPCM(m *usageMeter, emit func([]byte) error) (func([]byte) error, func()) {
	var size atomic.Int64
	return func(pcm []byte) error { size.Add(int64(len(pcm))); return emit(pcm) }, func() {
		if n := size.Load(); m != nil && n > 0 {
			m.record.Units["audio_output_bytes"] = float64(n)
			m.record.Units["audio_output_seconds"] = float64(n) / 48000
		}
	}
}
