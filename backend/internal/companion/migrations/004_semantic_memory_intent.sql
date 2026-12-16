-- Old messages keep their previous eligibility; classify all new eligible text before extraction.
ALTER TABLE messages ADD COLUMN memory_intent_pending BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE jobs DROP CONSTRAINT jobs_kind_check;
ALTER TABLE jobs ADD CONSTRAINT jobs_kind_check CHECK(kind IN ('legacy','periodic','intent','explicit','embedding'));
-- Re-evaluate unfinished keyword-triggered requests semantically, retaining their public job IDs.
UPDATE messages SET memory_intent_pending=TRUE WHERE id IN (
 SELECT source_message_id FROM jobs WHERE kind='explicit' AND state IN ('pending','running','failed')
);
UPDATE jobs SET kind='intent',payload='{}',priority=100,job_key='intent:'||source_message_id
 WHERE kind='explicit' AND state IN ('pending','running','failed');
