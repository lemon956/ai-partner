package companion

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

func (q quote) accountID() string {
	return digest(mustJSON([]string{q.Source, q.key, q.access, q.target.Region}))
}

// Volcengine management API Signature V4. The signed destination is fixed,
// independent of any editable inference URL, paths, query or custom headers.
// 使用账号级凭据访问方舟计费接口，区分管理接口签名和普通模型推理认证。
func (b *pricingBatch) arkRequest(ctx context.Context, q quote, action string, payload, reply any) error {
	const host = "ark.cn-beijing.volcengineapi.com"
	const signed = "content-type;host;x-content-sha256;x-date"
	when := b.now.UTC().Format("20060102T150405Z")
	query := "Action=" + action + "&Version=2024-01-01"
	raw := mustJSON(payload)
	hash := digest(raw)
	canonical := "POST\n/\n" + query + "\ncontent-type:application/json\nhost:" + host + "\nx-content-sha256:" + hash + "\nx-date:" + when + "\n\n" + signed + "\n" + hash
	scope := when[:8] + "/cn-beijing/ark/request"
	key := []byte(q.key)
	for _, v := range append(strings.Split(scope, "/"), "HMAC-SHA256\n"+when+"\n"+scope+"\n"+digest([]byte(canonical))) {
		mac := hmac.New(sha256.New, key)
		mac.Write([]byte(v))
		key = mac.Sum(nil)
	}
	header := http.Header{}
	header.Set("Content-Type", "application/json")
	header.Set("X-Date", when)
	header.Set("X-Content-Sha256", hash)
	header.Set("Authorization", "HMAC-SHA256 Credential="+q.access+"/"+scope+", SignedHeaders="+signed+", Signature="+hex.EncodeToString(key))
	return b.fetch(ctx, "https://"+host+"/?"+query, raw, header, reply)
}

type arkGroup struct {
	UsageUnit  string
	Dimensions []struct{ Name, Value string }
	PriceItems []arkPriceItem
}

type arkPriceItem struct {
	Label, PriceUnitCode, DiscountPriceStartTime, DiscountPriceEndTime string
	Type, UnitCode                                                     string // GetModelActivation uses different names and units.
	Price, OriginalPrice                                               *float64
}

func (b *pricingBatch) arkPrices(ctx context.Context, q quote, ids []string) (map[string][]UsagePrice, error) {
	out := map[string][]UsagePrice{}
	for len(ids) > 0 {
		n := min(20, len(ids))
		args := map[string]any{"FoundationModelNames": ids[:n], "Dimensions": []any{map[string]any{"Name": "service_type", "Values": []string{"infer"}}}}
		var reply struct {
			Result struct {
				ModelPrices []struct {
					FoundationModelName string
					PriceGroups         []arkGroup
				}
			}
		}
		if err := b.arkRequest(ctx, q, "ListModelPrices", args, &reply); err != nil {
			return nil, err
		}
		for _, m := range reply.Result.ModelPrices {
			// Distinguish an absent model from one with no usable groups
			// without storing the provider response or account metadata.
			if _, ok := out[m.FoundationModelName]; !ok {
				out[m.FoundationModelName] = nil
			}
			for _, g := range m.PriceGroups {
				if p, ok := g.rate(q.target.Region, b.now); ok {
					out[m.FoundationModelName] = append(out[m.FoundationModelName], p)
				}
			}
		}
		ids = ids[n:]
	}
	return out, nil
}

// Ark deployments commonly append a YYMMDD model version to the foundation name.
var arkVersionSuffix = regexp.MustCompile("-[0-9]{6}$")
var arkBounds = regexp.MustCompile("^(?:([0-9]+[km]?)<)?(输入|输出)(?:<=([0-9]+[km]?))?$")

func arkCount(raw string) (int64, bool) {
	if raw == "" {
		return 0, true
	}
	factor := int64(1)
	if strings.HasSuffix(raw, "k") {
		factor = 1024
		raw = strings.TrimSuffix(raw, "k")
	}
	if strings.HasSuffix(raw, "m") {
		factor = 1024 * 1024
		raw = strings.TrimSuffix(raw, "m")
	}
	n, err := strconv.ParseInt(raw, 10, 32)
	return n * factor, err == nil
}
func parseArkWindow(p *UsagePrice, window string) bool {
	v := strings.NewReplacer(" ", "", "，", ",", "≤", "<=", "tokens", "", "token", "", "且", ",").Replace(strings.ToLower(window))
	seen := map[string]bool{}
	for _, item := range strings.Split(v, ",") {
		m := arkBounds.FindStringSubmatch(item)
		if m == nil || seen[m[2]] {
			return false
		}
		seen[m[2]] = true
		l, ok := arkCount(m[1])
		h, valid := arkCount(m[3])
		if !ok || !valid || h == 0 && l == 0 || h > 0 && h <= l {
			return false
		}
		if m[2] == "输入" {
			p.MinInput = l
			p.MaxInput = h
		} else {
			p.MinOutput = l
			p.MaxOutput = h
		}
	}
	return true
}

// 将平台价格项转换为统一费率，保留计量单位、适用条件和时间窗口。
func (g arkGroup) rate(region string, at time.Time) (UsagePrice, bool) {
	p := UsagePrice{Currency: "CNY"}
	p.Tier = "按量推理"
	p.UnknownCache = true
	for _, d := range g.Dimensions {
		switch d.Name {
		case "window":
			if !parseArkWindow(&p, d.Value) {
				return p, false
			}
			p.Tier = d.Value
		case "service_type":
			if d.Value != "infer" {
				return p, false
			}
		case "region":
			if region != d.Value {
				return p, false
			}
		default:
			return p, false
		}
	}
	seen := map[string]bool{}
	var start, end time.Time
	for _, item := range g.PriceItems {
		label := strings.ToLower(item.Label)
		if label == "" {
			label = strings.ToLower(item.Type)
		}
		switch label {
		case "storage":
			continue // cache residency is billed separately from inference
		case "prompttoken":
			label = "prompt"
		case "completiontoken":
			label = "completion"
		case "cachehittoken", "cachedprompttoken":
			label = "cachehit"
		}
		if seen[label] {
			return p, false
		}
		seen[label] = true
		v := item.Price
		from, to := item.DiscountPriceStartTime, item.DiscountPriceEndTime
		if from != "" || to != "" {
			l, err1 := time.Parse(time.RFC3339, from)
			h, err2 := time.Parse(time.RFC3339, to)
			if from != "" && err1 != nil || to != "" && err2 != nil {
				return p, false
			}
			if at.Before(l) {
				v = item.OriginalPrice
				if end.IsZero() || l.Before(end) {
					end = l
				}
			} else if !h.IsZero() && !at.Before(h) {
				v = item.OriginalPrice
			} else {
				if l.After(start) {
					start = l
				}
				if !h.IsZero() && (end.IsZero() || h.Before(end)) {
					end = h
				}
			}
		}
		if v == nil || !finitePrice(*v) {
			return p, false
		}
		n := *v
		unit := item.PriceUnitCode
		if unit == "" {
			unit = item.UnitCode
		}
		switch strings.ReplaceAll(strings.ToUpper(unit), "TOKENS", "TOKEN") {
		case "CNY_PER_IMAGE", "CNY_PER_PICTURE":
			if len(g.PriceItems) != 1 || label != "toicompletion" {
				return p, false
			}
			p.Unit = "images"
			p.UnitPrice = n
			return p, from == "" && to == ""
		case "NY_PER_MILLION_TOKEN", "CNY_PER_MILLION_TOKEN", "CNY/1MTOKEN", "CNY/1000000TOKEN":
		case "CNY_PER_THOUSAND_TOKEN", "CNY_PER_1K_TOKEN", "CNY/1KTOKEN", "CNY/1000TOKEN":
			n *= 1000
		default:
			return p, false
		}
		if !finitePrice(n) || strings.TrimSuffix(strings.ToLower(g.UsageUnit), "s") != "token" {
			return p, false
		}
		switch label {
		case "prompt":
			p.Input = n
		case "completion":
			p.Output = n
		case "cachehit":
			p.Cached = n
			p.UnknownCache = false
		default:
			return p, false
		}
	}
	if !start.IsZero() {
		p.Start = start.Format(time.RFC3339)
	}
	if !end.IsZero() {
		p.End = end.Format(time.RFC3339)
	}
	p.NoOutput = !seen["completion"]
	return p, seen["prompt"]
}

type arkUsage struct {
	Total, Consumed, Reclaimed *float64
	Type, SyncTime             string
}

type arkActivation struct {
	FoundationModelName       string
	InitialInferenceFreeUsage *arkUsage
	FreeResourcePackItems     []arkUsage
	// A new or malformed charging schema must not break quota reads.
	ChargeItems, MultiChargeItems json.RawMessage
}
type arkActivationResult struct {
	item arkActivation
	err  error
}

// 查询实际开通状态，为判断账号是否具备对应额度提供依据。
func (b *pricingBatch) activation(ctx context.Context, q quote, withQuota bool) (arkActivation, error) {
	if b.activations == nil {
		b.activations = map[string]arkActivationResult{}
	}
	key := q.accountID() + ":" + strconv.FormatBool(withQuota) + ":" + q.Listing
	if a, ok := b.activations[key]; ok {
		return a.item, a.err
	}
	var resp struct {
		Result struct {
			Item arkActivation
		}
	}
	err := b.arkRequest(ctx, q, "GetModelActivation", map[string]any{"FoundationModelName": q.Listing, "WithFreeUsage": withQuota}, &resp)
	item := resp.Result.Item
	if item.FoundationModelName != "" && item.FoundationModelName != q.Listing {
		err = invalidQuote
	}
	b.activations[key] = arkActivationResult{item, err}
	return item, err
}

// 核对额度所属资源和有效期，避免把其他模型或过期权益算进当前可用量。
func (b *pricingBatch) arkQuota(ctx context.Context, q quote) ([]allowance, error) {
	item, err := b.activation(ctx, q, true)
	if err != nil {
		return nil, err
	}
	var out []allowance
	add := func(label string, v arkUsage) {
		if v.Total == nil || v.Consumed == nil || *v.Total < 0 || *v.Consumed < 0 {
			return
		}
		left := *v.Total - *v.Consumed
		if v.Reclaimed != nil {
			left -= *v.Reclaimed
		}
		a := allowance{Label: label, Unit: "平台单位", Total: v.Total, Used: v.Consumed, Reclaimed: v.Reclaimed, Remaining: max(0, left)}
		if _, err := time.Parse(time.RFC3339, v.SyncTime); err == nil {
			a.Synced = v.SyncTime
		}
		out = append(out, a)
	}
	if item.InitialInferenceFreeUsage != nil {
		add("初始免费额度", *item.InitialInferenceFreeUsage)
	}
	for _, v := range item.FreeResourcePackItems {
		if v.Type == "FreeInference" {
			add("免费资源包", v)
		}
	}
	if len(out) == 0 {
		return nil, errors.New("平台未返回可核实的免费额度")
	}
	return out, nil
}

// MultiChargeItems is a schedule of upper bounds. Never apply the flat
// price to a model with an unrecognised or incomplete tier schedule.
func (a arkActivation) rates(at time.Time) []UsagePrice {
	var tiers []struct {
		Name                                 string
		MaxPromptTokens, MaxCompletionTokens int64
		ChargeItems                          []arkPriceItem
	}
	if len(a.MultiChargeItems) > 0 && json.Unmarshal(a.MultiChargeItems, &tiers) != nil {
		return nil
	}
	convert := func(items []arkPriceItem) (UsagePrice, bool) {
		p, ok := (arkGroup{UsageUnit: "token", PriceItems: items}).rate("", at)
		p.Tier = "开通详情 · 按量推理"
		p.Link = arkActivationLink
		return p, ok
	}
	if len(tiers) == 0 {
		var flat []arkPriceItem
		if json.Unmarshal(a.ChargeItems, &flat) != nil {
			return nil
		}
		if p, ok := convert(flat); ok {
			return []UsagePrice{p}
		}
		return nil
	}
	sort.Slice(tiers, func(i, j int) bool {
		if tiers[i].MaxPromptTokens == tiers[j].MaxPromptTokens {
			return tiers[i].MaxCompletionTokens < tiers[j].MaxCompletionTokens
		}
		return tiers[i].MaxPromptTokens < tiers[j].MaxPromptTokens
	})
	var out []UsagePrice
	for i, t := range tiers {
		p, ok := convert(t.ChargeItems)
		if !ok || t.MaxPromptTokens <= 0 || t.MaxCompletionTokens < 0 {
			return nil
		}
		p.MaxInput, p.MaxOutput = t.MaxPromptTokens, t.MaxCompletionTokens
		p.Tier = "开通详情 · " + t.Name
		if i > 0 {
			last := out[i-1]
			if p.MaxInput == last.MaxInput {
				if last.MaxOutput == 0 || p.MaxOutput <= last.MaxOutput {
					return nil
				}
				p.MinInput, p.MinOutput = last.MinInput, last.MaxOutput
			} else {
				p.MinInput = last.MaxInput
			}
		}
		out = append(out, p)
	}
	return out
}
