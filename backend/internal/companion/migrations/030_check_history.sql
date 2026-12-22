-- Store the checks' fixed descriptions only. Never cache sample media, prompts or replies here.
ALTER TABLE purpose_checks ADD COLUMN IF NOT EXISTS steps JSONB NOT NULL DEFAULT '[]';
CREATE INDEX IF NOT EXISTS purpose_checks_role_time ON purpose_checks(role,checked_at DESC);

-- One last overview batch and one last browser probe per personal deployment.
CREATE TABLE IF NOT EXISTS admin_checkpoints (
    slot TEXT PRIMARY KEY CHECK (slot IN ('batch','browser')),
    revision TEXT NOT NULL,
    checked_at TIMESTAMPTZ NOT NULL,
    data JSONB NOT NULL
);

-- A routing checkpoint contains counters and absolute times, never active leases or input.
CREATE TABLE IF NOT EXISTS route_runtime (
    state_key TEXT PRIMARY KEY,
    stats JSONB NOT NULL,
    saved_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
