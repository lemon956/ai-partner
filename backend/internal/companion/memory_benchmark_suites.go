package companion

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

// Keep partner-zh-v1 byte-for-byte reproducible, including requests without
// a suite. The new Chinese scenarios are separate from that reference bank.
//
//go:embed memory_benchmark_extra_v1.json
var extraBenchmarkData []byte

type benchmarkSuite struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Focus    string   `json:"focus"`
	Paper    string   `json:"paper,omitempty"`
	Venue    string   `json:"venue,omitempty"`
	URL      string   `json:"url,omitempty"`
	Protocol string   `json:"protocol"`
	Hash     string   `json:"dataset_sha256"`
	CaseIDs  []string `json:"case_ids"`
	cases    []benchmarkCase
}

type benchmarkCatalog struct {
	Protocol   string           `json:"protocol"`
	Hash       string           `json:"dataset_sha256"`
	Cases      []benchmarkCase  `json:"cases"`
	Supplement []benchmarkCase  `json:"supplement"`
	Suites     []benchmarkSuite `json:"suites"`
}

// 读取题库清单并检查题集引用，题集标识同时用于筛选测试范围与归属统计。
func loadBenchmarkCatalog() (benchmarkCatalog, error) {
	b := benchmarkCatalog{Protocol: benchmarkProtocol, Hash: benchmarkHash()}
	var err error
	if b.Cases, err = loadBenchmark(); err != nil {
		return b, err
	}
	if b.Supplement, err = decodeBenchmark(extraBenchmarkData); err != nil {
		return b, err
	}
	all := append(append([]benchmarkCase{}, b.Cases...), b.Supplement...)
	seen := map[string]bool{}
	for _, c := range all {
		if seen[c.ID] {
			return b, fmt.Errorf("duplicate benchmark ID %q", c.ID)
		}
		seen[c.ID] = true
	}
	// Each family has three independent histories. Overlap between suites
	// is deliberate; never pool their scores as independent observations.
	for _, spec := range []struct {
		families string
		suite    benchmarkSuite
	}{
		{"FMUTA", benchmarkSuite{
			ID: "longmemeval", Title: "综合记忆", Focus: "从不同对话找回事实，区分新旧信息，判断时间和证据是否充分。",
			Paper: "LongMemEval", Venue: "ICLR 2025", URL: "https://proceedings.iclr.cc/paper_files/paper/2025/file/d813d324dbf0598bbdc9c8e79740ed01-Paper-Conference.pdf"}},
		{"MTL", benchmarkSuite{
			ID: "locomo", Title: "跨会话事件", Focus: "把多次对话中的人物、分工和日期串起来，排除相似事件的干扰。",
			Paper: "LoCoMo", Venue: "ACL 2024", URL: "https://aclanthology.org/2024.acl-long.747/"}},
		{"IH", benchmarkSuite{
			ID: "locomo-plus", Title: "隐含偏好", Focus: "对照直接提问和间接请求，检查换个场景后能否想起相关偏好。",
			Paper: "Locomo-Plus", Venue: "ACL 2026", URL: "https://aclanthology.org/2026.acl-long.1150/"}},
		{"UD", benchmarkSuite{
			ID: "memora", Title: "更新与遗忘", Focus: "检查旧信息是否仍被当成现状，以及删除一条记忆后能否保留相关事实。",
			Paper: "Memora", Venue: "Findings of ACL 2026", URL: "https://aclanthology.org/2026.findings-acl.1337/"}},
		{"", benchmarkSuite{ID: "regression", Title: "栖伴回归测试", Focus: "保留原版 13 类题目，覆盖机器人隔离、会话边界、长期保持和相似信息干扰。"}},
	} {
		s := spec.suite
		if spec.families == "" {
			s.cases = b.Cases
			s.Protocol, s.Hash = b.Protocol, b.Hash
		} else {
			for _, c := range all {
				if strings.Contains(spec.families, c.ID[:1]) {
					s.cases = append(s.cases, c)
				}
			}
			data, err := json.Marshal(s.cases)
			if err != nil {
				return b, err
			}
			s.Protocol = "partner-zh-" + s.ID + "-v1"
			s.Hash = fmt.Sprintf("%x", sha256.Sum256(data))
		}
		for _, c := range s.cases {
			s.CaseIDs = append(s.CaseIDs, c.ID)
		}
		b.Suites = append(b.Suites, s)
	}
	return b, nil
}

func (b benchmarkCatalog) suite(id string) (benchmarkSuite, error) {
	if id == "" {
		id = "regression"
	}
	for _, s := range b.Suites {
		if s.ID == id {
			return s, nil
		}
	}
	return benchmarkSuite{}, httpError{422, "未找到评测题库，请刷新页面后重试"}
}
