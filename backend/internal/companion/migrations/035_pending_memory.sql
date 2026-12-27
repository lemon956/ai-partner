-- 保留原消息供本人回看。仅片段被移出模型上下文时，记录剩余可用的原话。
-- NULL 沿用原文，空串表示整条已处理。旧数据无需回填。
ALTER TABLE messages ADD COLUMN IF NOT EXISTS memory_excerpt TEXT;

-- 片段资格检查和轮次计数按消息反查，避免每轮扫描所有历史任务与记忆证据。
CREATE INDEX IF NOT EXISTS jobs_memory_source ON jobs(source_message_id,kind) WHERE state='completed';
CREATE INDEX IF NOT EXISTS memory_evidence_by_message ON memory_evidence(message_id);
