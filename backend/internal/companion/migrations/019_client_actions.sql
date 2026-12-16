CREATE TABLE IF NOT EXISTS client_actions (
 id TEXT PRIMARY KEY REFERENCES tool_runs(id) ON DELETE CASCADE,
 conversation_id TEXT NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
 message_id TEXT NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
 device_id TEXT NOT NULL, principal_hash TEXT NOT NULL, action TEXT NOT NULL,
 parameters JSONB NOT NULL, status TEXT NOT NULL DEFAULT 'pending',
 claim_hash TEXT NOT NULL DEFAULT '', fallback BOOLEAN NOT NULL DEFAULT false, expires_at TIMESTAMPTZ NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS client_actions_device_pending ON client_actions(device_id,expires_at) WHERE status IN ('pending','claimed');
