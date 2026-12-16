CREATE TABLE IF NOT EXISTS purpose_binding_versions (
 role TEXT PRIMARY KEY,
 revision BIGINT NOT NULL DEFAULT 1,
 binding_hash TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS purpose_checks (
 role TEXT NOT NULL,
 fingerprint TEXT NOT NULL,
 success BOOLEAN NOT NULL,
 scope TEXT NOT NULL,
 detail TEXT NOT NULL DEFAULT '',
 checked_at TIMESTAMPTZ NOT NULL,
 PRIMARY KEY(role,fingerprint)
);
ALTER TABLE message_audio DROP CONSTRAINT IF EXISTS message_audio_data_check;
ALTER TABLE message_audio ADD CONSTRAINT message_audio_data_check CHECK (octet_length(data) BETWEEN 1 AND 20971520);
