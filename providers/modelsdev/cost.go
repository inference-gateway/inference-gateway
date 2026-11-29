package modelsdev

import (
	"strconv"

	types "github.com/inference-gateway/inference-gateway/providers/types"
)

// costCurrency is the only currency EstimateCost prices in - rows quoted in
// any other currency yield no cost rather than a mislabelled one.
const costCurrency = "USD"

// priceBitSize is the float precision per-token price strings parse into.
const priceBitSize = 64

// TokenUsage counts the tokens one request billed. CachedInput is the share
// of Input the provider served from its prompt cache.
type TokenUsage struct {
	Input       int64
	CachedInput int64
	Output      int64
}

// Cost is the estimated USD price of one request, split by token type.
type Cost struct {
	Input  float64
	Output float64
}

// EstimateCost prices usage at the model's per-token rates. Cached input is
// priced at the cache-read rate when one is published, else at the input rate.
// It reports false when the model has no USD per-token price (unknown model,
// subscription-gated model, other currency or unparsable rate).
func EstimateCost(pricing *types.Pricing, usage TokenUsage) (Cost, bool) {
	if !isPerTokenUSD(pricing) {
		return Cost{}, false
	}
	inputRate, inputOK := parseRate(pricing.InputPerToken)
	outputRate, outputOK := parseRate(pricing.OutputPerToken)
	if !inputOK || !outputOK {
		return Cost{}, false
	}
	cacheReadRate := inputRate
	if pricing.CacheReadPerToken != nil {
		if rate, ok := parseRate(*pricing.CacheReadPerToken); ok {
			cacheReadRate = rate
		}
	}
	cached := min(max(usage.CachedInput, 0), usage.Input)
	return Cost{
		Input:  float64(usage.Input-cached)*inputRate + float64(cached)*cacheReadRate,
		Output: float64(usage.Output) * outputRate,
	}, true
}

// isPerTokenUSD reports whether pricing carries usable USD per-token rates.
func isPerTokenUSD(pricing *types.Pricing) bool {
	if pricing == nil || pricing.Currency != costCurrency {
		return false
	}
	return pricing.Subscription == nil || !*pricing.Subscription
}

// parseRate parses a non-negative per-token price string.
func parseRate(rate string) (float64, bool) {
	value, err := strconv.ParseFloat(rate, priceBitSize)
	if err != nil || value < 0 {
		return 0, false
	}
	return value, true
}
