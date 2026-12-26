package companion

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const labPath = "/api/admin/memory-lab/run"

func labClient(t *testing.T, store *Store) testClient {
	srv := httptest.NewServer(NewServer(store, nil, Config{AccessToken: "lab-owner"}))
	t.Cleanup(srv.Close)
	return testClient{t: t, url: srv.URL, token: "lab-owner"}.withAdmin(store)
}

// 场景中写入、修改和清理的所有实验数据都应局限在独立空间内。
func TestMemoryLabIsolation(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	if _, err := s.AddMemory(ctx, "银杉读书会 正式暗号", "fact", "", "active"); err != nil {
		t.Fatal(err)
	}
	c, err := s.CreateConversation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	user, _, err := s.BeginMemoryTurn(ctx, c.ID, "正式消息", nil, DefaultSettings().Memory)
	if err != nil {
		t.Fatal(err)
	}
	db, err := s.newLabStore(ctx, realClock{})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// An unshadowed production table should be invisible, including after commits.
	var isolated bool
	if err := db.db.QueryRow("SELECT to_regclass('settings') IS NULL AND to_regclass('model_usage') IS NULL AND NOT EXISTS (SELECT FROM jobs)").Scan(&isolated); err != nil || !isolated {
		t.Fatal(err, isolated)
	}
	var distance float64
	if err := db.db.QueryRow(db.vectorSQL("SELECT '[1,0]'::vector <=> '[0,1]'::vector")).Scan(&distance); err != nil || distance != 1 {
		t.Fatal(err, distance)
	}
	client := labClient(t, s)
	unauthorized := client
	unauthorized.token = ""
	unauthorized.request("POST", labPath, nil, 401)
	body := labRequest{User: "测试", Mode: "mock", Policy: DefaultSettings().Memory, Steps: []labStep{
		{Text: "以后银杉读书会暗号用琥珀风铃", Action: "remember", Key: "user.code", Kind: "fact", Value: "银杉读书会 暗号是琥珀风铃"},
		{Day: 1, Fresh: true, Text: "银杉读书会 暗号", Expected: "琥珀风铃", Forbidden: "正式", Distractors: 500},
		{Day: 365, Fresh: true, Text: "银杉读书会 暗号", Expected: "琥珀风铃"},
		{Day: 365, Text: "银杉读书会暗号换成青果", Action: "update", Key: "user.code", Kind: "fact", Value: "银杉读书会 暗号是青果"},
		{Day: 366, Fresh: true, Text: "银杉读书会 暗号", Expected: "青果", Forbidden: "琥珀"},
		{Day: 366, Text: "删除读书会暗号", Action: "forget", Key: "user.code"},
		{Day: 367, Fresh: true, Text: "以前的银杉读书会 暗号", Forbidden: "暗号"},
	}}
	report := decoded[labReport](t, client.request("POST", labPath, body, 200))
	if len(report.Turns) != 7 || len(report.Usage) != 0 {
		t.Fatalf("%+v", report.Turns)
	}
	for _, i := range []int{1, 2, 4, 6} {
		if report.Turns[i].Status != "pass" {
			t.Fatalf("turn %d %+v", i, report.Turns)
		}
	}
	a, b := report.Turns[1], report.Turns[2]
	if a.Rank != 1 || a.History != 0 || a.Recalled[0].Keyword == nil || *a.Recalled[0].Keyword != 1 || a.Recalled[0].Decay <= b.Recalled[0].Decay || b.Recalled[0].Confidence != .9 || len(report.Turns[5].Changes) != 2 {
		t.Fatalf("%+v", report.Turns)
	}
	body.Steps = []labStep{{Text: "银杉读书会 暗号", Expected: "琥珀"}}
	second := decoded[labReport](t, client.request("POST", labPath, body, 200))
	if second.Turns[0].Status != "fail" || len(second.Turns[0].Recalled) != 0 {
		t.Fatal(second)
	}
	saved, err := s.Memories(ctx, "", "all")
	if err != nil || len(saved) != 1 || !strings.Contains(saved[0].Content, "正式") {
		t.Fatal(err, saved)
	}
	status, err := s.JobStatus(ctx, user.MemoryJobID)
	if err != nil || status["state"] != "pending" {
		t.Fatal(err, status)
	}
	var count int
	if err = s.db.QueryRow("SELECT count(*) FROM messages").Scan(&count); err != nil || count != 2 {
		t.Fatal(err, count)
	}
}

func TestMemoryLabPeriodic(t *testing.T) {
	client := labClient(t, testStore(t))
	for _, interval := range []int{3, 4, 5} {
		in := labRequest{Mode: "mock", User: "虚构", Policy: DefaultSettings().Memory}
		in.Policy.ExtractionInterval = interval
		in.Steps = []labStep{{Text: "周末才有空跑步", Action: "periodic", Key: "user.run", Kind: "preference", Value: "周末跑步"}, {Text: "这句话只在本次对话使用", Action: "skip"}}
		for len(in.Steps) < interval {
			in.Steps = append(in.Steps, labStep{Text: "好的"})
		}
		in.Steps = append(in.Steps, labStep{Text: "跑步", Fresh: true, Expected: "周末"})
		report := decoded[labReport](t, client.request("POST", labPath, in, 200))
		if len(report.Turns) != interval+1 || len(report.Turns[interval-2].Changes) != 0 || len(report.Turns[interval-1].Changes) != 1 || report.Turns[interval-1].Summary == "" || report.Turns[interval].Status != "pass" {
			t.Fatalf("%+v", report.Turns)
		}
	}
}

func TestMemoryLabProviderModes(t *testing.T) {
	s := testStore(t)
	client := labClient(t, s)
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []ModelMessage `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.Messages) == 0 {
			t.Error(err)
			w.WriteHeader(400)
			return
		}
		raw := string(mustJSON(body.Messages))
		if strings.Contains(raw, "正式人设") || strings.Contains(raw, "答案不可见") {
			t.Error("lab leaked profile or answer")
		}
		result := "模型回复"
		switch {
		case body.Messages[0].Content == memoryIntentPrompt:
			result = `{"action":"none","confidence":0.99}`
		case strings.Contains(body.Messages[0].Content, "虚构的用户"):
			result = "虚构用户提问"
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}],\"usage\":{\"prompt_tokens\":10,\"completion_tokens\":5}}\n\ndata: [DONE]\n\n", result)
	}))
	defer remote.Close()
	cfg := DefaultSettings()
	cfg.Persona = "正式人设"
	cfg.Profiles[0].BaseURL = remote.URL
	cfg.Profiles[0].Model = "lab"
	cfg.Profiles[0].APIKeyEnv = ""
	if err := s.SaveSettings(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	body := labRequest{Mode: "mixed", User: "模拟", Policy: cfg.Memory, Steps: []labStep{{Text: "你好", Forbidden: "答案不可见"}}}
	client.request("POST", labPath, body, 422)
	body.Confirm = true
	body.Model = "no-such-model"
	client.request("POST", labPath, body, 422)
	body.Model = ""
	for _, mode := range []string{"mixed", "full"} {
		body.Mode = mode
		report := decoded[labReport](t, client.request("POST", labPath, body, 200))
		n := 1
		if mode == "full" {
			n = 3
		}
		if len(report.Usage) != n || report.Usage[0].Total == nil || *report.Usage[0].Total != 15 || report.Turns[0].Status != "pass" {
			t.Fatalf("%+v", report)
		}
		if mode == "full" && (report.Turns[0].Reply != "模型回复" || report.Turns[0].Text != "虚构用户提问") {
			t.Fatal(report)
		}
	}
	var count int
	if err := s.db.QueryRow("SELECT count(*) FROM model_usage").Scan(&count); err != nil || count > 0 {
		t.Fatal(err, count)
	}
}

func TestMemoryLabLimits(t *testing.T) {
	in := labRequest{User: "演示", Mode: "full", Policy: DefaultSettings().Memory, Steps: []labStep{{Text: "test"}}}
	if in.validate() == nil {
		t.Error("paid mode requires confirmation")
	}
	in.Confirm = true
	in.Steps = append(in.Steps, labStep{Day: -1, Text: "test"})
	if in.validate() == nil {
		t.Error("allowing time travel")
	}
	in.Steps[1].Day = 1
	in.Steps[1].Distractors = 1
	if in.validate() == nil {
		t.Error("real distractors")
	}
	in.Mode = "mock"
	if err := in.validate(); err != nil {
		t.Fatal(err)
	}
	if !historicalQueryAt("2028 年的聚会", time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("virtual year not used")
	}
}
