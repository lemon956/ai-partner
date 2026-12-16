package companion

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"github.com/coder/websocket"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGeminiLiveSetupAudioToolsCancellationAndResume(t *testing.T) {
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, e := websocket.Accept(w, r, nil)
		if e != nil {
			return
		}
		defer conn.CloseNow()
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		var init map[string]any
		if e = wsRead(ctx, conn, &init); e != nil {
			t.Error(e)
			return
		}
		raw, _ := json.Marshal(init)
		if !strings.Contains(string(raw), "models/explicit-model") || !strings.Contains(string(raw), "resume-value") || !strings.Contains(string(raw), "functionDeclarations") {
			t.Error("setup lost", string(raw))
		}
		_ = wsWrite(ctx, conn, map[string]any{"setupComplete": map[string]any{}})
		var audio struct {
			Realtime struct {
				Audio struct {
					MIME string `json:"mimeType"`
					Data string
				}
			} `json:"realtimeInput"`
		}
		if e = wsRead(ctx, conn, &audio); e != nil {
			t.Error(e)
			return
		}
		pcm, _ := base64.StdEncoding.DecodeString(audio.Realtime.Audio.Data)
		if audio.Realtime.Audio.MIME != "audio/pcm;rate=16000" || len(pcm) != 4 {
			t.Error("audio input changed")
		}
		for _, frame := range []string{`{"toolCall":{"functionCalls":[{"id":"a","name":"lookup","args":{"q":"tea"}}]}}`, `{"toolCallCancellation":{"ids":["a"]}}`, `{"toolCall":{"functionCalls":[{"id":"b","name":"lookup","args":{}}]}}`} {
			_ = conn.Write(ctx, websocket.MessageText, []byte(frame))
		}
		var result map[string]any
		if e = wsRead(ctx, conn, &result); e != nil {
			t.Error(e)
			return
		}
		raw, _ = json.Marshal(result)
		if !strings.Contains(string(raw), "functionResponses") || !strings.Contains(string(raw), `"id":"b"`) {
			t.Error("missing matching results", string(raw))
		}
		for _, frame := range []string{`{"serverContent":{"inputTranscription":{"text":"你好"},"modelTurn":{"parts":[{"inlineData":{"mimeType":"audio/pcm;rate=24000","data":"AQACAA=="}},{"text":"答复"}]}}}`, `{"serverContent":{"interrupted":true,"turnComplete":true}}`, `{"sessionResumptionUpdate":{"resumable":true,"newHandle":"new-handle"}}`, `{"goAway":{"timeLeft":"5s"}}`} {
			_ = conn.Write(ctx, websocket.MessageText, []byte(frame))
		}
		_, _, _ = conn.Read(ctx)
	}))
	defer remote.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	p := NewCompatibleProvider()
	v := operationFixture("gemini.live", "chat", "duplex_stream", remote.URL)
	session, e := p.OpenLive(ctx, v, LiveOptions{Tools: []NativeTool{nativeTestTool}, ResumeHandle: "resume-value"})
	if e != nil {
		t.Fatal(e)
	}
	defer session.Close()
	if e = session.Send(ctx, LiveInput{Audio: []byte{1, 0, 2, 0}}); e != nil {
		t.Fatal(e)
	}
	for _, want := range []string{"tool.calls", "tool.cancel", "tool.calls"} {
		ev, e := session.Read(ctx)
		if e != nil || ev.Type != want {
			t.Fatal(ev, e)
		}
	}
	if e = session.Send(ctx, LiveInput{Results: []NativeToolResult{{ID: "a", Name: "lookup", Content: json.RawMessage(`{}`)}}}); e == nil {
		t.Fatal("canceled result accepted")
	}
	if e = session.Send(ctx, LiveInput{Results: []NativeToolResult{{ID: "b", Name: "lookup", Content: json.RawMessage(`{"ok":true}`)}}}); e != nil {
		t.Fatal(e)
	}
	seen := map[string]LiveEvent{}
	for i := 0; i < 8; i++ {
		ev, e := session.Read(ctx)
		if e != nil {
			t.Fatal(e)
		}
		seen[ev.Type] = ev
		if ev.Type == "go_away" {
			break
		}
	}
	for _, name := range []string{"audio", "text", "transcript.partial", "transcript.final", "interrupted", "turn_complete", "resume", "go_away"} {
		if _, ok := seen[name]; !ok {
			t.Fatal("missing event", name)
		}
	}
	if len(seen["audio"].Audio) != 4 || seen["go_away"].ResumeHandle != "new-handle" {
		t.Fatal(seen)
	}
}
func TestGeminiLiveRejectsUnreadyAndMalformedEvents(t *testing.T) {
	for _, frame := range []string{`{"error":{"message":"secret"}}`, `{"serverContent":{"turnComplete":true}}`} {
		remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, e := websocket.Accept(w, r, nil)
			if e != nil {
				return
			}
			defer c.CloseNow()
			var init any
			_ = wsRead(r.Context(), c, &init)
			_ = c.Write(r.Context(), websocket.MessageText, []byte(frame))
		}))
		p := NewCompatibleProvider()
		_, e := p.OpenLive(context.Background(), operationFixture("gemini.live", "chat", "duplex_stream", remote.URL), LiveOptions{})
		remote.Close()
		if e == nil {
			t.Fatal("unready session accepted")
		}
	}
	s := &geminiLiveSession{allowed: map[string]bool{"lookup": true}, calls: map[string]NativeToolCall{}, turn: "t"}
	for _, raw := range []string{`{"toolCall":{"functionCalls":[{"id":"x","name":"delete_all","args":{}}]}}`, `{"serverContent":{"modelTurn":{"parts":[{"inlineData":{"mimeType":"audio/mp3","data":"AQ=="}}]}}}`} {
		var v map[string]json.RawMessage
		_ = json.Unmarshal([]byte(raw), &v)
		if e := s.consume(v); e == nil {
			t.Fatal("malformed event accepted")
		}
	}
}
func TestInteractionsMediaTypesAreIndependent(t *testing.T) {
	for _, cap := range []string{"image", "stt", "tts"} {
		t.Run(cap, func(t *testing.T) {
			remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body map[string]json.RawMessage
				_ = json.NewDecoder(r.Body).Decode(&body)
				if body["response_modalities"] != nil || body["response_format"] == nil {
					t.Error("wrong output format")
				}
				part := map[string]string{"type": "text", "text": "recognized"}
				if cap == "image" {
					part = map[string]string{"type": "image", "mime_type": "image/png", "data": testPixel}
				}
				if cap == "tts" {
					part = map[string]string{"type": "audio", "mime_type": "audio/wav", "data": base64.StdEncoding.EncodeToString(silentWAV())}
				}
				writeJSON(w, 200, map[string]any{"status": "completed", "steps": []any{map[string]any{"type": "model_output", "content": []any{part}}}})
			}))
			defer remote.Close()
			p := NewCompatibleProvider()
			v := operationFixture("gemini.interactions", cap, "request_response", remote.URL)
			switch cap {
			case "image":
				o, e := p.GenerateImages(context.Background(), v, "draw", nil)
				if e != nil || len(o) != 1 {
					t.Fatal(e)
				}
			case "stt":
				text, e := p.Transcribe(context.Background(), v, silentWAV(), "sample.wav")
				if e != nil || text != "recognized" {
					t.Fatal(text, e)
				}
			case "tts":
				audio, mime, e := p.Synthesize(context.Background(), v, "read")
				if e != nil || len(audio) == 0 || mime != "audio/wav" {
					t.Fatal(mime, e)
				}
			}
		})
	}
}
