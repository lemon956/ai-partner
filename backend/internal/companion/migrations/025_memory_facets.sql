-- Derived vectors share the primary table and revision/forget lifecycle.
CREATE INDEX IF NOT EXISTS memory_embeddings_namespace ON memory_embeddings(model, version, dimensions);
