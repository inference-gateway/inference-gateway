package tests

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"

	api "github.com/inference-gateway/inference-gateway/api"
	middlewares "github.com/inference-gateway/inference-gateway/api/middlewares"
	config "github.com/inference-gateway/inference-gateway/config"
	guardrails "github.com/inference-gateway/inference-gateway/internal/guardrails"
	inprocess "github.com/inference-gateway/inference-gateway/internal/platform/inprocess"
	logger "github.com/inference-gateway/inference-gateway/internal/platform/logger"
	client "github.com/inference-gateway/inference-gateway/providers/client"
	constants "github.com/inference-gateway/inference-gateway/providers/constants"
	registry "github.com/inference-gateway/inference-gateway/providers/registry"
	types "github.com/inference-gateway/inference-gateway/providers/types"
	typestest "github.com/inference-gateway/inference-gateway/providers/types/typestest"
)

const (
	guardrailTestPrompt          = "Name three colours."
	guardrailTestModel           = "gpt-4o"
	guardrailTestExternalTimeout = 5 * time.Second
	guardrailTestModelsEndpoint  = "/models"
	guardrailTestChatEndpoint    = "/chat/completions"
	guardrailTestProxyChatPath   = "/proxy/openai" + guardrailTestChatEndpoint
	guardrailTestChatResponse    = `{"id":"c","object":"chat.completion","created":0,"model":"gpt-4o","choices":[{"index":0,"finish_reason":"stop","message":{"role":"assistant","content":"red"}}]}`
)

// guardrailRecorder is a stand-in external guardrail service that keeps the
// path of every pre_call check it receives.
type guardrailRecorder struct {
	mu       sync.Mutex
	preCalls []string
}

func (g *guardrailRecorder) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var input guardrails.Input
	_ = json.NewDecoder(r.Body).Decode(&input)
	if input.Phase == guardrails.PhasePreCall {
		g.mu.Lock()
		g.preCalls = append(g.preCalls, input.Path)
		g.mu.Unlock()
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"action":"allow"}`))
}

func (g *guardrailRecorder) checkedPaths() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]string(nil), g.preCalls...)
}

// guardrailTestGateway serves the guardrails chain on a network listener and
// on the in-process one, like cmd/gateway does.
type guardrailTestGateway struct {
	url      string
	provider interface {
		ChatCompletions(context.Context, types.CreateChatCompletionRequest) (types.CreateChatCompletionResponse, error)
	}
	guardrail       *guardrailRecorder
	upstreamHeaders chan http.Header
}

func newGuardrailTestGateway(t *testing.T) *guardrailTestGateway {
	t.Helper()
	g := &guardrailTestGateway{guardrail: &guardrailRecorder{}, upstreamHeaders: make(chan http.Header, 1)}

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		g.upstreamHeaders <- r.Header.Clone()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(guardrailTestChatResponse))
	}))
	t.Cleanup(upstream.Close)
	external := httptest.NewServer(g.guardrail)
	t.Cleanup(external.Close)

	log, err := logger.NewLogger("test")
	require.NoError(t, err)
	providerCfg := map[types.Provider]*registry.ProviderConfig{
		constants.OpenaiID: {
			ID:       constants.OpenaiID,
			Name:     constants.OpenaiDisplayName,
			URL:      upstream.URL,
			Token:    "test-key",
			AuthType: constants.AuthTypeBearer,
			Endpoints: types.Endpoints{
				Models: guardrailTestModelsEndpoint,
				Chat:   guardrailTestChatEndpoint,
			},
		},
	}
	cfg := config.Config{
		Server:     &config.ServerConfig{ReadTimeout: guardrailTestExternalTimeout},
		Client:     &client.ClientConfig{},
		Providers:  providerCfg,
		Guardrails: &config.GuardrailsConfig{Enabled: true, FailMode: guardrails.FailModeClosed},
		MCP:        &config.MCPConfig{},
	}
	providers := registry.NewProviderRegistry(providerCfg, log)
	evaluator, err := guardrails.NewEvaluator(t.Context(), "")
	require.NoError(t, err)
	guardrailsMiddleware := middlewares.NewGuardrailsMiddleware(evaluator, guardrails.NewExternalClient(external.URL, guardrailTestExternalTimeout), nil, log, nil, cfg)

	mux := http.NewServeMux()
	chain := guardrailsMiddleware.Middleware()(mux)
	gateway := httptest.NewServer(chain)
	t.Cleanup(gateway.Close)
	g.url = gateway.URL

	selfListener := inprocess.NewListener()
	selfServer := &http.Server{Handler: chain}
	t.Cleanup(func() { _ = selfServer.Close() })
	go func() { _ = selfServer.Serve(selfListener) }()

	host, port, err := net.SplitHostPort(gateway.Listener.Addr().String())
	require.NoError(t, err)
	httpClient, err := client.NewHTTPClient(cfg.Client, selfListener, host, port)
	require.NoError(t, err)
	router := api.NewRouter(cfg, log, providers, httpClient, nil, nil, nil, nil, nil, nil)
	mux.HandleFunc("POST "+middlewares.ChatCompletionsPath, router.ChatCompletionsHandler)
	mux.HandleFunc("/proxy/{provider}/{path...}", router.ProxyHandler)

	g.provider, err = providers.BuildProvider(constants.OpenaiID, httpClient)
	require.NoError(t, err)
	return g
}

func (g *guardrailTestGateway) post(t *testing.T, path, body string, header http.Header) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, g.url+path, strings.NewReader(body))
	require.NoError(t, err)
	req.Header = header
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
}

// TestGuardrailsCheckOnePromptOnce covers #1043: the gateway's in-process
// /proxy call skips pre_call only for the messages the client's request
// already passed, and a network client cannot claim that skip.
func TestGuardrailsCheckOnePromptOnce(t *testing.T) {
	chatBody := `{"model":"openai/` + guardrailTestModel + `","messages":[{"role":"user","content":"` + guardrailTestPrompt + `"}]}`
	proxyBody := `{"model":"` + guardrailTestModel + `","messages":[{"role":"user","content":"` + guardrailTestPrompt + `"}]}`

	t.Run("chat completion checks its prompt once", func(t *testing.T) {
		g := newGuardrailTestGateway(t)
		g.post(t, middlewares.ChatCompletionsPath, chatBody, http.Header{})
		assert.Equal(t, []string{middlewares.ChatCompletionsPath}, g.guardrail.checkedPaths())
		assert.Empty(t, (<-g.upstreamHeaders).Get(types.GuardrailsCheckedHeader), "the marker must not reach the provider")
	})

	t.Run("network client cannot skip the check with the marker header", func(t *testing.T) {
		g := newGuardrailTestGateway(t)
		sum := sha256.Sum256([]byte(`[{"content":"` + guardrailTestPrompt + `","role":"user"}]`))
		spoofed := http.Header{}
		spoofed.Set(types.GuardrailsCheckedHeader, hex.EncodeToString(sum[:]))
		g.post(t, guardrailTestProxyChatPath, proxyBody, spoofed)
		assert.Equal(t, []string{guardrailTestProxyChatPath}, g.guardrail.checkedPaths())
		assert.Empty(t, (<-g.upstreamHeaders).Get(types.GuardrailsCheckedHeader))
	})

	t.Run("in-process call with new messages is checked", func(t *testing.T) {
		g := newGuardrailTestGateway(t)
		ctx := context.WithValue(t.Context(), types.GuardrailsCheckedContextKey, "digest-of-earlier-messages")
		_, err := g.provider.ChatCompletions(ctx, types.CreateChatCompletionRequest{
			Model:    guardrailTestModel,
			Messages: []types.Message{typestest.NewTextMessage(t, types.User, guardrailTestPrompt)},
		})
		require.NoError(t, err)
		<-g.upstreamHeaders
		assert.Equal(t, []string{guardrailTestProxyChatPath}, g.guardrail.checkedPaths())
	})
}
