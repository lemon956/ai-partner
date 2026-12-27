-- 两次记忆任务之间暂存分类标签和原文位置。旧消息不回填，整理成功后清除。
ALTER TABLE messages ADD COLUMN IF NOT EXISTS memory_information JSONB;
