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
	lipsync "github.com/inference-gateway/inference-gateway/internal/lipsync"
	stt "github.com/inference-gateway/inference-gateway/internal/stt"
	tts "github.com/inference-gateway/inference-gateway/internal/tts"
	routing "github.com/inference-gateway/inference-gateway/providers/routing"
	types "github.com/inference-gateway/inference-gateway/providers/types"
)

// localOwner is the owned_by of the gateway's built-in engines.
const localOwner = "inference-gateway"

// supportedModalities names the accepted filter values in the 400 message.
var supportedModalities = []types.Modality{types.ModalityAudio, types.ModalityDecisions, types.ModalityImage, types.ModalityText, types.ModalityVideo}

// parseListParam splits a comma-separated query value into de-duplicated values
// in first-seen order. An unrecognized value is rejected so typos fail loudly.
func parseListParam[T ~string](name, raw string, valid func(T) bool, supported []T) ([]T, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}

	seen := make(map[T]struct{})
	values := make([]T, 0)
	for _, part := range strings.Split(raw, ",") {
		value := T(strings.TrimSpace(part))
		if value == "" {
			continue
		}
		if !valid(value) {
			return nil, fmt.Errorf("unknown %s value %q, supported: %v", name, string(value), supported)
		}
		if _, dup := seen[value]; dup {
			continue
		}
		seen[value] = struct{}{}
		values = append(values, value)
	}
	return values, nil
}

// parseIncludeParam parses ?include= against the generated ListModelsParamsInclude
// enum, which keeps the accepted set in sync with openapi.yaml.
func parseIncludeParam(raw string) ([]string, error) {
	keys, err := parseListParam("include", raw, types.ListModelsParamsInclude.Valid, []types.ListModelsParamsInclude{
		types.ListModelsParamsIncludeContextWindow, types.ListModelsParamsIncludeDeprecated, types.ListModelsParamsIncludeModalities, types.ListModelsParamsIncludePricing,
	})
	if err != nil {
		return nil, err
	}
	include := make([]string, len(keys))
	for i, key := range keys {
		include[i] = string(key)
	}
	return include, nil
}

// parseModalitiesParam parses ?input_modalities= or ?output_modalities= against
// the generated Modality enum.
func parseModalitiesParam(name, raw string) ([]types.Modality, error) {
	return parseListParam(name, raw, types.Modality.Valid, supportedModalities)
}

// filterByModalities keeps the models whose modalities contain every requested
// input and output value. Without a filter every model passes, including those
// with unknown modalities, which no filter matches.
func filterByModalities(models []types.Model, input, output []types.Modality) []types.Model {
	if len(input) == 0 && len(output) == 0 {
		return models
	}
	return slices.DeleteFunc(models, func(m types.Model) bool {
		return m.Modalities == nil || !containsAll(m.Modalities.Input, input) || !containsAll(m.Modalities.Output, output)
	})
}

func containsAll(have, want []types.Modality) bool {
	for _, w := range want {
		if !slices.Contains(have, w) {
			return false
		}
	}
	return true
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
	query := r.URL.Query()
	includeKeys, err := parseIncludeParam(query.Get("include"))
	if err != nil {
		router.logger.Error("invalid include parameter", err)
		middlewares.WriteJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}
	inputModalities, err := parseModalitiesParam("input_modalities", query.Get("input_modalities"))
	if err != nil {
		middlewares.WriteJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}
	outputModalities, err := parseModalitiesParam("output_modalities", query.Get("output_modalities"))
	if err != nil {
		middlewares.WriteJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), router.cfg.Server.ReadTimeout)
	defer cancel()

	response, status, msg := router.listModels(ctx, types.Provider(query.Get("provider")))
	if status != http.StatusOK {
		middlewares.WriteJSON(w, status, ErrorResponse{Error: msg})
		return
	}

	response.Data = routing.FilterModels(response.Data, router.cfg.AllowedModels, router.cfg.DisallowedModels, includesDeprecated(includeKeys))
	response.Data = filterByModalities(response.Data, inputModalities, outputModalities)

	if slices.Contains(includeKeys, string(types.ListModelsParamsIncludeContextWindow)) {
		router.resolveContextWindows(ctx, response.Data)
	}

	router.renderModelsResponse(w, response, includeKeys)
}

// listModels lists the models of the given provider, of every configured
// provider when providerID is empty, or only the built-in engines for local.
func (router *RouterImpl) listModels(ctx context.Context, providerID types.Provider) (types.ListModelsResponse, int, string) {
	switch providerID {
	case "":
		return router.listAllModels(ctx), http.StatusOK, ""
	case types.Local:
		local := types.Local
		return types.ListModelsResponse{Object: "list", Data: router.localModels(), Provider: &local}, http.StatusOK, ""
	default:
		return router.listProviderModels(ctx, providerID)
	}
}

// localModels lists the built-in engines whose API is enabled as models served
// by the gateway itself, stamped with the gateway start time.
func (router *RouterImpl) localModels() []types.Model {
	engines := []struct {
		enabled    bool
		id         string
		modalities types.ModelModalities
	}{
		{router.cfg.TranscriptionsEnabled, stt.ReservedModelID, stt.Modalities},
		{router.cfg.AudioEnabled, tts.ReservedModelID, tts.Modalities},
		{router.cfg.VideosEnabled, lipsync.ReservedModelID, lipsync.Modalities},
	}
	models := make([]types.Model, 0, len(engines))
	for _, engine := range engines {
		if !engine.enabled {
			continue
		}
		modalities := engine.modalities
		models = append(models, types.Model{
			ID:         engine.id,
			Object:     "model",
			Created:    router.startedAt,
			OwnedBy:    localOwner,
			ServedBy:   types.Local,
			Modalities: &modalities,
		})
	}
	return models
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

	allModels := router.localModels()
	for models := range ch {
		allModels = append(allModels, models...)
	}
	return types.ListModelsResponse{Object: "list", Data: allModels}
}
