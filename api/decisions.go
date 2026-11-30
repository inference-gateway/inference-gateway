package api

import (
	"net/http"

	systemone "github.com/inference-gateway/inference-gateway/internal/decisions/systemone"
	constants "github.com/inference-gateway/inference-gateway/providers/constants"
	types "github.com/inference-gateway/inference-gateway/providers/types"
)

// DecisionsHandler serves the OpenAI-compatible POST /v1/decisions, opt-in via
// DECISIONS_ENABLED while in preview. OpenAI bodies are forwarded byte-for-byte,
// Ollama, Ollama Cloud and llama.cpp go through internal/decisions/systemone,
// and providers without a decisions endpoint receive a 400.
func (router *RouterImpl) DecisionsHandler(w http.ResponseWriter, r *http.Request) {
	if !router.capabilityEnabled(w, router.cfg.DecisionsEnabled, "Decisions", "DECISIONS_ENABLED") {
		return
	}

	router.proxyJSONBody(w, r, jsonProxy{
		apiName:        "Decisions API",
		exampleModel:   "openai/gpt-6-luna",
		accept:         contentTypeJSON,
		endpointOf:     func(e types.Endpoints) *string { return e.Decisions },
		outputModality: types.ModalityDecisions,
		translators: map[types.Provider]jsonTranslator{
			constants.OllamaID:      systemOneDecisions,
			constants.OllamaCloudID: systemOneDecisions,
			constants.LlamacppID:    systemOneDecisions,
		},
		responseTranslators: map[types.Provider]jsonResponseTranslator{
			constants.OllamaID:      systemone.Response,
			constants.OllamaCloudID: systemone.Response,
			constants.LlamacppID:    systemone.Response,
		},
	})
}

// systemOneDecisions rewrites a CreateDecisionRequest into the System One
// request Ollama and llama.cpp serve at /systemone.
func systemOneDecisions(endpoint, model string, body []byte) (string, string, []byte, error) {
	out, err := systemone.Request(model, body)
	if err != nil {
		return "", "", nil, err
	}
	return endpoint, "", out, nil
}
