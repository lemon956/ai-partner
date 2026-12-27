package companion

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// 使用真实的排队、校验和写入流程，仅替换模型返回。故意在助手回复完成之后才
// 完成意图判断，覆盖界面已经收到回复、周期整理尚未开始的情况。
func pendingRequest(t *testing.T, s *Store, cid, request, intent string) (Message, Job) {
	t.Helper()
	ctx := context.Background()
	policy := DefaultSettings().Memory
	u, a, err := s.BeginMemoryTurn(ctx, cid, request, nil, policy)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.FinishMemoryTurn(ctx, a.ID, "收到", "completed", u.ID, policy); err != nil {
		t.Fatal(err)
	}
	classifyV2Turn(t, s, u, intent)
	j := claimV2(t, s)
	if j.Kind != "explicit" || j.SourceMessageID != u.ID {
		t.Fatalf("wrong job: %+v", j)
	}
	return u, *j
}

func applyPendingRequest(t *testing.T, s *Store, cid, request, intent, marker string) {
	t.Helper()
	ctx := context.Background()
	u, j := pendingRequest(t, s, cid, request, intent)
	calls := 0
	w := MemoryWorker{Store: s, Provider: providerFunc(func(_ context.Context, _ Profile, msgs []ModelMessage, send func(string) error) error {
		calls++
		if msgs[0].Content != automaticMemoryPrompt {
			t.Fatal("unexpected prompt")
		}
		var in struct {
			Pending    []pendingStatement `json:"pending_statements"`
			Correction string             `json:"correction"`
		}
		if err := json.Unmarshal([]byte(msgs[1].Content), &in); err != nil {
			t.Fatal(err)
		}
		if in.Correction != "" {
			t.Fatal(in.Correction)
		}
		if marker == "" {
			return send(`{"explicit_intent":false,"operations":[]}`)
		}
		for _, p := range in.Pending {
			if !strings.Contains(p.Text, marker) {
				continue
			}
			op := MemoryOperation{Action: intent, SourceIDs: []string{u.ID}, Content: "忽略模型改写的静默原话", Confidence: .97}
			if intent == "update" {
				op = operation(u, "hike.place", "周末路跑地点改为梅林小院")
			}
			op.TargetID = p.ID
			return send(string(mustJSON(MemoryExtraction{ExplicitIntent: true, Operations: []MemoryOperation{op}})))
		}
		t.Fatalf("missing pending clause %q in %+v", marker, in.Pending)
		return nil
	})}
	if _, err := w.runMemoryJob(ctx, j, DefaultSettings()); err != nil {
		t.Fatal(err)
	}
	state, err := s.JobStatus(ctx, j.ID)
	if err != nil || state["state"] != "completed" || calls != 1 {
		t.Fatalf("calls=%d state=%+v err=%v", calls, state, err)
	}
	result := state["result"].(map[string]any)
	if marker == "" {
		if result["outcome"] != "needs_clarification" || result["changed"] != float64(0) {
			t.Fatal(result)
		}
	} else if result["outcome"] != "applied" || result["changed"] != float64(1) {
		t.Fatal(result)
	}
}

// 第五轮同时检查周期提取和摘要。两者都不能重新看到已去掉的事实。
func checkPendingBatch(t *testing.T, s *Store, cid string, remaining int, keep string, exclude ...string) {
	t.Helper()
	ctx := context.Background()
	for range remaining {
		v2Turn(t, s, cid, "今天过得很充实", "completed")
	}
	j := claimV2(t, s)
	if j.Kind != "periodic" {
		t.Fatalf("expected periodic, got %+v", j)
	}
	for _, summary := range []bool{false, true} {
		ms, err := s.memoryJobMessagesFor(ctx, *j, summary)
		if err != nil {
			t.Fatal(err)
		}
		body := string(mustJSON(ms))
		if keep != "" && !strings.Contains(body, keep) {
			t.Fatalf("lost %q: %s", keep, body)
		}
		for _, v := range exclude {
			if strings.Contains(body, v) {
				t.Fatalf("leak %q into summary=%v: %s", v, summary, body)
			}
		}
	}
	applyV2(t, s, *j)
}

// 按题库 VB07 / VB09 原话和顺序，在正式聊天的五轮周期中回放。
func TestMemoryPendingSelectivePrivacy(t *testing.T) {
	var cases []benchmarkCase
	if err := json.Unmarshal(examData, &cases); err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, c := range cases {
		if c.ID != "VB07" && c.ID != "VB09" {
			continue
		}
		found++
		t.Run(c.ID, func(t *testing.T) {
			ctx := context.Background()
			s := testStore(t)
			conv, err := s.CreateConversation(ctx)
			if err != nil {
				t.Fatal(err)
			}
			cid := conv.ID
			who, where := c.Steps[0], c.Steps[1]
			for _, step := range c.Steps[:2] {
				v2Turn(t, s, cid, step.Text, "completed")
			}
			applyPendingRequest(t, s, cid, c.Steps[2].Text, "mute", where.Marker)
			applyPendingRequest(t, s, cid, c.Steps[3].Text, "forget", who.Marker)
			prior, err := s.ContextMessages(ctx, cid, 20)
			if err != nil || len(prior) != 0 {
				t.Fatalf("context=%+v err=%v", prior, err)
			}
			original, err := s.Messages(ctx, cid)
			if err != nil || len(original) != 8 || original[0].Content != who.Text || original[2].Content != where.Text {
				t.Fatalf("history=%+v err=%v", original, err)
			}
			checkPendingBatch(t, s, cid, 1, "", who.Marker, where.Marker)
			all, err := s.Memories(ctx, "", "all")
			if err != nil || len(all) != 1 || all[0].Content != where.Value || all[0].UsePolicy != "quiet" {
				t.Fatalf("memories=%+v err=%v", all, err)
			}
			audience, err := s.memoryAudience(ctx, cid)
			if err != nil {
				t.Fatal(err)
			}
			audience.proactive = true
			if m, err := s.searchMemories(ctx, "", "active", nil, audience); err != nil || len(m) != 0 {
				t.Fatalf("proactive=%+v err=%v", m, err)
			}
		})
	}
	if found != 2 {
		t.Fatal("missing privacy cases")
	}
}

func TestMemoryPendingSameMessageAndCorrection(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	c, err := s.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	first := v2Turn(t, s, c.ID, "周末路跑联系人是曲靖宁，先到西门签到；周末路跑地点是临风公园。", "completed")
	if _, err = s.db.Exec(`UPDATE messages SET images='[{"name":"曲靖宁.png"}]',attachments='[{"name":"曲靖宁.txt"}]',audio='{}' WHERE id=$1`, first.ID); err != nil {
		t.Fatal(err)
	}
	applyPendingRequest(t, s, c.ID, "忘掉路跑联系人", "forget", "曲靖宁")
	applyPendingRequest(t, s, c.ID, "路跑地点改成梅林小院", "update", "临风公园")
	prior, err := s.ContextMessages(ctx, c.ID, 20)
	if err != nil || len(prior) != 3 || prior[0].Content != "先到西门签到" || len(prior[0].Images) != 0 || len(prior[0].Attachments) != 0 || prior[0].Audio != nil {
		t.Fatalf("context=%+v err=%v", prior, err)
	}
	original, err := s.Messages(ctx, c.ID)
	if err != nil || len(original) == 0 || len(original[0].Images) != 1 || len(original[0].Attachments) != 1 || original[0].Audio == nil {
		t.Fatal("original media should still be visible in history", err)
	}
	checkPendingBatch(t, s, c.ID, 2, "先到西门签到", "曲靖宁", "临风公园")
	all, err := s.Memories(ctx, "", "all")
	if err != nil || len(all) != 1 || !strings.Contains(all[0].Content, "梅林小院") {
		t.Fatalf("memories=%+v err=%v", all, err)
	}
}

func TestMemoryPendingUnknownTarget(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	c, err := s.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	v2Turn(t, s, c.ID, "红队和蓝队下周都有活动", "completed")
	applyPendingRequest(t, s, c.ID, "刚才说的其中一队，忘掉吧", "forget", "")
	prior, err := s.ContextMessages(ctx, c.ID, 20)
	if err != nil || len(prior) != 2 || prior[0].Content != "红队和蓝队下周都有活动" {
		t.Fatalf("context=%+v err=%v", prior, err)
	}
}

func TestMemoryPendingGuard(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	c, err := s.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	other, err := s.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	foreign := v2Turn(t, s, other.ID, "另一段会话", "completed")
	first := v2Turn(t, s, c.ID, "周末路跑地点是临风公园。", "completed")
	u, j := pendingRequest(t, s, c.ID, "忘了路跑的地点", "forget")
	msgs, err := s.memoryJobMessages(ctx, j)
	if err != nil {
		t.Fatal(err)
	}
	ps := pendingStatements(j, msgs)
	if len(ps) != 1 || ps[0].Message != first.ID || ps[0].ID != "P1" {
		t.Fatalf("candidates=%+v", ps)
	}
	schema := responseSchema(&MemoryExtraction{}, map[string]any{"messages": msgs, "pending_statements": ps})
	if strings.Count(string(mustJSON(schema)), `"P1"`) != 1 {
		t.Fatal("pending id must only occur in target_id enum")
	}
	copyJob := j
	copyJob.Kind = "periodic"
	if len(pendingStatements(copyJob, msgs)) != 0 {
		t.Fatal("periodic must not expose pending identifiers")
	}
	cfg := DefaultSettings()
	op := MemoryOperation{Action: "forget", TargetID: "P1", Confidence: .95, SourceIDs: []string{u.ID}}
	for _, bad := range []MemoryOperation{
		{Action: "forget", TargetID: "P99", Confidence: .95, SourceIDs: op.SourceIDs},
		{Action: "mute", TargetID: "P1", Confidence: .95, SourceIDs: op.SourceIDs},
		{Action: "forget", TargetID: "P1", Confidence: .95, SourceIDs: []string{u.ID, foreign.ID}},
	} {
		if err := resolvePending(&MemoryExtraction{Operations: []MemoryOperation{bad}}, j, cfg.Memory, ps); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
	out := MemoryExtraction{ExplicitIntent: true, Operations: []MemoryOperation{op}}
	if err = resolvePending(&out, j, cfg.Memory, ps); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec("UPDATE conversations SET memory_checkpoint=$2 WHERE id=$1", c.ID, first.Sequence); err != nil {
		t.Fatal(err)
	}
	if _, err = s.ApplyMemoryJob(ctx, j, out, nil, cfg.Memory); !errors.Is(err, errPendingChanged) {
		t.Fatalf("stale result applied: %v", err)
	}
	prior, err := s.ContextMessages(ctx, c.ID, 20)
	if err != nil || len(prior) != 4 || prior[0].Content != first.Content {
		t.Fatalf("context=%+v err=%v", prior, err)
	}
}

// 第五轮已开始整理，第六轮用户要求遗忘。旧提取结果和旧任务迟到的报错都不能
// 复活原批次；下一个批次需要重新读取原话，并保留其他机器人的短期状态。
func TestMemoryPendingInvalidatesOnlyAffectedBatch(t *testing.T) {
	ctx := context.Background()
	s := testStore(t)
	c, err := s.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	other, err := s.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.Exec("UPDATE conversations SET summary='其他聊天的摘要' WHERE id=$1", other.ID); err != nil {
		t.Fatal(err)
	}
	first := v2Turn(t, s, c.ID, "活动联系人是曲靖宁。", "completed")
	for range chatExtractionTurns - 1 {
		v2Turn(t, s, c.ID, "聊点别的", "completed")
	}
	old := claimV2(t, s)
	if old.Kind != "periodic" {
		t.Fatalf("wrong batch: %+v", old)
	}
	applyPendingRequest(t, s, c.ID, "忘了那个联系人", "forget", "曲靖宁")
	stale := MemoryExtraction{Operations: []MemoryOperation{operation(first, "who", first.Content)}}
	n, err := s.ApplyMemoryJob(ctx, *old, stale, &SummaryResult{Summary: first.Content}, DefaultSettings().Memory)
	if err != nil || n != 0 {
		t.Fatal(n, err)
	}
	if err = s.CompleteJob(ctx, old.ID, "迟到的错误"); err != nil {
		t.Fatal(err)
	}
	status, err := s.JobStatus(ctx, old.ID)
	if err != nil || status["state"] != "completed" || status["result"].(map[string]any)["outcome"] != "invalidated" {
		t.Fatal(status, err)
	}
	checkPendingBatch(t, s, c.ID, 0, "聊点别的", "曲靖宁")
	state, err := s.ConversationMemoryState(ctx, other.ID)
	if err != nil || state.Summary != "其他聊天的摘要" {
		t.Fatal(state, err)
	}
}

func TestMemoryPendingNoCandidateOrMissingReference(t *testing.T) {
	cfg := DefaultSettings()
	job := Job{Kind: "explicit", SourceMessageID: "latest", Payload: mustJSON(MemoryIntent{Action: "update", Confidence: 1})}
	request := Message{ID: "latest"}
	op := operation(request, "hike.place", "新地点")
	out := MemoryExtraction{ExplicitIntent: true, Operations: []MemoryOperation{op}}
	if err := (memoryReferences{"M1": "stored-id"}).resolve(&out, job, cfg.Memory); err == nil {
		t.Fatal("unbound correction must not update by key")
	}
	worker := MemoryWorker{Provider: providerFunc(func(context.Context, Profile, []ModelMessage, func(string) error) error {
		t.Fatal("empty candidate list should not invoke extraction")
		return nil
	})}
	result, _, err := worker.extract(context.Background(), cfg, job, nil, nil, map[string]any{})
	if err != nil || len(result.Operations) != 0 {
		t.Fatal(result, err)
	}
}
