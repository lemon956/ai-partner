package companion

import (
	"context"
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
	Rewrite    string             `json:"rewrite,omitempty"`
	Strategy   string             `json:"strategy"`
	Lanes      map[string]int     `json:"lanes"`
	Weights    map[string]float64 `json:"weights,omitempty"`
	Dropped    map[string]int     `json:"dropped"`
	Embedding  string             `json:"embedding"`
	Rerank     string             `json:"rerank"`
	Merged     int                `json:"merged"`
	Delivered  int                `json:"delivered"`
	Duration   int64              `json:"duration_ms"`
	Candidates []traceItem        `json:"candidates,omitempty"`
}
type traceItem struct {
	ID      string             `json:"id"`
	Sources []int              `json:"sources,omitempty"`
	Routes  string             `json:"routes"`
	Scores  map[string]float64 `json:"scores"`
	RRF     float64            `json:"rrf"`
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
		t.Candidates = append(t.Candidates, traceItem{ID: v.Memory.ID, Routes: v.Method, Scores: v.scores, RRF: v.Fusion, Rerank: v.Memory.rerankScore, Score: v.Memory.RecallScore * v.factor(t.Strategy == "classic"), Reason: v.reason})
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
	alias, scene, anchor *bool
}

func (s cueScanner) Scan(dest ...any) error {
	return s.scanner.Scan(append(dest, s.alias, s.scene, s.anchor)...)
}

type addCandidate func(Memory, float64, int, string)

// Scoped SQL eligibility is applied before limits. Window ranks keep a flood
// of lexical aliases from starving the preference and event lanes.
// 从已保存的检索线索中补充候选，与正文匹配共用同一套候选归并逻辑。
func (s *Store) hintCandidates(ctx context.Context, query, bot, strategy string, at time.Time, add addCandidate) error {
	names, scenes := queryCues(query, strategy != "expanded")
	const sqlText = `WITH matches AS (
 SELECT m.id,h.aliases && $3 AS alias_hit,
  (h.scenes && $4 AND m.kind IN ('preference','agreement','event')) AS scene_hit,
  (h.anchor AND $5 AND m.kind IN ('preference','agreement') AND m.confidence>=0.85) AS anchor_hit,
  m.importance,m.last_confirmed_at
 FROM memory_hints h JOIN memories m ON m.id=h.memory_id
 WHERE (m.scope='personal' OR m.companion_id=$1) AND m.status='active'
 AND (m.valid_from IS NULL OR m.valid_from<=$2) AND (m.valid_to IS NULL OR m.valid_to>$2)
 AND m.use_policy='normal' AND NOT m.sensitive AND m.scope<>'private'
 AND (h.aliases && $3 OR h.scenes && $4 OR ($5 AND h.anchor))
 ), ranked AS (
 SELECT *,row_number() OVER(PARTITION BY alias_hit,scene_hit,anchor_hit ORDER BY importance DESC,last_confirmed_at DESC,id) AS pos
 FROM matches WHERE alias_hit OR scene_hit OR anchor_hit
 ) SELECT ` + memoryColumns + `,r.alias_hit,r.scene_hit,r.anchor_hit FROM ranked r JOIN memories m ON m.id=r.id
 LEFT JOIN messages s ON s.id=m.source_message_id WHERE pos<=24
 ORDER BY r.importance DESC,r.last_confirmed_at DESC,m.id`
	rows, err := s.db.QueryContext(ctx, sqlText, bot, at, names, scenes, strategy == "adaptive")
	if err != nil {
		return err
	}
	defer rows.Close()
	ranks := map[string]int{}
	for rows.Next() {
		var alias, scene, anchor bool
		m, err := scanMemory(cueScanner{rows, &alias, &scene, &anchor})
		if err != nil {
			return err
		}
		push := func(lane string, score float64, cap int) {
			ranks[lane]++
			if ranks[lane] <= cap {
				add(m, score, ranks[lane], lane)
			}
		}
		if alias {
			push("alias", .56, 24)
		}
		if scene && m.Kind == "event" && m.EventStatus == "open" {
			push("event", .32, 3)
		}
		if scene && (m.Kind == "preference" || m.Kind == "agreement") {
			push("scene", .54, 4)
		}
		if anchor {
			push("anchor", .64, 2)
		}
	}
	return rows.Err()
}

// Weights adapt to the current utterance, not to inferred personality or
// private behavior. Keep absolute relevance separate from rank agreement.
// 根据查询和当前策略分配不同检索来源的权重，便于对照实验单独观察每条路径的贡献。
func routeWeights(q, strategy string) map[string]float64 {
	w := map[string]float64{"support_vector": 1.15, "event_vector": 1, "constraint_vector": 1.1, "clause": 1, "rewrite": .85, "rewrite_vector": .95, "keyword": 1, "vector": 1.2, "context_vector": 1, "alias": 1, "scene": 1.3, "event": .8, "anchor": 1}
	if strategy != "adaptive" {
		return w
	}
	if hasAny(q, "什么", "哪个", "几号", "是谁", "还记得", "多少", "叫啥", "叫什么", "名字", "编号", "地址") {
		w["keyword"], w["alias"], w["scene"] = 1.55, 1.25, .65
	} else if len(cueTerms("", q, situationTerms)) > 0 {
		w["scene"], w["context_vector"], w["vector"] = 1.7, 1.35, 1.35
	}
	if hasAny(q, "进展", "结果", "后来", "上次", "计划", "进度") {
		w["event"] = 1.45
	}
	return w
}

func (v *recallCandidate) priority(classic bool) float64 {
	return v.Relevance * v.factor(classic)
}
func (v *recallCandidate) factor(classic bool) float64 {
	if classic {
		return 1
	}
	// Agreement among methods affects ordering, never eligibility at the final threshold.
	return .80 + .20*math.Min(1, v.Fusion*61/3)
}

// 重排前筛选候选，保留各路径的有效命中，控制传给后续步骤的规模。
func shortlist(list []*recallCandidate, classic bool) []*recallCandidate {
	sort.Slice(list, func(i, j int) bool {
		a, b := list[i], list[j]
		if a.priority(classic) != b.priority(classic) {
			return a.priority(classic) > b.priority(classic)
		}
		if a.Fusion != b.Fusion {
			return a.Fusion > b.Fusion
		}
		return a.Memory.ID < b.Memory.ID
	})
	if len(list) <= 40 {
		return list
	}
	keep := map[*recallCandidate]bool{}
	if !classic {
		for _, lane := range []string{"keyword", "support_vector", "constraint_vector", "event_vector", "clause", "rewrite", "rewrite_vector", "vector", "alias", "context_vector", "scene", "event", "anchor"} {
			n := 0
			for _, v := range list {
				if _, ok := v.scores[lane]; ok {
					keep[v] = true
					n++
					if n == 2 {
						break
					}
				}
			}
		}
	}
	for _, v := range list {
		if len(keep) >= 40 {
			break
		}
		keep[v] = true
	}
	out := list[:0]
	for _, v := range list {
		if keep[v] {
			out = append(out, v)
		} else {
			v.reason = "shortlist"
		}
	}
	return out
}

func (v *recallCandidate) supportOnly() bool {
	if _, ok := v.scores["anchor"]; ok {
		return true
	}
	return !strings.Contains(v.Method, "keyword") && !strings.Contains(v.Method, "alias") && v.Memory.Kind == "event" && v.scores["event"] > 0
}
