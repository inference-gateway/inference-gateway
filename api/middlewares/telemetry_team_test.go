package middlewares

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	gomock "go.uber.org/mock/gomock"

	mocks "github.com/inference-gateway/inference-gateway/tests/mocks"

	config "github.com/inference-gateway/inference-gateway/config"
	logger "github.com/inference-gateway/inference-gateway/internal/platform/logger"
	otel "github.com/inference-gateway/inference-gateway/internal/platform/otel"
)

const (
	testTeamClaim = "team"
	testTeam      = "platform"
)

// TestTelemetryTeamLabel checks the team label comes from the configured
// claim the inner auth middleware hands back, and stays unknown otherwise.
func TestTelemetryTeamLabel(t *testing.T) {
	tests := []struct {
		name   string
		claim  string
		claims map[string]any
		want   string
	}{
		{name: "configured claim", claim: testTeamClaim, claims: map[string]any{testTeamClaim: testTeam}, want: testTeam},
		{name: "claim missing", claim: testTeamClaim, claims: map[string]any{"sub": "alice"}, want: otel.TeamUnknown},
		{name: "claim not a string", claim: testTeamClaim, claims: map[string]any{testTeamClaim: []any{testTeam}}, want: otel.TeamUnknown},
		{name: "auth disabled", claim: testTeamClaim, claims: nil, want: otel.TeamUnknown},
		{name: "no claim configured", claim: "", claims: map[string]any{testTeamClaim: testTeam}, want: otel.TeamUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			telemetry := mocks.NewMockOpenTelemetry(ctrl)
			telemetry.EXPECT().RecordRequestDuration(gomock.Any(), otel.SourceGateway, tt.want, gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
			telemetry.EXPECT().RecordTokenUsage(gomock.Any(), otel.SourceGateway, tt.want, gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())

			auth := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.claims != nil {
					r.Context().Value(claimsSinkKey{}).(*claimsSink).claims = tt.claims
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"choices":[]}`))
			})

			cfg := config.Config{Telemetry: &config.TelemetryConfig{TeamFromClaim: tt.claim}}
			req := httptest.NewRequest(http.MethodPost, ChatCompletionsPath, strings.NewReader(`{"model":"openai/gpt-4o"}`))
			NewTelemetryMiddleware(cfg, telemetry, logger.NewNoopLogger()).Middleware()(auth).ServeHTTP(httptest.NewRecorder(), req)
		})
	}
}
