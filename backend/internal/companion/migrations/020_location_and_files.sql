ALTER TABLE client_actions ADD COLUMN IF NOT EXISTS location jsonb;
ALTER TABLE message_attachments DROP CONSTRAINT IF EXISTS message_attachments_kind_check;
ALTER TABLE message_attachments ADD CONSTRAINT message_attachments_kind_check CHECK(kind IN ('image','audio','video','text','file'));
CREATE TABLE IF NOT EXISTS client_message_receipts (
 conversation_id text NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
 client_id text NOT NULL,
 message_id text NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
 PRIMARY KEY(conversation_id,client_id)
);
