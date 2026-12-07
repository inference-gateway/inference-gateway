package tests

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
	gomock "go.uber.org/mock/gomock"

	mocks "github.com/inference-gateway/inference-gateway/tests/mocks"

	middlewares "github.com/inference-gateway/inference-gateway/api/middlewares"
	config "github.com/inference-gateway/inference-gateway/config"
	logger "github.com/inference-gateway/inference-gateway/internal/platform/logger"
	otel "github.com/inference-gateway/inference-gateway/internal/platform/otel"
	modelsdev "github.com/inference-gateway/inference-gateway/providers/modelsdev"
)

const (
	pricedProvider     = "anthropic"
	pricedModel        = "claude-fable-5-2"
	pricedGatewayModel = pricedProvider + "/" + pricedModel
	unpricedModel      = "ollama/no-such-model"
	costTestDelta      = 1e-12
)

// serveChatCompletion runs one chat completion through the telemetry
// middleware against a handler that answers with responseBody.
func serveChatCompletion(t *testing.T, telemetry *mocks.MockOpenTelemetry, model, responseBody string) {
	t.Helper()

	router := http.NewServeMux()
	router.HandleFunc("POST "+middlewares.ChatCompletionsPath, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(responseBody))
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, middlewares.ChatCompletionsPath, bytes.NewReader([]byte(`{"model":"`+model+`"}`)))
	req.Header.Set("Content-Type", "application/json")

	middlewares.NewTelemetryMiddleware(config.Config{}, telemetry, logger.NewNoopLogger()).Middleware()(router).ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
}

func expectRequestAndTokenMetrics(telemetry *mocks.MockOpenTelemetry) {
	telemetry.EXPECT().RecordRequestDuration(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	telemetry.EXPECT().RecordTokenUsage(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
}

// TestTelemetryRecordsCost asserts a priced model's usage, including cached
// prompt tokens, is recorded at the models.dev rates.
func TestTelemetryRecordsCost(t *testing.T) {
	cacheRead := "0.0000003"
	pricing := communityPricing("0.000003", "0.000015")
	pricing.CacheReadPerToken = &cacheRead
	t.Cleanup(modelsdev.Stub(map[string]modelsdev.Entry{pricedGatewayModel: {Pricing: pricing}}))

	ctrl := gomock.NewController(t)
	telemetry := mocks.NewMockOpenTelemetry(ctrl)
	expectRequestAndTokenMetrics(telemetry)

	want, ok := modelsdev.EstimateCost(modelsdev.Lookup(pricedGatewayModel).Pricing, modelsdev.TokenUsage{Input: 1000, CachedInput: 200, Output: 300})
	require.True(t, ok)

	var gotInput, gotOutput float64
	telemetry.EXPECT().
		RecordCost(gomock.Any(), otel.SourceGateway, otel.TeamUnknown, pricedProvider, pricedGatewayModel, gomock.Any(), gomock.Any()).
		Do(func(_ any, _, _, _, _ string, input, output float64) {
			gotInput, gotOutput = input, output
		}).
		Times(1)

	serveChatCompletion(t, telemetry, pricedGatewayModel,
		`{"choices":[],"usage":{"prompt_tokens":1000,"completion_tokens":300,"total_tokens":1300,"prompt_tokens_details":{"cached_tokens":200}}}`)

	assert.InDelta(t, want.Input, gotInput, costTestDelta)
	assert.InDelta(t, want.Output, gotOutput, costTestDelta)
	assert.Positive(t, gotInput)
	assert.Positive(t, gotOutput)
}

// TestTelemetrySkipsCostWithoutPrice asserts unpriced models and responses
// without usage record no cost.
func TestTelemetrySkipsCostWithoutPrice(t *testing.T) {
	tests := []struct {
		name     string
		model    string
		response string
	}{
		{name: "unpriced model", model: unpricedModel, response: `{"choices":[],"usage":{"prompt_tokens":10,"completion_tokens":5,"total_tokens":15}}`},
		{name: "no usage", model: pricedGatewayModel, response: `{"choices":[]}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			telemetry := mocks.NewMockOpenTelemetry(ctrl)
			expectRequestAndTokenMetrics(telemetry)
			telemetry.EXPECT().RecordCost(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Times(0)

			serveChatCompletion(t, telemetry, tt.model, tt.response)
		})
	}
}
