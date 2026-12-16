ALTER TABLE conversations ADD COLUMN IF NOT EXISTS companion_id TEXT NOT NULL DEFAULT 'default';
ALTER TABLE conversations ADD COLUMN IF NOT EXISTS companion_snapshot JSONB NOT NULL DEFAULT '{}';
CREATE INDEX IF NOT EXISTS conversations_companion_kind_updated ON conversations(companion_id,kind,updated_at DESC);
-- Historical sessions remain assigned to the original assistant. Never infer a
-- character from message content or rewrite/delete their transcripts.
