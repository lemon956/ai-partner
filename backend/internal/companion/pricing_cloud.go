package companion

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// A meter ID alone cannot identify an inference operation. Require both
// meters, exact region, currency, token unit and a single current rate.
// 将区域和输入、输出商品编号映射到云平台报价，校验计价单位和生效日期后才接受。
func (b *pricingBatch) cloudRate(ctx context.Context, q quote) (UsagePrice, error) {
	t := q.target
	p := UsagePrice{Currency: "USD"}
	p.UnknownCache = true
	p.Tier = t.Region + " · " + t.InputSKU + " / " + t.OutputSKU
	meters := map[string]float64{}
	var effective time.Time
	accept := func(id, unit, date string, price float64) error {
		if _, ok := meters[id]; ok {
			return invalidQuote
		}
		if date != "" {
			at, err := time.Parse(time.RFC3339, date)
			if err != nil || at.After(b.now) {
				return invalidQuote
			}
			if at.After(effective) {
				effective = at
			}
		}
		switch strings.ToLower(strings.ReplaceAll(unit, " ", "")) {
		case "1", "token", "tokens", "1token", "1tokens":
			price *= 1e6
		case "1k", "1000", "1ktokens", "1000tokens":
			price *= 1000
		case "1m", "1mtokens", "1000000tokens", "1milliontokens":
		default:
			return invalidQuote
		}
		if !finitePrice(price) {
			return invalidQuote
		}
		meters[id] = price
		return nil
	}
	if q.Source == "azure" {
		for _, id := range []string{t.InputSKU, t.OutputSKU} {
			args := url.Values{"$filter": {"armRegionName eq '" + t.Region + "' and meterId eq '" + id + "' and priceType eq 'Consumption'"}}
			var page struct {
				NextPageLink string
				Items        []struct {
					MeterID, ArmRegionName, CurrencyCode, Type, UnitOfMeasure, EffectiveStartDate string
					RetailPrice                                                                   *float64
					TierMinimumUnits                                                              float64
				}
			}
			if err := b.fetch(ctx, "https://prices.azure.com/api/retail/prices?"+args.Encode(), nil, nil, &page); err != nil {
				return p, err
			}
			if page.NextPageLink != "" {
				return p, invalidQuote
			}
			for _, item := range page.Items {
				if item.MeterID != id || item.ArmRegionName != t.Region || item.Type != "Consumption" || item.CurrencyCode != "USD" {
					continue
				}
				if item.TierMinimumUnits != 0 || item.RetailPrice == nil {
					return p, invalidQuote
				}
				if err := accept(id, item.UnitOfMeasure, item.EffectiveStartDate, *item.RetailPrice); err != nil {
					return p, err
				}
			}
		}
	} else {
		h := http.Header{"X-Goog-Api-Key": []string{q.key}}
		args := url.Values{"currencyCode": {"USD"}, "pageSize": {"5000"}}
		for i := 0; i < 20; i++ {
			var page struct {
				NextPageToken string
				Skus          []struct {
					SkuID          string
					ServiceRegions []string
					PricingInfo    []struct {
						EffectiveTime     string
						PricingExpression struct {
							UsageUnit   string
							TieredRates []struct {
								StartUsageAmount float64
								UnitPrice        struct {
									CurrencyCode, Units string
									Nanos               int64
								}
							}
						}
					}
				}
			}
			address := "https://cloudbilling.googleapis.com/v1/services/" + q.Listing + "/skus?" + args.Encode()
			if err := b.fetch(ctx, address, nil, h, &page); err != nil {
				return p, err
			}
			for _, item := range page.Skus {
				if item.SkuID != t.InputSKU && item.SkuID != t.OutputSKU || !containsString(item.ServiceRegions, t.Region) {
					continue
				}
				if len(item.PricingInfo) != 1 {
					return p, invalidQuote
				}
				info := item.PricingInfo[0]
				exp := info.PricingExpression
				if len(exp.TieredRates) != 1 || exp.TieredRates[0].StartUsageAmount != 0 {
					return p, invalidQuote
				}
				money := exp.TieredRates[0].UnitPrice
				if money.CurrencyCode != "USD" {
					return p, invalidQuote
				}
				n, err := strconv.ParseInt(money.Units, 10, 64)
				if err != nil || money.Nanos < 0 || money.Nanos >= 1e9 {
					return p, invalidQuote
				}
				if err = accept(item.SkuID, exp.UsageUnit, info.EffectiveTime, float64(n)+float64(money.Nanos)/1e9); err != nil {
					return p, err
				}
			}
			if page.NextPageToken == "" || len(meters) == 2 {
				break
			}
			args.Set("pageToken", page.NextPageToken)
		}
	}
	if len(meters) != 2 {
		return p, invalidQuote
	}
	if !effective.IsZero() {
		p.Start = effective.Format(time.RFC3339)
	}
	p.Input = meters[t.InputSKU]
	p.Output = meters[t.OutputSKU]
	return p, nil
}
