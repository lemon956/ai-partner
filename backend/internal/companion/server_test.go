package companion

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type providerFunc func(context.Context, Profile, []ModelMessage, func(string) error) error

func (f providerFunc) Stream(ctx context.Context, profile Profile, messages []ModelMessage, emit func(string) error) error {
	return f(ctx, profile, messages, emit)
}

// 使用固定模型响应区分意图判断、记忆提取和聊天请求，让测试专注于服务端流程且无需真实模型凭据。
func fixtureProvider() ChatProvider {
	return providerFunc(func(ctx context.Context, p Profile, messages []ModelMessage, emit func(string) error) error {
		if messages[0].Content == memoryIntentPrompt {
			return emit(`{"action":"remember","confidence":0.95}`)
		}
		if messages[0].Content == automaticMemoryPrompt {
			var input struct {
				Messages         []EvidenceMessage `json:"messages"`
				RequestMessageID string            `json:"request_message_id"`
			}
			_ = json.Unmarshal([]byte(messages[1].Content), &input)
			id := input.RequestMessageID
			raw, _ := json.Marshal(MemoryExtraction{ExplicitIntent: true, Operations: []MemoryOperation{{Action: "upsert", Key: "user.coffee", Content: "用户不喝咖啡", Kind: "preference", SourceIDs: []string{id}, Confidence: .95, Importance: .6}}})
			return emit(string(raw))
		}
		if messages[0].Content == conversationSummaryPrompt {
			return emit(`{"summary":"用户谈到不喝咖啡","working_state":{"topic":"日常偏好","goal":"","constraints":[],"open_questions":[]}}`)
		}
		if messages[0].Content == extractionPrompt {
			return emit(`{"memories":[{"content":"用户不喝咖啡","kind":"preference"}]}`)
		}
		if err := emit("听到你说的了。"); err != nil {
			return err
		}
		return emit("我们可以慢慢聊。")
	})
}

// 数据库用例共用此初始化入口。应使用专门的测试数据库，避免测试清理或迁移影响日常会话。
func testStore(t *testing.T) *Store {
	t.Helper()
	connection := os.Getenv("PARTNER_TEST_DATABASE_URL")
	if connection == "" {
		t.Skip("set PARTNER_TEST_DATABASE_URL to run real PostgreSQL + pgvector integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	admin, err := sql.Open("pgx", connection)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.ExecContext(ctx, "CREATE EXTENSION IF NOT EXISTS vector"); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	schema := "partner_test_" + identifier()
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	parsed, err := url.Parse(connection)
	if err != nil {
		t.Fatal(err)
	}
	query := parsed.Query()
	query.Set("search_path", schema+",public")
	parsed.RawQuery = query.Encode()
	store, err := OpenStore(ctx, parsed.String())
	if err != nil {
		_, _ = admin.Exec("DROP SCHEMA " + schema + " CASCADE")
		admin.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		store.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := admin.ExecContext(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
		admin.Close()
	})
	return store
}

type testClient struct {
	t           *testing.T
	url         string
	token       string
	adminCookie *http.Cookie
	adminFor    string
}

// Existing business tests use a session fixture. Authentication itself is
// exercised through the password endpoint in the account tests.
func (c testClient) withAdmin(store *Store) testClient {
	c.t.Helper()
	value, err := newSessionToken("pa_")
	if err != nil {
		c.t.Fatal(err)
	}
	srv := Server{Config: Config{AccessToken: c.token}}
	if _, err = store.db.Exec("INSERT INTO auth_sessions(token_hash,owner_hash,kind,expires_at) VALUES($1,$2,'admin',now()+interval '1 hour')", digest([]byte(value)), srv.ownerHash()); err != nil {
		c.t.Fatal(err)
	}
	c.adminCookie = &http.Cookie{Name: adminSessionCookie, Value: value}
	c.adminFor = c.token
	return c
}

func (c testClient) request(method, path string, value any, expected int) []byte {
	c.t.Helper()
	var body io.Reader
	if value != nil {
		data, err := json.Marshal(value)
		if err != nil {
			c.t.Fatal(err)
		}
		body = bytes.NewReader(data)
	}
	request, err := http.NewRequest(method, c.url+path, body)
	if err != nil {
		c.t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	if c.adminCookie != nil && c.token == c.adminFor && (strings.HasPrefix(path, "/api/admin/") || path == "/api/auth/bridge" || (path == "/api/settings" && method != "GET")) {
		request.AddCookie(c.adminCookie)
	} else if c.token != "" {
		request.Header.Set("Authorization", "Bearer "+c.token)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		c.t.Fatal(err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	if response.StatusCode != expected {
		c.t.Fatalf("%s %s: want %d, got %d: %s", method, path, expected, response.StatusCode, data)
	}
	return data
}

func decoded[T any](t *testing.T, data []byte) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatalf("decode %s: %v", data, err)
	}
	return value
}

func testServer(t *testing.T, provider ChatProvider, token string) (*Server, testClient) {
	t.Helper()
	store := testStore(t)
	settings := DefaultSettings()
	settings.Profiles[0].BaseURL, settings.Profiles[0].Model = "http://fixture.invalid/v1", "test-model"
	if err := store.SaveSettings(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
	server := NewServer(store, provider, Config{AccessToken: token, AllowedOrigins: []string{"http://localhost:5173"}, FrontendDir: t.TempDir()})
	transport := httptest.NewServer(server)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = server.Shutdown(ctx)
		transport.Close()
	})
	return server, testClient{t: t, url: transport.URL, token: token}.withAdmin(store)
}

type streamEvent struct {
	Event string
	Data  json.RawMessage
}

func parseEvents(t *testing.T, data []byte) []streamEvent {
	t.Helper()
	var result []streamEvent
	for _, frame := range strings.Split(string(data), "\n\n") {
		if strings.TrimSpace(frame) == "" {
			continue
		}
		lines := strings.Split(frame, "\n")
		if len(lines) != 2 || !strings.HasPrefix(lines[0], "event: ") || !strings.HasPrefix(lines[1], "data: ") {
			t.Fatalf("invalid SSE frame: %q", frame)
		}
		result = append(result, streamEvent{strings.TrimPrefix(lines[0], "event: "), json.RawMessage(strings.TrimPrefix(lines[1], "data: "))})
	}
	return result
}

// 从事件流一直检查到自动识别记忆意图及落库，防止只验证模型有输出却遗漏了队列处理。
func TestConversationStreamAutomaticExplicitMemory(t *testing.T) {
	server, client := testServer(t, fixtureProvider(), "")
	if data := client.request("GET", "/api/conversations", nil, 200); strings.TrimSpace(string(data)) != "[]" {
		t.Fatalf("empty collection must be []: %s", data)
	}
	conversation := decoded[Conversation](t, client.request("POST", "/api/conversations", nil, 201))
	events := parseEvents(t, client.request("POST", "/api/conversations/"+conversation.ID+"/messages", map[string]any{"content": "请记住，我不喝咖啡"}, 200))
	if len(events) != 4 || events[0].Event != "start" || events[3].Event != "done" {
		t.Fatalf("unexpected events: %+v", events)
	}
	done := decoded[map[string]any](t, events[3].Data)
	if done["status"] != "completed" || done["memory_queued"] != true {
		t.Fatalf("unexpected completion: %+v", done)
	}
	messages := decoded[[]Message](t, client.request("GET", "/api/conversations/"+conversation.ID+"/messages", nil, 200))
	if len(messages) != 2 || messages[1].Content != "听到你说的了。我们可以慢慢聊。" || messages[1].Status != "completed" {
		t.Fatalf("unexpected messages: %+v", messages)
	}
	worker := MemoryWorker{Store: server.Store, Provider: fixtureProvider()}
	for range 2 {
		if _, err := worker.RunOnce(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	memories := decoded[[]Memory](t, client.request("GET", "/api/memories", nil, 200))
	if len(memories) != 1 || memories[0].Status != "active" || memories[0].SourceContent == nil || *memories[0].SourceContent != "请记住，我不喝咖啡" {
		t.Fatalf("unexpected memory: %+v", memories)
	}
	recalled, err := server.Store.Recall(context.Background(), "咖啡")
	if err != nil || len(recalled) != 1 {
		t.Fatalf("automatic memory not recalled: %+v, %v", recalled, err)
	}
	settings, _ := server.Store.Settings(context.Background())
	contextMessages, _, err := BuildContext(context.Background(), server.Store, settings, conversation.ID, "咖啡")
	if err != nil || !strings.Contains(contextMessages[0].Content, "用户不喝咖啡") {
		t.Fatalf("context missing memory: %v", err)
	}
}

func TestForgetAndCorrectInvalidateVectorsAndStaleExtraction(t *testing.T) {
	server, client := testServer(t, fixtureProvider(), "")
	ctx := context.Background()
	conversation, _ := server.Store.CreateConversation(ctx)
	user, assistant, err := server.Store.BeginTurn(ctx, conversation.ID, "我住在上海", true)
	if err != nil {
		t.Fatal(err)
	}
	memory, err := server.Store.AddMemory(ctx, "用户住在上海", "fact", user.ID, "active")
	if err != nil {
		t.Fatal(err)
	}
	_, err = server.Store.db.Exec(`INSERT INTO memory_embeddings(memory_id,model,version,dimensions,embedding)
		VALUES($1,'test-embedding','v1',3,'[0.1,0.2,0.3]')`, memory.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.request("PUT", "/api/memories/"+memory.ID, MemoryInput{"用户目前住在杭州", "fact"}, 200)
	var count int
	if err := server.Store.db.QueryRow("SELECT count(*) FROM memory_embeddings WHERE memory_id=$1", memory.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("stale vector retained: %d, %v", count, err)
	}
	old := decoded[[]Memory](t, client.request("GET", "/api/memories?q=上海", nil, 200))
	if len(old) != 0 {
		t.Fatalf("old full-text index retained: %+v", old)
	}
	if candidate, err := server.Store.AddMemory(ctx, "用户居住在上海", "fact", user.ID, "pending"); err != nil || candidate != nil {
		t.Fatalf("stale extraction accepted: %+v %v", candidate, err)
	}
	client.request("DELETE", "/api/memories/"+memory.ID, nil, 204)
	if queued, err := server.Store.FinishTurn(ctx, assistant.ID, "好的", "completed", user.ID); err != nil || queued {
		t.Fatalf("forgotten source queued again: %v %v", queued, err)
	}
	messages, _ := server.Store.Messages(ctx, conversation.ID)
	if messages[0].Content != "我住在上海" {
		t.Fatal("forgetting unexpectedly removed original conversation")
	}
}

func TestDeleteConversationCascadesSourceMemoryJobsAndVectors(t *testing.T) {
	server, client := testServer(t, fixtureProvider(), "")
	ctx := context.Background()
	conversation := decoded[Conversation](t, client.request("POST", "/api/conversations", nil, 201))
	client.request("POST", "/api/conversations/"+conversation.ID+"/messages", map[string]any{"content": "请记住，我不喝咖啡"}, 200)
	for range 2 {
		if _, err := (&MemoryWorker{Store: server.Store, Provider: fixtureProvider()}).RunOnce(ctx); err != nil {
			t.Fatal(err)
		}
	}
	memories, _ := server.Store.Memories(ctx, "", "all")
	if len(memories) != 1 {
		t.Fatal("missing derived memory")
	}
	_, err := server.Store.db.Exec(`INSERT INTO memory_embeddings(memory_id,model,version,dimensions,embedding) VALUES($1,'test','v1',2,'[1,0]')`, memories[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	client.request("POST", "/api/memories", map[string]string{"content": "手动留下的记忆"}, 201)
	client.request("DELETE", "/api/conversations/"+conversation.ID, nil, 204)
	remaining := decoded[[]Memory](t, client.request("GET", "/api/memories", nil, 200))
	if len(remaining) != 1 || remaining[0].Content != "手动留下的记忆" {
		t.Fatalf("cascade failed: %+v", remaining)
	}
	counts, _ := server.Store.JobCounts(ctx)
	if len(counts) != 0 {
		t.Fatal("source jobs were retained")
	}
	var count int
	if err := server.Store.db.QueryRow("SELECT count(*) FROM memory_embeddings").Scan(&count); err != nil || count != 0 {
		t.Fatal("source vectors were retained")
	}
}

func TestPrivateTurnSkipsMemoryAndFailedStreamStillClassifiesIntent(t *testing.T) {
	for _, failure := range []bool{false, true} {
		t.Run(map[bool]string{false: "private", true: "provider-failure"}[failure], func(t *testing.T) {
			provider := providerFunc(func(ctx context.Context, p Profile, messages []ModelMessage, emit func(string) error) error {
				if err := emit("部分回复"); err != nil {
					return err
				}
				if failure {
					return ProviderError("测试服务中断")
				}
				return nil
			})
			server, client := testServer(t, provider, "")
			conversation := decoded[Conversation](t, client.request("POST", "/api/conversations", nil, 201))
			events := parseEvents(t, client.request("POST", "/api/conversations/"+conversation.ID+"/messages", map[string]any{"content": "你好", "remember": failure}, 200))
			done := decoded[map[string]any](t, events[len(events)-1].Data)
			if done["memory_queued"] != failure {
				t.Fatal("unexpected intent job status")
			}
			if failure && done["status"] != "failed" {
				t.Fatal("failure status lost")
			}
			messages, _ := server.Store.Messages(context.Background(), conversation.ID)
			if messages[1].Content != "部分回复" {
				t.Fatal("partial reply not persisted")
			}
			counts, _ := server.Store.JobCounts(context.Background())
			if (!failure && len(counts) != 0) || (failure && counts["pending"] != 1) {
				t.Fatal("private turn persisted or failed reply lost semantic classification")
			}
		})
	}
}

// 模拟供应商长时间不返回，验证取消能够解除阻塞，同一会话不能同时执行两个互相覆盖的轮次。
func TestCancelStalledStreamAndRejectConcurrentTurn(t *testing.T) {
	started := make(chan struct{})
	provider := providerFunc(func(ctx context.Context, p Profile, messages []ModelMessage, emit func(string) error) error {
		if p.purpose == "reply_planning" {
			return emit(`{"calls":[]}`)
		}
		if err := emit("刚刚说到这里"); err != nil {
			return err
		}
		close(started)
		<-ctx.Done()
		return ctx.Err()
	})
	server, client := testServer(t, provider, "")
	conversation := decoded[Conversation](t, client.request("POST", "/api/conversations", nil, 201))
	response, err := http.Post(client.url+"/api/conversations/"+conversation.ID+"/messages", "application/json", strings.NewReader(`{"content":"你好"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("stream did not start")
	}
	client.request("POST", "/api/conversations/"+conversation.ID+"/messages", map[string]string{"content": "并发请求"}, 409)
	client.request("DELETE", "/api/conversations/"+conversation.ID, nil, 409)
	client.request("POST", "/api/conversations/"+conversation.ID+"/cancel", nil, 200)
	data, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	events := parseEvents(t, data)
	if decoded[map[string]any](t, events[len(events)-1].Data)["status"] != "interrupted" {
		t.Fatalf("cancel not propagated: %s", data)
	}
	messages, _ := server.Store.Messages(context.Background(), conversation.ID)
	if messages[1].Status != "interrupted" || messages[1].Content != "刚刚说到这里" {
		t.Fatalf("partial state lost: %+v", messages)
	}
}

// 用户关闭连接时仍应留下已生成的内容，后续发送也不能被残留的会话占用状态拦住。
func TestClientDisconnectPersistsAndReleasesTurn(t *testing.T) {
	started := make(chan struct{})
	provider := providerFunc(func(ctx context.Context, p Profile, messages []ModelMessage, emit func(string) error) error {
		if p.purpose == "reply_planning" {
			return emit(`{"calls":[]}`)
		}
		if err := emit("断开前的内容"); err != nil {
			return err
		}
		close(started)
		<-ctx.Done()
		return ctx.Err()
	})
	server, client := testServer(t, provider, "")
	conversation := decoded[Conversation](t, client.request("POST", "/api/conversations", nil, 201))
	response, err := http.Post(client.url+"/api/conversations/"+conversation.ID+"/messages", "application/json", strings.NewReader(`{"content":"你好"}`))
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("no delta")
	}
	response.Body.Close()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		messages, _ := server.Store.Messages(context.Background(), conversation.ID)
		server.mu.Lock()
		_, active := server.active[conversation.ID]
		server.mu.Unlock()
		if !active && len(messages) == 2 && messages[1].Status == "interrupted" && messages[1].Content == "断开前的内容" {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("disconnect did not finalize the turn")
}

func TestAuthOriginsValidationAndSecretIsolation(t *testing.T) {
	t.Setenv("PARTNER_MODEL_API_KEY", "test-private-model-secret")
	_, client := testServer(t, fixtureProvider(), "personal-token")
	without := client
	without.token = ""
	without.request("GET", "/api/settings", nil, 401)
	settingsData := client.request("GET", "/api/settings", nil, 200)
	if strings.Contains(string(settingsData), "test-private-model-secret") {
		t.Fatal("secret exposed in settings")
	}
	settings := decoded[Settings](t, settingsData)
	settings.Profiles[0].APIKeyEnv = "UNRELATED_SECRET"
	client.request("PUT", "/api/settings", settings, 422)
	if strings.Contains(string(client.request("GET", "/api/export", nil, 200)), "test-private-model-secret") {
		t.Fatal("secret exposed in export")
	}
	request, _ := http.NewRequest("POST", client.url+"/api/conversations", nil)
	request.Header.Set("Authorization", "Bearer personal-token")
	request.Header.Set("Origin", "https://untrusted.test")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 403 {
		t.Fatal("untrusted origin accepted")
	}
	client.request("POST", "/api/memories", map[string]string{"content": "", "kind": "fact"}, 422)
	client.request("POST", "/api/memories", map[string]string{"content": "测试", "unknown": "field"}, 422)
	capabilities := client.request("GET", "/api/capabilities", nil, 200)
	if !strings.Contains(string(capabilities), `"storage":"postgresql"`) || !strings.Contains(string(capabilities), `"pgvector":true`) {
		t.Fatalf("wrong backend capabilities: %s", capabilities)
	}
}

// 模拟用户在提取模型尚未返回时选择忘记，较早开始的任务不能把已忘记的信息再次写入。
func TestForgetWhileExtractorIsWaitingCannotResurrect(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	conversation, _ := store.CreateConversation(ctx)
	user, assistant, err := store.BeginTurn(ctx, conversation.ID, "我不喝咖啡", true)
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.FinishTurn(ctx, assistant.ID, "好的", "completed", user.ID)
	if err != nil {
		t.Fatal(err)
	}
	memory, err := store.AddMemory(ctx, "用户不喝咖啡", "preference", user.ID, "active")
	if err != nil {
		t.Fatal(err)
	}
	started, resume, finished := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	provider := providerFunc(func(ctx context.Context, p Profile, m []ModelMessage, emit func(string) error) error {
		close(started)
		select {
		case <-resume:
		case <-ctx.Done():
			return ctx.Err()
		}
		return emit(`{"memories":[{"content":"用户偏好不喝咖啡","kind":"preference"}]}`)
	})
	go func() { _, err := (&MemoryWorker{Store: store, Provider: provider}).RunOnce(ctx); finished <- err }()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("extractor not started")
	}
	if _, err := store.ChangeMemory(ctx, memory.ID, nil); err != nil {
		t.Fatal(err)
	}
	close(resume)
	select {
	case err := <-finished:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("extractor stuck")
	}
	memories, err := store.Memories(ctx, "", "all")
	if err != nil || len(memories) != 0 {
		t.Fatalf("forgotten information resurrected: %+v %v", memories, err)
	}
}

// 验证服务恢复与多工作线程同时领取同一任务时的排他性。
func TestDatabaseRecoveryAndExclusiveJobClaim(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	conversation, _ := store.CreateConversation(ctx)
	user, assistant, _ := store.BeginTurn(ctx, conversation.ID, "我不喝咖啡", true)
	if _, err := store.FinishTurn(ctx, assistant.ID, "好的", "completed", user.ID); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	claims := make(chan *Job, 2)
	errors := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() { defer wg.Done(); job, err := store.ClaimJob(ctx); claims <- job; errors <- err }()
	}
	wg.Wait()
	close(claims)
	close(errors)
	count := 0
	for err := range errors {
		if err != nil {
			t.Fatal(err)
		}
	}
	for job := range claims {
		if job != nil {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("job claimed %d times", count)
	}
	_, unfinished, _ := store.BeginTurn(ctx, conversation.ID, "继续", false)
	if err := store.Checkpoint(ctx, unfinished.ID, "部分内容"); err != nil {
		t.Fatal(err)
	}
	if err := store.migrate(ctx); err != nil {
		t.Fatal(err)
	}
	messages, _ := store.Messages(ctx, conversation.ID)
	if messages[3].Status != "interrupted" || messages[3].Content != "部分内容" {
		t.Fatalf("recovery failed: %+v", messages)
	}
	job, err := store.ClaimJob(ctx)
	if err != nil || job == nil {
		t.Fatalf("claimed job not recovered: %v", err)
	}
}

func TestProductionStaticFilesAndDatabaseMigrationVersion(t *testing.T) {
	store := testStore(t)
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "index.html"), []byte("<!doctype html><title>Partner test</title>"), 0600); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(NewServer(store, fixtureProvider(), Config{FrontendDir: directory}))
	defer server.Close()
	response, err := http.Get(server.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if response.StatusCode != 200 || !strings.Contains(string(data), "Partner test") {
		t.Fatal("built frontend not served")
	}
	if _, err := store.db.Exec("INSERT INTO schema_migrations(version) VALUES(99)"); err != nil {
		t.Fatal(err)
	}
	if err := store.migrate(context.Background()); err == nil {
		t.Fatal("newer database schema was accepted")
	}
}

func TestMalformedExtractionRetriesAndStops(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	conversation, _ := store.CreateConversation(ctx)
	user, assistant, _ := store.BeginTurn(ctx, conversation.ID, "我不喝咖啡", true)
	if _, err := store.FinishTurn(ctx, assistant.ID, "好的", "completed", user.ID); err != nil {
		t.Fatal(err)
	}
	worker := MemoryWorker{Store: store, Provider: providerFunc(func(ctx context.Context, p Profile, m []ModelMessage, emit func(string) error) error {
		return emit("not JSON")
	})}
	for range 3 {
		if _, err := worker.RunOnce(ctx); err != nil {
			t.Fatal(err)
		}
		if _, err := store.db.Exec("UPDATE jobs SET available_at=now()-INTERVAL '1 second'"); err != nil {
			t.Fatal(err)
		}
	}
	counts, _ := store.JobCounts(ctx)
	if counts["failed"] != 1 {
		t.Fatalf("retry cap missing: %+v", counts)
	}
	if processed, err := worker.RunOnce(ctx); err != nil || processed {
		t.Fatal("failed job retried indefinitely")
	}
}
