package companion

import (
	"context"
	"io"
	"mime"
	"net/http"
	"strings"
)

// Independent STT/TTS adapters also serve the continuous VAD conversation pipeline.
type SpeechToText interface {
	Transcribe(context.Context, Profile, []byte, string) (string, error)
}
type TextToSpeech interface {
	Synthesize(context.Context, Profile, string) ([]byte, string, error)
}

func (s *Server) mediaProvider() *CompatibleProvider {
	if p, ok := s.Provider.(*CompatibleProvider); ok {
		return p
	}
	p := NewCompatibleProvider()
	p.TaskStore = s.Store
	if s.Manager != nil {
		p.ResolveSecret = s.Manager.ResolveSecret
	}
	return p
}

// 按语音用途选择模型，录音识别、消息朗读和实时通话可以分别配置。
func (s *Server) voiceProfile(r *http.Request, role string) (Profile, error) {
	settings, err := s.currentSettings(r.Context())
	if err != nil {
		return Profile{}, err
	}
	p := settings.Profile(role)
	if !p.Enabled || p.BaseURL == "" || p.missingModelIdentifier() {
		return Profile{}, httpError{400, "请先在管理后台为该语音能力分配并配置模型。"}
	}
	if role == "stt" && recordingUploadIssue(p) != "" {
		return Profile{}, httpError{422, recordingUploadIssue(p)}
	}
	if requiresModelSecret(p) {
		if !s.mediaProvider().credentialsReady(p) {
			return Profile{}, httpError{400, "请在服务连接与密钥中填写豆包语音专用 API Key，方舟模型 Key 不会自动获得语音权限。"}
		}
	}
	return p, nil
}

// 将上传录音交给文件识别路径，按模型要求处理输入容器并返回转写结果。
func (s *Server) transcribe(w http.ResponseWriter, r *http.Request) error {
	p, err := s.voiceProfile(r, "stt")
	if err != nil {
		return err
	}
	// Only a transcript explicitly sent as a message is persisted.
	r.Body = http.MaxBytesReader(w, r.Body, maxAudioBytes+(64<<10))
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		return httpError{422, "录音上传无效或超过 20 MiB。"}
	}
	defer r.MultipartForm.RemoveAll()
	if conversation := r.FormValue("conversation_id"); conversation != "" {
		if err := s.requireConversation(r.Context(), conversation); err != nil {
			return err
		}
		r = r.WithContext(usageConversation(r.Context(), conversation))
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		return httpError{422, "请提供录音文件。"}
	}
	defer file.Close()
	contentType, _, _ := mime.ParseMediaType(header.Header.Get("Content-Type"))
	ext := map[string]string{"audio/webm": "webm", "video/webm": "webm", "audio/mp4": "m4a", "audio/mpeg": "mp3", "audio/mp3": "mp3", "audio/wav": "wav", "audio/x-wav": "wav", "audio/ogg": "ogg", "audio/flac": "flac"}[contentType]
	if ext == "" {
		return httpError{422, "支持 WebM、M4A、MP3、WAV、OGG 和 FLAC 录音。"}
	}
	data, err := io.ReadAll(io.LimitReader(file, maxAudioBytes+1))
	if err != nil || len(data) == 0 || len(data) > maxAudioBytes {
		return httpError{422, "录音为空或超过 20 MiB。"}
	}
	if p.resolvedOperation != nil && containsString([]string{"async_poll", "async_callback"}, p.resolvedOperation.Invocation) && r.Header.Get("Prefer") == "respond-async" {
		task, err := s.mediaProvider().createModelTask(r.Context(), p, "", data, "recording."+ext)
		if err != nil {
			return httpError{422, providerMessage(err)}
		}
		writeJSON(w, 202, task)
		return nil
	}
	text, err := s.mediaProvider().Transcribe(r.Context(), p, data, "recording."+ext)
	if err != nil {
		return httpError{422, providerMessage(err)}
	}
	if text == "" {
		return httpError{422, "没有识别到文字，请重录或检查音频格式是否受识别服务支持。"}
	}
	writeJSON(w, 200, map[string]string{"text": text})
	return nil
}

// 处理用户主动朗读文本的请求，独立于通话过程中按句合成的实时语音。
func (s *Server) speech(w http.ResponseWriter, r *http.Request) error {
	p, err := s.voiceProfile(r, "tts")
	if err != nil {
		return err
	}
	var input struct {
		Text           string `json:"text"`
		ConversationID string `json:"conversation_id"`
	}
	if err := readInput(w, r, &input); err != nil {
		return err
	}
	input.Text = strings.TrimSpace(input.Text)
	if !validLength(input.Text, 1, 4000) {
		return httpError{422, "每次播报须为 1–4000 个字符。"}
	}
	ctx := r.Context()
	if input.ConversationID != "" {
		if err := s.requireConversation(ctx, input.ConversationID); err != nil {
			return err
		}
		ctx = usageConversation(ctx, input.ConversationID)
	}
	data, contentType, err := s.mediaProvider().Synthesize(ctx, p, input.Text)
	if err != nil {
		return httpError{422, providerMessage(err)}
	}
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(200)
	_, err = w.Write(data)
	return err
}
