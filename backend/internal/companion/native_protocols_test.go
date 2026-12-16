package companion

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream"
	"github.com/coder/websocket"
)

func encodedAWSModelEvent(t *testing.T, event, payload string) []byte {
	t.Helper()
	var output bytes.Buffer
	message := eventstream.Message{Headers: eventstream.Headers{{Name: ":message-type", Value: eventstream.StringValue("event")}, {Name: ":event-type", Value: eventstream.StringValue(event)}}, Payload: []byte(payload)}
	if err := eventstream.NewEncoder().Encode(&output, message); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}

func TestBedrockConverseUsesNativeMessagesAndEventStream(t *testing.T) {
	for _, mode := range []string{"request_response", "server_stream"} {
		t.Run(mode, func(t *testing.T) {
			remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if !strings.Contains(r.URL.Path, "/model/explicit-model/converse") {
					t.Error("model path not expanded", r.URL.Path)
				}
				var request struct {
					Messages []struct{ Content []map[string]json.RawMessage }
					System   []map[string]string
				}
				if json.NewDecoder(r.Body).Decode(&request) != nil || len(request.Messages) != 1 || len(request.Messages[0].Content) != 2 || len(request.System) != 1 {
					t.Error("native text/image/system contract lost")
				}
				if mode == "request_response" {
					writeJSON(w, 200, map[string]any{"output": map[string]any{"message": map[string]any{"content": []map[string]string{{"text": "原生结果"}}}}, "stopReason": "end_turn", "usage": map[string]int{"inputTokens": 7, "outputTokens": 3}})
					return
				}
				w.Header().Set("Content-Type", "application/vnd.amazon.eventstream")
				for _, event := range []struct{ kind, payload string }{{"messageStart", `{"role":"assistant"}`}, {"contentBlockDelta", `{"delta":{"text":"原生"}}`}, {"contentBlockDelta", `{"delta":{"text":"结果"}}`}, {"messageStop", `{"stopReason":"end_turn"}`}, {"metadata", `{"usage":{"inputTokens":7,"outputTokens":3}}`}} {
					_, _ = w.Write(encodedAWSModelEvent(t, event.kind, event.payload))
					w.(http.Flusher).Flush()
				}
			}))
			defer remote.Close()
			profile := operationFixture("bedrock.converse", "vision", mode, remote.URL)
			provider := NewCompatibleProvider()
			var usage UsageRecord
			provider.RecordUsage = func(_ context.Context, record UsageRecord) { usage = record }
			var result strings.Builder
			err := provider.StreamMultimodal(context.Background(), profile, []ModelMessage{{Role: "system", Content: "system"}, {Role: "user", Content: "question", Images: []ImageInput{{ContentType: "image/png", Data: testPixel}}}}, func(d ProviderDelta) error { result.WriteString(d.Text); return nil })
			if err != nil || result.String() != "原生结果" {
				t.Fatal(result.String(), err)
			}
			if usage.Input == nil || *usage.Input != 7 || usage.Output == nil || *usage.Output != 3 || usage.Total == nil || *usage.Total != 10 {
				t.Fatal("native token usage lost")
			}
		})
	}
}

func TestBedrockRejectsIncompleteCorruptAndOversizedEvents(t *testing.T) {
	partial := encodedAWSModelEvent(t, "contentBlockDelta", `{"delta":{"text":"partial"}}`)
	corrupt := append([]byte{}, partial...)
	corrupt[len(corrupt)-1] ^= 1
	huge := make([]byte, 12)
	binary.BigEndian.PutUint32(huge, 0xffffffff)
	for _, data := range [][]byte{partial, corrupt, huge, partial[:len(partial)-1]} {
		if err := consumeBedrockEvents(context.Background(), bytes.NewReader(data), JSONTransform{}, func([]byte) {}, func(ProviderDelta) error { return nil }); err == nil {
			t.Fatal("accepted incomplete or invalid EventStream")
		}
	}
}

func dashscopeFixture(address, capability, mode string) Profile {
	p := operationFixture("dashscope.asr.task", capability, mode, address)
	op := p.Operations["selected"]
	op.Parameters.Extra = map[string]any{"chunk_bytes": 512, "packet_interval_ms": 0}
	op.Media = MediaOptions{Container: "pcm", SampleRate: 16000, Channels: 1}
	p.Operations["selected"] = op
	return p
}

func TestDashscopeNativeTaskASRLiveAndFileLifecycle(t *testing.T) {
	for _, file := range []bool{false, true} {
		t.Run(map[bool]string{false: "live", true: "file"}[file], func(t *testing.T) {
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
						Action string `json:"action"`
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
				if init.Header.Action != "run-task" || init.Header.ID == "" || init.Payload.Task != "asr" || init.Payload.Function != "recognition" || init.Payload.Model != "explicit-model" {
					t.Error("task initialization incorrect")
				}
				wantFormat := "pcm"
				if file {
					wantFormat = "wav"
				}
				if init.Payload.Parameters["format"] != wantFormat {
					t.Error("actual recording format lost")
				}
				send := func(event string, sentence map[string]any) {
					_ = wsWrite(ctx, conn, map[string]any{"header": map[string]string{"event": event, "task_id": init.Header.ID}, "payload": map[string]any{"output": map[string]any{"sentence": sentence}}})
				}
				send("task-started", nil)
				var audio []byte
				for {
					kind, data, err := conn.Read(ctx)
					if err != nil {
						if !file {
							return
						}
						t.Error(err)
						return
					}
					if kind == websocket.MessageBinary {
						audio = append(audio, data...)
						if !file {
							break
						}
						continue
					}
					var end struct {
						Header struct {
							Action string `json:"action"`
							TaskID string `json:"task_id"`
						}
					}
					if json.Unmarshal(data, &end) != nil || end.Header.Action != "finish-task" || end.Header.TaskID != init.Header.ID {
						t.Error("audio finished without task finalization")
					}
					break
				}
				want := make([]byte, 1280)
				if file {
					want = silentWAV()
				}
				if !bytes.Equal(audio, want) {
					t.Error("audio changed or sent before ready")
				}
				send("result-generated", map[string]any{"begin_time": 0, "text": "尚未定稿", "sentence_end": false})
				send("result-generated", map[string]any{"begin_time": 0, "text": "语音定稿", "sentence_end": true})
				if file {
					send("task-finished", nil)
				} else {
					_, _, _ = conn.Read(ctx)
				}
			}))
			defer remote.Close()
			provider := NewCompatibleProvider()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if file {
				text, err := provider.Transcribe(ctx, dashscopeFixture(remote.URL, "stt", "request_response"), silentWAV(), "sample.wav")
				if err != nil || text != "语音定稿" {
					t.Fatal(text, err)
				}
				return
			}
			stream, err := provider.OpenASR(ctx, dashscopeFixture(remote.URL, "stt_stream", "duplex_stream"), DefaultVoiceSettings())
			if err != nil {
				t.Fatal(err)
			}
			defer stream.Close()
			if err := stream.Send(ctx, make([]byte, 1280)); err != nil {
				t.Fatal(err)
			}
			first, err := stream.Read(ctx)
			if err != nil || first.Type != "partial" {
				t.Fatal(first, err)
			}
			last, err := stream.Read(ctx)
			if err != nil || last.Type != "final" || last.Text != "语音定稿" || last.ItemID != first.ItemID {
				t.Fatal(last, err)
			}
		})
	}
}

func TestDashscopeTaskRejectsForeignTaskAndFailedStart(t *testing.T) {
	for _, event := range []string{"task-failed", "task-started"} {
		t.Run(event, func(t *testing.T) {
			remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				conn, err := websocket.Accept(w, r, nil)
				if err != nil {
					return
				}
				defer conn.CloseNow()
				_, _, _ = conn.Read(r.Context())
				_ = wsWrite(r.Context(), conn, map[string]any{"header": map[string]string{"event": event, "task_id": "foreign-task", "error_message": "private-upstream-secret"}})
			}))
			defer remote.Close()
			_, err := NewCompatibleProvider().OpenASR(context.Background(), dashscopeFixture(remote.URL, "stt_stream", "duplex_stream"), DefaultVoiceSettings())
			if err == nil || strings.Contains(err.Error(), "private-upstream-secret") {
				t.Fatal("task error accepted or leaked", err)
			}
		})
	}
}
