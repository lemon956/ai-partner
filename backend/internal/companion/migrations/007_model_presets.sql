CREATE TABLE IF NOT EXISTS model_preset_history (
    id TEXT PRIMARY KEY,
    previous_catalog JSONB NOT NULL,
    applied_revision BIGINT NOT NULL,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
