package tests

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
	gomock "go.uber.org/mock/gomock"

	providers "github.com/inference-gateway/inference-gateway/tests/mocks/providers"

	logger "github.com/inference-gateway/inference-gateway/internal/platform/logger"
	constants "github.com/inference-gateway/inference-gateway/providers/constants"
	core "github.com/inference-gateway/inference-gateway/providers/core"
	registry "github.com/inference-gateway/inference-gateway/providers/registry"
	transformers "github.com/inference-gateway/inference-gateway/providers/transformers"
	types "github.com/inference-gateway/inference-gateway/providers/types"
	typestest "github.com/inference-gateway/inference-gateway/providers/types/typestest"
)

// TestProviderRegistry tests the provider registry functionality
func TestProviderRegistry(t *testing.T) {
	log, err := logger.NewLogger("test")
	assert.NoError(t, err)

	cfg := map[types.Provider]*registry.ProviderConfig{
		constants.OpenaiID: {
			ID:       constants.OpenaiID,
			Name:     constants.OpenaiDisplayName,
			URL:      constants.OpenaiDefaultBaseURL,
			Token:    "test-token",
			AuthType: constants.AuthTypeBearer,
			Endpoints: types.Endpoints{
				Models: constants.OpenaiModelsEndpoint,
				Chat:   constants.OpenaiChatEndpoint,
			},
		},
		constants.MistralID: {
			ID:       constants.MistralID,
			Name:     constants.MistralDisplayName,
			URL:      constants.MistralDefaultBaseURL,
			Token:    "test-token",
			AuthType: constants.AuthTypeBearer,
			Endpoints: types.Endpoints{
				Models: constants.MistralModelsEndpoint,
				Chat:   constants.MistralChatEndpoint,
			},
		},
		constants.OllamaID: {
			ID:       constants.OllamaID,
			Name:     constants.OllamaDisplayName,
			URL:      constants.OllamaDefaultBaseURL,
			AuthType: constants.AuthTypeNone,
			Endpoints: types.Endpoints{
				Models: constants.OllamaModelsEndpoint,
				Chat:   constants.OllamaChatEndpoint,
			},
		},
	}

	providerRegistry := registry.NewProviderRegistry(cfg, log)

	providerConfigs := providerRegistry.GetProviders()
	assert.Equal(t, len(cfg), len(providerConfigs))
	assert.Equal(t, cfg[constants.OpenaiID], providerConfigs[constants.OpenaiID])
	assert.Equal(t, cfg[constants.MistralID], providerConfigs[constants.MistralID])
	assert.Equal(t, cfg[constants.OllamaID], providerConfigs[constants.OllamaID])

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockClient := providers.NewMockClient(ctrl)

	openaiProvider, err := providerRegistry.BuildProvider(constants.OpenaiID, mockClient)
	require.NoError(t, err)
	assert.Equal(t, constants.OpenaiID, *openaiProvider.GetID())
	assert.Equal(t, constants.OpenaiDisplayName, openaiProvider.GetName())
	assert.Equal(t, constants.OpenaiDefaultBaseURL, openaiProvider.GetURL())
	assert.Equal(t, "test-token", openaiProvider.GetToken())
	assert.Equal(t, constants.AuthTypeBearer, openaiProvider.GetAuthType())

	_, err = providerRegistry.BuildProvider("invalid-provider", mockClient)
	assert.Error(t, err)
}

// TestProviderChatCompletions tests chat completions functionality
func TestProviderChatCompletions(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/proxy/openai/chat/completions", r.URL.Path)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte(`{
            "id": "test-completion-id",
            "object": "chat.completion",
            "created": 1677858242,
            "model": "gpt-3.5-turbo",
            "choices": [
                {
                    "message": {
                        "role": "assistant",
                        "content": "This is a test response."
                    },
                    "finish_reason": "stop",
                    "index": 0
                }
            ]
        }`))
		assert.NoError(t, err)
	}))
	defer server.Close()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockClient := providers.NewMockClient(ctrl)

	mockClient.EXPECT().
		Do(gomock.Any()).
		DoAndReturn(func(req *http.Request) (*http.Response, error) {
			assert.Equal(t, "POST", req.Method)
			assert.Contains(t, req.URL.Path, "/chat/completions")
			assert.Equal(t, "application/json", req.Header.Get("Content-Type"))

			return http.DefaultClient.Post(server.URL+"/proxy/openai/chat/completions", "application/json", nil)
		})

	log, err := logger.NewLogger("test")
	assert.NoError(t, err)

	config := &registry.ProviderConfig{
		ID:       constants.OpenaiID,
		Name:     constants.OpenaiDisplayName,
		URL:      server.URL,
		Token:    "test-token",
		AuthType: constants.AuthTypeBearer,
		Endpoints: types.Endpoints{
			Chat: constants.OpenaiChatEndpoint,
		},
	}

	providerRegistry := registry.NewProviderRegistry(map[types.Provider]*registry.ProviderConfig{
		constants.OpenaiID: config,
	}, log)

	provider, err := providerRegistry.BuildProvider(constants.OpenaiID, mockClient)
	assert.NoError(t, err)

	msg := typestest.NewTextMessage(t, types.User, "Hello, how are you?")
	require.NoError(t, err)

	req := types.CreateChatCompletionRequest{
		Model: "gpt-3.5-turbo",
		Messages: []types.Message{
			msg,
		},
	}

	resp, err := provider.ChatCompletions(context.Background(), req)
	assert.NoError(t, err)
	assert.Equal(t, "test-completion-id", resp.ID)
	assert.Equal(t, "gpt-3.5-turbo", resp.Model)
	assert.Equal(t, 1, len(resp.Choices))
	content, err := resp.Choices[0].Message.Content.AsMessageContent0()
	assert.NoError(t, err)
	assert.Equal(t, "This is a test response.", content)
	assert.Equal(t, "stop", string(resp.Choices[0].FinishReason))
}

// TestProviderChatCompletionsForwardsAuthToken verifies the caller's auth token is
// forwarded onto the gateway's internal /proxy hop. With authentication enabled the
// OIDC middleware also guards /proxy, so without this header the gateway rejects its
// own self-proxy request with 401. ListModels already forwards the token - this guards
// the chat path against regressing.
func TestProviderChatCompletionsForwardsAuthToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte(`{
            "id": "test-completion-id",
            "object": "chat.completion",
            "created": 1677858242,
            "model": "gpt-3.5-turbo",
            "choices": [
                {
                    "message": {
                        "role": "assistant",
                        "content": "This is a test response."
                    },
                    "finish_reason": "stop",
                    "index": 0
                }
            ]
        }`))
		assert.NoError(t, err)
	}))
	defer server.Close()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockClient := providers.NewMockClient(ctrl)

	mockClient.EXPECT().
		Do(gomock.Any()).
		DoAndReturn(func(req *http.Request) (*http.Response, error) {
			assert.Equal(t, "Bearer client-token", req.Header.Get("Authorization"))
			return http.DefaultClient.Post(server.URL+"/proxy/openai/chat/completions", "application/json", nil)
		})

	log, err := logger.NewLogger("test")
	require.NoError(t, err)

	config := &registry.ProviderConfig{
		ID:       constants.OpenaiID,
		Name:     constants.OpenaiDisplayName,
		URL:      server.URL,
		Token:    "test-token",
		AuthType: constants.AuthTypeBearer,
		Endpoints: types.Endpoints{
			Chat: constants.OpenaiChatEndpoint,
		},
	}

	providerRegistry := registry.NewProviderRegistry(map[types.Provider]*registry.ProviderConfig{
		constants.OpenaiID: config,
	}, log)

	provider, err := providerRegistry.BuildProvider(constants.OpenaiID, mockClient)
	require.NoError(t, err)

	req := types.CreateChatCompletionRequest{
		Model: "gpt-3.5-turbo",
		Messages: []types.Message{
			typestest.NewTextMessage(t, types.User, "Hello, how are you?"),
		},
	}

	ctx := context.WithValue(context.Background(), types.AuthTokenContextKey, "client-token")

	resp, err := provider.ChatCompletions(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, "test-completion-id", resp.ID)
}

// ptr returns a pointer to v. The regenerated CreateChatCompletionRequest models the
// additive OpenAI-compatible parameters as optional (pointer) fields.
func ptr[T any](v T) *T { return &v }

// TestProviderChatCompletionsForwardsNewParameters verifies the request parameters
// re-vendored from inference-gateway/schemas#71 reach the upstream request. The gateway
// forwards json.Marshal(clientReq), so a field missing from the generated struct, or a
// oneOf union that fails to marshal, would be silently dropped.
func TestProviderChatCompletionsForwardsNewParameters(t *testing.T) {
	var capturedBody []byte

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte(`{"id":"id","object":"chat.completion","created":1,"model":"gpt-4o","choices":[]}`))
		assert.NoError(t, err)
	}))
	defer server.Close()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockClient := providers.NewMockClient(ctrl)

	mockClient.EXPECT().
		Do(gomock.Any()).
		DoAndReturn(func(req *http.Request) (*http.Response, error) {
			body, err := io.ReadAll(req.Body)
			require.NoError(t, err)
			capturedBody = body
			return http.DefaultClient.Post(server.URL+"/proxy/openai/chat/completions", "application/json", nil)
		})

	log, err := logger.NewLogger("test")
	require.NoError(t, err)

	config := &registry.ProviderConfig{
		ID:        constants.OpenaiID,
		Name:      constants.OpenaiDisplayName,
		URL:       server.URL,
		Token:     "test-token",
		AuthType:  constants.AuthTypeBearer,
		Endpoints: types.Endpoints{Chat: constants.OpenaiChatEndpoint},
	}

	providerRegistry := registry.NewProviderRegistry(map[types.Provider]*registry.ProviderConfig{
		constants.OpenaiID: config,
	}, log)

	provider, err := providerRegistry.BuildProvider(constants.OpenaiID, mockClient)
	require.NoError(t, err)

	var stop types.CreateChatCompletionRequest_Stop
	require.NoError(t, stop.FromCreateChatCompletionRequestStop1([]string{"\n", "STOP"}))

	var toolChoice types.ChatCompletionToolChoiceOption
	require.NoError(t, toolChoice.FromChatCompletionToolChoiceOption0(types.ChatCompletionToolChoiceOption0Required))

	var responseFormat types.CreateChatCompletionRequest_ResponseFormat
	require.NoError(t, responseFormat.FromResponseFormatJSONObject(types.ResponseFormatJSONObject{Type: types.JSONObject}))

	req := types.CreateChatCompletionRequest{
		Model:               "gpt-4o",
		Messages:            []types.Message{typestest.NewTextMessage(t, types.User, "Hello")},
		Temperature:         ptr(float32(0.7)),
		TopP:                ptr(float32(0.9)),
		N:                   ptr(2),
		FrequencyPenalty:    ptr(float32(0.5)),
		PresencePenalty:     ptr(float32(-0.5)),
		Seed:                ptr(42),
		Logprobs:            ptr(true),
		TopLogprobs:         ptr(5),
		MaxCompletionTokens: ptr(256),
		User:                ptr("user-123"),
		LogitBias:           &map[string]int{"50256": -100},
		ParallelToolCalls:   ptr(true),
		ReasoningEffort:     ptr(types.CreateChatCompletionRequestReasoningEffortHigh),
		Stop:                &stop,
		ToolChoice:          &toolChoice,
		ResponseFormat:      &responseFormat,
	}

	_, err = provider.ChatCompletions(context.Background(), req)
	require.NoError(t, err)
	require.NotNil(t, capturedBody)

	var forwarded map[string]any
	require.NoError(t, json.Unmarshal(capturedBody, &forwarded))
	assert.EqualValues(t, 0.7, forwarded["temperature"])
	assert.EqualValues(t, 0.9, forwarded["top_p"])
	assert.EqualValues(t, 2, forwarded["n"])
	assert.EqualValues(t, 0.5, forwarded["frequency_penalty"])
	assert.EqualValues(t, -0.5, forwarded["presence_penalty"])
	assert.EqualValues(t, 42, forwarded["seed"])
	assert.Equal(t, true, forwarded["logprobs"])
	assert.EqualValues(t, 5, forwarded["top_logprobs"])
	assert.EqualValues(t, 256, forwarded["max_completion_tokens"])
	assert.Equal(t, "user-123", forwarded["user"])
	assert.Equal(t, true, forwarded["parallel_tool_calls"])
	assert.Equal(t, "high", forwarded["reasoning_effort"])
	assert.Equal(t, map[string]any{"50256": float64(-100)}, forwarded["logit_bias"])

	assert.Equal(t, []any{"\n", "STOP"}, forwarded["stop"])
	assert.Equal(t, "required", forwarded["tool_choice"])
	assert.Equal(t, map[string]any{"type": "json_object"}, forwarded["response_format"])

	var roundTrip types.CreateChatCompletionRequest
	require.NoError(t, json.Unmarshal(capturedBody, &roundTrip))

	require.NotNil(t, roundTrip.Stop)
	stopArr, err := roundTrip.Stop.AsCreateChatCompletionRequestStop1()
	require.NoError(t, err)
	assert.Equal(t, []string{"\n", "STOP"}, stopArr)

	require.NotNil(t, roundTrip.ToolChoice)
	tc, err := roundTrip.ToolChoice.AsChatCompletionToolChoiceOption0()
	require.NoError(t, err)
	assert.Equal(t, types.ChatCompletionToolChoiceOption0Required, tc)

	require.NotNil(t, roundTrip.ResponseFormat)
	rf, err := roundTrip.ResponseFormat.AsResponseFormatJSONObject()
	require.NoError(t, err)
	assert.Equal(t, types.JSONObject, rf.Type)
}

const (
	reasoningEffortField = "reasoning_effort"
	thinkingField        = "thinking"
	reasoningTestModel   = "reasoning-model"
)

// TestProviderChatCompletionsReasoningOff guards the reasoning dialect: providers
// that read reasoning_effort get none as is, providers with a thinking object get
// it rewritten, and every other effort level is forwarded untouched.
func TestProviderChatCompletionsReasoningOff(t *testing.T) {
	thinkingDisabled := map[string]any{"type": "disabled"}

	tests := []struct {
		name         string
		provider     types.Provider
		effort       types.CreateChatCompletionRequestReasoningEffort
		wantThinking bool
	}{
		{"anthropic switches thinking off", constants.AnthropicID, types.CreateChatCompletionRequestReasoningEffortNone, true},
		{"moonshot switches thinking off", constants.MoonshotID, types.CreateChatCompletionRequestReasoningEffortNone, true},
		{"minimax switches thinking off", constants.MinimaxID, types.CreateChatCompletionRequestReasoningEffortNone, true},
		{"llamacpp reads none itself", constants.LlamacppID, types.CreateChatCompletionRequestReasoningEffortNone, false},
		{"openai reads none itself", constants.OpenaiID, types.CreateChatCompletionRequestReasoningEffortNone, false},
		{"ollama reads none itself", constants.OllamaID, types.CreateChatCompletionRequestReasoningEffortNone, false},
		{"anthropic keeps other levels", constants.AnthropicID, types.CreateChatCompletionRequestReasoningEffortHigh, false},
	}

	calls := map[string]func(t *testing.T, provider core.IProvider, req types.CreateChatCompletionRequest){
		"complete": func(t *testing.T, provider core.IProvider, req types.CreateChatCompletionRequest) {
			_, err := provider.ChatCompletions(context.Background(), req)
			require.NoError(t, err)
		},
		"stream": func(t *testing.T, provider core.IProvider, req types.CreateChatCompletionRequest) {
			stream, err := provider.StreamChatCompletions(context.Background(), req)
			require.NoError(t, err)
			for range stream {
				continue
			}
		},
	}

	for _, tt := range tests {
		for mode, call := range calls {
			t.Run(tt.name+"/"+mode, func(t *testing.T) {
				var upstreamBody []byte
				provider := chatProviderCapturingBody(t, tt.provider, &upstreamBody)

				call(t, provider, types.CreateChatCompletionRequest{
					Model:           reasoningTestModel,
					Messages:        []types.Message{typestest.NewTextMessage(t, types.User, "Hello")},
					ReasoningEffort: ptr(tt.effort),
				})

				var forwarded map[string]any
				require.NoError(t, json.Unmarshal(upstreamBody, &forwarded))
				assert.Equal(t, reasoningTestModel, forwarded["model"])
				assert.Len(t, forwarded["messages"], 1)

				if tt.wantThinking {
					assert.Equal(t, thinkingDisabled, forwarded[thinkingField])
					assert.NotContains(t, forwarded, reasoningEffortField)
					return
				}
				assert.Equal(t, string(tt.effort), forwarded[reasoningEffortField])
				assert.NotContains(t, forwarded, thinkingField)
			})
		}
	}
}

// chatProviderCapturingBody builds the provider with a client that stores the
// upstream chat body in captured and answers an empty completion.
func chatProviderCapturingBody(t *testing.T, id types.Provider, captured *[]byte) core.IProvider {
	t.Helper()

	ctrl := gomock.NewController(t)
	mockClient := providers.NewMockClient(ctrl)
	mockClient.EXPECT().
		Do(gomock.Any()).
		DoAndReturn(func(req *http.Request) (*http.Response, error) {
			body, err := io.ReadAll(req.Body)
			require.NoError(t, err)
			*captured = body
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(`{"id":"id","object":"chat.completion","created":1,"model":"m","choices":[]}` + "\n")),
			}, nil
		})

	log, err := logger.NewLogger("test")
	require.NoError(t, err)

	providerRegistry := registry.NewProviderRegistry(map[types.Provider]*registry.ProviderConfig{
		id: {
			ID:        id,
			Name:      string(id),
			URL:       "http://upstream.test",
			Token:     "test-token",
			AuthType:  constants.AuthTypeBearer,
			Endpoints: types.Endpoints{Chat: constants.OpenaiChatEndpoint},
		},
	}, log)

	provider, err := providerRegistry.BuildProvider(id, mockClient)
	require.NoError(t, err)
	return provider
}

// TestProviderListModels tests listing models functionality
func TestProviderListModels(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/proxy/openai/models", r.URL.Path)
		assert.Equal(t, "GET", r.Method)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte(`{
            "object": "list",
            "data": [
                {
                    "id": "gpt-3.5-turbo",
                    "object": "model",
                    "created": 1677610602,
                    "owned_by": "openai"
                },
                {
                    "id": "gpt-4",
                    "object": "model",
                    "created": 1677649963,
                    "owned_by": "openai"
                }
            ]
        }`))
		assert.NoError(t, err)
	}))
	defer server.Close()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockClient := providers.NewMockClient(ctrl)

	mockClient.EXPECT().
		Do(gomock.Any()).
		DoAndReturn(func(req *http.Request) (*http.Response, error) {
			assert.Equal(t, "GET", req.Method)
			assert.Contains(t, req.URL.String(), "/models")
			return http.DefaultClient.Get(server.URL + "/proxy/openai/models")
		})

	log, err := logger.NewLogger("test")
	assert.NoError(t, err)

	config := &registry.ProviderConfig{
		ID:       constants.OpenaiID,
		Name:     constants.OpenaiDisplayName,
		URL:      server.URL,
		Token:    "test-token",
		AuthType: constants.AuthTypeBearer,
		Endpoints: types.Endpoints{
			Models: constants.OpenaiModelsEndpoint,
		},
	}

	providerRegistry := registry.NewProviderRegistry(map[types.Provider]*registry.ProviderConfig{
		constants.OpenaiID: config,
	}, log)

	provider, err := providerRegistry.BuildProvider(constants.OpenaiID, mockClient)
	assert.NoError(t, err)

	resp, err := provider.ListModels(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 2, len(resp.Data))
	assert.Equal(t, "openai/gpt-3.5-turbo", resp.Data[0].ID)
	assert.Equal(t, "openai/gpt-4", resp.Data[1].ID)
}

// TestDifferentAuthTypes tests that different auth types are properly handled
func TestDifferentAuthTypes(t *testing.T) {
	log, err := logger.NewLogger("test")
	assert.NoError(t, err)

	testCases := []struct {
		providerId   types.Provider
		name         string
		authType     string
		token        string
		extraHeaders map[string][]string
	}{
		{
			name:       "Bearer Auth",
			providerId: constants.OpenaiID,
			authType:   constants.AuthTypeBearer,
			token:      "sk-test-token",
		},
		{
			name:       "X-Header Auth",
			providerId: constants.AnthropicID,
			authType:   constants.AuthTypeXheader,
			token:      "anthropic-api-key",
			extraHeaders: map[string][]string{
				"anthropic-version": {"2023-06-01"},
			},
		},
		{
			name:       "Mistral Bearer Auth",
			providerId: constants.MistralID,
			authType:   constants.AuthTypeBearer,
			token:      "mistral-api-key",
		},
		{
			name:       "No Auth",
			providerId: constants.OllamaID,
			authType:   constants.AuthTypeNone,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := map[types.Provider]*registry.ProviderConfig{
				tc.providerId: {
					ID:           tc.providerId,
					Name:         "Test Provider",
					URL:          "http://example.com",
					Token:        tc.token,
					AuthType:     tc.authType,
					ExtraHeaders: tc.extraHeaders,
				},
			}

			providerRegistry := registry.NewProviderRegistry(cfg, log)

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			mockClient := providers.NewMockClient(ctrl)

			provider, err := providerRegistry.BuildProvider(tc.providerId, mockClient)
			require.NoError(t, err)

			assert.Equal(t, tc.authType, provider.GetAuthType())
			assert.Equal(t, tc.token, provider.GetToken())
			if tc.extraHeaders != nil {
				assert.Equal(t, tc.extraHeaders, provider.GetExtraHeaders())
			}
		})
	}
}

func BenchmarkChatCompletions(b *testing.B) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
            "id": "test-completion-id",
            "object": "chat.completion",
            "created": 1677858242,
            "model": "gpt-3.5-turbo",
            "choices": [
                {
                    "message": {
                        "role": "assistant",
                        "content": "This is a test response for benchmarking."
                    },
                    "finish_reason": "stop",
                    "index": 0
                }
            ]
        }`))
	}))
	defer server.Close()

	ctrl := gomock.NewController(b)
	defer ctrl.Finish()
	mockClient := providers.NewMockClient(ctrl)

	mockClient.EXPECT().
		Do(gomock.Any()).
		DoAndReturn(func(req *http.Request) (*http.Response, error) {
			return http.DefaultClient.Post(server.URL+"/proxy/openai/chat/completions", "application/json", nil)
		}).
		AnyTimes()

	log, _ := logger.NewLogger("test")
	config := &registry.ProviderConfig{
		ID:       constants.OpenaiID,
		Name:     constants.OpenaiDisplayName,
		URL:      server.URL,
		Token:    "test-token",
		AuthType: constants.AuthTypeBearer,
		Endpoints: types.Endpoints{
			Chat: constants.OpenaiChatEndpoint,
		},
	}

	providerRegistry := registry.NewProviderRegistry(map[types.Provider]*registry.ProviderConfig{
		constants.OpenaiID: config,
	}, log)

	provider, _ := providerRegistry.BuildProvider(constants.OpenaiID, mockClient)

	msg := typestest.NewTextMessage(b, types.User, "Hello, how are you?")

	req := types.CreateChatCompletionRequest{
		Model: "openai/gpt-3.5-turbo",
		Messages: []types.Message{
			msg,
		},
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = provider.ChatCompletions(context.Background(), req)
	}
}

func BenchmarkListModels(b *testing.B) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"object": "list",
            "data": [
                {
                    "id": "openai/gpt-3.5-turbo",
                    "object": "model",
                    "created": 1677610602,
                    "owned_by": "openai"
                },
                {
                    "id": "openai/gpt-4",
                    "object": "model",
                    "created": 1677649963,
                    "owned_by": "openai"
                }
            ]
        }`))
	}))
	defer server.Close()

	ctrl := gomock.NewController(b)
	defer ctrl.Finish()
	mockClient := providers.NewMockClient(ctrl)

	mockClient.EXPECT().
		Do(gomock.Any()).
		DoAndReturn(func(req *http.Request) (*http.Response, error) {
			return http.DefaultClient.Get(server.URL + "/proxy/openai/models")
		}).
		AnyTimes()

	log, _ := logger.NewLogger("test")
	config := &registry.ProviderConfig{
		ID:       constants.OpenaiID,
		Name:     constants.OpenaiDisplayName,
		URL:      server.URL,
		Token:    "test-token",
		AuthType: constants.AuthTypeBearer,
		Endpoints: types.Endpoints{
			Models: constants.OpenaiModelsEndpoint,
		},
	}

	providerRegistry := registry.NewProviderRegistry(map[types.Provider]*registry.ProviderConfig{
		constants.OpenaiID: config,
	}, log)

	provider, _ := providerRegistry.BuildProvider(constants.OpenaiID, mockClient)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = provider.ListModels(context.Background())
	}
}

func BenchmarkProviderTransformations(b *testing.B) {
	ollamaData := &transformers.ListModelsResponseOllama{}
	require.NoError(b, json.Unmarshal([]byte(`{"data":[{"id":"openai/gpt-3.5-turbo"},{"id":"openai/gpt-4"}]}`), ollamaData))

	openaiData := &transformers.ListModelsResponseOpenai{}
	require.NoError(b, json.Unmarshal([]byte(`{"data":[{"id":"openai/gpt-4"},{"id":"openai/gpt-3.5-turbo"}]}`), openaiData))

	mistralData := &transformers.ListModelsResponseMistral{}
	require.NoError(b, json.Unmarshal([]byte(`{"object":"list","data":[{"id":"mistral-large-latest"},{"id":"mistral-small-latest"}]}`), mistralData))

	b.Run("OllamaTransform", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = ollamaData.Transform()
		}
	})

	b.Run("OpenAITransform", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = openaiData.Transform()
		}
	})

	b.Run("MistralTransform", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = mistralData.Transform()
		}
	})
}

type recordingReadCloser struct {
	io.Reader
	closed bool
}

func (r *recordingReadCloser) Close() error {
	r.closed = true
	return nil
}

func TestProviderListModelsClosesResponseBody(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockClient := providers.NewMockClient(ctrl)

	body := &recordingReadCloser{Reader: strings.NewReader(`{"object":"list","data":[]}`)}
	mockClient.EXPECT().
		Do(gomock.Any()).
		Return(&http.Response{StatusCode: http.StatusOK, Body: body}, nil)

	log, err := logger.NewLogger("test")
	require.NoError(t, err)

	providerRegistry := registry.NewProviderRegistry(map[types.Provider]*registry.ProviderConfig{
		constants.OpenaiID: {
			ID:       constants.OpenaiID,
			Name:     constants.OpenaiDisplayName,
			URL:      "http://localhost",
			Token:    "test-token",
			AuthType: constants.AuthTypeBearer,
			Endpoints: types.Endpoints{
				Models: constants.OpenaiModelsEndpoint,
			},
		},
	}, log)

	provider, err := providerRegistry.BuildProvider(constants.OpenaiID, mockClient)
	require.NoError(t, err)

	_, err = provider.ListModels(context.Background())
	require.NoError(t, err)
	assert.True(t, body.closed)
}
