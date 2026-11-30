package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"

	middlewares "github.com/inference-gateway/inference-gateway/api/middlewares"
	routing "github.com/inference-gateway/inference-gateway/providers/routing"
	types "github.com/inference-gateway/inference-gateway/providers/types"
)

// parseIncludeParam splits the comma-separated include value into de-duplicated
// metadata keys in first-seen order. An unrecognized key is rejected so typos fail
// loudly. Keys are checked against the generated ListModelsParamsInclude enum,
// which keeps the accepted set in sync with openapi.yaml.
func parseIncludeParam(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}

	seen := make(map[string]struct{})
	keys := make([]string, 0)
	for _, part := range strings.Split(raw, ",") {
		key := strings.TrimSpace(part)
		if key == "" {
			continue
		}
		if !types.ListModelsParamsInclude(key).Valid() {
			return nil, fmt.Errorf("unknown include value %q", key)
		}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		keys = append(keys, key)
	}
	return keys, nil
}

// includesDeprecated reports whether the request asked to list models the
// models.dev table marks as deprecated, which are hidden otherwise.
func includesDeprecated(includeKeys []string) bool {
	return slices.Contains(includeKeys, string(types.ListModelsParamsIncludeDeprecated))
}

// renderModelsResponse writes the models list as JSON. Each requested include key
// left unpopulated becomes an explicit null, so requested-but-unavailable differs
// from absent. Without include keys the typed response is written unchanged and
// stays byte-for-byte OpenAI-compatible.
func (router *RouterImpl) renderModelsResponse(w http.ResponseWriter, resp types.ListModelsResponse, includeKeys []string) {
	if !slices.Contains(includeKeys, string(types.ListModelsParamsIncludeContextWindow)) {
		for i := range resp.Data {
			resp.Data[i].ContextWindow = nil
		}
	}
	if !slices.Contains(includeKeys, string(types.ListModelsParamsIncludePricing)) {
		for i := range resp.Data {
			resp.Data[i].Pricing = nil
		}
	}
	if !slices.Contains(includeKeys, string(types.ListModelsParamsIncludeModalities)) {
		for i := range resp.Data {
			resp.Data[i].Modalities = nil
		}
	}

	if len(includeKeys) == 0 {
		middlewares.WriteJSON(w, http.StatusOK, resp)
		return
	}

	raw, err := json.Marshal(resp)
	if err != nil {
		router.logger.Error("failed to marshal models response", err)
		middlewares.WriteJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Failed to encode response"})
		return
	}

	var envelope map[string]any
	if err := json.Unmarshal(raw, &envelope); err != nil {
		router.logger.Error("failed to decode models response", err)
		middlewares.WriteJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Failed to encode response"})
		return
	}

	if data, ok := envelope["data"].([]any); ok {
		for _, item := range data {
			model, ok := item.(map[string]any)
			if !ok {
				continue
			}
			for _, key := range includeKeys {
				if key == string(types.ListModelsParamsIncludeDeprecated) {
					continue
				}
				if _, exists := model[key]; !exists {
					model[key] = nil
				}
			}
		}
	}

	middlewares.WriteJSON(w, http.StatusOK, envelope)
}

// ListModelsHandler serves the OpenAI-compatible GET /v1/models, from one provider
// with ?provider= or from all configured ones otherwise. ?include= adds per-model
// metadata (context_window, pricing, modalities) as described in parseIncludeParam.
// The deprecated key adds no field but lists models the community status table
// marks as deprecated, which are hidden by default.
func (router *RouterImpl) ListModelsHandler(w http.ResponseWriter, r *http.Request) {
	includeKeys, err := parseIncludeParam(r.URL.Query().Get("include"))
	if err != nil {
		router.logger.Error("invalid include parameter", err)
		middlewares.WriteJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), router.cfg.Server.ReadTimeout)
	defer cancel()

	response, status, msg := router.listModels(ctx, types.Provider(r.URL.Query().Get("provider")))
	if status != http.StatusOK {
		middlewares.WriteJSON(w, status, ErrorResponse{Error: msg})
		return
	}

	response.Data = routing.FilterModels(response.Data, router.cfg.AllowedModels, router.cfg.DisallowedModels, includesDeprecated(includeKeys))

	if slices.Contains(includeKeys, string(types.ListModelsParamsIncludeContextWindow)) {
		router.resolveContextWindows(ctx, response.Data)
	}

	router.renderModelsResponse(w, response, includeKeys)
}

// listModels lists the models of the given provider, or of every configured
// provider when providerID is empty.
func (router *RouterImpl) listModels(ctx context.Context, providerID types.Provider) (types.ListModelsResponse, int, string) {
	if providerID == "" {
		return router.listAllModels(ctx), http.StatusOK, ""
	}
	return router.listProviderModels(ctx, providerID)
}

// listProviderModels lists the models of a single provider. On failure it returns
// the HTTP status and client-facing message to render, http.StatusOK otherwise.
func (router *RouterImpl) listProviderModels(ctx context.Context, providerID types.Provider) (types.ListModelsResponse, int, string) {
	provider, msg, err := router.buildProvider(providerID)
	if err != nil {
		return types.ListModelsResponse{}, http.StatusBadRequest, msg
	}

	response, err := provider.ListModels(ctx)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			router.logger.Error("request timed out", err, "provider", provider.GetName())
			return types.ListModelsResponse{}, http.StatusGatewayTimeout, "Request timed out"
		}
		router.logger.Error("failed to list models", err, "provider", provider.GetName())
		return types.ListModelsResponse{}, http.StatusBadGateway, "Failed to list models"
	}
	return response, http.StatusOK, ""
}

// listAllModels fans out to every configured provider and merges their models.
// A provider that fails is logged and skipped so the others still get listed.
func (router *RouterImpl) listAllModels(ctx context.Context) types.ListModelsResponse {
	var wg sync.WaitGroup
	ch := make(chan []types.Model, len(router.cfg.Providers))

	for id := range router.cfg.Providers {
		wg.Go(func() {
			provider, err := router.registry.BuildProvider(id, router.client)
			if err != nil {
				router.logger.Error("failed to create provider", err, "provider", id)
				return
			}

			response, err := provider.ListModels(ctx)
			if err != nil {
				if errors.Is(ctx.Err(), context.DeadlineExceeded) {
					router.logger.Error("request timed out", err, "provider", id)
					return
				}
				router.logger.Error("failed to list models", err, "provider", id)
				return
			}
			ch <- response.Data
		})
	}

	wg.Wait()
	close(ch)

	allModels := make([]types.Model, 0)
	for models := range ch {
		allModels = append(allModels, models...)
	}
	return types.ListModelsResponse{Object: "list", Data: allModels}
}
