package companion

import (
	"math"
	"os"
	"strings"
	"testing"
)

// 使用本地 HTTP 模拟器返回一次 HTTP 200 但业务校验不通过的提取结果。
// 该场景应有可用诊断，后续题库仍能跑完；每道完成的题只生成一份回答。
func TestExamIsolatedFailureAndOptionalJudge(t *testing.T) {
	if os.Getenv("PARTNER_TEST_EXAM") != "1" {
		t.Skip("local exam fixture")
	}
	s := testStore(t)
	c := labClient(t, s)
	requests := examFixtureWithFailure(t, s, true)
	in := examInput{Mode: "full", Suite: "all", Sample: 30, Confirm: true, Limit: 1500}
	estimate := func() examEstimate { return decoded[examEstimate](t, c.request("POST", examPath+"/estimate", in, 200)) }
	base := estimate()
	// 旧版页面即便传入已废弃的字段，也不得改变报价或触发额外的回答。
	legacy := decoded[examEstimate](t, c.request("POST", examPath+"/estimate", map[string]any{"mode": "full", "suite": "all", "sample": 30, "skip_control": true}, 200))
	if legacy.Quote != base.Quote || base.ByRole["chat"] != base.Count || legacy.Requests != base.Requests {
		t.Fatal(base, legacy)
	}
	in.Quote = base.Quote
	in.Judge = true
	c.request("POST", examPath, in, 422)
	q := estimate()
	if requests.Load() != 0 || q.Judges == 0 || q.HistoryTurns <= q.Count || q.Requests != base.Requests+q.Judges || q.ByRole["chat"] != 30 {
		t.Fatal(q)
	}
	t.Logf("30 probes replay %d turns in %d histories", q.HistoryTurns, q.Judges)
	in.Quote = q.Quote
	job := decoded[examTask](t, c.request("POST", examPath, in, 202))
	task := waitExam(t, c, job.ID)
	if task.Status != "done" || task.Model == "" || task.Stage == "" || task.Requests != int(requests.Load()) {
		t.Fatal(task)
	}
	f := decoded[examFile](t, c.request("GET", examPath+"/"+job.ID, nil, 200))
	if len(f.Sections) != len(examSections) || f.Summary.Complete || f.Summary.Totals.Errors != 1 || f.Summary.Totals.Completed < 20 {
		t.Fatal(f.Summary)
	}
	first := f.Sections[0].Cases[0]
	if !strings.Contains(first.Error, "提取校验") || !strings.Contains(first.Error, "记忆操作无效") || !strings.Contains(first.Error, "fixture") || strings.Contains(first.Error, "unsafe-body") {
		t.Fatal(first.Error)
	}
	st := f.Stats
	if st.Stages["judge"] != q.Judges-1 || st.Stages["control"] != 0 || st.Stages["chat"] != f.Summary.Totals.Completed || len(st.StageMS) == 0 || len(st.Roles["memory"].Models) == 0 || st.Roles["memory"].Failed != 0 {
		t.Fatal(st)
	}
	for _, sec := range f.Sections {
		for _, scene := range sec.Cases {
			for _, r := range scene.Results {
				if r.Reply == "" || r.Judgment == nil || r.Judgment.Answer != "fail" || r.Judgment.ID != r.ID {
					t.Fatal(r.ID, scene.JudgeError)
				}
			}
		}
	}
}

func TestExamJudgmentsStayIndependent(t *testing.T) {
	out := benchCaseReport{Results: []benchResult{{ID: "a", Status: "fail"}, {ID: "b", Status: "pass"}}}
	a := examJudgment{ID: "a", Write: "pass", Recall: "pass", Answer: "pass", Reason: "等价表述"}
	b := a
	b.ID = "b"
	b.Recall = "fail"
	if out.applyJudgments([]examJudgment{a, a}) == nil || out.applyJudgments([]examJudgment{a}) == nil || out.Results[0].Judgment != nil {
		t.Fatal("partial judge output")
	}
	if err := out.applyJudgments([]examJudgment{b, a}); err != nil || out.Results[0].Status != "fail" || out.Results[0].Judgment.Recall != "pass" {
		t.Fatal(out, err)
	}
}

func TestExamMergedFactAndAgreement(t *testing.T) {
	b, _ := loadBenchmarkCatalog()
	plans, _ := examPlans(b)
	var c benchmarkCase
	for _, p := range plans {
		for _, scene := range p.Cases {
			if scene.ID == "L03" {
				c = scene
			}
		}
	}
	if len(c.Steps) < 5 {
		t.Fatal("missing L03")
	}
	content := c.Steps[1].Value + "，由海棠领唱"
	top := []benchEvidence{{Content: content, Sources: []int{5}}, {Content: c.Steps[3].Value, Sources: []int{4}}}
	contextText := content + c.Steps[3].Value
	if r := c.score(2, top, contextText); r.Status != "pass" || len(r.Merged) != 1 || r.Merged[0] != 2 {
		t.Fatal(r)
	}
	top[0].Sources = []int{3}
	if c.score(2, top, contextText).Status != "fail" {
		t.Fatal("wrong event")
	}
	top[0].Sources = []int{5}
	c.Steps[1].Sensitive = true
	if c.score(2, top, contextText).Status != "fail" {
		t.Fatal("sensitive evidence")
	}
	c.Steps = []benchmarkStep{{State: "active", Marker: "签到", labStep: labStep{Kind: "agreement"}}}
	mem := Memory{ID: "1", Content: "东门签到", Kind: "agreement", CompanionID: "lab_a", Scope: "relationship", Status: "active"}
	pass := func() bool { return c.checkStates([]Memory{mem}, map[string][]int{"1": {1}}, nil)[0].Passed }
	if !pass() {
		t.Fatal("valid relationship")
	}
	mem.CompanionID = "lab_b"
	if pass() {
		t.Fatal("wrong companion")
	}
	mem.CompanionID = "lab_a"
	c.Steps[0].Scope = "personal"
	if pass() {
		t.Fatal("explicit scope ignored")
	}
}

func TestExamCurrencySeparation(t *testing.T) {
	var costs map[string]float64
	cost, unit := addExamCost(&costs, "CNY", .07)
	if cost != .07 || unit != "CNY" {
		t.Fatal(costs)
	}
	addExamCost(&costs, "CNY", -.03)
	cost, unit = addExamCost(&costs, "USD", .01)
	if cost != 0 || unit != "" || math.Abs(costs["CNY"]-.04) > 1e-9 || costs["USD"] != .01 {
		t.Fatal(costs)
	}
}
