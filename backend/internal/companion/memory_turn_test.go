package companion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// 用真实的意图队列、周期提取和数据库事务回放同一活动的连续改址。
// 模拟供应商每轮都换一个键，第二轮还错误地把消息 ID 当成目标 ID。
func TestMemoryTurnEventRevisions(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	cfg := DefaultSettings()
	cfg.Memory.SummaryEnabled = false
	cfg.Memory.ExtractionInterval = labExtractionTurns
	c, err := store.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	locations := []string{"临风公园", "海盐学堂", "梅林小院"}
	var round, extracts, corrections int
	w := MemoryWorker{Store: store, Provider: providerFunc(func(_ context.Context, _ Profile, msgs []ModelMessage, send func(string) error) error {
		switch msgs[0].Content {
		case memoryIntentPrompt:
			return send(`{"action":"none","confidence":0.99}`)
		case automaticMemoryPrompt:
			extracts++
			var input struct {
				Messages   []EvidenceMessage `json:"messages"`
				Known      []Memory          `json:"existing_memories"`
				Correction string            `json:"correction"`
			}
			if err := json.Unmarshal([]byte(msgs[1].Content), &input); err != nil {
				return err
			}
			if len(input.Messages) != 2 {
				t.Fatalf("per turn messages: %+v", input.Messages)
			}
			user := Message{ID: input.Messages[0].ID}
			change := operation(user, fmt.Sprintf("run.location.%d", round), "周末路跑的地点是"+locations[round])
			change.Kind = "event"
			ops := []MemoryOperation{}
			if round == 0 {
				contact := operation(user, "run.contact", "周末路跑的联系人是孟云")
				contact.Kind = "fact"
				ops = append(ops, contact)
			} else {
				for _, m := range input.Known {
					if !strings.HasPrefix(m.ID, "M") || m.SourceMessageID != nil {
						t.Fatal("expected opaque reference")
					}
					if m.SemanticKey == "run.location.0" {
						change.TargetID = m.ID
					}
				}
				if change.TargetID == "" {
					t.Fatalf("missing current event: %+v", input.Known)
				}
				if round == 1 && input.Correction == "" {
					change.TargetID = user.ID
				}
				if input.Correction != "" {
					corrections++
				}
			}
			ops = append(ops, change)
			return send(string(mustJSON(MemoryExtraction{Operations: ops})))
		}
		return errors.New("unexpected prompt")
	})}
	for round = 0; round < len(locations); round++ {
		u, a, err := store.BeginMemoryTurn(ctx, c.ID, "周末路跑的地点改为"+locations[round]+"，联络人是孟云", nil, cfg.Memory)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = store.FinishMemoryTurn(ctx, a.ID, "好", "completed", u.ID, cfg.Memory); err != nil {
			t.Fatal(err)
		}
		for _, kind := range []string{"intent", "periodic"} {
			j := claimV2(t, store)
			if j.Kind != kind {
				t.Fatal(j.Kind)
			}
			if _, err = w.runMemoryJob(ctx, *j, cfg); err != nil {
				t.Fatal(err)
			}
			state, err := store.JobStatus(ctx, j.ID)
			if err != nil || state["state"] != "completed" {
				t.Fatal(err, state)
			}
		}
	}
	if extracts != 4 || corrections != 1 {
		t.Fatal(extracts, corrections)
	}
	var versions, expired, active, links, contacts int
	err = store.db.QueryRow(`SELECT count(*) FILTER(WHERE semantic_key='run.location.0'),
		count(*) FILTER(WHERE status='superseded' AND valid_to IS NOT NULL),
		count(*) FILTER(WHERE status='active' AND content LIKE '%梅林小院%'),
		count(supersedes_id), count(*) FILTER(WHERE status='active' AND semantic_key='run.contact') FROM memories`).Scan(&versions, &expired, &active, &links, &contacts)
	if err != nil || versions != 3 || expired != 2 || active != 1 || links != 2 || contacts != 1 {
		t.Fatal(err, versions, expired, active, links, contacts)
	}
}

func TestMemoryProtocolRejectsUnlistedIDsAndCorrectsOnce(t *testing.T) {
	cfg := DefaultSettings()
	messages := []EvidenceMessage{{ID: "user", Role: "user", Content: "我使用鱼壳"}}
	calls := 0
	worker := MemoryWorker{Provider: providerFunc(func(_ context.Context, p Profile, m []ModelMessage, send func(string) error) error {
		calls++
		if calls == 1 {
			return send(`{"operations":[],"unexpected":"do not repeat"}`)
		}
		if strings.Contains(m[1].Content, "do not repeat") || !strings.Contains(m[1].Content, "correction") {
			t.Fatal("bad retry")
		}
		return send(`{"operations":[{"action":"upsert","key":"shell","content":"使用鱼壳","kind":"fact","source_message_ids":["user"],"confidence":1,"target_id":"M2"}]}`)
	})}
	out, _, err := worker.extract(context.Background(), cfg, Job{Kind: "periodic"}, messages, []Memory{{ID: "actual-db-id"}}, map[string]any{"messages": messages})
	if err == nil || !strings.Contains(err.Error(), "可更新范围") || len(out.Operations) != 0 || calls != 2 {
		t.Fatal(out, err, calls)
	}
}

func TestMemoryProtocolStrictSchemaAndScope(t *testing.T) {
	schema := responseSchema(&MemoryExtraction{}, map[string]any{"messages": []EvidenceMessage{{ID: "u", Role: "user"}, {ID: "a", Role: "assistant"}}, "existing_memories": []Memory{{ID: "M1"}}})
	p := Profile{memorySchema: schema, resolvedOperation: &ModelOperation{Parameters: OperationParameters{Generation: &GenerationOptions{StructuredOutput: "json_schema"}}}}
	for _, responses := range []bool{true, false} {
		format := p.memoryResponseFormat(responses)
		encoded := string(mustJSON(format))
		for _, want := range []string{`"strict":true`, `"additionalProperties":false`, `"enum":["","M1"]`, `"enum":["u"]`} {
			if !strings.Contains(encoded, want) {
				t.Fatalf("missing schema rule %s", want)
			}
		}
	}
	p.resolvedOperation.Parameters.Generation = nil
	if p.memoryResponseFormat(false)["type"] != "json_object" {
		t.Fatal("unsupported schema forced")
	}
	if !hasBenchmarkMarker("首选 Go 语言", "首选Go语言") || hasBenchmarkMarker("1 2", "12") {
		t.Fatal("spacing normalization")
	}
}

func TestMemoryExamSharesPolicyAndWindowOnly(t *testing.T) {
	ctx := context.Background()
	db := testStore(t)
	examFixture(t, db)
	cfg, err := db.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Memory.MaxRecalled = 3
	cfg.Memory.RetrievalStrategy = "classic"
	cfg.Memory.SummaryEnabled = false
	cfg.Memory.ExtractionInterval = 1
	cfg.Memory.HistoryMessages = 2
	if err = db.SaveSettings(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	s := &Server{Store: db}
	job, err := s.prepareExam(ctx, examInput{Mode: "full", Suite: "core", Sample: 30}, true)
	if err != nil {
		t.Fatal(err)
	}
	p := job.config.Memory
	liveConfig, err := db.Settings(ctx)
	if err != nil || liveConfig.Memory.ExtractionInterval != 5 || liveConfig.Memory.HistoryMessages != 21 {
		t.Fatal("lab must not alter the live cadence or window", liveConfig.Memory, err)
	}
	if p.MaxRecalled != 3 || p.ExtractionInterval != 1 || p.HistoryMessages != liveConfig.Memory.HistoryMessages || p.RetrievalStrategy != unifiedRecall || liveConfig.Memory.RetrievalStrategy != unifiedRecall || p.SummaryEnabled || p.QueryRewrite || job.estimate.ByRole["summary"] != 0 || job.config.Persona == "正式人设" {
		t.Fatalf("policy or identity leaked: %+v", p)
	}
	lab, err := db.newLabStore(ctx, realClock{})
	if err != nil {
		t.Fatal(err)
	}
	defer lab.Close()
	job.request.exam.limit = 150
	run := s.newLabRunner(lab, job.config, job.request, &labReport{Models: map[string]string{}})
	defer run.media.Client.CloseIdleConnections()
	in := job.request
	in.scriptedHistory = true
	for _, bot := range []string{"a", "a", "b", "a"} {
		turn := &labTurn{Text: "记一下虚构事实"}
		if err := run.turn(ctx, in, labStep{Fresh: true, Bot: bot}, turn); err != nil {
			t.Fatal(err)
		}
		if bot == "a" && turn.Conversation != 1 || bot == "b" && turn.Conversation != 2 {
			t.Fatal("window number changed", turn.Conversation)
		}
	}
	var chats, turns int
	if err := lab.db.QueryRow("SELECT count(*) FROM conversations WHERE chat_root=id").Scan(&chats); err != nil || chats != 2 {
		t.Fatal(chats, err)
	}
	if err := lab.db.QueryRow("SELECT count(*) FROM messages WHERE conversation_id=$1 AND role='user'", run.conversation).Scan(&turns); err != nil || turns != 3 {
		t.Fatal(turns, err)
	}
	probe, err := run.probeConversation(ctx, benchmarkProbe{Text: "虚构问题"})
	if err != nil || probe == run.conversation {
		t.Fatal("probe leaked transcript", err)
	}
	var live int
	if err := db.db.QueryRow("SELECT count(*) FROM messages").Scan(&live); err != nil || live != 0 {
		t.Fatal("production data touched", err, live)
	}
}

func TestExamConfiguredKeywordRetrievalIsNotDegraded(t *testing.T) {
	file := examFile{Stats: &examStats{}, Estimate: &examEstimate{Models: map[string]string{"memory": "text"}}}
	file.summarize()
	if file.Summary.Degraded {
		t.Fatal("unexpected fallback with embeddings off")
	}
	file.Estimate.Models["embedding"] = "vectors"
	file.summarize()
	if !file.Summary.Degraded {
		t.Fatal("missing fallback warning")
	}
}

func TestMemoryOperationConflict(t *testing.T) {
	one := MemoryOperation{Action: "upsert", Key: "run.place", SourceIDs: []string{"u"}}
	two := one
	two.Key = " Run.PLACE "
	two.Scope = "personal"
	for _, tc := range []struct {
		job   Job
		value MemoryExtraction
	}{
		{Job{Kind: "periodic"}, MemoryExtraction{Operations: []MemoryOperation{one, two}}},
		{Job{Kind: "explicit", SourceMessageID: "u", Payload: mustJSON(MemoryIntent{Action: "remember", Confidence: 1})}, MemoryExtraction{Operations: []MemoryOperation{one}}},
		{Job{Kind: "explicit", SourceMessageID: "u", Payload: mustJSON(MemoryIntent{Action: "forget", Confidence: 1})}, MemoryExtraction{ExplicitIntent: true, Operations: []MemoryOperation{one}}},
	} {
		if err := (memoryReferences{}).resolve(&tc.value, tc.job, DefaultSettings().Memory); err == nil {
			t.Fatal("accepted conflicting operation")
		}
	}
}

// 在第 5、10、15 轮提交进度。每次真实构建提示词时验证上个完整周期和新一轮都还在。
func TestMemoryContextOverlapsPreviousBatch(t *testing.T) {
	ctx := context.Background()
	db := testStore(t)
	cfg := DefaultSettings()
	c, err := db.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 16; i++ {
		question := fmt.Sprintf("问题 %d", i)
		u, a, err := db.BeginMemoryTurn(ctx, c.ID, question, nil, cfg.Memory)
		if err != nil {
			t.Fatal(err)
		}
		history, _, err := BuildContext(ctx, db, cfg, c.ID, question)
		if err != nil {
			t.Fatal(err)
		}
		// 一条系统提示，前十轮问答，最后是本轮用户发言。
		start := max(1, i-10)
		if len(history) != 2*(i-start)+2 || history[len(history)-1].Content != question {
			t.Fatalf("round %d: unexpected window size %d", i, len(history))
		}
		for j := start; j < i; j++ {
			k := 1 + 2*(j-start)
			if history[k].Content != fmt.Sprintf("问题 %d", j) || history[k+1].Content != fmt.Sprintf("回答 %d", j) {
				t.Fatalf("round %d: missing pair %d", i, j)
			}
		}
		classifyV2Turn(t, db, u, "none")
		queued, err := db.FinishMemoryTurn(ctx, a.ID, fmt.Sprintf("回答 %d", i), "completed", u.ID, cfg.Memory)
		if err != nil || queued != (i%5 == 0) {
			t.Fatal("unexpected schedule", i, queued, err)
		}
		if queued {
			job := claimV2(t, db)
			if job.Kind != "periodic" {
				t.Fatal(job.Kind)
			}
			applyV2(t, db, *job)
		}
	}
}

func TestMemoryWindowConfigMigration(t *testing.T) {
	for _, interval := range []int{1, 3, 4, 5} {
		cfg := DefaultSettings()
		cfg.Memory.ExtractionInterval = interval
		cfg.Memory.HistoryMessages = 2
		if err := cfg.Validate(); err != nil {
			t.Fatal(err)
		}
		if cfg.Memory.ExtractionInterval != 5 || cfg.Memory.HistoryMessages != 21 {
			t.Fatal(cfg.Memory)
		}
		yaml, err := encodeDocument(FileDocument{Settings: cfg})
		if err != nil || strings.Contains(string(yaml), "history_messages:") || strings.Contains(string(yaml), "extraction_interval:") {
			t.Fatal("derived fields exposed in yaml", err)
		}
		// 评测报告使用相同的结构，读取历史时不应把旧快照改成正式参数。
		cfg.Memory.ExtractionInterval = interval
		var saved MemoryPolicy
		if err := json.Unmarshal(mustJSON(cfg.Memory), &saved); err != nil || saved.ExtractionInterval != interval {
			t.Fatal(saved, err)
		}
	}
}
