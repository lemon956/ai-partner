package companion

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"unicode/utf8"
)

type taskMetricsKey struct{}

// Preserve only the public rate card for this specific operation. Polls,
// retries and callbacks never create another request or load a newer tariff.
type pendingUsagePrice struct {
	*UsagePrice
	Rates []UsagePrice `json:"pending_rates,omitempty"`
}

// 异步任务提交时可能还没有输出时长，暂存本次使用的价格依据，完成后再计算金额。
func (m *usageMeter) deferTaskCost() {
	r := &m.record
	r.Status = "submitted"
	r.Price = &UsagePrice{ModelID: r.ModelID, RateDetails: RateDetails{Operation: r.operation, Reason: "等待异步任务返回最终用量"}}
	for _, q := range m.policy.quotes {
		if q.ModelID != r.ModelID || q.Model != r.Model || q.Endpoint != r.EndpointID || q.Operation != "" && q.Operation != r.operation {
			continue
		}
		r.Price.Source, r.Price.Listing, r.Price.Link = q.Source, q.Listing, q.Link
		r.pendingRates = q.Rates
		break
	}
}

func jobInputUnits(v Profile, in ModelJobInput) map[string]float64 {
	units := audioMeasurement(in.Audio, true)
	if v.resolvedOperation == nil {
		return units
	}
	op := v.resolvedOperation
	if op.Capability == "image" || op.Capability == "video" {
		units["input_images"] = 0
	}
	measurePictures(units, in.Images, true)
	if op.Capability == "tts" {
		units["characters"] = float64(utf8.RuneCountInString(in.Text))
	} else if in.Text != "" {
		units["input_characters"] = float64(utf8.RuneCountInString(in.Text))
	}
	for _, msg := range in.Messages {
		units["input_characters"] += float64(utf8.RuneCountInString(msg.Content))
		measurePictures(units, msg.Images, true)
	}
	if op.Capability == "video" {
		videoParameters(units, "requested_video_", op.Parameters.Extra)
	}
	return units
}

// Only accept known numerical fields. Requested settings are distinct from
// the response and the metadata of the file that was actually delivered.
func videoParameters(u map[string]float64, prefix string, src map[string]any) {
	for _, k := range []string{"duration", "fps", "framespersecond", "width", "height", "resolution"} {
		v, ok := src[k]
		if !ok {
			continue
		}
		var n float64
		switch x := v.(type) {
		case float64:
			n = x
		case int:
			n = float64(x)
		case string:
			n, _ = strconv.ParseFloat(strings.TrimSuffix(strings.ToLower(x), "p"), 64)
		}
		switch k {
		case "duration":
			k = "seconds"
		case "framespersecond":
			k = "fps"
		}
		if n > 0 && n <= 86400 {
			u[prefix+k] = n
		}
	}
	if v, ok := src["generate_audio"].(bool); ok {
		u[prefix+"has_audio"] = 0
		if v {
			u[prefix+"has_audio"] = 1
		}
	}
}

func jobOutputUsage(v Profile, update JobUpdate) UsageRecord {
	u := audioMeasurement(update.Output.Audio, false)
	measurePictures(u, update.Output.Images, false)
	if update.Output.VideoURL != "" {
		u["videos"] = 1
	}
	if update.Output.Text != "" {
		u["output_characters"] = float64(utf8.RuneCountInString(update.Output.Text))
	}
	for k, n := range update.mediaUnits {
		u[k] = n
	}
	meter := usageMeter{recognition: v.resolvedOperation != nil && v.resolvedOperation.Capability == "stt", record: UsageRecord{Model: v.Model, Units: u}}
	if len(update.Usage) > 0 && json.Valid(update.Usage) {
		meter.observe(mustJSON(map[string]any{"usage": update.Usage}))
	}
	meter.normalizeAudioUnits()
	return meter.record
}

// 合并任务最终状态、输出测量和原始输入用量，更新与提交请求对应的计费记录。
func finishTaskUsage(ctx context.Context, tx *sql.Tx, id, state string, metrics UsageRecord) error {
	var r UsageRecord
	var snapshot, raw []byte
	err := tx.QueryRowContext(ctx, `SELECT purpose,model_id,model,endpoint_id,started_at,units,price_snapshot FROM model_usage WHERE id=$1 AND status='submitted' FOR UPDATE`, id).Scan(&r.Purpose, &r.ModelID, &r.Model, &r.EndpointID, &r.StartedAt, &raw, &snapshot)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var frozen pendingUsagePrice
	if err = json.Unmarshal(snapshot, &frozen); err != nil {
		return err
	}
	if err = json.Unmarshal(raw, &r.Units); err != nil {
		return err
	}
	if r.Units == nil {
		r.Units = map[string]float64{}
	}
	for k, n := range metrics.Units {
		r.Units[k] = n
	}
	r.Input, r.Output, r.Cached, r.Total, r.receipt = metrics.Input, metrics.Output, metrics.Cached, metrics.Total, metrics.receipt
	if frozen.UsagePrice == nil {
		frozen.UsagePrice = &UsagePrice{ModelID: r.ModelID}
	}
	r.operation = frozen.Operation
	r.Status = "completed"
	if state == "succeeded" {
		q := quote{ModelID: r.ModelID, Model: r.Model, Operation: r.operation, Endpoint: r.EndpointID, Rates: frozen.Rates, Source: frozen.Source, Listing: frozen.Listing, Link: frozen.Link}
		if len(q.Rates) == 0 {
			q.Hint = "提交任务时没有可用报价"
		}
		settleQuote(&r, []quote{q})
	} else {
		r.Status = "failed"
		if state == "canceled" {
			r.Status = "interrupted"
		}
		r.Price = frozen.UsagePrice
		r.Price.Reason = "任务未完成，实际扣费需核对供应商账单"
	}
	_, err = tx.ExecContext(ctx, `UPDATE model_usage SET status=$2,units=$3,price_snapshot=$4,input_tokens=$5,output_tokens=$6,cached_tokens=$7,total_tokens=$8,currency=$9,estimated_cost=$10 WHERE id=$1`,
		id, r.Status, string(mustJSON(r.Units)), string(mustJSON(r.Price)), r.Input, r.Output, r.Cached, r.Total, r.Currency, r.Cost)
	return err
}

func (s *Store) markFailedUsage(ctx context.Context, id string) {
	_, err := s.db.ExecContext(ctx, `UPDATE model_usage u SET status=CASE WHEN t.state='canceled' THEN 'interrupted' ELSE 'failed' END,
 price_snapshot=(u.price_snapshot-'pending_rates')||'{"reason":"任务未完成，实际扣费需核对供应商账单"}'::jsonb FROM model_tasks t
 WHERE u.id=t.id AND u.id=$1 AND u.status='submitted' AND t.state IN ('failed','canceled','timed_out')`, id)
	if err != nil && ctx.Err() == nil {
		slog.Warn("Task usage status update failed", "error", err)
	}
}

func saveVideoMeasurements(ctx context.Context, db interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, id string, data []byte) error {
	u := map[string]float64{}
	measureVideo(u, "video_", data)
	_, err := db.ExecContext(ctx, "UPDATE model_usage SET units=units || $2::jsonb WHERE id=$1", id, string(mustJSON(u)))
	return err
}
