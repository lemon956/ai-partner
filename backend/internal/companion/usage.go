package companion

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"time"
)

type UsagePrice struct {
	RateDetails
	ModelID   string  `json:"model_id"`
	Currency  string  `json:"currency"`
	Input     float64 `json:"input_per_million"`
	Output    float64 `json:"output_per_million"`
	Cached    float64 `json:"cached_per_million"`
	Unit      string  `json:"unit,omitempty"`
	UnitPrice float64 `json:"unit_price"`
}
type UsageLimit struct {
	ID       string  `json:"id"`
	Period   string  `json:"period"`
	Scope    string  `json:"scope"`
	Target   string  `json:"target"`
	Tokens   int64   `json:"tokens"`
	Cost     float64 `json:"cost"`
	Currency string  `json:"currency"`
}
type UsagePolicy struct {
	Prices []UsagePrice      `json:"-"`
	Legacy []json.RawMessage `json:"prices,omitempty"`
	quotes []quote
	Limits []UsageLimit `json:"limits"`
}

func (v UsagePolicy) Validate() error {
	if len(v.Legacy) > 0 {
		return errors.New("不支持手动定价，请在模型库选择官方计费来源")
	}
	if len(v.Prices) > 200 || len(v.Limits) > 100 {
		return errors.New("费用规则过多")
	}
	models := map[string]bool{}
	for _, p := range v.Prices {
		if !profileIDPattern.MatchString(p.ModelID) || models[p.ModelID] || !validCurrency(p.Currency) {
			return errors.New("价格需要唯一模型ID和三位大写币种")
		}
		models[p.ModelID] = true
		for _, n := range []float64{p.Input, p.Output, p.Cached, p.UnitPrice} {
			if math.IsNaN(n) || math.IsInf(n, 0) || n < 0 || n > 1e9 {
				return errors.New("价格必须是有限非负数")
			}
		}
		if p.Unit != "" && p.Unit != "characters" && p.Unit != "audio_seconds" && p.Unit != "images" && p.Unit != "requests" {
			return errors.New("计费单位无效")
		}
	}
	ids := map[string]bool{}
	for _, l := range v.Limits {
		if !profileIDPattern.MatchString(l.ID) || ids[l.ID] || (l.Period != "day" && l.Period != "month") || (l.Scope != "all" && l.Scope != "model" && l.Scope != "provider") || l.Tokens < 0 || l.Cost < 0 || math.IsNaN(l.Cost) || math.IsInf(l.Cost, 0) || (l.Tokens == 0 && l.Cost == 0) || (l.Cost > 0 && !validCurrency(l.Currency)) || (l.Scope != "all" && !profileIDPattern.MatchString(l.Target)) {
			return errors.New("费用阈值需要唯一ID、周期、范围及正数Token或费用阈值")
		}
		ids[l.ID] = true
	}
	return nil
}
func validCurrency(v string) bool {
	return len(v) == 3 && v[0] >= 'A' && v[0] <= 'Z' && v[1] >= 'A' && v[1] <= 'Z' && v[2] >= 'A' && v[2] <= 'Z'
}

type usageContextKey struct{}
type usageUnitsKey struct{}

func usageUnits(ctx context.Context, units map[string]float64) context.Context {
	existing, _ := ctx.Value(usageUnitsKey{}).(map[string]float64)
	merged := make(map[string]float64, len(existing)+len(units))
	for k, v := range existing {
		merged[k] = v
	}
	for k, v := range units {
		merged[k] = v
	}
	return context.WithValue(ctx, usageUnitsKey{}, merged)
}
func usageConversation(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, usageContextKey{}, id)
}

// UsageRecord 描述一次实际调用，业务用途、供应商、模型与会话是不同的统计维度。
type UsageRecord struct {
	pendingRates    []UsagePrice
	pricingResolved bool
	operation       string
	receipt         *float64
	ID              string             `json:"id"`
	ConversationID  string             `json:"conversation_id"`
	Purpose         string             `json:"purpose"`
	ModelID         string             `json:"model_id"`
	Model           string             `json:"model"`
	EndpointID      string             `json:"endpoint_id"`
	Provider        string             `json:"provider"`
	StartedAt       time.Time          `json:"started_at"`
	DurationMS      int64              `json:"duration_ms"`
	Status          string             `json:"status"`
	Input           *int64             `json:"input_tokens"`
	Output          *int64             `json:"output_tokens"`
	Cached          *int64             `json:"cached_tokens"`
	Total           *int64             `json:"total_tokens"`
	Units           map[string]float64 `json:"units"`
	Currency        string             `json:"currency"`
	Cost            *float64           `json:"estimated_cost"`
	Price           *UsagePrice        `json:"price_snapshot,omitempty"`
}
type usageMeter struct {
	recognition bool
	async       bool
	span        *agentSpan
	policy      UsagePolicy
	provider    *CompatibleProvider
	ctx         context.Context
	record      UsageRecord
	err         error
}

// 在调用开始时关联当前用途和链路，后续流式响应可以持续补充计费所需的数据。
func (p *CompatibleProvider) meter(ctx context.Context, profile Profile) *usageMeter {
	id, _ := ctx.Value(usageContextKey{}).(string)
	role := profile.purpose
	if role == "" {
		role = "diagnostic"
	}
	supplier := profile.EndpointID
	if supplier == "" {
		supplier = profile.Adapter
	}
	units := map[string]float64{"requests": 1}
	if extra, ok := ctx.Value(usageUnitsKey{}).(map[string]float64); ok {
		for k, v := range extra {
			units[k] = v
		}
	}
	policy := UsagePolicy{}
	if p.UsagePolicy != nil {
		policy = p.UsagePolicy(ctx)
		policy.Prices = append([]UsagePrice(nil), policy.Prices...)
	}
	_, span := beginAgentSpan(ctx, "model")
	recognition := profile.resolvedOperation != nil && profile.resolvedOperation.Capability == "stt"
	return &usageMeter{recognition: recognition, span: span, policy: policy, provider: p, ctx: ctx, record: UsageRecord{operation: profile.operationID, ID: identifier(), ConversationID: id, Purpose: role, ModelID: profile.ID, Model: profile.Model, EndpointID: profile.EndpointID, Provider: supplier, StartedAt: time.Now(), Units: units}}
}

// 从各供应商的返回格式读取用量，区分图片数量、语音时长和文本 Token 等不同计量单位。
func (m *usageMeter) observe(raw []byte) {
	// Count image outputs for normal generation and diagnostics, never embedding rows.
	var imageResult struct {
		Data []struct {
			B64 string `json:"b64_json"`
			URL string `json:"url"`
		} `json:"data"`
	}
	if json.Unmarshal(raw, &imageResult) == nil {
		n := 0
		for _, image := range imageResult.Data {
			if image.B64 != "" || image.URL != "" {
				n++
			}
		}
		if n > 0 {
			m.record.Units["images"] = float64(n)
		}
	}
	var frame struct {
		Usage json.RawMessage `json:"usage"`
		Info  struct {
			Duration float64 `json:"duration"`
		} `json:"audio_info"`
		Gemini *struct {
			Input    *int64 `json:"promptTokenCount"`
			Output   *int64 `json:"candidatesTokenCount"`
			Thinking int64  `json:"thoughtsTokenCount"`
			Cached   *int64 `json:"cachedContentTokenCount"`
		} `json:"usageMetadata"`
	}
	if json.Unmarshal(raw, &frame) != nil {
		return
	}
	if frame.Info.Duration > 0 && frame.Info.Duration <= 24*3600*1000 {
		m.record.Units["audio_seconds"] = frame.Info.Duration / 1000
		m.record.Units["provider_audio_seconds"] = frame.Info.Duration / 1000
	}
	if v := frame.Gemini; v != nil && len(frame.Usage) == 0 {
		if v.Output != nil {
			*v.Output += v.Thinking
		}
		frame.Usage = mustJSON(map[string]any{"input_tokens": v.Input, "output_tokens": v.Output, "prompt_cache_hit_tokens": v.Cached})
	}
	if len(frame.Usage) == 0 || string(frame.Usage) == "null" {
		return
	}
	// 录音可能通过远程地址提交，本地没有文件字节时仍可从供应商回执取得计费时长。
	// A transcription receipt can specify billable seconds even for a URL
	// input whose bytes never passed through this server.
	if m.recognition {
		var u struct {
			Type    string  `json:"type"`
			Seconds float64 `json:"seconds"`
		}
		if json.Unmarshal(frame.Usage, &u) == nil && u.Type == "duration" && u.Seconds > 0 && u.Seconds <= 86400 {
			m.record.Units["audio_seconds"] = u.Seconds
			m.record.Units["provider_audio_seconds"] = u.Seconds
		}
	}
	if m.record.Model == "doubao-seed-audio-1-5-261128" {
		var u struct {
			Duration float64 `json:"duration_ms"`
		}
		if json.Unmarshal(frame.Usage, &u) == nil && u.Duration > 0 && u.Duration <= 86400000 {
			m.record.Units["generated_audio_seconds"] = u.Duration / 1000
		}
	}
	var v struct {
		Hit        *int64 `json:"prompt_cache_hit_tokens"`
		CacheRead  *int64 `json:"cache_read_input_tokens"`
		CacheWrite *int64 `json:"cache_creation_input_tokens"`
		Creation   struct {
			Hour *int64 `json:"ephemeral_1h_input_tokens"`
		} `json:"cache_creation"`
		Cost          *float64 `json:"cost"`
		Prompt        *int64   `json:"prompt_tokens"`
		Input         *int64   `json:"input_tokens"`
		Completion    *int64   `json:"completion_tokens"`
		Output        *int64   `json:"output_tokens"`
		Total         *int64   `json:"total_tokens"`
		PromptDetails struct {
			Cached *int64 `json:"cached_tokens"`
		} `json:"prompt_tokens_details"`
		InputDetails struct {
			Cached *int64 `json:"cached_tokens"`
		} `json:"input_tokens_details"`
	}
	if json.Unmarshal(frame.Usage, &v) != nil {
		return
	}
	input, output, cached := v.Prompt, v.Completion, v.PromptDetails.Cached
	if input == nil {
		input = v.Input
	}
	if output == nil {
		output = v.Output
	}
	if cached == nil {
		cached = v.InputDetails.Cached
	}
	if cached == nil {
		cached = v.Hit
	}
	if v.Cost != nil && *v.Cost >= 0 && *v.Cost <= 1e9 {
		m.record.receipt = v.Cost
	}
	for _, n := range []*int64{input, output, cached, v.Total, v.CacheRead, v.CacheWrite, v.Creation.Hour} {
		if n != nil && (*n < 0 || *n > 1e12) {
			return
		}
	}
	if v.Prompt == nil && input != nil && (v.CacheRead != nil || v.CacheWrite != nil) {
		if v.CacheRead != nil {
			cached = v.CacheRead
			*input += *cached
		}
		if v.CacheWrite != nil {
			*input += *v.CacheWrite
			m.record.Units["cache_write"] = float64(*v.CacheWrite)
			if v.Creation.Hour != nil {
				m.record.Units["cache_write_hour"] = float64(*v.Creation.Hour)
			}
		}
	}
	if cached != nil && (input == nil || *cached > *input) {
		return
	}
	if input != nil {
		m.record.Input = input
	}
	if output != nil {
		m.record.Output = output
	}
	if cached != nil {
		m.record.Cached = cached
	}
	if v.Total != nil {
		m.record.Total = v.Total
	}
	if m.record.Input != nil && m.record.Output != nil {
		n := *m.record.Input + *m.record.Output
		m.record.Total = &n
	}
}

// 若计量还依赖正在生成的媒体，则延后保存，等拿到实际文件信息后再结算。
func (m *usageMeter) finish() {
	if capture, ok := m.ctx.Value(mediaCaptureKey{}).(*mediaCapture); ok && capture.hold(m) {
		return
	}
	m.persist()
}
func (m *usageMeter) normalizeAudioUnits() {
	if m.record.Model == "doubao-seed-audio-1-5-261128" && m.record.Units["generated_audio_seconds"] == 0 && m.record.Units["audio_output_seconds"] > 0 {
		m.record.Units["generated_audio_seconds"] = m.record.Units["audio_output_seconds"]
		m.record.Units["duration_from_file"] = 1
	}
	if seconds := m.record.Units["audio_seconds"]; seconds > 0 {
		if _, ok := m.record.Units["audio_input_seconds"]; !ok && m.record.Units["provider_audio_seconds"] == 0 {
			m.record.Units["audio_input_seconds"] = seconds
		}
	}
}

// 汇总调用耗时、结束状态和各类用量。调用成功与能否计算出金额分别判断。
func (m *usageMeter) persist() {
	m.normalizeAudioUnits()
	if m.provider.RecordUsage == nil && m.span == nil {
		return
	}
	m.record.DurationMS = time.Since(m.record.StartedAt).Milliseconds()
	m.record.Status = "completed"
	if m.err != nil {
		m.record.Status = "failed"
		if errors.Is(m.err, context.Canceled) || m.ctx.Err() != nil {
			m.record.Status = "interrupted"
		}
	}
	if m.async && m.err == nil {
		m.deferTaskCost()
	} else {
		calculateUsageCost(&m.record, m.policy)
	}
	m.record.pricingResolved = true
	if m.span != nil {
		r := m.record
		f := spanFields{"usage_id": r.ID, "purpose": r.Purpose, "model_id": r.ModelID, "provider": r.Provider, "units": r.Units}
		if publicModelID.MatchString(r.Model) {
			f["model"] = r.Model
		}
		if r.Input != nil {
			f["input_tokens"] = *r.Input
		}
		if r.Output != nil {
			f["output_tokens"] = *r.Output
		}
		if r.Cached != nil {
			f["cached_tokens"] = *r.Cached
		}
		if r.Total != nil {
			f["tokens"] = *r.Total
		} else if r.Input != nil && r.Output != nil {
			f["tokens"] = *r.Input + *r.Output
		}
		if r.Cost != nil {
			f["cost"] = *r.Cost
			f["currency"] = r.Currency
		}
		m.span.finish(m.err, f)
	}
	if m.provider.RecordUsage != nil {
		m.provider.RecordUsage(m.ctx, m.record)
	}
}

// 按本次调用对应的计价策略保存单价快照，后续价格更新不应重算旧调用。
func calculateUsageCost(r *UsageRecord, policy UsagePolicy) {
	if policy.quotes != nil {
		settleQuote(r, policy.quotes)
		return
	}
	for _, p := range policy.Prices {
		if p.ModelID != r.ModelID {
			continue
		}
		price := p
		r.Price = &price
		r.Currency = p.Currency
		if p.Unit != "" {
			if units, ok := r.Units[p.Unit]; ok {
				n := units * p.UnitPrice
				r.Cost = &n
			}
			return
		}
		if r.Input == nil {
			return
		}
		if r.Output == nil && r.Purpose != "embedding" && r.Purpose != "rerank" {
			return
		}
		cached, output := int64(0), int64(0)
		if r.Cached != nil {
			cached = *r.Cached
		}
		if r.Output != nil {
			output = *r.Output
		}
		n := (float64(*r.Input-cached)*p.Input + float64(cached)*p.Cached + float64(output)*p.Output) / 1e6
		r.Cost = &n
		return
	}
}
func (s *Store) recordUsage(manager *ConfigManager) func(context.Context, UsageRecord) {
	return func(parent context.Context, r UsageRecord) {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), 3*time.Second)
		defer cancel()
		var err error
		if !r.pricingResolved {
			settings, e := s.EffectiveSettings(ctx, manager)
			if e == nil {
				calculateUsageCost(&r, settings.Usage)
			}
		}
		units, _ := json.Marshal(r.Units)
		price, _ := json.Marshal(r.Price)
		if r.Status == "submitted" {
			price = mustJSON(pendingUsagePrice{r.Price, r.pendingRates})
		}
		_, err = s.db.ExecContext(ctx, `INSERT INTO model_usage(id,conversation_id,purpose,model_id,model,endpoint_id,provider,started_at,duration_ms,status,input_tokens,output_tokens,cached_tokens,total_tokens,units,currency,estimated_cost,price_snapshot) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18) ON CONFLICT(id) DO NOTHING`, r.ID, r.ConversationID, r.Purpose, r.ModelID, r.Model, r.EndpointID, r.Provider, r.StartedAt, r.DurationMS, r.Status, r.Input, r.Output, r.Cached, r.Total, string(units), r.Currency, r.Cost, string(price))
		if err != nil {
			slog.Error("Usage record could not be saved")
		}
	}
}

type UsageGroup struct {
	UnknownInput  int64   `json:"unknown_input"`
	UnknownOutput int64   `json:"unknown_output"`
	UnknownCached int64   `json:"unknown_cached"`
	Key           string  `json:"key"`
	Currency      string  `json:"currency"`
	Requests      int64   `json:"requests"`
	Failed        int64   `json:"failed"`
	Input         int64   `json:"input_tokens"`
	Output        int64   `json:"output_tokens"`
	Cached        int64   `json:"cached_tokens"`
	Total         int64   `json:"total_tokens"`
	UnknownTokens int64   `json:"unknown_tokens"`
	UnknownCost   int64   `json:"unknown_cost"`
	Cost          float64 `json:"estimated_cost"`
}

// 先确定查询时间和过滤范围，再按用户选择的维度分组，保证概览与明细使用同一批记录。
func (s *Server) usageReport(w http.ResponseWriter, r *http.Request) error {
	at := s.Store.clockNow()
	from := at.AddDate(0, -1, 0)
	to := at.Add(time.Minute)
	for key, target := range map[string]*time.Time{"from": &from, "to": &to} {
		if v := r.URL.Query().Get(key); v != "" {
			parsed, e := time.Parse(time.RFC3339, v)
			if e != nil {
				return httpError{422, "统计时间须使用带时区的RFC3339"}
			}
			*target = parsed
		}
	}
	if from.Before(at.Add(-usageRetention)) {
		from = at.Add(-usageRetention)
	}
	if !to.After(from) || to.Sub(from) > usageRetention+time.Minute {
		return httpError{422, fmt.Sprintf("仅保留最近 %d 天的用量记录", usageRetentionDays)}
	}
	group := r.URL.Query().Get("group")
	columns := map[string]string{"model": "model_id", "provider": "provider", "conversation": "COALESCE(c.chat_root,conversation_id)", "purpose": "purpose", "day": "to_char(started_at AT TIME ZONE $6,'YYYY-MM-DD')"}
	column, ok := columns[group]
	if !ok {
		return httpError{422, "统计维度无效"}
	}
	settings, err := s.currentSettings(r.Context())
	if err != nil {
		return err
	}
	// 总金额独立按币种聚合，不受明细最多显示多少行的限制，也不跨币种直接相加。
	// Every report includes currency-separated totals independent of the group row limit.
	filter := ` FROM model_usage u LEFT JOIN conversations c ON c.id=u.conversation_id WHERE started_at >= $1 AND started_at < $2 AND ($3='' OR model_id=$3) AND ($4='' OR provider=$4) AND ($5='' OR COALESCE(c.chat_root,conversation_id)=$5) AND ($6<>'' OR true)`
	args := []any{from, to, r.URL.Query().Get("model_id"), r.URL.Query().Get("provider"), r.URL.Query().Get("conversation_id"), settings.Tools.Timezone}
	aggregate := `,currency,count(*),count(*) FILTER(WHERE status NOT IN ('completed','submitted')),COALESCE(sum(input_tokens),0),COALESCE(sum(output_tokens),0),COALESCE(sum(cached_tokens),0),COALESCE(sum(total_tokens),0),count(*) FILTER(WHERE total_tokens IS NULL),count(*) FILTER(WHERE estimated_cost IS NULL),COALESCE(sum(estimated_cost),0),count(*) FILTER(WHERE input_tokens IS NULL),count(*) FILTER(WHERE output_tokens IS NULL),count(*) FILTER(WHERE cached_tokens IS NULL)`
	query := func(expr string, limit string) ([]UsageGroup, error) {
		rows, e := s.Store.db.QueryContext(r.Context(), `SELECT `+expr+aggregate+filter+` GROUP BY 1,2 ORDER BY count(*) DESC`+limit, args...)
		if e != nil {
			return nil, e
		}
		defer rows.Close()
		out := []UsageGroup{}
		for rows.Next() {
			var v UsageGroup
			if e = rows.Scan(&v.Key, &v.Currency, &v.Requests, &v.Failed, &v.Input, &v.Output, &v.Cached, &v.Total, &v.UnknownTokens, &v.UnknownCost, &v.Cost, &v.UnknownInput, &v.UnknownOutput, &v.UnknownCached); e != nil {
				return nil, e
			}
			out = append(out, v)
		}
		return out, rows.Err()
	}
	groups, err := query(column, " LIMIT 1000")
	if err != nil {
		return err
	}
	totals, err := query("'all'", "")
	if err != nil {
		return err
	}
	calls := []UsageRecord{}
	rows, err := s.Store.db.QueryContext(r.Context(), `SELECT u.id,COALESCE(c.chat_root,conversation_id),purpose,model_id,model,endpoint_id,provider,started_at,duration_ms,status,input_tokens,output_tokens,cached_tokens,total_tokens,units,currency,estimated_cost,price_snapshot`+filter+` ORDER BY started_at DESC LIMIT 100`, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var v UsageRecord
		var raw, snapshot []byte
		if err = rows.Scan(&v.ID, &v.ConversationID, &v.Purpose, &v.ModelID, &v.Model, &v.EndpointID, &v.Provider, &v.StartedAt, &v.DurationMS, &v.Status, &v.Input, &v.Output, &v.Cached, &v.Total, &raw, &v.Currency, &v.Cost, &snapshot); err != nil {
			return err
		}
		_ = json.Unmarshal(raw, &v.Units)
		_ = json.Unmarshal(snapshot, &v.Price)
		calls = append(calls, v)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	writeJSON(w, 200, map[string]any{"from": from, "to": to, "retention_days": usageRetentionDays, "timezone": settings.Tools.Timezone, "groups": groups, "totals": totals, "calls": calls, "group_limit": 1000, "call_limit": 100, "allowances": settings.Usage.allowances()})
	return nil
}

func freeNotificationChannels(settings ToolSettings) []string {
	channels := []string{"in_app"}
	if settings.Notifications.PushPublicKey != "" {
		channels = append(channels, "web_push")
	}
	return channels
}
func periodStart(at time.Time, period, zone string) time.Time {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		loc = time.UTC
	}
	v := at.In(loc)
	day := v.Day()
	if period == "month" {
		day = 1
	}
	return time.Date(v.Year(), v.Month(), day, 0, 0, 0, 0, loc)
}

// 按预算周期与阈值检查累计用量，达到条件后生成可投递的系统通知。
func (s *Store) checkUsageLimits(ctx context.Context, settings Settings, at time.Time) error {
	for _, l := range settings.Usage.Limits {
		start := periodStart(at, l.Period, settings.Tools.Timezone)
		var tokens int64
		var cost float64
		err := s.db.QueryRowContext(ctx, `SELECT COALESCE(sum(total_tokens),0),COALESCE(sum(COALESCE((price_snapshot->>'gross')::double precision,estimated_cost)) FILTER(WHERE currency=$5),0) FROM model_usage WHERE started_at >= $1 AND started_at <= $2 AND ($3='all' OR ($3='model' AND model_id=$4) OR ($3='provider' AND provider=$4))`, start, at, l.Scope, l.Target, l.Currency).Scan(&tokens, &cost)
		if err != nil {
			return err
		}
		if (l.Tokens <= 0 || tokens < l.Tokens) && (l.Cost <= 0 || cost < l.Cost) {
			continue
		}
		key := "usage-limit:" + l.ID + ":" + stamp(start)
		scope := "全部调用"
		if l.Scope != "all" {
			scope = l.Target
			for _, p := range settings.Profiles {
				if l.Scope == "model" && p.ID == l.Target {
					scope = p.Name
				}
			}
			for _, e := range settings.Endpoints {
				if l.Scope == "provider" && e.ID == l.Target {
					scope = e.Name
				}
			}
		}
		period := "本月"
		if l.Period == "day" {
			period = "今天"
		}
		body := fmt.Sprintf("规则 %s · %s · %s：已知 Token %d", l.ID, period, scope, tokens)
		if l.Cost > 0 {
			body += fmt.Sprintf("，已知估算费用 %s %.6f", l.Currency, cost)
		}
		body += "。已达到提醒阈值；缺失的用量与费用不计入已知统计。实际费用以供应商账单为准。"
		if err = s.queueSystemNotice(ctx, key, "用量与费用提醒", body, "", "", at, settings.Tools); err != nil {
			return err
		}
	}
	return nil
}
func (s *Store) queueSystemNotice(ctx context.Context, key, title, body, conversationID, eventID string, at time.Time, settings ToolSettings) error {
	return s.transaction(ctx, func(tx *sql.Tx) error {
		id := identifier()
		var event any
		if eventID != "" {
			event = eventID
		}
		origin := "budget"
		if eventID != "" {
			origin = "followup"
		}
		scheduleValue := Schedule{Frequency: "once", At: stamp(at)}
		if eventID != "" {
			var date, sent sql.NullTime
			var state, memoryState string
			var enabled bool
			if err := tx.QueryRowContext(ctx, "SELECT e.occurred_at,e.status,(e.followup_enabled AND m.scope='personal' AND NOT m.sensitive AND m.use_policy='normal'),e.followup_sent_at,m.status FROM life_events e JOIN memories m ON m.id=e.id WHERE e.id=$1 FOR UPDATE OF e,m", eventID).Scan(&date, &state, &enabled, &sent, &memoryState); err != nil {
				return err
			}
			if state != "open" || !enabled || sent.Valid || memoryState != "active" {
				return nil
			}
			if date.Valid {
				scheduleValue.Anchor = stamp(date.Time)
			}
		}
		schedule, _ := json.Marshal(scheduleValue)
		channels, _ := json.Marshal(freeNotificationChannels(settings))
		err := tx.QueryRowContext(ctx, `INSERT INTO reminders(id,title,body,timezone,schedule,channels,next_run_at,status,idempotency_key,origin,life_event_id) VALUES($1,$2,$3,$4,$5,$6,NULL,'completed',$7,$8,$9) ON CONFLICT(idempotency_key) DO NOTHING RETURNING id`, id, title, body, settings.Timezone, string(schedule), string(channels), key, origin, event).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		reminder := Reminder{ID: id, ReminderInput: ReminderInput{Title: title, Body: body, Version: 1, Channels: freeNotificationChannels(settings)}}
		if err = queueOccurrence(ctx, tx, reminder, at, "sent", at); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `UPDATE notifications SET conversation_id=$2 WHERE reminder_id=$1`, id, conversationID)
		return err
	})
}
