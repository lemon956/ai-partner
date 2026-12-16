CREATE TABLE IF NOT EXISTS model_routers (
    id TEXT PRIMARY KEY,
    value JSONB NOT NULL
);
ALTER TABLE model_bindings ADD COLUMN IF NOT EXISTS router_id TEXT REFERENCES model_routers(id);
ALTER TABLE model_bindings DROP CONSTRAINT IF EXISTS model_target_exclusive;
ALTER TABLE model_bindings ADD CONSTRAINT model_target_exclusive CHECK (router_id IS NULL OR model_id IS NULL);
CREATE TABLE IF NOT EXISTS model_router_traces (
    id BIGSERIAL PRIMARY KEY,
    router_id TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    value JSONB NOT NULL
);
CREATE INDEX IF NOT EXISTS model_router_recent ON model_router_traces(router_id, id DESC);
CREATE INDEX IF NOT EXISTS model_router_expiry ON model_router_traces(expires_at);
