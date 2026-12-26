package companion

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"sync"
	"time"
)

// A short build fingerprint also distinguishes Docker builds with no VCS metadata.
var examBuild = sync.OnceValue(func() string {
	path, err := os.Executable()
	if err != nil {
		return ""
	}
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return ""
	}
	return fmt.Sprintf("%x", h.Sum(nil)[:6])
})

type examSummary struct {
	Degraded  bool        `json:"degraded,omitempty"`
	Mode      string      `json:"mode,omitempty"`
	Signature string      `json:"signature,omitempty"`
	ID        string      `json:"id"`
	Suite     string      `json:"suite"`
	Protocol  string      `json:"protocol"`
	Hash      string      `json:"dataset_sha256"`
	Build     string      `json:"build"`
	Started   time.Time   `json:"started"`
	Duration  int64       `json:"duration_ms"`
	Complete  bool        `json:"complete"`
	Latency   int64       `json:"p95_ms"`
	Totals    benchTotals `json:"totals"`
}
type examComparison struct {
	Previous   examSummary `json:"previous"`
	New        []string    `json:"new"`
	Fixed      []string    `json:"fixed"`
	Persistent []string    `json:"persistent"`
	Slower     bool        `json:"slower"`
}
type examFile struct {
	Estimate    *examEstimate              `json:"estimate,omitempty"`
	Stats       *examStats                 `json:"stats,omitempty"`
	Limit       int                        `json:"limit,omitempty"`
	Budget      float64                    `json:"budget,omitempty"`
	Strategies  map[string]*strategyTotals `json:"strategies,omitempty"`
	EmbeddingOK int                        `json:"embedding_ok"`
	RerankOK    int                        `json:"rerank_ok"`
	Unavailable int                        `json:"unavailable"`
	Summary     examSummary                `json:"summary"`
	Sections    []benchmarkReport          `json:"sections"`
	Comparison  *examComparison            `json:"comparison,omitempty"`
}

// 按题集和检查项汇总本次结果，保留明细用于回看失败证据。
func (f *examFile) summarize() {
	f.EmbeddingOK, f.RerankOK, f.Unavailable = 0, 0, 0
	f.Strategies = nil
	var totals benchTotals
	var timings []int64
	for _, r := range f.Sections {
		totals.Planned += r.Totals.Planned
		for _, c := range r.Cases {
			totals.add(c)
			for _, q := range c.Results {
				altUnavailable := false
				for name, variant := range q.Variants {
					altUnavailable = altUnavailable || variant.Embedding == "unavailable"
					if f.Strategies == nil {
						f.Strategies = map[string]*strategyTotals{}
					}
					v := f.Strategies[name]
					if v == nil {
						v = &strategyTotals{}
						f.Strategies[name] = v
					}
					if variant.Status == "pass" {
						v.Passed++
						if q.Status == "fail" {
							v.Lost++
						}
					}
					if variant.Status == "fail" {
						v.Failed++
						if q.Status == "pass" {
							v.Gained++
						}
					}
				}
				if q.Trace != nil {
					if q.Trace.Embedding == "ok" {
						f.EmbeddingOK++
					}
					if q.Trace.Rerank == "ok" {
						f.RerankOK++
					}
					if altUnavailable || q.Trace.Embedding == "unavailable" || q.Trace.Rerank == "unavailable" || q.Trace.Rewrite == "unavailable" {
						f.Unavailable++
					}
					timings = append(timings, q.Trace.Duration)
				}
			}
		}
	}
	slices.Sort(timings)
	if n := len(timings); n > 0 {
		f.Summary.Latency = timings[(95*n-1)/100]
	}
	f.Summary.Degraded = f.Stats != nil && (f.Unavailable > 0 || f.EmbeddingOK == 0)
	f.Summary.Totals = totals
	f.Summary.Complete = totals.Planned > 0 && totals.Errors == 0 && totals.Completed == totals.Planned && totals.Completed == totals.Passed+totals.Failed+totals.Review
}

func (f *examFile) failedIDs() map[string]bool {
	ids := map[string]bool{}
	for _, r := range f.Sections {
		for _, c := range r.Cases {
			for _, v := range c.Results {
				if v.Status == "fail" {
					ids[v.ID] = true
				}
			}
		}
	}
	return ids
}

// 通过题目标识比较两次运行的变化，避免只看总体通过率而忽略个别题目退步。
func (f *examFile) compare(prev *examFile) {
	a, b := prev.Summary, f.Summary
	if a.Degraded || b.Degraded || !a.Complete || !b.Complete || a.Suite != b.Suite || a.Protocol != b.Protocol || a.Hash != b.Hash || a.Signature != b.Signature {
		return
	}
	// Avoid flagging scheduler jitter for sub-millisecond retrievals.
	diff := &examComparison{Previous: a, New: []string{}, Fixed: []string{}, Persistent: []string{}, Slower: b.Latency-a.Latency >= 5 && b.Latency*100 >= a.Latency*125}
	before, after := prev.failedIDs(), f.failedIDs()
	for id := range after {
		if before[id] {
			diff.Persistent = append(diff.Persistent, id)
		} else {
			diff.New = append(diff.New, id)
		}
	}
	for id := range before {
		if !after[id] {
			diff.Fixed = append(diff.Fixed, id)
		}
	}
	slices.Sort(diff.New)
	slices.Sort(diff.Fixed)
	slices.Sort(diff.Persistent)
	f.Comparison = diff
}

// Store only the server-built offline report. A later run cannot change a
// historical comparison, even when the previous report ages out.
func (s *Store) saveExam(ctx context.Context, f *examFile) error {
	m := f.Summary
	return s.transaction(ctx, func(tx *sql.Tx) error {
		if m.Complete && !m.Degraded {
			var raw []byte
			err := tx.QueryRowContext(ctx, `SELECT report FROM memory_exam_reports
    WHERE suite=$1 AND dataset_hash=$2 AND summary->>'complete'='true' AND COALESCE(summary->>'degraded','false')='false' AND summary->>'protocol'=$3 AND COALESCE(summary->>'signature','')=$4
    ORDER BY started DESC LIMIT 1`, m.Suite, m.Hash, m.Protocol, m.Signature).Scan(&raw)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			if err == nil {
				var prev examFile
				if err = json.Unmarshal(raw, &prev); err != nil {
					return err
				}
				f.compare(&prev)
			}
		}
		payload, err := json.Marshal(f)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO memory_exam_reports(id,suite,started,dataset_hash,summary,report)
    VALUES ($1,$2,$3,$4,$5,$6)`, m.ID, m.Suite, m.Started, m.Hash, string(mustJSON(m)), string(payload)); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM memory_exam_reports WHERE id IN (
    SELECT id FROM memory_exam_reports WHERE suite=$1 ORDER BY started DESC OFFSET 10)`, m.Suite)
		return err
	})
}
