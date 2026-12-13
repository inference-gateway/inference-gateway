package middleware_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	assert "github.com/stretchr/testify/assert"
	gomock "go.uber.org/mock/gomock"

	mocks "github.com/inference-gateway/inference-gateway/tests/mocks"

	middlewares "github.com/inference-gateway/inference-gateway/api/middlewares"
	config "github.com/inference-gateway/inference-gateway/config"
	guardrails "github.com/inference-gateway/inference-gateway/internal/guardrails"
	types "github.com/inference-gateway/inference-gateway/providers/types"
	typestest "github.com/inference-gateway/inference-gateway/providers/types/typestest"
)

func TestNewGuardrailsMiddleware(t *testing.T) {
	tests := []struct {
		name       string
		enabled    bool
		expectNoop bool
	}{
		{
			name:       "Disabled returns Noop",
			enabled:    false,
			expectNoop: true,
		},
		{
			name:       "Enabled returns real middleware",
			enabled:    true,
			expectNoop: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockLogger := mocks.NewMockLogger(ctrl)
			cfg := config.Config{
				Guardrails: &config.GuardrailsConfig{
					Enabled: tt.enabled,
				},
			}

			if !tt.enabled {
				mockLogger.EXPECT().Info("guardrails disabled, using no-op middleware")
			}

			mw := middlewares.NewGuardrailsMiddleware(nil, nil, nil, mockLogger, nil, cfg)
			assert.NotNil(t, mw)
			handler := mw.Middleware()
			assert.NotNil(t, handler)
		})
	}
}

func TestGuardrailsMiddleware_Noop(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockLogger := mocks.NewMockLogger(ctrl)
	mockLogger.EXPECT().Info("guardrails disabled, using no-op middleware")

	cfg := config.Config{
		Guardrails: &config.GuardrailsConfig{
			Enabled: false,
		},
	}

	mw := middlewares.NewGuardrailsMiddleware(nil, nil, nil, mockLogger, nil, cfg)

	router := http.NewServeMux()

	handlerCalled := false
	router.HandleFunc("POST "+"/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		handlerCalled = true
		middlewares.WriteJSON(w, http.StatusOK, map[string]any{"message": "success"})
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{"model":"test","messages":[]}`))
	req.Header.Set("Content-Type", "application/json")

	mw.Middleware()(router).ServeHTTP(w, req)

	assert.True(t, handlerCalled, "Noop middleware should call next handler")
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGuardrailsMiddleware_BlockRequest(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockLogger := mocks.NewMockLogger(ctrl)
	mockLogger.EXPECT().Info(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	cfg := config.Config{
		Guardrails: &config.GuardrailsConfig{
			Enabled:   true,
			PolicyDir: "",
			FailMode:  "closed",
		},
		Server: &config.ServerConfig{
			MaxRequestBodySize: 10485760,
		},
	}

	evaluator, err := guardrails.NewEvaluator(context.Background(), "")
	assert.NoError(t, err)

	mw := middlewares.NewGuardrailsMiddleware(evaluator, nil, nil, mockLogger, nil, cfg)

	router := http.NewServeMux()

	handlerCalled := false
	router.HandleFunc("POST "+"/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		handlerCalled = true
		middlewares.WriteJSON(w, http.StatusOK, map[string]any{"message": "success"})
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{"model":"test","messages":[]}`))
	req.Header.Set("Content-Type", "application/json")

	mw.Middleware()(router).ServeHTTP(w, req)

	assert.True(t, handlerCalled)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGuardrailsMiddleware_ZeroMaxRequestBodySizeUsesDefault(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockLogger := mocks.NewMockLogger(ctrl)
	mockLogger.EXPECT().Info(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	cfg := config.Config{
		Guardrails: &config.GuardrailsConfig{Enabled: true, FailMode: "closed"},
		Server:     &config.ServerConfig{MaxRequestBodySize: 0},
	}

	evaluator, err := guardrails.NewEvaluator(context.Background(), "")
	assert.NoError(t, err)

	mw := middlewares.NewGuardrailsMiddleware(evaluator, nil, nil, mockLogger, nil, cfg)

	router := http.NewServeMux()

	handlerCalled := false
	router.HandleFunc("POST "+"/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		handlerCalled = true
		middlewares.WriteJSON(w, http.StatusOK, map[string]any{"message": "success"})
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{"model":"test","messages":[]}`))
	req.Header.Set("Content-Type", "application/json")

	mw.Middleware()(router).ServeHTTP(w, req)

	assert.True(t, handlerCalled)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGuardrailsMiddleware_Detectors(t *testing.T) {
	detectors := guardrails.DefaultDetectors()

	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{
			name:     "detect API key",
			input:    `api_key=sk-12345678901234567890`,
			expected: 1,
		},
		{
			name:     "detect bearer token",
			input:    `Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9`,
			expected: 1,
		},
		{
			name:     "detect email",
			input:    `user@example.com`,
			expected: 1,
		},
		{
			name:     "no match for safe text",
			input:    `Hello, how are you?`,
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results := guardrails.ScanDetectors(tt.input, detectors)
			assert.Len(t, results, tt.expected)
		})
	}
}

func TestGuardrailsMiddleware_RedactSensitive(t *testing.T) {
	detectors := guardrails.DefaultDetectors()

	input := `api_key=sk-12345678901234567890 and email is user@example.com`
	redacted := guardrails.RedactSensitive(input, detectors)

	assert.NotContains(t, redacted, "sk-12345678901234567890", "API key should be redacted")
	assert.Contains(t, redacted, "[REDACTED]", "Should contain redacted markers")
	assert.Contains(t, redacted, "user@example.com", "Email should not be redacted (redact=false)")
}

func TestGuardrailsMiddleware_LuhnCheck(t *testing.T) {
	detectors := guardrails.DefaultDetectors()

	validCard := "4111111111111111"
	results := guardrails.ScanDetectors(validCard, detectors)
	assert.Len(t, results, 1, "Valid credit card should be detected")

	invalidCard := "1234567890123456"
	results = guardrails.ScanDetectors(invalidCard, detectors)
	assert.Len(t, results, 0, "Invalid Luhn number should not be detected as credit card")
}

func TestGuardrailsMiddleware_ExternalClient(t *testing.T) {
	client := guardrails.NewExternalClient("", 0)
	dec, err := client.Check(context.Background(), &guardrails.Input{
		Method: "POST",
		Path:   "/v1/chat/completions",
		Phase:  "pre_call",
	})
	assert.NoError(t, err)
	assert.Equal(t, guardrails.ActionAllow, dec.Action)
}

func TestGuardrailsMiddleware_PolicyCompile(t *testing.T) {
	evaluator, err := guardrails.NewEvaluator(context.Background(), "../../examples/guardrails/docker-compose/policies")
	assert.NoError(t, err, "example policies should compile without error")
	assert.NotNil(t, evaluator)

	dec, err := evaluator.Eval(context.Background(), &guardrails.Input{
		Method: "POST",
		Path:   "/v1/chat/completions",
		Phase:  "pre_call",
		Request: &guardrails.Req{
			Body:  `{"model":"test","messages":[]}`,
			Model: "test",
		},
	})
	assert.NoError(t, err)
	assert.Equal(t, guardrails.ActionAllow, dec.Action)
}

func TestGuardrailsMiddleware_NonStreamingPostCall(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockLogger := mocks.NewMockLogger(ctrl)
	mockLogger.EXPECT().Info(gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any()).AnyTimes()
	mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

	cfg := config.Config{
		Guardrails: &config.GuardrailsConfig{
			Enabled:   true,
			PolicyDir: "",
			FailMode:  "closed",
		},
		Server: &config.ServerConfig{
			MaxRequestBodySize: 10485760,
		},
	}

	evaluator, err := guardrails.NewEvaluator(context.Background(), "")
	assert.NoError(t, err)

	mw := middlewares.NewGuardrailsMiddleware(evaluator, nil, nil, mockLogger, nil, cfg)

	router := http.NewServeMux()

	requestData := types.CreateChatCompletionRequest{
		Model: "gpt-4",
		Messages: []types.Message{
			typestest.NewTextMessage(t, types.User, "Hello"),
		},
	}
	requestBody, _ := json.Marshal(requestData)

	router.HandleFunc("POST "+"/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		response := types.CreateChatCompletionResponse{
			ID:    "test-id",
			Model: "gpt-4",
			Choices: []types.ChatCompletionChoice{
				{
					Message:      typestest.NewTextMessage(t, types.Assistant, "Hello! How can I help you?"),
					FinishReason: types.Stop,
				},
			},
		}
		middlewares.WriteJSON(w, http.StatusOK, response)
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/v1/chat/completions", bytes.NewReader(requestBody))
	req.Header.Set("Content-Type", "application/json")

	mw.Middleware()(router).ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp types.CreateChatCompletionResponse
	err = json.Unmarshal(w.Body.Bytes(), &resp)
	assert.NoError(t, err)
	content, err := resp.Choices[0].Message.Content.AsMessageContent0()
	assert.NoError(t, err)
	assert.Equal(t, "Hello! How can I help you?", content)
}

func TestGuardrailsMiddleware_ExamplePolicyBlocks(t *testing.T) {
	evaluator, err := guardrails.NewEvaluator(context.Background(), "../../examples/guardrails/docker-compose/policies")
	assert.NoError(t, err)

	tests := []struct {
		name     string
		identity map[string]any
		want     string
	}{
		{name: "Member of ml-eng", identity: map[string]any{"groups": []any{"ml-eng"}}, want: guardrails.ActionAllow},
		{name: "Authenticated outside ml-eng", identity: map[string]any{"groups": []any{"sales"}}, want: guardrails.ActionBlock},
		{name: "Unauthenticated", identity: nil, want: guardrails.ActionAllow},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dec, err := evaluator.Eval(context.Background(), &guardrails.Input{
				Method:   "POST",
				Path:     "/v1/chat/completions",
				Phase:    guardrails.PhasePreCall,
				Request:  &guardrails.Req{Body: `{"model":"openai/gpt-5.6","messages":[]}`, Model: "openai/gpt-5.6"},
				Identity: tt.identity,
			})
			assert.NoError(t, err)
			assert.Equal(t, tt.want, dec.Action)
		})
	}
}

func TestGuardrailsMiddleware_GCPIdentityPolicy(t *testing.T) {
	evaluator, err := guardrails.NewEvaluator(context.Background(), "../../examples/auth/gcp/docker-compose/policies")
	assert.NoError(t, err, "example policy should compile without error")

	tests := []struct {
		name     string
		identity map[string]any
		want     string
	}{
		{name: "Allowed service account", identity: map[string]any{"email": "inference-gateway-client@YOUR_PROJECT_ID.iam.gserviceaccount.com"}, want: guardrails.ActionAllow},
		{name: "Other Google identity", identity: map[string]any{"email": "someone@example.com"}, want: guardrails.ActionBlock},
		{name: "Unauthenticated request", identity: nil, want: guardrails.ActionAllow},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dec, err := evaluator.Eval(context.Background(), &guardrails.Input{
				Method:   "POST",
				Path:     "/v1/chat/completions",
				Phase:    guardrails.PhasePreCall,
				Request:  &guardrails.Req{Body: `{"model":"test","messages":[]}`, Model: "test"},
				Identity: tt.identity,
			})
			assert.NoError(t, err)
			assert.Equal(t, tt.want, dec.Action)
		})
	}
}
