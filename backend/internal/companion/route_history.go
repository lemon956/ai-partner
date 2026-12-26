package companion

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"
)

// Separate durable observations from the process-local concurrency counter.
// Keep wall-clock deadlines so time spent offline counts towards the cooldown.
// 把路由运行指标转换为可持久化的快照，供服务重启后恢复近期候选表现。
type routeSnapshot struct {
	Failures                  int
	Cooldown                  time.Time
	Latency                   time.Duration
	Count, Samples, Successes uint64
	Start                     time.Time
	Requests                  int
}

// 恢复冷却和延迟等观测值，正在执行的并发数属于旧进程，不能作为当前进程仍在占用的名额。
func (r *routeRuntime) restore(store *Store) {
	if store == nil || store.db == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	rows, err := store.db.QueryContext(ctx, "SELECT state_key,stats,saved_at FROM route_runtime ORDER BY saved_at DESC LIMIT 1024")
	if err != nil {
		slog.Warn("Unable to read saved routing statistics")
		return
	}
	defer rows.Close()
	r.mu.Lock()
	defer r.mu.Unlock()
	for rows.Next() {
		var key string
		var stats []byte
		var at time.Time
		var v routeSnapshot
		if rows.Scan(&key, &stats, &at) != nil || json.Unmarshal(stats, &v) != nil {
			slog.Warn("Skipping invalid routing statistics")
			continue
		}
		if r.states[key] != nil {
			continue
		}
		state := r.state(key)
		*state = routeState{last: at, failures: v.Failures, cooldown: v.Cooldown, latency: v.Latency, count: v.Count,
			samples: v.Samples, successes: v.Successes, start: v.Start, requests: v.Requests}
	}
	if rows.Err() != nil {
		slog.Warn("Incomplete routing statistics")
	}
}

// Save only the group and members touched by a real call. No database work under
// the selection mutex. Capture after acquiring the writer lock so older requests
// cannot overwrite newer observations.
// 在检查点保存当前运行数据，避免重启后所有候选都从缺少观测的状态开始。
func (r *routeRuntime) checkpoint(store *Store, keys []string) {
	if store == nil || store.db == nil {
		return
	}
	r.writer.Lock()
	defer r.writer.Unlock()
	snapshots := make(map[string]routeSnapshot, len(keys))
	r.mu.Lock()
	for _, key := range keys {
		if s := r.states[key]; s != nil {
			snapshots[key] = routeSnapshot{Failures: s.failures, Cooldown: s.cooldown, Latency: s.latency, Count: s.count, Samples: s.samples, Successes: s.successes, Start: s.start, Requests: s.requests}
		}
	}
	r.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_, err := store.db.ExecContext(ctx, `INSERT INTO route_runtime(state_key,stats)
  SELECT key,value FROM jsonb_each($1::jsonb) ORDER BY key
  ON CONFLICT(state_key) DO UPDATE SET stats=EXCLUDED.stats,saved_at=now()`, string(mustJSON(snapshots)))
	if err != nil {
		slog.Warn("Unable to save routing statistics")
	}
}
