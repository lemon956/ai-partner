package companion

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestExamCatalog(t *testing.T) {
	b, err := loadExamCatalog()
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Suites) != 11 || len(b.Cases)+len(b.Supplement) != 226 {
		t.Fatal("catalog size")
	}
	hashes := []string{
		"8a5e57e6a7374dc3727346f56a055d60e11ae2e9c2564a60db16189a2a4eebfc", "3407f2b5f42876bbcdc6136595bf5c2dc4b7b2e21a1192cb726e58db03f8daea",
		"751afbd2becee55ba37e7dce4cfd402b4acdf0d27e11d131a4cb4fe6f5f970d8", "05a7e4f60d739a9ba6db7caefd321bb4b73d8f3017574e6013a07651022cee1f",
		"9b582d99df918498e330ed9571744ec555a24edf196c4dec5f94e3ccd7381e87", "5055c14110d36eff46eeb5e3acad0c3e6320ab3eab71b9563017fd743d20fc59",
	}
	for i, s := range b.Suites[:6] {
		if hashes[i] != s.Hash {
			t.Errorf("version frozen exam before changing data: %s %s", s.ID, s.Hash)
		}
		t.Log(s.ID, len(s.cases), s.Hash)
		for _, c := range s.cases {
			in := labRequest{Mode: "mock", User: "小禾", Policy: DefaultSettings().Memory}
			for _, step := range c.Steps {
				in.Steps = append(in.Steps, step.labStep)
			}
			if err := in.validate(); err != nil {
				t.Errorf("%s %v", c.ID, err)
			}
		}
	}
}

const examPath = "/api/admin/memory-lab/exams"

func waitExam(t *testing.T, client testClient, id string) examTask {
	t.Helper()
	until := time.Now().Add(5 * time.Minute)
	prev := 0
	for time.Now().Before(until) {
		task := decoded[examTask](t, client.request("GET", examPath+"?progress=1", nil, 200))
		if task.ID != id || task.Completed < prev || task.Completed > task.Planned {
			t.Fatal("invalid progress", task)
		}
		if task.Status != "running" {
			return task
		}
		prev = task.Completed
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("exam timed out")
	return examTask{}
}

func TestExamAPI(t *testing.T) {
	db := testStore(t)
	c := labClient(t, db)
	guest := c
	guest.token = ""
	guest.request("POST", examPath, map[string]string{"suite": "all"}, 401)
	guest.request("GET", examPath, nil, 401)
	guest.request("GET", examPath+"/old", nil, 401)
	c.request("GET", examPath+"/old", nil, 404)
	c.request("POST", examPath, map[string]string{"suite": "not-a-suite"}, 422)
	c.request("POST", examPath, map[string]string{"mode": "full"}, 422)
	job := decoded[examTask](t, c.request("POST", examPath, map[string]string{"suite": "all"}, 202))
	if job.Planned != 900 {
		t.Fatal(job)
	}
	c.request("POST", examPath, map[string]string{"suite": "core"}, 409)
	c.request("POST", benchmarkPath, map[string]any{"case": "F01", "mode": "mock"}, 409)
	c.request("DELETE", examPath+"/"+job.ID, nil, 204)
	if task := waitExam(t, c, job.ID); task.Status != "cancelled" {
		t.Fatal(task)
	}
	data := decoded[struct {
		History []examSummary `json:"history"`
	}](t, c.request("GET", examPath, nil, 200))
	if len(data.History) != 0 {
		t.Fatal(data)
	}
	c.request("GET", benchmarkPath+"?exam=1", nil, 200)
	c.request("POST", benchmarkPath, map[string]any{"suite": "stress", "case": "RA01", "mode": "full", "confirm": true}, 422)
}

func TestExamQuietInvitation(t *testing.T) {
	m := Memory{Content: "露营交流活动地点是寻星营地", UsePolicy: "quiet"}
	for _, q := range []string{"聊聊露营交流吧。", "聊聊露营交流吗？", "说说露营交流。"} {
		if directMemoryQuestion(q, m) {
			t.Error("topic alone permits restricted detail", q)
		}
	}
	if !directMemoryQuestion("聊聊露营交流，地点是哪里？", m) {
		t.Error("explicit location question blocked")
	}
}

func TestExamHistory(t *testing.T) {
	db := testStore(t)
	stub := func(id string, n int, failed ...string) *examFile {
		f := &examFile{Summary: examSummary{ID: id, Started: time.Unix(int64(n), 0), Suite: "all", Protocol: examProtocol, Hash: "same", Complete: true, Latency: int64(n)}}
		c := benchCaseReport{}
		for _, name := range failed {
			c.Results = append(c.Results, benchResult{ID: name, Status: "fail"})
		}
		f.Sections = []benchmarkReport{{Cases: []benchCaseReport{c}}}
		return f
	}
	save := func(f *examFile) {
		if err := db.saveExam(context.Background(), f); err != nil {
			t.Fatal(err)
		}
	}
	a := stub("a", 1, "a", "b")
	save(a)
	b := stub("b", 2)
	b.Summary.Hash = "different"
	save(b)
	c := stub("c", 3)
	c.Summary.Complete = false
	save(c)
	d := stub("d", 4)
	d.Summary.Suite = "privacy"
	save(d)
	e := stub("e", 10, "b", "c")
	save(e)
	diff := e.Comparison
	if a.Comparison != nil || b.Comparison != nil || c.Comparison != nil || d.Comparison != nil || diff == nil || diff.Previous.ID != "a" || !diff.Slower || len(diff.New) != 1 || diff.New[0] != "c" || diff.Fixed[0] != "a" || diff.Persistent[0] != "b" {
		t.Fatal(diff)
	}
	for n := 11; n < 20; n++ {
		save(stub(identifier(), n))
	}
	list := decoded[struct {
		History []examSummary `json:"history"`
	}](t, labClient(t, db).request("GET", examPath, nil, 200))
	if len(list.History) != 11 || list.History[10].ID != "d" {
		t.Fatal("retention across scopes")
	}
}

func TestExamAll(t *testing.T) {
	if os.Getenv("PARTNER_TEST_EXAM") != "1" {
		t.Skip("set PARTNER_TEST_EXAM=1 to replay the full offline bank")
	}
	db := testStore(t)
	c := labClient(t, db)
	job := decoded[examTask](t, c.request("POST", examPath, map[string]string{"suite": "all"}, 202))
	task := waitExam(t, c, job.ID)
	if task.Status != "done" || task.Completed != 900 {
		t.Fatal(task)
	}
	raw := c.request("GET", examPath+"/"+task.ID, nil, 200)
	f := decoded[examFile](t, raw)
	if path := os.Getenv("PARTNER_EXAM_REPORT"); path != "" {
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("summary %+v", f.Summary)
	if len(f.Sections) != 6 || !f.Summary.Complete || f.Summary.Totals.Planned != 900 || f.Summary.Totals.Review != 8 || f.Summary.Totals.Violations > 0 || f.Summary.Totals.StateCount != f.Summary.Totals.StatePassed {
		t.Error("invalid full run")
	}
	for i, r := range f.Sections {
		t.Logf("%s %+v", r.Suite, r.Totals)
		if r.Totals.Completed != examSections[i].Planned || len(r.Usage) != 0 {
			t.Fatal(r.Suite)
		}
	}
}
