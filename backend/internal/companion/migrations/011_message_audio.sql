ALTER TABLE messages ADD COLUMN IF NOT EXISTS audio JSONB;
CREATE TABLE IF NOT EXISTS message_audio (
 message_id TEXT PRIMARY KEY REFERENCES messages(id) ON DELETE CASCADE,
 data BYTEA NOT NULL CHECK (octet_length(data) BETWEEN 8044 AND 1920044)
);
CREATE UNIQUE INDEX IF NOT EXISTS messages_audio_client ON messages(conversation_id,(audio->>'client_id')) WHERE audio IS NOT NULL;
