package companion

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestMediaToolBatchValidation(t *testing.T) {
	turn := (&Server{}).newMediaTurn(purposeFixtureSettings("http://fixture"))
	img := PlannedCall{Name: "generate_image", UserRequested: true, Arguments: mustJSON(generationArgs{Prompt: "把刚才的盆栽画成水彩"})}
	for _, plan := range []ToolPlan{
		{Calls: []PlannedCall{img, img}},
		{Calls: []PlannedCall{{Name: img.Name, Arguments: img.Arguments}}},
		{Calls: []PlannedCall{{Name: img.Name, UserRequested: true, Arguments: mustJSON(generationArgs{Prompt: " "})}}},
		{Reply: "unknown"},
	} {
		if turn.prepare(plan) == nil {
			t.Fatal("invalid plan accepted", plan)
		}
	}
	if err := turn.prepare(ToolPlan{Calls: []PlannedCall{img}, Reply: "text"}); err != nil || turn.args[img.Name].Prompt != "把刚才的盆栽画成水彩" || len(turn.reply.Modalities) != 1 || turn.reply.Modalities[0] != "text" {
		t.Fatal(err, turn)
	}
}

func TestOrdinaryChatRoutesModelSelectedImageAndAudioAndReloads(t *testing.T) {
	var images, speech atomic.Int32
	var spoken string
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/image" {
			images.Add(1)
			writeJSON(w, 200, map[string]any{"images": []ImageInput{{ContentType: "image/png", Data: testPixel}}})
			return
		}
		if r.URL.Path == "/tts" {
			speech.Add(1)
			var body struct {
				Text string `json:"text"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			spoken = body.Text
			writeJSON(w, 200, map[string]any{"audio": map[string]string{"data": base64.StdEncoding.EncodeToString(pcmWAV(make([]byte, 16000))), "content_type": "audio/wav"}})
			return
		}
		http.Error(w, "unexpected", 500)
	}))
	defer remote.Close()
	store := testStore(t)
	settings := purposeFixtureSettings(remote.URL)
	settings.Memory.Enabled, settings.Tools.Enabled = false, false
	if e := store.SaveSettings(context.Background(), settings); e != nil {
		t.Fatal(e)
	}
	provider := providerFunc(func(ctx context.Context, p Profile, m []ModelMessage, emit func(string) error) error {
		if m[0].Content == replyMediaPrompt {
			return emit(`{"calls":[{"name":"generate_image","user_requested":true,"arguments":{"prompt":"水彩风格的盆栽"}}],"reply":"text_speech"}`)
		}
		return emit("这是为你画的盆栽。<")
	})
	app := NewServer(store, provider, Config{AccessToken: "owner"})
	host := httptest.NewServer(app)
	defer host.Close()
	defer app.Shutdown(context.Background())
	client := testClient{t: t, url: host.URL, token: "owner"}
	c := decoded[Conversation](t, client.request("POST", "/api/conversations", nil, 201))
	sse := string(client.request("POST", "/api/conversations/"+c.ID+"/messages", map[string]any{"content": "把刚才的盆栽画出来，顺便念给我听", "mode": "chat"}, 200))
	for _, want := range []string{"event: image", "event: audio", `"status":"completed"`} {
		if !strings.Contains(sse, want) {
			t.Fatal(want, sse)
		}
	}
	if images.Load() != 1 || speech.Load() != 1 || spoken != "这是为你画的盆栽。<" {
		t.Fatal("routing or trailing synthesis text", images.Load(), speech.Load(), spoken)
	}
	rows := decoded[[]Message](t, client.request("GET", "/api/conversations/"+c.ID+"/messages", nil, 200))
	if len(rows) != 2 || len(rows[1].Images) != 1 || rows[1].Audio == nil || rows[1].Status != "completed" {
		t.Fatal(rows)
	}
	client.request("GET", "/api/messages/"+rows[1].ID+"/audio", nil, 200)
	client.token = ""
	client.request("GET", "/api/messages/"+rows[1].ID+"/audio", nil, 401)
}

func TestGenericChatNativeMediaOnlyPersistsAndUsesActualAudioMIME(t *testing.T) {
	audio := []byte("ID3\x04\x00\x00\x00\x00\x00\x00fixture")
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"images": []ImageInput{{ContentType: "image/png", Data: testPixel}}, "audio": map[string]string{"data": base64.StdEncoding.EncodeToString(audio), "content_type": "audio/mpeg", "name": "模型语音"}})
	}))
	defer remote.Close()
	settings := invocationSettings(remote.URL)
	settings.Memory.Enabled, settings.Tools.Enabled = false, false
	op := settings.Profiles[0].Operations["chat"]
	op.Protocol, op.Invocation, op.Invocations = "generic.http_json", "request_response", []string{"request_response"}
	settings.Profiles[0].Operations["chat"] = op
	for _, role := range []string{"chat", "memory"} {
		b := settings.Bindings[role]
		b.Invocation = "request_response"
		settings.Bindings[role] = b
	}
	store := testStore(t)
	if e := store.SaveSettings(context.Background(), settings); e != nil {
		t.Fatal(e)
	}
	app := NewServer(store, NewCompatibleProvider(), Config{AccessToken: "owner"})
	defer app.Shutdown(context.Background())
	host := httptest.NewServer(app)
	defer host.Close()
	client := testClient{t: t, url: host.URL, token: "owner"}
	c := decoded[Conversation](t, client.request("POST", "/api/conversations", nil, 201))
	sse := string(client.request("POST", "/api/conversations/"+c.ID+"/messages", map[string]any{"content": "给我一个多模态回复"}, 200))
	if !strings.Contains(sse, "event: image") || !strings.Contains(sse, "event: audio") || !strings.Contains(sse, `"status":"completed"`) {
		t.Fatal(sse)
	}
	rows, e := store.Messages(context.Background(), c.ID)
	if e != nil || len(rows) != 2 || rows[1].Content != "" || rows[1].Audio == nil || rows[1].Audio.ContentType != "audio/mpeg" {
		t.Fatal(rows, e)
	}
	r, _ := http.NewRequest("GET", host.URL+"/api/messages/"+rows[1].ID+"/audio", nil)
	r.Header.Set("Authorization", "Bearer owner")
	response, e := http.DefaultClient.Do(r)
	if e != nil {
		t.Fatal(e)
	}
	defer response.Body.Close()
	if response.Header.Get("Content-Type") != "audio/mpeg" || response.Header.Get("Cache-Control") != "private, no-store" {
		t.Fatal(response.Header)
	}
	if data := client.request("GET", "/api/messages/"+rows[1].ID+"/audio", nil, 200); !bytes.Equal(data, audio) {
		t.Fatal("audio altered")
	}
	if _, e = store.saveAssistantAudio(context.Background(), rows[1].ID, ReplyAudio{Data: audio, ContentType: "audio/mpeg"}); e == nil {
		t.Fatal("late audio overwrote completed message")
	}
}

func TestGenericMultimodalValidationAndTextOnlyIsolation(t *testing.T) {
	for _, output := range []map[string]any{
		{"audio": map[string]string{"data": "brokenbase64", "content_type": "audio/wav"}},
		{"audio": map[string]string{"data": base64.StdEncoding.EncodeToString([]byte("not a wav")), "content_type": "audio/wav"}},
		{"images": []ImageInput{{ContentType: "image/jpeg", Data: testPixel}}},
	} {
		adapter := normalizedProtocolAdapter(ProtocolDefinition{}, func(_ context.Context, _ *CompatibleProvider, _ Profile, _ map[string]any, emit func(map[string]any) error) error {
			return emit(output)
		})
		if e := adapter.Chat(context.Background(), NewCompatibleProvider(), Profile{}, nil, func(ProviderDelta) error { t.Fatal("invalid artifact emitted"); return nil }); e == nil {
			t.Fatal("invalid artifact accepted")
		}
	}
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"audio": map[string]string{"data": base64.StdEncoding.EncodeToString(pcmWAV(make([]byte, 8000))), "content_type": "audio/wav"}})
	}))
	defer remote.Close()
	p := operationFixture("generic.http_json", "chat", "request_response", remote.URL)
	e := p.connections[p.EndpointID]
	e.Auth = &EndpointAuth{Type: "none"}
	p.connections[p.EndpointID] = e
	if err := NewCompatibleProvider().Stream(context.Background(), p, nil, func(string) error { return nil }); err == nil {
		t.Fatal("memory/planner accepted native audio instead of text")
	}
	if e := validateReplyAudio(nil, "audio/wav"); e == nil {
		t.Fatal("empty audio accepted")
	}
	if e := validateReplyAudio(make([]byte, maxAudioBytes+1), "audio/wav"); e == nil {
		t.Fatal("oversized audio accepted")
	}
}

func TestReplyPlannerCancellationFallsBackWithoutMediaWork(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	app := &Server{Provider: providerFunc(func(ctx context.Context, _ Profile, _ []ModelMessage, _ func(string) error) error { return ctx.Err() })}
	settings := purposeFixtureSettings("http://fixture")
	settings.Tools.Enabled = false
	turn := app.newMediaTurn(settings)
	app.runAgentTools(ctx, settings, settings.Profile("chat"), "", Message{Content: "画一幅画"}, nil, nil, turn, &toolInspection{})
	if len(turn.reply.Modalities) != 1 || turn.reply.Modalities[0] != "text" {
		t.Fatal(turn.reply)
	}
	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Fatal(ctx.Err())
	}
}

func TestPlannedMediaOnlyRepliesHonorOutputKinds(t *testing.T) {
	for _, kind := range []string{"image", "audio"} {
		t.Run(kind, func(t *testing.T) {
			store := testStore(t)
			settings := purposeFixtureSettings(purposeFixtureRemote(t).URL)
			settings.Memory.Enabled, settings.Tools.Enabled = false, false
			if e := store.SaveSettings(context.Background(), settings); e != nil {
				t.Fatal(e)
			}
			textCalls := 0
			provider := providerFunc(func(ctx context.Context, p Profile, m []ModelMessage, emit func(string) error) error {
				if m[0].Content == replyMediaPrompt {
					if kind == "image" {
						return emit(`{"calls":[{"name":"generate_image","user_requested":true,"arguments":{"prompt":"盆栽"}}]}`)
					}
					return emit(`{"calls":[],"reply":"speech"}`)
				}
				textCalls++
				return emit("语音中的完整文字")
			})
			app := NewServer(store, provider, Config{})
			defer app.Shutdown(context.Background())
			host := httptest.NewServer(app)
			defer host.Close()
			client := testClient{t: t, url: host.URL}
			conversation := decoded[Conversation](t, client.request("POST", "/api/conversations", nil, 201))
			sse := string(client.request("POST", "/api/conversations/"+conversation.ID+"/messages", map[string]any{"content": "根据上下文决定如何回复"}, 200))
			if strings.Contains(sse, "event: delta") || !strings.Contains(sse, `"status":"completed"`) {
				t.Fatal("unexpected primary text", sse)
			}
			messages, e := store.Messages(context.Background(), conversation.ID)
			if e != nil || len(messages) != 2 {
				t.Fatal(messages, e)
			}
			if kind == "image" {
				if textCalls != 0 || messages[1].Content != "" || len(messages[1].Images) != 1 {
					t.Fatal("image-only called extra chat", textCalls, messages)
				}
			} else {
				if textCalls != 1 || messages[1].Audio == nil || !messages[1].Audio.TranscriptOnly || messages[1].Content != "语音中的完整文字" || !strings.Contains(sse, `"transcript":"语音中的完整文字"`) {
					t.Fatal("audio-only lost hidden context transcript", sse, messages)
				}
			}
		})
	}
}
