package companion

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

var nativeTestTool = NativeTool{Name: "lookup", Description: "look up", Schema: map[string]any{"type": "object", "properties": map[string]any{"q": map[string]string{"type": "string"}}}}

func TestNativeGenerationSevenProtocolRoundtrips(t *testing.T) {
	cases := []struct {
		id, complete, text string
		frames             []string
	}{
		{"openai.chat_completions", `{"choices":[{"message":{"role":"assistant","tool_calls":[{"id":"c1","type":"function","function":{"name":"lookup","arguments":"{\"q\":\"tea\"}"}}]},"finish_reason":"tool_calls"}]}`, `{"choices":[{"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}]}`, []string{`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"c1","function":{"name":"lookup","arguments":"{\"q\":"}}]}}]}`, `{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"tea\"}"}}]},"finish_reason":"tool_calls"}]}`}},
		{"openai.responses", `{"id":"r1","status":"completed","output":[{"type":"function_call","id":"i1","call_id":"c1","name":"lookup","arguments":"{\"q\":\"tea\"}"}]}`, `{"status":"completed","output":[{"type":"message","content":[{"type":"output_text","text":"ok"}]}]}`, []string{`{"type":"response.output_item.added","output_index":0,"item":{"type":"function_call","id":"i1","call_id":"c1","name":"lookup"}}`, `{"type":"response.function_call_arguments.delta","output_index":0,"delta":"{\"q\":\"tea\"}"}`, `{"type":"response.function_call_arguments.done","output_index":0,"arguments":"{\"q\":\"tea\"}"}`, `{"type":"response.completed","response":{"id":"r1","status":"completed"}}`}},
		{"anthropic.messages", `{"id":"r1","stop_reason":"tool_use","content":[{"type":"thinking","thinking":"private","signature":"signed"},{"type":"tool_use","id":"c1","name":"lookup","input":{"q":"tea"}}]}`, `{"stop_reason":"end_turn","content":[{"type":"text","text":"ok"}]}`, []string{`{"type":"content_block_start","index":0,"content_block":{"type":"thinking","thinking":"","signature":""}}`, `{"type":"content_block_delta","index":0,"delta":{"type":"thinking_delta","thinking":"private"}}`, `{"type":"content_block_delta","index":0,"delta":{"type":"signature_delta","signature":"signed"}}`, `{"type":"content_block_start","index":1,"content_block":{"type":"tool_use","id":"c1","name":"lookup","input":{}}}`, `{"type":"content_block_delta","index":1,"delta":{"type":"input_json_delta","partial_json":"{\"q\":\"tea\"}"}}`, `{"type":"content_block_stop","index":1}`, `{"type":"message_delta","delta":{"stop_reason":"tool_use"}}`, `{"type":"message_stop"}`}},
		{"gemini.generate_content", `{"candidates":[{"content":{"role":"model","parts":[{"thoughtSignature":"signed","functionCall":{"id":"c1","name":"lookup","args":{"q":"tea"}}}]},"finishReason":"STOP"}]}`, `{"candidates":[{"content":{"role":"model","parts":[{"text":"ok"}]},"finishReason":"STOP"}]}`, []string{`{"candidates":[{"content":{"role":"model","parts":[{"thoughtSignature":"signed","functionCall":{"id":"c1","name":"lookup","args":{"q":"tea"}}}]},"finishReason":"STOP"}]}`}},
		{"gemini.interactions", `{"id":"r1","status":"requires_action","steps":[{"type":"function_call","id":"c1","name":"lookup","arguments":{"q":"tea"}}]}`, `{"status":"completed","steps":[{"type":"model_output","content":[{"type":"text","text":"ok"}]}]}`, []string{`{"event_type":"step.start","index":0,"step":{"type":"function_call","id":"c1","name":"lookup","arguments":{}}}`, `{"event_type":"step.delta","index":0,"delta":{"type":"arguments_delta","arguments":"{\"q\":\"tea\"}"}}`, `{"event_type":"step.stop","index":0}`, `{"event_type":"interaction.completed","interaction":{"id":"r1","status":"requires_action"}}`}},
		{"bedrock.converse", `{"output":{"message":{"role":"assistant","content":[{"toolUse":{"toolUseId":"c1","name":"lookup","input":{"q":"tea"}}}]}},"stopReason":"tool_use"}`, `{"output":{"message":{"role":"assistant","content":[{"text":"ok"}]}},"stopReason":"end_turn"}`, []string{`{"contentBlockIndex":0,"start":{"toolUse":{"toolUseId":"c1","name":"lookup"}}}`, `{"contentBlockIndex":0,"delta":{"toolUse":{"input":"{\"q\":\"tea\"}"}}}`, `{"contentBlockIndex":0}`, `{"stopReason":"tool_use"}`}},
		{"ollama.chat", `{"message":{"role":"assistant","tool_calls":[{"id":"c1","function":{"name":"lookup","arguments":{"q":"tea"}}}]},"done":true}`, `{"message":{"role":"assistant","content":"ok"},"done":true}`, []string{`{"message":{"role":"assistant","tool_calls":[{"id":"c1","function":{"name":"lookup","arguments":{"q":"tea"}}}]},"done":true}`}},
	}
	for _, tc := range cases {
		for _, mode := range []string{"request_response", "server_stream"} {
			t.Run(tc.id+"/"+mode, func(t *testing.T) {
				count := 0
				remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					raw, _ := io.ReadAll(r.Body)
					if !json.Valid(raw) {
						t.Error("bad request")
					}
					count++
					if count == 1 && !strings.Contains(string(raw), "lookup") {
						t.Error("missing native declaration")
					}
					if count == 2 {
						if tc.id == "bedrock.converse" && !strings.Contains(string(raw), "toolConfig") {
							t.Error("Converse continuation lost required tool declarations")
						}
						if tc.id == "openai.chat_completions" && strings.Contains(string(raw), "tool_name") {
							t.Error("Chat Completions received Ollama tool_name")
						}
						if !strings.Contains(string(raw), "c1") || !strings.Contains(string(raw), "result-value") {
							t.Error("tool result lost", string(raw))
						}
						if (tc.id == "anthropic.messages" || tc.id == "gemini.generate_content") && !strings.Contains(string(raw), "signed") {
							t.Error("provider signature lost")
						}
					}
					if mode == "request_response" || count == 2 {
						w.Header().Set("Content-Type", "application/json")
						data := tc.complete
						if count == 2 {
							data = tc.text
						}
						fmt.Fprint(w, data)
						return
					}
					if tc.id == "bedrock.converse" {
						w.Header().Set("Content-Type", "application/vnd.amazon.eventstream")
						for i, frame := range tc.frames {
							_, _ = w.Write(encodedAWSModelEvent(t, []string{"contentBlockStart", "contentBlockDelta", "contentBlockStop", "messageStop"}[i], frame))
						}
						return
					}
					if tc.id == "ollama.chat" {
						w.Header().Set("Content-Type", "application/x-ndjson")
						for _, frame := range tc.frames {
							fmt.Fprintln(w, frame)
						}
						return
					}
					w.Header().Set("Content-Type", "text/event-stream")
					for _, frame := range tc.frames {
						fmt.Fprintf(w, "data: %s\n\n", frame)
					}
				}))
				defer remote.Close()
				p := NewCompatibleProvider()
				profile := operationFixture(tc.id, "chat", mode, remote.URL)
				input := NativeRequest{Messages: []NativeMessage{{Role: "user", Text: "lookup tea"}}, Tools: []NativeTool{nativeTestTool}}
				response, e := p.GenerateNative(context.Background(), profile, input, nil)
				if e != nil || len(response.Calls) != 1 {
					t.Fatal(response, e)
				}
				call := response.Calls[0]
				if call.ID != "c1" || call.Name != "lookup" || string(call.Arguments) != `{"q":"tea"}` {
					t.Fatal("bad native call", call)
				}
				op := profile.Operations["selected"]
				op.Invocation = "request_response"
				profile.Operations["selected"] = op
				input.Messages = append(input.Messages, response.AssistantMessage(), NativeMessage{Role: "tool", Results: []NativeToolResult{{ID: call.ID, Name: call.Name, Content: json.RawMessage(`{"value":"result-value"}`)}}})
				input.Choice = "none"
				response, e = p.GenerateNative(context.Background(), profile, input, nil)
				if e != nil || response.Text != "ok" || count != 2 {
					t.Fatal(response, e, count)
				}
			})
		}
	}
}
func TestNativeCollectorRejectsIncompleteUndeclaredAndConflictingCalls(t *testing.T) {
	for _, kind := range []string{"truncated", "bad-json", "foreign", "duplicate", "changed-name", "late", "missing-id"} {
		t.Run(kind, func(t *testing.T) {
			c := newNativeCollector(NativeRequest{Tools: []NativeTool{nativeTestTool}}, nil)
			name := "lookup"
			if kind == "foreign" {
				name = "delete_all"
			}
			id := "c"
			if kind == "missing-id" {
				id = ""
				c.response.Protocol = "openai.responses"
			}
			err := c.event(NativeEvent{Type: "tool.start", Index: "0", ID: id, Name: name, Arguments: json.RawMessage(`{"q":"tea"}`)})
			if kind == "bad-json" {
				err = c.event(NativeEvent{Type: "tool.end", Index: "0", Arguments: json.RawMessage(`{"q":`)})
			}
			if kind == "duplicate" {
				err = c.event(NativeEvent{Type: "tool.end", Index: "1", ID: "c", Name: name, Arguments: json.RawMessage(`{}`)})
			}
			if kind == "changed-name" {
				err = c.event(NativeEvent{Type: "tool.delta", Index: "0", Name: "other"})
			}
			if kind != "truncated" && err == nil {
				err = c.event(NativeEvent{Type: "done"})
			}
			if kind == "late" && err == nil {
				err = c.event(NativeEvent{Type: "tool.delta", Index: "0", Delta: "x"})
			}
			if err == nil {
				_, err = c.finish()
			}
			if err == nil {
				t.Fatal("unsafe tool event accepted")
			}
		})
	}
}
func TestNativeTruncatedStopReasonsRejected(t *testing.T) {
	for _, x := range []struct{ id, data string }{{"openai.chat_completions", `{"choices":[{"delta":{"content":"cut"},"finish_reason":"length"}]}`}, {"anthropic.messages", `{"type":"message_delta","delta":{"stop_reason":"max_tokens"}}`}} {
		c := newNativeCollector(NativeRequest{}, nil)
		e := decodeNativeFrame(x.id, "", []byte(x.data), true, c)
		if x.id == "anthropic.messages" && e == nil {
			e = decodeNativeFrame(x.id, "", []byte(`{"type":"message_stop"}`), true, c)
		}
		if e == nil {
			t.Fatal("accepted truncated", x.id)
		}
	}
}
