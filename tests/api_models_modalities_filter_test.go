package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"

	config "github.com/inference-gateway/inference-gateway/config"
	lipsync "github.com/inference-gateway/inference-gateway/internal/lipsync"
	stt "github.com/inference-gateway/inference-gateway/internal/stt"
	tts "github.com/inference-gateway/inference-gateway/internal/tts"
	constants "github.com/inference-gateway/inference-gateway/providers/constants"
	types "github.com/inference-gateway/inference-gateway/providers/types"
)

// deprecatedListing lists the fixture's speech models too, which models.dev marks deprecated.
const deprecatedListing = "/v1/models?include=deprecated"

func newModalitiesFilterServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/proxy/openai/models", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"tts-1","object":"model","created":1750000000,"owned_by":"openai"},{"id":"whisper-1","object":"model","created":1750000000,"owned_by":"openai"},{"id":"gpt-nonexistent","object":"model","created":1750000000,"owned_by":"openai"}]}`))
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func listModelIDs(t *testing.T, handler http.Handler, url string) (int, []string, map[string]map[string]any) {
	t.Helper()
	w := httptest.NewRecorder()
	req, err := http.NewRequest("GET", url, nil)
	require.NoError(t, err)
	handler.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		return w.Code, nil, nil
	}
	models := modelsByID(t, w.Body.Bytes())
	ids := make([]string, 0, len(models))
	for id := range models {
		ids = append(ids, id)
	}
	return w.Code, ids, models
}

func TestListModelsHandler_ModalityFilters(t *testing.T) {
	server := newModalitiesFilterServer(t)
	providerCfg := contextWindowProviderConfig(server.URL, constants.OpenaiID)
	r := newContextWindowRouter(t, server, providerCfg)

	tests := []struct {
		name  string
		query string
		want  []string
	}{
		{"no filter keeps models without metadata", "", []string{"openai/tts-1", "openai/whisper-1", "openai/gpt-nonexistent"}},
		{"input audio drops text-in and unknown models", "&input_modalities=audio", []string{"openai/whisper-1"}},
		{"output audio keeps speech synthesis only", "&output_modalities=audio", []string{"openai/tts-1"}},
		{"both filters combine", "&input_modalities=audio&output_modalities=text", []string{"openai/whisper-1"}},
		{"filters combine with provider", "&provider=openai&output_modalities=audio", []string{"openai/tts-1"}},
		{"unsatisfiable filter answers an empty list", "&input_modalities=video", []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, ids, models := listModelIDs(t, r, deprecatedListing+tt.query)
			require.Equal(t, http.StatusOK, code)
			assert.ElementsMatch(t, tt.want, ids)
			for id, model := range models {
				_, exists := model["modalities"]
				assert.False(t, exists, "filtering must not add modalities to %q without include", id)
			}
		})
	}

	t.Run("unknown modality answers 400 naming the value", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, err := http.NewRequest("GET", "/v1/models?input_modalities=audio,smell", nil)
		require.NoError(t, err)
		r.ServeHTTP(w, req)
		require.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), `unknown input_modalities value \"smell\"`)
		assert.Contains(t, w.Body.String(), "audio")
	})
}

func TestListModelsHandler_LocalEngines(t *testing.T) {
	engines := []struct {
		name       string
		gate       func(*config.Config)
		id         string
		modalities types.ModelModalities
	}{
		{"transcriptions", func(c *config.Config) { c.TranscriptionsEnabled = true }, stt.ReservedModelID, stt.Modalities},
		{"audio", func(c *config.Config) { c.AudioEnabled = true }, tts.ReservedModelID, tts.Modalities},
		{"videos", func(c *config.Config) { c.VideosEnabled = true }, lipsync.ReservedModelID, lipsync.Modalities},
	}

	server := newModalitiesFilterServer(t)
	providerCfg := contextWindowProviderConfig(server.URL, constants.OpenaiID)

	t.Run("every gate off lists no engine and provider=local answers an empty list", func(t *testing.T) {
		r := newContextWindowRouter(t, server, providerCfg)
		_, ids, _ := listModelIDs(t, r, deprecatedListing)
		assert.ElementsMatch(t, []string{"openai/tts-1", "openai/whisper-1", "openai/gpt-nonexistent"}, ids)

		code, ids, _ := listModelIDs(t, r, "/v1/models?provider=local")
		require.Equal(t, http.StatusOK, code)
		assert.Empty(t, ids)
	})

	for _, engine := range engines {
		t.Run(engine.name, func(t *testing.T) {
			r := newContextWindowRouterWithConfig(t, server, providerCfg, engine.gate)

			code, ids, models := listModelIDs(t, r, "/v1/models?provider=local&include=modalities")
			require.Equal(t, http.StatusOK, code)
			require.Equal(t, []string{engine.id}, ids)
			model := models[engine.id]
			assert.Equal(t, "local", model["served_by"])
			assert.Equal(t, "inference-gateway", model["owned_by"])
			assert.Equal(t, "model", model["object"])
			assert.Greater(t, model["created"], float64(0))
			modalities, ok := model["modalities"].(map[string]any)
			require.True(t, ok)
			assert.Len(t, modalities["input"], len(engine.modalities.Input))
			assert.Len(t, modalities["output"], len(engine.modalities.Output))

			_, ids, _ = listModelIDs(t, r, "/v1/models")
			assert.Contains(t, ids, engine.id, "the engine is merged into the full listing")

			filter := "/v1/models?input_modalities=" + string(engine.modalities.Input[0]) + "&output_modalities=" + string(engine.modalities.Output[0])
			_, ids, _ = listModelIDs(t, r, filter)
			assert.Contains(t, ids, engine.id, "the engine matches its own modalities")
		})
	}
}
