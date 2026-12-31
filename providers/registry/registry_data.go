// Code generated from OpenAPI schema. DO NOT EDIT.
package registry

import (
	constants "github.com/inference-gateway/inference-gateway/providers/constants"
	types "github.com/inference-gateway/inference-gateway/providers/types"
)

// The registry of all providers
var Registry = map[types.Provider]*ProviderConfig{
	constants.AnthropicID: {
		ID:       constants.AnthropicID,
		Name:     constants.AnthropicDisplayName,
		URL:      constants.AnthropicDefaultBaseURL,
		AuthType: constants.AuthTypeXheader,
		ExtraHeaders: map[string][]string{
			"anthropic-version": {"2023-06-01"},
		},
		Endpoints: types.Endpoints{
			Models: constants.AnthropicModelsEndpoint,
			Chat:   constants.AnthropicChatEndpoint,
		},
	},
	constants.CloudflareID: {
		ID:       constants.CloudflareID,
		Name:     constants.CloudflareDisplayName,
		URL:      constants.CloudflareDefaultBaseURL,
		AuthType: constants.AuthTypeBearer,
		Endpoints: types.Endpoints{
			Models: constants.CloudflareModelsEndpoint,
			Chat:   constants.CloudflareChatEndpoint,
		},
	},
	constants.CohereID: {
		ID:       constants.CohereID,
		Name:     constants.CohereDisplayName,
		URL:      constants.CohereDefaultBaseURL,
		AuthType: constants.AuthTypeBearer,
		Endpoints: types.Endpoints{
			Models: constants.CohereModelsEndpoint,
			Chat:   constants.CohereChatEndpoint,
		},
	},
	constants.DeepseekID: {
		ID:       constants.DeepseekID,
		Name:     constants.DeepseekDisplayName,
		URL:      constants.DeepseekDefaultBaseURL,
		AuthType: constants.AuthTypeBearer,
		Endpoints: types.Endpoints{
			Models: constants.DeepseekModelsEndpoint,
			Chat:   constants.DeepseekChatEndpoint,
		},
	},
	constants.ElevenlabsID: {
		ID:         constants.ElevenlabsID,
		Name:       constants.ElevenlabsDisplayName,
		URL:        constants.ElevenlabsDefaultBaseURL,
		AuthType:   constants.AuthTypeXheader,
		AuthHeader: "xi-api-key",
		Endpoints: types.Endpoints{
			Models:         constants.ElevenlabsModelsEndpoint,
			Chat:           constants.ElevenlabsChatEndpoint,
			ImagesEdits:    ptr(constants.ElevenlabsImagesEditsEndpoint),
			ImagesRetrieve: ptr(constants.ElevenlabsImagesRetrieveEndpoint),
			Speech:         ptr(constants.ElevenlabsSpeechEndpoint),
			SFX:            ptr(constants.ElevenlabsSFXEndpoint),
			SFXVideo:       ptr(constants.ElevenlabsSFXVideoEndpoint),
			Music:          ptr(constants.ElevenlabsMusicEndpoint),
			Videos:         ptr(constants.ElevenlabsVideosEndpoint),
			VideosRetrieve: ptr(constants.ElevenlabsVideosRetrieveEndpoint),
			Voices:         ptr(constants.ElevenlabsVoicesEndpoint),
			VoicesCreate:   ptr(constants.ElevenlabsVoicesCreateEndpoint),
		},
	},
	constants.GoogleID: {
		ID:       constants.GoogleID,
		Name:     constants.GoogleDisplayName,
		URL:      constants.GoogleDefaultBaseURL,
		AuthType: constants.AuthTypeBearer,
		Endpoints: types.Endpoints{
			Models: constants.GoogleModelsEndpoint,
			Chat:   constants.GoogleChatEndpoint,
		},
	},
	constants.GreenptID: {
		ID:       constants.GreenptID,
		Name:     constants.GreenptDisplayName,
		URL:      constants.GreenptDefaultBaseURL,
		AuthType: constants.AuthTypeBearer,
		Endpoints: types.Endpoints{
			Models: constants.GreenptModelsEndpoint,
			Chat:   constants.GreenptChatEndpoint,
		},
	},
	constants.GroqID: {
		ID:       constants.GroqID,
		Name:     constants.GroqDisplayName,
		URL:      constants.GroqDefaultBaseURL,
		AuthType: constants.AuthTypeBearer,
		Endpoints: types.Endpoints{
			Models: constants.GroqModelsEndpoint,
			Chat:   constants.GroqChatEndpoint,
		},
	},
	constants.LlamacppID: {
		ID:       constants.LlamacppID,
		Name:     constants.LlamacppDisplayName,
		URL:      constants.LlamacppDefaultBaseURL,
		AuthType: constants.AuthTypeBearer,
		Endpoints: types.Endpoints{
			Models:    constants.LlamacppModelsEndpoint,
			Chat:      constants.LlamacppChatEndpoint,
			Decisions: ptr(constants.LlamacppDecisionsEndpoint),
			Speech:    ptr(constants.LlamacppSpeechEndpoint),
		},
	},
	constants.MartllmID: {
		ID:       constants.MartllmID,
		Name:     constants.MartllmDisplayName,
		URL:      constants.MartllmDefaultBaseURL,
		AuthType: constants.AuthTypeBearer,
		Endpoints: types.Endpoints{
			Models: constants.MartllmModelsEndpoint,
			Chat:   constants.MartllmChatEndpoint,
		},
	},
	constants.MinimaxID: {
		ID:       constants.MinimaxID,
		Name:     constants.MinimaxDisplayName,
		URL:      constants.MinimaxDefaultBaseURL,
		AuthType: constants.AuthTypeBearer,
		Endpoints: types.Endpoints{
			Models: constants.MinimaxModelsEndpoint,
			Chat:   constants.MinimaxChatEndpoint,
		},
	},
	constants.MireloID: {
		ID:       constants.MireloID,
		Name:     constants.MireloDisplayName,
		URL:      constants.MireloDefaultBaseURL,
		AuthType: constants.AuthTypeBearer,
		Endpoints: types.Endpoints{
			Models:         constants.MireloModelsEndpoint,
			Chat:           constants.MireloChatEndpoint,
			SFX:            ptr(constants.MireloSFXEndpoint),
			SFXVideo:       ptr(constants.MireloSFXVideoEndpoint),
			Assets:         ptr(constants.MireloAssetsEndpoint),
			Videos:         ptr(constants.MireloVideosEndpoint),
			VideosRetrieve: ptr(constants.MireloVideosRetrieveEndpoint),
		},
	},
	constants.MistralID: {
		ID:       constants.MistralID,
		Name:     constants.MistralDisplayName,
		URL:      constants.MistralDefaultBaseURL,
		AuthType: constants.AuthTypeBearer,
		Endpoints: types.Endpoints{
			Models: constants.MistralModelsEndpoint,
			Chat:   constants.MistralChatEndpoint,
		},
	},
	constants.MoonshotID: {
		ID:       constants.MoonshotID,
		Name:     constants.MoonshotDisplayName,
		URL:      constants.MoonshotDefaultBaseURL,
		AuthType: constants.AuthTypeBearer,
		Endpoints: types.Endpoints{
			Models: constants.MoonshotModelsEndpoint,
			Chat:   constants.MoonshotChatEndpoint,
		},
	},
	constants.NexrouteID: {
		ID:       constants.NexrouteID,
		Name:     constants.NexrouteDisplayName,
		URL:      constants.NexrouteDefaultBaseURL,
		AuthType: constants.AuthTypeBearer,
		Endpoints: types.Endpoints{
			Models: constants.NexrouteModelsEndpoint,
			Chat:   constants.NexrouteChatEndpoint,
		},
	},
	constants.NvidiaID: {
		ID:       constants.NvidiaID,
		Name:     constants.NvidiaDisplayName,
		URL:      constants.NvidiaDefaultBaseURL,
		AuthType: constants.AuthTypeBearer,
		Endpoints: types.Endpoints{
			Models: constants.NvidiaModelsEndpoint,
			Chat:   constants.NvidiaChatEndpoint,
		},
	},
	constants.OllamaID: {
		ID:       constants.OllamaID,
		Name:     constants.OllamaDisplayName,
		URL:      constants.OllamaDefaultBaseURL,
		AuthType: constants.AuthTypeNone,
		Endpoints: types.Endpoints{
			Models:    constants.OllamaModelsEndpoint,
			Chat:      constants.OllamaChatEndpoint,
			Decisions: ptr(constants.OllamaDecisionsEndpoint),
		},
	},
	constants.OllamaCloudID: {
		ID:       constants.OllamaCloudID,
		Name:     constants.OllamaCloudDisplayName,
		URL:      constants.OllamaCloudDefaultBaseURL,
		AuthType: constants.AuthTypeBearer,
		Endpoints: types.Endpoints{
			Models:    constants.OllamaCloudModelsEndpoint,
			Chat:      constants.OllamaCloudChatEndpoint,
			Decisions: ptr(constants.OllamaCloudDecisionsEndpoint),
		},
	},
	constants.OpenaiID: {
		ID:       constants.OpenaiID,
		Name:     constants.OpenaiDisplayName,
		URL:      constants.OpenaiDefaultBaseURL,
		AuthType: constants.AuthTypeBearer,
		Endpoints: types.Endpoints{
			Models:      constants.OpenaiModelsEndpoint,
			Chat:        constants.OpenaiChatEndpoint,
			Responses:   ptr(constants.OpenaiResponsesEndpoint),
			Decisions:   ptr(constants.OpenaiDecisionsEndpoint),
			Images:      ptr(constants.OpenaiImagesEndpoint),
			ImagesEdits: ptr(constants.OpenaiImagesEditsEndpoint),
			Speech:      ptr(constants.OpenaiSpeechEndpoint),
		},
	},
	constants.WebwrightID: {
		ID:       constants.WebwrightID,
		Name:     constants.WebwrightDisplayName,
		URL:      constants.WebwrightDefaultBaseURL,
		AuthType: constants.AuthTypeBearer,
		Endpoints: types.Endpoints{
			Models: constants.WebwrightModelsEndpoint,
			Chat:   constants.WebwrightChatEndpoint,
		},
	},
	constants.ZaiID: {
		ID:       constants.ZaiID,
		Name:     constants.ZaiDisplayName,
		URL:      constants.ZaiDefaultBaseURL,
		AuthType: constants.AuthTypeBearer,
		Endpoints: types.Endpoints{
			Models: constants.ZaiModelsEndpoint,
			Chat:   constants.ZaiChatEndpoint,
		},
	},
}
