-- Locally generated, content-free trace metadata. Root lifetime is independent
-- of asynchronous children (memory, device receipts and model tasks).
CREATE TABLE IF NOT EXISTS agent_traces (
 id text PRIMARY KEY,
 root_id text NOT NULL,
 conversation_id text REFERENCES conversations(id) ON DELETE CASCADE,
 kind text NOT NULL,
 state text NOT NULL DEFAULT 'running',
 started_at timestamptz NOT NULL,
 duration_us bigint
);
CREATE INDEX IF NOT EXISTS agent_traces_latest ON agent_traces(started_at DESC,id DESC);
CREATE INDEX IF NOT EXISTS agent_traces_conversation ON agent_traces(conversation_id);
CREATE TABLE IF NOT EXISTS agent_spans (
 trace_id text NOT NULL REFERENCES agent_traces(id) ON DELETE CASCADE,
 id text NOT NULL,
 parent_id text NOT NULL,
 kind text NOT NULL,
 state text NOT NULL DEFAULT 'running',
 started_at timestamptz NOT NULL,
 duration_us bigint,
 attrs jsonb NOT NULL DEFAULT '{}',
 PRIMARY KEY(trace_id,id)
);
CREATE INDEX IF NOT EXISTS agent_spans_time ON agent_spans(trace_id,started_at);
CREATE TABLE IF NOT EXISTS agent_trace_refs (
 ref text PRIMARY KEY,
 trace_id text NOT NULL REFERENCES agent_traces(id) ON DELETE CASCADE,
 parent_id text NOT NULL
);
CREATE INDEX IF NOT EXISTS agent_trace_refs_trace ON agent_trace_refs(trace_id);
CREATE INDEX IF NOT EXISTS tool_runs_message ON tool_runs(message_id,conversation_id);
