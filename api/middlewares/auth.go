package middlewares

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode"

	oidc "github.com/coreos/go-oidc/v3/oidc"

	config "github.com/inference-gateway/inference-gateway/config"
	logger "github.com/inference-gateway/inference-gateway/internal/platform/logger"
	types "github.com/inference-gateway/inference-gateway/providers/types"
)

const (
	// oidcHTTPTimeout bounds OIDC discovery at startup and every JWKS refresh
	// go-oidc performs when it meets an unknown key ID, so a stalled issuer
	// cannot hang boot or pin request goroutines.
	oidcHTTPTimeout = 10 * time.Second

	bearerScheme = "Bearer"

	// clientIDClaim is checked in place of aud when a token has no aud.
	clientIDClaim = "client_id"

	// RFC 6750 §3 challenges: no error code when the request carried no bearer
	// credentials, invalid_token when it carried one that failed verification.
	wwwAuthenticateHeader  = "WWW-Authenticate"
	wwwAuthenticateMissing = `Bearer realm="inference-gateway"`
	wwwAuthenticateInvalid = `Bearer realm="inference-gateway", error="invalid_token"`
)

type OIDCAuthenticator interface {
	Middleware() func(http.Handler) http.Handler
}

type OIDCAuthenticatorImpl struct {
	logger    logger.Logger
	verifier  *oidc.IDTokenVerifier
	audiences []string
	mcp       *config.MCPConfig
	a2a       *config.A2AConfig
}

type OIDCAuthenticatorNoop struct{}

// NewOIDCAuthenticatorMiddleware creates a new OIDCAuthenticator instance
func NewOIDCAuthenticatorMiddleware(logger logger.Logger, cfg config.Config) (OIDCAuthenticator, error) {
	if !cfg.Auth.Enabled {
		return &OIDCAuthenticatorNoop{}, nil
	}
	if cfg.Auth.OidcIssuer == "" {
		return nil, errors.New("AUTH_OIDC_ISSUER is required when AUTH_ENABLED=true")
	}
	audiences := strings.FieldsFunc(cmp.Or(cfg.Auth.OidcAudience, cfg.Auth.OidcClientId), isListSeparator)
	if len(audiences) == 0 {
		return nil, errors.New("AUTH_OIDC_AUDIENCE or AUTH_OIDC_CLIENT_ID is required when AUTH_ENABLED=true")
	}

	ctx := oidc.ClientContext(context.Background(), &http.Client{Timeout: oidcHTTPTimeout})
	provider, err := oidc.NewProvider(ctx, cfg.Auth.OidcIssuer)
	if err != nil {
		return nil, err
	}

	return &OIDCAuthenticatorImpl{
		logger:    logger,
		verifier:  provider.Verifier(&oidc.Config{SkipClientIDCheck: true}),
		audiences: audiences,
		mcp:       cfg.MCP,
		a2a:       cfg.A2A,
	}, nil
}

func isListSeparator(r rune) bool { return r == ',' || unicode.IsSpace(r) }

// Noop implementation of the OIDCAuthenticator interface
func (a *OIDCAuthenticatorNoop) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler { return next }
}

// Middleware implementation of the OIDCAuthenticator interface
func (a *OIDCAuthenticatorImpl) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case HealthPath, MCPProtectedResourcePath, A2AProtectedResourcePath, A2AAgentCardPath:
				next.ServeHTTP(w, r)
				return
			}

			scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
			token = strings.TrimSpace(token)
			if !strings.EqualFold(scheme, bearerScheme) || token == "" {
				a.unauthorized(w, r, wwwAuthenticateMissing)
				return
			}

			idToken, err := a.verifier.Verify(r.Context(), token)
			if err != nil {
				a.logger.Error("failed to verify bearer token", err)
				a.unauthorized(w, r, wwwAuthenticateInvalid)
				return
			}

			var claims map[string]any
			if err := idToken.Claims(&claims); err != nil {
				a.logger.Error("failed to decode bearer token claims", err)
				a.unauthorized(w, r, wwwAuthenticateInvalid)
				return
			}

			audiences := idToken.Audience
			if len(audiences) == 0 {
				if clientID, _ := claims[clientIDClaim].(string); clientID != "" {
					audiences = []string{clientID}
				}
			}
			if !slices.ContainsFunc(audiences, func(aud string) bool { return slices.Contains(a.audiences, aud) }) {
				a.logger.Error("failed to verify bearer token",
					fmt.Errorf("oidc: expected one of audiences %q got %q", a.audiences, audiences))
				a.unauthorized(w, r, wwwAuthenticateInvalid)
				return
			}

			ctx := context.WithValue(r.Context(), types.AuthTokenContextKey, token)
			ctx = context.WithValue(ctx, types.ClaimsContextKey, claims)
			if sink, ok := r.Context().Value(claimsSinkKey{}).(*claimsSink); ok {
				sink.claims = claims
			}

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// unauthorized answers the 401 challenge. On /mcp and /a2a it also points at
// the RFC 9728 document, which is how a client that knows only the endpoint
// URL discovers the authorization server.
func (a *OIDCAuthenticatorImpl) unauthorized(w http.ResponseWriter, r *http.Request, challenge string) {
	if resource := a.protectedResource(r); resource != "" {
		challenge += fmt.Sprintf(", resource_metadata=%q", ProtectedResourceMetadataURL(resource))
	}
	w.Header().Set(wwwAuthenticateHeader, challenge)
	WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
}

// protectedResource is the resource URL a 401 on r should advertise, or ""
// when the path is not an exposed JSON-RPC server endpoint.
func (a *OIDCAuthenticatorImpl) protectedResource(r *http.Request) string {
	switch r.URL.Path {
	case MCPPath:
		if MCPExposed(a.mcp) {
			return MCPResourceURL(a.mcp, r)
		}
	case A2APath:
		if A2AEnabled(a.a2a) {
			return A2AResourceURL(a.a2a, r)
		}
	}
	return ""
}
