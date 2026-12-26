package companion

import (
	"context"
	"database/sql"
	"encoding/binary"
	"errors"
	"mime"
	"net/http"
)

// Reply media are complete artifacts. Streaming PCM belongs to the separate call transport.
type ReplyAudio struct {
	Kind           string
	Data           []byte
	ContentType    string
	Name           string
	TranscriptOnly bool
}

// 本轮回复可能只展示语音条。保留生成文本用于转写和上下文，展示形式由媒体计划决定。
type replyMediaPlan struct {
	Modalities []string
	AudioMode  string
}

func validateReplyAudio(data []byte, contentType string) error {
	contentType, _, _ = mime.ParseMediaType(contentType)
	if len(data) == 0 || len(data) > maxAudioBytes {
		return ProviderError("回复音频为空或超过20MiB")
	}
	detected := http.DetectContentType(data)
	valid := false
	switch contentType {
	case "audio/wav", "audio/x-wav":
		valid = len(data) >= 44 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WAVE"
	case "audio/mpeg":
		valid = detected == "audio/mpeg" || (len(data) > 2 && data[0] == 0xff && data[1]&0xe0 == 0xe0)
	case "audio/ogg":
		valid = len(data) >= 4 && string(data[:4]) == "OggS"
	case "audio/flac":
		valid = len(data) >= 4 && string(data[:4]) == "fLaC"
	case "audio/mp4":
		valid = len(data) >= 12 && string(data[4:8]) == "ftyp"
	case "audio/webm":
		valid = detected == "video/webm" || detected == "audio/webm"
	}
	if !valid {
		return ProviderError("回复音频内容与格式不符，或该格式暂不支持")
	}
	return nil
}

// 将助手音频与已创建的消息关联，客户端收到事件后可按同一消息标识播放或查看转写。
func (s *Store) saveAssistantAudio(ctx context.Context, id string, a ReplyAudio) (AudioInfo, error) {
	if e := validateReplyAudio(a.Data, a.ContentType); e != nil {
		return AudioInfo{}, e
	}
	contentType, _, _ := mime.ParseMediaType(a.ContentType)
	name := a.Name
	if name == "" {
		name = "语音回复"
	}
	info := AudioInfo{Kind: a.Kind, ID: id, Name: boundedText(name, 120), ContentType: contentType, ClientID: "assistant-" + id, TranscriptOnly: a.TranscriptOnly}
	if contentType == "audio/wav" && len(a.Data) >= 44 && string(a.Data[36:40]) == "data" {
		rate := int(binary.LittleEndian.Uint32(a.Data[28:32]))
		if rate > 0 {
			info.DurationMS = (len(a.Data) - 44) * 1000 / rate
		}
	}
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		r, e := tx.ExecContext(ctx, "UPDATE messages SET audio=$2 WHERE id=$1 AND role='assistant' AND status='streaming'", id, string(mustJSON(info)))
		if e != nil {
			return e
		}
		n, e := r.RowsAffected()
		if e != nil {
			return e
		}
		if n != 1 {
			return errors.New("助手消息已结束，音频不再写入")
		}
		_, e = tx.ExecContext(ctx, "INSERT INTO message_audio(message_id,data) VALUES($1,$2) ON CONFLICT(message_id) DO UPDATE SET data=EXCLUDED.data", id, a.Data)
		return e
	})
	return info, err
}
