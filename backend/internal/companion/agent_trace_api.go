package companion

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type traceSummary struct {
	ID       string    `json:"id"`
	Root     string    `json:"root"`
	Kind     string    `json:"kind"`
	State    string    `json:"state"`
	Started  time.Time `json:"started_at"`
	Duration int64     `json:"duration_us"`
	Spans    int       `json:"spans"`
	Issues   int       `json:"issues"`
	Running  int       `json:"running"`
	Tokens   *int64    `json:"tokens"`
}
type spanDetail struct {
	ID       string          `json:"id"`
	Parent   string          `json:"parent"`
	Kind     string          `json:"kind"`
	State    string          `json:"state"`
	Started  time.Time       `json:"started_at"`
	Duration int64           `json:"duration_us"`
	Attrs    json.RawMessage `json:"attrs"`
}

var traceIDPrefix = regexp.MustCompile(`^[0-9a-f]{0,32}$`)

// Do not turn a recovered failure into a failed user request. Expose the
// counts separately so that the UI can show retries and background failures.
const traceSummarySQL = `SELECT t.id,t.root_id,t.kind,t.state,t.started_at,
 COALESCE(t.duration_us, GREATEST(0,extract(epoch from now()-t.started_at)*1000000)::bigint),
 a.spans,a.issues,a.running,a.tokens
 FROM agent_traces t CROSS JOIN LATERAL (
 SELECT count(*) AS spans,count(*) FILTER(WHERE state IN ('failed','timeout')) AS issues,
 count(*) FILTER(WHERE state='running') AS running,sum((attrs->>'tokens')::bigint)::bigint AS tokens
 FROM agent_spans WHERE trace_id=t.id
 ) a `

func scanTraceSummary(row scanner) (traceSummary, error) {
	var t traceSummary
	err := row.Scan(&t.ID, &t.Root, &t.Kind, &t.State, &t.Started, &t.Duration, &t.Spans, &t.Issues, &t.Running, &t.Tokens)
	return t, err
}

// 列表只提供定位问题所需的摘要，展开某次调用时再读取阶段明细。
func (s *Server) agentTraceList(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	filter := q.Get("status")
	prefix := strings.ToLower(strings.TrimSpace(q.Get("id")))
	offset, err := strconv.Atoi(q.Get("offset"))
	if q.Get("offset") == "" {
		offset = 0
		err = nil
	}
	if err != nil || offset < 0 || offset > 1000000 || !traceIDPrefix.MatchString(prefix) || !containsString([]string{"", "ok", "issues", "failed", "cancelled", "running"}, filter) {
		return httpError{422, "请检查链路筛选条件"}
	}
	const limit = 30
	rows, err := s.Store.db.QueryContext(r.Context(), traceSummarySQL+`
 WHERE t.started_at>=now()-interval '14 days' AND t.id LIKE $1||'%'
 AND ($2='' OR $2=t.state OR ($2='running' AND a.running>0) OR ($2='failed' AND t.state='timeout')
 OR ($2='issues' AND (t.state IN ('failed','timeout') OR a.issues>0)))
 ORDER BY t.started_at DESC,t.id DESC LIMIT $3 OFFSET $4`, prefix, filter, limit+1, offset)
	if err != nil {
		return err
	}
	defer rows.Close()
	list := []traceSummary{}
	for rows.Next() {
		t, err := scanTraceSummary(rows)
		if err != nil {
			return err
		}
		list = append(list, t)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, map[string]any{"items": list[:min(len(list), limit)], "more": len(list) > limit})
	return nil
}

// 按跟踪标识读取各阶段，客户端利用父节点标识和时间还原执行顺序。
func (s *Server) agentTraceDetail(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	if len(id) != 32 || !traceIDPrefix.MatchString(id) {
		return httpError{404, "未找到链路"}
	}
	summary, err := scanTraceSummary(s.Store.db.QueryRowContext(r.Context(), traceSummarySQL+` WHERE t.id=$1 AND t.started_at>=now()-interval '14 days'`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return httpError{404, "链路不存在或已过期"}
	}
	if err != nil {
		return err
	}
	rows, err := s.Store.db.QueryContext(r.Context(), `SELECT id,parent_id,kind,state,started_at,
 COALESCE(duration_us, GREATEST(0,extract(epoch from now()-started_at)*1000000)::bigint),attrs
 FROM agent_spans WHERE trace_id=$1 ORDER BY started_at,id`, id)
	if err != nil {
		return err
	}
	defer rows.Close()
	spans := []spanDetail{}
	for rows.Next() {
		var v spanDetail
		var raw []byte
		if err = rows.Scan(&v.ID, &v.Parent, &v.Kind, &v.State, &v.Started, &v.Duration, &raw); err != nil {
			return err
		}
		v.Attrs = raw
		spans = append(spans, v)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, map[string]any{"trace": summary, "spans": spans})
	return nil
}
