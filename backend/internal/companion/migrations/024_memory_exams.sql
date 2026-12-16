-- Only aggregate metadata and the fixed, synthetic offline replay. Never log live chats.
CREATE TABLE IF NOT EXISTS memory_exam_reports(
    id TEXT PRIMARY KEY,
    suite TEXT NOT NULL,
    dataset_hash TEXT NOT NULL,
    started TIMESTAMPTZ NOT NULL,
    summary JSONB NOT NULL,
    report JSON NOT NULL
);
CREATE INDEX IF NOT EXISTS memory_exam_recent ON memory_exam_reports(suite,started DESC);
