package companion

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"
)

func (s *Server) pricingReport(w http.ResponseWriter, r *http.Request) error {
	cfg, err := s.currentSettings(r.Context())
	if err != nil {
		return err
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, 200, map[string]any{"quotes": cfg.Usage.quotes})
	return nil
}
func (s *Server) refreshPricing(w http.ResponseWriter, r *http.Request) error {
	if err := s.syncPricing(r.Context(), true); err != nil {
		return err
	}
	return s.pricingReport(w, r)
}

// RunPricing 定时更新报价和额度，业务请求使用缓存，避免每次聊天都等待计费平台响应。
func (s *Server) RunPricing(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		_ = s.syncPricing(ctx, false)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

type pricingBatch struct {
	community    map[string]directoryProvider
	directoryErr error
	client       *http.Client
	now          time.Time
	router       map[string][]UsagePrice
	routerErr    error
	ark          map[string]map[string][]UsagePrice
	arkErr       map[string]error
	activations  map[string]arkActivationResult
	listings     map[string][]string
}

// 手动刷新和定时同步共用一把锁，已有批次执行时直接报告忙碌，防止重复请求上游。
func (s *Server) syncPricing(ctx context.Context, manual bool) error {
	if !s.billingSync.TryLock() {
		return httpError{409, "正在同步报价，请稍后刷新"}
	}
	defer s.billingSync.Unlock()
	cfg, err := s.currentSettings(context.WithValue(ctx, billingSyncContext{}, true))
	if err != nil {
		return err
	}
	batch := pricingBatch{now: s.Store.clockNow(), client: &http.Client{
		Timeout: 10 * time.Second, Transport: s.billingTransport,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}, ark: map[string]map[string][]UsagePrice{}, arkErr: map[string]error{}, listings: map[string][]string{}}
	// 先按账号归集方舟需要查询的商品，再批量获取价格，多项能力复用同一报价时只请求一次。
	seen := map[string]bool{}
	for _, q := range cfg.Usage.quotes {
		if q.enabled && q.Source == "ark" && q.priceKey != "" && !seen[q.priceKey] {
			k := q.accountID()
			batch.listings[k] = append(batch.listings[k], q.Listing)
			seen[q.priceKey] = true
		}
	}
	// 根据近期使用情况控制查询频率，新绑定优先查一次，长期未使用的账号降低刷新频率。
	// Dormant accounts do not need 96 balance requests per day. Query
	// once for new bindings, then every 15 min after use or once per day.
	active := map[string]bool{}
	if !manual {
		due := false
		for _, q := range cfg.Usage.quotes {
			if q.enabled && q.balanceKey != "" && q.Balance != nil && !q.Balance.Updated.IsZero() && batch.now.Sub(q.Balance.Attempt) >= 15*time.Minute {
				due = true
				break
			}
		}
		if due {
			rows, e := s.Store.db.QueryContext(ctx, "SELECT DISTINCT endpoint_id FROM model_usage WHERE started_at>=$1", batch.now.Add(-time.Hour))
			if e != nil {
				return e
			}
			used := map[string]bool{}
			for rows.Next() {
				var id string
				if err := rows.Scan(&id); err != nil {
					rows.Close()
					return err
				}
				used[id] = true
			}
			rows.Close()
			if err := rows.Err(); err != nil {
				return err
			}
			for _, q := range cfg.Usage.quotes {
				if used[q.Endpoint] {
					active[q.balanceKey] = true
				}
			}
		}
	}
	seen = map[string]bool{}
	for _, q := range cfg.Usage.quotes {
		if !q.enabled {
			continue
		}
		for _, quota := range []bool{false, true} {
			k, o, period := q.priceKey, q.price, 24*time.Hour
			if quota {
				if q.balanceKey == "" {
					continue
				}
				k, o, period = q.balanceKey, *q.Balance, 15*time.Minute
			}
			if k == "" || seen[k] {
				continue
			}
			seen[k] = true
			if o.Problem != "" {
				period = 15 * time.Minute
			}
			if quota && !active[k] && !o.Updated.IsZero() && o.Problem == "" {
				period = 24 * time.Hour
			}
			if quota && q.Source == "openai" && o.Problem == "" {
				period = 6 * time.Hour
			}
			if !quota {
				for _, p := range o.Rates {
					if until, e := time.Parse(time.RFC3339, p.End); e == nil && !until.After(batch.now) {
						period = 15 * time.Minute
					}
				}
			}
			if !manual && batch.now.Sub(o.Attempt) < period {
				continue
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if quota && q.Source == "openai" {
				var cost *monthlyCost
				cost, err = batch.orgCosts(ctx, q)
				if err == nil {
					o.Cost = cost
				}
			} else if quota {
				var pools []allowance
				pools, err = batch.quotas(ctx, q)
				if err == nil {
					o.Pools = pools
				}
			} else {
				var rates []UsagePrice
				rates, err = batch.rates(ctx, q)
				if err == nil {
					o.Rates = rates
				}
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			o.Attempt = batch.now
			if err != nil {
				o.Problem = err.Error()
			} else {
				o.Updated = batch.now
				o.Problem = ""
			}
			_, err = s.Store.db.ExecContext(ctx, `INSERT INTO provider_pricing(binding,result,checked_at) VALUES($1,$2,$3)
                ON CONFLICT(binding) DO UPDATE SET result=excluded.result,checked_at=excluded.checked_at
                WHERE provider_pricing.checked_at<=excluded.checked_at`, k, string(mustJSON(o)), batch.now)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// Never expose a transport error, an upstream body or an authorization header.
var invalidQuote = errors.New("平台未返回可识别的计费数据")

func (b *pricingBatch) fetch(ctx context.Context, address string, body []byte, headers http.Header, dst any) error {
	method := http.MethodGet
	if body != nil {
		method = http.MethodPost
	}
	req, err := http.NewRequestWithContext(ctx, method, address, bytes.NewReader(body))
	if err != nil {
		return invalidQuote
	}
	if headers != nil {
		req.Header = headers
	}
	res, err := b.client.Do(req)
	if err != nil {
		return errors.New("无法访问官方计费接口")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("计费接口 HTTP %d，请检查权限或稍后重试", res.StatusCode)
	}
	const limit = 16 << 20
	raw, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil || len(raw) > limit || json.Unmarshal(raw, dst) != nil {
		return invalidQuote
	}
	return nil
}

// 按来源选择价格解析方式，统一输出计费档位供后续结算使用。
func (b *pricingBatch) rates(ctx context.Context, q quote) ([]UsagePrice, error) {
	var rates []UsagePrice
	if q.Community {
		return b.directoryPrice(ctx, q)
	}
	switch q.Source {
	case "openrouter":
		if b.router == nil && b.routerErr == nil {
			b.router, b.routerErr = b.routerPrices(ctx)
		}
		if b.routerErr != nil {
			return nil, b.routerErr
		}
		rates = b.router[q.Listing]
	case "ark":
		k := q.accountID()
		if b.ark[k] == nil && b.arkErr[k] == nil {
			b.ark[k], b.arkErr[k] = b.arkPrices(ctx, q, b.listings[k])
		}
		rates = b.ark[k][q.Listing]
		if len(rates) == 0 && q.target.Region == "" {
			item, err := b.activation(ctx, q, q.balanceKey != "")
			if err == nil {
				rates = item.rates(b.now)
			}
			if len(rates) == 0 && b.arkErr[k] == nil && err != nil {
				return nil, fmt.Errorf("价格列表未命中，开通详情查询失败：%w", err)
			}
		}
		if len(rates) == 0 && b.arkErr[k] != nil {
			return nil, b.arkErr[k]
		}
		if len(rates) == 0 {
			if _, found := b.ark[k][q.Listing]; !found {
				return nil, errors.New("方舟价格列表未返回该基础模型，请核对模型计费标识")
			}
			return nil, errors.New("方舟已返回模型，但未匹配到适用的区域、档位或计量单位")
		}
	case "azure", "gcp":
		price, err := b.cloudRate(ctx, q)
		if err != nil {
			return nil, err
		}
		rates = []UsagePrice{price}
	}
	if len(rates) == 0 {
		return nil, errors.New("未匹配官方报价，请核对计费标识、区域或计量单位")
	}
	return rates, nil
}

func finitePrice(v float64) bool { return v >= 0 && v <= 1e9 && !math.IsNaN(v) }
func parsePrice(n json.Number, multiplier float64) (float64, bool) {
	f, err := n.Float64()
	return f * multiplier, err == nil && finitePrice(f*multiplier)
}
func (b *pricingBatch) routerPrices(ctx context.Context) (map[string][]UsagePrice, error) {
	var response struct {
		Data []struct {
			ID      string
			Pricing struct {
				Prompt     json.Number
				Completion json.Number
				Request    json.Number
				CacheRead  json.Number `json:"input_cache_read"`
				CacheWrite json.Number `json:"input_cache_write"`
			}
		}
	}
	if err := b.fetch(ctx, "https://openrouter.ai/api/v1/models", nil, nil, &response); err != nil {
		return nil, err
	}
	out := map[string][]UsagePrice{}
	for _, m := range response.Data {
		input, ok := parsePrice(m.Pricing.Prompt, 1e6)
		output, valid := parsePrice(m.Pricing.Completion, 1e6)
		if !ok || !valid {
			continue
		}
		p := UsagePrice{Currency: "USD", Input: input, Output: output}
		p.Tier = "公开起价 · 实际路由以回执为准"
		p.Cached, ok = parsePrice(m.Pricing.CacheRead, 1e6)
		p.UnknownCache = !ok
		if !ok {
			p.Cached = 0
		}
		if v := m.Pricing.Request; v != "" {
			p.Request, ok = parsePrice(v, 1)
			if !ok {
				continue
			}
		}
		if v := m.Pricing.CacheWrite; v != "" {
			p.Write, ok = parsePrice(v, 1e6)
			if !ok {
				continue
			}
		}
		out[m.ID] = append(out[m.ID], p)
	}
	return out, nil
}

// 额度查询和商品价格查询独立处理，能查到单价并不代表能查到账号剩余免费量。
func (b *pricingBatch) quotas(ctx context.Context, q quote) ([]allowance, error) {
	h := http.Header{"Authorization": []string{"Bearer " + q.key}}
	switch q.Source {
	case "ark":
		return b.arkQuota(ctx, q)
	case "deepseek":
		var ds struct {
			Balances []struct {
				Currency string
				Total    json.Number `json:"total_balance"`
				Grant    json.Number `json:"granted_balance"`
				Paid     json.Number `json:"topped_up_balance"`
			} `json:"balance_infos"`
		}
		if err := b.fetch(ctx, "https://api.deepseek.com/user/balance", nil, h, &ds); err != nil {
			return nil, err
		}
		var pools []allowance
		for _, d := range ds.Balances {
			balance, err := d.Total.Float64()
			if err != nil || !validCurrency(d.Currency) {
				continue
			}
			p := allowance{Label: "账户余额", Unit: d.Currency, Remaining: balance}
			if n, err := d.Grant.Float64(); err == nil {
				p.Grant = &n
			}
			if n, err := d.Paid.Float64(); err == nil {
				p.Paid = &n
			}
			pools = append(pools, p)
		}
		if len(pools) > 0 {
			return pools, nil
		}
	case "openrouter":
		var or struct {
			Data struct {
				Credits *float64 `json:"total_credits"`
				Usage   *float64 `json:"total_usage"`
			}
		}
		if err := b.fetch(ctx, "https://openrouter.ai/api/v1/credits", nil, h, &or); err != nil {
			return nil, err
		}
		if d := or.Data; d.Credits != nil && d.Usage != nil && finitePrice(*d.Credits) && finitePrice(*d.Usage) {
			return []allowance{{Label: "账户余额", Unit: "USD", Total: d.Credits, Used: d.Usage, Remaining: *d.Credits - *d.Usage}}, nil
		}
	}
	return nil, invalidQuote
}
