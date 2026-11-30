package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	middlewares "github.com/inference-gateway/inference-gateway/api/middlewares"
	core "github.com/inference-gateway/inference-gateway/providers/core"
	modelsdev "github.com/inference-gateway/inference-gateway/providers/modelsdev"
	routing "github.com/inference-gateway/inference-gateway/providers/routing"
	types "github.com/inference-gateway/inference-gateway/providers/types"
)

// ChatCompletionsHandler serves /v1/chat/completions: an OpenAI-format request
// is resolved to a provider (from ?provider=, a provider/model prefix, or a
// routed logical model alias), images are stripped when the resolved model
// cannot accept them, and the completion is answered in OpenAI format (streamed
// or regular). The request and response shapes live in openapi.yaml.
func (router *RouterImpl) ChatCompletionsHandler(w http.ResponseWriter, r *http.Request) {
	req, ok := router.decodeChatRequest(w, r)
	if !ok {
		return
	}

	originalModel := req.Model
	providerID := types.Provider(r.URL.Query().Get("provider"))
	routed, isRouted := router.routeLogicalModel(providerID, originalModel)
	if isRouted {
		providerID, req.Model = types.Provider(routed.Provider), routed.Model
	}

	if providerID == "" {
		var msg string
		providerID, req.Model, msg = router.resolveProvider(r, req.Model, "openai/gpt-4")
		if msg != "" {
			middlewares.WriteJSON(w, http.StatusBadRequest, ErrorResponse{Error: msg})
			return
		}
	}

	if reason := router.modelDenied(originalModel); reason != "" {
		middlewares.WriteJSON(w, http.StatusForbidden, ErrorResponse{Error: reason})
		return
	}

	provider, msg, err := router.buildProvider(providerID)
	if err != nil {
		middlewares.WriteJSON(w, http.StatusBadRequest, ErrorResponse{Error: msg})
		return
	}

	if err := router.stripImagesForNonVisionModel(&req, providerID); err != nil {
		middlewares.WriteJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Failed to process message content"})
		return
	}

	router.logger.Debug("server read timeout", "timeout", router.cfg.Server.ReadTimeout)

	if isRouted {
		w.Header().Set("X-Selected-Provider", routed.Provider)
		w.Header().Set("X-Selected-Model", routed.Model)
	}

	if req.Stream != nil && *req.Stream {
		router.streamChatCompletion(w, r, provider, providerID, req)
		return
	}
	router.completeChat(w, r, provider, providerID, req)
}

// decodeChatRequest returns the chat request the MCP middleware parked in the
// context, or decodes it from the size-capped body. On failure it has already
// answered 413 or 400 and returns false.
func (router *RouterImpl) decodeChatRequest(w http.ResponseWriter, r *http.Request) (types.CreateChatCompletionRequest, bool) {
	if mcpRequest, ok := middlewares.MCPRequestFromContext(r.Context()); ok {
		return *mcpRequest, true
	}

	var req types.CreateChatCompletionRequest
	maxBodySize := router.cfg.Server.ResolveMaxRequestBodySize()
	r.Body = http.MaxBytesReader(w, r.Body, int64(maxBodySize))
	err := json.NewDecoder(r.Body).Decode(&req)
	if err == nil {
		return req, true
	}

	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		router.logger.Error("request body too large", err)
		middlewares.WriteJSON(w, http.StatusRequestEntityTooLarge, ErrorResponse{Error: "Request body too large"})
		return req, false
	}
	router.logger.Error("failed to decode request", err)
	middlewares.WriteJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Failed to decode request"})
	return req, false
}

// routeLogicalModel looks the model up in the optional routing pool. Pools only
// apply when no ?provider= was given, so an explicit provider always wins.
func (router *RouterImpl) routeLogicalModel(providerID types.Provider, alias string) (routing.Deployment, bool) {
	if router.selector == nil || providerID != "" {
		return routing.Deployment{}, false
	}
	dep, ok := router.selector.Select(alias)
	if ok {
		router.logger.Debug("routed logical model", "alias", alias, "provider", dep.Provider, "model", dep.Model)
	}
	return dep, ok
}

// streamChatCompletion relays the provider's SSE chunks to the client until the
// upstream stream closes, a write fails, or the client goes away.
func (router *RouterImpl) streamChatCompletion(w http.ResponseWriter, r *http.Request, provider core.IProvider, providerID types.Provider, req types.CreateChatCompletionRequest) {
	middlewares.SetSSEHeaders(w)

	streamCtx := r.Context()
	streamCh, err := provider.StreamChatCompletions(streamCtx, req)
	if err != nil {
		router.logger.Error("failed to start streaming", err, "provider", providerID)
		writeProviderError(w, err)
		return
	}

	middlewares.StreamResponse(w, func(_ io.Writer) bool {
		select {
		case line, ok := <-streamCh:
			if !ok {
				router.logger.Debug("stream closed", "provider", providerID)
				return false
			}
			return router.writeStreamChunk(w, providerID, line)
		case <-streamCtx.Done():
			return false
		}
	})
}

// writeStreamChunk forwards one SSE chunk, extending the write deadline so a
// long stream is not cut by the server write timeout.
func (router *RouterImpl) writeStreamChunk(w http.ResponseWriter, providerID types.Provider, line []byte) bool {
	middlewares.ResetWriteDeadline(w, router.cfg.Server.WriteTimeout)

	router.logger.Debug("stream chunk",
		"provider", providerID,
		"bytes", len(line),
		"line", string(line))

	if _, err := w.Write(line); err != nil {
		router.logger.Error("failed to write chunk", err)
		return false
	}
	return true
}

// completeChat answers a non-streaming chat completion, bounded by the server
// read timeout and mapped to 504 when that timeout is hit.
func (router *RouterImpl) completeChat(w http.ResponseWriter, r *http.Request, provider core.IProvider, providerID types.Provider, req types.CreateChatCompletionRequest) {
	ctx, cancel := context.WithTimeout(r.Context(), router.cfg.Server.ReadTimeout)
	defer cancel()

	w.Header().Set("Content-Type", contentTypeJSON)
	response, err := provider.ChatCompletions(ctx, req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			router.logger.Error("request timed out", err, "provider", providerID)
			middlewares.WriteJSON(w, http.StatusGatewayTimeout, ErrorResponse{Error: "Request timed out"})
			return
		}
		router.logger.Error("failed to generate tokens", err, "provider", providerID)
		writeProviderError(w, err)
		return
	}

	middlewares.WriteJSON(w, http.StatusOK, response)
}

// stripImagesForNonVisionModel removes image parts from a request whose
// resolved model cannot accept images, keeping the text so a text-only
// model still answers instead of failing upstream. Unknown models are
// passed through, per modelsdev.AcceptsImages, and a message whose
// content cannot be rewritten is returned as an error.
func (router *RouterImpl) stripImagesForNonVisionModel(req *types.CreateChatCompletionRequest, providerID types.Provider) error {
	if !router.cfg.VisionEnabled {
		return nil
	}

	imageCount := 0
	for _, message := range req.Messages {
		if message.HasImageContent() {
			imageCount++
		}
	}
	if imageCount == 0 || modelsdev.AcceptsImages(providerID, req.Model) {
		return nil
	}

	router.logger.Info("filtering images from non-vision model request",
		"provider", providerID,
		"model", req.Model,
		"messagesWithImages", imageCount)

	for i := range req.Messages {
		if !req.Messages[i].HasImageContent() {
			continue
		}
		if err := req.Messages[i].StripImageContent(); err != nil {
			router.logger.Error("failed to strip image content from message", err)
			return err
		}
	}

	router.logger.Debug("images stripped from request, continuing with text-only content")
	return nil
}

// writeProviderError relays an upstream provider failure to the client with
// the upstream status and its Retry-After header, so clients can tell a quota
// wall from a transient error. Errors without an upstream status become 400.
func writeProviderError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	var httpErr *core.HTTPError
	if errors.As(err, &httpErr) {
		status = httpErr.StatusCode
		if httpErr.RetryAfter != "" {
			w.Header().Set("Retry-After", httpErr.RetryAfter)
		}
	}
	middlewares.WriteJSON(w, status, ErrorResponse{Error: err.Error()})
}
