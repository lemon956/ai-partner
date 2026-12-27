//go:build acceptance

package companion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func closureRequest(t *testing.T, remote, method, path, body string) string {
	return closureStatusRequest(t, remote, method, path, body, 200)
}

func closureStatusRequest(t *testing.T, remote, method, path, body string, expected int) string {
	t.Helper()
	request, err := http.NewRequest(method, remote+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer closure-owner")
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != expected && !(expected == 200 && response.StatusCode == 204) {
		t.Fatalf("%s %s: HTTP %d %s %v", method, path, response.StatusCode, raw, err)
	}
	return string(raw)
}

// 通过受限的上下文窗口检查裁剪优先级，确保用户最新问题不会被摘要和诊断信息挤出。
func TestMemoryClosureContextBudget(t *testing.T) {
	t.Run("STM-02/over_budget_then_short_turn_releases_lock", func(t *testing.T) {
		s := testStore(t)
		ctx := context.Background()
		settings := DefaultSettings()
		settings.Memory.Enabled = false
		settings.Memory.ContextTokens = 512
		settings.Profiles[0].ContextWindow = 4096
		settings.Profiles[0].MaxOutputTokens = 64
		settings.Profiles[0].BaseURL = "http://test.invalid"
		settings.Profiles[0].Model = "closure"
		if err := s.SaveSettings(ctx, settings); err != nil {
			t.Fatal(err)
		}
		var calls atomic.Int32
		provider := providerFunc(func(_ context.Context, p Profile, _ []ModelMessage, emit func(string) error) error {
			switch p.purpose {
			case "reply_planning":
				return emit(`{"calls":[]}`)
			case "capability_audit":
				return emit(`{"capabilities":[]}`)
			}
			calls.Add(1)
			return emit("TEST-MAP短请求完成")
		})
		remote := httptest.NewServer(NewServer(s, provider, Config{AccessToken: "closure-owner"}))
		defer remote.Close()
		c, _ := s.CreateConversation(ctx)
		raw, _ := json.Marshal(map[string]string{"content": strings.Repeat("中", 3000)})
		wire := closureStatusRequest(t, remote.URL, "POST", "/api/conversations/"+c.ID+"/messages", string(raw), 422)
		if !strings.Contains(wire, "预算") {
			t.Fatal(wire)
		}
		wire = closureRequest(t, remote.URL, "POST", "/api/conversations/"+c.ID+"/messages", `{"content":"短请求"}`)
		if !strings.Contains(wire, `"status":"completed"`) || calls.Load() != 1 {
			t.Fatalf("lock or retry failure: %s calls=%d", wire, calls.Load())
		}
		messages, _ := s.Messages(ctx, c.ID)
		if len(messages) != 4 || messages[1].Status != "failed" || messages[3].Status != "completed" {
			t.Fatal(messages)
		}
	})
	t.Run("STM-04/small_budget_keeps_latest_image_and_text", func(t *testing.T) {
		s := testStore(t)
		ctx := context.Background()
		c, _ := s.CreateConversation(ctx)
		settings := DefaultSettings()
		settings.Memory.Enabled = false
		settings.Memory.ContextTokens = 5000
		settings.Profiles[0].Model = "vision"
		settings.Profiles[0].BaseURL = "http://test.invalid"
		settings.VisionProfileID = "default"
		for i := 0; i < 5; i++ {
			image := ImageInput{Name: fmt.Sprintf("image-%d.png", i), ContentType: "image/png", Data: testPixel}
			u, a, e := s.BeginMemoryTurn(ctx, c.ID, fmt.Sprintf("TEST-MAP图%d", i), []ImageInput{image}, settings.Memory)
			if e != nil {
				t.Fatal(e)
			}
			if i < 4 {
				_, e = s.FinishMemoryTurn(ctx, a.ID, "已看图", "completed", u.ID, settings.Memory)
				if e != nil {
					t.Fatal(e)
				}
			}
		}
		messages, _, err := BuildContext(ctx, s, settings, c.ID, "TEST-MAP图4")
		if err != nil {
			t.Fatal(err)
		}
		images := 0
		used := 0
		for _, m := range messages[1:] {
			images += len(m.Images)
			used += estimatedTokens(m.Content) + 4096*len(m.Images)
		}
		last := messages[len(messages)-1]
		if images != 1 || last.Content != "TEST-MAP图4" || len(last.Images) != 1 || last.Images[0].Name != "image-4.png" || used > 5000 {
			t.Fatalf("latest image lost or budget exceeded: images=%d used=%d last=%+v", images, used, last)
		}
	})
}

// 复用同一来源模拟任务重试，区分真实的新证据和重复执行产生的相同记录。
func TestMemoryClosureSameSourceRetries(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	c, _ := s.CreateConversation(ctx)
	user := v2Turn(t, s, c.ID, "请记住，TEST-MAP每天阅读", "completed")
	op := operation(user, "user.reading", "用户每天阅读")
	var attempts atomic.Int32
	provider := providerFunc(func(_ context.Context, _ Profile, _ []ModelMessage, emit func(string) error) error {
		if attempts.Add(1) < 3 {
			return errors.New("controlled precommit failure")
		}
		raw, _ := json.Marshal(MemoryExtraction{ExplicitIntent: true, Operations: []MemoryOperation{op}})
		return emit(string(raw))
	})
	worker := MemoryWorker{Store: s, Provider: provider}
	for i := 0; i < 3; i++ {
		if _, err := s.db.Exec("UPDATE jobs SET available_at=now() WHERE id=$1", user.MemoryJobID); err != nil {
			t.Fatal(err)
		}
		if done, err := worker.RunOnce(ctx); err != nil || !done {
			t.Fatalf("attempt %d: %v %v", i, done, err)
		}
		ms, _ := s.Memories(ctx, "", "active")
		if i < 2 && len(ms) != 0 {
			t.Fatal("failed attempt partly committed", ms)
		}
	}
	before, _ := s.Memories(ctx, "", "active")
	if len(before) != 1 {
		t.Fatal(before)
	}
	// Controlled at-least-once redelivery of the same source after commit. Only
	// this test's row is reset; production job completion is transactionally atomic.
	for i := 0; i < 3; i++ {
		if _, err := s.db.Exec("UPDATE jobs SET state='pending',available_at=now(),attempts=0 WHERE id=$1", user.MemoryJobID); err != nil {
			t.Fatal(err)
		}
		if done, err := worker.RunOnce(ctx); err != nil || !done {
			t.Fatal(done, err)
		}
	}
	after, _ := s.Memories(ctx, "", "active")
	if len(after) != 1 || before[0].ID != after[0].ID || before[0].LastConfirmedAt != after[0].LastConfirmedAt || before[0].StabilityDays != after[0].StabilityDays || before[0].Confidence != after[0].Confidence {
		t.Fatalf("MEM-14 same source rehearsed itself: before=%+v after=%+v", before, after)
	}
	var evidence int
	if err := s.db.QueryRow("SELECT count(*) FROM memory_evidence WHERE memory_id=$1", after[0].ID).Scan(&evidence); err != nil || evidence != 1 {
		t.Fatal(evidence, err)
	}
}

func TestMemoryClosureShortTermOptOutIsolation(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	settings := DefaultSettings()
	settings.Memory.ExtractionInterval = 3
	if err := s.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	c, _ := s.CreateConversation(ctx)
	first := r1Turn(t, s, c.ID, "TEST-MAP本次会话只用英文，不作为长期偏好", "completed", "skip", settings.Memory)
	r1Turn(t, s, c.ID, "TEST-MAP普通交流一", "completed", "none", settings.Memory)
	r1Turn(t, s, c.ID, "TEST-MAP普通交流二", "completed", "none", settings.Memory)
	var sawExtraction, sawSummary bool
	provider := providerFunc(func(_ context.Context, _ Profile, model []ModelMessage, emit func(string) error) error {
		var input struct {
			Messages []EvidenceMessage `json:"messages"`
		}
		if err := json.Unmarshal([]byte(model[1].Content), &input); err != nil {
			return err
		}
		found := false
		for _, m := range input.Messages {
			found = found || m.ID == first.ID
		}
		if model[0].Content == automaticMemoryPrompt {
			sawExtraction = true
			if found {
				t.Error("private temporary requirement entered long-term extraction")
			}
			return emit(`{"explicit_intent":false,"operations":[]}`)
		}
		if model[0].Content == conversationSummaryPrompt {
			sawSummary = true
			if !found {
				t.Error("temporary requirement lost from session summary")
			}
			return emit(`{"summary":"本次只用英文","working_state":{"topic":"本次交流","goal":"","constraints":["本次只用英文"],"open_questions":[]}}`)
		}
		return errors.New("unexpected model call")
	})
	worker := MemoryWorker{Store: s, Provider: provider}
	if done, err := worker.RunOnce(ctx); !done || err != nil {
		t.Fatal(done, err)
	}
	if done, err := worker.RunOnce(ctx); !done || err != nil {
		t.Fatal(done, err)
	}
	state, _ := s.ConversationMemoryState(ctx, c.ID)
	memories, _ := s.Memories(ctx, "", "all")
	if !sawExtraction || !sawSummary || len(memories) != 0 || !strings.Contains(state.Summary, "英文") {
		t.Fatal("short/long separation failed", state, memories)
	}
	other, _ := s.CreateConversation(ctx)
	r1Turn(t, s, other.ID, "TEST-MAP中文新会话", "completed", "none", settings.Memory)
	model, _, err := BuildContext(ctx, s, settings, other.ID, "中文新会话")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range model {
		if strings.Contains(m.Content, "本次只用英文") {
			t.Fatal("temporary state crossed conversations")
		}
	}
	// A genuinely forgotten source must remain excluded from summary reads.
	u := v2Turn(t, s, c.ID, "请记住，TEST-MAP旧茶资料", "completed")
	j := claimV2(t, s)
	applyV2(t, s, *j, operation(u, "user.oldtea", "用户旧茶资料"))
	active, _ := s.Memories(ctx, "", "active")
	if len(active) != 1 {
		t.Fatal(active)
	}
	if _, err := s.ChangeMemory(ctx, active[0].ID, nil); err != nil {
		t.Fatal(err)
	}
	var end int64
	s.db.QueryRow("SELECT max(sequence) FROM messages WHERE conversation_id=$1", c.ID).Scan(&end)
	rows, err := s.memorySummaryMessages(ctx, Job{Kind: "periodic", ConversationID: c.ID, EndSequence: end})
	if err != nil {
		t.Fatal(err)
	}
	foundTemp := false
	for _, m := range rows {
		foundTemp = foundTemp || m.ID == first.ID
		if m.ID == u.ID {
			t.Fatal("forgotten source returned to summary")
		}
	}
	if !foundTemp {
		t.Fatal("valid temporary state was lost")
	}
}

func TestMemoryClosureOnlySkippedTurnsStillHaveSessionState(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	settings := DefaultSettings()
	settings.Memory.ExtractionInterval = 3
	if err := s.SaveSettings(ctx, settings); err != nil {
		t.Fatal(err)
	}
	c, _ := s.CreateConversation(ctx)
	for _, text := range []string{"TEST-MAP仅本次英文，不存长期", "TEST-MAP仅本轮简短回答，不存长期", "TEST-MAP仅本轮讨论路线，不存长期"} {
		r1Turn(t, s, c.ID, text, "completed", "skip", settings.Memory)
	}
	var calls int
	provider := providerFunc(func(_ context.Context, _ Profile, messages []ModelMessage, emit func(string) error) error {
		calls++
		if messages[0].Content != conversationSummaryPrompt {
			t.Fatal("all skip turns entered long-term extraction")
		}
		var input struct {
			Messages []EvidenceMessage `json:"messages"`
		}
		json.Unmarshal([]byte(messages[1].Content), &input)
		if len(input.Messages) != 6 {
			t.Fatal("short-term skip context missing", input.Messages)
		}
		return emit(`{"summary":"本次英文、简短回答并讨论路线","working_state":{"topic":"路线","goal":"","constraints":["本次英文","简短回答"],"open_questions":[]}}`)
	})
	worker := MemoryWorker{Store: s, Provider: provider}
	if done, err := worker.RunOnce(ctx); !done || err != nil {
		t.Fatal(done, err)
	}
	if done, err := worker.RunOnce(ctx); !done || err != nil {
		t.Fatal(done, err)
	}
	state, _ := s.ConversationMemoryState(ctx, c.ID)
	memories, _ := s.Memories(ctx, "", "all")
	if calls != 1 || !strings.Contains(state.Summary, "英文") || state.Checkpoint == 0 || len(memories) != 0 {
		t.Fatal(calls, state, memories)
	}
}

func TestMemoryClosureDisabledUpdateBoundaries(t *testing.T) {
	for _, inflight := range []bool{false, true} {
		t.Run(fmt.Sprintf("MEM-16/inflight=%v", inflight), func(t *testing.T) {
			s := testStore(t)
			ctx := context.Background()
			settings := DefaultSettings()
			if err := s.SaveSettings(ctx, settings); err != nil {
				t.Fatal(err)
			}
			old, err := s.AddMemory(ctx, "TEST-MAP已有鱼类偏好", "preference", "", "active")
			if err != nil {
				t.Fatal(err)
			}
			c, _ := s.CreateConversation(ctx)
			user := v2Turn(t, s, c.ID, "请记住，TEST-MAP新的公制偏好", "completed")
			started, release := make(chan struct{}), make(chan struct{})
			var calls atomic.Int32
			provider := providerFunc(func(_ context.Context, _ Profile, _ []ModelMessage, emit func(string) error) error {
				calls.Add(1)
				close(started)
				<-release
				raw, _ := json.Marshal(MemoryExtraction{ExplicitIntent: true, Operations: []MemoryOperation{operation(user, "user.units", "用户使用公制")}})
				return emit(string(raw))
			})
			worker := MemoryWorker{Store: s, Provider: provider}
			done := make(chan error, 1)
			if inflight {
				go func() { _, err := worker.RunOnce(ctx); done <- err }()
				select {
				case <-started:
				case <-time.After(3 * time.Second):
					t.Fatal("worker did not start")
				}
			}
			settings.Memory.Enabled = false
			if err := s.SaveSettings(ctx, settings); err != nil {
				t.Fatal(err)
			}
			if inflight {
				close(release)
				if err := <-done; err != nil {
					t.Fatal(err)
				}
			} else {
				if _, err := worker.RunOnce(ctx); err != nil {
					t.Fatal(err)
				}
			}
			ms, _ := s.Memories(ctx, "", "active")
			want := 1
			if inflight {
				want = 2
			}
			if len(ms) != want || (!inflight && calls.Load() != 0) {
				t.Fatalf("documented running/pending boundary: inflight=%v memories=%+v calls=%d", inflight, ms, calls.Load())
			}
			next, _, err := s.BeginMemoryTurn(ctx, c.ID, "TEST-MAP关闭后新消息", nil, settings.Memory)
			if err != nil || next.MemoryJobID != "" {
				t.Fatal(next, err)
			}
			recalled, err := s.RecallRanked(ctx, settings, c.ID, "鱼类偏好", nil)
			found := false
			for _, m := range recalled {
				found = found || m.ID == old.ID
			}
			if err != nil || !found {
				t.Fatal("existing memory unavailable after update disabled", err, recalled)
			}
		})
	}
}

type closureRAGFixture struct {
	store    *Store
	settings Settings
	provider *CompatibleProvider
	mode     *atomic.Value
	url      string
}

func newClosureRAGFixture(t *testing.T) closureRAGFixture {
	t.Helper()
	s := testStore(t)
	mode := &atomic.Value{}
	mode.Store("")
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Input     []string `json:"input"`
			Documents []string `json:"documents"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		stage := ""
		if strings.HasSuffix(r.URL.Path, "embeddings") {
			stage = "embedding"
		}
		if strings.Contains(r.URL.Path, "rerank") {
			stage = "rerank"
		}
		fault := mode.Load().(string)
		if stage != "" && strings.HasPrefix(fault, stage+"/") {
			switch strings.TrimPrefix(fault, stage+"/") {
			case "429":
				writeJSON(w, 429, map[string]string{"error": "controlled rate limit"})
				return
			case "timeout":
				select {
				case <-r.Context().Done():
				case <-time.After(7 * time.Second):
				}
				return
			case "invalid":
				if stage == "embedding" {
					writeJSON(w, 200, map[string]any{"data": []map[string]any{{"index": 0, "embedding": []float32{1, 0}}}})
				} else {
					writeJSON(w, 200, map[string]any{"results": []map[string]any{{"index": 0, "relevance_score": 2}}})
				}
				return
			}
		}
		if strings.HasSuffix(r.URL.Path, "embeddings") {
			items := []map[string]any{}
			for i, text := range body.Input {
				vector := []float32{1, 0, 0}
				if strings.Contains(text, "蓝莓") {
					vector = []float32{0, 1, 0}
				}
				if strings.Contains(text, "火箭") {
					vector = []float32{0, 0, 1}
				}
				items = append(items, map[string]any{"index": i, "embedding": vector})
			}
			writeJSON(w, 200, map[string]any{"data": items})
			return
		}
		if strings.HasSuffix(r.URL.Path, "rerank") {
			items := []map[string]any{}
			for i := range body.Documents {
				items = append(items, map[string]any{"index": i, "relevance_score": .9})
			}
			writeJSON(w, 200, map[string]any{"results": items})
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"TEST-MAP普通聊天已完成\"}}]}\n\ndata: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	}))
	t.Cleanup(upstream.Close)
	settings := DefaultSettings()
	settings.Profiles[0].BaseURL = upstream.URL
	settings.Profiles[0].Model = "chat-closure"
	for _, role := range []string{"embedding", "rerank"} {
		p := settings.Profiles[0]
		p.ID = role
		p.Model = role + "-closure"
		p.Capabilities = []string{role}
		p.EmbeddingDimensions = 3
		settings.Profiles = append(settings.Profiles, p)
	}
	settings.EmbeddingProfileID = "embedding"
	settings.RerankProfileID = "rerank"
	if err := s.SaveSettings(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
	return closureRAGFixture{s, settings, NewCompatibleProvider(), mode, upstream.URL}
}
func (f closureRAGFixture) embedAll(t *testing.T) {
	t.Helper()
	worker := MemoryWorker{Store: f.store, Provider: f.provider}
	for i := 0; i < 30; i++ {
		processed, err := worker.RunOnce(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if !processed {
			return
		}
	}
	t.Fatal("embedding queue did not drain")
}

// 检查混合检索的正常路径与部分依赖失效时的表现，避免把向量故障等同于没有记忆。
func TestMemoryClosureHybridAndFaults(t *testing.T) {
	t.Run("RAG-02/keyword_vector_english_unrelated_and_dedup", func(t *testing.T) {
		f := newClosureRAGFixture(t)
		ctx := context.Background()
		c, _ := f.store.CreateConversation(ctx)
		a, _ := f.store.AddMemory(ctx, "用户喝茶不加糖", "preference", "", "active")
		f.store.AddMemory(ctx, "用户喜欢蓝莓蛋糕", "preference", "", "active")
		f.embedAll(t)
		for _, enabled := range []bool{false, true} {
			for _, query := range []string{"喝茶不加糖", "tea without sugar", "火箭发动机"} {
				provider := f.provider
				if !enabled {
					provider = nil
				}
				ms, err := f.store.RecallRanked(ctx, f.settings, c.ID, query, provider)
				if err != nil {
					t.Fatal(err)
				}
				seen := map[string]bool{}
				found := false
				for _, m := range ms {
					if seen[m.ID] {
						t.Fatal("merged recall duplicated candidate")
					}
					seen[m.ID] = true
					found = found || m.ID == a.ID
				}
				want := query == "喝茶不加糖" || enabled && query == "tea without sugar"
				if found != want || query == "火箭发动机" && len(ms) > 0 {
					t.Fatalf("enabled=%v query=%s got=%+v", enabled, query, ms)
				}
			}
		}
	})
	for _, stage := range []string{"embedding", "rerank"} {
		for _, fault := range []string{"429", "timeout", "invalid"} {
			t.Run("RAG-03/"+stage+"/"+fault, func(t *testing.T) {
				f := newClosureRAGFixture(t)
				ctx := context.Background()
				f.store.AddMemory(ctx, "用户喝茶不加糖", "preference", "", "active")
				f.store.AddMemory(ctx, "用户喜欢温热茶", "preference", "", "active")
				f.embedAll(t)
				// Disable new updates so this scenario measures foreground recall failures.
				f.settings.Memory.Enabled = false
				if err := f.store.SaveSettings(ctx, f.settings); err != nil {
					t.Fatal(err)
				}
				c, _ := f.store.CreateConversation(ctx)
				f.mode.Store(stage + "/" + fault)
				remote := httptest.NewServer(NewServer(f.store, f.provider, Config{AccessToken: "closure-owner"}))
				defer remote.Close()
				started := time.Now()
				wire := closureRequest(t, remote.URL, "POST", "/api/conversations/"+c.ID+"/messages", `{"content":"TEST-MAP喝茶的建议"}`)
				elapsed := time.Since(started)
				if !strings.Contains(wire, `"status":"completed"`) || elapsed > 5200*time.Millisecond {
					t.Fatalf("fallback hung or failed: %s elapsed=%s", wire, elapsed)
				}
				if fault == "timeout" && elapsed < 3800*time.Millisecond {
					t.Fatalf("timeout was not exercised: %s", elapsed)
				}
				var count int
				if err := f.store.db.QueryRow("SELECT count(*) FROM memory_recalls WHERE conversation_id=$1", c.ID).Scan(&count); err != nil || count < 1 {
					t.Fatal("lexical fallback absent", count, err)
				}
				t.Logf("foreground fallback stage=%s fault=%s measured=%s", stage, fault, elapsed)
			})
		}
	}
}

func TestMemoryClosureTemporalVersionsAndForget(t *testing.T) {
	t.Run("MEM-19/current_past_and_future_plan", func(t *testing.T) {
		s := testStore(t)
		ctx := context.Background()
		c, _ := s.CreateConversation(ctx)
		add := func(text, key, content, kind string, from, to, occurred *string) {
			u := v2Turn(t, s, c.ID, "请记住，"+text, "completed")
			j := claimV2(t, s)
			op := operation(u, key, content)
			op.Kind = kind
			op.ValidFrom = from
			op.ValidTo = to
			op.OccurredAt = occurred
			applyV2(t, s, *j, op)
		}
		at := time.Now().UTC()
		current := stamp(at.Add(-time.Hour))
		oldFrom := "2020-01-01T00:00:00Z"
		oldTo := "2021-01-01T00:00:00Z"
		future := stamp(at.AddDate(0, 1, 0))
		add("当前住杭州", "user.home", "用户当前住杭州", "fact", &current, nil, nil)
		add("2020年住南京", "user.home", "用户2020年住南京", "fact", &oldFrom, &oldTo, &oldFrom)
		add("下月计划搬苏州", "user.home.plan", "用户计划下月搬到苏州，尚未发生", "event", &current, nil, &future)
		active, _ := s.Memories(ctx, "", "active")
		all, _ := s.Memories(ctx, "", "all")
		currentFound, planFound, pastFound := false, false, false
		for _, m := range all {
			if m.Content == "用户当前住杭州" {
				currentFound = m.Status == "active"
			}
			if strings.Contains(m.Content, "计划") {
				planFound = m.Status == "active" && m.OccurredAt != nil && *m.OccurredAt == future
			}
			if strings.Contains(m.Content, "南京") {
				pastFound = m.Status == "superseded" && m.ValidTo != nil
			}
		}
		if len(active) != 2 || !currentFound || !planFound || !pastFound {
			t.Fatalf("temporal state mixed: %+v", all)
		}
		for _, query := range []string{"杭州", "2020南京", "下月计划苏州", "不要忘记2020南京住址", "Don't forget my 2020南京住址"} {
			memories, e := s.RecallRanked(ctx, DefaultSettings(), c.ID, query, nil)
			if e != nil || len(memories) == 0 {
				t.Fatal(query, memories, e)
			}
			for _, m := range memories {
				if query == "杭州" && strings.Contains(m.Content, "南京") {
					t.Fatal("past leaked as present")
				}
			}
		}
		query := "我现在的住址是什么？只回答当前资料，不要把以前的地址当作当前地址。"
		settings := DefaultSettings()
		settings.Memory.RecallThreshold = 0
		memories, err := s.RecallRanked(ctx, settings, c.ID, query, nil)
		if err != nil || len(memories) == 0 {
			t.Fatal("current-address query unavailable", memories, err)
		}
		for _, m := range memories {
			if m.Status != "active" || strings.Contains(m.Content, "南京") {
				t.Fatal("negated historical clause retrieved old address", m)
			}
		}
	})
	t.Run("MEM-20_MEM-22/three_versions_vectors_recalls_forget_then_delete", func(t *testing.T) {
		f := newClosureRAGFixture(t)
		s := f.store
		ctx := context.Background()
		c, _ := s.CreateConversation(ctx)
		sources := []string{}
		for _, version := range []string{"红茶", "绿茶", "乌龙茶"} {
			u := v2Turn(t, s, c.ID, "请记住，TEST-MAP现在喝"+version, "completed")
			sources = append(sources, u.ID)
			j := claimV2(t, s)
			applyV2(t, s, *j, operation(u, "user.drink", "用户喝"+version))
			f.embedAll(t)
		}
		all, _ := s.Memories(ctx, "", "all")
		if len(all) != 3 {
			t.Fatal(all)
		}
		var vectors int
		if e := s.db.QueryRow("SELECT count(*) FROM memory_embeddings").Scan(&vectors); e != nil || vectors != 3 {
			t.Fatal(vectors, e)
		}
		if _, e := s.RecallRanked(ctx, f.settings, c.ID, "以前喝的茶", f.provider); e != nil {
			t.Fatal(e)
		}
		active, _ := s.Memories(ctx, "", "active")
		if len(active) != 1 {
			t.Fatal(active)
		}
		remote := httptest.NewServer(NewServer(s, f.provider, Config{AccessToken: "closure-owner"}))
		defer remote.Close()
		closureRequest(t, remote.URL, "DELETE", "/api/memories/"+active[0].ID, "")
		for _, table := range []string{"memories", "memory_embeddings", "memory_evidence", "memory_recalls"} {
			var count int
			if e := s.db.QueryRow("SELECT count(*) FROM " + table).Scan(&count); e != nil || count != 0 {
				t.Fatal(table, count, e)
			}
		}
		for _, id := range sources {
			var allowed int
			if e := s.db.QueryRow("SELECT memory_allowed FROM messages WHERE id=$1", id).Scan(&allowed); e != nil || allowed != 0 {
				t.Fatal(id, allowed, e)
			}
		}
		messages, _ := s.Messages(ctx, c.ID)
		if len(messages) != 6 || !strings.Contains(messages[0].Content, "红茶") {
			t.Fatal("forget incorrectly removed original chat")
		}
		closureRequest(t, remote.URL, "DELETE", "/api/conversations/"+c.ID, "")
		if _, e := s.ConversationMemoryState(ctx, c.ID); e == nil {
			t.Fatal("deleted conversation still usable")
		}
		var count int
		if e := s.db.QueryRow("SELECT count(*) FROM messages WHERE conversation_id=$1", c.ID).Scan(&count); e != nil || count != 0 {
			t.Fatal(count, e)
		}
	})
	t.Run("RAG-09/history_and_pinned_budget", func(t *testing.T) {
		s := testStore(t)
		ctx := context.Background()
		settings := DefaultSettings()
		settings.Memory.ContextTokens = 1500
		c, _ := s.CreateConversation(ctx)
		for i := 0; i < 6; i++ {
			m, e := s.AddMemory(ctx, fmt.Sprintf("核心%d %s", i, strings.Repeat("核心资料", 200)), "fact", "", "active")
			if e != nil {
				t.Fatal(e)
			}
			if _, e = s.db.Exec("UPDATE memories SET pinned=true WHERE id=$1", m.ID); e != nil {
				t.Fatal(e)
			}
		}
		old, e := s.AddMemory(ctx, "用户2020年参加TEST-MAP历史活动", "event", "", "active")
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.db.Exec("UPDATE memories SET last_confirmed_at=now()-interval '365 days',stability_days=1,confidence=.88 WHERE id=$1", old.ID); e != nil {
			t.Fatal(e)
		}
		r1Turn(t, s, c.ID, "无关当前消息", "completed", "none", settings.Memory)
		msgs, memories, e := BuildContext(ctx, s, settings, c.ID, "无关当前消息")
		if e != nil {
			t.Fatal(e)
		}
		if len(memories) > 3 || estimatedTokens(msgs[0].Content)+estimatedTokens(msgs[len(msgs)-1].Content)+settings.Profiles[0].MaxOutputTokens > settings.Profiles[0].ContextWindow {
			t.Fatal("pinned supplement or total context unbounded", len(memories))
		}
		historical, e := s.RecallRanked(ctx, settings, c.ID, "2020年TEST-MAP历史活动", nil)
		found := false
		for _, m := range historical {
			if m.ID == old.ID {
				found = m.Decay == 1 && m.Confidence == .88
			}
		}
		if e != nil || !found {
			t.Fatal("old event lost or confidence decayed", historical, e)
		}
	})
}

// 语义相近的事实仍受机器人范围限制，向量路径不能绕过可见性判断。
func TestMemoryP0ScopedVectorRetrieval(t *testing.T) {
	f := newClosureRAGFixture(t)
	ctx := context.Background()
	a, b := p0Chat(t, f.store, "a"), p0Chat(t, f.store, "b")
	saved, err := f.store.addScopedMemory(ctx, "喝茶不加糖", "agreement", "", "active", visibilityChange{Scope: "relationship", CompanionID: "a", UsePolicy: "normal"})
	if err != nil {
		t.Fatal(err)
	}
	f.embedAll(t)
	for _, c := range []Conversation{a, b} {
		hits, err := f.store.RecallRanked(ctx, f.settings, c.ID, "tea without sugar", f.provider)
		if err != nil {
			t.Fatal(err)
		}
		if c.ID == a.ID {
			if len(hits) != 1 || hits[0].ID != saved.ID || hits[0].vectorSimilarity == nil {
				t.Fatal("missing scoped vector", hits)
			}
		} else if len(hits) > 0 {
			t.Fatal("vector escaped companion", hits)
		}
	}
}
