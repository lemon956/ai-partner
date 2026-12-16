ALTER TABLE conversations ADD COLUMN IF NOT EXISTS kind TEXT NOT NULL DEFAULT 'chat' CHECK(kind IN ('chat','call'));
ALTER TABLE conversations ADD COLUMN IF NOT EXISTS call_status TEXT NOT NULL DEFAULT '' CHECK(call_status IN ('','connecting','connected','ended','failed'));
ALTER TABLE conversations ADD COLUMN IF NOT EXISTS connected_at TIMESTAMPTZ;
ALTER TABLE conversations ADD COLUMN IF NOT EXISTS ended_at TIMESTAMPTZ;
CREATE INDEX IF NOT EXISTS conversations_kind_updated ON conversations(kind,updated_at DESC);
-- Existing mixed transcripts remain chat records; no heuristic reclassification or deletion.
ALTER TABLE conversations ADD COLUMN IF NOT EXISTS opening_started BOOLEAN NOT NULL DEFAULT false;
