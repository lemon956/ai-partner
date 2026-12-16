package companion

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func dashscopeSpeechFixture(address, capability, mode, format string) Profile {
	p := operationFixture("dashscope.tts.task", capability, mode, address)
	op := p.Operations["selected"]
	op.Parameters.Speech = &SpeechOptions{VoiceID: "account-voice", Format: format}
	op.Media = MediaOptions{Encoding: "pcm_s16le", SampleRate: 24000, Channels: 1}
	p.Operations["selected"] = op
	return p
}

func TestDashscopeTTSNativeIncrementalTextAndBinaryAudio(t *testing.T) {
	for _, format := range []string{"mp3", "wav", "pcm", "live"} {
		t.Run(format, func(t *testing.T) {
			pcm := []byte{1, 0, 2, 0, 3, 0, 4, 0}
			upstreamFormat := format
			if format == "wav" || format == "live" {
				upstreamFormat = "pcm"
			}
			remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				conn, err := websocket.Accept(w, r, nil)
				if err != nil {
					t.Error(err)
					return
				}
				defer conn.CloseNow()
				ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
				defer cancel()
				var init struct {
					Header struct {
						Action string
						ID     string `json:"task_id"`
					}
					Payload struct {
						Task, Function, Model string
						Parameters            map[string]any
					}
				}
				if err := wsRead(ctx, conn, &init); err != nil {
					t.Error(err)
					return
				}
				if init.Header.Action != "run-task" || init.Header.ID == "" || init.Payload.Task != "tts" || init.Payload.Function != "SpeechSynthesizer" || init.Payload.Parameters["voice"] != "account-voice" || init.Payload.Parameters["format"] != upstreamFormat || init.Payload.Parameters["sample_rate"] != float64(24000) {
					t.Error("incorrect native synthesis negotiation")
				}
				send := func(event string) {
					_ = wsWrite(ctx, conn, map[string]any{"header": map[string]string{"event": event, "task_id": init.Header.ID}})
				}
				send("task-started")
				var received strings.Builder
				for {
					var input struct {
						Header struct {
							Action string
							ID     string `json:"task_id"`
						}
						Payload struct{ Input struct{ Text string } }
					}
					if err := wsRead(ctx, conn, &input); err != nil {
						t.Error(err)
						return
					}
					if input.Header.ID != init.Header.ID {
						t.Error("task ID changed")
					}
					if input.Header.Action == "finish-task" {
						break
					}
					if input.Header.Action != "continue-task" {
						t.Error("text was not incremental")
					}
					received.WriteString(input.Payload.Input.Text)
				}
				if received.String() != "第一句。第二句。" {
					t.Error("text lost", received.String())
				}
				send("result-generated")
				// Split inside a PCM sample to verify frame alignment across messages.
				_ = conn.Write(ctx, websocket.MessageBinary, pcm[:3])
				_ = conn.Write(ctx, websocket.MessageBinary, pcm[3:])
				send("task-finished")
				_, _, _ = conn.Read(ctx)
			}))
			defer remote.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			p := NewCompatibleProvider()
			if format == "live" {
				stream, err := p.OpenTTS(ctx, dashscopeSpeechFixture(remote.URL, "tts_stream", "duplex_stream", "pcm"))
				if err != nil {
					t.Fatal(err)
				}
				input := make(chan string, 2)
				input <- "第一句。"
				input <- "第二句。"
				close(input)
				var output []byte
				if err := stream.Run(ctx, input, func(chunk []byte) error {
					if len(chunk)%2 != 0 {
						t.Error("unaligned PCM")
					}
					output = append(output, chunk...)
					return nil
				}); err != nil || !bytes.Equal(output, pcm) {
					t.Fatal(output, err)
				}
				return
			}
			data, mime, err := p.Synthesize(ctx, dashscopeSpeechFixture(remote.URL, "tts", "server_stream", format), "第一句。第二句。")
			wantMIME := map[string]string{"mp3": "audio/mpeg", "wav": "audio/wav", "pcm": "audio/pcm"}[format]
			if err != nil || mime != wantMIME {
				t.Fatal(mime, err)
			}
			if format == "wav" {
				if len(data) != 44+len(pcm) || string(data[:4]) != "RIFF" || binary.LittleEndian.Uint32(data[24:]) != 24000 || !bytes.Equal(data[44:], pcm) {
					t.Fatal("invalid WAV framing")
				}
			} else if !bytes.Equal(data, pcm) {
				t.Fatal("encoded audio changed")
			}
		})
	}
}

func TestDashscopeTTSRejectsIncompleteAndPrematureCompletion(t *testing.T) {
	for _, kind := range []string{"disconnect", "empty-audio", "partial-sample", "premature", "foreign", "failed"} {
		t.Run(kind, func(t *testing.T) {
			remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				conn, err := websocket.Accept(w, r, nil)
				if err != nil {
					return
				}
				defer conn.CloseNow()
				ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
				defer cancel()
				var init struct {
					Header struct {
						ID string `json:"task_id"`
					}
				}
				if wsRead(ctx, conn, &init) != nil {
					return
				}
				send := func(event, id string) {
					_ = wsWrite(ctx, conn, map[string]any{"header": map[string]string{"event": event, "task_id": id, "error_message": "private-provider-detail"}})
				}
				send("task-started", init.Header.ID)
				if kind != "premature" {
					for {
						var event struct{ Header struct{ Action string } }
						if wsRead(ctx, conn, &event) != nil {
							return
						}
						if event.Header.Action == "finish-task" {
							break
						}
					}
				}
				if kind == "disconnect" {
					return
				}
				if kind == "partial-sample" {
					_ = conn.Write(ctx, websocket.MessageBinary, []byte{1})
				}
				if kind == "foreign" {
					send("task-finished", "another-task")
				} else if kind == "failed" {
					send("task-failed", init.Header.ID)
				} else {
					send("task-finished", init.Header.ID)
				}
				_, _, _ = conn.Read(ctx)
			}))
			defer remote.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			stream, err := NewCompatibleProvider().OpenTTS(ctx, dashscopeSpeechFixture(remote.URL, "tts_stream", "duplex_stream", "pcm"))
			if err != nil {
				t.Fatal(err)
			}
			input := make(chan string, 1)
			if kind != "premature" {
				input <- "测试"
				close(input)
			}
			err = stream.Run(ctx, input, func([]byte) error { return nil })
			if err == nil || errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), "private-provider-detail") {
				t.Fatal("accepted invalid finalization, hung, or leaked error", err)
			}
		})
	}
}

func TestDashscopeTTSCancellationClosesConnection(t *testing.T) {
	disconnected := make(chan struct{})
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer conn.CloseNow()
		defer close(disconnected)
		var init struct {
			Header struct {
				ID string `json:"task_id"`
			}
		}
		if wsRead(r.Context(), conn, &init) != nil {
			return
		}
		_ = wsWrite(r.Context(), conn, map[string]any{"header": map[string]string{"event": "task-started", "task_id": init.Header.ID}})
		_, _, _ = conn.Read(r.Context())
	}))
	defer remote.Close()
	ctx, cancel := context.WithCancel(context.Background())
	stream, err := NewCompatibleProvider().OpenTTS(ctx, dashscopeSpeechFixture(remote.URL, "tts_stream", "duplex_stream", "pcm"))
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	cancel()
	if err := stream.Run(ctx, make(chan string), func([]byte) error { return nil }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	select {
	case <-disconnected:
	case <-time.After(time.Second):
		t.Fatal("cancel left upstream connection open")
	}
}

func realtimeTranscriptionFixture(address string, local bool) Profile {
	p := operationFixture("openai.realtime.transcription", "stt_stream", "duplex_stream", address)
	op := p.Operations["selected"]
	op.Media = MediaOptions{InputSource: "stream", Encoding: "pcm_s16le", SampleRate: 24000, Channels: 1}
	op.Parameters.Extra = map[string]any{"local_commit": local}
	p.Operations["selected"] = op
	return p
}

func TestOpenAIRealtimeTranscriptionNativeSessionAudioAndSubtitles(t *testing.T) {
	for _, local := range []bool{false, true} {
		t.Run(map[bool]string{false: "server-vad", true: "local-commit"}[local], func(t *testing.T) {
			remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("intent") != "transcription" {
					t.Error("missing transcription intent")
				}
				conn, err := websocket.Accept(w, r, nil)
				if err != nil {
					t.Error(err)
					return
				}
				defer conn.CloseNow()
				ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
				defer cancel()
				_ = wsWrite(ctx, conn, map[string]string{"type": "session.created"})
				var init struct {
					Type    string
					Session struct {
						Type  string
						Audio struct {
							Input struct {
								Format struct {
									Type string
									Rate int
								}
								Transcription map[string]any
								Detection     json.RawMessage `json:"turn_detection"`
							}
						}
					}
				}
				if wsRead(ctx, conn, &init) != nil {
					return
				}
				if init.Type != "session.update" || init.Session.Type != "transcription" || init.Session.Audio.Input.Format.Rate != 24000 || init.Session.Audio.Input.Transcription["model"] != "explicit-model" {
					t.Error("session configuration lost")
				}
				if local && (string(init.Session.Audio.Input.Detection) != "null") {
					t.Error("local commit still enables server VAD")
				}
				_ = wsWrite(ctx, conn, map[string]string{"type": "session.updated"})
				packets := 1
				if local {
					packets = 3
				}
				for i := 0; i < packets; i++ {
					var packet struct{ Type, Audio string }
					if wsRead(ctx, conn, &packet) != nil {
						return
					}
					if local && i == 2 {
						if packet.Type != "input_audio_buffer.commit" {
							t.Error("missing explicit commit")
						}
						continue
					}
					raw, e := base64.StdEncoding.DecodeString(packet.Audio)
					if e != nil || packet.Type != "input_audio_buffer.append" || len(raw)%2 != 0 || len(raw) <= 16000 {
						t.Error("PCM was not resampled to 24 kHz")
					}
				}
				for _, event := range []map[string]string{{"type": "input_audio_buffer.committed", "item_id": "one"}, {"type": "conversation.item.input_audio_transcription.delta", "item_id": "one", "delta": "实时"}, {"type": "conversation.item.input_audio_transcription.delta", "item_id": "one", "delta": "字幕"}, {"type": "conversation.item.input_audio_transcription.completed", "item_id": "one", "transcript": "实时字幕。"}} {
					_ = wsWrite(ctx, conn, event)
				}
				_, _, _ = conn.Read(ctx)
			}))
			defer remote.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			options := DefaultVoiceSettings()
			options.SilenceMS = 500
			options.MinimumMS = 250
			stream, err := NewCompatibleProvider().OpenASR(ctx, realtimeTranscriptionFixture(remote.URL, local), options)
			if err != nil {
				t.Fatal(err)
			}
			defer stream.Close()
			pcm := make([]byte, 16000)
			for i := 0; i < len(pcm); i += 2 {
				binary.LittleEndian.PutUint16(pcm[i:], 3000)
			}
			if err := stream.Send(ctx, pcm); err != nil {
				t.Fatal(err)
			}
			if local {
				if err := stream.Send(ctx, make([]byte, 16000)); err != nil {
					t.Fatal(err)
				}
			}
			for _, want := range []ASREvent{{Type: "item", ItemID: "one"}, {Type: "partial", ItemID: "one", Text: "实时"}, {Type: "partial", ItemID: "one", Text: "实时字幕"}, {Type: "final", ItemID: "one", Text: "实时字幕。"}} {
				got, err := stream.Read(ctx)
				if err != nil || got != want {
					t.Fatal(got, err)
				}
			}
		})
	}
}

func TestOpenAIRealtimeTranscriptionRejectsInvalidSessionsAndFailedItems(t *testing.T) {
	for _, kind := range []string{"initial-error", "failed-item", "missing-item", "unknown-event"} {
		t.Run(kind, func(t *testing.T) {
			remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				conn, err := websocket.Accept(w, r, nil)
				if err != nil {
					return
				}
				defer conn.CloseNow()
				_, _, _ = conn.Read(r.Context())
				event := map[string]string{"type": "error", "message": "private-provider-detail"}
				if kind != "initial-error" {
					_ = wsWrite(r.Context(), conn, map[string]string{"type": "session.updated"})
					event["type"] = map[string]string{"failed-item": "conversation.item.input_audio_transcription.failed", "missing-item": "conversation.item.input_audio_transcription.completed", "unknown-event": "unhandled"}[kind]
				}
				_ = wsWrite(r.Context(), conn, event)
				_, _, _ = conn.Read(r.Context())
			}))
			defer remote.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			stream, err := NewCompatibleProvider().OpenASR(ctx, realtimeTranscriptionFixture(remote.URL, false), DefaultVoiceSettings())
			if err == nil {
				defer stream.Close()
				_, err = stream.Read(ctx)
			}
			if err == nil || strings.Contains(err.Error(), "private-provider-detail") {
				t.Fatal("invalid event accepted or leaked", err)
			}
		})
	}
}
