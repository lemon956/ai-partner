package companion

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"sync"
	"time"
)

// Trace context is created locally. Never accept parent IDs from a client,
// nor forward them to a model or an arbitrary external service.
var publicModelID = regexp.MustCompile(`^[A-Za-z0-9_./:-]{1,180}$`)

type agentTraceKey struct{}

// 一个节点记录一次阶段执行。根节点标识整轮请求，父子关系用于还原并行和嵌套调用。
type agentSpan struct {
	store     *Store
	trace, id string
	root      bool
	start     time.Time
	once      sync.Once
}

// Only counters, program-defined labels and internal IDs go here. No payload,
// arbitrary error, tool arguments, prompts, transcripts, URLs or credentials.
type spanFields map[string]any

func activeAgentSpan(ctx context.Context) *agentSpan {
	s, _ := ctx.Value(agentTraceKey{}).(*agentSpan)
	return s
}
func agentTraceID(ctx context.Context) string {
	if p := activeAgentSpan(ctx); p != nil {
		return p.trace
	}
	return ""
}
func agentState(err error) string {
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, context.Canceled):
		return "cancelled"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	default:
		return "failed"
	}
}

// Bounded, best effort writes use a separate connection, never a business
// transaction. A cancelled request can still close its spans.
func (a *agentSpan) write(q string, args ...any) bool {
	ctx, stop := context.WithTimeout(context.Background(), 350*time.Millisecond)
	defer stop()
	_, err := a.store.db.ExecContext(ctx, q, args...)
	if err != nil {
		slog.Warn("Agent trace write skipped", "trace_id", a.trace)
	}
	return err == nil
}

// 创建请求级跟踪上下文，后续步骤通过上下文关联，无需在每层业务参数中传递标识。
func (s *Store) beginAgentTrace(ctx context.Context, kind, conversation string) (context.Context, *agentSpan) {
	if activeAgentSpan(ctx) != nil {
		return beginAgentSpan(ctx, kind)
	}
	if s == nil || s.db == nil {
		return ctx, nil
	}
	a := &agentSpan{store: s, trace: identifier(), id: identifier()[:16], start: time.Now(), root: true}
	if !a.write(`INSERT INTO agent_traces(id,root_id,conversation_id,kind,started_at)
 VALUES($1,$2,NULLIF($3,''),$4,$5)`, a.trace, a.id, conversation, kind, a.start) {
		return ctx, nil
	}
	return context.WithValue(ctx, agentTraceKey{}, a), a
}

func beginAgentSpan(ctx context.Context, kind string) (context.Context, *agentSpan) {
	p := activeAgentSpan(ctx)
	if p == nil {
		return ctx, nil
	}
	a := &agentSpan{store: p.store, trace: p.trace, id: identifier()[:16], start: time.Now()}
	if !a.write(`INSERT INTO agent_spans(trace_id,id,parent_id,kind,started_at) VALUES($1,$2,$3,$4,$5)`, a.trace, a.id, p.id, kind, a.start) {
		return ctx, nil
	}
	return context.WithValue(ctx, agentTraceKey{}, a), a
}

// 节点在成功、失败或取消时都需要结束，便于区分仍在运行的阶段与已完成的阶段。
func (a *agentSpan) end(state string, attrs spanFields) {
	if a == nil {
		return
	}
	a.once.Do(func() {
		elapsed := time.Since(a.start).Microseconds()
		if a.root {
			a.write("UPDATE agent_traces SET duration_us=$2,state=$3 WHERE id=$1", a.trace, elapsed, state)
			return
		}
		if attrs == nil {
			attrs = spanFields{}
		}
		a.write("UPDATE agent_spans SET duration_us=$3,state=$4,attrs=$5 WHERE trace_id=$1 AND id=$2", a.trace, a.id, elapsed, state, string(mustJSON(attrs)))
	})
}
func (a *agentSpan) finish(err error, attrs spanFields) { a.end(agentState(err), attrs) }

func bindAgentTrace(ctx context.Context, prefix, id string) {
	if a := activeAgentSpan(ctx); a != nil && id != "" {
		a.write("INSERT INTO agent_trace_refs(ref,trace_id,parent_id) VALUES($1,$2,$3) ON CONFLICT DO NOTHING", prefix+id, a.trace, a.id)
	}
}

// Restore the original parent after queue hand-off, callback or process restart.
// 后台任务脱离原始请求后，根据已保存的关联信息接续原链路。
func (s *Store) resumeAgentTrace(ctx context.Context, prefix, id string) context.Context {
	if id == "" || activeAgentSpan(ctx) != nil {
		return ctx
	}
	a := &agentSpan{store: s}
	lookup, stop := context.WithTimeout(ctx, 350*time.Millisecond)
	defer stop()
	query := "SELECT trace_id,parent_id FROM agent_trace_refs WHERE ref=$1"
	key := prefix + id
	if prefix == "memory:" {
		query = `SELECT trace_id,parent_id FROM agent_trace_refs WHERE ref=(SELECT 'message:'||source_message_id FROM memories WHERE id=$1)`
		key = id
	}
	if err := s.db.QueryRowContext(lookup, query, key).Scan(&a.trace, &a.id); err != nil {
		return ctx
	}
	return context.WithValue(ctx, agentTraceKey{}, a)
}

// Standalone agent operations use the same tree as calls originating in chat.
func (s *Server) tracedOperation(kind string, handler func(http.ResponseWriter, *http.Request) error) func(http.ResponseWriter, *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		conversation := ""
		if kind == "video" {
			conversation = r.PathValue("id")
		}
		ctx, root := s.Store.beginAgentTrace(r.Context(), kind, conversation)
		if root != nil {
			w.Header().Set("X-Trace-ID", root.trace)
		}
		err := handler(w, r.WithContext(ctx))
		root.finish(err, nil)
		return err
	}
}

func (s *Store) expireAgentTraces(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM agent_traces WHERE started_at<now()-interval '14 days'`)
	return err
}
