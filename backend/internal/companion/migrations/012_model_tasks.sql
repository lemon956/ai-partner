CREATE TABLE IF NOT EXISTS model_tasks (
 id TEXT PRIMARY KEY,
 dedup_key TEXT UNIQUE NOT NULL,
 model_id TEXT NOT NULL,
 operation_id TEXT NOT NULL,
 snapshot JSONB NOT NULL,
 remote_id TEXT NOT NULL,
 audio_url TEXT NOT NULL,
 state TEXT NOT NULL CHECK(state IN ('pending','submitting','submitted','succeeded','failed','canceled','timed_out')),
 result TEXT NOT NULL DEFAULT '',
 error TEXT NOT NULL DEFAULT '',
 lease_until TIMESTAMPTZ NOT NULL DEFAULT '-infinity',
 next_poll_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 poll_attempts INTEGER NOT NULL DEFAULT 0,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 expires_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS model_tasks_pending ON model_tasks(state,next_poll_at);
CREATE TABLE IF NOT EXISTS model_media (
 id TEXT PRIMARY KEY,
 data BYTEA NOT NULL CHECK(octet_length(data) BETWEEN 1 AND 20971520),
 content_type TEXT NOT NULL,
 expires_at TIMESTAMPTZ NOT NULL
);
