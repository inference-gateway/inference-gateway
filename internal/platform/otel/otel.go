//go:generate mockgen -source=otel.go -destination=../../../tests/mocks/otel.go -package=mocks
package otel

import (
	"cmp"
	"context"
	"errors"
	"net/url"

	otelapi "go.opentelemetry.io/otel"
	attribute "go.opentelemetry.io/otel/attribute"
	otlptracehttp "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	prometheus "go.opentelemetry.io/otel/exporters/prometheus"
	metric "go.opentelemetry.io/otel/metric"
	propagation "go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	resource "go.opentelemetry.io/otel/sdk/resource"
	trace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.41.0"
	colmetricspb "go.opentelemetry.io/proto/otlp/collector/metrics/v1"

	config "github.com/inference-gateway/inference-gateway/config"
	logger "github.com/inference-gateway/inference-gateway/internal/platform/logger"
)

// SourceGateway is the source attribute value for metrics recorded by the
// gateway itself - pushed metrics must carry a different source.
const SourceGateway = "gateway"

// TeamUnknown is the team attribute value used when no organizational unit can
// be attributed to a measurement. Defaulting to it (instead of dropping the
// label) keeps the label present on every series so dashboards stay stable.
const TeamUnknown = "unknown"

// sourceKey labels every series with where the measurement came from,
// distinguishing gateway-observed traffic from subscription clients pushing
// via the OTLP endpoint.
const sourceKey = attribute.Key("source")

// teamKey attributes a measurement to an organizational unit (team or
// department) so usage and failures can be broken down per team.
const teamKey = attribute.Key("team")

// IngestResult summarizes an OTLP push ingestion.
type IngestResult struct {
	AcceptedDataPoints int64
	RejectedDataPoints int64
	ErrorMessage       string
}

// OpenTelemetry defines the operations for telemetry
type OpenTelemetry interface {
	Init(config config.Config, logger logger.Logger) error

	RecordTokenUsage(ctx context.Context, source, team, provider, model string, inputTokens, outputTokens int64)

	// RecordCost adds the estimated USD cost of one request, split into its
	// input and output token cost, to inference_gateway_cost_usd_total.
	RecordCost(ctx context.Context, source, team, provider, model string, inputCost, outputCost float64)

	RecordRequestDuration(ctx context.Context, source, team, provider, model, errorType string, seconds float64)
	RecordToolCall(ctx context.Context, source, team, provider, model, toolType, toolName string)
	RecordGuardrail(ctx context.Context, source, phase, action, path, model string)

	// RecordA2ARequest counts one relayed A2A call and its duration - status is
	// "ok" or the JSON-RPC error code the client got.
	RecordA2ARequest(ctx context.Context, alias, method, status string, seconds float64)

	// IngestMetrics maps an OTLP push payload onto the gateway's instruments.
	IngestMetrics(ctx context.Context, req *colmetricspb.ExportMetricsServiceRequest) IngestResult

	ShutDown(ctx context.Context) error
}

// OpenTelemetryImpl holds the gateway's GenAI semantic-convention, tool-call,
// guardrail and A2A instruments, each field named after the metric it records.
// clientOperationDuration, clientTimeToFirstChunk, serverTimeToFirstToken and
// executeToolDuration are fed only by metrics pushed to /v1/metrics.
type OpenTelemetryImpl struct {
	logger         logger.Logger
	meterProvider  *sdkmetric.MeterProvider
	tracerProvider *trace.TracerProvider
	meter          metric.Meter

	tokenUsageHistogram     metric.Int64Histogram
	costCounter             metric.Float64Counter
	serverRequestDuration   metric.Float64Histogram
	clientOperationDuration metric.Float64Histogram
	clientTimeToFirstChunk  metric.Float64Histogram
	serverTimeToFirstToken  metric.Float64Histogram
	executeToolDuration     metric.Float64Histogram
	toolCallCounter         metric.Int64Counter
	guardrailCounter        metric.Int64Counter
	a2aRequestCounter       metric.Int64Counter
	a2aRequestDuration      metric.Float64Histogram
}

// A2A relay attribute keys, exported as the alias, method and status labels of
// a2a_requests_total and a2a_request_duration_seconds.
const (
	a2aAliasKey  = attribute.Key("alias")
	a2aMethodKey = attribute.Key("method")
	a2aStatusKey = attribute.Key("status")
)

// TracesEndpointURL appends the OTLP traces path to a path-less endpoint URL.
// otel-go 1.45.0 stopped appending the default /v1/traces in WithEndpointURL,
// so a bare TELEMETRY_TRACING_OTLP_ENDPOINT like http://localhost:4318 would
// silently export to "/" instead.
func TracesEndpointURL(endpoint string) string {
	u, err := url.Parse(endpoint)
	if err != nil || (u.Path != "" && u.Path != "/") {
		return endpoint
	}
	joined, err := url.JoinPath(endpoint, "v1/traces")
	if err != nil {
		return endpoint
	}
	return joined
}

// Semconv-recommended bucket boundaries: durations in seconds, token counts in powers of 4.
var (
	durationBoundaries = []float64{0.01, 0.02, 0.04, 0.08, 0.16, 0.32, 0.64, 1.28, 2.56, 5.12, 10.24, 20.48, 40.96, 81.92}
	tokenBoundaries    = []float64{1, 4, 16, 64, 256, 1024, 4096, 16384, 65536, 262144, 1048576, 4194304, 16777216, 67108864}
)

func (o *OpenTelemetryImpl) Init(cfg config.Config, log logger.Logger) error {
	o.logger = log

	o.logger.Info("initializing opentelemetry",
		"service_name", config.APPLICATION_NAME,
		"version", config.VERSION,
		"environment", cfg.Environment)

	exporter, err := prometheus.New()
	if err != nil {
		o.logger.Error("failed to create prometheus exporter", err)
		return err
	}

	res := resource.NewWithAttributes(
		semconv.SchemaURL,
		semconv.ServiceName(config.APPLICATION_NAME),
		semconv.ServiceVersion(config.VERSION),
		semconv.DeploymentEnvironmentNameKey.String(cfg.Environment),
	)

	o.meterProvider = sdkmetric.NewMeterProvider(
		sdkmetric.WithResource(res),
		sdkmetric.WithReader(exporter),
		sdkmetric.WithView(metricViews()...),
	)

	otelapi.SetMeterProvider(o.meterProvider)

	if err := o.initInstruments(o.meterProvider); err != nil {
		return err
	}

	if cfg.Telemetry.TracingEnabled {
		traceExporter, err := otlptracehttp.New(context.Background(),
			otlptracehttp.WithEndpointURL(TracesEndpointURL(cfg.Telemetry.TracingOtlpEndpoint)))
		if err != nil {
			o.logger.Error("failed to create otlp trace exporter", err)
			return err
		}

		o.tracerProvider = trace.NewTracerProvider(
			trace.WithResource(res),
			trace.WithBatcher(traceExporter),
		)
		otelapi.SetTracerProvider(o.tracerProvider)
		otelapi.SetTextMapPropagator(propagation.TraceContext{})

		o.logger.Info("opentelemetry tracing enabled",
			"otlp_endpoint", cfg.Telemetry.TracingOtlpEndpoint)
	}

	o.logger.Info("opentelemetry initialization completed successfully",
		"prometheus_endpoint", "/metrics")

	return nil
}

func metricViews() []sdkmetric.View {
	durationView := sdkmetric.NewView(
		sdkmetric.Instrument{Kind: sdkmetric.InstrumentKindHistogram, Unit: "s"},
		sdkmetric.Stream{Aggregation: sdkmetric.AggregationExplicitBucketHistogram{
			Boundaries: durationBoundaries,
		}},
	)
	tokenView := sdkmetric.NewView(
		sdkmetric.Instrument{Name: "gen_ai.client.token.usage"},
		sdkmetric.Stream{Aggregation: sdkmetric.AggregationExplicitBucketHistogram{
			Boundaries: tokenBoundaries,
		}},
	)
	return []sdkmetric.View{durationView, tokenView}
}

// initInstruments creates the instruments on the given provider. Split from
// Init so tests can use a manual reader instead of the Prometheus exporter.
func (o *OpenTelemetryImpl) initInstruments(provider *sdkmetric.MeterProvider) error {
	o.meter = provider.Meter(config.APPLICATION_NAME)

	var errs [11]error

	o.tokenUsageHistogram, errs[0] = o.meter.Int64Histogram("gen_ai.client.token.usage",
		metric.WithDescription("Number of input and output tokens used per operation"),
		metric.WithUnit("{token}"))

	o.serverRequestDuration, errs[1] = o.meter.Float64Histogram("gen_ai.server.request.duration",
		metric.WithDescription("Generative AI server request duration"),
		metric.WithUnit("s"))

	o.clientOperationDuration, errs[2] = o.meter.Float64Histogram("gen_ai.client.operation.duration",
		metric.WithDescription("GenAI operation duration as observed by the client"),
		metric.WithUnit("s"))

	o.clientTimeToFirstChunk, errs[3] = o.meter.Float64Histogram("gen_ai.client.operation.time_to_first_chunk",
		metric.WithDescription("Time to receive the first chunk of a streaming response"),
		metric.WithUnit("s"))

	o.serverTimeToFirstToken, errs[4] = o.meter.Float64Histogram("gen_ai.server.time_to_first_token",
		metric.WithDescription("Time to generate the first token of a response"),
		metric.WithUnit("s"))

	o.executeToolDuration, errs[5] = o.meter.Float64Histogram("gen_ai.execute_tool.duration",
		metric.WithDescription("GenAI tool execution duration"),
		metric.WithUnit("s"))

	o.toolCallCounter, errs[6] = o.meter.Int64Counter("inference_gateway.tool_calls",
		metric.WithDescription("Number of tool calls observed in model responses"),
		metric.WithUnit("{call}"))

	o.guardrailCounter, errs[7] = o.meter.Int64Counter("inference_gateway.guardrails",
		metric.WithDescription("Number of guardrail evaluations"),
		metric.WithUnit("{evaluation}"))

	o.a2aRequestCounter, errs[8] = o.meter.Int64Counter("a2a.requests",
		metric.WithDescription("Number of A2A calls relayed to agents"),
		metric.WithUnit("{request}"))

	o.a2aRequestDuration, errs[9] = o.meter.Float64Histogram("a2a.request.duration",
		metric.WithDescription("Duration of A2A calls relayed to agents"),
		metric.WithUnit("s"))

	o.costCounter, errs[10] = o.meter.Float64Counter("inference_gateway.cost.usd",
		metric.WithDescription("Estimated cost of input and output tokens in US dollars, priced from the models.dev table"),
		metric.WithUnit("{USD}"))

	for _, err := range errs {
		if err != nil {
			if o.logger != nil {
				o.logger.Error("failed to create metric", err)
			}
			return err
		}
	}

	return nil
}

func (o *OpenTelemetryImpl) RecordTokenUsage(ctx context.Context, source, team, provider, model string, inputTokens, outputTokens int64) {
	base := []attribute.KeyValue{
		sourceKey.String(source),
		teamKey.String(cmp.Or(team, TeamUnknown)),
		semconv.GenAIOperationNameChat,
		semconv.GenAIProviderNameKey.String(provider),
		semconv.GenAIRequestModel(model),
	}

	o.tokenUsageHistogram.Record(ctx, inputTokens,
		metric.WithAttributes(append(base, semconv.GenAITokenTypeInput)...))
	o.tokenUsageHistogram.Record(ctx, outputTokens,
		metric.WithAttributes(append(base, semconv.GenAITokenTypeOutput)...))
}

func (o *OpenTelemetryImpl) RecordCost(ctx context.Context, source, team, provider, model string, inputCost, outputCost float64) {
	base := []attribute.KeyValue{
		sourceKey.String(source),
		teamKey.String(cmp.Or(team, TeamUnknown)),
		semconv.GenAIOperationNameChat,
		semconv.GenAIProviderNameKey.String(provider),
		semconv.GenAIRequestModel(model),
	}

	o.costCounter.Add(ctx, inputCost,
		metric.WithAttributes(append(base, semconv.GenAITokenTypeInput)...))
	o.costCounter.Add(ctx, outputCost,
		metric.WithAttributes(append(base, semconv.GenAITokenTypeOutput)...))
}

func (o *OpenTelemetryImpl) RecordRequestDuration(ctx context.Context, source, team, provider, model, errorType string, seconds float64) {
	attributes := []attribute.KeyValue{
		sourceKey.String(source),
		teamKey.String(cmp.Or(team, TeamUnknown)),
		semconv.GenAIOperationNameChat,
		semconv.GenAIProviderNameKey.String(provider),
		semconv.GenAIRequestModel(model),
	}
	if errorType != "" {
		attributes = append(attributes, semconv.ErrorTypeKey.String(errorType))
	}

	o.serverRequestDuration.Record(ctx, seconds, metric.WithAttributes(attributes...))
}

func (o *OpenTelemetryImpl) RecordToolCall(ctx context.Context, source, team, provider, model, toolType, toolName string) {
	attributes := []attribute.KeyValue{
		sourceKey.String(source),
		teamKey.String(cmp.Or(team, TeamUnknown)),
		semconv.GenAIProviderNameKey.String(provider),
		semconv.GenAIRequestModel(model),
		semconv.GenAIToolType(toolType),
		semconv.GenAIToolName(toolName),
	}

	o.toolCallCounter.Add(ctx, 1, metric.WithAttributes(attributes...))
}

func (o *OpenTelemetryImpl) RecordGuardrail(ctx context.Context, source, phase, action, path, model string) {
	attributes := []attribute.KeyValue{
		sourceKey.String(source),
		teamKey.String(TeamUnknown),
		attribute.String("guardrail.phase", phase),
		attribute.String("guardrail.action", action),
		attribute.String("guardrail.path", path),
	}
	if model != "" {
		attributes = append(attributes, semconv.GenAIRequestModel(model))
	}
	o.guardrailCounter.Add(ctx, 1, metric.WithAttributes(attributes...))
}

func (o *OpenTelemetryImpl) RecordA2ARequest(ctx context.Context, alias, method, status string, seconds float64) {
	labels := []attribute.KeyValue{a2aAliasKey.String(alias), a2aMethodKey.String(method)}
	o.a2aRequestDuration.Record(ctx, seconds, metric.WithAttributes(labels...))
	o.a2aRequestCounter.Add(ctx, 1, metric.WithAttributes(append(labels, a2aStatusKey.String(status))...))
}

func (o *OpenTelemetryImpl) ShutDown(ctx context.Context) error {
	err := o.meterProvider.Shutdown(ctx)
	if o.tracerProvider != nil {
		err = errors.Join(err, o.tracerProvider.Shutdown(ctx))
	}
	return err
}
