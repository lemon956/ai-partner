package companion

import (
	"context"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"
)

func readCheckReport(t *testing.T, c testClient) adminCheckReport {
	t.Helper()
	return decoded[adminCheckReport](t, c.request("GET", "/api/admin/purpose-checks", nil, 200))
}
func startOverview(t *testing.T, c testClient) checkBatch {
	t.Helper()
	keys := map[string]string{}
	for role, v := range readCheckReport(t, c).Statuses {
		keys[role] = v.VerificationKey
	}
	return decoded[checkBatch](t, c.request("POST", "/api/admin/purpose-checks", map[string]any{"keys": keys}, 200))
}

// 重新打开数据库后验证上次检查结果仍可读取，防止重启时把已完成的验证清空。
func TestCheckHistoryAfterReopeningDatabase(t *testing.T) {
	ctx := context.Background()
	app, c, _ := purposeFixtureApp(t, providerFunc(purposeFixtureText))
	check := startOverview(t, c)
	if check.Items["stt"].State != "needs_sample" || check.Items["chat"].State != "pending" {
		t.Fatal(check)
	}
	c.request("POST", "/api/admin/models/binding-model/test?capability=chat&operation=chat&invocation=server_stream", map[string]any{}, 200)
	for _, role := range []string{"chat", "memory", "image"} {
		c.request("POST", "/api/admin/purposes/"+role+"/verify", map[string]any{"batch_id": check.ID, "verification_key": check.Items[role].Key}, 200)
	}
	var schema string
	if e := app.Store.db.QueryRow("SELECT current_schema()").Scan(&schema); e != nil {
		t.Fatal(e)
	}
	u, e := url.Parse(os.Getenv("PARTNER_TEST_DATABASE_URL"))
	if e != nil {
		t.Fatal(e)
	}
	q := u.Query()
	q.Set("search_path", schema+",public")
	u.RawQuery = q.Encode()
	if e = app.Shutdown(ctx); e != nil {
		t.Fatal(e)
	}
	app.Store.Close()
	db, e := OpenStore(ctx, u.String())
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	srv := NewServer(db, providerFunc(func(context.Context, Profile, []ModelMessage, func(string) error) error {
		t.Error("reading saved results must not call a model")
		return nil
	}), app.Config)
	h := httptest.NewServer(srv)
	defer h.Close()
	defer srv.Shutdown(ctx)
	c.url = h.URL
	r := readCheckReport(t, c)
	if r.Batch == nil || r.Batch.ID != check.ID || r.Batch.Items["chat"].State != "passed" || r.Batch.Items["stt"].State != "needs_sample" || r.Batch.Items["tools"].State != "pending" {
		t.Fatalf("lost interrupted batch %+v", r.Batch)
	}
	for _, role := range []string{"chat", "memory", "image"} {
		v := r.History[role]
		if !v.OK || v.Stale || len(v.Steps) < 3 || len(v.Images) != 0 || v.Text != "" || v.Audio != nil || r.Statuses[role].State != "available" {
			t.Fatalf("lost or unsafe %s status: %+v", role, v)
		}
	}
	saved := decoded[[]diagnosticCheck](t, c.request("GET", "/api/admin/models/binding-model/checks", nil, 200))
	if len(saved) != 1 || !saved[0].OK || saved[0].Invocation != "server_stream" {
		t.Fatal(saved)
	}
	c.request("POST", "/api/admin/purposes/chat/verify", map[string]any{"batch_id": check.ID}, 409)
	next := startOverview(t, c)
	if next.ID == check.ID {
		t.Fatal("missing new batch")
	}
	c.request("POST", "/api/admin/purposes/tools/verify", map[string]any{"batch_id": check.ID}, 409)
	if _, e = db.db.Exec("UPDATE purpose_checks SET checked_at=$1", time.Now().Add(-30*time.Hour)); e != nil {
		t.Fatal(e)
	}
	old := readCheckReport(t, c)
	if old.Statuses["chat"].State != "unverified" || !old.History["chat"].OK || old.History["chat"].Stale {
		t.Fatal("expiry erased history or bypassed runtime freshness policy")
	}
	cat := decoded[ModelCatalog](t, c.request("GET", "/api/admin/catalog", nil, 200))
	changed := cat.Bindings["chat"]
	changed.Invocation = "request_response"
	cat.Bindings["chat"] = changed
	c.request("PUT", "/api/admin/catalog", cat, 200)
	old = readCheckReport(t, c)
	if !old.History["chat"].Stale || len(old.History["chat"].Steps) > 0 || old.History["memory"].Stale {
		t.Fatal("wrong binding history")
	}
	c.token = ""
	for _, path := range []string{"/api/admin/purpose-checks", "/api/admin/models/binding-model/checks", "/api/admin/browser/check"} {
		c.request("GET", path, nil, 401)
	}
}

func TestCheckHistoryFailedProbe(t *testing.T) {
	app, c, _ := purposeFixtureApp(t, providerFunc(func(_ context.Context, _ Profile, _ []ModelMessage, emit func(string) error) error {
		return emit("不知道")
	}))
	batch := startOverview(t, c)
	c.request("POST", "/api/admin/purposes/chat/verify", map[string]any{"batch_id": batch.ID}, 200)
	r := readCheckReport(t, c)
	if r.Batch.Items["chat"].State != "failed" || r.History["chat"].OK || r.Statuses["chat"].State != "failed" {
		t.Fatal(r.History["chat"])
	}
	v, e := app.currentSettings(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	v.Tools.Search.Browser = "remote"
	v.Tools.Search.CDPURL = "http://127.0.0.1:1"
	if e = app.Store.SaveSettings(context.Background(), v); e != nil {
		t.Fatal(e)
	}
	c.request("POST", "/api/admin/browser/check", map[string]any{}, 422)
	type probe struct {
		OK bool   `json:"ok"`
		At string `json:"checked_at"`
	}
	result := decoded[probe](t, c.request("GET", "/api/admin/browser/check", nil, 200))
	if result.OK || result.At == "" {
		t.Fatal("missing browser check history")
	}
	v.Tools.Search.CDPURL = "http://127.0.0.1:2"
	if e = app.Store.SaveSettings(context.Background(), v); e != nil {
		t.Fatal(e)
	}
	if decoded[*probe](t, c.request("GET", "/api/admin/browser/check", nil, 200)) != nil {
		t.Fatal("wrong browser endpoint")
	}
}

func TestRouteObservationsSurviveRestartWithoutActiveCalls(t *testing.T) {
	store := testStore(t)
	p := NewCompatibleProvider()
	_ = NewServer(store, p, Config{})
	deadline := time.Now().Add(4 * time.Minute).UTC().Truncate(time.Microsecond)
	p.routes.mu.Lock()
	member := p.routes.state("router/v1/member")
	member.cooldown, member.latency, member.samples, member.successes, member.failures, member.busy = deadline, 75*time.Millisecond, 7, 5, 2, 1
	p.routes.mu.Unlock()
	op := RouteOperation{RPM: 1, Concurrency: 1}
	seq, leave, e := p.routes.enter(context.Background(), "router/v1", op)
	if e != nil || seq != 1 {
		t.Fatal(e)
	}
	defer leave()
	p.routes.checkpoint(store, []string{"router/v1", "router/v1/member"})
	restored := NewCompatibleProvider()
	_ = NewServer(store, restored, Config{})
	s := restored.routes.states["router/v1/member"]
	if s == nil || s.busy != 0 || s.samples != 7 || s.successes != 5 || s.failures != 2 || s.latency != 75*time.Millisecond || !s.cooldown.Equal(deadline) {
		t.Fatalf("wrong restored route state: %+v", s)
	}
	if _, _, err := restored.routes.enter(context.Background(), "router/v1", op); err == nil {
		t.Fatal("restart reset RPM window")
	}
	op.RPM = 0
	seq, done, e := restored.routes.enter(context.Background(), "router/v1", op)
	if e != nil || seq != 2 {
		t.Fatal("lost cursor or restored a busy slot", seq, e)
	}
	done()
}
