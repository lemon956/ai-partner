CREATE TABLE IF NOT EXISTS model_usage (
 id TEXT PRIMARY KEY, conversation_id TEXT NOT NULL DEFAULT '', purpose TEXT NOT NULL,
 model_id TEXT NOT NULL, model TEXT NOT NULL, endpoint_id TEXT NOT NULL DEFAULT '', provider TEXT NOT NULL,
 started_at TIMESTAMPTZ NOT NULL, duration_ms BIGINT NOT NULL, status TEXT NOT NULL,
 input_tokens BIGINT, output_tokens BIGINT, cached_tokens BIGINT, total_tokens BIGINT,
 units JSONB NOT NULL DEFAULT '{}', currency TEXT NOT NULL DEFAULT '', estimated_cost NUMERIC,
 price_snapshot JSONB NOT NULL DEFAULT '{}'
);
CREATE INDEX IF NOT EXISTS model_usage_time ON model_usage(started_at DESC);
CREATE INDEX IF NOT EXISTS model_usage_conversation ON model_usage(conversation_id,started_at DESC);
ALTER TABLE memories ADD COLUMN IF NOT EXISTS event_status TEXT NOT NULL DEFAULT 'open';
CREATE TABLE IF NOT EXISTS life_events (
 id TEXT PRIMARY KEY REFERENCES memories(id) ON DELETE CASCADE,
 conversation_id TEXT NOT NULL DEFAULT '', content TEXT NOT NULL, occurred_at TIMESTAMPTZ,
 memory_version INTEGER NOT NULL, version INTEGER NOT NULL DEFAULT 1,
 status TEXT NOT NULL DEFAULT 'open' CHECK(status IN ('open','resolved','cancelled')),
 followup_enabled BOOLEAN NOT NULL DEFAULT true,
 followup_at TIMESTAMPTZ, followup_sent_at TIMESTAMPTZ,
 created_at TIMESTAMPTZ NOT NULL, updated_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS life_events_due ON life_events(followup_at) WHERE status='open' AND followup_enabled AND followup_sent_at IS NULL;
ALTER TABLE reminders ADD COLUMN IF NOT EXISTS origin TEXT NOT NULL DEFAULT 'user';
ALTER TABLE reminders ADD COLUMN IF NOT EXISTS life_event_id TEXT REFERENCES life_events(id) ON DELETE CASCADE;
ALTER TABLE notifications ADD COLUMN IF NOT EXISTS conversation_id TEXT NOT NULL DEFAULT '';
CREATE TABLE IF NOT EXISTS voice_playback (
 message_id TEXT PRIMARY KEY REFERENCES messages(id) ON DELETE CASCADE,
 sent_bytes BIGINT NOT NULL, acknowledged_bytes BIGINT NOT NULL,
 state TEXT NOT NULL, elapsed_ms BIGINT NOT NULL, first_text_ms BIGINT NOT NULL DEFAULT 0, first_audio_ms BIGINT NOT NULL DEFAULT 0, updated_at TIMESTAMPTZ NOT NULL
);
CREATE TABLE IF NOT EXISTS model_checks (
 fingerprint TEXT NOT NULL, capability TEXT NOT NULL,
 success BOOLEAN NOT NULL, scope TEXT NOT NULL, checked_at TIMESTAMPTZ NOT NULL,
 error TEXT NOT NULL DEFAULT '', PRIMARY KEY(fingerprint,capability)
);
