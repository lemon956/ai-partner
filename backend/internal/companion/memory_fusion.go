package companion

import (
	"context"
	"encoding/json"
	"math"
	"sort"
	"strings"
	"time"
)

// Diagnostics are opt-in for isolated experiments. Do not persist query text,
// generated aliases, or even IDs of blocked candidates in traces.
type traceKey struct{}

// 记录候选从各路检索到最终提示词的变化，便于实验室区分检索遗漏、排序下降和预算裁剪。
type retrievalTrace struct {
	SemanticReason string         `json:"semantic_reason,omitempty"`
	Rewrite        string         `json:"rewrite,omitempty"`
	Strategy       string         `json:"strategy"`
	Lanes          map[string]int `json:"lanes"`
	Dropped        map[string]int `json:"dropped"`
	Embedding      string         `json:"embedding"`
	Rerank         string         `json:"rerank"`
	Merged         int            `json:"merged"`
	Delivered      int            `json:"delivered"`
	Duration       int64          `json:"duration_ms"`
	Candidates     []traceItem    `json:"candidates,omitempty"`
}
type traceItem struct {
	ID      string             `json:"id"`
	Sources []int              `json:"sources,omitempty"`
	Routes  string             `json:"routes"`
	Scores  map[string]float64 `json:"scores"`
	Rerank  *float64           `json:"rerank,omitempty"`
	Score   float64            `json:"score"`
	Reason  string             `json:"reason"`
}

func traceFor(ctx context.Context) *retrievalTrace {
	t, _ := ctx.Value(traceKey{}).(*retrievalTrace)
	return t
}
func (t *retrievalTrace) finish(items map[string]*recallCandidate, start time.Time) {
	t.Duration = time.Since(start).Milliseconds()
	t.Merged = len(items)
	for _, v := range items {
		if v.reason != "selected" {
			t.Dropped[v.reason]++
		}
		if restrictedMemory(v.Memory) {
			continue
		}
		t.Candidates = append(t.Candidates, traceItem{ID: v.Memory.ID, Routes: v.Method, Scores: v.scores, Rerank: v.Memory.rerankScore, Score: v.Memory.RecallScore, Reason: v.reason})
	}
	sort.Slice(t.Candidates, func(i, j int) bool {
		a, b := t.Candidates[i], t.Candidates[j]
		if a.Score == b.Score {
			return a.ID < b.ID
		}
		return a.Score > b.Score
	})
}

// 最终提示词可能比召回结果更短，需在裁剪之后才能确认哪些记忆真正送入了模型。
func (t *retrievalTrace) afterPrompt(hits []Memory) {
	for _, m := range hits {
		if m.Decision != "ask" {
			t.Delivered++
		}
	}
	for i, c := range t.Candidates {
		if c.Reason != "selected" {
			continue
		}
		reason := "trimmed"
		for _, m := range hits {
			if m.ID == c.ID {
				reason = "delivered"
				if m.Decision == "ask" {
					reason = "clarify"
				}
				break
			}
		}
		t.Candidates[i].Reason = reason
		if reason != "delivered" {
			t.Dropped[reason]++
		}
	}
}

type cueScanner struct {
	scanner
	aliases, scenes *[]byte
	anchor          *bool
}

func (s cueScanner) Scan(dest ...any) error {
	return s.scanner.Scan(append(dest, s.aliases, s.scenes, s.anchor)...)
}

type addCandidate func(Memory, float64, string)

func cueRelevance(query string, keys []string, evidence map[string]string) float64 {
	var matched []string
	for _, key := range keys {
		if text := evidence[key]; text != "" {
			matched = append(matched, text)
		}
	}
	if len(matched) == 0 {
		return 0
	}
	return lexicalRelevance(query, strings.Join(matched, " "))
}

// 权限、时效和类型决定能否参与召回。这里不按别名、场景、事件或交流偏好分配名额。
func (s *Store) hintCandidates(ctx context.Context, query, bot string, includeGlobal bool, at time.Time, add addCandidate) error {
	query = strings.ToLower(query)
	names, scenes, evidence := queryCues(query)
	const sqlText = `SELECT ` + memoryColumns + `,to_json(h.aliases),to_json(h.scenes),
  (h.anchor AND $5 AND m.kind IN ('preference','agreement') AND m.confidence>=0.85)
 FROM memory_hints h JOIN memories m ON m.id=h.memory_id LEFT JOIN messages s ON s.id=m.source_message_id
 WHERE (m.scope='personal' OR m.companion_id=$1) AND m.status='active'
 AND (m.valid_from IS NULL OR m.valid_from<=$2) AND (m.valid_to IS NULL OR m.valid_to>$2)
 AND m.use_policy='normal' AND NOT m.sensitive AND m.scope<>'private'
 AND (h.aliases && $3 OR (h.scenes && $4 AND m.kind IN ('preference','agreement','event')) OR ($5 AND h.anchor))`
	rows, err := s.db.QueryContext(ctx, sqlText, bot, at, names, scenes, includeGlobal)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var aliases, contexts []byte
		var anchor bool
		m, err := scanMemory(cueScanner{rows, &aliases, &contexts, &anchor})
		if err != nil {
			return err
		}
		var keys, domains []string
		if err = json.Unmarshal(aliases, &keys); err != nil {
			return err
		}
		if err = json.Unmarshal(contexts, &domains); err != nil {
			return err
		}
		if score := cueRelevance(query, keys, evidence); score > 0 {
			add(m, score, "alias")
		}
		if score := cueRelevance(query, domains, evidence); score > 0 {
			switch m.Kind {
			case "event":
				if m.EventStatus == "open" {
					add(m, score, "event")
				}
			case "preference", "agreement":
				add(m, score, "scene")
			}
		}
		if anchor {
			// 只有明确适用于每次交流的偏好才共享“交流”这个上下文词项。
			// 与正文使用同一匹配公式，不给它固定分数或保底位置。
			add(m, lexicalRelevance(query+" 交流", m.Content+" 交流"), "anchor")
		}
	}
	return rows.Err()
}

// 同一条记忆只参选一次。取最强的单次证据，重复命中、发现顺序、来源名称均不加分。
// 各路径的原始匹配信息只供诊断和判断能否主动提及。
func mergeCandidate(items map[string]*recallCandidate, m Memory, relevance float64, method string, trace *retrievalTrace) {
	if !finite(relevance) || relevance <= 0 {
		return
	}
	relevance = math.Min(1, relevance)
	v := items[m.ID]
	if v == nil {
		v = &recallCandidate{Memory: m, scores: map[string]float64{}, reason: "threshold"}
		items[m.ID] = v
	}
	if previous, seen := v.scores[method]; seen {
		if previous >= relevance {
			return
		}
	} else {
		if trace != nil {
			trace.Lanes[method]++
		}
		if v.Method != "" {
			v.Method += "+"
		}
		v.Method += method
	}
	v.scores[method] = relevance
	switch method {
	case "keyword":
		v.Memory.keywordMatch = &relevance
	case "vector":
		v.Memory.vectorSimilarity = m.vectorSimilarity
	}
	v.Relevance = max(v.Relevance, relevance)
}

// 本地排序与模型重排后的排序共用同一尺度。时间只降低本轮优先级，绝不修改事实置信度。
func sortByRecallScore(list []*recallCandidate) {
	for _, v := range list {
		m := &v.Memory
		m.Relevance = v.Relevance
		m.RecallScore = m.Relevance * m.Confidence * m.Decay
	}
	sort.Slice(list, func(i, j int) bool {
		a, b := &list[i].Memory, &list[j].Memory
		if a.RecallScore != b.RecallScore {
			return a.RecallScore > b.RecallScore
		}
		if a.Importance != b.Importance {
			return a.Importance > b.Importance
		}
		return a.ID < b.ID
	})
}

// 只限制单次外部重排的输入规模。所有来源共用同一个已去重、已排序的候选集。
func rerankPool(list []*recallCandidate) []*recallCandidate {
	const maxDocuments = 40
	return list[:min(len(list), maxDocuments)]
}

func (v *recallCandidate) supportOnly() bool {
	return v.scores["anchor"] > 0 || v.Memory.Kind == "event" && v.scores["event"] > 0 && v.scores["keyword"] == 0 && v.scores["alias"] == 0
}
