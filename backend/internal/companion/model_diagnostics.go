package companion

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"io"
	"net/http"
	"strings"
)

const maxDiagnosticAudioBytes = 4 << 20

type diagnosticAudio struct {
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	Data        string `json:"data"`
}
type modelTestInput struct {
	Videos    []VideoInput     `json:"videos"`
	Text      string           `json:"text"`
	Images    []ImageInput     `json:"images"`
	Audio     *diagnosticAudio `json:"audio"`
	Inputs    []string         `json:"inputs"`
	Query     string           `json:"query"`
	Documents []string         `json:"documents"`
}
type diagnosticRank struct {
	Index    int     `json:"index"`
	Document string  `json:"document"`
	Score    float64 `json:"relevance_score"`
}
type modelTestResult struct {
	Invocation string           `json:"invocation,omitempty"`
	Operation  string           `json:"operation,omitempty"`
	OK         bool             `json:"ok"`
	Capability string           `json:"capability"`
	ModelID    string           `json:"model_id"`
	Model      string           `json:"model"`
	Scope      string           `json:"scope"`
	Stage      string           `json:"stage"`
	Note       string           `json:"note,omitempty"`
	LatencyMS  int64            `json:"latency_ms"`
	Text       string           `json:"text,omitempty"`
	Images     []ImageInput     `json:"images,omitempty"`
	Audio      *diagnosticAudio `json:"audio,omitempty"`
	Dimensions int              `json:"dimensions,omitempty"`
	Vectors    [][]float32      `json:"vectors,omitempty"`
	Results    []diagnosticRank `json:"results,omitempty"`
}

// 解析模型连接测试输入，不同能力使用不同类型的样例和输出结构。
func readModelTestInput(w http.ResponseWriter, r *http.Request) (modelTestInput, error) {
	var input modelTestInput
	if r.Body != nil && r.Body != http.NoBody && r.ContentLength != 0 {
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 12<<20))
		if err != nil {
			return input, httpError{422, "模型测试样本超过大小上限。"}
		}
		if err = decodeObject(data, &input); err != nil {
			return input, httpError{422, err.Error()}
		}
	}
	if !validLength(input.Text, 0, 4000) || !validLength(input.Query, 0, 1000) || len(input.Inputs) > 8 || len(input.Documents) > 16 {
		return input, httpError{422, "测试文字最多4000字、查询1000字，向量输入最多8条、重排候选最多16条。"}
	}
	for _, list := range [][]string{input.Inputs, input.Documents} {
		for _, value := range list {
			if !validLength(strings.TrimSpace(value), 1, 2000) {
				return input, httpError{422, "每条测试输入须为1～2000字。"}
			}
		}
	}
	if len(input.Videos) > 1 {
		return input, httpError{422, "测试最多1个视频"}
	}
	for _, v := range input.Videos {
		if len(v.Data) > base64.StdEncoding.EncodedLen(4<<20) {
			return input, httpError{422, "测试视频最多4MiB"}
		}
		b, e := base64.StdEncoding.DecodeString(v.Data)
		if e != nil {
			return input, httpError{422, "视频编码无效"}
		}
		kind, mime, e := attachmentKind(b, v.Name, v.ContentType)
		if e != nil || kind != "video" || mime != v.ContentType {
			return input, httpError{422, "请选择有效MP4/WebM视频"}
		}
	}
	if err := validateImages(input.Images); err != nil {
		return input, err
	}
	return input, nil
}

func (a diagnosticAudio) decode() ([]byte, string, error) {
	if len(a.Data) > base64.StdEncoding.EncodedLen(maxDiagnosticAudioBytes) {
		return nil, "", httpError{422, "测试录音最多4 MiB。"}
	}
	data, err := base64.StdEncoding.DecodeString(a.Data)
	if err != nil || len(data) == 0 || len(data) > maxDiagnosticAudioBytes {
		return nil, "", httpError{422, "测试录音编码无效或超过4 MiB。"}
	}
	var ext string
	switch strings.ToLower(a.ContentType) {
	case "audio/wav", "audio/x-wav", "audio/wave":
		if len(data) >= 44 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WAVE" && int64(binary.LittleEndian.Uint32(data[4:]))+8 <= int64(len(data)) {
			ext = "wav"
		}
	case "audio/mpeg", "audio/mp3":
		if bytes.HasPrefix(data, []byte("ID3")) || (len(data) > 2 && data[0] == 255 && data[1]&224 == 224) {
			ext = "mp3"
		}
	case "audio/ogg":
		if bytes.HasPrefix(data, []byte("OggS")) {
			ext = "ogg"
		}
	case "audio/flac":
		if bytes.HasPrefix(data, []byte("fLaC")) {
			ext = "flac"
		}
	case "audio/webm", "video/webm":
		if bytes.HasPrefix(data, []byte{0x1a, 0x45, 0xdf, 0xa3}) {
			ext = "webm"
		}
	case "audio/mp4":
		if len(data) > 12 && string(data[4:8]) == "ftyp" {
			ext = "m4a"
		}
	}
	if ext == "" {
		return nil, "", httpError{422, "录音内容与格式不符，请上传WAV、MP3、OGG、FLAC、WebM或M4A。"}
	}
	return data, "diagnostic." + ext, nil
}

// 为语音协议构造可重现的测试输入，避免依赖用户设备上的录音。
func diagnosticWAV(pcm []byte) []byte {
	data := make([]byte, 44+len(pcm))
	copy(data, "RIFF")
	binary.LittleEndian.PutUint32(data[4:], uint32(len(data)-8))
	copy(data[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(data[16:], 16)
	binary.LittleEndian.PutUint16(data[20:], 1)
	binary.LittleEndian.PutUint16(data[22:], 1)
	binary.LittleEndian.PutUint32(data[24:], 24000)
	binary.LittleEndian.PutUint32(data[28:], 48000)
	binary.LittleEndian.PutUint16(data[32:], 2)
	binary.LittleEndian.PutUint16(data[34:], 16)
	copy(data[36:], "data")
	binary.LittleEndian.PutUint32(data[40:], uint32(len(pcm)))
	copy(data[44:], pcm)
	return data
}
