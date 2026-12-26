package companion

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// A shared directory is an opt-in fallback for missing public list prices.
// No model name, account, key or inference URL is sent to the directory.
var communityIDs = map[string]string{"openai": "openai", "claude": "anthropic", "gemini": "google", "deepseek": "deepseek", "bailian": "alibaba"}

type directoryProvider struct {
	Models map[string]struct{ Cost map[string]json.RawMessage }
}

// 在一次同步批次中复用社区目录响应，保留来源区别以便区分供应商报价与社区资料。
func (b *pricingBatch) directoryPrice(ctx context.Context, q quote) ([]UsagePrice, error) {
	if b.community == nil && b.directoryErr == nil {
		b.directoryErr = b.fetch(ctx, "https://models.dev/api.json", nil, nil, &b.community)
	}
	if b.directoryErr != nil {
		return nil, b.directoryErr
	}
	cost := b.community[communityIDs[q.Source]].Models[q.Listing].Cost
	p := UsagePrice{Currency: "USD"}
	p.UnknownCache = true
	p.Tier = "Models.dev 社区参考 · 非官方"
	if cost["input"] == nil || cost["output"] == nil {
		return nil, invalidQuote
	}
	for k, raw := range cost {
		var v float64
		if len(raw) == 0 || string(raw) == "null" || json.Unmarshal(raw, &v) != nil || !finitePrice(v) {
			return nil, invalidQuote
		}
		switch k {
		case "input":
			p.Input = v
		case "output":
			p.Output = v
		case "cache_read":
			p.Cached = v
			p.UnknownCache = false
		case "cache_write":
			p.Write = v
		default:
			return nil, invalidQuote
		}
	}
	return []UsagePrice{p}, nil
}

// OpenAI Costs is an organization total. Never assign it to a single call
// or interpret it as credit remaining. Current month is defined in UTC.
// 组织级费用按平台提供的聚合口径读取，不能直接当成某一次模型请求的实际扣款。
func (b *pricingBatch) orgCosts(ctx context.Context, q quote) (*monthlyCost, error) {
	to := b.now.UTC()
	from := time.Date(to.Year(), to.Month(), 1, 0, 0, 0, 0, time.UTC)
	endpoint := fmt.Sprintf("https://api.openai.com/v1/organization/costs?start_time=%d&end_time=%d&bucket_width=1d&limit=31", from.Unix(), to.Unix())
	var response struct {
		More bool `json:"has_more"`
		Data []struct {
			Results []struct {
				Amount struct {
					Currency string
					Value    *float64
				}
			}
		}
	}
	h := http.Header{"Authorization": []string{"Bearer " + q.key}}
	if err := b.fetch(ctx, endpoint, nil, h, &response); err != nil {
		return nil, err
	}
	if response.More || len(response.Data) == 0 {
		return nil, invalidQuote
	}
	result := monthlyCost{Currency: "USD", From: stamp(from), To: stamp(to)}
	for _, bucket := range response.Data {
		for _, row := range bucket.Results {
			if row.Amount.Value == nil || !strings.EqualFold(row.Amount.Currency, "USD") {
				return nil, invalidQuote
			}
			result.Amount += *row.Amount.Value
		}
	}
	return &result, nil
}
