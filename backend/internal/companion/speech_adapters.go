package companion

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/url"
	"strings"
)

// Parse the PCM WAV framing; service limits belong to the compatibility declaration.
// 按语音服务要求检查 WAV 编码参数，扩展名无法证明文件中的实际采样格式。
func azureWAVValid(audio []byte) bool {
	if len(audio) < 44 || string(audio[:4]) != "RIFF" || string(audio[8:12]) != "WAVE" {
		return false
	}
	fmtOK, pcmBytes := false, 0
	for pos := 12; pos+8 <= len(audio); {
		kind := string(audio[pos : pos+4])
		size := int(binary.LittleEndian.Uint32(audio[pos+4 : pos+8]))
		pos += 8
		if size > len(audio)-pos {
			return false
		}
		if kind == "fmt " {
			fmtOK = size >= 16 && binary.LittleEndian.Uint16(audio[pos:]) == 1 && binary.LittleEndian.Uint16(audio[pos+2:]) > 0 && binary.LittleEndian.Uint32(audio[pos+4:]) > 0 && binary.LittleEndian.Uint16(audio[pos+12:]) == 2*binary.LittleEndian.Uint16(audio[pos+2:]) && binary.LittleEndian.Uint16(audio[pos+14:]) == 16
		}
		if kind == "data" {
			pcmBytes += size
		}
		pos += size + size%2
	}
	return fmtOK && pcmBytes > 0 && pcmBytes%2 == 0
}

func wavSampleRate(audio []byte) uint32 {
	for pos := 12; pos+8 <= len(audio); {
		size := int(binary.LittleEndian.Uint32(audio[pos+4 : pos+8]))
		if size > len(audio)-pos-8 {
			return 0
		}
		if string(audio[pos:pos+4]) == "fmt " && size >= 16 {
			return binary.LittleEndian.Uint32(audio[pos+12:])
		}
		pos += 8 + size + size%2
	}
	return 0
}

func (p *CompatibleProvider) azureTranscribe(ctx context.Context, profile Profile, audio []byte) (string, error) {
	if !azureWAVValid(audio) {
		return "", ProviderError("所选 WAV 驱动需要有效的 16 位 PCM WAV；其他编码请选择对应驱动。")
	}
	language := profile.Language
	if language == "" {
		language = "zh-CN"
	}
	path := profile.apiPath("stt") + "?" + url.Values{"language": {language}, "format": {"simple"}}.Encode()
	raw, err := p.callHeaders(ctx, profile, path, fmt.Sprintf("audio/wav; codecs=audio/pcm; samplerate=%d", wavSampleRate(audio)), bytes.NewReader(audio), map[string]string{"Accept": "application/json"}, 256<<10)
	if err != nil {
		return "", err
	}
	var result struct {
		RecognitionStatus string
		DisplayText       string
	}
	if json.Unmarshal(raw, &result) != nil {
		return "", ProviderError("Azure 识别接口没有返回有效结果。")
	}
	switch result.RecognitionStatus {
	case "NoMatch", "InitialSilenceTimeout":
		return "", nil
	case "Success":
		text := strings.TrimSpace(result.DisplayText)
		if !validLength(text, 0, 12000) {
			return "", ProviderError("转写超过 12000 个字符。")
		}
		return text, nil
	default:
		return "", ProviderError("Azure 语音识别未成功，请检查录音和语言设置。")
	}
}

func escapedXML(value string) string {
	var out bytes.Buffer
	_ = xml.EscapeText(&out, []byte(value))
	return out.String()
}

// 合成请求中的用户文字需要先按 XML 规则转义，再嵌入语音标记。
func (p *CompatibleProvider) azureSynthesize(ctx context.Context, profile Profile, text, format string) ([]byte, error) {
	language := profile.Language
	if language == "" {
		language = "zh-CN"
	}
	output := "audio-24khz-48kbitrate-mono-mp3"
	if format == "wav" {
		output = "riff-16khz-16bit-mono-pcm"
	}
	ssml := fmt.Sprintf(`<speak version="1.0" xmlns="http://www.w3.org/2001/10/synthesis" xml:lang="%s"><voice name="%s">%s</voice></speak>`, escapedXML(language), escapedXML(profile.Voice), escapedXML(text))
	return p.callHeaders(ctx, profile, profile.apiPath("tts"), "application/ssml+xml", strings.NewReader(ssml), map[string]string{"X-Microsoft-OutputFormat": output, "User-Agent": "Partner"}, maxAudioBytes)
}

func (p *CompatibleProvider) elevenSynthesize(ctx context.Context, profile Profile, text, format string) ([]byte, error) {
	if profile.definition().Wire.Path == "" && !safePathIdentifier(profile.Voice) {
		return nil, ProviderError("请填写 ElevenLabs 的 voice_id，不能使用显示名称或 URL。")
	}
	output := "mp3_44100_128"
	if format == "wav" {
		output = "pcm_16000"
	}
	body, _ := json.Marshal(map[string]string{"text": text, "model_id": profile.Model})
	path := strings.TrimRight(profile.apiPath("tts"), "/") + "/" + profile.Voice + "?" + url.Values{"output_format": {output}}.Encode()
	raw, err := p.call(ctx, profile, path, "application/json", bytes.NewReader(body), maxAudioBytes-44)
	if err != nil || format != "wav" {
		return raw, err
	}
	if len(raw) == 0 || len(raw)%2 != 0 {
		return nil, ProviderError("ElevenLabs 返回了无效的 PCM 音频。")
	}
	return pcmWAV(raw), nil
}

// 将裸 PCM 封装成带格式和长度的 WAV 文件，供客户端直接播放。
func pcmWAV(pcm []byte) []byte {
	data := make([]byte, 44+len(pcm))
	copy(data, "RIFF")
	binary.LittleEndian.PutUint32(data[4:], uint32(len(data)-8))
	copy(data[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(data[16:], 16)
	binary.LittleEndian.PutUint16(data[20:], 1)
	binary.LittleEndian.PutUint16(data[22:], 1)
	binary.LittleEndian.PutUint32(data[24:], 16000)
	binary.LittleEndian.PutUint32(data[28:], 32000)
	binary.LittleEndian.PutUint16(data[32:], 2)
	binary.LittleEndian.PutUint16(data[34:], 16)
	copy(data[36:], "data")
	binary.LittleEndian.PutUint32(data[40:], uint32(len(pcm)))
	copy(data[44:], pcm)
	return data
}
