package companion

import (
	"context"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func billingFixture(t *testing.T, base, id string, source *BillingSource) Settings {
	t.Helper()
	cfg := DefaultSettings()
	e := ModelEndpoint{ID: "official", Name: "官方", BaseURL: base, Adapter: "compatible", Enabled: true, APIKeyEnv: "PARTNER_MODEL_DEMO", Billing: source}
	cfg.Endpoints = []ModelEndpoint{e}
	cfg.Profiles[0].EndpointID = e.ID
	cfg.Profiles[0].Model = id
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	return cfg
}
func TestPricingVolcengineSpeechPresets(t *testing.T) {
	// Use the same service hosts, resource IDs and operation migration as a
	// saved catalog. TTS 3.0 and ASR use separate official domains.
	presets := volcenginePresets("PARTNER_MODEL_ARK", "PARTNER_MODEL_SPEECH")
	for _, id := range []string{"volcengine-tts", "volcengine-tts-stream", "volcengine-asr-stream"} {
		t.Run(id, func(t *testing.T) {
			var preset ServicePreset
			for _, candidate := range presets {
				if candidate.ID == id {
					preset = candidate
					break
				}
			}
			if len(preset.Models) != 1 {
				t.Fatal("missing speech preset")
			}
			cfg := DefaultSettings()
			cfg.Endpoints = []ModelEndpoint{preset.Endpoint}
			cfg.Profiles = preset.Models
			if err := cfg.resolveEndpoints(); err != nil {
				t.Fatal(err)
			}
			p := &cfg.Profiles[0]
			migrateModelOperations(p)
			if err := cfg.resolveEndpoints(); err != nil {
				t.Fatal(err)
			}
			(&Store{}).resolvePricing(context.Background(), nil, &cfg)
			if len(cfg.Usage.quotes) != 1 || cfg.Usage.quotes[0].Source != "doubao" {
				t.Fatalf("missing price for %s", id)
			}
			actual, err := p.forOperation(p.Capabilities[0])
			if err != nil {
				t.Fatal(err)
			}
			unit, n, want := "characters", 100.0, .015
			if id == "volcengine-asr-stream" {
				unit, n, want = "audio_seconds", 36, .01
			}
			var record UsageRecord
			provider := &CompatibleProvider{
				UsagePolicy: func(context.Context) UsagePolicy { return cfg.Usage },
				RecordUsage: func(_ context.Context, r UsageRecord) { record = r },
			}
			provider.meter(usageUnits(context.Background(), map[string]float64{unit: n}), actual).finish()
			if record.Cost == nil || record.Currency != "CNY" || math.Abs(*record.Cost-want) > 1e-12 || record.Price.Unit != unit {
				t.Fatalf("invalid cost for %s: %+v", id, record.Price)
			}
		})
	}
}

// 在不同用量和价格分档下核对金额，防止计量单位换算或档位切换出现偏差。
func TestPricingExactUsageAndTiers(t *testing.T) {
	at := time.Date(2026, 12, 23, 1, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		host, model          string
		input, output, cache int64
		price                float64
	}{
		{"dashscope.aliyuncs.com", "qwen-plus", 127999, 100, 0, (127999*.8 + 200) / 1e6},
		{"dashscope.aliyuncs.com", "qwen-plus", 128000, 100, 0, (128000*.8 + 200) / 1e6},
		{"dashscope.aliyuncs.com", "qwen-plus", 128001, 100, 0, (128001*2.4 + 2000) / 1e6},
		{"dashscope.aliyuncs.com", "qwen-plus", 256001, 100, 0, (256001*4.8 + 4800) / 1e6},
		{"generativelanguage.googleapis.com", "gemini-2.5-pro", 200001, 20, 0, (200001*2.5 + 300) / 1e6},
		{"tokenhub.tencentmaas.com", "hy3", 100, 20, 20, (80 + 80 + 5) / 1e6},
		{"api.deepseek.com", "deepseek-v4-pro", 100, 20, 20, (80*9 + 20*27 + 20*.3) / 1e6},
		{"api.openai.com", "gpt-4.1-mini", 100, 20, 20, (80*.4 + 20*1.6 + 20*.1) / 1e6},
	} {
		cfg := billingFixture(t, "https://"+tc.host+"/v1", tc.model, nil)
		(&Store{}).resolvePricing(context.Background(), nil, &cfg)
		r := UsageRecord{ModelID: "default", Model: tc.model, EndpointID: "official", Input: &tc.input, Output: &tc.output, Cached: &tc.cache, StartedAt: at}
		calculateUsageCost(&r, cfg.Usage)
		if r.Cost == nil || math.Abs(*r.Cost-tc.price) > 1e-12 || r.Price.Version == "" {
			t.Errorf("%s incorrect tier %+v", tc.model, r.Price)
		}
	}
	for _, d := range []time.Time{at.Add(-time.Minute), at.Add(3 * time.Hour), at.AddDate(0, 0, 3), time.Date(2027, 2, 5, 2, 0, 0, 0, time.UTC)} {
		if deepseekWindow(d) != "off" {
			t.Errorf("wrong off-peak %s", d)
		}
	}
}
func TestPricingObservationAndUnknown(t *testing.T) {
	for _, tc := range []struct {
		source, id, frame string
		cost              float64
	}{
		{"claude", "claude-sonnet-4-6", `{"usage":{"input_tokens":50,"output_tokens":10,"cache_read_input_tokens":20,"cache_creation_input_tokens":30,"cache_creation":{"ephemeral_1h_input_tokens":10}}}`, (150 + 150 + 6 + 75 + 60) / 1e6},
		{"gemini", "gemini-2.5-flash", `{"usageMetadata":{"promptTokenCount":100,"cachedContentTokenCount":10,"candidatesTokenCount":5,"thoughtsTokenCount":10}}`, (27 + .3 + 37.5) / 1e6},
		{"doubao", "volc.bigasr.auc_turbo", `{"audio_info":{"duration":1100}}`, 2 * 4.5 / 3600},
	} {
		m := (&CompatibleProvider{}).meter(context.Background(), Profile{ID: "model", Model: tc.id})
		m.observe([]byte(tc.frame))
		m.observe([]byte(tc.frame))
		m.record.Status = "completed"
		q := quote{ModelID: "model", Model: tc.id, Rates: builtinRates(tc.source, tc.id, "")}
		settleQuote(&m.record, []quote{q})
		if m.record.Cost == nil || math.Abs(*m.record.Cost-tc.cost) > 1e-12 {
			t.Fatalf("%s %+v", tc.source, m.record.Price)
		}
	}
	for _, base := range []string{"https://api.deepseek.com.example.org", "https://example.com", "http://api.deepseek.com", "https://api.deepseek.com:9999"} {
		e := ModelEndpoint{BaseURL: base, Billing: &BillingSource{Provider: "deepseek", Quota: true}}
		if validateBilling(e) == nil {
			t.Fatal("accepted mismatched platform")
		}
		q := makeQuote(Profile{}, "", e, BillingTarget{}, func(string) string { t.Fatal("read a secret for untrusted host"); return "" })
		if q.priceKey != "" || q.balanceKey != "" || len(q.Rates) != 0 {
			t.Fatal("untrusted host got prices")
		}
	}
	var policy UsagePolicy
	if err := json.Unmarshal([]byte(`{"prices":[{"input_per_million":0}]}`), &policy); err != nil || policy.Validate() == nil || len(policy.Prices) != 0 {
		t.Fatal("accepted manual price")
	}
	raw := string(mustJSON(UsagePolicy{Prices: []UsagePrice{{Input: 10}}}))
	if strings.Contains(raw, "prices") {
		t.Fatal(raw)
	}
}

type pricingMock func(*http.Request) (*http.Response, error)

func (f pricingMock) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func priceReply(code int, data string) (*http.Response, error) {
	return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(data)), Header: make(http.Header)}, nil
}
func TestPricingArk(t *testing.T) {
	at := time.Date(2026, 12, 23, 1, 0, 0, 0, time.UTC)
	q := quote{Source: "ark", Listing: "seed", key: "test-secret", access: "test-access"}
	b := pricingBatch{now: at, client: &http.Client{Transport: pricingMock(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "ark.cn-beijing.volcengineapi.com" || r.Method != "POST" || !strings.HasPrefix(r.Header.Get("Authorization"), "HMAC-SHA256 Credential=test-access/20261223/cn-beijing/ark/request,") {
			t.Fatal("invalid Ark signing request")
		}
		data, _ := io.ReadAll(r.Body)
		if r.Header.Get("X-Content-Sha256") != digest(data) {
			t.Fatal("incorrect body hash")
		}
		if r.URL.Query().Get("Action") == "GetModelActivation" {
			if !strings.Contains(string(data), `"WithFreeUsage":true`) {
				t.Fatal("missing quota request")
			}
			return priceReply(200, `{"Result":{"Item":{"FoundationModelName":"seed","InitialInferenceFreeUsage":{"Total":5000,"Consumed":99},"FreeResourcePackItems":[{"Type":"FreeInference","Total":1000,"Consumed":110,"Reclaimed":30}]}}}`)
		}
		return priceReply(200, `{"Result":{"ModelPrices":[{"FoundationModelName":"seed","PriceGroups":[
 {"UsageUnit":"token","Dimensions":[{"Name":"service_type","Value":"infer"},{"Name":"window","Value":"32k<输入≤128k，输出<=200"}],"PriceItems":[{"Label":"Prompt","Price":1,"PriceUnitCode":"CNY_PER_MILLION_TOKEN","DiscountPriceEndTime":"2026-12-24T00:00:00Z","OriginalPrice":2},{"Label":"Completion","Price":4,"PriceUnitCode":"CNY_PER_MILLION_TOKEN"}]},
 {"UsageUnit":"token","Dimensions":[{"Name":"window","Value":"unknown"}],"PriceItems":[{"Label":"Prompt","Price":1,"PriceUnitCode":"CNY_PER_MILLION_TOKEN"}]}]}]}}`)
	})}}
	rates, err := b.arkPrices(context.Background(), q, []string{"seed"})
	if err != nil || len(rates["seed"]) != 1 {
		t.Fatalf("prices %v %v", rates, err)
	}
	p := rates["seed"][0]
	if p.MinInput != 32768 || p.MaxInput != 131072 || p.MaxOutput != 200 || !matchesTime(p, at) || matchesTime(p, at.AddDate(0, 0, 1)) {
		t.Fatal("invalid tier or discount", p)
	}
	pools, err := b.arkQuota(context.Background(), q)
	if err != nil || len(pools) != 2 || pools[0].Remaining != 4901 || pools[1].Remaining != 860 {
		t.Fatalf("invalid quota %v", pools)
	}
}
func TestPricingStorageRefreshAndReceipt(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	t.Setenv("PARTNER_MODEL_DEMO", "test-only-key")
	cfg := billingFixture(t, "https://openrouter.ai/api/v1", "vendor/model", &BillingSource{Provider: "openrouter", Quota: true})
	p := cfg.Profiles[0]
	p.ID = "extra"
	cfg.Profiles = append(cfg.Profiles, p)
	if err := store.SaveSettings(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	if err := store.BootstrapCatalog(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	provider := &CompatibleProvider{}
	s := NewServer(store, provider, Config{})
	calls := 0
	fail := false
	s.billingTransport = pricingMock(func(r *http.Request) (*http.Response, error) {
		calls++
		if fail {
			return priceReply(403, "test-only-key")
		}
		if r.URL.Host != "openrouter.ai" {
			t.Fatal("wrong host")
		}
		switch r.URL.Path {
		case "/api/v1/models":
			if r.Header.Get("Authorization") != "" {
				t.Fatal("public catalog received secret")
			}
			return priceReply(200, `{"data":[{"id":"vendor/model","pricing":{"prompt":"0.000001","completion":"0.000002","input_cache_read":"0.0000001"}},{"id":"invalid","pricing":{"prompt":"-1","completion":"0"}}]}`)
		case "/api/v1/credits":
			if r.Header.Get("Authorization") != "Bearer test-only-key" {
				t.Fatal("missing reuse")
			}
			return priceReply(200, `{"data":{"total_credits":100,"total_usage":35}}`)
		}
		t.Fatal("unexpected request")
		return nil, nil
	})
	if err := s.syncPricing(ctx, true); err != nil {
		t.Fatal(err)
	}
	if err := s.syncPricing(ctx, false); err != nil || calls != 2 {
		t.Fatalf("expected one catalog and one account query, got %d err=%v", calls, err)
	}
	restarted := NewServer(store, provider, Config{})
	cfg, err := restarted.currentSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Usage.Prices) != 2 || cfg.Usage.Prices[0].Input != 1 || len(cfg.Usage.allowances()) != 1 || cfg.Usage.allowances()[0]["remaining"] != float64(65) {
		t.Fatalf("pricing not persisted %s", mustJSON(cfg.Usage.quotes))
	}
	m := provider.meter(ctx, cfg.Profiles[0])
	m.observe([]byte(`{"usage":{"prompt_tokens":10,"completion_tokens":5,"cost":0}}`))
	m.finish()
	if m.record.Cost == nil || *m.record.Cost != 0 || m.record.Price.Gross == nil || *m.record.Price.Gross != .00002 {
		t.Fatalf("receipt not retained %+v", m.record.Price)
	}
	fail = true
	if err = s.syncPricing(ctx, true); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	if err = s.pricingReport(w, httptest.NewRequest("GET", "/api/admin/pricing", nil)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(w.Body.String(), "test-only-key") || !strings.Contains(w.Body.String(), "403") || !strings.Contains(w.Body.String(), `"remaining":65`) {
		t.Fatal("cached result, sanitization or refresh failed")
	}
	w = httptest.NewRecorder()
	if err = s.usageReport(w, httptest.NewRequest("GET", "/api/usage?group=model", nil)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(w.Body.String(), `"confirmed":0`) || !strings.Contains(w.Body.String(), `"gross":0.00002`) {
		t.Fatalf("missing snapshot %s", w.Body.String())
	}
	t.Setenv("PARTNER_MODEL_DEMO", "another-key")
	cfg, err = s.currentSettings(ctx)
	if err != nil || len(cfg.Usage.allowances()) != 0 {
		t.Fatal("account data leaked after rotation")
	}
}
func TestPricingSecondarySources(t *testing.T) {
	ctx := context.Background()
	b := pricingBatch{now: time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC), client: &http.Client{Transport: pricingMock(func(r *http.Request) (*http.Response, error) {
		auth := r.Header.Get("Authorization")
		switch r.URL.Host {
		case "api.deepseek.com":
			if auth != "Bearer model-key" {
				t.Fatal("wrong inference key")
			}
			return priceReply(200, `{"balance_infos":[{"currency":"CNY","total_balance":"17.80","granted_balance":"7.0","topped_up_balance":"10.8"}]}`)
		case "api.openai.com":
			if auth != "Bearer admin-key" || r.URL.Path != "/v1/organization/costs" {
				t.Fatal("wrong account request")
			}
			return priceReply(200, `{"has_more":false,"data":[{"results":[{"amount":{"value":0.054,"currency":"usd"}}]},{"results":[{"amount":{"value":0.04,"currency":"usd"}}]}]}`)
		case "models.dev":
			if auth != "" || r.URL.RawQuery != "" {
				t.Fatal("community query must be anonymous")
			}
			return priceReply(200, `{"openai":{"models":{"new-id":{"cost":{"input":1,"output":4}}}}}`)
		case "prices.azure.com":
			id := "in"
			if strings.Contains(r.URL.Query().Get("$filter"), "'out'") {
				id = "out"
			}
			return priceReply(200, `{"Items":[{"meterId":"`+id+`","armRegionName":"westus","currencyCode":"USD","type":"Consumption","unitOfMeasure":"1K","retailPrice":0.003}]}`)
		case "cloudbilling.googleapis.com":
			if r.Header.Get("X-Goog-Api-Key") != "cloud-key" {
				t.Fatal("missing cloud key")
			}
			return priceReply(200, `{"skus":[{"skuId":"in","serviceRegions":["westus"],"pricingInfo":[{"pricingExpression":{"usageUnit":"token","tieredRates":[{"startUsageAmount":0,"unitPrice":{"currencyCode":"USD","units":"0","nanos":1500}}]}}]},{"skuId":"out","serviceRegions":["westus"],"pricingInfo":[{"pricingExpression":{"usageUnit":"token","tieredRates":[{"unitPrice":{"currencyCode":"USD","units":"0","nanos":6000}}]}}]}]}`)
		}
		t.Fatal("unknown destination")
		return nil, nil
	})}}
	balances, err := b.quotas(ctx, quote{Source: "deepseek", key: "model-key"})
	if err != nil || len(balances) != 1 || balances[0].Remaining != 17.8 || *balances[0].Grant != 7 {
		t.Fatal("balance", balances, err)
	}
	cost, err := b.orgCosts(ctx, quote{Source: "openai", key: "admin-key"})
	if err != nil || cost.Amount != .094 {
		t.Fatal("costs", cost, err)
	}
	for _, tc := range []struct {
		source        string
		input, output float64
	}{{"gcp", 1.5, 6}, {"azure", 3, 3}} {
		q := quote{Source: tc.source, Listing: "service", target: BillingTarget{InputSKU: "in", OutputSKU: "out", Region: "westus"}, key: "cloud-key"}
		p, err := b.cloudRate(ctx, q)
		if err != nil || p.Input != tc.input || p.Output != tc.output {
			t.Fatal(tc.source, p, err)
		}
		q.target.Region = "other"
		if _, err := b.cloudRate(ctx, q); err == nil {
			t.Fatal("published a different region's rate")
		}
	}
	e := ModelEndpoint{BaseURL: "https://api.openai.com/v1"}
	p := Profile{ID: "id", Model: "new-id"}
	q := makeQuote(p, "", e, BillingTarget{Community: true}, func(string) string { return "" })
	if !q.Community || q.priceKey == "" {
		t.Fatal("community opt in")
	}
	results, err := b.rates(ctx, q)
	if err != nil || len(results) != 1 || results[0].Output != 4 {
		t.Fatal("community price", results, err)
	}
	p.Model = "gpt-4.1-mini"
	q = makeQuote(p, "", e, BillingTarget{Community: true}, func(string) string { return "" })
	if q.Community || q.priceKey != "" || q.Rates[0].Input != .4 {
		t.Fatal("directory displaced the official rate")
	}
}

// 同一个模型可能提供多项独立操作，结算只能使用实际调用操作对应的报价。
func TestPricingOperationIsolation(t *testing.T) {
	cfg := billingFixture(t, "https://api.openai.com/v1", "gpt-4.1-mini", nil)
	cfg.Endpoints = append(cfg.Endpoints, ModelEndpoint{ID: "other", BaseURL: "https://api.deepseek.com/v1", Name: "其他", Adapter: "compatible", Enabled: true})
	p := &cfg.Profiles[0]
	migrateModelOperations(p)
	var op ModelOperation
	for _, o := range p.Operations {
		op = o
		break
	}
	op.EndpointID = "other"
	op.Parameters.ModelID = "deepseek-v4-pro"
	p.Operations["alternate"] = op
	if err := cfg.resolveEndpoints(); err != nil {
		t.Fatal(err)
	}
	(&Store{}).resolvePricing(context.Background(), nil, &cfg)
	if len(cfg.Usage.quotes) != 2 || len(cfg.Usage.Prices) != 0 {
		t.Fatalf("mixed currencies %+v", cfg.Usage.quotes)
	}
	n := int64(100)
	r := UsageRecord{ModelID: p.ID, EndpointID: "other", Model: "deepseek-v4-pro", operation: "alternate", Input: &n, Output: &n, StartedAt: time.Date(2026, 12, 23, 1, 0, 0, 0, time.UTC)}
	calculateUsageCost(&r, cfg.Usage)
	if r.Price.Source != "deepseek" || r.Cost == nil || r.Currency != "CNY" {
		t.Fatalf("operation %+v", r.Price)
	}
	r.Cost = nil
	r.EndpointID = "official"
	calculateUsageCost(&r, cfg.Usage)
	if r.Cost != nil || r.Price.Reason == "" {
		t.Fatal("cross-operation reuse")
	}
}

func TestPricingConfigCompatibility(t *testing.T) {
	doc, err := decodeDocument([]byte("version: 1\nsettings:\n  usage:\n    prices:\n      - model_id: default\n        input_per_million: 0\n"), DefaultSettings())
	if err != nil || len(doc.Settings.Usage.Prices) > 0 || len(doc.Settings.Usage.Legacy) > 0 {
		t.Fatal("legacy file", err)
	}
	cfg := billingFixture(t, "https://ark.cn-beijing.volces.com/api/v3", "doubao-seed-2-0-pro-260215", &BillingSource{Provider: "ark", KeyRef: "PARTNER_BILLING_ARK_SK", AccessRef: "PARTNER_BILLING_ARK_AK", Quota: true})
	refs := endpointCredentialReferences(cfg.Endpoints[0])
	if len(refs) != 3 || !allowedSecret(refs[2]) || keyReferencePattern.MatchString(refs[2]) {
		t.Fatal("billing secrets not isolated", refs)
	}
	q := makeQuote(cfg.Profiles[0], "chat", cfg.Endpoints[0], BillingTarget{}, func(name string) string { return "private-" + name })
	if q.priceKey == "" || q.balanceKey == "" || q.Listing != "doubao-seed-2-0-pro" || strings.Contains(string(mustJSON(q)), "private-") {
		t.Fatal("credential or foundation name mismatch")
	}
}

// 明确的免费调用和无法获得价格的调用必须分别统计。
func TestPricingFreeVsUnavailable(t *testing.T) {
	now := time.Now()
	unit := int64(1)
	r := UsageRecord{ModelID: "m", Input: &unit, Output: &unit, StartedAt: now}
	q := quote{ModelID: "m", Rates: []UsagePrice{{Currency: "USD"}}}
	settleQuote(&r, []quote{q})
	if r.Cost == nil || *r.Cost != 0 {
		t.Fatal("explicit upstream zero must be preserved")
	}
	q.Rates[0].End = now.Format(time.RFC3339)
	settleQuote(&r, []quote{q})
	if r.Cost != nil || r.Price.Reason == "" {
		t.Fatal("expired rates were applied")
	}
	m := (&CompatibleProvider{}).meter(context.Background(), Profile{})
	// diagnosticWAV writes a 24 kHz mono, 16-bit PCM header.
	m.measurePCM(diagnosticWAV(make([]byte, 24000*2)))
	if m.record.Units["audio_seconds"] != 1 {
		t.Fatal("did not measure recording, got", m.record.Units)
	}
}

func TestPricingArkActivationRatesAndQuotaShareRequest(t *testing.T) {
	calls := 0
	q := quote{Source: "ark", Listing: "seed", access: "account", key: "secret", balanceKey: "pool"}
	b := pricingBatch{now: time.Now(), ark: map[string]map[string][]UsagePrice{}, arkErr: map[string]error{}, listings: map[string][]string{q.accountID(): {"seed"}}}
	b.client = &http.Client{Transport: pricingMock(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Query().Get("Action") == "ListModelPrices" {
			return priceReply(200, `{"Result":{"ModelPrices":[]}}`)
		}
		data, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(data), `"WithFreeUsage":true`) {
			t.Error("expected a combined request")
		}
		return priceReply(200, `{"Result":{"Item":{"FoundationModelName":"seed","InitialInferenceFreeUsage":{"Total":5000,"Consumed":5000},"MultiChargeItems":[
		 {"Name":"long","MaxPromptTokens":131072,"MaxCompletionTokens":8192,"ChargeItems":[{"Type":"PromptToken","UnitCode":"CNY/1KToken","Price":0.0012},{"Type":"CompletionToken","UnitCode":"CNY/1KToken","Price":0.006}]},
		 {"Name":"short","MaxPromptTokens":32768,"MaxCompletionTokens":4096,"ChargeItems":[{"Type":"PromptToken","UnitCode":"CNY/1KToken","Price":0.0008},{"Type":"CompletionToken","UnitCode":"CNY/1KToken","Price":0.002},{"Type":"CacheHitToken","UnitCode":"CNY/1MToken","Price":0.16},{"Type":"Storage","UnitCode":"storage"}]}]}}}`)
	})}
	rates, err := b.rates(context.Background(), q)
	if err != nil || len(rates) != 2 || rates[0].Input != .8 || rates[0].Cached != .16 || rates[1].MinInput != 32768 || rates[1].Output != 6 || rates[1].MaxOutput != 8192 {
		t.Fatal("tier conversion", err, rates)
	}
	pools, err := b.arkQuota(context.Background(), q)
	if err != nil || len(pools) != 1 || pools[0].Remaining != 0 || calls != 2 {
		t.Fatal("quota request not shared", err, calls)
	}
	q.balanceKey = ""
	q.key = "another"
	b.client = &http.Client{Transport: pricingMock(func(r *http.Request) (*http.Response, error) {
		data, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(data), `"WithFreeUsage":false`) {
			t.Error("unrequested balance access")
		}
		return priceReply(200, `{"Result":{"Item":{"ChargeItems":[{"Type":"PromptToken","Price":2,"UnitCode":"CNY/1MToken"}]}}}`)
	})}
	flat, err := b.rates(context.Background(), q)
	if err != nil || len(flat) != 1 || flat[0].Input != 2 {
		t.Fatal("flat pricing", err)
	}
}

// 历史报表只汇总调用当时保存的金额，不能用后续同步的新价格补写旧调用。
func TestPricingReportUsesStoredCostsOnly(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	cfg := billingFixture(t, "https://ark.cn-beijing.volces.com/api/v3", "doubao-seed-character-260628", nil)
	if err := store.SaveSettings(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	if err := store.BootstrapCatalog(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	s := NewServer(store, &CompatibleProvider{}, Config{})
	input, output, cached := int64(1000), int64(100), int64(100)
	record := UsageRecord{ID: identifier(), ModelID: cfg.Profiles[0].ID, Model: cfg.Profiles[0].Model, EndpointID: "official", StartedAt: store.clockNow(), Status: "completed", Input: &input, Output: &output, Cached: &cached, pricingResolved: true}
	store.recordUsage(nil)(ctx, record)
	record.ID = identifier()
	record.Status = "failed"
	store.recordUsage(nil)(ctx, record)
	record.ID = identifier()
	record.Status = "completed"
	record.pricingResolved = false
	record.operation = "chat"
	store.recordUsage(nil)(ctx, record)
	for _, tc := range []struct {
		query string
		count int
	}{{"", 3}, {"&provider=other", 0}} {
		w := httptest.NewRecorder()
		if err := s.usageReport(w, httptest.NewRequest("GET", "/api/usage?group=model"+tc.query, nil)); err != nil {
			t.Fatal(err)
		}
		var response struct {
			Calls     []UsageRecord
			Totals    []UsageGroup
			Estimates json.RawMessage `json:"historical_estimates"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || len(response.Calls) != tc.count || response.Estimates != nil {
			t.Fatalf("unexpected report: %s", w.Body.String())
		}
		known, unpriced := int64(0), int64(0)
		var amount float64
		for _, row := range response.Totals {
			known += row.Requests - row.UnknownCost
			unpriced += row.UnknownCost
			amount += row.Cost
		}
		if tc.count > 0 && (known != 1 || unpriced != 2 || math.Abs(amount-.000936) > 1e-10) {
			t.Fatal("calls were repriced", known, unpriced, amount)
		}
	}
	var count int
	if err := store.db.QueryRowContext(ctx, "SELECT count(*) FROM model_usage WHERE estimated_cost IS NOT NULL").Scan(&count); err != nil || count != 1 {
		t.Fatal("unexpected snapshot count", count, err)
	}
}

func TestPricingTextEmbeddingValidation(t *testing.T) {
	const model = "doubao-embedding-vision-251215"
	q := quote{ModelID: "vector", Model: model, Operation: "embedding", Source: "ark", Link: arkPublicLink, Rates: builtinRates("ark", model, "")}
	input := int64(288)
	r := UsageRecord{ModelID: "vector", Model: model, Purpose: "purpose_validation", Status: "completed", Input: &input}
	settleQuote(&r, []quote{q})
	if r.Cost == nil || math.Abs(*r.Cost-.0002016) > 1e-12 {
		t.Fatal("missed validation usage", r.Price)
	}
	q.Operation = "vision"
	settleQuote(&r, []quote{q})
	if r.Cost != nil {
		t.Fatal("a vision operation used the text tariff")
	}
}

// 如果无法唯一确定本次使用的计费操作，应保留未知状态，不能任选一项报价。
func TestPricingAmbiguousOperationIsNotCharged(t *testing.T) {
	q := quote{ModelID: "x", Operation: "chat", Rates: []UsagePrice{{Currency: "CNY", Input: 1}}}
	v := q
	v.Operation = "vision"
	r := UsageRecord{ModelID: "x", Status: "completed"}
	settleQuote(&r, []quote{q, v})
	if r.Cost != nil || r.Price == nil || r.Price.Reason != "无法唯一匹配操作" {
		t.Fatal("ambiguous price", r.Price)
	}
}
