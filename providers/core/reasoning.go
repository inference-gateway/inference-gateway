package core

import (
	constants "github.com/inference-gateway/inference-gateway/providers/constants"
	types "github.com/inference-gateway/inference-gateway/providers/types"
)

// thinkingDisabled is the thinking type that switches a provider's reasoning off
const thinkingDisabled = "disabled"

type thinkingSwitch struct {
	Type string `json:"type"`
}

// thinkingChatRequest is the chat body for providers that switch reasoning
// with a thinking object and ignore reasoning_effort on their chat endpoint.
type thinkingChatRequest struct {
	types.CreateChatCompletionRequest
	Thinking thinkingSwitch `json:"thinking"`
}

// thinkingSwitchProviders are the providers whose chat endpoint takes the thinking object
var thinkingSwitchProviders = map[types.Provider]bool{
	constants.AnthropicID: true,
	constants.MinimaxID:   true,
	constants.MoonshotID:  true,
}

// inProviderDialect returns the chat body to send upstream: the request as is,
// or with reasoning_effort none rewritten into the provider's own off switch.
func (p *ProviderImpl) inProviderDialect(req types.CreateChatCompletionRequest) any {
	if !reasoningSwitchedOff(req) || !thinkingSwitchProviders[*p.GetID()] {
		return req
	}

	req.ReasoningEffort = nil
	return thinkingChatRequest{
		CreateChatCompletionRequest: req,
		Thinking:                    thinkingSwitch{Type: thinkingDisabled},
	}
}

func reasoningSwitchedOff(req types.CreateChatCompletionRequest) bool {
	return req.ReasoningEffort != nil && *req.ReasoningEffort == types.CreateChatCompletionRequestReasoningEffortNone
}
