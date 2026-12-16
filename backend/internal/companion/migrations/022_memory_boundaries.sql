-- Existing installations shared personal facts across companions.
ALTER TABLE memories ADD COLUMN IF NOT EXISTS scope text NOT NULL DEFAULT 'personal'
 CHECK (scope IN ('personal','relationship','companion','private'));
ALTER TABLE memories ADD COLUMN IF NOT EXISTS companion_id text NOT NULL DEFAULT '';
ALTER TABLE memories ADD COLUMN IF NOT EXISTS sensitive boolean NOT NULL DEFAULT false;
ALTER TABLE memories ADD COLUMN IF NOT EXISTS use_policy text NOT NULL DEFAULT 'normal' CHECK (use_policy IN ('normal','quiet'));
ALTER TABLE memories ADD COLUMN IF NOT EXISTS episode jsonb;
ALTER TABLE memories DROP CONSTRAINT IF EXISTS memories_kind_check;
ALTER TABLE memories ADD CONSTRAINT memories_kind_check CHECK (kind IN ('fact','preference','agreement','event','episode'));
ALTER TABLE memories DROP CONSTRAINT IF EXISTS memories_scope_check;
ALTER TABLE memories ADD CONSTRAINT memories_scope_check CHECK
 ((scope='personal' AND companion_id='') OR (scope IN ('relationship','companion','private') AND companion_id<>''));
DROP INDEX IF EXISTS memories_active_key;
CREATE UNIQUE INDEX memories_active_key ON memories(scope,companion_id,semantic_key) WHERE status='active' AND semantic_key<>'';
CREATE INDEX IF NOT EXISTS memories_lineage ON memories(scope,companion_id,semantic_key) WHERE semantic_key<>'';
ALTER TABLE messages ADD COLUMN IF NOT EXISTS memory_hidden boolean NOT NULL DEFAULT false;
-- References are recorded after prompt trimming, separately from retrieval diagnostics.
CREATE TABLE IF NOT EXISTS memory_uses (
 memory_id text NOT NULL REFERENCES memories(id) ON DELETE CASCADE,
 message_id text NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
 decision text NOT NULL CHECK(decision IN ('explicit','implicit','ask','follow_up')),
 used_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(memory_id,message_id)
);
CREATE INDEX IF NOT EXISTS memory_uses_message ON memory_uses(message_id);

