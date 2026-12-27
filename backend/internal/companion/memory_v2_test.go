package companion

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func v2Turn(t *testing.T, s *Store, conversationID, content, status string) Message {
	t.Helper()
	p := DefaultSettings().Memory
	user, assistant, err := s.BeginMemoryTurn(context.Background(), conversationID, content, nil, p)
	if err != nil {
		t.Fatal(err)
	}
	// These tests exercise storage/extraction. Resolve the new semantic stage with a deterministic fixture;
	// end-to-end routing (including paraphrases without keywords) is covered in memory_intent_test.go.
	action := "none"
	if strings.HasPrefix(content, "请记住") {
		action = "remember"
	} else if strings.HasPrefix(content, "请忘记") {
		action = "forget"
	}
	classifyV2Turn(t, s, user, action)
	if status != "" {
		if _, err := s.FinishMemoryTurn(context.Background(), assistant.ID, "回复", status, user.ID, p); err != nil {
			t.Fatal(err)
		}
	}
	return user
}
func claimV2(t *testing.T, s *Store) *Job {
	t.Helper()
	job, err := s.ClaimJob(context.Background())
	if err != nil || job == nil {
		t.Fatalf("missing memory job: %+v %v", job, err)
	}
	return job
}
func operation(user Message, key, content string) MemoryOperation {
	return MemoryOperation{Action: "upsert", Key: key, Content: content, Kind: "preference", SourceIDs: []string{user.ID}, Confidence: .95, Importance: .6}
}
func applyV2(t *testing.T, s *Store, job Job, ops ...MemoryOperation) int {
	t.Helper()
	n, err := s.ApplyMemoryJob(context.Background(), job, MemoryExtraction{ExplicitIntent: true, Operations: ops}, nil, DefaultSettings().Memory)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// 每五个完整轮次提交一个检查点。即时请求也计入轮数，但本轮内容只再参与摘要。
func TestPeriodicMemoryPersistsEveryFiveCompletedTurns(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	c, _ := s.CreateConversation(ctx)
	first := v2Turn(t, s, c.ID, "我喜欢清淡的食物", "completed")
	v2Turn(t, s, c.ID, "失败不计轮数", "failed")
	v2Turn(t, s, c.ID, "中断不计轮数", "interrupted")
	v2Turn(t, s, c.ID, "第二轮", "completed")
	explicit := v2Turn(t, s, c.ID, "请记住，我使用 fish", "completed")
	job := claimV2(t, s)
	if job.Kind != "explicit" || job.SourceMessageID != explicit.ID || applyV2(t, s, *job, operation(explicit, "user.shell", "用户使用 fish")) != 1 {
		t.Fatalf("explicit lost priority: %+v", job)
	}
	v2Turn(t, s, c.ID, "第四轮", "completed")
	if j, err := s.ClaimJob(ctx); err != nil || j != nil {
		t.Fatal("periodic extraction before five completed turns", j, err)
	}
	fifth := v2Turn(t, s, c.ID, "第五轮", "completed")
	// 故意积压一个周期，前一批提交后必须自动接续下一批。
	var tenth Message
	for i := 6; i <= 10; i++ {
		tenth = v2Turn(t, s, c.ID, fmt.Sprintf("第 %d 轮", i), "completed")
	}
	var checkpoint int64
	for i, turn := range []Message{fifth, tenth} {
		batch := claimV2(t, s)
		if batch.Kind != "periodic" || batch.SourceMessageID != turn.ID || batch.StartSequence != checkpoint || batch.EndSequence <= turn.Sequence {
			t.Fatalf("bad periodic range %+v", batch)
		}
		messages, err := s.memoryJobMessages(ctx, *batch)
		if err != nil || (i == 0 && (len(messages) != 8 || messages[0].ID != first.ID)) || (i == 1 && len(messages) != 10) {
			t.Fatal(messages, err)
		}
		for _, m := range messages {
			if m.ID == explicit.ID {
				t.Fatal("duplicate extraction of explicit request")
			}
		}
		summary, err := s.memorySummaryMessages(ctx, *batch)
		if err != nil || len(summary) != 10 {
			t.Fatal("summary missing turns", summary, err)
		}
		if _, err = s.ApplyMemoryJob(ctx, *batch, MemoryExtraction{}, &SummaryResult{Summary: "摘要"}, DefaultSettings().Memory); err != nil {
			t.Fatal(err)
		}
		checkpoint = batch.EndSequence
		if err = s.migrate(ctx); err != nil {
			t.Fatal(err)
		}
		state, err := s.ConversationMemoryState(ctx, c.ID)
		if err != nil || state.Checkpoint != checkpoint || state.Through != checkpoint || state.Summary != "摘要" {
			t.Fatal(state, err)
		}
	}
	if j, err := s.ClaimJob(ctx); err != nil || j != nil {
		t.Fatal(j, err)
	}
}

// 模型回复失败与用户明确要求记住是独立结果，已确认的记忆操作仍需如实报告。
func TestExplicitMemorySurvivesReplyFailureAndReportsCommittedState(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	c, _ := s.CreateConversation(ctx)
	user := v2Turn(t, s, c.ID, "请记住，我喜欢茶", "")
	if user.MemoryJobID == "" {
		t.Fatal("explicit job was not created before assistant completion")
	}
	status, _ := s.JobStatus(ctx, user.MemoryJobID)
	if status["state"] != "pending" {
		t.Fatal(status)
	}
	job := claimV2(t, s)
	applyV2(t, s, *job, operation(user, "user.drink", "用户喜欢茶"))
	status, _ = s.JobStatus(ctx, user.MemoryJobID)
	if status["state"] != "completed" {
		t.Fatal(status)
	}
	var assistantID string
	_ = s.db.QueryRow("SELECT id FROM messages WHERE turn_user_id=$1", user.ID).Scan(&assistantID)
	if _, err := s.FinishMemoryTurn(ctx, assistantID, "部分回复", "failed", user.ID, DefaultSettings().Memory); err != nil {
		t.Fatal(err)
	}
	memories, _ := s.Memories(ctx, "", "active")
	if len(memories) != 1 {
		t.Fatal("failed reply cancelled accepted explicit memory")
	}
	messages, _ := s.Messages(ctx, c.ID)
	if messages[0].MemoryJobID != user.MemoryJobID {
		t.Fatal("job status cannot be resumed after page reload")
	}
}

// 对同一证据反复提交只计一次，较旧的提取结果也不能覆盖用户随后纠正的事实。
func TestMemoryVersionsDeduplicateEvidenceAndRejectStaleBatch(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	c, _ := s.CreateConversation(ctx)
	old := v2Turn(t, s, c.ID, "请记住，我喜欢咖啡", "completed")
	job := claimV2(t, s)
	applyV2(t, s, *job, operation(old, "user.coffee", "用户喜欢咖啡"))
	for range 2 {
		v2Turn(t, s, c.ID, "普通交流", "completed")
	}
	v2Turn(t, s, c.ID, "第四轮", "completed")
	v2Turn(t, s, c.ID, "第五轮", "completed")
	stale := claimV2(t, s)
	newer := v2Turn(t, s, c.ID, "请记住，我现在不喝咖啡了", "completed")
	urgent := claimV2(t, s)
	if urgent.Kind != "explicit" {
		t.Fatal("explicit job did not take priority")
	}
	applyV2(t, s, *urgent, operation(newer, "user.coffee", "用户现在不喝咖啡"))
	if n := applyV2(t, s, *stale, operation(old, "user.coffee", "用户喜欢咖啡")); n != 0 {
		t.Fatal("old batch overwrote correction")
	}
	active, _ := s.Memories(ctx, "", "active")
	all, _ := s.Memories(ctx, "", "all")
	if len(active) != 1 || active[0].Content != "用户现在不喝咖啡" || len(all) != 2 {
		t.Fatalf("version history failed active=%+v all=%+v", active, all)
	}
	for _, m := range all {
		if m.Status == "superseded" && m.ValidTo == nil {
			t.Fatal("historical version has no end time")
		}
	}
	previous := active[0].LastConfirmedAt
	if n := applyV2(t, s, *urgent, operation(newer, "user.coffee", "用户现在不喝咖啡")); n != 0 {
		t.Fatal("retry duplicated memory")
	}
	active, _ = s.Memories(ctx, "", "active")
	if active[0].LastConfirmedAt != previous {
		t.Fatal("retry rehearsed its own source")
	}
}

func TestAutomaticMemoryRejectsUnknownSourcesAndLowConfidence(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	c, _ := s.CreateConversation(ctx)
	u := v2Turn(t, s, c.ID, "请记住，这件事还不确定", "completed")
	job := claimV2(t, s)
	op := operation(u, "user.uncertain", "用户暂时未确定")
	op.Confidence = .3
	if applyV2(t, s, *job, op) != 0 {
		t.Fatal("low confidence memory was saved")
	}
	messages, _ := s.memoryJobMessages(ctx, *job)
	op.SourceIDs = []string{"not-a-source"}
	if validateExtraction(MemoryExtraction{Operations: []MemoryOperation{op}}, messages) == nil {
		t.Fatal("unknown evidence accepted")
	}
	counts, _ := s.Memories(ctx, "", "all")
	if len(counts) != 0 {
		t.Fatal("uncertain content became permanent")
	}
}

// 遗忘后除了正文，还要检查仍在执行的提取任务、已有摘要和向量是否会重新泄露旧信息。
func TestForgetInvalidatesInflightBatchSummaryAndVectors(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	c, _ := s.CreateConversation(ctx)
	u := v2Turn(t, s, c.ID, "请记住，我喜欢茶", "completed")
	job := claimV2(t, s)
	applyV2(t, s, *job, operation(u, "user.drink", "用户喜欢茶"))
	for range chatExtractionTurns - 1 {
		v2Turn(t, s, c.ID, "继续交流", "completed")
	}
	batch := claimV2(t, s)
	memories, _ := s.Memories(ctx, "", "active")
	if _, err := s.ChangeMemory(ctx, memories[0].ID, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ApplyMemoryJob(ctx, *batch, MemoryExtraction{Operations: []MemoryOperation{operation(u, "user.drink", "用户喜欢茶")}}, &SummaryResult{Summary: "用户喜欢茶"}, DefaultSettings().Memory); err != nil {
		t.Fatal(err)
	}
	memories, _ = s.Memories(ctx, "", "all")
	state, _ := s.ConversationMemoryState(ctx, c.ID)
	if len(memories) != 0 || state.Summary != "" {
		t.Fatal("forgotten information was recreated in memory or summary")
	}
	status, _ := s.JobStatus(ctx, batch.ID)
	if status["result"].(map[string]any)["outcome"] != "invalidated" {
		t.Fatal(status)
	}
}

// 使用可控时间验证优先级下降，事实置信度与上次确认时间不能因召回而变化。
func TestMemoryDecayDoesNotChangeConfidenceOrRehearseOnRecall(t *testing.T) {
	p := DefaultSettings().Memory
	at := time.Now()
	m := Memory{Confidence: .95, Importance: .7, StabilityDays: 30, LastConfirmedAt: stamp(at.Add(-90 * 24 * time.Hour))}
	ordinary := memoryDecay(m, p, at, false)
	if ordinary >= 1 || ordinary <= 0 || m.Confidence != .95 {
		t.Fatal("decay changed confidence or has invalid range")
	}
	if memoryDecay(m, p, at, true) != 1 {
		t.Fatal("historical query still penalizes time")
	}
	m.Pinned = true
	if memoryDecay(m, p, at, false) != 1 {
		t.Fatal("core memory decayed")
	}
	s := testStore(t)
	c, _ := s.CreateConversation(context.Background())
	saved, err := s.AddMemory(context.Background(), "用户喜欢咖啡", "preference", "", "active")
	if err != nil {
		t.Fatal(err)
	}
	before, _ := s.Memories(context.Background(), "", "all")
	for range 2 {
		items, err := s.RecallRanked(context.Background(), DefaultSettings(), c.ID, "咖啡", nil)
		if err != nil || len(items) != 1 {
			t.Fatalf("recall failed %+v %v", items, err)
		}
	}
	after, _ := s.Memories(context.Background(), "", "all")
	if before[0].Confidence != after[0].Confidence || before[0].LastConfirmedAt != after[0].LastConfirmedAt {
		t.Fatal("retrieval reinforced itself")
	}
	var logs int
	_ = s.db.QueryRow("SELECT count(*) FROM memory_recalls WHERE memory_id=$1", saved.ID).Scan(&logs)
	if logs != 2 {
		t.Fatal("recall explanations were not recorded")
	}
}

func TestModelCatalogMigrationSharingAndRevisionConflicts(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	settings := DefaultSettings()
	settings.Profiles[0].BaseURL = "https://example.invalid/v1"
	settings.Profiles[0].Model = "chat-a"
	p := settings.Profiles[0]
	p.ID = "second"
	p.Model = "chat-b"
	settings.Profiles = append(settings.Profiles, p)
	if err := s.BootstrapCatalog(ctx, settings); err != nil {
		t.Fatal(err)
	}
	c, err := s.Catalog(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Endpoints) != 1 || len(c.Models) != 2 {
		t.Fatalf("API was duplicated per model: %+v", c)
	}
	stale := *c
	c.Models[0].Name = "updated name"
	if err := s.SaveCatalog(ctx, *c); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveCatalog(ctx, stale); err == nil {
		t.Fatal("stale catalog overwrote newer settings")
	}
	if err := s.BootstrapCatalog(ctx, settings); err != nil {
		t.Fatal(err)
	}
	c, _ = s.Catalog(ctx)
	if c.Models[0].Name != "updated name" {
		t.Fatal("startup replaced database catalog with old YAML")
	}
	c.Models[0].Enabled = false
	bound := c.Bindings["chat"].ModelID
	if err := s.SaveCatalog(ctx, *c); err != nil {
		t.Fatal(err)
	}
	if err := s.BootstrapCatalog(ctx, settings); err != nil {
		t.Fatal(err)
	}
	saved, err := s.Catalog(ctx)
	if err != nil || saved.Models[0].Enabled || !saved.Models[1].Enabled || saved.Bindings["chat"].ModelID != bound {
		t.Fatal("pause was lost on restart or affected a sibling on the same endpoint", err)
	}
	saved.Endpoints[0].Enabled = false
	if err := s.SaveCatalog(ctx, *saved); err == nil {
		t.Fatal("a paused model must not bypass checks on its bound service")
	}
}

// 同时覆盖历史数据向量补齐、混合召回与嵌入模型变更后的索引隔离。
func TestMemoryEmbeddingBackfillHybridRetrievalAndModelIsolation(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	var mu sync.Mutex
	calls := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Input []string `json:"input"`
			Model string   `json:"model"`
		}
		_ = json.NewDecoder(r.Body).Decode(&request)
		mu.Lock()
		calls++
		mu.Unlock()
		data := []map[string]any{}
		for i := range request.Input {
			data = append(data, map[string]any{"index": i, "embedding": []float32{1, 0, 0}})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
	defer upstream.Close()
	settings := DefaultSettings()
	p := settings.Profiles[0]
	p.ID = "embed"
	p.Model = "e1"
	p.BaseURL = upstream.URL
	p.Capabilities = []string{"embedding"}
	p.EmbeddingVersion = "v1"
	settings.Profiles = append(settings.Profiles, p)
	settings.EmbeddingProfileID = p.ID
	if err := s.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	memory, err := s.AddMemory(ctx, "用户爱喝乌龙茶", "preference", "", "active")
	if err != nil {
		t.Fatal(err)
	}
	worker := MemoryWorker{Store: s, Provider: NewCompatibleProvider()}
	if done, err := worker.RunOnce(ctx); err != nil || !done {
		t.Fatalf("backfill failed: %v", err)
	}
	var namespace string
	var revision int
	if err := s.db.QueryRow("SELECT model,memory_revision FROM memory_embeddings WHERE memory_id=$1", memory.ID).Scan(&namespace, &revision); err != nil {
		t.Fatal(err)
	}
	if namespace != embeddingNamespace(p) || revision != 1 {
		t.Fatal("wrong embedding namespace")
	}
	c, _ := s.CreateConversation(ctx)
	recalled, err := s.RecallRanked(ctx, settings, c.ID, "有什么饮品推荐", NewCompatibleProvider())
	if err != nil || len(recalled) != 1 {
		t.Fatalf("semantic-only recall failed %+v %v", recalled, err)
	}
	oldConfirmed := recalled[0].LastConfirmedAt
	settings.Profiles[1].EmbeddingVersion = "v2"
	next := settings.Profiles[1]
	recalled, err = s.RecallRanked(ctx, settings, c.ID, "有什么饮品推荐", NewCompatibleProvider())
	if err != nil || len(recalled) != 0 {
		t.Fatalf("old model/version vectors leaked %+v %v", recalled, err)
	}
	if err := s.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	if _, err := worker.RunOnce(ctx); err != nil {
		t.Fatal(err)
	}
	recalled, err = s.RecallRanked(ctx, settings, c.ID, "有什么饮品推荐", NewCompatibleProvider())
	if err != nil || len(recalled) != 1 || recalled[0].LastConfirmedAt != oldConfirmed {
		t.Fatalf("new namespace not rebuilt %+v %v", recalled, err)
	}
	if embeddingNamespace(next) == namespace {
		t.Fatal("embedding version did not isolate vectors")
	}
	if _, err := s.ChangeMemory(ctx, memory.ID, &MemoryInput{Content: "用户现在更喜欢红茶", Kind: "preference"}); err != nil {
		t.Fatal(err)
	}
	var vectors int
	_ = s.db.QueryRow("SELECT count(*) FROM memory_embeddings WHERE memory_id=$1", memory.ID).Scan(&vectors)
	if vectors != 0 {
		t.Fatal("edited content kept its old vector")
	}
	mu.Lock()
	defer mu.Unlock()
	if calls < 4 {
		t.Fatal("embedding adapters were not called")
	}
}

func TestV1DatabaseMigratesWithoutLosingMessagesOrPromotingPending(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	var schema string
	if err := s.db.QueryRow("SELECT current_schema()").Scan(&schema); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(schema, "partner_test_") {
		t.Fatal("refusing to reset a non-test schema")
	}
	if _, err := s.db.Exec("DROP SCHEMA " + schema + " CASCADE; CREATE SCHEMA " + schema); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(initialSchema); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`CREATE TABLE schema_migrations(version INTEGER PRIMARY KEY,applied_at TIMESTAMPTZ DEFAULT now());INSERT INTO schema_migrations(version) VALUES(1);
  INSERT INTO conversations VALUES('old-chat','旧对话',now(),now());
  INSERT INTO messages(id,conversation_id,role,content,status,created_at) VALUES('old-user','old-chat','user','保留原话','completed',now());
  INSERT INTO memories(id,content,kind,status,source_message_id,created_at,updated_at,search_tokens) VALUES('old-memory','旧版待确认','fact','pending','old-user',now(),now(),'旧版')`); err != nil {
		t.Fatal(err)
	}
	if err := s.migrate(ctx); err != nil {
		t.Fatal(err)
	}
	messages, err := s.Messages(ctx, "old-chat")
	if err != nil || len(messages) != 1 || messages[0].Content != "保留原话" {
		t.Fatalf("messages lost %+v %v", messages, err)
	}
	memories, err := s.Memories(ctx, "", "all")
	if err != nil || len(memories) != 1 || memories[0].Status != "pending" {
		t.Fatal("legacy pending information was silently promoted", err)
	}
	var version int
	_ = s.db.QueryRow("SELECT max(version) FROM schema_migrations").Scan(&version)
	if version != 37 {
		t.Fatal("schema was not upgraded")
	}
}

func TestRerankProtocolRejectsDuplicateOrNonFiniteScores(t *testing.T) {
	for _, body := range []string{`{"results":[{"index":0,"relevance_score":0.9},{"index":0,"relevance_score":0.8}]}`, `{"results":[{"index":0,"relevance_score":2},{"index":1,"relevance_score":0.8}]}`} {
		upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
		p := Profile{BaseURL: upstream.URL, Model: "reranker"}
		_, err := NewCompatibleProvider().Rerank(context.Background(), p, "query", []string{"one", "two"})
		upstream.Close()
		if err == nil {
			t.Fatal("invalid ranking accepted")
		}
	}
	if _, err := vectorJSON([]float32{float32(math.Inf(1))}); err == nil {
		t.Fatal("non-finite vector accepted")
	}
}

// 在周期模型还没有返回时提交显式记忆请求，验证两条处理路径不会互相长期阻塞。
func TestExplicitLaneDoesNotWaitForPeriodicModel(t *testing.T) {
	s := testStore(t)
	ctx, cancel := context.WithCancel(context.Background())
	c, _ := s.CreateConversation(ctx)
	settings := DefaultSettings()
	settings.Memory.SummaryEnabled = false
	_ = s.SaveSettings(ctx, settings)
	for range chatExtractionTurns {
		v2Turn(t, s, c.ID, "普通交流", "completed")
	}
	started, release, explicit := make(chan struct{}), make(chan struct{}), make(chan struct{}, 1)
	provider := providerFunc(func(ctx context.Context, p Profile, m []ModelMessage, emit func(string) error) error {
		var input struct {
			Mode string `json:"mode"`
		}
		_ = json.Unmarshal([]byte(m[1].Content), &input)
		if input.Mode == "periodic" {
			close(started)
			select {
			case <-release:
			case <-ctx.Done():
				return ctx.Err()
			}
		} else {
			explicit <- struct{}{}
		}
		return emit(`{"explicit_intent":true,"operations":[]}`)
	})
	done := make(chan struct{})
	go func() { defer close(done); (&MemoryWorker{Store: s, Provider: provider}).Run(ctx) }()
	defer func() {
		cancel()
		close(release)
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Error("worker did not shut down")
		}
	}()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("periodic model did not start")
	}
	v2Turn(t, s, c.ID, "请记住，我使用 fish", "")
	select {
	case <-explicit:
	case <-time.After(3 * time.Second):
		t.Fatal("explicit request was blocked by periodic extraction")
	}
}

// 模拟摘要生成失败，已提交的事实不能回滚，重试只生成摘要。
func TestSummaryFailureKeepsMemoryAndRetriesIndependently(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	c, _ := s.CreateConversation(ctx)
	first := v2Turn(t, s, c.ID, "我使用 fish", "completed")
	for range chatExtractionTurns - 1 {
		v2Turn(t, s, c.ID, "继续讨论", "completed")
	}
	failSummary := true
	provider := providerFunc(func(ctx context.Context, p Profile, m []ModelMessage, emit func(string) error) error {
		if m[0].Content == conversationSummaryPrompt {
			if failSummary {
				return emit(`{"summary":123}`)
			}
			return emit(`{"summary":"当前在讨论终端习惯","working_state":{"topic":"终端","goal":"","constraints":[],"open_questions":[]}}`)
		}
		raw, _ := json.Marshal(MemoryExtraction{Operations: []MemoryOperation{operation(first, "user.shell", "用户使用 fish")}})
		return emit(string(raw))
	})
	worker := MemoryWorker{Store: s, Provider: provider}
	if _, err := worker.RunOnce(ctx); err != nil {
		t.Fatal(err)
	}
	values, _ := s.Memories(ctx, "", "all")
	state, _ := s.ConversationMemoryState(ctx, c.ID)
	if len(values) != 1 || state.Checkpoint == 0 || state.Summary != "" {
		t.Fatal("periodic memory not committed")
	}
	if _, err := worker.RunOnce(ctx); err != nil {
		t.Fatal(err)
	}
	var pending int
	if err := s.db.QueryRow("SELECT count(*) FROM jobs WHERE kind='summary' AND state='pending' AND error IS NOT NULL").Scan(&pending); err != nil || pending != 1 {
		t.Fatal("summary was not independently scheduled", err)
	}
	failSummary = false
	_, _ = s.db.Exec("UPDATE jobs SET available_at=now()")
	if _, err := worker.RunOnce(ctx); err != nil {
		t.Fatal(err)
	}
	values, _ = s.Memories(ctx, "", "active")
	state, _ = s.ConversationMemoryState(ctx, c.ID)
	if len(values) != 1 || state.Checkpoint == 0 || state.Summary == "" {
		t.Fatal("batch retry did not finish atomically")
	}
}

// 查询以前的情况不能替换当前事实，用户指定忘记时还要核对相关历史版本。
func TestPastStateDoesNotReplaceCurrentAndForgetRemovesVersions(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	c, _ := s.CreateConversation(ctx)
	current := v2Turn(t, s, c.ID, "请记住，我现在住杭州", "completed")
	applyV2(t, s, *claimV2(t, s), operation(current, "user.home", "用户住杭州"))
	past := v2Turn(t, s, c.ID, "请记住，我去年住上海", "completed")
	op := operation(past, "user.home", "用户去年住上海")
	from, to := "2025-01-01T00:00:00Z", "2026-01-01T00:00:00Z"
	op.ValidFrom, op.ValidTo = &from, &to
	applyV2(t, s, *claimV2(t, s), op)
	active, _ := s.Memories(ctx, "", "active")
	all, _ := s.Memories(ctx, "", "all")
	if len(active) != 1 || active[0].Content != "用户住杭州" || len(all) != 2 {
		t.Fatalf("past report replaced current state %+v", all)
	}
	if _, err := s.ChangeMemory(ctx, active[0].ID, nil); err != nil {
		t.Fatal(err)
	}
	all, _ = s.Memories(ctx, "", "all")
	if len(all) != 0 {
		t.Fatal("forget retained old versions of the same fact")
	}
	var allowed int
	_ = s.db.QueryRow("SELECT count(*) FROM messages WHERE id IN ($1,$2) AND memory_allowed=1", current.ID, past.ID).Scan(&allowed)
	if allowed != 0 {
		t.Fatal("forgotten historical evidence can be re-extracted")
	}
}

func TestCatalogHTTPFileImportExportAndSecretIsolation(t *testing.T) {
	server, client := testServer(t, fixtureProvider(), "owner-test-token")
	settings, _ := server.Store.Settings(context.Background())
	path := t.TempDir() + "/partner.yaml"
	manager, err := NewConfigManager(path, settings, Config{ListenAddr: "127.0.0.1:8000"})
	if err != nil {
		t.Fatal(err)
	}
	server.Manager = manager
	catalog := decoded[ModelCatalog](t, client.request("GET", "/api/admin/catalog", nil, 200))
	temperature := .2
	binding := catalog.Bindings["memory"]
	binding.Temperature = &temperature
	catalog.Bindings["memory"] = binding
	updated := decoded[ModelCatalog](t, client.request("PUT", "/api/admin/catalog", catalog, 200))
	if updated.Revision != catalog.Revision+1 {
		t.Fatal("catalog revision was not advanced")
	}
	client.request("PUT", "/api/admin/catalog", catalog, 409)
	effective := decoded[Settings](t, client.request("GET", "/api/settings", nil, 200))
	if effective.Profile("memory").Temperature != temperature {
		t.Fatal("role parameters are not applied")
	}
	exported := client.request("GET", "/api/admin/config/export", nil, 200)
	document, err := decodeDocument(exported, DefaultSettings())
	if err != nil || document.Settings.Bindings["memory"].Temperature == nil {
		t.Fatal("export omitted current catalog or role parameters", err)
	}
	snapshot := manager.Snapshot()
	secret := "test-secret-never-return"
	if err := manager.Update(AdminUpdate{Revision: snapshot.Revision, Settings: snapshot.Settings, Runtime: snapshot.Runtime, Secrets: map[string]*string{"PARTNER_MODEL_API_KEY": &secret}}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(client.request("GET", "/api/admin/catalog", nil, 200)), secret) || strings.Contains(string(client.request("GET", "/api/admin/config/export", nil, 200)), secret) {
		t.Fatal("model secret leaked")
	}
	snapshot = manager.Snapshot()
	client.request("POST", "/api/admin/catalog/import", map[string]any{"revision": updated.Revision, "file_revision": snapshot.Revision}, 200)
	// Importing is deliberate; merely restarting/bootstrap must not overwrite a newer catalog.
	wrong := client
	wrong.token = ""
	wrong.request("GET", "/api/admin/catalog", nil, 401)
}

// 已经失效的旧批次不能永久占用对应序号范围，仍有效的消息应能再次参与整理。
func TestInvalidatedPeriodicRangeCanBeScheduledAgain(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	c, _ := s.CreateConversation(ctx)
	first := v2Turn(t, s, c.ID, "我喜欢茶", "completed")
	for range chatExtractionTurns {
		v2Turn(t, s, c.ID, "继续讨论", "completed")
	}
	batch := claimV2(t, s)
	memory, err := s.AddMemory(ctx, "用户喜欢茶", "preference", first.ID, "active")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ChangeMemory(ctx, memory.ID, nil); err != nil {
		t.Fatal(err)
	}
	applyV2(t, s, *batch)
	// 第一轮已经被遗忘，恢复时应以余下五轮重新安排整理，不能重复处理已隐藏的原文。
	next := claimV2(t, s)
	if next.Kind != "periodic" || next.ID == batch.ID || next.EndSequence <= batch.EndSequence || next.SourceMessageID == first.ID {
		t.Fatalf("invalidated range was permanently blocked %+v", next)
	}
	applyV2(t, s, *next)
	state, _ := s.ConversationMemoryState(ctx, c.ID)
	if state.Checkpoint != next.EndSequence {
		t.Fatal("invalidated batch did not recover")
	}
}

func TestFailedMemoryTasksCanBeRetriedThroughOwnerAPI(t *testing.T) {
	server, client := testServer(t, fixtureProvider(), "retry-owner")
	ctx := context.Background()
	c, _ := server.Store.CreateConversation(ctx)
	u := v2Turn(t, server.Store, c.ID, "请记住，我不喝咖啡", "completed")
	if _, err := server.Store.db.Exec("UPDATE jobs SET state='failed',attempts=3,error='temporary failure' WHERE id=$1", u.MemoryJobID); err != nil {
		t.Fatal(err)
	}
	response := decoded[map[string]int](t, client.request("POST", "/api/memory-jobs/retry", nil, 200))
	if response["retried"] != 1 {
		t.Fatal(response)
	}
	status, _ := server.Store.JobStatus(ctx, u.MemoryJobID)
	if status["state"] != "pending" || status["attempts"] != 0 {
		t.Fatal(status)
	}
	if _, err := (&MemoryWorker{Store: server.Store, Provider: fixtureProvider()}).RunOnce(ctx); err != nil {
		t.Fatal(err)
	}
	values, _ := server.Store.Memories(ctx, "", "active")
	if len(values) != 1 {
		t.Fatal("retry did not save memory")
	}
}

func TestLegacyCatalogLongIdentifiersDoNotMergeDifferentAPIs(t *testing.T) {
	settings := DefaultSettings()
	first := settings.Profiles[0]
	first.ID = strings.Repeat("a", 63) + "x"
	first.Name = strings.Repeat("名", 64)
	first.BaseURL = "https://first.invalid/v1"
	second := first
	second.ID = strings.Repeat("a", 63) + "y"
	second.BaseURL = "https://second.invalid/v1"
	settings.Profiles = []Profile{first, second}
	settings.ChatProfileID, settings.MemoryProfileID = first.ID, first.ID
	c := catalogFromSettings(settings)
	if err := c.validate(); err != nil {
		t.Fatal(err)
	}
	if len(c.Endpoints) != 2 || c.Models[0].EndpointID == c.Models[1].EndpointID {
		t.Fatal("legacy API migration merged distinct hosts")
	}
}
