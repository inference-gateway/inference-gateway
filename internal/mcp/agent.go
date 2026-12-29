package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	otelapi "go.opentelemetry.io/otel"
	attribute "go.opentelemetry.io/otel/attribute"
	codes "go.opentelemetry.io/otel/codes"
	semconv "go.opentelemetry.io/otel/semconv/v1.41.0"
	trace "go.opentelemetry.io/otel/trace"

	guardrails "github.com/inference-gateway/inference-gateway/internal/guardrails"
	logger "github.com/inference-gateway/inference-gateway/internal/platform/logger"
	otel "github.com/inference-gateway/inference-gateway/internal/platform/otel"
	core "github.com/inference-gateway/inference-gateway/providers/core"
	types "github.com/inference-gateway/inference-gateway/providers/types"
)

// MaxAgentIterations limits the number of agent loop iterations
const MaxAgentIterations = 10

// Agent runs the MCP tool-call loop against a provider, dispatching tool
// calls through the MCP client and feeding results back to the model.
type Agent struct {
	logger              logger.Logger
	mcpClient           MCPClientInterface
	guardrailsEvaluator *guardrails.Evaluator
	guardrailsFailMode  string
	telemetry           otel.OpenTelemetry
}

// NewAgent creates a new Agent instance
func NewAgent(logger logger.Logger, mcpClient MCPClientInterface) *Agent {
	return &Agent{
		mcpClient: mcpClient,
		logger:    logger,
	}
}

// SetTelemetry sets where tool-call and tool-guardrail metrics go. A nil
// telemetry records nothing.
func (a *Agent) SetTelemetry(telemetry otel.OpenTelemetry) {
	a.telemetry = telemetry
}

// SetGuardrails configures the guardrails evaluator for tool call evaluation.
func (a *Agent) SetGuardrails(evaluator *guardrails.Evaluator, failMode string) {
	a.guardrailsEvaluator = evaluator
	a.guardrailsFailMode = failMode
	if evaluator != nil {
		a.logger.Debug("guardrails set for agent", "fail_mode", failMode)
	}
}

func (a *Agent) Run(ctx context.Context, provider core.IProvider, model string, request *types.CreateChatCompletionRequest, response *types.CreateChatCompletionResponse) error {
	currentRequest := *request
	currentResponse := *response
	iteration := 0

	for iteration < MaxAgentIterations {
		if len(currentResponse.Choices) == 0 || currentResponse.Choices[0].Message.ToolCalls == nil || len(*currentResponse.Choices[0].Message.ToolCalls) == 0 {
			break
		}

		if clientCalls := a.clientToolCalls(request.Tools, *currentResponse.Choices[0].Message.ToolCalls); len(clientCalls) > 0 {
			a.logger.Debug("returning client tool calls to the client", "count", len(clientCalls), "iteration", iteration+1)
			currentResponse.Choices[0].Message.ToolCalls = &clientCalls
			break
		}

		a.logger.Debug("agent loop iteration", "iteration", iteration+1, "tool_calls", len(*currentResponse.Choices[0].Message.ToolCalls))

		a.logger.Debug("executing tool calls", "count", len(*currentResponse.Choices[0].Message.ToolCalls))
		toolResults, err := a.ExecuteTools(ctx, *currentResponse.Choices[0].Message.ToolCalls)
		if err != nil {
			a.logger.Error("failed to execute tool calls", err, "iteration", iteration+1)
			return err
		}

		currentRequest.Messages = append(currentRequest.Messages, currentResponse.Choices[0].Message)
		currentRequest.Messages = append(currentRequest.Messages, toolResults...)

		currentRequest.Model = model
		nextResponse, err := provider.ChatCompletions(ctx, currentRequest)
		if err != nil {
			a.logger.Error("failed to get response in agent loop", err, "iteration", iteration+1, "model", model)
			return err
		}

		currentResponse = nextResponse
		iteration++
	}

	if iteration >= MaxAgentIterations {
		a.logger.Warn("agent loop reached maximum iterations", "max_iterations", MaxAgentIterations, "iterations_completed", iteration)
	}

	a.logger.Debug("agent loop completed", "iterations", iteration, "final_choices", len(currentResponse.Choices))

	*response = currentResponse

	return nil
}

func send(ctx context.Context, ch chan<- []byte, b []byte) bool {
	select {
	case ch <- b:
		return true
	case <-ctx.Done():
		return false
	}
}

// isAgentChunk reports whether a streamed chunk belongs to the agent loop rather than
// the client: a tool-call delta, or the finish or usage chunk of an iteration that called tools.
func isAgentChunk(resp types.CreateChatCompletionStreamResponse, hasToolCalls bool) bool {
	if len(resp.Choices) == 0 {
		return hasToolCalls
	}
	choice := resp.Choices[0]
	return (choice.Delta.ToolCalls != nil && len(*choice.Delta.ToolCalls) > 0) || (hasToolCalls && choice.FinishReason != nil)
}

// RunWithStream executes the agent with the provided streaming response channel
func (a *Agent) RunWithStream(ctx context.Context, provider core.IProvider, model string, middlewareStreamCh chan []byte, body *types.CreateChatCompletionRequest) error {
	currentRequest := *body

	currentRequest.Model = model
	a.logger.Debug("starting agent streaming", "model", currentRequest.Model, "max_iterations", MaxAgentIterations)

	defer func() {
		a.logger.Debug("sending agent completion signal")
		send(ctx, middlewareStreamCh, []byte(types.SSEDoneEvent))
	}()

	for iteration := range MaxAgentIterations {
		a.logger.Debug("streaming iteration", "iteration", iteration+1, "max_iterations", MaxAgentIterations)

		streamCh, err := provider.StreamChatCompletions(ctx, currentRequest)
		if err != nil {
			a.logger.Error("failed to start streaming", err, "iteration", iteration+1, "model", model)
			errorData := types.SSEErrorEvent("Failed to start streaming: " + err.Error())
			send(ctx, middlewareStreamCh, errorData)
			return err
		}

		var responseBodyBuilder strings.Builder
		assistantMessage := types.Message{
			Role:      types.Assistant,
			ToolCalls: nil,
		}
		if err := assistantMessage.Content.FromMessageContent0(""); err != nil {
			a.logger.Error("failed to initialize assistant message content", err)
			return err
		}

		streamComplete := false
		hasToolCalls := false
		var lastChunk types.CreateChatCompletionStreamResponse
		var usageChunk []byte

		for !streamComplete {
			select {
			case line, ok := <-streamCh:
				if !ok {
					a.logger.Debug("stream channel closed", "iteration", iteration+1)
					streamComplete = true
					break
				}

				chunkData, found := strings.CutPrefix(strings.TrimSpace(string(line)), types.SSEDataFieldPrefix)
				if !found {
					continue
				}
				chunkData = strings.TrimSpace(chunkData)
				if chunkData == types.SSEDoneData {
					streamComplete = true
					continue
				}
				if chunkData == "" {
					continue
				}

				formattedData := []byte(types.SSEDataPrefix + chunkData + "\n\n")
				responseBodyBuilder.Write(formattedData)

				var resp types.CreateChatCompletionStreamResponse
				parseErr := json.Unmarshal([]byte(chunkData), &resp)
				if parseErr != nil || !isAgentChunk(resp, hasToolCalls) {
					if !send(ctx, middlewareStreamCh, formattedData) {
						a.logger.Debug("context cancelled while sending stream chunk", "iteration", iteration+1)
						return ctx.Err()
					}
				}
				if parseErr != nil {
					a.logger.Debug("failed to unmarshal streaming chunk", parseErr, "chunk_data", chunkData, "iteration", iteration+1)
					continue
				}

				if len(resp.Choices) == 0 {
					if hasToolCalls {
						usageChunk = formattedData
					}
					continue
				}
				lastChunk = resp

				choice := resp.Choices[0]

				if choice.Delta.Content != nil && *choice.Delta.Content != "" {
					if currentContent, err := assistantMessage.Content.AsMessageContent0(); err == nil {
						newContent := currentContent + *choice.Delta.Content
						if err := assistantMessage.Content.FromMessageContent0(newContent); err != nil {
							a.logger.Debug("failed to update message content", err)
						}
					} else {
						if err := assistantMessage.Content.FromMessageContent0(*choice.Delta.Content); err != nil {
							a.logger.Debug("failed to set message content", err)
						}
					}
				}

				if choice.Delta.ToolCalls != nil && len(*choice.Delta.ToolCalls) > 0 {
					a.logger.Debug("found tool calls in delta", "count", len(*choice.Delta.ToolCalls), "iteration", iteration+1)
					for _, toolCall := range *choice.Delta.ToolCalls {
						if toolCall.ID != nil || (toolCall.Function != nil && (toolCall.Function.Name != "" || toolCall.Function.Arguments != "")) {
							a.logger.Debug("valid tool call detected", "id", toolCall.ID, "function_name", toolCall.Function)
							hasToolCalls = true
							break
						}
					}
				}

				if choice.FinishReason == nil {
					continue
				}
				switch *choice.FinishReason {
				case types.ToolCalls:
					a.logger.Debug("stream completing due to tool calls finish reason", "finish_reason", string(*choice.FinishReason), "iteration", iteration+1)
				case types.Stop:
					a.logger.Debug("stream completing due to stop finish reason", "finish_reason", string(*choice.FinishReason), "iteration", iteration+1)
				}

			case <-ctx.Done():
				a.logger.Debug("context cancelled during streaming", "iteration", iteration+1)
				return ctx.Err()
			}
		}

		a.logger.Debug("stream completed for iteration", "iteration", iteration+1, "has_tool_calls", hasToolCalls)

		var toolCalls []types.ChatCompletionMessageToolCall
		if hasToolCalls {
			toolCalls = types.AccumulateStreamingToolCalls(responseBodyBuilder.String())
			a.logger.Debug("parsed tool calls from stream", "count", len(toolCalls), "iteration", iteration+1)
		}

		if len(toolCalls) > 0 {
			assistantMessage.ToolCalls = &toolCalls
		}

		if len(toolCalls) == 0 {
			a.logger.Debug("no tool calls found, ending agent loop", "iteration", iteration+1)
			return nil
		}

		if clientCalls := a.clientToolCalls(body.Tools, toolCalls); len(clientCalls) > 0 {
			a.logger.Debug("returning client tool calls to the client", "count", len(clientCalls), "iteration", iteration+1)
			chunks := toolCallChunks(lastChunk, clientCalls)
			if usageChunk != nil {
				chunks = append(chunks, usageChunk)
			}
			for _, chunk := range chunks {
				if !send(ctx, middlewareStreamCh, chunk) {
					return ctx.Err()
				}
			}
			return nil
		}

		a.logger.Debug("executing tool calls", "count", len(toolCalls), "iteration", iteration+1)
		toolResults, err := a.ExecuteTools(ctx, toolCalls)
		if err != nil {
			a.logger.Error("failed to execute tool calls", err, "iteration", iteration+1, "tool_count", len(toolCalls))
			errorData := types.SSEErrorEvent("Failed to execute tools: " + err.Error())
			send(ctx, middlewareStreamCh, errorData)
			return err
		}

		currentRequest.Messages = append(currentRequest.Messages, assistantMessage)
		currentRequest.Messages = append(currentRequest.Messages, toolResults...)
		currentRequest.Model = model

		a.logger.Debug("tool execution complete, continuing to next iteration",
			"tool_results", len(toolResults), "total_messages", len(currentRequest.Messages), "iteration", iteration+1)
	}

	a.logger.Warn("agent streaming reached maximum iterations", "max_iterations", MaxAgentIterations, "iterations_completed", MaxAgentIterations)
	return nil
}

// clientToolCalls returns the calls to tools the client declared itself. The
// client executes those, so the loop hands them back instead of running them.
// ponytail: in a turn that mixes client and MCP calls the MCP calls are dropped
// unexecuted, since the client could not answer them - the model asks again.
func (a *Agent) clientToolCalls(declared *[]types.ChatCompletionTool, toolCalls []types.ChatCompletionMessageToolCall) []types.ChatCompletionMessageToolCall {
	if declared == nil {
		return nil
	}

	mcpTools := map[string]struct{}{SelectorToolGet: {}, SelectorToolExecute: {}}
	for _, tool := range a.mcpClient.GetAllChatCompletionTools() {
		mcpTools[tool.Function.Name] = struct{}{}
	}
	clientTools := make(map[string]struct{})
	for _, tool := range *declared {
		if _, isMCP := mcpTools[tool.Function.Name]; !isMCP {
			clientTools[tool.Function.Name] = struct{}{}
		}
	}

	var clientCalls []types.ChatCompletionMessageToolCall
	for _, toolCall := range toolCalls {
		if _, ok := clientTools[toolCall.Function.Name]; ok {
			clientCalls = append(clientCalls, toolCall)
		}
	}
	return clientCalls
}

// toolCallChunks renders tool calls as the SSE frames a streaming client
// expects: one delta carrying every call, then the tool_calls finish chunk.
// The loop holds the provider's own deltas back until it knows whether the
// calls belong to MCP or to the client, so they are rebuilt here.
func toolCallChunks(template types.CreateChatCompletionStreamResponse, toolCalls []types.ChatCompletionMessageToolCall) [][]byte {
	deltas := make([]types.ChatCompletionMessageToolCallChunk, len(toolCalls))
	for i, toolCall := range toolCalls {
		id, toolType, function := toolCall.ID, string(toolCall.Type), toolCall.Function
		deltas[i] = types.ChatCompletionMessageToolCallChunk{
			Index:        i,
			ID:           &id,
			Type:         &toolType,
			Function:     &function,
			ExtraContent: toolCall.ExtraContent,
		}
	}

	role, finish := types.Assistant, types.ToolCalls
	choices := []types.ChatCompletionStreamChoice{
		{Delta: types.ChatCompletionStreamResponseDelta{Role: &role, ToolCalls: &deltas}},
		{Delta: types.ChatCompletionStreamResponseDelta{Role: &role}, FinishReason: &finish},
	}
	chunks := make([][]byte, 0, len(choices))
	for _, choice := range choices {
		template.Choices = []types.ChatCompletionStreamChoice{choice}
		payload, _ := json.Marshal(template)
		chunks = append(chunks, []byte(types.SSEDataPrefix+string(payload)+"\n\n"))
	}
	return chunks
}

// ExecuteTools executes tools with the provided context, tool name, and arguments.
// The two selector meta-tools are handled gateway-side: mcp_tools_get is answered
// locally from the tool catalog, and mcp_tools_execute is unwrapped so guardrails
// and dispatch run against the underlying tool. All other calls dispatch directly.
func (a *Agent) ExecuteTools(ctx context.Context, toolCalls []types.ChatCompletionMessageToolCall) ([]types.Message, error) {
	var results []types.Message

	for _, toolCall := range toolCalls {
		switch toolCall.Function.Name {
		case SelectorToolGet:
			results = append(results, a.handleToolsGet(toolCall))
		case SelectorToolExecute:
			results = append(results, a.handleToolsExecute(ctx, toolCall))
		default:
			args, err := parseToolArgs(toolCall.Function.Arguments)
			if err != nil {
				a.logger.Error("failed to parse tool arguments", err, "args", toolCall.Function.Arguments, "tool_name", toolCall.Function.Name)
				results = append(results, a.toolMessage(toolCall.ID, fmt.Sprintf("Error: Failed to parse arguments: %v", err)))
				continue
			}
			results = append(results, a.dispatchTool(ctx, toolCall.ID, toolCall.Function.Name, toolCall.Function.Arguments, args))
		}
	}

	return results, nil
}

// handleToolsGet answers an mcp_tools_get call locally from the tool catalog.
func (a *Agent) handleToolsGet(toolCall types.ChatCompletionMessageToolCall) types.Message {
	var params struct {
		Query string   `json:"query"`
		Names []string `json:"names"`
	}
	if toolCall.Function.Arguments != "" {
		if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &params); err != nil {
			a.logger.Error("failed to parse mcp_tools_get arguments", err, "args", toolCall.Function.Arguments)
			return a.toolMessage(toolCall.ID, fmt.Sprintf("Error: Failed to parse arguments: %v", err))
		}
	}

	catalog := a.mcpClient.GetToolsCatalog(params.Query, params.Names)
	catalogBytes, err := json.Marshal(catalog)
	if err != nil {
		a.logger.Error("failed to marshal tool catalog", err)
		return a.toolMessage(toolCall.ID, fmt.Sprintf("Error: %v", err))
	}
	a.logger.Debug(SelectorToolGet+" answered", "query", params.Query, "names", params.Names, "result_count", len(catalog))
	return a.toolMessage(toolCall.ID, string(catalogBytes))
}

// handleToolsExecute unwraps an mcp_tools_execute call and dispatches the
// underlying tool so guardrails see the real tool name and arguments.
func (a *Agent) handleToolsExecute(ctx context.Context, toolCall types.ChatCompletionMessageToolCall) types.Message {
	var params struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	}
	if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &params); err != nil {
		a.logger.Error("failed to parse mcp_tools_execute arguments", err, "args", toolCall.Function.Arguments)
		return a.toolMessage(toolCall.ID, fmt.Sprintf("Error: Failed to parse arguments: %v", err))
	}
	if params.Name == "" {
		return a.toolMessage(toolCall.ID, "Error: "+SelectorToolExecute+" requires a 'name'")
	}

	if params.Arguments == nil {
		params.Arguments = map[string]any{}
	}
	argsJSON, err := json.Marshal(params.Arguments)
	if err != nil {
		a.logger.Error("failed to marshal unwrapped tool arguments", err, "tool", params.Name)
		return a.toolMessage(toolCall.ID, fmt.Sprintf("Error: %v", err))
	}

	return a.dispatchTool(ctx, toolCall.ID, params.Name, string(argsJSON), params.Arguments)
}

// dispatchTool executes a tool call and renders the result as a tool message.
func (a *Agent) dispatchTool(ctx context.Context, toolCallID, name, argsJSON string, args map[string]any) types.Message {
	result, err := a.ExecuteToolCall(ctx, name, argsJSON, args)
	if err != nil {
		return a.toolMessage(toolCallID, fmt.Sprintf("Error: %v", err))
	}
	return a.toolMessage(toolCallID, toolResultJSON(withoutDuplicateContent(result)))
}

// ExecuteToolCall counts the call, then runs tool_args, the execute_tool span
// and tool_output around the MCP request. The agent loop and POST /mcp share
// it - everything but the MCP request sees the namespaced mcp_<alias>_<tool>.
func (a *Agent) ExecuteToolCall(ctx context.Context, name, argsJSON string, args map[string]any) (*CallToolResult, error) {
	if a.telemetry != nil {
		a.telemetry.RecordToolCall(ctx, otel.SourceGateway, otel.TeamUnknown, "", "", ToolTypeMCP, name)
	}

	if err := guardrails.EvaluateToolCall(ctx, a.guardrailsEvaluator, a.telemetry, a.logger, a.guardrailsFailMode, name, argsJSON, guardrails.PhaseToolArgs); err != nil {
		a.logger.Error("guardrails blocked tool call", err, "tool", name)
		return nil, err
	}

	toolCtx, span := otelapi.Tracer("github.com/inference-gateway/inference-gateway/internal/mcp").
		Start(ctx, "execute_tool "+name, trace.WithAttributes(semconv.GenAIToolName(name)))
	defer span.End()

	server, toolName, err := a.mcpClient.ResolveTool(name)
	if err != nil {
		span.SetStatus(codes.Error, err.Error())
		a.logger.Error("failed to find server for tool", err, "tool_name", name)
		return nil, err
	}
	span.SetAttributes(attribute.String("mcp.server.alias", server))

	mcpRequest := Request{
		Method: "tools/call",
		Params: map[string]any{
			"name":      toolName,
			"arguments": args,
		},
	}

	a.logger.Info("executing tool call", "tool_call", fmt.Sprintf("name=%s args=%v server=%s", toolName, args, server))
	result, err := a.mcpClient.ExecuteTool(toolCtx, mcpRequest, server)
	if err != nil {
		span.SetStatus(codes.Error, err.Error())
		a.logger.Error("failed to execute tool call", err, "tool", toolName, "server", server)
		return nil, err
	}

	if err := guardrails.EvaluateToolCall(ctx, a.guardrailsEvaluator, a.telemetry, a.logger, a.guardrailsFailMode, name, toolResultJSON(result), guardrails.PhaseToolOutput); err != nil {
		a.logger.Error("guardrails blocked tool output", err, "tool", name)
		return nil, err
	}

	return result, nil
}

// withoutDuplicateContent returns the result without structuredContent if a text
// block holds the same JSON value, as the MCP specification asks servers to send
// both. The tool_output policy and POST /mcp clients still get the full result.
func withoutDuplicateContent(result *CallToolResult) *CallToolResult {
	if result == nil || result.StructuredContent == nil {
		return result
	}
	for _, block := range result.Content {
		fields, _ := block.(map[string]any)
		text, ok := fields["text"].(string)
		if !ok {
			continue
		}
		var value any
		if json.Unmarshal([]byte(text), &value) == nil && reflect.DeepEqual(value, result.StructuredContent) {
			trimmed := *result
			trimmed.StructuredContent = nil
			return &trimmed
		}
	}
	return result
}

// toolResultJSON renders a tool result as JSON for the model and the
// tool_output policy.
func toolResultJSON(result *CallToolResult) string {
	if result == nil {
		return "null"
	}
	resultBytes, err := json.Marshal(result)
	if err != nil {
		return fmt.Sprintf("Error marshaling result: %v", err)
	}
	return string(resultBytes)
}

// parseToolArgs unmarshals tool-call arguments, tolerating an empty string.
func parseToolArgs(arguments string) (map[string]any, error) {
	args := map[string]any{}
	if strings.TrimSpace(arguments) == "" {
		return args, nil
	}
	if err := json.Unmarshal([]byte(arguments), &args); err != nil {
		return nil, err
	}
	return args, nil
}

// toolMessage builds a tool-role message with the given content for a tool call.
func (a *Agent) toolMessage(toolCallID, content string) types.Message {
	msg := types.Message{
		Role:       types.Tool,
		ToolCallID: &toolCallID,
	}
	if err := msg.Content.FromMessageContent0(content); err != nil {
		a.logger.Error("failed to set tool result content", err)
	}
	return msg
}
