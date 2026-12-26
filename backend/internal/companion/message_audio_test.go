package companion

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// 一次录音提交应同时保留可播放文件和转写，断线重试不能增加第二条语音消息。
func TestAudioMessagePersistsPlaybackTranscriptAndIdempotency(t *testing.T) {
	ctx := context.Background()
	var sttCalls atomic.Int32
	audio := pcmWAV(make([]byte, 16000))
	var modelText string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/audio/transcriptions" {
			sttCalls.Add(1)
			if e := r.ParseMultipartForm(1 << 20); e != nil {
				t.Error(e)
			}
			defer r.MultipartForm.RemoveAll()
			f, _, e := r.FormFile("file")
			if e != nil {
				t.Error(e)
				w.WriteHeader(400)
				return
			}
			defer f.Close()
			raw, _ := io.ReadAll(f)
			if !bytes.Equal(raw, audio) {
				t.Error("audio changed before transcription")
			}
			writeJSON(w, 200, map[string]string{"text": "以后叫我小林"})
			return
		}
		raw, _ := io.ReadAll(r.Body)
		modelText = string(raw)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"好的，小林。\"}}]}\n\ndata: [DONE]\n\n")
	}))
	defer upstream.Close()
	store := testStore(t)
	settings := DefaultSettings()
	settings.Profiles[0].BaseURL = upstream.URL
	settings.Profiles[0].Model = "fixture"
	settings.Profiles[0].APIKeyEnv = ""
	settings.Profiles[0].Capabilities = []string{"chat", "stt"}
	settings.STTProfileID = "default"
	if e := store.SaveSettings(ctx, settings); e != nil {
		t.Fatal(e)
	}
	app := NewServer(store, NewCompatibleProvider(), Config{AccessToken: "owner"})
	c, _ := store.CreateConversation(ctx)
	payload := map[string]any{"audio": AudioInput{Name: "client.wav", ContentType: "audio/wav", Data: base64.StdEncoding.EncodeToString(audio)}, "client_message_id": "voice-retry-fixture"}
	post := func() *httptest.ResponseRecorder {
		raw, _ := json.Marshal(payload)
		r := httptest.NewRequest("POST", "/api/conversations/"+c.ID+"/messages", bytes.NewReader(raw))
		r.Header.Set("Authorization", "Bearer owner")
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		app.ServeHTTP(w, r)
		return w
	}
	w := post()
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"status":"completed"`) {
		t.Fatal(w.Code, w.Body.String())
	}
	rows, e := store.Messages(ctx, c.ID)
	if e != nil || len(rows) != 2 || rows[0].Audio == nil || rows[0].Content != "以后叫我小林" {
		t.Fatal(rows, e)
	}
	if rows[0].Audio.DurationMS != 500 || rows[0].Audio.ClientID != "voice-retry-fixture" || strings.Contains(modelText, payload["audio"].(AudioInput).Data) {
		t.Fatal("duration/id/LLM audio isolation", rows[0].Audio)
	}
	if !strings.Contains(modelText, "以后叫我小林") {
		t.Fatal("model didn't receive transcript")
	}
	duplicate := post()
	if duplicate.Code != 409 || sttCalls.Load() != 1 {
		t.Fatal("duplicate was transcribed/saved", duplicate.Code, sttCalls.Load())
	}
	path := "/api/messages/" + rows[0].ID + "/audio"
	for _, authorized := range []bool{false, true} {
		r := httptest.NewRequest("GET", path, nil)
		if authorized {
			r.Header.Set("Authorization", "Bearer owner")
		}
		w := httptest.NewRecorder()
		app.ServeHTTP(w, r)
		if !authorized {
			if w.Code != 401 {
				t.Fatal("public audio", w.Code)
			}
		} else if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), audio) || w.Header().Get("Cache-Control") != "private, no-store" {
			t.Fatal("audio playback payload", w.Code)
		}
	}
	exported, e := store.Export(ctx)
	if e != nil {
		t.Fatal(e)
	}
	raw, _ := json.Marshal(exported)
	if !bytes.Contains(raw, []byte(base64.StdEncoding.EncodeToString(audio))) {
		t.Fatal("export lost original recording")
	}
	if _, e = store.db.Exec("DELETE FROM conversations WHERE id=$1", c.ID); e != nil {
		t.Fatal(e)
	}
	var n int
	_ = store.db.QueryRow("SELECT count(*) FROM message_audio").Scan(&n)
	if n != 0 {
		t.Fatal("orphan audio")
	}
}
func TestAudioValidationRejectsSpoofedAndOversizedRecording(t *testing.T) {
	good := pcmWAV(make([]byte, 8000))
	input := AudioInput{ContentType: "audio/wav", Data: base64.StdEncoding.EncodeToString(good)}
	if _, e := acceptAudio(input, "valid-client-id"); e != nil {
		t.Fatal(e)
	}
	for _, bad := range [][]byte{append(append([]byte{}, good...), 1, 2), pcmWAV(make([]byte, 1920002)), pcmWAV(make([]byte, 7998)), []byte("not wav")} {
		input.Data = base64.StdEncoding.EncodeToString(bad)
		if _, e := acceptAudio(input, "valid-client-id"); e == nil {
			t.Fatal("invalid audio accepted")
		}
	}
	input.Data = base64.StdEncoding.EncodeToString(good)
	input.ContentType = "audio/mp4"
	if _, e := acceptAudio(input, "valid-client-id"); e == nil {
		t.Fatal("m4a accepted")
	}
}
