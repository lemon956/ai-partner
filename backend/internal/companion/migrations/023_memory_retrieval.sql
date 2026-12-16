-- Search-only data. No hints are attached to the user-facing memory record.
CREATE TABLE IF NOT EXISTS memory_hints (
    memory_id TEXT PRIMARY KEY REFERENCES memories(id) ON DELETE CASCADE,
    aliases TEXT[] NOT NULL,
    scenes TEXT[] NOT NULL,
    anchor BOOLEAN NOT NULL DEFAULT FALSE,
    vector_text TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS memory_hints_aliases ON memory_hints USING GIN(aliases);
CREATE INDEX IF NOT EXISTS memory_hints_scenes ON memory_hints USING GIN(scenes);
CREATE INDEX IF NOT EXISTS memory_hints_anchor ON memory_hints(memory_id) WHERE anchor;
-- An optional second, independent vector in the same namespace and revision.
ALTER TABLE memory_embeddings ADD COLUMN IF NOT EXISTS context_vector vector
    CHECK (context_vector IS NULL OR vector_dims(context_vector)=dimensions);
