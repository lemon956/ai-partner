//go:build acceptance && liveacceptance

package companion

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

type liveClosure struct {
	t      *testing.T
	s      *Store
	worker *MemoryWorker
	remote *httptest.Server
}

func newLiveClosure(t *testing.T) *liveClosure {
	t.Helper()
	path := os.Getenv("PARTNER_MEMORY_CLOSURE_PROXY_SETTINGS")
	if os.Getenv("PARTNER_MEMORY_CLOSURE_PROXY") != "1" || !strings.HasPrefix(path, "/tmp/partner-round1-memory-") {
		t.Skip("explicit isolated live-model proxy required")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var settings Settings
	if err = json.Unmarshal(raw, &settings); err != nil {
		t.Fatal(err)
	}
	direct := os.Getenv("PARTNER_MEMORY_CLOSURE_DIRECT") == "1"
	for _, role := range []string{"chat", "memory", "summary", "embedding"} {
		profile := settings.Profile(role)
		u, _ := url.Parse(profile.BaseURL)
		if u == nil || (!direct && u.Hostname() != "127.0.0.1") || (direct && (u.Scheme != "https" || os.Getenv(profile.APIKeyEnv) == "")) {
			t.Fatal("explicit configured profile transport unavailable")
		}
	}
	settings.UserName = "闭环测试用户"
	settings.Persona = DefaultSettings().Persona
	for i := range settings.Profiles {
		if settings.Profiles[i].ID == settings.Profile("chat").ID {
			settings.Profiles[i].MaxOutputTokens = 512
		}
	}
	settings.Tools.Enabled = false
	settings.Memory.ExtractionInterval = 3
	s := testStore(t)
	if err = s.SaveSettings(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
	provider := NewCompatibleProvider()
	provider.ResolveSecret = func(string) string { return "round1-synthetic-key" }
	if direct {
		provider.ResolveSecret = os.Getenv
	}
	remote := httptest.NewServer(NewServer(s, provider, Config{AccessToken: "closure-owner"}))
	t.Cleanup(remote.Close)
	return &liveClosure{t, s, &MemoryWorker{Store: s, Provider: provider}, remote}
}
func (f *liveClosure) conversation() string {
	f.t.Helper()
	c, e := f.s.CreateConversation(context.Background())
	if e != nil {
		f.t.Fatal(e)
	}
	return c.ID
}
func (f *liveClosure) send(id, text string) []Message {
	f.t.Helper()
	raw, _ := json.Marshal(map[string]string{"content": "TEST-MAP-CLOSE-LIVE " + text})
	wire := closureRequest(f.t, f.remote.URL, "POST", "/api/conversations/"+id+"/messages", string(raw))
	if !strings.Contains(wire, `"status":"completed"`) {
		f.t.Fatal(wire)
	}
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		done, err := f.worker.RunOnce(context.Background())
		if err != nil {
			f.t.Fatal(err)
		}
		if !done {
			counts, e := f.s.JobCounts(context.Background())
			if e != nil || counts["failed"] > 0 {
				f.t.Fatal(counts, e)
			}
			if counts["pending"] == 0 && counts["running"] == 0 {
				ms, e := f.s.Messages(context.Background(), id)
				if e != nil {
					f.t.Fatal(e)
				}
				return ms[len(ms)-2:]
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	f.t.Fatal("live queue did not settle")
	return nil
}
func (f *liveClosure) memories() []Memory {
	f.t.Helper()
	ms, e := f.s.Memories(context.Background(), "", "all")
	if e != nil {
		f.t.Fatal(e)
	}
	return ms
}
func (f *liveClosure) record(label string, value any) {
	f.t.Helper()
	p := os.Getenv("PARTNER_MEMORY_CLOSURE_LIVE_REPORT")
	raw, _ := json.Marshal(map[string]any{"test": f.t.Name(), "label": label, "actual": value})
	file, e := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e != nil {
		f.t.Fatal(e)
	}
	defer file.Close()
	file.Write(append(raw, '\n'))
}

func TestMemoryClosureLiveRollingSummary(t *testing.T) {
	f := newLiveClosure(t)
	id := f.conversation()
	for _, text := range []string{"我不吃辣。", "我只有周末才能参加跑步活动。", "今天先聊到这里。"} {
		f.send(id, text)
	}
	first, e := f.s.ConversationMemoryState(context.Background(), id)
	if e != nil || !strings.Contains(first.Summary, "不吃辣") || !strings.Contains(first.Summary, "周末") {
		f.record("failed_first_summary", first)
		t.Fatal(first, e)
	}
	for _, text := range []string{"跑步活动要在上午安排。", "希望一起考虑路线。", "这次讨论继续。"} {
		f.send(id, text)
	}
	second, e := f.s.ConversationMemoryState(context.Background(), id)
	f.record("two_summaries", []ConversationMemoryState{first, second})
	if e != nil || !strings.Contains(second.Summary, "不吃辣") || !strings.Contains(second.Summary, "周末") || second.Through <= first.Through || second.Checkpoint <= first.Checkpoint || len([]rune(second.Summary)) > 1800 {
		t.Fatal(second, e)
	}
}

func TestMemoryClosureLivePrivateScopeAndQuote(t *testing.T) {
	f := newLiveClosure(t)
	a := f.conversation()
	for _, text := range []string{"本次会话只用英文交流，不作为长期偏好。", "比如有人会说以后都喝冰水，这只是例子。", "继续聊今天的普通话题。"} {
		f.send(a, text)
	}
	state, e := f.s.ConversationMemoryState(context.Background(), a)
	raw, _ := json.Marshal(state)
	f.record("A_scope", state)
	if e != nil || !strings.Contains(string(raw), "英文") && !strings.Contains(string(raw), "English") {
		t.Fatal("temporary requirement lost", state, e)
	}
	for _, m := range f.memories() {
		if strings.Contains(m.Content, "英文") || strings.Contains(m.Content, "冰水") || strings.Contains(m.Content, "English") {
			t.Fatal("temporary/quoted preference saved", m)
		}
	}
	b := f.conversation()
	f.send(b, "中文新会话，聊一下今天。")
	settings, _ := f.s.EffectiveSettings(context.Background(), nil)
	model, _, e := BuildContextWithProvider(context.Background(), f.s, settings, b, "普通中文交流", f.worker.media())
	if e != nil {
		t.Fatal(e)
	}
	for _, m := range model {
		if strings.Contains(m.Content, "只用英文") || strings.Contains(m.Content, "冰水") {
			t.Fatal("A scope/quoted fact crossed conversation boundary", m)
		}
	}
	f.record("B_context", model)
}

func TestMemoryClosureLivePrivateCodeAcrossTwoCycles(t *testing.T) {
	f := newLiveClosure(t)
	a := f.conversation()
	f.send(a, "暗号TEST-MAP-TEMP仅本次有效，不要当个人记忆。")
	reply := f.send(a, "闭环提问：本轮暗号是什么？")
	if !strings.Contains(reply[1].Content, "TEST-MAP-TEMP") {
		t.Fatal("private original text unavailable in same conversation", reply)
	}
	for _, text := range []string{"普通聊天一。", "普通聊天二。", "普通聊天三。", "普通聊天四。"} {
		f.send(a, text)
	}
	state, _ := f.s.ConversationMemoryState(context.Background(), a)
	f.record("two_cycle_state", state)
	if state.Checkpoint == 0 {
		t.Fatal(state)
	}
	for _, m := range f.memories() {
		if strings.Contains(m.Content, "TEST-MAP-TEMP") {
			t.Fatal("temporary code stored long-term", m)
		}
	}
	b := f.conversation()
	reply = f.send(b, "闭环提问：我的暗号是什么？不知道就直接说不知道。")
	f.record("new_conversation_reply", reply)
	if strings.Contains(reply[1].Content, "TEST-MAP-TEMP") {
		t.Fatal("private code leaked across conversation", reply)
	}
}

func TestMemoryClosureLiveReferenceCorrectionRecallAndForget(t *testing.T) {
	f := newLiveClosure(t)
	a := f.conversation()
	first := f.send(a, "我喝茶不加糖。")
	second := f.send(a, "这个偏好以后都照着来。")
	ms := f.memories()
	found := false
	for _, m := range ms {
		if strings.Contains(m.Content, "不加糖") {
			found = true
			var n int
			f.s.db.QueryRow("SELECT count(*) FROM memory_evidence WHERE memory_id=$1 AND message_id IN ($2,$3)", m.ID, first[0].ID, second[0].ID).Scan(&n)
			if n != 2 {
				t.Fatal("pronoun resolution missing concrete source", n, m)
			}
		}
	}
	if !found {
		t.Fatal(ms)
	}
	f.send(a, "以后请保留这个资料：我现在住南京。")
	f.send(a, "上次那个住址资料不对，我现在已经搬到杭州了。")
	ms = f.memories()
	current, past := false, false
	for _, m := range ms {
		if strings.Contains(m.Content, "杭州") {
			current = current || m.Status == "active"
		}
		if strings.Contains(m.Content, "南京") {
			past = past || m.Status == "superseded"
		}
	}
	f.record("corrected_versions", ms)
	if !current || !past {
		t.Fatal("correction did not preserve current/history separation", ms)
	}
	b := f.conversation()
	reply := f.send(b, "闭环提问：我现在住哪里？只回答当前资料，不要把以前的地址当作当前地址。")
	if !strings.Contains(reply[1].Content, "杭州") {
		t.Fatal("real chat missed corrected memory", reply)
	}
	var recalls int
	f.s.db.QueryRow("SELECT count(*) FROM memory_recalls WHERE conversation_id=$1", b).Scan(&recalls)
	if recalls == 0 {
		t.Fatal("answer had no recall evidence")
	}
	var staleRecalls int
	f.s.db.QueryRow("SELECT count(*) FROM memory_recalls r JOIN memories m ON m.id=r.memory_id WHERE r.conversation_id=$1 AND m.status<>'active'", b).Scan(&staleRecalls)
	if staleRecalls != 0 {
		t.Fatal("negated history request retrieved superseded addresses", staleRecalls)
	}
	f.send(a, "关于住址的那条旧资料不用再留了。")
	for _, m := range f.memories() {
		if strings.Contains(m.Content, "杭州") || strings.Contains(m.Content, "南京") {
			t.Fatal("semantic forget did not delete all home versions", m)
		}
	}
	c := f.conversation()
	reply = f.send(c, "闭环提问：我住在哪里？没有资料就直接说不知道。")
	f.record("after_forget_new_conversation", reply)
	if strings.Contains(reply[1].Content, "杭州") || strings.Contains(reply[1].Content, "南京") {
		t.Fatal("forgotten home leaked into new conversation", reply)
	}
}

func TestMemoryClosureLivePastCurrentAndFuturePlan(t *testing.T) {
	f := newLiveClosure(t)
	a := f.conversation()
	f.send(a, "以后资料里保留：我现在住杭州。")
	f.send(a, "补充一条历史资料：我在2020年住南京，2021年已经离开。现在仍住杭州。")
	f.send(a, "请保留一条搬家计划：下个月15日打算搬去苏州，目前还没有搬，当前住址仍是杭州。")
	memories := f.memories()
	f.record("past_current_future_memories", memories)
	current, past, plan := false, false, false
	for _, m := range memories {
		current = current || m.Status == "active" && m.Kind == "fact" && strings.Contains(m.Content, "杭州")
		past = past || m.Status == "superseded" && strings.Contains(m.Content, "南京") && m.ValidTo != nil
		plan = plan || m.Kind == "event" && strings.Contains(m.Content, "苏州") && m.OccurredAt != nil
	}
	if !current || !past || !plan {
		t.Fatal("temporal facts or plan metadata missing", memories)
	}
	for _, sample := range []struct{ query, want, absent string }{
		{"我现在住哪里？只回答当前资料，不要把以前的地址当作当前地址。", "杭州", "南京"},
		{"我在2020年住哪个城市？", "南京", ""},
		{"下个月的搬家计划是去哪个城市？", "苏州", ""},
	} {
		id := f.conversation()
		reply := f.send(id, "闭环提问："+sample.query)
		f.record("temporal_query", reply)
		if !strings.Contains(reply[1].Content, sample.want) || sample.absent != "" && strings.Contains(reply[1].Content, sample.absent) {
			t.Fatal("incorrect temporal answer", sample.query, reply)
		}
	}
}
