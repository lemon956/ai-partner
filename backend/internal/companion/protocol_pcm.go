package companion

import (
	"encoding/binary"
	"math"
)

// The browser-facing PCM contract stays stable. Each driver can bridge its configured provider rate/channels.
// 分片转换需要跨调用保留不完整样本和采样进度，不能把每个网络包当作独立录音。
type protocolPCM struct {
	from, to, channels, outChannels int
	phase                           int64
	pending                         []int16
	carry                           []byte
}

func newProtocolPCM(from, to, channels, outChannels int) *protocolPCM {
	return &protocolPCM{from: from, to: to, channels: channels, outChannels: outChannels}
}

// 在不同采样率之间转换连续音频，保证上一片末尾与下一片开头的样本衔接。
func (p *protocolPCM) convert(raw []byte) ([]byte, error) {
	if p.from <= 0 || p.to <= 0 || p.channels <= 0 || p.outChannels <= 0 || p.channels > maxAudioBytes/2 || p.outChannels > maxAudioBytes/2 || len(raw) > maxAudioBytes || p.to > int(^uint(0)>>1)/(maxAudioBytes+1) || p.from > int(^uint(0)>>1)/(maxAudioBytes+1) {
		return nil, ProviderError("PCM 兼容参数无效")
	}
	if p.from == p.to && p.channels == p.outChannels {
		return raw, nil
	}
	input := append(p.carry, raw...)
	frameBytes := 2 * p.channels
	n := len(input) / frameBytes * frameBytes
	p.carry = append([]byte{}, input[n:]...)
	for i := 0; i < n; i += frameBytes {
		var sum int64
		for c := 0; c < p.channels; c++ {
			sum += int64(int16(binary.LittleEndian.Uint16(input[i+c*2:])))
		}
		p.pending = append(p.pending, int16(sum/int64(p.channels)))
	}
	expected := float64(len(p.pending)) * float64(p.to) / float64(p.from) * float64(p.outChannels) * 2
	if expected > maxAudioBytes {
		return nil, ProviderError("PCM 转换超过单次音频预算")
	}
	result := make([]byte, 0, int(math.Ceil(expected)))
	for p.phase/int64(p.to) < int64(len(p.pending)) {
		index := int(p.phase / int64(p.to))
		remainder := p.phase % int64(p.to)
		value := p.pending[index]
		if index+1 == len(p.pending) && remainder > 0 {
			break
		}
		if index+1 < len(p.pending) {
			fraction := float64(remainder) / float64(p.to)
			value = int16(float64(value)*(1-fraction) + float64(p.pending[index+1])*fraction)
		}
		for c := 0; c < p.outChannels; c++ {
			result = append(result, byte(value), byte(uint16(value)>>8))
		}
		p.phase += int64(p.from)
	}
	consumed := min(int(p.phase/int64(p.to)), len(p.pending))
	p.pending = append(p.pending[:0], p.pending[consumed:]...)
	p.phase -= int64(consumed) * int64(p.to)
	return result, nil
}
func (p Profile) providerAudio(defaultRate int) (int, int) {
	rate, channels := defaultRate, 1
	if p.resolvedOperation != nil {
		if p.resolvedOperation.Media.SampleRate > 0 {
			rate = p.resolvedOperation.Media.SampleRate
		}
		if p.resolvedOperation.Media.Channels > 0 {
			channels = p.resolvedOperation.Media.Channels
		}
	}
	return rate, channels
}
