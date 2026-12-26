package companion

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// VoicePlayback 记录客户端实际播放到的位置，让下一轮知道上一段回答有多少已经被听到。
type VoicePlayback struct {
	MessageID         string `json:"message_id"`
	SentBytes         int64  `json:"sent_bytes"`
	AcknowledgedBytes int64  `json:"acknowledged_bytes"`
	State             string `json:"state"`
	ElapsedMS         int64  `json:"elapsed_ms"`
	FirstTextMS       int64  `json:"first_text_ms"`
	FirstAudioMS      int64  `json:"first_audio_ms"`
}

func (s *Store) voicePlayback(ctx context.Context, conversation string) ([]VoicePlayback, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT p.message_id,p.sent_bytes,p.acknowledged_bytes,p.state,p.elapsed_ms,p.first_text_ms,p.first_audio_ms FROM voice_playback p JOIN messages m ON m.id=p.message_id WHERE m.conversation_id=$1 ORDER BY m.sequence DESC LIMIT 100`, conversation)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []VoicePlayback{}
	for rows.Next() {
		var v VoicePlayback
		if err = rows.Scan(&v.MessageID, &v.SentBytes, &v.AcknowledgedBytes, &v.State, &v.ElapsedMS, &v.FirstTextMS, &v.FirstAudioMS); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *Server) voicePlaybackAPI(w http.ResponseWriter, r *http.Request) error {
	if err := s.requireConversation(r.Context(), r.PathValue("id")); err != nil {
		return err
	}
	v, err := s.Store.voicePlayback(r.Context(), r.PathValue("id"))
	if err == nil {
		writeJSON(w, 200, v)
	}
	return err
}

// 根据播放进度补充上下文，避免助手默认用户听完了被中途打断的整段回答。
func (s *Store) annotateVoiceContext(ctx context.Context, conversation string, messages []Message) error {
	records, err := s.voicePlayback(ctx, conversation)
	if err != nil {
		return err
	}
	byID := map[string]VoicePlayback{}
	for _, v := range records {
		byID[v.MessageID] = v
	}
	for i := range messages {
		if v, ok := byID[messages[i].ID]; ok && v.State != "completed" {
			raw, _ := json.Marshal(v)
			messages[i].Content += "\n[语音播放记录：" + string(raw) + "。用户可能未听完这条回复，不假定已完整传达；播放确认仅代表设备消费音频。]"
		}
	}
	return nil
}
func (s *Store) saveVoicePlayback(parent context.Context, v VoicePlayback) {
	if v.MessageID == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), 3*time.Second)
	defer cancel()
	_, _ = s.db.ExecContext(ctx, `INSERT INTO voice_playback(message_id,sent_bytes,acknowledged_bytes,state,elapsed_ms,first_text_ms,first_audio_ms,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT(message_id) DO UPDATE SET sent_bytes=EXCLUDED.sent_bytes,acknowledged_bytes=EXCLUDED.acknowledged_bytes,state=EXCLUDED.state,elapsed_ms=EXCLUDED.elapsed_ms,first_text_ms=EXCLUDED.first_text_ms,first_audio_ms=EXCLUDED.first_audio_ms,updated_at=EXCLUDED.updated_at`, v.MessageID, v.SentBytes, v.AcknowledgedBytes, v.State, v.ElapsedMS, v.FirstTextMS, v.FirstAudioMS, s.clockNow())
}
