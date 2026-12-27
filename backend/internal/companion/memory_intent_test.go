package companion

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func classifyV2Turn(t *testing.T, s *Store, user Message, action string) {
	t.Helper()
	job := Job{ID: user.MemoryJobID, Kind: "intent", SourceMessageID: user.ID, ConversationID: user.ConversationID}
	if err := s.db.QueryRow("UPDATE jobs SET state='running',attempts=attempts+1 WHERE id=$1 RETURNING epoch", job.ID).Scan(&job.Epoch); err != nil {
		t.Fatal(err)
	}
	if err := s.applyMemoryIntent(context.Background(), job, MemoryIntent{Action: action, Confidence: .95}, DefaultSettings().Memory); err != nil {
		t.Fatal(err)
	}
}

// 用多种自然表达覆盖语义判断入口，避免只有命中固定关键词才执行即时记忆操作。
func TestSemanticIntentEveryMessageWithoutKeywordGate(t *testing.T) {
	// The fixture supplies model decisions; this verifies routing and persistence, not linguistic model accuracy.
	cases := []struct{ text, action string }{
		{"以后终端命令都给我 fish 的版本", "remember"},
		{"这个偏好以后就照着来", "remember"},
		{"上次那个资料不对，我现在已经搬到杭州了", "update"},
		{"那条旧资料删掉吧", "forget"},
		{"这段就聊聊，不用收进我的资料", "skip"},
		{"请记住这三个字怎么翻译？", "none"},
		{"他说“请记住我喜欢茶”", "none"},
		{"这次简短些", "none"},
		{"明天八点提醒我吃药", "none"},
		{"我忘记带钥匙了", "none"},
		{"我喜欢喝茶", "none"},
	}
	s := testStore(t)
	ctx := context.Background()
	for _, tc := range cases {
		t.Run(tc.text, func(t *testing.T) {
			c, _ := s.CreateConversation(ctx)
			u, _, err := s.BeginMemoryTurn(ctx, c.ID, tc.text, nil, DefaultSettings().Memory)
			if err != nil || u.MemoryJobID == "" {
				t.Fatalf("text did not enter semantic classifier: %v", err)
			}
			calls := 0
			provider := providerFunc(func(_ context.Context, _ Profile, m []ModelMessage, emit func(string) error) error {
				calls++
				if m[0].Content != memoryIntentPrompt || !strings.Contains(m[1].Content, tc.text) {
					t.Fatal("semantic classifier not given the real request")
				}
				return emit(fmt.Sprintf(`{"action":%q,"confidence":0.95}`, tc.action))
			})
			worker := MemoryWorker{Store: s, Provider: provider}
			if _, err := worker.runOnce(ctx, "explicit"); err != nil {
				t.Fatal(err)
			}
			status, _ := s.JobStatus(ctx, u.MemoryJobID)
			var allowed int
			var pending bool
			_ = s.db.QueryRow("SELECT memory_allowed,memory_intent_pending FROM messages WHERE id=$1", u.ID).Scan(&allowed, &pending)
			immediate := tc.action == "remember" || tc.action == "update" || tc.action == "forget"
			if calls != 1 || (status["kind"] == "explicit") != immediate || pending != immediate || (allowed == 0) != (tc.action == "skip") {
				t.Fatalf("bad decision: %+v allowed=%d pending=%v calls=%d", status, allowed, pending, calls)
			}
			// Keep this table's promoted jobs from being claimed by the next case.
			_, _ = s.db.Exec("DELETE FROM conversations WHERE id=$1", c.ID)
		})
	}
}

func TestSemanticOptOutBlocksPeriodicUntilDecisionCommits(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	c, _ := s.CreateConversation(ctx)
	p := DefaultSettings().Memory
	for range chatExtractionTurns - 1 {
		v2Turn(t, s, c.ID, "普通交流", "completed")
	}
	u, a, _ := s.BeginMemoryTurn(ctx, c.ID, "这段只在这里聊，不用收进我的资料", nil, p)
	queued, err := s.FinishMemoryTurn(ctx, a.ID, "回复", "completed", u.ID, p)
	if err != nil || queued {
		t.Fatal("periodic extraction bypassed unresolved privacy decision", err)
	}
	classifyV2Turn(t, s, u, "skip")
	job := claimV2(t, s)
	if job.Kind != "periodic" {
		t.Fatal("classification did not release completed turn")
	}
	messages, _ := s.memoryJobMessages(ctx, *job)
	for _, message := range messages {
		if message.ID == u.ID || message.ID == a.ID {
			t.Fatal("opted-out input or its assistant response became memory evidence")
		}
	}
}

func TestSemanticForgetWithoutDeletionKeywordCommits(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	c, _ := s.CreateConversation(ctx)
	old := v2Turn(t, s, c.ID, "请记住，我使用 bash", "completed")
	applyV2(t, s, *claimV2(t, s), operation(old, "user.shell", "用户使用 bash"))
	if memories, _ := s.Memories(ctx, "", "active"); len(memories) != 1 {
		t.Fatal(memories)
	}
	u, _, _ := s.BeginMemoryTurn(ctx, c.ID, "关于 bash 的那条旧资料不用再留了", nil, DefaultSettings().Memory)
	provider := providerFunc(func(_ context.Context, _ Profile, m []ModelMessage, emit func(string) error) error {
		if m[0].Content == memoryIntentPrompt {
			return emit(`{"action":"forget","confidence":0.98}`)
		}
		result := MemoryExtraction{ExplicitIntent: true, Operations: []MemoryOperation{{Action: "forget", TargetID: "M1", SourceIDs: []string{u.ID}, Confidence: .98}}}
		raw, _ := json.Marshal(result)
		return emit(string(raw))
	})
	w := MemoryWorker{Store: s, Provider: provider}
	for range 2 {
		if _, err := w.runOnce(ctx, "explicit"); err != nil {
			t.Fatal(err)
		}
	}
	left, _ := s.Memories(ctx, "", "all")
	status, _ := s.JobStatus(ctx, u.MemoryJobID)
	if len(left) != 0 || status["state"] != "completed" {
		t.Fatalf("semantic forget failed: %+v %+v", left, status)
	}
}

func TestSemanticIntentRejectsMalformedAndLowConfidenceDecisions(t *testing.T) {
	for _, intent := range []MemoryIntent{{Action: "delete_everything", Confidence: .95}, {Action: "remember", Confidence: 1.1}} {
		if intent.validate() == nil {
			t.Fatal("invalid classifier output accepted")
		}
	}
	s := testStore(t)
	ctx := context.Background()
	c, _ := s.CreateConversation(ctx)
	u, _, _ := s.BeginMemoryTurn(ctx, c.ID, "这以后怎么办", nil, DefaultSettings().Memory)
	job := claimV2(t, s)
	if err := s.applyMemoryIntent(ctx, *job, MemoryIntent{Action: "remember", Confidence: .2}, DefaultSettings().Memory); err != nil {
		t.Fatal(err)
	}
	status, _ := s.JobStatus(ctx, u.MemoryJobID)
	if status["kind"] != "intent" || status["state"] != "completed" {
		t.Fatal("uncertain decision triggered immediate writing", status)
	}
}

func TestFailedSemanticDecisionBlocksPeriodicAndCanRetry(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	c, _ := s.CreateConversation(ctx)

	p := DefaultSettings().Memory
	for range chatExtractionTurns - 1 {
		v2Turn(t, s, c.ID, "普通交流", "completed")
	}
	u, a, _ := s.BeginMemoryTurn(ctx, c.ID, "这段只在这里聊，不用收进资料", nil, p)
	_, _ = s.FinishMemoryTurn(ctx, a.ID, "回复", "completed", u.ID, p)
	w := MemoryWorker{Store: s, Provider: providerFunc(func(_ context.Context, _ Profile, _ []ModelMessage, emit func(string) error) error {
		return emit(`{"action":"invented_action","confidence":1}`)
	})}
	for range 3 {
		if _, err := w.runOnce(ctx, "explicit"); err != nil {
			t.Fatal(err)
		}
		_, _ = s.db.Exec("UPDATE jobs SET available_at=now() WHERE id=$1", u.MemoryJobID)
	}
	status, _ := s.JobStatus(ctx, u.MemoryJobID)
	var periodic int
	_ = s.db.QueryRow("SELECT count(*) FROM jobs WHERE kind='periodic'").Scan(&periodic)
	if status["state"] != "failed" || periodic != 0 {
		t.Fatal("classification error allowed periodic extraction", status, periodic)
	}
	_, _ = s.db.Exec("UPDATE jobs SET state='pending',attempts=0 WHERE id=$1", u.MemoryJobID)
	w.Provider = providerFunc(func(_ context.Context, _ Profile, _ []ModelMessage, emit func(string) error) error {
		return emit(`{"action":"skip","confidence":0.95}`)
	})
	if _, err := w.runOnce(ctx, "explicit"); err != nil {
		t.Fatal(err)
	}
	if claimV2(t, s).Kind != "periodic" {
		t.Fatal("retry did not release the protected batch")
	}
}

func TestSemanticDecisionRefreshesAfterEpochChangeAndCannotRestoreDisallowedSource(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	c, _ := s.CreateConversation(ctx)
	u, _, _ := s.BeginMemoryTurn(ctx, c.ID, "以后发命令按 fish 来", nil, DefaultSettings().Memory)
	job := claimV2(t, s)
	_, _ = s.db.Exec("UPDATE memory_clock SET epoch=epoch+1")
	if err := s.applyMemoryIntent(ctx, *job, MemoryIntent{Action: "remember", Confidence: .95}, DefaultSettings().Memory); err != nil {
		t.Fatal(err)
	}
	status, _ := s.JobStatus(ctx, u.MemoryJobID)
	if status["kind"] != "intent" || status["state"] != "pending" {
		t.Fatal("stale decision was promoted", status)
	}
	job = claimV2(t, s)
	_, _ = s.db.Exec("UPDATE messages SET memory_allowed=0 WHERE id=$1", u.ID)
	if err := s.applyMemoryIntent(ctx, *job, MemoryIntent{Action: "remember", Confidence: .95}, DefaultSettings().Memory); err != nil {
		t.Fatal(err)
	}
	status, _ = s.JobStatus(ctx, u.MemoryJobID)
	if status["kind"] != "intent" || status["state"] != "completed" {
		t.Fatal("classification restored disallowed evidence", status)
	}
}

func TestSemanticParaphraseSavesWithoutWaitingForReply(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	c, _ := s.CreateConversation(ctx)
	u, _, _ := s.BeginMemoryTurn(ctx, c.ID, "以后给我的终端命令都按 fish 来", nil, DefaultSettings().Memory)
	called := []string{}
	w := MemoryWorker{Store: s, Provider: providerFunc(func(_ context.Context, _ Profile, m []ModelMessage, emit func(string) error) error {
		if m[0].Content == memoryIntentPrompt {
			called = append(called, "intent")
			return emit(`{"action":"remember","confidence":0.96}`)
		}
		called = append(called, "extraction")
		raw, _ := json.Marshal(MemoryExtraction{ExplicitIntent: true, Operations: []MemoryOperation{operation(u, "user.shell", "用户使用 fish shell")}})
		return emit(string(raw))
	})}
	for range 2 {
		if _, err := w.runOnce(ctx, "explicit"); err != nil {
			t.Fatal(err)
		}
	}
	memories, _ := s.Memories(ctx, "", "active")
	if strings.Join(called, ",") != "intent,extraction" || len(memories) != 1 || memories[0].Content != "用户使用 fish shell" {
		t.Fatalf("paraphrase was not persisted immediately: %v %+v", called, memories)
	}
	var status string
	var pending bool
	_ = s.db.QueryRow("SELECT status FROM messages WHERE turn_user_id=$1", u.ID).Scan(&status)
	_ = s.db.QueryRow("SELECT memory_intent_pending FROM messages WHERE id=$1", u.ID).Scan(&pending)
	if status != "streaming" || pending {
		t.Fatal("immediate update waited for reply or left periodic blocked", status, pending)
	}
}

func TestV3UnfinishedKeywordJobMigratesToSemanticStage(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	c, _ := s.CreateConversation(ctx)
	u, _, err := s.BeginMemoryTurn(ctx, c.ID, "请记住，我使用 fish", nil, DefaultSettings().Memory)
	if err != nil {
		t.Fatal(err)
	}
	// Reconstruct the preceding schema and an unfinished keyword-triggered request.
	if _, err := s.db.Exec(`DROP TABLE received_events,event_subscriptions,device_commands,devices,tool_runs,push_subscriptions,notification_outbox,notifications,reminder_occurrences,reminders,calendar_events CASCADE;
 DELETE FROM schema_migrations WHERE version>=4;
 ALTER TABLE messages DROP COLUMN memory_intent_pending;
 UPDATE jobs SET kind='explicit',payload='{"intent":"remember"}',state='failed',attempts=3;
 ALTER TABLE jobs DROP CONSTRAINT jobs_kind_check;
 ALTER TABLE jobs ADD CONSTRAINT jobs_kind_check CHECK(kind IN ('legacy','periodic','explicit','embedding'))`); err != nil {
		t.Fatal(err)
	}
	if err := s.migrate(ctx); err != nil {
		t.Fatal(err)
	}
	status, _ := s.JobStatus(ctx, u.MemoryJobID)
	var pending bool
	_ = s.db.QueryRow("SELECT memory_intent_pending FROM messages WHERE id=$1", u.ID).Scan(&pending)
	if status["kind"] != "intent" || status["state"] != "failed" || !pending {
		t.Fatal("migration lost job identity, privacy gate or retryable failure", status, pending)
	}
	if err := s.migrate(ctx); err != nil {
		t.Fatal("migration was not repeatable", err)
	}
}

func TestPreviouslyQueuedPeriodicJobWaitsForSemanticDecision(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	c, _ := s.CreateConversation(ctx)
	p := DefaultSettings().Memory

	u, a, _ := s.BeginMemoryTurn(ctx, c.ID, "这段不用保留在个人资料里", nil, p)
	_, _ = s.FinishMemoryTurn(ctx, a.ID, "回复", "completed", u.ID, p)
	// A previous application version may already have queued this batch before the v4 migration.
	if _, err := s.db.Exec(`INSERT INTO jobs(id,source_message_id,conversation_id,kind,start_sequence,end_sequence,available_at,created_at)
 VALUES($1,$2,$3,'periodic',0,$4,now(),now())`, identifier(), u.ID, c.ID, a.Sequence); err != nil {
		t.Fatal(err)
	}
	if job, err := s.claimJobQueue(ctx, "background"); err != nil || job != nil {
		t.Fatal("old queued batch bypassed semantic decision", job, err)
	}
	classifyV2Turn(t, s, u, "skip")
	if job, err := s.claimJobQueue(ctx, "background"); err != nil || job == nil || job.Kind != "periodic" {
		t.Fatal("old queued batch did not resume after classification", job, err)
	}
}
