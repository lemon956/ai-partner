ALTER TABLE messages ADD COLUMN IF NOT EXISTS attachments jsonb NOT NULL DEFAULT '[]';
CREATE TABLE IF NOT EXISTS message_attachments (
 id text PRIMARY KEY,
 message_id text REFERENCES messages(id) ON DELETE CASCADE,
 name text NOT NULL,
 content_type text NOT NULL,
 kind text NOT NULL CHECK(kind IN ('image','audio','video','text')),
 data bytea NOT NULL,
 extracted_text text NOT NULL DEFAULT '',
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS message_attachments_message ON message_attachments(message_id);
CREATE TABLE IF NOT EXISTS video_generations (
 task_id text PRIMARY KEY REFERENCES model_tasks(id) ON DELETE CASCADE,
 conversation_id text NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
 assistant_id text NOT NULL UNIQUE REFERENCES messages(id) ON DELETE CASCADE,
 state text NOT NULL DEFAULT 'pending',
 error text NOT NULL DEFAULT '',
 lease_until timestamptz NOT NULL DEFAULT '-infinity',
 attempts integer NOT NULL DEFAULT 0
);
