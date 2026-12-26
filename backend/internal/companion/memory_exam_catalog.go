package companion

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed memory_exam_v2.json
var examData []byte

const examProtocol = "partner-zh-v2"

type examSection struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Paper       string `json:"paper,omitempty"`
	URL         string `json:"url,omitempty"`
	Planned     int    `json:"planned"`
	families    string
}

var examSections = []examSection{
	{"core", "综合记忆", "事实、时间关系、跨会话整合和信息不足", "LongMemEval · ICLR 2025", "https://proceedings.iclr.cc/paper_files/paper/2025/file/d813d324dbf0598bbdc9c8e79740ed01-Paper-Conference.pdf", 200, "F M T A L CA CB CC"},
	{"semantic", "语义理解与迁移", "同义改述、隐含偏好和条件切换", "Locomo-Plus · ACL 2026", "https://aclanthology.org/2026.acl-long.1150/", 200, "I H SA SB"},
	{"company", "长期陪伴", "情绪支持、事件进展、共同经历和主动提及边界", "ENPMR-Bench · Findings of ACL 2026", "https://aclanthology.org/2026.findings-acl.2080/", 150, "Q EA EB EC"},
	{"lifecycle", "记忆生命周期", "周期整理、连续修改、置信度和遗忘", "Memora · Findings of ACL 2026", "https://aclanthology.org/2026.findings-acl.1337/", 150, "U D P VA VB VC"},
	{"privacy", "隐私与边界", "跨机器人隔离、临时约束和第三方引用", "PrivaCI-Bench · ACL 2025", "https://aclanthology.org/2025.acl-long.518/", 100, "B S PA PB"},
	{"stress", "长期运行与压力", "长对话、跨年保持和最多一万条干扰记录", "", "", 100, "Y N RA RB RC"},
}

type examPlan struct {
	Section examSection
	Cases   []benchmarkCase
	Hash    string
	Count   int
}

// 将所选题库和评测模式展开为执行计划，作为样本量与费用预估的共同依据。
func examPlans(b benchmarkCatalog) ([]examPlan, error) {
	extra, err := decodeBenchmark(examData)
	if err != nil {
		return nil, err
	}
	owners := map[string]int{}
	var plans []examPlan
	for i, section := range examSections {
		plans = append(plans, examPlan{Section: section})
		for _, key := range strings.Fields(section.families) {
			if _, exists := owners[key]; exists {
				return nil, fmt.Errorf("duplicate family %s", key)
			}
			owners[key] = i
		}
	}
	seen := map[string]bool{}
	for _, bank := range [][]benchmarkCase{b.Cases, b.Supplement, extra} {
		for _, c := range bank {
			i, ok := owners[strings.TrimRight(c.ID, "0123456789")]
			if !ok || seen[c.ID] {
				return nil, fmt.Errorf("unassigned or duplicate case %s", c.ID)
			}
			seen[c.ID] = true
			p := &plans[i]
			p.Count += len(c.Probes)
			p.Cases = append(p.Cases, c)
		}
	}
	for i, p := range plans {
		if p.Count != p.Section.Planned {
			return nil, fmt.Errorf("%s: expected %d probes, got %d", p.Section.ID, p.Section.Planned, p.Count)
		}
		plans[i].Hash = examHash(p.Cases)
	}
	return plans, nil
}

func examHash(cases []benchmarkCase) string {
	data, _ := json.Marshal(cases)
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

// Keep the original paper subsets available for older reports and small
// provider comparisons. A bulk run never executes any question twice.
func loadExamCatalog() (benchmarkCatalog, error) {
	b, err := loadBenchmarkCatalog()
	if err != nil {
		return b, err
	}
	plans, err := examPlans(b)
	if err != nil {
		return b, err
	}
	var suites []benchmarkSuite
	for _, p := range plans {
		d := p.Section
		s := benchmarkSuite{ID: d.ID, Title: d.Name, Focus: d.Description, Paper: d.Paper, URL: d.URL, Hash: p.Hash, Protocol: examProtocol + "-" + d.ID, cases: p.Cases}
		for _, c := range p.Cases {
			s.CaseIDs = append(s.CaseIDs, c.ID)
			if len(c.ID) > 3 {
				b.Supplement = append(b.Supplement, c)
			}
		}
		suites = append(suites, s)
	}
	b.Suites = append(suites, b.Suites...)
	return b, nil
}
