package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
	gomock "go.uber.org/mock/gomock"

	providers "github.com/inference-gateway/inference-gateway/tests/mocks/providers"

	api "github.com/inference-gateway/inference-gateway/api"
	constants "github.com/inference-gateway/inference-gateway/providers/constants"
	registry "github.com/inference-gateway/inference-gateway/providers/registry"
	types "github.com/inference-gateway/inference-gateway/providers/types"
)

// A model returned by GreenPT must round-trip through chat with exactly one
// provider prefix in the catalog and none in the request sent to the proxy.
func TestGreenPTModelRouting(t *testing.T) {
	const (
		id       types.Provider = "greenpt"
		prefix                  = string(id) + "/"
		deepseek                = "deepseek-v4.1-flash-1214"
		glm                     = "glm-5.4"
	)
	entry := registry.Registry[id]
	require.NotNil(t, entry)
	assert.Equal(t, "https://api.greenpt.ai/v1", entry.URL)
	assert.Equal(t, constants.AuthTypeBearer, entry.AuthType)

	log, cfg := routingTestSetup(t)
	local := *entry
	local.Token = proxyTestToken
	cfg.Providers[id] = &local
	reg := registry.NewProviderRegistry(cfg.Providers, log)
	client := providers.NewMockClient(gomock.NewController(t))
	provider, err := reg.BuildProvider(id, client)
	require.NoError(t, err)
	client.EXPECT().Do(gomock.Any()).DoAndReturn(func(req *http.Request) (*http.Response, error) {
		assert.Equal(t, http.MethodGet, req.Method)
		assert.Equal(t, "/proxy/greenpt/models", req.URL.Path)
		w := httptest.NewRecorder()
		_, err := fmt.Fprintf(w, `{"object":"list","data":[{"id":%q},{"id":%q}]}`, deepseek, glm)
		return w.Result(), err
	})
	listed, err := provider.ListModels(t.Context())
	require.NoError(t, err)
	var ids []string
	for _, model := range listed.Data {
		assert.Equal(t, id, model.ServedBy)
		ids = append(ids, model.ID)
	}
	require.ElementsMatch(t, []string{prefix + deepseek, prefix + glm}, ids)

	router := api.NewRouter(cfg, log, reg, client, nil, nil, nil, nil, nil, nil)
	for _, model := range []string{deepseek, glm} {
		client.EXPECT().Do(gomock.Any()).DoAndReturn(func(req *http.Request) (*http.Response, error) {
			assert.Equal(t, http.MethodPost, req.Method)
			assert.Equal(t, "/proxy/greenpt/chat/completions", req.URL.Path)
			var body types.CreateChatCompletionRequest
			require.NoError(t, json.NewDecoder(req.Body).Decode(&body))
			assert.Equal(t, model, body.Model)
			w := httptest.NewRecorder()
			_, err := fmt.Fprintf(w, `{"id":"test","model":%q,"choices":[]}`, model)
			return w.Result(), err
		})
		rec := httptest.NewRecorder()
		router.ChatCompletionsHandler(rec, chatRequest(t, prefix+model, false))
		require.Equal(t, http.StatusOK, rec.Code, "%s", rec.Body.String())
	}
}
