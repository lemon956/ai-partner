package companion

import (
	"context"
	"log/slog"
	"time"
)

// 保留期与客户端允许查看的最长滚动时间范围一致。调整查询选项时需要一起检查这里。
// Matches the longest rolling period offered by all usage clients.
const usageRetentionDays = 90
const usageRetention = usageRetentionDays * 24 * time.Hour

// 分批删除窗口外的记录并跳过正被占用的行，缩短大批量历史清理持锁的时间。
func (s *Store) pruneUsage(ctx context.Context) error {
	cutoff := s.clockNow().Add(-usageRetention)
	const batch = 1000
	for {
		res, err := s.db.ExecContext(ctx, `DELETE FROM model_usage WHERE id IN (
   SELECT id FROM model_usage WHERE started_at < $1 ORDER BY started_at LIMIT $2 FOR UPDATE SKIP LOCKED
  )`, cutoff, batch)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil || n < batch {
			return err
		}
	}
}

// 清理独立于用户访问和模型服务可用性。两次清理之间，报表仍需自行过滤过期数据。
// Independent of provider availability and user activity. Stop cleanly on
// shutdown. Expired rows are excluded from reports even between sweeps.
func (s *Store) RunUsageRetention(ctx context.Context) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		work, cancel := context.WithTimeout(ctx, 30*time.Second)
		err := s.pruneUsage(work)
		cancel()
		if err != nil && ctx.Err() == nil {
			slog.Warn("Usage retention cleanup failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
