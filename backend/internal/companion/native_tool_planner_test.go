package companion

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

type nativePlannerFixture struct {
	mode   string
	finals int
}

func (p *nativePlannerFixture) Stream(context.Context, Profile, []ModelMessage, func(string) error) error {
	return errors.New("JSON fallback must not be used")
}
func (p *nativePlannerFixture) GenerateNative(_ context.Context, _ Profile, in NativeRequest, _ func(NativeEvent) error) (NativeResponse, error) {
	if in.Choice == "none" {
		p.finals++
		last := in.Messages[len(in.Messages)-1]
		if len(last.Results) != 1 || last.Results[0].ID != "checked-call" || last.Results[0].Error || len(last.Results[0].Content) == 0 {
			return NativeResponse{}, errors.New("actual result was not returned")
		}
		if p.mode == "result-failure" {
			return NativeResponse{}, errors.New("network interrupted")
		}
		return NativeResponse{Text: "ack"}, nil
	}
	if p.mode == "clarify" {
		return NativeResponse{Calls: []NativeToolCall{{ID: "q", Name: "partner_ask_user", Arguments: json.RawMessage(`{"question":"几点提醒？"}`)}}}, nil
	}
	name := "clock.now"
	if p.mode == "write-denied" {
		name = "reminder.create"
	}
	for _, t := range in.Tools {
		if strings.HasPrefix(t.Description, name+"：") {
			return NativeResponse{Calls: []NativeToolCall{{ID: "checked-call", Name: t.Name, Arguments: json.RawMessage(`{"arguments":{},"user_requested":false}`)}}}, nil
		}
	}
	return NativeResponse{}, errors.New("declared tool missing")
}
func TestNativePlannerUsesExecutionGuardsAndReturnsActualResults(t *testing.T) {
	for _, kind := range []string{"read", "write-denied", "clarify", "result-failure"} {
		t.Run(kind, func(t *testing.T) {
			store := testStore(t)
			ctx := context.Background()
			settings := DefaultSettings()
			v := operationFixture("openai.responses", "chat", "server_stream", "https://fixture.invalid")
			op := v.Operations["selected"]
			op.Parameters.Generation = &GenerationOptions{NativeTools: true, ContextWindow: 32768, MaxOutputTokens: 2048}
			v.Operations["selected"] = op
			settings.Profiles = []Profile{v}
			settings.Endpoints = []ModelEndpoint{v.connections[v.EndpointID]}
			settings.Bindings = map[string]ModelBinding{"tools": {ModelID: v.ID, Operation: "selected"}}
			settings.Tools.Enabled = true
			conversation, e := store.CreateConversation(ctx)
			if e != nil {
				t.Fatal(e)
			}
			user, _, e := store.BeginMemoryTurn(ctx, conversation.ID, "现在几点？", nil, settings.Memory)
			if e != nil {
				t.Fatal(e)
			}
			provider := &nativePlannerFixture{mode: kind}
			server := NewServer(store, provider, Config{})
			runs, note := server.runChatTools(ctx, settings, v, conversation.ID, user, nil, func(string, any) error { return nil })
			var count int
			_ = store.db.QueryRow("SELECT count(*) FROM tool_runs WHERE message_id=$1", user.ID).Scan(&count)
			if kind == "write-denied" || kind == "clarify" {
				if count != 0 || len(runs) != 0 || provider.finals != 0 || note == "" {
					t.Fatal("unauthorized/unclear tool executed", count, runs, note)
				}
				return
			}
			if count != 1 || len(runs) != 1 || runs[0].State != "succeeded" || provider.finals != 1 {
				t.Fatal(count, runs, provider.finals, note)
			}
			if kind == "result-failure" && !strings.Contains(note, "不会重复执行") {
				t.Fatal(note)
			}
			if kind == "read" && note != "" {
				t.Fatal(note)
			}
		})
	}
}
