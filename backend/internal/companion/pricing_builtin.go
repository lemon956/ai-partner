package companion

import "time"

const arkPublicLink = "https://docs.volcengine.com/docs/ark/model-pricing?lang=zh"
const arkActivationLink = "https://docs.volcengine.com/docs/ark/get-model-activation-api?lang=zh"

var officialLinks = map[string]string{
	"ark":        "https://docs.volcengine.com/docs/ark/list-model-prices-api?lang=zh",
	"doubao":     "https://docs.volcengine.com/docs/doubao-voice/billing-instructions?lang=zh",
	"deepseek":   "https://api-docs.deepseek.com/zh-cn/quick_start/pricing/",
	"openrouter": "https://openrouter.ai/models",
	"openai":     "https://developers.openai.com/api/docs/pricing",
	"bailian":    "https://help.aliyun.com/zh/model-studio/model-pricing",
	"claude":     "https://platform.claude.com/docs/en/about-claude/pricing",
	"gemini":     "https://ai.google.dev/gemini-api/docs/pricing",
	"tokenhub":   "https://cloud.tencent.com/document/product/1823/130055",
	"azure":      "https://learn.microsoft.com/en-us/rest/api/cost-management/retail-prices/azure-retail-prices",
	"gcp":        "https://docs.cloud.google.com/billing/docs/reference/rest/v1/services.skus/list",
}

// Versioned public, standard synchronous list rates. Only exact product IDs
// are recognized. Plans, private quotations and subscriptions are not inferred.
// 内置费率按服务来源和模型版本匹配，变更时应同步核对来源、单位与阶梯范围。
func builtinRates(source, id, thinking string) []UsagePrice {
	var out []UsagePrice
	currency := "CNY"
	if source == "claude" || source == "gemini" || source == "openai" {
		currency = "USD"
	}
	add := func(tier string, input, output, cached float64) *UsagePrice {
		p := UsagePrice{Currency: currency, Input: input, Output: output, Cached: max(0, cached), RateDetails: RateDetails{
			Version: "public-2026-12-23", Updated: "2026-12-23T00:00:00Z", Tier: tier, UnknownCache: cached < 0}}
		out = append(out, p)
		return &out[len(out)-1]
	}
	standard := "标准按量"
	switch source {
	case "ark":
		switch id {
		case "doubao-seed-character-260628":
			add("公开价 · 输入 ≤ 32K", .8, 2, .16).MaxInput = 32768
			p := add("公开价 · 32K < 输入 ≤ 128K", 1.2, 6, .16)
			p.MinInput, p.MaxInput = 32768, 131072
		case "deepseek-v4-1-flash-261017":
			// Ark's time ranges are account metadata. Without them, show
			// the regular peak list price explicitly as a conservative estimate.
			add("公开价 · 按高峰价估算，未扣闲时优惠", 2, 8, .04)
		case "doubao-embedding-vision-251215":
			add("公开价 · 仅文本向量", .70, 0, -1).NoOutput = true
		case "doubao-seedream-5-5-261028":
			p := add("公开价 · 按每张输出图像素分档", 0, 0, 0)
			p.Unit, p.UnitPrice, p.InputImage = "images", .52, .05
			p.ImageTiers = []imagePriceTier{{2610000, .13}, {4630000, .23}, {8300000, .52}}
		case "doubao-seed-audio-1-5-261128":
			p := add("公开价 · 文生音频，按实际秒数折算", 0, 0, 0)
			p.Unit, p.UnitPrice = "generated_audio_seconds", 1
		}
		for i := range out {
			out[i].Version = "ark-public-2026-12-24"
			out[i].Updated = "2026-12-24T00:00:00+08:00"
		}
	case "openai":
		switch id {
		case "gpt-5.4-mini":
			add(standard, .75, 4.5, .075)
		case "gpt-5.4-nano":
			add(standard, .2, 1.25, .02)
		case "gpt-4.1", "gpt-4.1-2025-04-14":
			add(standard, 2, 8, .5)
		case "gpt-4.1-mini", "gpt-4.1-mini-2025-04-14":
			add(standard, .4, 1.6, .1)
		case "gpt-4o-mini", "gpt-4o-mini-2024-07-18":
			add(standard, .15, .6, .075)
		case "text-embedding-3-small":
			add(standard, .02, 0, -1).NoOutput = true
		case "text-embedding-3-large":
			add(standard, .13, 0, -1).NoOutput = true
		}
	case "claude":
		switch id {
		case "claude-sonnet-4-6", "claude-sonnet-4-5", "claude-sonnet-4-5-20250929", "claude-sonnet-4-20250514":
			p := add(standard, 3, 15, .3)
			p.Write = 3.75
			p.Hour = 6
		case "claude-haiku-4-5", "claude-haiku-4-5-20251001":
			p := add(standard, 1, 5, .1)
			p.Write = 1.25
			p.Hour = 2
		}
	case "gemini":
		switch id {
		case "gemini-2.5-pro":
			add("付费档 · 输入 ≤ 200,000", 1.25, 10, .125).MaxInput = 200000
			add("付费档 · 输入 > 200,000", 2.5, 15, .25).MinInput = 200000
		case "gemini-2.5-flash":
			add("付费档 · 非音频输入", .3, 2.5, .03)
		}
	case "bailian":
		switch id {
		case "qwen-plus", "qwen-plus-latest", "qwen-plus-2025-12-01":
			rates := [3]float64{2, 20, 48}
			label := "非思考"
			if thinking == "enabled" {
				rates = [3]float64{8, 24, 64}
				label = "思考"
			}
			add(label+" · 输入 ≤ 128K", .8, rates[0], -1).MaxInput = 128000
			p := add(label+" · 128K < 输入 ≤ 256K", 2.4, rates[1], -1)
			p.MinInput = 128000
			p.MaxInput = 256000
			p = add(label+" · 256K < 输入 ≤ 1M", 4.8, rates[2], -1)
			p.MinInput = 256000
			p.MaxInput = 1000000
		}
	case "tokenhub":
		switch id {
		case "hy4-flash":
			add(standard, .5, 2, .02)
		case "hy4", "hy4-preview":
			add(standard, 6, 18, .3)
		case "hy3":
			add(standard, 1, 4, .25)
		}
	case "deepseek":
		switch id {
		case "deepseek-flash", "deepseek-v4-flash", "deepseek-v4-flash-vision-exp":
			add("北京时间 · 高峰", 2, 8, .04).Window = "peak"
			add("北京时间 · 空闲", 1, 4, .02).Window = "off"
		case "deepseek-v4-pro":
			add("北京时间 · 高峰", 9, 27, .30).Window = "peak"
			add("北京时间 · 空闲", 4.5, 13.5, .15).Window = "off"
		}
	case "doubao":
		unit := func(tier, kind string, n float64) { p := add(tier, 0, 0, 0); p.Unit = kind; p.UnitPrice = n }
		switch id {
		case "volc.seedasr.sauc.duration", "seed-asr-realtime-2.0":
			unit("流式识别 2.0 · 1 元/小时", "audio_seconds", 1.0/3600)
		case "volc.seedasr.auc":
			unit("录音识别 2.0 · 0.8 元/小时", "audio_seconds", .8/3600)
		case "volc.bigasr.auc_turbo", "volc.bigasr.sauc.duration":
			unit("按时长 · 4.5 元/小时", "audio_seconds", 4.5/3600)
		case "doubao-seed-tts-3.0":
			unit("合成 3.0 · 1.5 元/万字符", "characters", .00015)
		case "seed-tts-2.0", "seed-icl-2.0":
			unit("合成 2.0 · 3 元/万字符", "characters", .0003)
		}
	}
	return out
}

// 识别报价适用的时段，避免使用不同时间窗口下的价格进行结算。
func deepseekWindow(at time.Time) string {
	t := at.In(time.FixedZone("CST", 8*3600))
	h := t.Hour()
	if t.Weekday() == time.Sunday || t.Weekday() == time.Saturday || h < 9 || h >= 18 || h >= 12 && h < 14 {
		return "off"
	}
	day := int(t.Month())*100 + t.Day()
	// Published PRC holidays. Never silently assume an unreviewed year.
	switch t.Year() {
	case 2026:
		if day <= 103 || day >= 215 && day <= 223 || day >= 404 && day <= 406 || day >= 501 && day <= 505 || day >= 619 && day <= 621 || day >= 925 && day <= 927 || day >= 1001 && day <= 1007 {
			return "off"
		}
	case 2027:
		if day <= 103 || day >= 205 && day <= 213 || day >= 403 && day <= 405 || day >= 501 && day <= 505 || day == 609 || day == 915 || day >= 1001 && day <= 1007 {
			return "off"
		}
	default:
		return ""
	}
	return "peak"
}
