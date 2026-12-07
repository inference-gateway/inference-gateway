package tests

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"

	api "github.com/inference-gateway/inference-gateway/api"
	config "github.com/inference-gateway/inference-gateway/config"
	inprocess "github.com/inference-gateway/inference-gateway/internal/platform/inprocess"
	logger "github.com/inference-gateway/inference-gateway/internal/platform/logger"
	client "github.com/inference-gateway/inference-gateway/providers/client"
	constants "github.com/inference-gateway/inference-gateway/providers/constants"
	registry "github.com/inference-gateway/inference-gateway/providers/registry"
	types "github.com/inference-gateway/inference-gateway/providers/types"
)

const (
	proxyTestToken       = "provider-secret"
	proxyTestCustomName  = "X-Test-Header"
	proxyTestContentType = "application/json"
	proxyTestEventStream = "text/event-stream"
	proxyTestBodyLimit   = 64
)

func TestProxyRejectsBodyOverLimit(t *testing.T) {
	tests := []struct {
		name        string
		environment string
	}{
		{name: "production", environment: constants.EnvironmentProduction},
		{name: "development", environment: constants.EnvironmentDevelopment},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				w.Header().Set("Content-Type", proxyTestContentType)
				_, _ = w.Write([]byte(`{}`))
			}))
			defer upstream.Close()

			log, err := logger.NewLogger("test")
			require.NoError(t, err)
			httpClient, err := client.NewHTTPClient(&client.ClientConfig{}, inprocess.NewListener(), "", "")
			require.NoError(t, err)

			providerCfg := map[types.Provider]*registry.ProviderConfig{
				constants.OpenaiID: {
					ID:       constants.OpenaiID,
					Name:     constants.OpenaiDisplayName,
					URL:      upstream.URL,
					Token:    proxyTestToken,
					AuthType: constants.AuthTypeBearer,
				},
			}
			cfg := config.Config{
				Environment: tt.environment,
				Server:      &config.ServerConfig{ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, MaxRequestBodySize: proxyTestBodyLimit},
				Providers:   providerCfg,
			}
			router := api.NewRouter(cfg, log, registry.NewProviderRegistry(providerCfg, log), httpClient, nil, nil, nil, nil, nil, nil)
			mux := http.NewServeMux()
			mux.HandleFunc("/proxy/{provider}/{path...}", router.ProxyHandler)
			gateway := httptest.NewServer(mux)
			defer gateway.Close()

			req, err := http.NewRequest(http.MethodPost, gateway.URL+"/proxy/openai/chat/completions", strings.NewReader(strings.Repeat("a", proxyTestBodyLimit+1)))
			require.NoError(t, err)
			req.Header.Set("Content-Type", proxyTestContentType)

			resp, err := http.DefaultClient.Do(req)
			require.NoError(t, err)
			_, _ = io.Copy(io.Discard, resp.Body)
			require.NoError(t, resp.Body.Close())

			assert.Equal(t, http.StatusRequestEntityTooLarge, resp.StatusCode)
		})
	}
}

func TestProxyForwardsOnlyAllowListedHeaders(t *testing.T) {
	tests := []struct {
		name   string
		accept string
	}{
		{name: "reverse proxy", accept: proxyTestContentType},
		{name: "streaming", accept: proxyTestEventStream},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			received := make(chan http.Header, 1)
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				received <- r.Header.Clone()
				w.Header().Set("Content-Type", tt.accept)
				_, _ = w.Write([]byte(`{}`))
			}))
			defer upstream.Close()

			log, err := logger.NewLogger("test")
			require.NoError(t, err)
			httpClient, err := client.NewHTTPClient(&client.ClientConfig{}, inprocess.NewListener(), "", "")
			require.NoError(t, err)

			providerCfg := map[types.Provider]*registry.ProviderConfig{
				constants.OpenaiID: {
					ID:       constants.OpenaiID,
					Name:     constants.OpenaiDisplayName,
					URL:      upstream.URL,
					Token:    proxyTestToken,
					AuthType: constants.AuthTypeBearer,
				},
			}
			cfg := config.Config{
				Server:    &config.ServerConfig{ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second},
				Providers: providerCfg,
			}
			router := api.NewRouter(cfg, log, registry.NewProviderRegistry(providerCfg, log), httpClient, nil, nil, nil, nil, nil, nil)
			mux := http.NewServeMux()
			mux.HandleFunc("/proxy/{provider}/{path...}", router.ProxyHandler)
			gateway := httptest.NewServer(mux)
			defer gateway.Close()

			req, err := http.NewRequest(http.MethodPost, gateway.URL+"/proxy/openai/chat/completions", strings.NewReader(`{}`))
			require.NoError(t, err)
			req.Header.Set("Content-Type", proxyTestContentType)
			req.Header.Set("Accept", tt.accept)
			req.Header.Set("Authorization", "Bearer client-token")
			req.Header.Set("Cookie", "session=secret")
			req.Header.Set("X-Forwarded-For", "10.0.0.1")
			req.Header.Set(proxyTestCustomName, "leak")

			resp, err := http.DefaultClient.Do(req)
			require.NoError(t, err)
			_, _ = io.Copy(io.Discard, resp.Body)
			require.NoError(t, resp.Body.Close())

			got := <-received
			assert.Equal(t, proxyTestContentType, got.Get("Content-Type"))
			assert.Equal(t, tt.accept, got.Get("Accept"))
			assert.Equal(t, "Bearer "+proxyTestToken, got.Get("Authorization"))
			assert.Empty(t, got.Get("Cookie"))
			assert.Empty(t, got.Get("X-Forwarded-For"))
			assert.Empty(t, got.Get(proxyTestCustomName))
		})
	}
}

func TestProxyRefusedWhenModelPolicyConfigured(t *testing.T) {
	tests := []struct {
		name       string
		allowed    string
		disallowed string
	}{
		{name: "allowed models", allowed: "openai/gpt-4o-mini"},
		{name: "disallowed models", disallowed: "openai/gpt-4o"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			upstreamHit := false
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				upstreamHit = true
			}))
			defer upstream.Close()

			log, err := logger.NewLogger("test")
			require.NoError(t, err)
			httpClient, err := client.NewHTTPClient(&client.ClientConfig{}, inprocess.NewListener(), "", "")
			require.NoError(t, err)

			providerCfg := map[types.Provider]*registry.ProviderConfig{
				constants.OpenaiID: {ID: constants.OpenaiID, Name: constants.OpenaiDisplayName, URL: upstream.URL, Token: proxyTestToken, AuthType: constants.AuthTypeBearer},
			}
			cfg := config.Config{
				Server:           &config.ServerConfig{ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second},
				Providers:        providerCfg,
				AllowedModels:    tt.allowed,
				DisallowedModels: tt.disallowed,
			}
			router := api.NewRouter(cfg, log, registry.NewProviderRegistry(providerCfg, log), httpClient, nil, nil, nil, nil, nil, nil)
			mux := http.NewServeMux()
			mux.HandleFunc("/proxy/{provider}/{path...}", router.ProxyHandler)

			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/proxy/openai/chat/completions", strings.NewReader(`{"model":"gpt-4o"}`))
			req.Header.Set("Content-Type", proxyTestContentType)
			mux.ServeHTTP(w, req)

			assert.Equal(t, http.StatusForbidden, w.Code)
			assert.Contains(t, w.Body.String(), "ALLOWED_MODELS")
			assert.False(t, upstreamHit, "request must not reach the provider")
		})
	}
}
