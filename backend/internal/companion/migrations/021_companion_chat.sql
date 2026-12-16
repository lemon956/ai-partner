-- Preserve the original transcript IDs and all references to messages, jobs and attachments.
-- A public chat points to one stable head. Calls and private memory-lab fixtures have no head.
ALTER TABLE conversations ADD COLUMN IF NOT EXISTS chat_root TEXT REFERENCES conversations(id) ON DELETE CASCADE;
WITH heads AS (
    SELECT DISTINCT ON (companion_id) companion_id, id
    FROM conversations WHERE kind='chat'
    ORDER BY companion_id, updated_at DESC, id
)
UPDATE conversations c SET chat_root=h.id FROM heads h
 WHERE c.kind='chat' AND c.companion_id=h.companion_id AND c.chat_root IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS companion_chat_head ON conversations(companion_id) WHERE kind='chat' AND chat_root=id;
CREATE INDEX IF NOT EXISTS conversations_chat_root ON conversations(chat_root) WHERE chat_root IS NOT NULL;
