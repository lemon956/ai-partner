package companion

import (
	"context"
	"database/sql"
	"time"
)

// 摘要只接收窗口边界，不在队列保存对话文本。按会话顺序领取，重试时重新读取可见消息。
func enqueueSummary(ctx context.Context, tx *sql.Tx, job Job) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO jobs(id,source_message_id,conversation_id,kind,start_sequence,end_sequence,epoch,priority,job_key,available_at,created_at)
 VALUES($1,$2,$3,'summary',$4,$5,$6,11,$7,now(),now()) ON CONFLICT DO NOTHING`,
		identifier(), job.SourceMessageID, job.ConversationID, job.StartSequence, job.EndSequence, job.Epoch, "summary:"+job.ID)
	return err
}

func (w *MemoryWorker) runSummary(ctx context.Context, job Job, cfg Settings) error {
	s := w.Store
	profile := cfg.Profile("summary")
	if !cfg.Memory.SummaryEnabled || profile.ID == "" {
		return s.CompleteJob(ctx, job.ID, "")
	}
	var epoch int64
	if err := s.db.QueryRowContext(ctx, "SELECT epoch FROM memory_clock WHERE id=1").Scan(&epoch); err != nil {
		return err
	}
	if epoch != job.Epoch {
		return s.transaction(ctx, func(tx *sql.Tx) error { return finishMemoryJob(ctx, tx, job.ID, 0, "invalidated") })
	}
	prev, err := s.ConversationMemoryState(ctx, job.ConversationID)
	if err != nil {
		return err
	}
	if prev.Through >= job.EndSequence {
		return s.CompleteJob(ctx, job.ID, "")
	}
	messages, err := s.memorySummaryMessages(ctx, job)
	if err != nil {
		return err
	}
	value := SummaryResult{Summary: prev.Summary, State: prev.State}
	if len(messages) > 0 {
		value = SummaryResult{}
		spanCtx, span := beginAgentSpan(ctx, "summary")
		err = collectStructured(spanCtx, w.Provider, profile, conversationSummaryPrompt, map[string]any{"previous_summary": prev.Summary, "previous_state": prev.State, "messages": messages}, &value)
		if err == nil {
			err = validateSummary(value)
		}
		span.finish(err, spanFields{"messages": len(messages)})
		if err != nil {
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			return s.CompleteJob(cleanup, job.ID, w.jobFailure("会话摘要", err, "摘要生成失败，已写入的记忆不受影响。"))
		}
	}
	// 遗忘、可见范围变更或更晚的摘要均使旧响应失效，禁止迟到的结果覆盖新状态。
	return s.transaction(ctx, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, "SELECT epoch FROM memory_clock WHERE id=1 FOR UPDATE").Scan(&epoch); err != nil {
			return err
		}
		if epoch != job.Epoch {
			return finishMemoryJob(ctx, tx, job.ID, 0, "invalidated")
		}
		res, err := tx.ExecContext(ctx, `UPDATE conversations SET summary=$2,working_state=$3,summary_through=$4
   WHERE id=$1 AND summary_through=$5 AND memory_checkpoint>=$4
   AND EXISTS(SELECT 1 FROM jobs WHERE id=$6 AND state='running')`, job.ConversationID, value.Summary, string(mustJSON(value.State)), job.EndSequence, prev.Through, job.ID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return finishMemoryJob(ctx, tx, job.ID, 0, "invalidated")
		}
		return finishMemoryJob(ctx, tx, job.ID, 0, "summarized")
	})
}
