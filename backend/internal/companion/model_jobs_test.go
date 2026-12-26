package companion

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func jobFixture(address, cap, mode string, callback *ModelCallbackSpec) Profile {
	v := operationFixture("generic.http_job", cap, mode, address)
	a := protocolRegistry["generic.http_job"]
	a.Definition.Task = &TaskCompatibility{Callback: callback}
	v.adapters = map[string]ProtocolAdapter{"generic.http_job": a}
	v, _, _ = NewCompatibleProvider().operation(v, cap)
	return v
}
func callbackRequest(t *testing.T, url string, body []byte, event, key string) int {
	t.Helper()
	req, _ := http.NewRequest("POST", url, bytes.NewReader(body))
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Time", ts)
	req.Header.Set("X-Event", event)
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(event + "." + ts + "." + string(body)))
	req.Header.Set("X-Signature", hex.EncodeToString(mac.Sum(nil)))
	response, e := http.DefaultClient.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, response.Body)
	return response.StatusCode
}
func callbackSpec(base string) *ModelCallbackSpec {
	return &ModelCallbackSpec{PublicBaseURL: base, SecretRef: "PARTNER_MODEL_CALLBACK_TEST", SignatureHeader: "X-Signature", TimestampHeader: "X-Time", EventHeader: "X-Event", Canonical: "{{id}}.{{timestamp}}.{{body}}", Algorithm: "sha256", Encoding: "hex"}
}
func TestModelJobsSevenCapabilitiesPollAndRecover(t *testing.T) {
	for _, cap := range []string{"chat", "vision", "image", "stt", "tts", "embedding", "rerank"} {
		t.Run(cap, func(t *testing.T) {
			store := testStore(t)
			var submits, queries atomic.Int32
			output := ModelJobOutput{Text: "finished", Images: []ImageInput{{Name: "x.png", ContentType: "image/png", Data: testPixel}}, Audio: silentWAV(), ContentType: "audio/wav", Vectors: [][]float32{{1, 2}}, Scores: []float64{0.9}}
			remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.HasSuffix(r.URL.Path, "/query") {
					queries.Add(1)
					writeJSON(w, 200, JobUpdate{ID: "remote-1", State: "succeeded", Output: output})
					return
				}
				submits.Add(1)
				writeJSON(w, 202, JobUpdate{ID: "remote-1", State: "running"})
			}))
			defer remote.Close()
			p := NewCompatibleProvider()
			p.TaskStore = store
			p.RecordUsage = store.recordUsage(nil)
			v := jobFixture(remote.URL, cap, "async_poll", nil)
			input := ModelJobInput{Text: "test", Inputs: []string{"one"}, Documents: []string{"one"}}
			first, e := p.createModelJob(context.Background(), v, input)
			if e != nil || first.State != "submitted" {
				t.Fatal(first, e)
			}
			duplicate, e := p.createModelJob(context.Background(), v, input)
			if e != nil || duplicate.ID != first.ID || submits.Load() != 1 {
				t.Fatal("duplicate charge", duplicate, e)
			}
			recovered := NewCompatibleProvider()
			recovered.TaskStore = store
			forceTaskPoll(t, store, first.ID)
			done, e := recovered.advanceModelTask(context.Background(), first.ID)
			if e != nil || done.State != "succeeded" || queries.Load() != 1 || done.Output.Text != "finished" {
				t.Fatal(done, e)
			}
			var status string
			var units []byte
			if err := store.db.QueryRow("SELECT status,units FROM model_usage WHERE id=$1", first.ID).Scan(&status, &units); err != nil || status != "completed" {
				t.Fatal(status, err)
			}
			var metrics map[string]float64
			if err := json.Unmarshal(units, &metrics); err != nil || cap == "image" && metrics["image_1_width"] != 1 || cap == "tts" && (metrics["characters"] != 4 || metrics["audio_output_seconds"] != 1) {
				t.Fatal("missing final usage", cap, metrics)
			}
			var saved string
			if e = store.db.QueryRow("SELECT job_input::text FROM model_tasks WHERE id=$1", first.ID).Scan(&saved); e != nil || saved != "{}" {
				t.Fatal("terminal input not cleared", saved, e)
			}
		})
	}
}

// 模拟回调早于提交响应、重复送达和晚于终态等情况，保证一个任务只按有效结果完成。
func TestModelCallbackEarlyDeliveryReplayAndTerminalFence(t *testing.T) {
	store := testStore(t)
	p := NewCompatibleProvider()
	p.TaskStore = store
	p.ResolveSecret = func(string) string { return "callback-key" }
	app := httptest.NewServer(NewServer(store, p, Config{AccessToken: "owner-key"}))
	defer app.Close()
	var callbackURL string
	var calls atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var in struct {
			Callback string `json:"callback_url"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		callbackURL = in.Callback
		early := []byte(`{"task_id":"remote-early","state":"succeeded","output":{"text":"early-result"},"usage":{"input_tokens":50,"output_tokens":10,"input_tokens_details":{"cached_tokens":5}}}`)
		if code := callbackRequest(t, callbackURL, early, "event1", "callback-key"); code != 202 {
			t.Error("early callback rejected", code)
		}
		writeJSON(w, 202, JobUpdate{ID: "remote-early", State: "pending"})
	}))
	defer remote.Close()
	v := jobFixture(remote.URL, "chat", "async_callback", callbackSpec(app.URL))
	task, e := p.createModelJob(context.Background(), v, ModelJobInput{Text: "test"})
	if e != nil || task.State != "succeeded" || task.Text != "early-result" {
		t.Fatal(task, e)
	}
	body := []byte(`{"task_id":"remote-early","state":"succeeded","output":{"text":"early-result"},"usage":{"input_tokens":50,"output_tokens":10,"input_tokens_details":{"cached_tokens":5}}}`)
	if code := callbackRequest(t, callbackURL, body, "event1", "bad-key"); code != 401 {
		t.Fatal("invalid signature accepted", code)
	}
	if code := callbackRequest(t, callbackURL, body, "event1", "callback-key"); code != 202 {
		t.Fatal("retry not idempotent", code)
	}
	altered := []byte(`{"task_id":"remote-early","state":"failed"}`)
	if code := callbackRequest(t, callbackURL, altered, "event1", "callback-key"); code != 409 {
		t.Fatal("conflicting replay accepted", code)
	}
	if code := callbackRequest(t, callbackURL, altered, "event2", "callback-key"); code != 202 {
		t.Fatal(code)
	}
	done, _ := store.findModelTask(context.Background(), "id", task.ID)
	if done.State != "succeeded" || done.Text != "early-result" || calls.Load() != 1 {
		t.Fatal("terminal state changed", done)
	}
	var n int
	if err := store.db.QueryRow("SELECT count(*) FROM model_usage WHERE id=$1 AND total_tokens=60 AND cached_tokens=5 AND status='completed'", task.ID).Scan(&n); err != nil || n != 1 {
		t.Fatal("final usage missing or duplicated", n, err)
	}
	var snap []byte
	_ = store.db.QueryRow("SELECT snapshot FROM model_tasks WHERE id=$1", task.ID).Scan(&snap)
	if bytes.Contains(snap, []byte("callback-key")) {
		t.Fatal("callback secret persisted")
	}
}
func TestModelCallbackCancellationTimeoutAndNoPolling(t *testing.T) {
	for _, kind := range []string{"cancel", "timeout"} {
		t.Run(kind, func(t *testing.T) {
			store := testStore(t)
			p := NewCompatibleProvider()
			p.TaskStore = store
			p.ResolveSecret = func(string) string { return "callback-key" }
			server := NewServer(store, p, Config{})
			app := httptest.NewServer(server)
			defer app.Close()
			var calls atomic.Int32
			remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				writeJSON(w, 202, JobUpdate{ID: "r", State: "pending"})
			}))
			defer remote.Close()
			v := jobFixture(remote.URL, "chat", "async_callback", callbackSpec(app.URL))
			task, e := p.createModelJob(context.Background(), v, ModelJobInput{Text: "test"})
			if e != nil {
				t.Fatal(e)
			}
			forceTaskPoll(t, store, task.ID)
			_, e = p.advanceModelTask(context.Background(), task.ID)
			if e != nil || calls.Load() != 1 {
				t.Fatal("callback task polled", e, calls.Load())
			}
			if kind == "cancel" {
				req := httptest.NewRequest("POST", "/", nil)
				req.SetPathValue("id", task.ID)
				if e = server.cancelModelTask(httptest.NewRecorder(), req); e != nil {
					t.Fatal(e)
				}
			} else {
				_, _ = store.db.Exec("UPDATE model_tasks SET expires_at=now()-interval '1 second' WHERE id=$1", task.ID)
				_, e = p.advanceModelTask(context.Background(), task.ID)
				if e != nil {
					t.Fatal(e)
				}
			}
			body := []byte(`{"task_id":"r","state":"succeeded","output":{"text":"late"}}`)
			if code := callbackRequest(t, app.URL+"/api/model-callbacks/"+task.ID, body, "late", "callback-key"); code != 202 {
				t.Fatal(code)
			}
			done, _ := store.findModelTask(context.Background(), "id", task.ID)
			if (kind == "cancel" && done.State != "canceled") || (kind == "timeout" && done.State != "timed_out") {
				t.Fatal("late callback revived task", done)
			}
		})
	}
}

// 远端可能已接受任务但本机没有收到应答，此时不能通过盲目重提来判断状态。
func TestModelJobSubmissionUncertaintyNeverResubmits(t *testing.T) {
	store := testStore(t)
	var count atomic.Int32
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { count.Add(1); w.WriteHeader(500) }))
	defer remote.Close()
	p := NewCompatibleProvider()
	p.TaskStore = store
	task, e := p.createModelJob(context.Background(), jobFixture(remote.URL, "chat", "async_poll", nil), ModelJobInput{Text: "hello"})
	if e != nil || task.State != "failed" {
		t.Fatal(task, e)
	}
	for range 3 {
		forceTaskPoll(t, store, task.ID)
		if _, e = p.advanceModelTask(context.Background(), task.ID); e != nil {
			t.Fatal(e)
		}
	}
	if count.Load() != 1 {
		t.Fatal("duplicated submission")
	}
}
func TestModelCallbackTimestampAndSchemaValidation(t *testing.T) {
	spec := callbackSpec("https://callback.example")
	if e := validateModelCallback(spec); e != nil {
		t.Fatal(e)
	}
	h := http.Header{"X-Time": []string{strconv.FormatInt(time.Now().Add(-time.Hour).Unix(), 10)}, "X-Signature": []string{"bad"}}
	if e := verifyModelCallback(*spec, "key", h, []byte(`{}`), time.Now()); httpStatus(e) != 401 {
		t.Fatal("expired callback accepted")
	}
	for _, canonical := range []string{"{{body}}", "{{timestamp}}", "{{timestamp}}.{{body}}"} {
		bad := *spec
		bad.Canonical = canonical
		if validateModelCallback(&bad) == nil {
			t.Fatal("unsigned id/body/timestamp allowed")
		}
	}
}

func TestModelJobVisionInputPreservesImages(t *testing.T) {
	store := testStore(t)
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct{ Input ModelJobInput }
		if e := json.NewDecoder(r.Body).Decode(&request); e != nil {
			t.Error(e)
		}
		if len(request.Input.Messages) != 1 || len(request.Input.Messages[0].Images) != 1 || request.Input.Messages[0].Images[0].Data != testPixel {
			t.Error("vision task lost its image")
		}
		writeJSON(w, 200, JobUpdate{ID: "vision-task", State: "succeeded", Output: ModelJobOutput{Text: "image seen"}})
	}))
	defer remote.Close()
	p := NewCompatibleProvider()
	p.TaskStore = store
	v := jobFixture(remote.URL, "vision", "async_poll", nil)
	var text string
	e := p.StreamMultimodal(context.Background(), v, []ModelMessage{{Role: "user", Content: "look", Images: []ImageInput{{ContentType: "image/png", Data: testPixel}}}}, func(d ProviderDelta) error { text += d.Text; return nil })
	if e != nil || text != "image seen" {
		t.Fatal(text, e)
	}
}
