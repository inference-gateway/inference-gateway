package modelsdev

import (
	"testing"

	assert "github.com/stretchr/testify/assert"

	types "github.com/inference-gateway/inference-gateway/providers/types"
)

const (
	testInputRate     = "0.000003"
	testOutputRate    = "0.000015"
	testCacheReadRate = "0.0000003"
	costDelta         = 1e-12
)

func testPricing() *types.Pricing {
	cacheRead := testCacheReadRate
	return &types.Pricing{
		Currency:          costCurrency,
		InputPerToken:     testInputRate,
		OutputPerToken:    testOutputRate,
		CacheReadPerToken: &cacheRead,
	}
}

func TestEstimateCost(t *testing.T) {
	subscription := true
	withoutCacheRate := testPricing()
	withoutCacheRate.CacheReadPerToken = nil

	tests := []struct {
		name       string
		pricing    *types.Pricing
		usage      TokenUsage
		wantOK     bool
		wantInput  float64
		wantOutput float64
	}{
		{
			name:       "input and output tokens",
			pricing:    testPricing(),
			usage:      TokenUsage{Input: 1000, Output: 500},
			wantOK:     true,
			wantInput:  0.003,
			wantOutput: 0.0075,
		},
		{
			name:      "cached input priced at the cache read rate",
			pricing:   testPricing(),
			usage:     TokenUsage{Input: 1000, CachedInput: 400},
			wantOK:    true,
			wantInput: 600*0.000003 + 400*0.0000003,
		},
		{
			name:      "cached input without a cache rate priced as input",
			pricing:   withoutCacheRate,
			usage:     TokenUsage{Input: 1000, CachedInput: 400},
			wantOK:    true,
			wantInput: 0.003,
		},
		{
			name:      "cached count above input is clamped",
			pricing:   testPricing(),
			usage:     TokenUsage{Input: 100, CachedInput: 500},
			wantOK:    true,
			wantInput: 100 * 0.0000003,
		},
		{
			name:    "unknown model",
			pricing: nil,
			usage:   TokenUsage{Input: 1000},
		},
		{
			name:    "subscription model",
			pricing: &types.Pricing{Currency: costCurrency, InputPerToken: "0", OutputPerToken: "0", Subscription: &subscription},
			usage:   TokenUsage{Input: 1000},
		},
		{
			name:    "other currency",
			pricing: &types.Pricing{Currency: "EUR", InputPerToken: testInputRate, OutputPerToken: testOutputRate},
			usage:   TokenUsage{Input: 1000},
		},
		{
			name:    "unparsable rate",
			pricing: &types.Pricing{Currency: costCurrency, InputPerToken: "n/a", OutputPerToken: testOutputRate},
			usage:   TokenUsage{Input: 1000},
		},
		{
			name:    "negative rate",
			pricing: &types.Pricing{Currency: costCurrency, InputPerToken: "-1", OutputPerToken: testOutputRate},
			usage:   TokenUsage{Input: 1000},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cost, ok := EstimateCost(tt.pricing, tt.usage)
			assert.Equal(t, tt.wantOK, ok)
			assert.InDelta(t, tt.wantInput, cost.Input, costDelta)
			assert.InDelta(t, tt.wantOutput, cost.Output, costDelta)
		})
	}
}

// TestEstimateCostFromModelsTable checks every USD-priced row of the committed
// table prices, so a sync can't ship a rate the cost estimate rejects.
func TestEstimateCostFromModelsTable(t *testing.T) {
	priced := 0
	for provider, catalog := range catalogs() {
		for model, meta := range catalog.rows {
			if !isPerTokenUSD(meta.Pricing) {
				continue
			}
			_, ok := EstimateCost(meta.Pricing, TokenUsage{Input: 1, Output: 1})
			assert.True(t, ok, "%s/%s", provider, model)
			priced++
		}
	}
	assert.Positive(t, priced)
}
