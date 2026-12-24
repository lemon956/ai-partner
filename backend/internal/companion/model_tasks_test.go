package companion

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func standardTaskFixture(address string) Profile {
	p := operationFixture("volc.asr.standard", "stt", "async_poll", address)
	op := p.Operations["selected"]
	op.Parameters = OperationParameters{ResourceID: "volc.seedasr.auc", Transcription: &TranscriptionOptions{}}
	op.Media = MediaOptions{InputSource: "accessible_url", PublicBaseURL: "https://media.example"}
	op.Execution.PollIntervalMS = 1
	p.Operations["selected"] = op
	e := p.connections[p.EndpointID]
	e.Auth = &EndpointAuth{Type: "header_api_key", Header: "X-Api-Key", SecretRef: "PARTNER_MODEL_TEST"}
	p.connections[p.EndpointID] = e
	p, _ = p.forOperation("stt")
	return p
}
func forceTaskPoll(t *testing.T, s *Store, id string) {
	t.Helper()
	if _, err := s.db.Exec("UPDATE model_tasks SET next_poll_at='-infinity',lease_until='-infinity' WHERE id=$1", id); err != nil {
		t.Fatal(err)
	}
}
func TestPersistentModelTaskResumeDedupMediaAndCancellation(t *testing.T) {
	s := testStore(t)
	var submits, queries atomic.Int32
	var submittedURL, remoteID string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != "mock-speech-key" || r.Header.Get("X-Api-Resource-Id") != "volc.seedasr.auc" || r.Header.Get("X-Api-Sequence") != "-1" {
			t.Error("native task headers missing")
		}
		w.Header().Set("X-Api-Status-Code", "20000000")
		if strings.HasSuffix(r.URL.Path, "/submit") {
			submits.Add(1)
			remoteID = r.Header.Get("X-Api-Request-Id")
			var body struct {
				Audio struct {
					URL    string
					Format string
				}
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			submittedURL = body.Audio.URL
			if body.Audio.Format != "wav" {
				t.Error("required audio.format missing", body.Audio.Format)
			}
			fmt.Fprint(w, `{}`)
			return
		}
		if r.Header.Get("X-Api-Request-Id") != remoteID {
			t.Error("request id was not preserved")
		}
		if queries.Add(1) == 1 {
			w.Header().Set("X-Api-Status-Code", "20000002")
			fmt.Fprint(w, `{}`)
			return
		}
		fmt.Fprint(w, `{"result":{"text":"识别完成"}}`)
	}))
	defer upstream.Close()
	p := NewCompatibleProvider()
	p.TaskStore = s
	p.ResolveSecret = func(string) string { return "mock-speech-key" }
	p.RecordUsage = s.recordUsage(nil)
	profile := standardTaskFixture(upstream.URL)
	profile.purpose = "diagnostic"
	first, err := p.createModelTask(context.Background(), profile, "", silentWAV(), "sample.wav")
	if err != nil || first.State != "submitted" {
		t.Fatal(first, err)
	}
	if !strings.HasPrefix(submittedURL, "https://media.example/api/model-media/") {
		t.Fatal("staged URL missing")
	}
	duplicate, err := p.createModelTask(context.Background(), profile, "", silentWAV(), "sample.wav")
	if err != nil || duplicate.ID != first.ID || submits.Load() != 1 {
		t.Fatal("duplicate submission", err)
	}
	var snapshot []byte
	if err = s.db.QueryRow("SELECT snapshot FROM model_tasks WHERE id=$1", first.ID).Scan(&snapshot); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(snapshot, []byte("mock-speech-key")) {
		t.Fatal("secret value persisted in snapshot")
	}
	// A fresh provider has no in-memory task state; only the saved snapshot and current secret resolver.
	recovered := NewCompatibleProvider()
	recovered.TaskStore = s
	recovered.ResolveSecret = p.ResolveSecret
	forceTaskPoll(t, s, first.ID)
	progress, err := recovered.advanceModelTask(context.Background(), first.ID)
	if err != nil || progress.State != "submitted" {
		t.Fatal(progress, err)
	}
	forceTaskPoll(t, s, first.ID)
	finished, err := recovered.advanceModelTask(context.Background(), first.ID)
	if err != nil || finished.State != "succeeded" || finished.Text != "识别完成" || submits.Load() != 1 {
		t.Fatal("recovery failed", finished, err)
	}
	var count int
	_ = s.db.QueryRow("SELECT count(*) FROM model_usage WHERE id=$1", first.ID).Scan(&count)
	if count != 1 {
		t.Fatal("submit/query usage was double counted", count)
	}
	var duration float64
	var status string
	if err = s.db.QueryRow("SELECT (units->>'audio_seconds')::float,status FROM model_usage WHERE id=$1", first.ID).Scan(&duration, &status); err != nil || duration != 1 || status != "completed" {
		t.Fatal("missing staged audio duration", duration, status, err)
	}
	_ = s.db.QueryRow("SELECT count(*) FROM model_checks WHERE success AND capability='stt'").Scan(&count)
	if count != 1 {
		t.Fatal("async diagnostic result not recorded")
	}
	// Bearer URL grants only one short-lived audio file; it does not grant task/admin access.
	app := NewServer(s, p, Config{AccessToken: "owner"})
	server := httptest.NewServer(app)
	defer server.Close()
	mediaPath := strings.TrimPrefix(submittedURL, "https://media.example")
	response, err := http.Get(server.URL + mediaPath)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(response.Body)
	response.Body.Close()
	if response.StatusCode != 200 || !bytes.Equal(body, silentWAV()) {
		t.Fatal("public media retrieval failed")
	}
	testClient{t: t, url: server.URL}.request("GET", "/api/admin/model-tasks/"+first.ID, nil, 401)
	testClient{t: t, url: server.URL}.request("GET", "/api/voice/tasks/"+first.ID, nil, 401)
	owner := testClient{t: t, url: server.URL, token: "owner"}.withAdmin(s)
	pending, err := p.createModelTask(context.Background(), profile, "https://audio.example/another.wav", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	owner.request("POST", "/api/admin/model-tasks/"+pending.ID+"/cancel", map[string]string{}, 200)
	canceled, err := p.advanceModelTask(context.Background(), pending.ID)
	if err != nil || canceled.State != "canceled" {
		t.Fatal("cancel lost", canceled, err)
	}
	// Repeating a canceled job is an explicit new attempt, not a permanently poisoned cache entry.
	retry, err := p.createModelTask(context.Background(), profile, "https://audio.example/another.wav", nil, "")
	if err != nil || retry.ID == pending.ID {
		t.Fatal("retry did not create a new attempt", err)
	}
	_, _ = s.db.Exec("UPDATE model_tasks SET expires_at=now()-interval '1 second' WHERE id=$1", retry.ID)
	forceTaskPoll(t, s, retry.ID)
	timed, err := p.advanceModelTask(context.Background(), retry.ID)
	if err != nil || timed.State != "timed_out" {
		t.Fatal("expiry not enforced", timed, err)
	}
	_, _ = s.db.Exec("UPDATE model_media SET expires_at=now()-interval '1 second'")
	owner.request("GET", mediaPath, nil, 404)
	if err = p.modelTaskStep(context.Background()); err != nil {
		t.Fatal(err)
	}
	_ = s.db.QueryRow("SELECT count(*) FROM model_media").Scan(&count)
	if count != 0 {
		t.Fatal("expired audio retained")
	}
}
func TestModelTaskHTTPInputAndProtocolErrors(t *testing.T) {
	s := testStore(t)
	var calls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("X-Api-Status-Code", "20000000")
		fmt.Fprint(w, `{}`)
	}))
	defer upstream.Close()
	profile := standardTaskFixture(upstream.URL)
	settings := DefaultSettings()
	settings.Profiles = append(settings.Profiles, profile)
	settings.Endpoints = []ModelEndpoint{profile.connections[profile.EndpointID]}
	settings.STTProfileID = profile.ID
	if err := s.SaveSettings(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
	app := NewServer(s, NewCompatibleProvider(), Config{AccessToken: "task-owner"})
	app.mediaProvider().ResolveSecret = func(string) string { return "fake" }
	server := httptest.NewServer(app)
	defer server.Close()
	owner := testClient{t: t, url: server.URL, token: "task-owner"}.withAdmin(s)
	for _, url := range []string{"file:///tmp/a.wav", "ftp://media.example/a.wav", "https://user:pass@media.example/a.wav"} {
		owner.request("POST", "/api/admin/model-tasks", map[string]any{"model_id": profile.ID, "operation": "selected", "audio_url": url}, 422)
	}
	owner.request("POST", "/api/admin/model-tasks", map[string]any{"model_id": profile.ID, "operation": "missing", "audio_url": "https://media.example/a.wav"}, 422)
	if calls.Load() != 0 {
		t.Fatal("invalid input reached provider")
	}
	audio := diagnosticAudio{Name: "test.wav", ContentType: "audio/wav", Data: base64.StdEncoding.EncodeToString(silentWAV())}
	owner.request("POST", "/api/admin/model-tasks", map[string]any{"model_id": profile.ID, "operation": "selected", "audio_url": "https://media.example/a.wav", "audio": audio}, 422)
	task := decoded[ModelTask](t, owner.request("POST", "/api/admin/model-tasks", map[string]any{"model_id": profile.ID, "operation": "selected", "audio": audio}, 202))
	if task.State != "submitted" || calls.Load() != 1 {
		t.Fatal(task)
	}
	owner.request("GET", "/api/admin/model-tasks/not-a-task", nil, 404)
}
func TestModelTaskTransientFailureRecoversWithoutResubmit(t *testing.T) {
	s := testStore(t)
	var submits, queries atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "submit") {
			submits.Add(1)
			w.WriteHeader(503)
			return
		}
		if queries.Add(1) == 1 {
			w.WriteHeader(429)
			return
		}
		w.Header().Set("X-Api-Status-Code", "20000000")
		fmt.Fprint(w, `{"result":{"text":"恢复后完成"}}`)
	}))
	defer upstream.Close()
	p := NewCompatibleProvider()
	p.TaskStore = s
	profile := standardTaskFixture(upstream.URL)
	task, err := p.createModelTask(context.Background(), profile, "https://audio.example/test.wav", nil, "")
	if err != nil || task.State != "submitting" {
		t.Fatal("uncertain submit incorrectly finalized", task, err)
	}
	forceTaskPoll(t, s, task.ID)
	task, err = p.advanceModelTask(context.Background(), task.ID)
	if err != nil || task.State != "submitting" {
		t.Fatal("temporary query failure finalized", task, err)
	}
	forceTaskPoll(t, s, task.ID)
	task, err = p.advanceModelTask(context.Background(), task.ID)
	if err != nil || task.State != "succeeded" || task.Error != "" || submits.Load() != 1 {
		t.Fatal("task did not recover without duplicate submit", task, err)
	}
}
func TestModelTaskCancellationDuringQueryCannotRevive(t *testing.T) {
	s := testStore(t)
	started, release := make(chan struct{}), make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Api-Status-Code", "20000000")
		if strings.HasSuffix(r.URL.Path, "submit") {
			return
		}
		close(started)
		select {
		case <-release:
		case <-r.Context().Done():
			return
		}
		fmt.Fprint(w, `{"result":{"text":"不应覆盖取消状态"}}`)
	}))
	defer upstream.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	p := NewCompatibleProvider()
	p.TaskStore = s
	profile := standardTaskFixture(upstream.URL)
	task, err := p.createModelTask(ctx, profile, "https://audio.example/cancel.wav", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	forceTaskPoll(t, s, task.ID)
	done := make(chan ModelTask, 1)
	failed := make(chan error, 1)
	go func() { v, err := p.advanceModelTask(ctx, task.ID); done <- v; failed <- err }()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("query never started")
	}
	app := NewServer(s, p, Config{AccessToken: "cancel-owner"})
	server := httptest.NewServer(app)
	defer server.Close()
	testClient{t: t, url: server.URL, token: "cancel-owner"}.withAdmin(s).request("POST", "/api/admin/model-tasks/"+task.ID+"/cancel", map[string]string{}, 200)
	close(release)
	final := <-done
	if err = <-failed; err != nil || final.State != "canceled" || final.Text != "" {
		t.Fatal("late result revived canceled task", final, err)
	}
}
func TestStandardASRTaskSendsExplicitContainerAndLanguage(t *testing.T) {
	for _, format := range []string{"wav", "mp3", "ogg"} {
		t.Run(format, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					Audio struct{ URL, Format, Language string }
				}
				if json.NewDecoder(r.Body).Decode(&body) != nil || body.Audio.Format != format || body.Audio.Language != "zh-CN" || body.Audio.URL != "https://audio.example/recording" {
					t.Error("required audio fields lost", body)
				}
				w.Header().Set("X-Api-Status-Code", "20000000")
			}))
			defer upstream.Close()
			profile := standardTaskFixture(upstream.URL)
			profile.Language = "zh-CN"
			ctx := context.WithValue(context.Background(), audioFormatContextKey{}, format)
			if _, err := (standardASRTaskProtocol{}).Submit(ctx, NewCompatibleProvider(), profile, modelTaskRequestID(), "https://audio.example/recording"); err != nil {
				t.Fatal(err)
			}
		})
	}
}
