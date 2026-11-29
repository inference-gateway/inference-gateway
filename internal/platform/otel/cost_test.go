package otel

import (
	"context"
	"testing"

	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"

	attribute "go.opentelemetry.io/otel/attribute"
	metricdata "go.opentelemetry.io/otel/sdk/metric/metricdata"
	semconv "go.opentelemetry.io/otel/semconv/v1.41.0"
)

const (
	costMetricName = "inference_gateway.cost.usd"
	testCostTeam   = "platform"
	testProvider   = "anthropic"
	testModel      = "anthropic/claude-fable-5-2"
	testInputCost  = 0.25
	testOutputCost = 1.5
	costDelta      = 1e-9
)

func TestRecordCost(t *testing.T) {
	o, reader := newTestTelemetry(t)

	o.RecordCost(context.Background(), SourceGateway, testCostTeam, testProvider, testModel, testInputCost, testOutputCost)
	o.RecordCost(context.Background(), SourceGateway, testCostTeam, testProvider, testModel, testInputCost, testOutputCost)

	m, ok := findMetric(collect(t, reader), costMetricName)
	require.True(t, ok)
	sum, ok := m.Data.(metricdata.Sum[float64])
	require.True(t, ok)
	assert.True(t, sum.IsMonotonic)
	require.Len(t, sum.DataPoints, 2)

	byTokenType := map[string]float64{}
	for _, dp := range sum.DataPoints {
		tokenType, found := dp.Attributes.Value(semconv.GenAITokenTypeKey)
		require.True(t, found)
		byTokenType[tokenType.AsString()] = dp.Value
		assertAttr(t, dp.Attributes, sourceKey, SourceGateway)
		assertAttr(t, dp.Attributes, teamKey, testCostTeam)
		assertAttr(t, dp.Attributes, semconv.GenAIProviderNameKey, testProvider)
		assertAttr(t, dp.Attributes, semconv.GenAIRequestModelKey, testModel)
	}
	assert.InDelta(t, 2*testInputCost, byTokenType[semconv.GenAITokenTypeInput.Value.AsString()], costDelta)
	assert.InDelta(t, 2*testOutputCost, byTokenType[semconv.GenAITokenTypeOutput.Value.AsString()], costDelta)
}

func TestRecordCostDefaultsTeam(t *testing.T) {
	o, reader := newTestTelemetry(t)

	o.RecordCost(context.Background(), SourceGateway, "", testProvider, testModel, testInputCost, testOutputCost)

	m, ok := findMetric(collect(t, reader), costMetricName)
	require.True(t, ok)
	sum, ok := m.Data.(metricdata.Sum[float64])
	require.True(t, ok)
	for _, dp := range sum.DataPoints {
		assertAttr(t, dp.Attributes, teamKey, TeamUnknown)
	}
}

func assertAttr(t *testing.T, set attribute.Set, key attribute.Key, want string) {
	t.Helper()
	value, found := set.Value(key)
	require.True(t, found, string(key))
	assert.Equal(t, want, value.AsString())
}
