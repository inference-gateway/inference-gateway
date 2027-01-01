package core

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	otelapi "go.opentelemetry.io/otel"
	propagation "go.opentelemetry.io/otel/propagation"

	logger "github.com/inference-gateway/inference-gateway/internal/platform/logger"
	client "github.com/inference-gateway/inference-gateway/providers/client"
	constants "github.com/inference-gateway/inference-gateway/providers/constants"
	transformers "github.com/inference-gateway/inference-gateway/providers/transformers"
	types "github.com/inference-gateway/inference-gateway/providers/types"
)

// HTTPError represents an HTTP error with status code and message
type HTTPError struct {
	StatusCode int
	Message    string
	RetryAfter string
}

func (e *HTTPError) Error() string {
	return e.Message
}

type ProviderImpl struct {
	ID           *types.Provider
	Name         string
	URL          string
	Token        string
	AuthType     string
	AuthHeader   string
	ExtraHeaders map[string][]string
	Endpoints    types.Endpoints
	Client       client.Client
	Logger       logger.Logger
}

func (p *ProviderImpl) GetID() *types.Provider {
	return p.ID
}

func (p *ProviderImpl) GetName() string {
	return p.Name
}

func (p *ProviderImpl) GetURL() string {
	return p.URL
}

func (p *ProviderImpl) GetToken() string {
	return p.Token
}

func (p *ProviderImpl) GetAuthType() string {
	return p.AuthType
}

// GetAuthHeader returns the header name that carries the provider's API key
// for the xheader auth type. Empty means constants.DefaultAuthHeader.
func (p *ProviderImpl) GetAuthHeader() string {
	return p.AuthHeader
}

func (p *ProviderImpl) GetExtraHeaders() map[string][]string {
	return p.ExtraHeaders
}

func (p *ProviderImpl) GetEndpoints() types.Endpoints {
	return p.Endpoints
}

func (p *ProviderImpl) EndpointModels() string {
	return p.Endpoints.Models
}

func (p *ProviderImpl) EndpointChat() string {
	return p.Endpoints.Chat
}

const (
	// streamChannelBuffer is the number of SSE lines buffered before the reader blocks
	streamChannelBuffer = 100
	// streamReaderBufferSize is the read buffer size for the upstream SSE body
	streamReaderBufferSize = 4096
)

// Helper functions for common operations
func (p *ProviderImpl) buildProviderURL(endpoint string) string {
	return "/proxy/" + string(*p.GetID()) + endpoint
}

// prepareStreamingRequest forces include_usage so streamed completions always report token usage.
func (p *ProviderImpl) prepareStreamingRequest(clientReq types.CreateChatCompletionRequest) types.CreateChatCompletionRequest {
	clientReq.StreamOptions = &types.ChatCompletionStreamOptions{
		IncludeUsage: true,
	}

	if *p.GetID() == constants.CohereID || *p.GetID() == constants.MistralID {
		clientReq.StreamOptions = nil
	}

	return clientReq
}

// newProviderRequest targets the gateway's own /proxy/<provider> route, forwards the
// caller's gateway token and injects the trace context. Content headers are the caller's job.
func (p *ProviderImpl) newProviderRequest(ctx context.Context, method string, endpoint string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, p.buildProviderURL(endpoint), body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if authToken, ok := ctx.Value(types.AuthTokenContextKey).(string); ok && authToken != "" {
		req.Header.Set("Authorization", "Bearer "+authToken)
	}

	if digest, ok := ctx.Value(types.GuardrailsCheckedContextKey).(string); ok && digest != "" {
		req.Header.Set(types.GuardrailsCheckedHeader, digest)
	}

	otelapi.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req.Header))

	return req, nil
}

func (p *ProviderImpl) createHTTPRequest(ctx context.Context, body []byte) (*http.Request, error) {
	req, err := p.newProviderRequest(ctx, http.MethodPost, p.EndpointChat(), bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream, application/json")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Connection", "keep-alive")

	return req, nil
}

func (p *ProviderImpl) handleHTTPError(response *http.Response, operation string) error {
	if response.StatusCode == http.StatusOK {
		return nil
	}

	bodyBytes, readErr := io.ReadAll(response.Body)
	if readErr != nil {
		p.Logger.Error("Failed to read error response body", readErr, "provider", p.GetName())
		return &HTTPError{
			StatusCode: response.StatusCode,
			Message:    fmt.Sprintf("failed to read response body (status %d)", response.StatusCode),
		}
	}

	errorMsg := string(bodyBytes)
	err := &HTTPError{
		StatusCode: response.StatusCode,
		Message:    errorMsg,
		RetryAfter: response.Header.Get("Retry-After"),
	}
	p.Logger.Error("non-200 status code", err, "provider", p.GetName(), "statusCode", response.StatusCode, "operation", operation)
	return err
}

// ListModels fetches the list of models available from the provider and returns them in OpenAI compatible format
func (p *ProviderImpl) ListModels(ctx context.Context) (types.ListModelsResponse, error) {
	url := p.buildProviderURL(p.EndpointModels())

	req, err := p.newProviderRequest(ctx, http.MethodGet, p.EndpointModels(), nil)
	if err != nil {
		p.Logger.Error("Failed to create request", err, "provider", p.GetName(), "url", url)
		return types.ListModelsResponse{}, err
	}

	response, err := p.Client.Do(req)
	if err != nil {
		p.Logger.Error("Failed to list models", err, "provider", p.GetName(), "url", url)
		return types.ListModelsResponse{}, err
	}
	defer response.Body.Close()

	if err := p.handleHTTPError(response, "Error fetching models"); err != nil {
		return types.ListModelsResponse{}, err
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		p.Logger.Error("Failed to read response body", err, "provider", p.GetName(), "url", url)
		return types.ListModelsResponse{}, err
	}

	transformer := transformers.NewListModelsTransformer(*p.GetID())
	if err := json.Unmarshal(body, transformer); err != nil {
		var typeErr *json.UnmarshalTypeError
		if !errors.As(err, &typeErr) {
			p.Logger.Error("Failed to unmarshal response", err, "provider", p.GetName(), "url", url)
			return types.ListModelsResponse{}, err
		}
	}

	resp := transformer.Transform()
	resp.Object = cmp.Or(resp.Object, "list")
	return resp, nil
}

// ChatCompletions generates chat completions from the provider
func (p *ProviderImpl) ChatCompletions(ctx context.Context, clientReq types.CreateChatCompletionRequest) (types.CreateChatCompletionResponse, error) {
	url := p.buildProviderURL(p.EndpointChat())

	reqBody, err := json.Marshal(p.inProviderDialect(clientReq))
	if err != nil {
		p.Logger.Error("Failed to marshal request", err, "provider", p.GetName())
		return types.CreateChatCompletionResponse{}, err
	}

	req, err := p.createHTTPRequest(ctx, reqBody)
	if err != nil {
		p.Logger.Error("Failed to create request", err, "provider", p.GetName(), "url", url)
		return types.CreateChatCompletionResponse{}, err
	}

	response, err := p.Client.Do(req)
	if err != nil {
		p.Logger.Error("Failed to send request", err, "provider", p.GetName(), "url", url)
		return types.CreateChatCompletionResponse{}, err
	}
	defer response.Body.Close()

	if err := p.handleHTTPError(response, "Error generating chat completion"); err != nil {
		return types.CreateChatCompletionResponse{}, err
	}

	var resp types.CreateChatCompletionResponse
	if err := json.NewDecoder(response.Body).Decode(&resp); err != nil {
		p.Logger.Error("Failed to unmarshal response", err, "provider", p.GetName())
		return types.CreateChatCompletionResponse{}, err
	}

	return resp, nil
}

// StreamChatCompletions generates chat completions from the provider using streaming
func (p *ProviderImpl) StreamChatCompletions(ctx context.Context, clientReq types.CreateChatCompletionRequest) (<-chan []byte, error) {
	url := p.buildProviderURL(p.EndpointChat())

	streamReq := p.prepareStreamingRequest(clientReq)

	p.Logger.Debug("streaming chat completions", "provider", p.GetName(), "url", url, "request", streamReq)

	reqBody, err := json.Marshal(p.inProviderDialect(streamReq))
	if err != nil {
		p.Logger.Error("failed to marshal request", err, "provider", p.GetName())
		return nil, err
	}

	req, err := p.createHTTPRequest(ctx, reqBody)
	if err != nil {
		p.Logger.Error("failed to create request", err, "provider", p.GetName(), "url", url)
		return nil, err
	}

	response, err := p.Client.Do(req)
	if err != nil {
		p.Logger.Error("failed to send request", err, "provider", p.GetName(), "url", url)
		return nil, err
	}

	if err := p.handleHTTPError(response, "Error generating streaming chat completion"); err != nil {
		response.Body.Close()
		return nil, err
	}

	stream := make(chan []byte, streamChannelBuffer)
	go func() {
		defer response.Body.Close()
		defer close(stream)

		reader := bufio.NewReaderSize(response.Body, streamReaderBufferSize)

		for {
			select {
			case <-ctx.Done():
				p.Logger.Debug("stream cancelled due to context", "provider", p.GetName())
				return
			default:
			}

			line, err := reader.ReadBytes('\n')
			if err != nil {
				if err != io.EOF {
					p.Logger.Error("error reading stream", err, "provider", p.GetName())
				} else {
					p.Logger.Debug("stream ended gracefully", "provider", p.GetName())
				}
				return
			}

			if len(line) > 0 {
				select {
				case stream <- line:
				case <-ctx.Done():
					p.Logger.Debug("stream cancelled while sending data", "provider", p.GetName())
					return
				}
			}
		}
	}()

	return stream, nil
}
