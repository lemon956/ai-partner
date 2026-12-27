-- 摘要单独领取和重试，仍使用原任务的消息窗口与遗忘版本。
ALTER TABLE jobs DROP CONSTRAINT IF EXISTS jobs_kind_check;
ALTER TABLE jobs ADD CONSTRAINT jobs_kind_check CHECK(kind IN ('legacy','periodic','intent','explicit','embedding','summary'));
CREATE INDEX IF NOT EXISTS jobs_summary_queue ON jobs(conversation_id,end_sequence) WHERE kind='summary' AND state IN ('pending','running');
-- 低把握的原文位置最多带入下一批，不建立待用户审批的记忆。
ALTER TABLE messages ADD COLUMN IF NOT EXISTS memory_retry jsonb;
