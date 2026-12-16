CREATE TABLE model_catalog_meta (id SMALLINT PRIMARY KEY CHECK(id=1), revision BIGINT NOT NULL DEFAULT 1);
CREATE TABLE model_endpoints (id TEXT PRIMARY KEY, value JSONB NOT NULL);
CREATE TABLE models (id TEXT PRIMARY KEY, endpoint_id TEXT NOT NULL REFERENCES model_endpoints(id), value JSONB NOT NULL);
CREATE TABLE model_bindings (role TEXT PRIMARY KEY, model_id TEXT REFERENCES models(id), parameters JSONB NOT NULL DEFAULT '{}');

ALTER TABLE conversations ADD COLUMN memory_checkpoint BIGINT NOT NULL DEFAULT 0;
ALTER TABLE conversations ADD COLUMN summary TEXT NOT NULL DEFAULT '';
ALTER TABLE conversations ADD COLUMN working_state JSONB NOT NULL DEFAULT '{}';
ALTER TABLE conversations ADD COLUMN summary_through BIGINT NOT NULL DEFAULT 0;
ALTER TABLE messages ADD COLUMN turn_completed BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE messages ADD COLUMN turn_user_id TEXT REFERENCES messages(id) ON DELETE CASCADE;
UPDATE messages a SET turn_user_id=u.id FROM messages u WHERE a.role='assistant' AND u.role='user'
 AND a.conversation_id=u.conversation_id AND a.sequence=u.sequence+1;
UPDATE messages u SET turn_completed=TRUE FROM messages a WHERE a.turn_user_id=u.id AND a.status='completed';
-- Old history was already handled by the per-message pipeline. Start new periodic batches after it.
UPDATE conversations c SET memory_checkpoint=COALESCE((SELECT max(sequence) FROM messages m WHERE m.conversation_id=c.id),0);

CREATE TABLE memory_clock (id SMALLINT PRIMARY KEY CHECK(id=1), epoch BIGINT NOT NULL DEFAULT 0);
INSERT INTO memory_clock(id) VALUES(1);
ALTER TABLE jobs DROP CONSTRAINT jobs_source_message_id_key;
ALTER TABLE jobs ALTER COLUMN source_message_id DROP NOT NULL;
ALTER TABLE jobs ADD COLUMN kind TEXT NOT NULL DEFAULT 'legacy' CHECK(kind IN ('legacy','periodic','explicit','embedding'));
ALTER TABLE jobs ADD COLUMN conversation_id TEXT REFERENCES conversations(id) ON DELETE CASCADE;
ALTER TABLE jobs ADD COLUMN start_sequence BIGINT NOT NULL DEFAULT 0;
ALTER TABLE jobs ADD COLUMN end_sequence BIGINT NOT NULL DEFAULT 0;
ALTER TABLE jobs ADD COLUMN epoch BIGINT NOT NULL DEFAULT 0;
ALTER TABLE jobs ADD COLUMN priority INTEGER NOT NULL DEFAULT 0;
ALTER TABLE jobs ADD COLUMN job_key TEXT UNIQUE;
ALTER TABLE jobs ADD COLUMN payload JSONB NOT NULL DEFAULT '{}';
ALTER TABLE jobs ADD COLUMN result JSONB NOT NULL DEFAULT '{}';
ALTER TABLE jobs ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT now();
UPDATE jobs j SET conversation_id=m.conversation_id FROM messages m WHERE m.id=j.source_message_id;
CREATE UNIQUE INDEX jobs_legacy_source ON jobs(source_message_id) WHERE kind='legacy';
CREATE UNIQUE INDEX jobs_periodic_active ON jobs(conversation_id) WHERE kind='periodic' AND state IN ('pending','running');

ALTER TABLE memories DROP CONSTRAINT memories_status_check;
ALTER TABLE memories ADD CONSTRAINT memories_status_check CHECK(status IN ('pending','active','superseded','archived'));
ALTER TABLE memories ADD COLUMN semantic_key TEXT NOT NULL DEFAULT '';
ALTER TABLE memories ADD COLUMN confidence DOUBLE PRECISION NOT NULL DEFAULT .95 CHECK(confidence BETWEEN 0 AND 1);
ALTER TABLE memories ADD COLUMN importance DOUBLE PRECISION NOT NULL DEFAULT .5 CHECK(importance BETWEEN 0 AND 1);
ALTER TABLE memories ADD COLUMN stability_days DOUBLE PRECISION NOT NULL DEFAULT 90 CHECK(stability_days>0);
ALTER TABLE memories ADD COLUMN pinned BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE memories ADD COLUMN last_confirmed_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE memories ADD COLUMN occurred_at TIMESTAMPTZ;
ALTER TABLE memories ADD COLUMN valid_from TIMESTAMPTZ;
ALTER TABLE memories ADD COLUMN valid_to TIMESTAMPTZ;
ALTER TABLE memories ADD COLUMN version INTEGER NOT NULL DEFAULT 1;
ALTER TABLE memories ADD COLUMN last_source_sequence BIGINT NOT NULL DEFAULT 0;
ALTER TABLE memories ADD COLUMN supersedes_id TEXT REFERENCES memories(id) ON DELETE SET NULL;
UPDATE memories SET last_confirmed_at=updated_at;
UPDATE memories m SET last_source_sequence=s.sequence FROM messages s WHERE s.id=m.source_message_id;
CREATE UNIQUE INDEX memories_active_key ON memories(semantic_key) WHERE status='active' AND semantic_key<>'';
CREATE TABLE memory_evidence (
 memory_id TEXT NOT NULL REFERENCES memories(id) ON DELETE CASCADE,
 message_id TEXT NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
 PRIMARY KEY(memory_id,message_id)
);
INSERT INTO memory_evidence SELECT id,source_message_id FROM memories WHERE source_message_id IS NOT NULL;
ALTER TABLE jobs ADD COLUMN memory_id TEXT REFERENCES memories(id) ON DELETE CASCADE;
ALTER TABLE memory_embeddings ADD COLUMN memory_revision INTEGER NOT NULL DEFAULT 1;
CREATE TABLE memory_recalls (
 id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 memory_id TEXT NOT NULL REFERENCES memories(id) ON DELETE CASCADE,
 conversation_id TEXT NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
 query_hash TEXT NOT NULL,
 relevance DOUBLE PRECISION NOT NULL, confidence DOUBLE PRECISION NOT NULL,
 decay DOUBLE PRECISION NOT NULL, score DOUBLE PRECISION NOT NULL,
 method TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX memory_recalls_memory ON memory_recalls(memory_id,id DESC);
