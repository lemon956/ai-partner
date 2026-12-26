-- A watch belongs to its original reply. Deleting the conversation drops it too.
ALTER TABLE messages ADD COLUMN IF NOT EXISTS operation JSONB;
CREATE INDEX IF NOT EXISTS messages_awaiting_receipt ON messages(sequence) WHERE operation IS NOT NULL;
CREATE INDEX IF NOT EXISTS device_commands_event_version ON device_commands(event_id,event_version);
