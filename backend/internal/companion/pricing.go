package companion

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// 配置只指定要查询的来源、账号和计费对象。模型库中的业务参数不能当作价格依据。
// Only identifiers can be configured. Prices never come from the catalog.
type BillingSource struct {
	Costs     bool   `json:"costs,omitempty"`
	Provider  string `json:"provider"`
	Quota     bool   `json:"quota,omitempty"`
	AccessRef string `json:"access_ref,omitempty"`
	KeyRef    string `json:"key_ref,omitempty"`
}

// BillingTarget 将本地模型操作映射到实际计费项，服务商的商品标识可能与推理请求中的模型名不同。
type BillingTarget struct {
	Community bool   `json:"community,omitempty"`
	Disabled  bool   `json:"disabled,omitempty"`
	Listing   string `json:"listing,omitempty"`
	Region    string `json:"region,omitempty"`
	InputSKU  string `json:"input_sku,omitempty"`
	OutputSKU string `json:"output_sku,omitempty"`
}

var billingKey = regexp.MustCompile("^PARTNER_BILLING_[A-Z0-9_]{1,80}$")
var skuPattern = regexp.MustCompile("^[a-zA-Z0-9_-]{1,100}$")

func billingHost(base string) string {
	u, err := url.Parse(base)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" && u.Port() != "443" {
		return ""
	}
	h := strings.ToLower(u.Hostname())
	switch h {
	case "ark.cn-beijing.volces.com":
		return "ark"
	case "openspeech.bytedance.com", "voice.cn-beijing.volces.com":
		return "doubao"
	case "api.deepseek.com":
		return "deepseek"
	case "openrouter.ai":
		return "openrouter"
	case "dashscope.aliyuncs.com":
		return "bailian"
	case "api.openai.com":
		return "openai"
	case "api.anthropic.com":
		return "claude"
	case "generativelanguage.googleapis.com":
		return "gemini"
	case "tokenhub.tencentmaas.com":
		return "tokenhub"
	}
	if strings.HasSuffix(h, ".openai.azure.com") || strings.HasSuffix(h, ".services.ai.azure.com") {
		return "azure"
	}
	if h == "aiplatform.googleapis.com" || strings.HasSuffix(h, "-aiplatform.googleapis.com") {
		return "gcp"
	}
	return ""
}
func validateBilling(e ModelEndpoint) error {
	b := e.Billing
	if b == nil {
		return nil
	}
	host := billingHost(e.BaseURL)
	if (b.KeyRef != "" || b.AccessRef != "" || b.Quota || b.Costs) && (host == "" || host != b.Provider) {
		return errors.New("查询账户前请明确选择匹配的官方计费平台")
	}
	if b.Costs && host != "openai" {
		return errors.New("仅支持 OpenAI 组织费用查询")
	}
	if b.Provider != "" && b.Provider != "auto" && b.Provider != "off" && b.Provider != host {
		return errors.New("计费平台与官方服务地址不匹配")
	}
	for _, ref := range []string{b.AccessRef, b.KeyRef} {
		if ref != "" && !billingKey.MatchString(ref) {
			return errors.New("计费凭据引用须以 PARTNER_BILLING_ 开头")
		}
	}
	if b.AccessRef != "" && host != "ark" || b.KeyRef != "" && !containsString([]string{"ark", "gcp", "deepseek", "openrouter", "openai"}, host) || b.KeyRef != "" && b.KeyRef == b.AccessRef {
		return errors.New("计费凭据与平台不匹配")
	}
	if b.Quota && host != "ark" && host != "deepseek" && host != "openrouter" {
		return errors.New("该平台不支持查询账户额度")
	}
	return nil
}
func validateTargets(p Profile) error {
	for id, t := range p.BillingTargets {
		if _, ok := p.Operations[id]; !ok && id != "*" {
			return errors.New("计费操作不存在，请重新选择")
		}
		for _, s := range []string{t.Region, t.InputSKU, t.OutputSKU} {
			if s != "" && !skuPattern.MatchString(s) {
				return errors.New("计费区域或 SKU 格式无效")
			}
		}
		if t.Listing != "" && !publicModelID.MatchString(t.Listing) {
			return errors.New("计费模型或服务标识格式无效")
		}
	}
	return nil
}

type imagePriceTier struct {
	MaxPixels int     `json:"max_pixels"`
	Price     float64 `json:"price"`
}

// RateDetails 保存报价适用的时间、档位与计量条件，便于解释一次调用采用了哪一组单价。
type RateDetails struct {
	InputImage   float64            `json:"input_image_price,omitempty"`
	ImageTiers   []imagePriceTier   `json:"image_tiers,omitempty"`
	Source       string             `json:"source,omitempty"`
	Listing      string             `json:"listing,omitempty"`
	Operation    string             `json:"operation,omitempty"`
	Region       string             `json:"region,omitempty"`
	Version      string             `json:"version,omitempty"`
	Updated      string             `json:"updated_at,omitempty"`
	Link         string             `json:"link,omitempty"`
	Tier         string             `json:"tier,omitempty"`
	Window       string             `json:"window,omitempty"`
	MinInput     int64              `json:"min_input_exclusive,omitempty"`
	MaxInput     int64              `json:"max_input,omitempty"`
	MinOutput    int64              `json:"min_output_exclusive,omitempty"`
	MaxOutput    int64              `json:"max_output,omitempty"`
	Start        string             `json:"valid_from,omitempty"`
	End          string             `json:"valid_until,omitempty"`
	UnknownCache bool               `json:"unknown_cache,omitempty"`
	NoOutput     bool               `json:"no_output,omitempty"`
	Write        float64            `json:"write_per_million,omitempty"`
	Hour         float64            `json:"hour_per_million,omitempty"`
	Request      float64            `json:"per_request,omitempty"`
	Reason       string             `json:"reason,omitempty"`
	Gross        *float64           `json:"gross,omitempty"`
	Confirmed    *float64           `json:"confirmed,omitempty"`
	Parts        map[string]float64 `json:"parts,omitempty"`
}
type allowance struct {
	Label     string   `json:"label"`
	Unit      string   `json:"unit"`
	Total     *float64 `json:"total,omitempty"`
	Used      *float64 `json:"used,omitempty"`
	Reclaimed *float64 `json:"reclaimed,omitempty"`
	Remaining float64  `json:"remaining"`
	Grant     *float64 `json:"grant,omitempty"`
	Paid      *float64 `json:"paid,omitempty"`
	Synced    string   `json:"synced,omitempty"`
}
type monthlyCost struct {
	From     string  `json:"from"`
	To       string  `json:"to"`
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}
type observation struct {
	Cost    *monthlyCost `json:"cost,omitempty"`
	Rates   []UsagePrice `json:"rates,omitempty"`
	Updated time.Time    `json:"updated_at"`
	Attempt time.Time    `json:"attempt"`
	Problem string       `json:"problem,omitempty"`
	Pools   []allowance  `json:"pools,omitempty"`
}
type billingSyncContext struct{}
type quote struct {
	Community            bool         `json:"community,omitempty"`
	PoolGroup            int          `json:"pool_group,omitempty"`
	ModelID              string       `json:"model_id"`
	Endpoint             string       `json:"endpoint"`
	Operation            string       `json:"operation,omitempty"`
	Model                string       `json:"model"`
	Source               string       `json:"source"`
	Listing              string       `json:"listing"`
	Link                 string       `json:"link,omitempty"`
	Hint                 string       `json:"hint,omitempty"`
	Rates                []UsagePrice `json:"rates"`
	Balance              *observation `json:"balance,omitempty"`
	priceKey, balanceKey string
	enabled              bool
	target               BillingTarget
	key, access          string
	price                observation
}

// 根据模型、端点和计费目标建立报价查询上下文，价格与账号余额分别缓存。
func makeQuote(p Profile, op string, e ModelEndpoint, t BillingTarget, secret func(string) string) quote {
	q := quote{ModelID: p.ID, Endpoint: p.EndpointID, Operation: op, Model: p.Model, Source: billingHost(e.BaseURL), Listing: p.Model, enabled: p.Enabled && e.Enabled, target: t}
	b := BillingSource{}
	if e.Billing != nil {
		b = *e.Billing
	}
	if t.Disabled || b.Provider == "off" {
		q.Source = "off"
		q.Hint = "已停用估算"
		return q
	}
	if q.Source == "" || validateBilling(e) != nil {
		q.Source = "unknown"
		q.Hint = "未匹配官方服务地址"
		return q
	}
	if t.Listing != "" {
		q.Listing = t.Listing
	}
	q.Link = officialLinks[q.Source]
	if b.KeyRef != "" {
		q.key = secret(b.KeyRef)
	}
	if b.AccessRef != "" {
		q.access = secret(b.AccessRef)
	}
	// 推理密钥只允许在精确匹配的官方主机上复用，防止把凭据发送给不相关的服务。
	// Only these exact official hosts can use an inference key for account reads.
	if b.Quota && (q.Source == "deepseek" || q.Source == "openrouter") && b.KeyRef == "" {
		if e.Auth != nil && e.Auth.Type != "none" {
			q.key = secret(e.Auth.SecretRef)
		} else if e.Auth == nil {
			q.key = secret(e.APIKeyEnv)
		}
	}
	account := digest(mustJSON([]string{"pricing-v1", q.Source, q.access, q.key}))
	switch q.Source {
	case "ark":
		if t.Listing == "" {
			q.Listing = arkVersionSuffix.ReplaceAllString(q.Listing, "")
		}
		if q.access == "" || q.key == "" {
			q.Hint = "在服务与密钥配置方舟 AK 和 SK"
			return q
		}
		if strings.HasPrefix(q.Listing, "ep-") {
			q.Hint = "请指定部署对应的基础模型名"
			return q
		}
	case "azure", "gcp":
		if t.InputSKU == "" || t.OutputSKU == "" || t.InputSKU == t.OutputSKU || t.Region == "" {
			q.Hint = "需要区域及不同的输入、输出 SKU"
			return q
		}
		if q.Source == "gcp" && (q.key == "" || !skuPattern.MatchString(t.Listing)) {
			q.Hint = "需要 Cloud Billing API Key 和服务 ID"
			return q
		}
	}
	if b.Quota || b.Costs {
		if q.key == "" {
			q.Balance = &observation{Problem: "缺少额度查询密钥"}
		} else {
			pool := "account"
			if q.Source == "ark" {
				pool = q.Listing
			}
			q.balanceKey = digest(mustJSON([]string{account, "quota", pool}))
		}
	}
	if containsString([]string{"ark", "azure", "gcp", "openrouter"}, q.Source) {
		if q.Source == "openrouter" {
			account = "public-openrouter-v1"
		}
		q.priceKey = digest(mustJSON([]any{account, "rates", q.Listing, t.Region, t.InputSKU, t.OutputSKU}))
	} else {
		q.Rates = builtinRates(q.Source, q.Listing, p.Thinking)
		if len(q.Rates) == 0 {
			q.Hint = "此标识暂无已核实的内置单价"
			if t.Community && communityIDs[q.Source] != "" {
				q.Community = true
				q.Link = "https://models.dev/"
				q.priceKey = digest(mustJSON([]string{"community-v1", q.Source, q.Listing}))
			}
		}
	}
	return q
}

// 解析当前目录中各个模型操作的报价与额度，区分缺失、过期和已经同步的观测结果。
func (s *Store) resolvePricing(ctx context.Context, m *ConfigManager, cfg *Settings) {
	secret := os.Getenv
	if m != nil {
		secret = m.ResolveSecret
	}
	quotes := []quote{}
	keys := []string{}
	syncing, _ := ctx.Value(billingSyncContext{}).(bool)
	for _, p := range cfg.diagnosticProfiles() {
		ids := p.operationIDs()
		if len(ids) == 0 {
			ids = []string{""}
		}
		for _, id := range ids {
			v := p
			if id != "" {
				v.selectedOperation = id
				var err error
				v, err = v.forOperation(v.Operations[id].Capability)
				if err != nil {
					continue
				}
			}
			e, ok := p.connections[v.EndpointID]
			if !ok {
				e = ModelEndpoint{ID: v.EndpointID, BaseURL: v.BaseURL, Enabled: v.Enabled, APIKeyEnv: v.APIKeyEnv}
			}
			t, ok := p.BillingTargets[id]
			if !ok {
				t = p.BillingTargets["*"]
			}
			q := makeQuote(v, id, e, t, secret)
			if !syncing {
				q.key = ""
				q.access = ""
			}
			if q.priceKey != "" {
				keys = append(keys, q.priceKey)
			}
			if q.balanceKey != "" {
				keys = append(keys, q.balanceKey)
			}
			quotes = append(quotes, q)
		}
	}
	observations := map[string]observation{}
	if len(keys) > 0 && s.db != nil {
		rows, err := s.db.QueryContext(ctx, "SELECT binding,result FROM provider_pricing WHERE binding=ANY($1)", keys)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var k string
				var data []byte
				var o observation
				if rows.Scan(&k, &data) == nil && json.Unmarshal(data, &o) == nil {
					observations[k] = o
				}
			}
		}
	}
	cfg.Usage.Legacy = nil
	cfg.Usage.Prices = nil
	at := s.clockNow()
	groups := map[string]int{}
	for i := range quotes {
		q := &quotes[i]
		if k := q.priceKey; k != "" {
			q.price = observations[k]
			q.Rates = append([]UsagePrice(nil), q.price.Rates...)
			q.Hint = q.price.Problem
			if len(q.Rates) > 0 && q.Hint != "" {
				q.Hint += "，暂用上次成功同步的报价"
			}
			if len(q.Rates) == 0 && q.Hint == "" {
				q.Hint = "等待同步官方报价"
			}
			if len(q.Rates) > 0 && at.Sub(q.price.Updated) > 48*time.Hour {
				q.Hint = "报价已过期，等待重新同步"
				q.Rates = nil
			}
		}
		if k := q.balanceKey; k != "" {
			if groups[k] == 0 {
				groups[k] = len(groups) + 1
			}
			q.PoolGroup = groups[k]
			v := observations[k]
			if !v.Updated.IsZero() && at.Sub(v.Updated) > time.Hour && v.Problem == "" {
				v.Problem = "最近同步已超过一小时"
			}
			if v.Attempt.IsZero() {
				v.Problem = "等待查询额度"
			}
			q.Balance = &v
		}
		if q.Source == "ark" && len(q.Rates) == 0 && q.target.Region == "" && q.target.Listing == "" {
			// 内置价只按精确的模型版本匹配，不能用近似名称替代自定义端点或显式指定的计费对象。
			// Only exact, versioned model IDs. Never substitute a list price
			// for an endpoint alias or an explicitly configured billing target.
			q.Rates = builtinRates("ark", q.Model, "")
			if len(q.Rates) > 0 {
				q.Link = arkPublicLink
				q.Hint += "，暂用方舟公开价估算"
			}
		}
		if q.Source == "ark" && len(q.Rates) > 0 && q.Rates[0].Link == arkActivationLink {
			q.Link = arkActivationLink
		}
		for j := range q.Rates {
			r := &q.Rates[j]
			r.Source = q.Source
			if q.Community {
				r.Source = "models.dev"
			}
			r.ModelID = q.ModelID
			r.Listing = q.Listing
			r.Operation = q.Operation
			r.Link = q.Link
			r.Region = q.target.Region
			if q.priceKey != "" && r.Updated == "" {
				r.Updated = stamp(q.price.Updated)
			}
			if r.Version == "" {
				version := *r
				version.Updated = ""
				r.Version = digest(mustJSON(version))[:12]
			}
		}
	}
	cfg.Usage.quotes = quotes
	cfg.Usage.Prices = planningPrices(quotes, at)
}

func matchesTime(p UsagePrice, at time.Time) bool {
	if p.Start != "" {
		v, err := time.Parse(time.RFC3339, p.Start)
		if err != nil || at.Before(v) {
			return false
		}
	}
	if p.End != "" {
		v, err := time.Parse(time.RFC3339, p.End)
		if err != nil || !at.Before(v) {
			return false
		}
	}
	return p.Window == "" || p.Window == deepseekWindow(at)
}

// 路由时还不知道最终输出长度，按有效档位的上界比较。币种、计量单位或操作不可比时跳过比较。
// The planner has no output length yet. Bound it by the highest active tier,
// never compare incomparable currencies, missing operations or mixed units.
func planningPrices(quotes []quote, at time.Time) []UsagePrice {
	worst := map[string]UsagePrice{}
	missing := map[string]bool{}
	ids := []string{}
	for _, q := range quotes {
		found := false
		for _, r := range q.Rates {
			if !matchesTime(r, at) {
				continue
			}
			found = true
			p, ok := worst[q.ModelID]
			if !ok {
				p = r
				ids = append(ids, q.ModelID)
			}
			if p.Currency != r.Currency || p.Unit != r.Unit || r.Request > 0 {
				missing[q.ModelID] = true
			}
			p.Input = max(p.Input, r.Input, r.Write, r.Hour)
			p.Output = max(p.Output, r.Output)
			p.Cached = max(p.Cached, r.Cached)
			p.UnitPrice = max(p.UnitPrice, r.UnitPrice)
			worst[q.ModelID] = p
		}
		if !found {
			missing[q.ModelID] = true
		}
	}
	var prices []UsagePrice
	for _, id := range ids {
		if !missing[id] {
			prices = append(prices, worst[id])
		}
	}
	return prices
}

// 按实际调用结算。先清空金额，再匹配唯一报价并保存快照，计量依据不足时保留未知状态。
func settleQuote(r *UsageRecord, qs []quote) {
	r.Cost = nil
	r.Currency = ""
	snap := UsagePrice{ModelID: r.ModelID, RateDetails: RateDetails{Reason: "未匹配实际调用的模型操作", Operation: r.operation}}
	r.Price = &snap
	var match *quote
	for i := range qs {
		q := &qs[i]
		if q.ModelID != r.ModelID || q.Endpoint != r.EndpointID || q.Model != r.Model || q.Operation != "" && r.operation != "" && q.Operation != r.operation {
			continue
		}
		// 多个报价同时命中意味着计费对象不明确，不能任意选取其中一个。
		if match != nil {
			snap.Reason = "无法唯一匹配操作"
			return
		}
		match = q
	}
	if match == nil {
		return
	}
	q := match
	// The embedding capability check runs the same text-only Embed path as
	// memory retrieval, but uses a separate purpose for usage reports.
	textEmbedding := r.Purpose == "embedding" || (r.Purpose == "purpose_validation" && q.Operation == "embedding")
	if q.Link == arkPublicLink && q.Model == "doubao-embedding-vision-251215" && !textEmbedding {
		snap.Reason = "公开价仅适用于文本向量"
		return
	}
	snap.Source = q.Source
	snap.Listing = q.Listing
	snap.Link = q.Link
	snap.Reason = q.Hint
	if q.Source == "openrouter" && r.receipt != nil {
		snap.Confirmed = r.receipt
		r.Currency = "USD"
		snap.Currency = "USD"
		r.Cost = r.receipt
	}
	if len(q.Rates) == 0 {
		return
	}
	var price *UsagePrice
	for i := range q.Rates {
		p := &q.Rates[i]
		if !matchesTime(*p, r.StartedAt) || !inWindow(r.Input, p.MinInput, p.MaxInput) || !inWindow(r.Output, p.MinOutput, p.MaxOutput) {
			continue
		}
		if price != nil {
			snap.Reason = "有多项报价符合条件"
			return
		}
		price = p
	}
	if price == nil {
		snap.Reason = "缺少用量或未命中有效档位"
		return
	}
	receipt := snap.Confirmed
	snap = *price
	if snap.Operation == "" {
		snap.Operation = r.operation
	}
	snap.Confirmed = receipt
	r.Currency = snap.Currency
	snap.Parts = map[string]float64{}
	total := new(big.Rat)
	// 根据计费单位换算实际用量，分别累计各分项金额，以便回溯计算依据。
	add := func(name string, count, price, divisor float64) {
		if count == 0 {
			return
		}
		fee := new(big.Rat).Mul(decimal(count), decimal(price))
		fee.Quo(fee, decimal(divisor))
		total.Add(total, fee)
		snap.Parts[name], _ = fee.Float64()
	}
	if snap.Unit != "" {
		n, ok := r.Units[snap.Unit]
		if !ok || n < 0 || r.Status != "completed" {
			snap.Reason = "缺少可核实的计量数据"
			return
		}
		switch {
		case len(snap.ImageTiers) > 0:
			inputs, known := r.Units["input_images"]
			if !known || inputs < 0 || math.Trunc(inputs) != inputs || n < 1 || n > 16 || math.Trunc(n) != n {
				snap.Reason = "未确认输入或输出图片数量"
				return
			}
			add("input_images", inputs, snap.InputImage, 1)
			for i := 1; i <= int(n); i++ {
				name := "image_" + strconv.Itoa(i)
				w, h := r.Units[name+"_width"], r.Units[name+"_height"]
				found := false
				for _, tier := range snap.ImageTiers {
					if w > 0 && h > 0 && w*h <= float64(tier.MaxPixels) {
						add(name, 1, tier.Price, 1)
						found = true
						break
					}
				}
				if !found {
					snap.Parts = nil
					snap.Reason = "缺少实际图片尺寸或超出已知分辨率档位"
					return
				}
			}
		case snap.Unit == "audio_seconds":
			add(snap.Unit, math.Ceil(n), snap.UnitPrice, 1)
		case snap.Unit == "generated_audio_seconds":
			add(snap.Unit, n, snap.UnitPrice, 60)
		default:
			add(snap.Unit, n, snap.UnitPrice, 1)
		}
	} else {
		if r.Input == nil || r.Output == nil && !snap.NoOutput && r.Purpose != "embedding" && r.Purpose != "rerank" {
			snap.Reason = "响应缺少用量"
			return
		}
		var cached, output float64
		if r.Cached != nil {
			cached = float64(*r.Cached)
		}
		if r.Output != nil {
			output = float64(*r.Output)
		}
		writes, hour := r.Units["cache_write"], r.Units["cache_write_hour"]
		normal := float64(*r.Input) - cached - writes
		if normal < 0 || hour > writes || cached > 0 && snap.UnknownCache || writes > hour && snap.Write == 0 || hour > 0 && snap.Hour == 0 || output > 0 && snap.NoOutput {
			snap.Reason = "缺少对应计费项或用量不一致"
			return
		}
		add("input", normal, snap.Input, 1e6)
		add("cached", cached, snap.Cached, 1e6)
		add("write", writes-hour, snap.Write, 1e6)
		add("hour", hour, snap.Hour, 1e6)
		add("output", output, snap.Output, 1e6)
		add("requests", 1, snap.Request, 1)
	}
	cost, _ := total.Float64()
	snap.Gross = &cost
	r.Cost = &cost
	if snap.Confirmed != nil {
		r.Cost = snap.Confirmed
	}
}
func decimal(v float64) *big.Rat {
	n, _ := new(big.Rat).SetString(strconv.FormatFloat(v, 'f', -1, 64))
	return n
}
func inWindow(n *int64, lower, upper int64) bool {
	return lower == 0 && upper == 0 || n != nil && (lower == 0 || *n > lower) && (upper == 0 || *n <= upper)
}

// 多个模型可能消耗同一额度池，展示时按池去重，并隐藏凭据引用与账号标识。
// Clients get each current pool once, with no key references or account IDs.
func (v UsagePolicy) allowances() []map[string]any {
	out := []map[string]any{}
	seen := map[int]bool{}
	for _, q := range v.quotes {
		if q.Balance == nil || !q.enabled || seen[q.PoolGroup] || q.PoolGroup == 0 {
			continue
		}
		seen[q.PoolGroup] = true
		for _, p := range q.Balance.Pools {
			label := q.Endpoint
			if q.Source == "ark" {
				label = q.Listing
			}
			out = append(out, map[string]any{"label": label + " · " + p.Label, "unit": p.Unit, "remaining": p.Remaining, "updated_at": stamp(q.Balance.Updated), "stale": q.Balance.Problem != ""})
		}
	}
	return out
}
