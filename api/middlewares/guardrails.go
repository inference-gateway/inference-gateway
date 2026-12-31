package middlewares

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"

	config "github.com/inference-gateway/inference-gateway/config"
	a2a "github.com/inference-gateway/inference-gateway/internal/a2a"
	guardrails "github.com/inference-gateway/inference-gateway/internal/guardrails"
	inprocess "github.com/inference-gateway/inference-gateway/internal/platform/inprocess"
	logger "github.com/inference-gateway/inference-gateway/internal/platform/logger"
	otel "github.com/inference-gateway/inference-gateway/internal/platform/otel"
	types "github.com/inference-gateway/inference-gateway/providers/types"
)

// GuardrailsMiddleware defines the interface for guardrails middleware.
type GuardrailsMiddleware interface {
	Middleware() func(http.Handler) http.Handler
}

// GuardrailsMiddlewareImpl implements the guardrails middleware.
type GuardrailsMiddlewareImpl struct {
	evaluator      *guardrails.Evaluator
	externalClient *guardrails.ExternalClient
	detectors      []guardrails.Detector
	logger         logger.Logger
	telemetry      otel.OpenTelemetry
	cfg            config.Config
}

// NoopGuardrailsMiddlewareImpl is a no-op implementation of GuardrailsMiddleware.
type NoopGuardrailsMiddlewareImpl struct{}

// NewGuardrailsMiddleware creates a new guardrails middleware instance.
// Returns a Noop implementation when guardrails are disabled.
func NewGuardrailsMiddleware(
	evaluator *guardrails.Evaluator,
	externalClient *guardrails.ExternalClient,
	detectors []guardrails.Detector,
	log logger.Logger,
	telemetry otel.OpenTelemetry,
	cfg config.Config,
) GuardrailsMiddleware {
	if !cfg.Guardrails.Enabled {
		log.Info("guardrails disabled, using no-op middleware")
		return &NoopGuardrailsMiddlewareImpl{}
	}

	return &GuardrailsMiddlewareImpl{
		evaluator:      evaluator,
		externalClient: externalClient,
		detectors:      detectors,
		logger:         log,
		telemetry:      telemetry,
		cfg:            cfg,
	}
}

// Middleware returns the no-op middleware handler.
func (n *NoopGuardrailsMiddlewareImpl) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler { return next }
}

// Middleware returns the guardrails middleware handler.
func (m *GuardrailsMiddlewareImpl) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			path := r.URL.Path

			maxBodySize := int64(m.cfg.Server.ResolveMaxRequestBodySize())
			r.Body = http.MaxBytesReader(w, r.Body, maxBodySize)
			bodyBytes, err := io.ReadAll(r.Body)
			if err != nil {
				m.logger.Error("guardrails: failed to read request body", err)
				WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "failed to read request body"})
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(bodyBytes))

			if alreadyChecked(r, bodyBytes) {
				next.ServeHTTP(w, r)
				return
			}

			model := extractModel(bodyBytes, path)
			claims, _ := r.Context().Value(types.ClaimsContextKey).(map[string]any)
			input := &guardrails.Input{
				Method: r.Method,
				Path:   path,
				Phase:  guardrails.PhasePreCall,
				Request: &guardrails.Req{
					Body:  string(bodyBytes),
					Model: model,
				},
				Identity: claims,
			}

			dec, err := m.evaluate(r.Context(), input)
			if err != nil {
				m.logger.Error("guardrails: pre_call evaluation error", err)
				if m.cfg.Guardrails.FailMode == guardrails.FailModeClosed {
					m.block(w, path, bodyBytes, guardrails.MsgEvaluationFailed, guardrails.MsgBlocked)
					return
				}
				m.logger.Warn("guardrails: pre_call evaluation error, allowing in open mode", "error", err.Error())
				next.ServeHTTP(w, r)
				return
			}

			if dec.Action == guardrails.ActionBlock {
				m.logger.Info("guardrails: request blocked", "path", path, "message", dec.Message)
				if m.telemetry != nil {
					m.telemetry.RecordGuardrail(r.Context(), otel.SourceGateway, string(guardrails.PhasePreCall), guardrails.ActionBlock, path, model)
				}
				m.block(w, path, bodyBytes, guardrails.MsgBlocked, cmp.Or(dec.Message, guardrails.MsgBlocked))
				return
			}

			forwarded := bodyBytes
			if dec.Action == guardrails.ActionRedact {
				forwarded = []byte(guardrails.RedactSensitive(string(bodyBytes), m.detectors))
				r.Body = http.MaxBytesReader(w, io.NopCloser(bytes.NewReader(forwarded)), maxBodySize)
				m.logger.Debug("guardrails: request body redacted", "path", path)
			}
			r = r.WithContext(context.WithValue(r.Context(), types.GuardrailsCheckedContextKey, messagesDigest(forwarded)))

			if m.telemetry != nil {
				m.telemetry.RecordGuardrail(r.Context(), otel.SourceGateway, string(guardrails.PhasePreCall), dec.Action, path, model)
			}

			if !capturesResponse(path, bodyBytes) {
				next.ServeHTTP(w, r)
				return
			}

			customWriter := capture(w)
			next.ServeHTTP(customWriter, r)
			if customWriter.statusCode >= http.StatusBadRequest {
				customWriter.replayTo(w)
				return
			}
			m.evaluateResponse(w, r, customWriter, path, model, claims, bodyBytes)
		})
	}
}

// alreadyChecked reports whether r is the gateway's own in-process call
// carrying exactly the messages an outer request already passed pre_call
// with. It always drops the marker header so it never reaches a provider.
func alreadyChecked(r *http.Request, body []byte) bool {
	checked := r.Header.Get(types.GuardrailsCheckedHeader)
	r.Header.Del(types.GuardrailsCheckedHeader)
	return checked != "" && inprocess.FromContext(r.Context()) && checked == messagesDigest(body)
}

// messagesDigest hashes the canonical JSON of the body's messages, so the
// client's request and the gateway's re-encoded provider call compare equal.
// It returns "" when the body has no messages.
func messagesDigest(body []byte) string {
	var req struct {
		Messages any `json:"messages"`
	}
	if json.Unmarshal(body, &req) != nil || req.Messages == nil {
		return ""
	}
	canonical, err := json.Marshal(req.Messages)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:])
}

// capture swaps a buffering writer in for next so the captured response can be
// inspected before anything reaches the client.
func capture(w http.ResponseWriter) *customResponseWriter {
	return &customResponseWriter{
		ResponseWriter: w,
		body:           &bytes.Buffer{},
		statusCode:     http.StatusOK,
	}
}

// evaluateResponse runs post_call over the captured response and replays,
// redacts or blocks it.
func (m *GuardrailsMiddlewareImpl) evaluateResponse(w http.ResponseWriter, r *http.Request, customWriter *customResponseWriter, path, model string, claims map[string]any, requestBody []byte) {
	respInput := &guardrails.Input{
		Method: r.Method,
		Path:   path,
		Phase:  guardrails.PhasePostCall,
		Request: &guardrails.Req{
			Body:  customWriter.body.String(),
			Model: model,
		},
		Identity: claims,
	}

	respDec, respErr := m.evaluate(r.Context(), respInput)
	if respErr != nil {
		m.logger.Error("guardrails: post_call evaluation error", respErr)
		if m.cfg.Guardrails.FailMode == guardrails.FailModeClosed {
			m.block(w, path, requestBody, msgResponseEvaluationFailed, msgResponseBlocked)
			return
		}
		m.logger.Warn("guardrails: post_call evaluation error, allowing in open mode", "error", respErr.Error())
	}

	if respDec.Action == guardrails.ActionBlock {
		m.logger.Info("guardrails: response blocked", "path", path, "message", respDec.Message)
		if m.telemetry != nil {
			m.telemetry.RecordGuardrail(r.Context(), otel.SourceGateway, string(guardrails.PhasePostCall), guardrails.ActionBlock, path, model)
		}
		m.block(w, path, requestBody, msgResponseBlocked, cmp.Or(respDec.Message, msgResponseBlocked))
		return
	}

	if respDec.Action == guardrails.ActionRedact {
		redactedBody := guardrails.RedactSensitive(customWriter.body.String(), m.detectors)
		w.WriteHeader(customWriter.statusCode)
		_, _ = w.Write([]byte(redactedBody))
		if m.telemetry != nil {
			m.telemetry.RecordGuardrail(r.Context(), otel.SourceGateway, string(guardrails.PhasePostCall), guardrails.ActionRedact, path, model)
		}
		return
	}

	if m.telemetry != nil {
		m.telemetry.RecordGuardrail(r.Context(), otel.SourceGateway, string(guardrails.PhasePostCall), respDec.Action, path, model)
	}

	customWriter.replayTo(w)
}

const (
	msgResponseEvaluationFailed = "guardrail evaluation failed"
	msgResponseBlocked          = "response blocked by guardrails"
)

// block writes the 403 for a guardrails refusal: a JSON-RPC error envelope on
// the /mcp and /a2a server endpoints, a plain error object everywhere else.
// The envelope carries the policy message when there is one and the cause
// (evaluation failure or generic block) otherwise.
func (m *GuardrailsMiddlewareImpl) block(w http.ResponseWriter, path string, requestBody []byte, errorMsg, message string) {
	if isJSONRPCPath(path) {
		rpcMessage := message
		if message == guardrails.MsgBlocked || message == msgResponseBlocked {
			rpcMessage = errorMsg
		}
		writeJSONRPCBlocked(w, requestBody, rpcMessage)
		return
	}
	WriteJSON(w, http.StatusForbidden, map[string]string{
		"error":   errorMsg,
		"message": message,
	})
}

// isJSONRPCPath reports whether path is one of the gateway's JSON-RPC server
// endpoints, whose clients expect refusals in the JSON-RPC error envelope.
func isJSONRPCPath(path string) bool {
	return path == MCPPath || path == A2APath
}

// capturesResponse reports whether post_call runs on path: non-streaming chat
// completions and non-streaming A2A methods, whose whole response is one body.
func capturesResponse(path string, body []byte) bool {
	switch path {
	case ChatCompletionsPath:
		return !isStreamingRequest(body)
	case A2APath:
		return !a2a.IsStreamingMethod(jsonRPCMethod(body))
	}
	return false
}

// writeJSONRPCBlocked refuses a /mcp or /a2a request with a JSON-RPC error
// envelope echoing the request id, so the client can parse the refusal instead
// of getting a plain error object it does not understand.
func writeJSONRPCBlocked(w http.ResponseWriter, body []byte, message string) {
	var req struct {
		ID json.RawMessage `json:"id"`
	}
	_ = json.Unmarshal(body, &req)

	var id types.MCPJSONRPCResponse_ID
	if len(req.ID) > 0 {
		_ = id.UnmarshalJSON(req.ID)
	}

	WriteJSON(w, http.StatusForbidden, types.MCPJSONRPCResponse{
		Jsonrpc: types.MCPJSONRPCResponseJsonrpcN20,
		ID:      id,
		Error:   &types.MCPJSONRPCError{Code: JSONRPCGuardrailBlocked, Message: message},
	})
}

func jsonRPCMethod(body []byte) string {
	var req struct {
		Method string `json:"method"`
	}
	_ = json.Unmarshal(body, &req)
	return req.Method
}

// evaluate runs the policy evaluator and external guardrail check.
func (m *GuardrailsMiddlewareImpl) evaluate(ctx context.Context, input *guardrails.Input) (guardrails.Decision, error) {
	dec, err := m.evaluator.Eval(ctx, input)
	if err != nil {
		return guardrails.Decision{}, err
	}

	if m.externalClient != nil {
		extDec, extErr := m.externalClient.Check(ctx, input)
		if extErr != nil {
			return guardrails.Decision{}, extErr
		}
		if extDec.Action == guardrails.ActionBlock {
			return *extDec, nil
		}
	}

	return dec, nil
}

// extractModel attempts to extract the model name from the request body or path.
func extractModel(body []byte, path string) string {
	if path == ChatCompletionsPath || path == ResponsesPath {
		var req struct {
			Model string `json:"model"`
		}
		if err := json.Unmarshal(body, &req); err == nil && req.Model != "" {
			return req.Model
		}
	}
	return ""
}

// isStreamingRequest checks if the request has stream=true.
func isStreamingRequest(body []byte) bool {
	var req struct {
		Stream *bool `json:"stream"`
	}
	if err := json.Unmarshal(body, &req); err == nil && req.Stream != nil && *req.Stream {
		return true
	}
	return false
}
