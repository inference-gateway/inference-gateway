package api

import (
	"bytes"
	"encoding/json"
	"net/http"

	semconv "go.opentelemetry.io/otel/semconv/v1.41.0"
	trace "go.opentelemetry.io/otel/trace"

	middlewares "github.com/inference-gateway/inference-gateway/api/middlewares"
	constants "github.com/inference-gateway/inference-gateway/providers/constants"
	types "github.com/inference-gateway/inference-gateway/providers/types"
)

// Responses API constants.
const (
	// responsesAPIName labels the Responses API in logs and errors.
	responsesAPIName = "Responses API"

	// responsesNotSupportedMessage points clients of providers without a native
	// Responses API at /v1/chat/completions.
	responsesNotSupportedMessage = "The Responses API is not supported by this provider yet. Use /v1/chat/completions instead."
)

// ResponsesHandler serves the OpenAI-compatible POST /v1/responses. The body is
// forwarded byte-for-byte with only the model prefix stripped, and the response,
// ResponseStreamEvent frames included, is relayed verbatim. Providers without a
// native Responses API receive a 400 (ResponsesNotSupported).
func (router *RouterImpl) ResponsesHandler(w http.ResponseWriter, r *http.Request) {
	body, ok := router.readBodyOrRespond(w, r)
	if !ok {
		return
	}

	var req struct {
		Model  string `json:"model"`
		Stream *bool  `json:"stream"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		router.logger.Error("failed to decode request", err)
		middlewares.WriteJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Failed to decode request"})
		return
	}

	originalModel := req.Model
	model := req.Model
	providerID, model, msg := router.resolveProvider(r, model, "openai/gpt-4o")
	if msg != "" {
		middlewares.WriteJSON(w, http.StatusBadRequest, ErrorResponse{Error: msg})
		return
	}

	span := trace.SpanFromContext(r.Context())
	span.SetAttributes(
		semconv.GenAIProviderNameKey.String(string(providerID)),
		semconv.GenAIRequestModel(originalModel),
	)

	if reason := router.modelDenied(originalModel); reason != "" {
		middlewares.WriteJSON(w, http.StatusForbidden, ErrorResponse{Error: reason})
		return
	}

	if providerID != constants.OpenaiID {
		router.logger.Error("responses api not supported by provider", nil, "provider", providerID)
		middlewares.WriteJSON(w, http.StatusBadRequest, ErrorResponse{Error: responsesNotSupportedMessage})
		return
	}

	provider, msg, err := router.buildProvider(providerID)
	if err != nil {
		middlewares.WriteJSON(w, http.StatusBadRequest, ErrorResponse{Error: msg})
		return
	}

	endpoint, msg := router.providerEndpoint(provider, func(e types.Endpoints) *string { return e.Responses }, responsesAPIName, responsesNotSupportedMessage)
	if msg != "" {
		middlewares.WriteJSON(w, http.StatusBadRequest, ErrorResponse{Error: msg})
		return
	}

	if model != originalModel {
		rewritten, err := router.rewriteModelOrRespond(w, body, model)
		if err != nil {
			return
		}
		body = rewritten
	}

	isStreaming := req.Stream != nil && *req.Stream
	if f := router.forwardUpstream(w, r, provider, upstreamRequest{
		endpointPath: endpoint,
		body:         bytes.NewReader(body),
		contentType:  contentTypeJSON,
		accept:       acceptHeaderFor(isStreaming),
		streaming:    isStreaming,
	}); f != nil {
		middlewares.WriteJSON(w, f.status, ErrorResponse{Error: f.message})
	}
}
