package companion

import (
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"net/http"
	"regexp"
)

type AudioInput struct {
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	Data        string `json:"data"`
}

// AudioInfo 描述聊天语音条展示和播放所需的信息，音频字节与文字转写分开读取。
type AudioInfo struct {
	Kind           string `json:"kind,omitempty"`
	TranscriptOnly bool   `json:"transcript_only,omitempty"`
	ID             string `json:"id"`
	Name           string `json:"name"`
	ContentType    string `json:"content_type"`
	DurationMS     int    `json:"duration_ms"`
	ClientID       string `json:"client_id"`
}
type acceptedAudio struct {
	Info AudioInfo
	Data []byte
}

var clientAudioID = regexp.MustCompile(`^[a-zA-Z0-9_-]{8,80}$`)

// 接收客户端录音时校验容器、体积与内容，为后续转写和回放保留原始音频。
func acceptAudio(input AudioInput, clientID string) (*acceptedAudio, error) {
	if !clientAudioID.MatchString(clientID) {
		return nil, httpError{422, "语音消息需要有效的客户端消息标识"}
	}
	if input.ContentType != "audio/wav" || len(input.Data) > 2560060 {
		return nil, httpError{422, "语音消息须为60秒内的16kHz单声道PCM WAV"}
	}
	data, err := base64.StdEncoding.DecodeString(input.Data)
	// Native recorder uses canonical PCM WAV; reject misleading headers and trailing payloads.
	if err != nil || len(data) < 8044 || len(data) > 1920044 || !azureWAVValid(data) || string(data[12:16]) != "fmt " || binary.LittleEndian.Uint32(data[16:20]) != 16 || string(data[36:40]) != "data" || int(binary.LittleEndian.Uint32(data[4:8])) != len(data)-8 || int(binary.LittleEndian.Uint32(data[40:44])) != len(data)-44 || binary.LittleEndian.Uint32(data[28:32]) != 32000 {
		return nil, httpError{422, "录音格式或时长无效，请录制0.25至60秒的PCM WAV"}
	}
	return &acceptedAudio{Info: AudioInfo{Name: "语音消息.wav", ContentType: "audio/wav", DurationMS: (len(data) - 44) * 1000 / 32000, ClientID: clientID}, Data: data}, nil
}
func (s *Server) messageAudio(w http.ResponseWriter, r *http.Request) error {
	var data []byte
	var contentType string
	err := s.Store.db.QueryRowContext(r.Context(), "SELECT a.data,COALESCE(m.audio->>'content_type','audio/wav') FROM message_audio a JOIN messages m ON m.id=a.message_id WHERE a.message_id=$1", r.PathValue("id")).Scan(&data, &contentType)
	if err == sql.ErrNoRows {
		return httpError{404, "语音消息不存在或已删除"}
	}
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", `inline; filename="voice-message"`)
	_, err = w.Write(data)
	return err
}
