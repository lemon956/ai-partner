package companion

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func directMediaRequest(t *testing.T, handler func(http.ResponseWriter, *http.Request) error, id string, input any) []byte {
	t.Helper()
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "http://localhost/api/test", bytes.NewReader(mustJSON(input)))
	r.Header.Set("Content-Type", "application/json")
	r.SetPathValue("id", id)
	if e := handler(w, r); e != nil {
		t.Fatal(e)
	}
	return w.Body.Bytes()
}
func fixtureMP4() []byte {
	return []byte{0, 0, 0, 24, 'f', 't', 'y', 'p', 'm', 'p', '4', '2', 0, 0, 0, 0, 'm', 'p', '4', '2', 'i', 's', 'o', 'm'}
}
func mediaSettings(base string) Settings {
	s := DefaultSettings()
	s.Bindings = map[string]ModelBinding{}
	s.Memory.Enabled = false
	s.Memory.SummaryEnabled = false
	s.Tools.Enabled = false
	s.Endpoints = []ModelEndpoint{{ID: "media", Name: "媒体测试", Adapter: "compatible", BaseURL: base, Enabled: true, Auth: &EndpointAuth{Type: "none"}}}
	s.Profiles[0].EndpointID = "media"
	s.Profiles[0].Model = "text"
	add := func(id, cap, protocol, mode, kind string) {
		p := DefaultSettings().Profiles[0]
		p.ID = id
		p.Name = id
		p.EndpointID = "media"
		p.Kind = kind
		p.Capabilities = []string{cap}
		p.Operations = map[string]ModelOperation{cap: {Capability: cap, Protocol: protocol, Version: 1, Invocation: mode, EndpointID: "media", Parameters: OperationParameters{ModelID: id}}}
		s.Profiles = append(s.Profiles, p)
		s.Bindings[id] = ModelBinding{ModelID: id, Operation: cap, Invocation: mode}
	}
	add("video_understanding", "video_understanding", "volc.video_understanding", "request_response", "generation")
	add("video", "video", "volc.seedance", "async_poll", "video")
	return s
}
func TestAttachmentUploadRangesValidationAndConversationDeletion(t *testing.T) {
	s, c := testServer(t, fixtureProvider(), "media-owner")
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, _ := writer.CreateFormFile("file", "clip.mp4")
	part.Write(fixtureMP4())
	writer.Close()
	req, _ := http.NewRequest("POST", c.url+"/api/attachments", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+c.token)
	res, e := http.DefaultClient.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	defer res.Body.Close()
	var a MessageAttachment
	if res.StatusCode != 201 || json.NewDecoder(res.Body).Decode(&a) != nil || a.Kind != "video" {
		t.Fatal("upload", res.StatusCode, a)
	}
	req, _ = http.NewRequest("GET", c.url+"/api/attachments/"+a.ID, nil)
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Range", "bytes=0-7")
	res, e = http.DefaultClient.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	raw, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != 206 || len(raw) != 8 {
		t.Fatal("video seeking range", res.StatusCode, len(raw))
	}
	req, _ = http.NewRequest("GET", c.url+"/api/attachments/"+a.ID, nil)
	res, e = http.DefaultClient.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	res.Body.Close()
	if res.StatusCode != 401 {
		t.Fatal("unauthed attachment", res.StatusCode)
	}
	for _, bad := range [][]byte{[]byte("<script>alert(1)</script>"), []byte{0, 1, 2, 3}} {
		if _, _, e := attachmentKind(bad, "fake.mp4", "video/mp4"); e == nil {
			t.Fatal("accepted fake media")
		}
	}
	conversation, _ := s.Store.CreateConversation(context.Background())
	u, _, e := s.Store.beginTurn(context.Background(), conversation.ID, "分析视频", false, nil, nil, nil, []MessageAttachment{a})
	if e != nil {
		t.Fatal(e)
	}
	values, _ := s.Store.Messages(context.Background(), conversation.ID)
	if len(values) != 2 || len(values[0].Attachments) != 1 {
		t.Fatal("attachment missing from history")
	}
	if _, _, e = s.Store.beginTurn(context.Background(), conversation.ID, "再发", false, nil, nil, nil, []MessageAttachment{a}); e == nil {
		t.Fatal("attachment claimed twice")
	}
	if e = s.Store.DeleteConversation(context.Background(), conversation.ID); e != nil {
		t.Fatal(e)
	}
	var count int
	s.Store.db.QueryRow("SELECT count(*) FROM message_attachments WHERE message_id=$1", u.ID).Scan(&count)
	if count != 0 {
		t.Fatal("attachment not deleted with message")
	}
}

// 视频理解要能读取附件原内容，但文件中的文字不能自动被当成用户本人的事实存入记忆。
func TestVideoUnderstandingSendsOriginalVideoAndKeepsFileTextOutOfUserMemory(t *testing.T) {
	var videoSeen atomic.Bool
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if bytes.Contains(raw, []byte("data:video/mp4;base64,")) {
			videoSeen.Store(true)
		}
		writeJSON(w, 200, map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": "视频分析结果"}}}})
	}))
	defer remote.Close()
	provider := NewCompatibleProvider()
	s, c := testServer(t, provider, "")
	settings := mediaSettings(remote.URL)
	if e := s.Store.SaveSettings(context.Background(), settings); e != nil {
		t.Fatal(e)
	}
	a, e := s.Store.saveAttachment(context.Background(), "sample.mp4", "video/mp4", fixtureMP4(), "")
	if e != nil {
		t.Fatal(e)
	}
	conversation, _ := s.Store.CreateConversation(context.Background())
	raw := directMediaRequest(t, s.chat, conversation.ID, map[string]any{"content": "视频里是什么？", "attachments": []string{a.ID}})
	if !videoSeen.Load() || !bytes.Contains(raw, []byte("视频分析结果")) {
		t.Fatal("original video not sent to configured operation", string(raw))
	}
	doc, _ := s.Store.saveAttachment(context.Background(), "notes.txt", "text/plain", []byte("私人文件正文，不是用户身份事实"), "")
	c.request("POST", "/api/conversations/"+conversation.ID+"/messages", map[string]any{"content": "看看附件", "attachments": []string{doc.ID}}, 200)
	values, _ := s.Store.Messages(context.Background(), conversation.ID)
	if strings.Contains(values[2].Content, "私人文件正文") {
		t.Fatal("extracted file body became user memory evidence")
	}
}

// 验证任务、最终文件和助手消息之间的关联，同一次请求恢复时不能重复生成视频。
func TestVideoGenerationPersistsTaskDownloadsAndAvoidsDuplicateSubmission(t *testing.T) {
	var submitted atomic.Int32
	video := base64.StdEncoding.EncodeToString(fixtureMP4())
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			submitted.Add(1)
			writeJSON(w, 200, map[string]string{"id": "remote-video", "status": "queued"})
		} else {
			writeJSON(w, 200, map[string]any{"id": "remote-video", "status": "succeeded", "content": map[string]string{"video_url": "data:video/mp4;base64," + video}})
		}
	}))
	defer remote.Close()
	p := NewCompatibleProvider()
	s, c := testServer(t, p, "")
	settings := mediaSettings(remote.URL)
	if e := s.Store.SaveSettings(context.Background(), settings); e != nil {
		t.Fatal(e)
	}
	conversation, _ := s.Store.CreateConversation(context.Background())
	input := map[string]any{"prompt": "一只猫在草地上走路", "client_id": "video-fixture-one"}
	var result map[string]string
	raw := directMediaRequest(t, s.createVideoGeneration, conversation.ID, input)
	if e := json.Unmarshal(raw, &result); e != nil {
		t.Fatal(e)
	}
	id := result["id"]
	c.request("POST", "/api/conversations/"+conversation.ID+"/videos", input, 202)
	if submitted.Load() != 1 {
		t.Fatal("duplicate provider charge")
	}
	s.Store.db.Exec("UPDATE model_tasks SET next_poll_at=now(),lease_until='-infinity' WHERE id=$1", id)
	// New server/provider objects simulate resuming after the original request is gone.
	resumed := NewCompatibleProvider()
	resumed.TaskStore = s.Store
	if e := resumed.modelTaskStep(context.Background()); e != nil {
		t.Fatal(e)
	}
	values, _ := s.Store.Messages(context.Background(), conversation.ID)
	if len(values) != 2 || values[1].Status != "completed" || len(values[1].Attachments) != 1 || values[1].Attachments[0].Kind != "video" {
		t.Fatal("video not persisted", values)
	}
	a, _, e := s.Store.attachment(context.Background(), values[1].Attachments[0].ID)
	if e != nil || !bytes.Equal(a.Data, fixtureMP4()) {
		t.Fatal("video bytes not preserved", e)
	}
	c.request("GET", "/api/video-generations/"+id, nil, 200)
}
func TestVideoDownloadGuardAndVoiceNoiseDefaults(t *testing.T) {
	for _, f := range []struct {
		data       []byte
		name, mime string
	}{{append([]byte("OggS"), make([]byte, 32)...), "voice.ogg", "audio/ogg"}, {diagnosticWAV(make([]byte, 6400)), "voice.wav", "audio/wav"}, {[]byte("ID3fixture-audio"), "voice.mp3", "audio/mpeg"}} {
		kind, mime, e := attachmentKind(f.data, f.name, f.mime)
		if e != nil || kind != "audio" || mime != f.mime {
			t.Fatal("audio file misclassified", f.name, kind, mime, e)
		}
	}
	for _, address := range []string{"http://example.com/x.mp4", "https://user:secret@example.com/x.mp4", "javascript:alert(1)"} {
		if publicVideoURL(address) == nil {
			t.Fatal("unsafe video URL", address)
		}
	}
	if _, _, e := downloadOutputVideo(context.Background(), "https://127.0.0.1/private"); e == nil {
		t.Fatal("private video origin allowed")
	}
	options := DefaultVoiceSettings()
	if options.BargeInMode != "confirmed" || options.BargeInMinimumMS < 300 {
		t.Fatal("unsafe default interruption mode")
	}
	for _, text := range []string{"", "！", "啊", "嗯"} {
		if confirmedVoiceText(text) {
			t.Fatal("noise treated as confirmed speech", text)
		}
	}
	for _, text := range []string{"停", "等一下", "你好", "stop"} {
		if !confirmedVoiceText(text) {
			t.Fatal("valid interruption rejected", text)
		}
	}
	options.BargeInMode = "unknown"
	if options.Validate() == nil {
		t.Fatal("unknown interruption strategy accepted")
	}
}

// 自然对话触发视频任务后先记录异步状态，不能在产物尚未取得时声称生成完成。
func TestNaturalVideoRequestQueuesArtifactWithoutInventingCompletedVideo(t *testing.T) {
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]string{"id": "natural-video-task", "status": "queued"})
	}))
	defer remote.Close()
	planned := false
	provider := providerFunc(func(ctx context.Context, p Profile, m []ModelMessage, emit func(string) error) error {
		if len(m) > 0 && m[0].Content == replyMediaPrompt {
			planned = true
			return emit(`{"calls":[{"name":"generate_video","user_requested":true,"arguments":{"prompt":"树叶在微风中摇动，固定镜头"}}]}`)
		}
		return emit("其他合成测试回复")
	})
	s, _ := testServer(t, provider, "")
	if e := s.Store.SaveSettings(context.Background(), mediaSettings(remote.URL)); e != nil {
		t.Fatal(e)
	}
	conversation, _ := s.Store.CreateConversation(context.Background())
	raw := directMediaRequest(t, s.chat, conversation.ID, map[string]string{"content": "帮我生成一段树叶在风中摇动的视频"})
	values, e := s.Store.Messages(context.Background(), conversation.ID)
	if e != nil {
		t.Fatal(e)
	}
	if !planned || len(values) != 2 || values[1].Status != "completed" || len(values[1].Attachments) != 1 || values[1].Attachments[0].Kind != "video_job" {
		t.Fatal("semantic video request not queued", values)
	}
	if !bytes.Contains(raw, []byte("event: attachment")) || strings.Contains(values[1].Content, "已生成完成") {
		t.Fatal("task status was not emitted accurately")
	}
}
