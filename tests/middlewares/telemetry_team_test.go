package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	require "github.com/stretchr/testify/require"
	gomock "go.uber.org/mock/gomock"

	mocks "github.com/inference-gateway/inference-gateway/tests/mocks"

	middlewares "github.com/inference-gateway/inference-gateway/api/middlewares"
	config "github.com/inference-gateway/inference-gateway/config"
	logger "github.com/inference-gateway/inference-gateway/internal/platform/logger"
	otel "github.com/inference-gateway/inference-gateway/internal/platform/otel"
)

const (
	testTeamClaim = "team"
	testTeam      = "platform"
)

// TestTelemetryTeamFromVerifiedToken runs a chat completion through the real
// telemetry and OIDC middlewares, in the order main.go chains them, and checks
// the team label is read from the verified token's configured claim.
func TestTelemetryTeamFromVerifiedToken(t *testing.T) {
	idp := newFakeIdP(t)
	tests := []struct {
		name  string
		token string
		want  string
	}{
		{name: "token with the claim", token: idp.mint(t, nil, map[string]any{testTeamClaim: testTeam}), want: testTeam},
		{name: "token without the claim", token: idp.mint(t, nil), want: otel.TeamUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.Config{
				Auth:      &config.AuthConfig{Enabled: true, OidcIssuer: idp.issuer, OidcClientId: testClientID},
				Telemetry: &config.TelemetryConfig{TeamFromClaim: testTeamClaim},
			}
			auth, err := middlewares.NewOIDCAuthenticatorMiddleware(logger.NewNoopLogger(), cfg)
			require.NoError(t, err)

			ctrl := gomock.NewController(t)
			telemetry := mocks.NewMockOpenTelemetry(ctrl)
			telemetry.EXPECT().RecordRequestDuration(gomock.Any(), otel.SourceGateway, tt.want, gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
			telemetry.EXPECT().RecordTokenUsage(gomock.Any(), otel.SourceGateway, tt.want, gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())
			telemetry.EXPECT().RecordCost(gomock.Any(), otel.SourceGateway, tt.want, gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any())

			handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				middlewares.WriteJSON(w, http.StatusOK, map[string]any{"choices": []any{}, "usage": map[string]int{"prompt_tokens": 10, "completion_tokens": 5, "total_tokens": 15}})
			})
			chain := middlewares.NewTelemetryMiddleware(cfg, telemetry, logger.NewNoopLogger()).Middleware()(auth.Middleware()(handler))

			req := httptest.NewRequest(http.MethodPost, middlewares.ChatCompletionsPath, strings.NewReader(`{"model":"openai/gpt-4o"}`))
			req.Header.Set("Authorization", "Bearer "+tt.token)
			rec := httptest.NewRecorder()
			chain.ServeHTTP(rec, req)
			require.Equal(t, http.StatusOK, rec.Code)
		})
	}
}
