package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
	gomock "go.uber.org/mock/gomock"

	mocks "github.com/inference-gateway/inference-gateway/tests/mocks"
	mcpmocks "github.com/inference-gateway/inference-gateway/tests/mocks/mcp"
	providers "github.com/inference-gateway/inference-gateway/tests/mocks/providers"

	config "github.com/inference-gateway/inference-gateway/config"
	guardrails "github.com/inference-gateway/inference-gateway/internal/guardrails"
	mcp "github.com/inference-gateway/inference-gateway/internal/mcp"
	logger "github.com/inference-gateway/inference-gateway/internal/platform/logger"
	otel "github.com/inference-gateway/inference-gateway/internal/platform/otel"
	types "github.com/inference-gateway/inference-gateway/providers/types"
	typestest "github.com/inference-gateway/inference-gateway/providers/types/typestest"
)

func TestNewAgent(t *testing.T) {
	tests := []struct {
		name        string
		model       string
		expectAgent bool
	}{
		{
			name:        "creates agent successfully",
			model:       "test-model",
			expectAgent: true,
		},
		{
			name:        "creates agent with empty model",
			model:       "",
			expectAgent: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockLogger := mocks.NewMockLogger(ctrl)
			mockMCPClient := mcpmocks.NewMockMCPClientInterface(ctrl)

			agentInstance := mcp.NewAgent(mockLogger, mockMCPClient)

			if tt.expectAgent {
				assert.NotNil(t, agentInstance)
			} else {
				assert.Nil(t, agentInstance)
			}
		})
	}
}

func TestAgent_Run(t *testing.T) {
	userHello := typestest.NewTextMessage(t, types.User, "Hello")
	assistantHello := typestest.NewTextMessage(t, types.Assistant, "Hello! How can I help you?")
	userUseTestTool := typestest.NewTextMessage(t, types.User, "Use the test tool")
	assistantToolResponse := typestest.NewAssistantMessage(t, "I'll use the tool to help you.", &[]types.ChatCompletionMessageToolCall{
		{
			ID:   "call_123",
			Type: "function",
			Function: types.ChatCompletionMessageToolCallFunction{
				Name:      "mcp_test_tool",
				Arguments: `{"param": "value"}`,
			},
		},
	})
	assistantFinalResponse := typestest.NewTextMessage(t, types.Assistant, "Based on the tool result, here's my answer.")
	assistantMoreToolCalls := typestest.NewAssistantMessage(t, "More tool calls needed", &[]types.ChatCompletionMessageToolCall{
		{
			ID:   "call_123",
			Type: "function",
			Function: types.ChatCompletionMessageToolCallFunction{
				Name:      "mcp_test_tool",
				Arguments: `{"param": "value"}`,
			},
		},
	})

	tests := []struct {
		name           string
		setupMocks     func(*mocks.MockLogger, *mcpmocks.MockMCPClientInterface, *providers.MockIProvider)
		request        *types.CreateChatCompletionRequest
		response       *types.CreateChatCompletionResponse
		expectError    bool
		expectedResult string
	}{
		{
			name: "no tool calls",
			setupMocks: func(mockLogger *mocks.MockLogger, mockMCPClient *mcpmocks.MockMCPClientInterface, mockProvider *providers.MockIProvider) {
				mockLogger.EXPECT().Debug("agent loop completed", "iterations", 0, "final_choices", 1).Times(1)
			},
			request: &types.CreateChatCompletionRequest{
				Model: "test-model",
				Messages: []types.Message{
					userHello,
				},
			},
			response: &types.CreateChatCompletionResponse{
				ID:    "test-id",
				Model: "test-model",
				Choices: []types.ChatCompletionChoice{
					{
						Message:      assistantHello,
						FinishReason: types.Stop,
					},
				},
			},
			expectError:    false,
			expectedResult: "Hello! How can I help you?",
		},
		{
			name: "with tool calls",
			setupMocks: func(mockLogger *mocks.MockLogger, mockMCPClient *mcpmocks.MockMCPClientInterface, mockProvider *providers.MockIProvider) {
				mockLogger.EXPECT().Debug("agent loop iteration", "iteration", 1, "tool_calls", 1).Times(1)
				mockLogger.EXPECT().Debug("executing tool calls", "count", 1).Times(1)
				mockLogger.EXPECT().Info("executing tool call", "tool_call", "name=test_tool args=map[param:value] server=testsrv").Times(1)
				mockLogger.EXPECT().Debug("agent loop completed", "iterations", 1, "final_choices", 1).Times(1)

				mockMCPClient.EXPECT().ResolveTool("mcp_test_tool").Return("testsrv", "test_tool", nil).Times(1)
				mockMCPClient.EXPECT().ExecuteTool(
					gomock.Any(),
					mcp.Request{
						Method: "tools/call",
						Params: map[string]any{
							"name":      "test_tool",
							"arguments": map[string]any{"param": "value"},
						},
					},
					"testsrv",
				).Return(&mcp.CallToolResult{
					Content: []mcp.ContentBlock{
						mcp.TextContent{
							Type: "text",
							Text: "Tool executed successfully",
						},
					},
				}, nil).Times(1)

				mockProvider.EXPECT().ChatCompletions(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, req types.CreateChatCompletionRequest) (types.CreateChatCompletionResponse, error) {
					return types.CreateChatCompletionResponse{
						ID:    "test-id-2",
						Model: "test-model",
						Choices: []types.ChatCompletionChoice{
							{
								Message:      assistantFinalResponse,
								FinishReason: types.Stop,
							},
						},
					}, nil
				}).Times(1)
			},
			request: &types.CreateChatCompletionRequest{
				Model: "test-model",
				Messages: []types.Message{
					typestest.NewTextMessage(t, types.User, "Use the test tool"),
				},
			},
			response: &types.CreateChatCompletionResponse{
				ID:    "test-id",
				Model: "test-model",
				Choices: []types.ChatCompletionChoice{
					{
						Message:      assistantToolResponse,
						FinishReason: types.ToolCalls,
					},
				},
			},
			expectError:    false,
			expectedResult: "Based on the tool result, here's my answer.",
		},
		{
			name: "max iterations reached",
			setupMocks: func(mockLogger *mocks.MockLogger, mockMCPClient *mcpmocks.MockMCPClientInterface, mockProvider *providers.MockIProvider) {
				mockLogger.EXPECT().Debug("agent loop iteration", "iteration", gomock.Any(), "tool_calls", 1).Times(10)
				mockLogger.EXPECT().Debug("executing tool calls", "count", 1).Times(10)
				mockLogger.EXPECT().Info("executing tool call", "tool_call", gomock.Any()).Times(10)
				mockLogger.EXPECT().Warn("agent loop reached maximum iterations", gomock.Any()).Times(1)
				mockLogger.EXPECT().Debug("agent loop completed", "iterations", 10, "final_choices", 1).Times(1)

				mockMCPClient.EXPECT().ResolveTool(gomock.Any()).Return("testsrv", "test_tool", nil).Times(10)
				mockMCPClient.EXPECT().ExecuteTool(gomock.Any(), gomock.Any(), gomock.Any()).Return(&mcp.CallToolResult{
					Content: []mcp.ContentBlock{
						mcp.TextContent{Type: "text", Text: "Tool result"},
					},
				}, nil).Times(10)

				mockProvider.EXPECT().ChatCompletions(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, req types.CreateChatCompletionRequest) (types.CreateChatCompletionResponse, error) {
					return types.CreateChatCompletionResponse{
						ID:    "test-id",
						Model: "test-model",
						Choices: []types.ChatCompletionChoice{
							{
								Message:      assistantMoreToolCalls,
								FinishReason: types.ToolCalls,
							},
						},
					}, nil
				}).Times(10)
			},
			request: &types.CreateChatCompletionRequest{
				Model: "test-model",
				Messages: []types.Message{
					userUseTestTool,
				},
			},
			response: &types.CreateChatCompletionResponse{
				ID:    "test-id",
				Model: "test-model",
				Choices: []types.ChatCompletionChoice{
					{
						Message:      assistantToolResponse,
						FinishReason: types.ToolCalls,
					},
				},
			},
			expectError:    false,
			expectedResult: "More tool calls needed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockLogger := mocks.NewMockLogger(ctrl)
			mockMCPClient := mcpmocks.NewMockMCPClientInterface(ctrl)
			mockProvider := providers.NewMockIProvider(ctrl)

			tt.setupMocks(mockLogger, mockMCPClient, mockProvider)

			agentInstance := mcp.NewAgent(mockLogger, mockMCPClient)

			err := agentInstance.Run(context.Background(), mockProvider, tt.request.Model, tt.request, tt.response)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				if tt.expectedResult != "" {
					content, _ := tt.response.Choices[0].Message.Content.AsMessageContent0()
					assert.Equal(t, tt.expectedResult, content)
				}
			}
		})
	}
}

func TestAgent_ExecuteTools(t *testing.T) {
	tests := []struct {
		name            string
		setupMocks      func(*mocks.MockLogger, *mcpmocks.MockMCPClientInterface, *providers.MockIProvider)
		toolCalls       []types.ChatCompletionMessageToolCall
		expectError     bool
		expectedResults int
		expectedContent string
	}{
		{
			name: "successful tool execution",
			setupMocks: func(mockLogger *mocks.MockLogger, mockMCPClient *mcpmocks.MockMCPClientInterface, mockProvider *providers.MockIProvider) {
				mockLogger.EXPECT().Info("executing tool call", "tool_call", "name=test_tool args=map[param:value] server=testsrv").Times(1)

				mockMCPClient.EXPECT().ResolveTool("mcp_test_tool").Return("testsrv", "test_tool", nil).Times(1)
				mockMCPClient.EXPECT().ExecuteTool(
					gomock.Any(),
					mcp.Request{
						Method: "tools/call",
						Params: map[string]any{
							"name":      "test_tool",
							"arguments": map[string]any{"param": "value"},
						},
					},
					"testsrv",
				).Return(&mcp.CallToolResult{
					Content: []mcp.ContentBlock{
						mcp.TextContent{
							Type: "text",
							Text: "Tool executed successfully",
						},
					},
				}, nil).Times(1)
			},
			toolCalls: []types.ChatCompletionMessageToolCall{
				{
					ID:   "call_123",
					Type: types.Function,
					Function: types.ChatCompletionMessageToolCallFunction{
						Name:      "mcp_test_tool",
						Arguments: `{"param": "value"}`,
					},
				},
			},
			expectError:     false,
			expectedResults: 1,
			expectedContent: "Tool executed successfully",
		},
		{
			name: "tool execution with MCP server",
			setupMocks: func(mockLogger *mocks.MockLogger, mockMCPClient *mcpmocks.MockMCPClientInterface, mockProvider *providers.MockIProvider) {
				mockMCPClient.EXPECT().ResolveTool("mcp_server_tool").Return("customsrv", "server_tool", nil).Times(1)

				mockLogger.EXPECT().Info("executing tool call", "tool_call", "name=server_tool args=map[param:value] server=customsrv").Times(1)

				mockMCPClient.EXPECT().ExecuteTool(
					gomock.Any(),
					mcp.Request{
						Method: "tools/call",
						Params: map[string]any{
							"name":      "server_tool",
							"arguments": map[string]any{"param": "value"},
						},
					},
					"customsrv",
				).Return(&mcp.CallToolResult{
					Content: []mcp.ContentBlock{
						mcp.TextContent{
							Type: "text",
							Text: "Server tool executed",
						},
					},
				}, nil).Times(1)
			},
			toolCalls: []types.ChatCompletionMessageToolCall{
				{
					ID:   "call_456",
					Type: types.Function,
					Function: types.ChatCompletionMessageToolCallFunction{
						Name:      "mcp_server_tool",
						Arguments: `{"param": "value"}`,
					},
				},
			},
			expectError:     false,
			expectedResults: 1,
			expectedContent: "Server tool executed",
		},
		{
			name: "invalid JSON arguments",
			setupMocks: func(mockLogger *mocks.MockLogger, mockMCPClient *mcpmocks.MockMCPClientInterface, mockProvider *providers.MockIProvider) {
				mockLogger.EXPECT().Error("failed to parse tool arguments", gomock.Any(), "args", "invalid json", "tool_name", "mcp_bad_tool").Times(1)
			},
			toolCalls: []types.ChatCompletionMessageToolCall{
				{
					ID:   "call_789",
					Type: types.Function,
					Function: types.ChatCompletionMessageToolCallFunction{
						Name:      "mcp_bad_tool",
						Arguments: `invalid json`,
					},
				},
			},
			expectError:     false,
			expectedResults: 1,
			expectedContent: "Error: Failed to parse arguments",
		},
		{
			name: "MCP execution error",
			setupMocks: func(mockLogger *mocks.MockLogger, mockMCPClient *mcpmocks.MockMCPClientInterface, mockProvider *providers.MockIProvider) {
				mockLogger.EXPECT().Info("executing tool call", "tool_call", "name=failing_tool args=map[param:value] server=testsrv").Times(1)
				mockLogger.EXPECT().Error("failed to execute tool call", gomock.Any(), "tool", "failing_tool", "server", "testsrv").Times(1)

				mockMCPClient.EXPECT().ResolveTool("mcp_failing_tool").Return("testsrv", "failing_tool", nil).Times(1)
				mockMCPClient.EXPECT().ExecuteTool(gomock.Any(), gomock.Any(), "testsrv").Return(nil, fmt.Errorf("tool execution failed")).Times(1)
			},
			toolCalls: []types.ChatCompletionMessageToolCall{
				{
					ID:   "call_error",
					Type: types.Function,
					Function: types.ChatCompletionMessageToolCallFunction{
						Name:      "mcp_failing_tool",
						Arguments: `{"param": "value"}`,
					},
				},
			},
			expectError:     false,
			expectedResults: 1,
			expectedContent: "Error: tool execution failed",
		},
		{
			name: "multiple tool execution",
			setupMocks: func(mockLogger *mocks.MockLogger, mockMCPClient *mcpmocks.MockMCPClientInterface, mockProvider *providers.MockIProvider) {
				mockLogger.EXPECT().Info("executing tool call", "tool_call", "name=first_tool args=map[param:value1] server=testsrv").Times(1)
				mockLogger.EXPECT().Info("executing tool call", "tool_call", "name=second_tool args=map[action:execute] server=testsrv").Times(1)

				mockMCPClient.EXPECT().ResolveTool("mcp_first_tool").Return("testsrv", "first_tool", nil).Times(1)
				mockMCPClient.EXPECT().ResolveTool("mcp_second_tool").Return("testsrv", "second_tool", nil).Times(1)
				mockMCPClient.EXPECT().ExecuteTool(
					gomock.Any(),
					mcp.Request{
						Method: "tools/call",
						Params: map[string]any{
							"name":      "first_tool",
							"arguments": map[string]any{"param": "value1"},
						},
					},
					"testsrv",
				).Return(&mcp.CallToolResult{
					Content: []mcp.ContentBlock{
						mcp.TextContent{
							Type: "text",
							Text: "First tool executed successfully",
						},
					},
				}, nil).Times(1)

				mockMCPClient.EXPECT().ExecuteTool(
					gomock.Any(),
					mcp.Request{
						Method: "tools/call",
						Params: map[string]any{
							"name":      "second_tool",
							"arguments": map[string]any{"action": "execute"},
						},
					},
					"testsrv",
				).Return(&mcp.CallToolResult{
					Content: []mcp.ContentBlock{
						mcp.TextContent{
							Type: "text",
							Text: "Second tool executed successfully",
						},
					},
				}, nil).Times(1)
			},
			toolCalls: []types.ChatCompletionMessageToolCall{
				{
					ID:   "call_multi1",
					Type: types.Function,
					Function: types.ChatCompletionMessageToolCallFunction{
						Name:      "mcp_first_tool",
						Arguments: `{"param": "value1"}`,
					},
				},
				{
					ID:   "call_multi2",
					Type: types.Function,
					Function: types.ChatCompletionMessageToolCallFunction{
						Name:      "mcp_second_tool",
						Arguments: `{"action": "execute"}`,
					},
				},
			},
			expectError:     false,
			expectedResults: 2,
			expectedContent: "First tool executed successfully",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockLogger := mocks.NewMockLogger(ctrl)
			mockMCPClient := mcpmocks.NewMockMCPClientInterface(ctrl)
			mockProvider := providers.NewMockIProvider(ctrl)

			tt.setupMocks(mockLogger, mockMCPClient, mockProvider)

			agentInstance := mcp.NewAgent(mockLogger, mockMCPClient)

			results, err := agentInstance.ExecuteTools(context.Background(), tt.toolCalls)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, results, tt.expectedResults)
				if tt.expectedResults > 0 {
					assert.Equal(t, types.Tool, results[0].Role)
					assert.Equal(t, tt.toolCalls[0].ID, *results[0].ToolCallID)
					content0, _ := results[0].Content.AsMessageContent0()
					assert.Contains(t, content0, tt.expectedContent)

					if tt.name == "multiple tool execution" && len(results) > 1 {
						assert.Equal(t, types.Tool, results[1].Role)
						assert.Equal(t, tt.toolCalls[1].ID, *results[1].ToolCallID)
						content1, _ := results[1].Content.AsMessageContent0()
						assert.Contains(t, content1, "Second tool executed successfully")
					}
				}
			}
		})
	}
}

// Agent-loop guardrail fixtures: a policy that compiles but fails to evaluate.
const (
	agentToolName       = "mcp_time_time"
	agentPolicyFile     = "policy.rego"
	agentConflictPolicy = `package guardrails

main = {"action": "allow"} if {
	input.phase == "tool_args"
}

main = {"action": "block"} if {
	input.phase == "tool_args"
}
`
)

// TestAgent_ExecuteTools_CountsCallAndHidesEvaluationError asserts the agent
// loop counts the MCP tool it dispatches, and a fail-closed evaluation error
// reaches the model as the generic message, never the raw evaluator error.
func TestAgent_ExecuteTools_CountsCallAndHidesEvaluationError(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, agentPolicyFile), []byte(agentConflictPolicy), 0o600))
	evaluator, err := guardrails.NewEvaluator(context.Background(), dir)
	require.NoError(t, err)

	ctrl := gomock.NewController(t)
	telemetry := mocks.NewMockOpenTelemetry(ctrl)
	telemetry.EXPECT().RecordToolCall(gomock.Any(), otel.SourceGateway, otel.TeamUnknown, "", "", mcp.ToolTypeMCP, agentToolName).Times(1)

	agent := mcp.NewAgent(logger.NewNoopLogger(), mcpmocks.NewMockMCPClientInterface(ctrl))
	agent.SetTelemetry(telemetry)
	agent.SetGuardrails(evaluator, guardrails.FailModeClosed)

	results, err := agent.ExecuteTools(context.Background(), []types.ChatCompletionMessageToolCall{toolCall("call_1", agentToolName, "{}")})
	require.NoError(t, err)
	require.Len(t, results, 1)
	want := fmt.Sprintf("Error: %v", &guardrails.BlockedError{Message: guardrails.MsgEvaluationFailed})
	assert.Equal(t, want, toolResultContent(t, results[0]))
}

// TestAgent_ExecuteTools_SendsStructuredContentOnce asserts the model gets the
// data of a tool result once when the server sends it both as text and as
// structuredContent, and that nothing is left out when the two differ.
func TestAgent_ExecuteTools_SendsStructuredContentOnce(t *testing.T) {
	tests := []struct {
		name   string
		result string
		want   string
	}{
		{
			name:   "text block with the same JSON",
			result: `{"content":[{"type":"text","text":"{ \"b\": [1, 2], \"a\": 1 }"}],"structuredContent":{"a":1,"b":[1,2]},"resultType":"complete"}`,
			want:   `{"content":[{"type":"text","text":"{ \"b\": [1, 2], \"a\": 1 }"}],"resultType":"complete"}`,
		},
		{
			name:   "same JSON after another text block",
			result: `{"content":[{"type":"text","text":"1 row"},{"type":"text","text":"[1]"}],"structuredContent":[1],"isError":true,"resultType":"complete"}`,
			want:   `{"content":[{"type":"text","text":"1 row"},{"type":"text","text":"[1]"}],"isError":true,"resultType":"complete"}`,
		},
		{
			name:   "text block with other JSON",
			result: `{"content":[{"type":"text","text":"{\"a\":1}"}],"structuredContent":{"a":1,"b":2},"resultType":"complete"}`,
			want:   `{"content":[{"type":"text","text":"{\"a\":1}"}],"structuredContent":{"a":1,"b":2},"resultType":"complete"}`,
		},
		{
			name:   "text block that is not JSON",
			result: `{"content":[{"type":"text","text":"1 row"}],"structuredContent":{"a":1},"resultType":"complete"}`,
			want:   `{"content":[{"type":"text","text":"1 row"}],"structuredContent":{"a":1},"resultType":"complete"}`,
		},
		{
			name:   "no content",
			result: `{"content":[],"structuredContent":{"a":1},"resultType":"complete"}`,
			want:   `{"content":[],"structuredContent":{"a":1},"resultType":"complete"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result mcp.CallToolResult
			require.NoError(t, json.Unmarshal([]byte(tt.result), &result))
			client := mcpmocks.NewMockMCPClientInterface(gomock.NewController(t))
			client.EXPECT().ResolveTool(agentToolName).Return("time", "time", nil)
			client.EXPECT().ExecuteTool(gomock.Any(), gomock.Any(), "time").Return(&result, nil)

			results, err := mcp.NewAgent(logger.NewNoopLogger(), client).ExecuteTools(context.Background(), []types.ChatCompletionMessageToolCall{toolCall("call_1", agentToolName, "{}")})
			require.NoError(t, err)
			require.Len(t, results, 1)
			assert.JSONEq(t, tt.want, toolResultContent(t, results[0]))
		})
	}
}

func TestAgent_RunWithStream_preservesDoneMarkerInContent(t *testing.T) {
	const model = "test-model"
	const payload = `{"id":"test","choices":[{"index":0,"delta":{"content":"The stream ends with [DONE]."},"finish_reason":null}]}`
	ctrl := gomock.NewController(t)
	provider := providers.NewMockIProvider(ctrl)
	agent := mcp.NewAgent(logger.NewNoopLogger(), mcpmocks.NewMockMCPClientInterface(ctrl))

	upstream := make(chan []byte, 2)
	upstream <- []byte(types.SSEDataFieldPrefix + payload)
	upstream <- []byte(types.SSEDataFieldPrefix + types.SSEDoneData)
	close(upstream)
	provider.EXPECT().StreamChatCompletions(gomock.Any(), gomock.Any()).Return(upstream, nil).Times(1)

	downstream := make(chan []byte, 3)
	body := &types.CreateChatCompletionRequest{Model: model}
	require.NoError(t, agent.RunWithStream(t.Context(), provider, model, downstream, body))
	require.Len(t, downstream, 2)
	assert.Equal(t, types.SSEDataPrefix+payload+"\n\n", string(<-downstream))
	assert.Equal(t, types.SSEDoneEvent, string(<-downstream))
}

// TestAgent_RunWithStream_ForwardsUsage asserts the client gets the usage chunk
// of the last round, which providers send after the finish chunk.
func TestAgent_RunWithStream_ForwardsUsage(t *testing.T) {
	const (
		model      = "test-model"
		clientTool = "bash"
		answer     = `{"id":"1","choices":[{"index":0,"delta":{"content":"Hi"},"finish_reason":null}]}`
		stop       = `{"id":"1","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`
		callFormat = `{"id":"1","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"%s","arguments":"{}"}}]},"finish_reason":null}]}`
		callFinish = `{"id":"1","choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}`
		toolUsage  = `{"id":"1","choices":[],"usage":{"prompt_tokens":10,"completion_tokens":3,"total_tokens":13}}`
		lastUsage  = `{"id":"1","choices":[],"usage":{"prompt_tokens":20,"completion_tokens":5,"total_tokens":25}}`
	)
	tests := []struct {
		name       string
		rounds     [][]string
		wantFinish string
	}{
		{name: "answer", rounds: [][]string{{answer, stop, lastUsage}}, wantFinish: `"finish_reason":"stop"`},
		{name: "mcp tool call, then answer", rounds: [][]string{{fmt.Sprintf(callFormat, agentToolName), callFinish, toolUsage}, {answer, stop, lastUsage}}, wantFinish: `"finish_reason":"stop"`},
		{name: "client tool call", rounds: [][]string{{fmt.Sprintf(callFormat, clientTool), callFinish, lastUsage}}, wantFinish: `"finish_reason":"tool_calls"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			client := mcpmocks.NewMockMCPClientInterface(ctrl)
			client.EXPECT().GetAllChatCompletionTools().Return(nil).AnyTimes()
			client.EXPECT().ResolveTool(agentToolName).Return("time", "time", nil).AnyTimes()
			client.EXPECT().ExecuteTool(gomock.Any(), gomock.Any(), "time").Return(&mcp.CallToolResult{}, nil).AnyTimes()

			provider := providers.NewMockIProvider(ctrl)
			var calls []any
			for _, round := range tt.rounds {
				upstream := make(chan []byte, len(round)+1)
				for _, chunk := range append(round, types.SSEDoneData) {
					upstream <- []byte(types.SSEDataPrefix + chunk)
				}
				close(upstream)
				calls = append(calls, provider.EXPECT().StreamChatCompletions(gomock.Any(), gomock.Any()).Return(upstream, nil))
			}
			gomock.InOrder(calls...)

			declared := []types.ChatCompletionTool{{Type: types.Function, Function: types.FunctionObject{Name: clientTool}}}
			downstream := make(chan []byte, 10)
			require.NoError(t, mcp.NewAgent(logger.NewNoopLogger(), client).RunWithStream(t.Context(), provider, model, downstream, &types.CreateChatCompletionRequest{Model: model, Tools: &declared}))
			close(downstream)

			var chunks []string
			for chunk := range downstream {
				chunks = append(chunks, string(chunk))
			}
			require.GreaterOrEqual(t, len(chunks), 3)
			assert.Contains(t, chunks[len(chunks)-3], tt.wantFinish)
			assert.Equal(t, types.SSEDataPrefix+lastUsage+"\n\n", chunks[len(chunks)-2])
			assert.Equal(t, types.SSEDoneEvent, chunks[len(chunks)-1])
			assert.NotContains(t, strings.Join(chunks, ""), toolUsage)
		})
	}
}

// TestAgent_RunWithStream_KeepsExtraContent asserts a streamed tool call goes back
// to the model with its extra content, where Gemini puts its thought signature.
func TestAgent_RunWithStream_KeepsExtraContent(t *testing.T) {
	const (
		model        = "test-model"
		extraContent = `{"google":{"thought_signature":"signature-1"}}`
		callFormat   = `{"id":"1","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"%s","arguments":"{}"},"extra_content":%s}]},"finish_reason":"tool_calls"}]}`
		answer       = `{"id":"1","choices":[{"index":0,"delta":{"content":"Hi"},"finish_reason":"stop"}]}`
		wantFormat   = `[{"id":"call_1","type":"function","function":{"name":"%s","arguments":"{}"},"extra_content":%s}]`
	)
	rounds := []string{fmt.Sprintf(callFormat, agentToolName, extraContent), answer}
	var requests []types.CreateChatCompletionRequest

	ctrl := gomock.NewController(t)
	client := mcpmocks.NewMockMCPClientInterface(ctrl)
	client.EXPECT().ResolveTool(agentToolName).Return("time", "time", nil)
	client.EXPECT().ExecuteTool(gomock.Any(), gomock.Any(), "time").Return(&mcp.CallToolResult{}, nil)
	provider := providers.NewMockIProvider(ctrl)
	provider.EXPECT().StreamChatCompletions(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, req types.CreateChatCompletionRequest) (<-chan []byte, error) {
		upstream := make(chan []byte, 2)
		upstream <- []byte(types.SSEDataPrefix + rounds[len(requests)])
		upstream <- []byte(types.SSEDataPrefix + types.SSEDoneData)
		close(upstream)
		requests = append(requests, req)
		return upstream, nil
	}).Times(len(rounds))

	downstream := make(chan []byte, 10)
	require.NoError(t, mcp.NewAgent(logger.NewNoopLogger(), client).RunWithStream(t.Context(), provider, model, downstream, &types.CreateChatCompletionRequest{Model: model}))
	require.Len(t, requests, len(rounds))

	messages := requests[1].Messages
	require.Len(t, messages, 2)
	require.NotNil(t, messages[0].ToolCalls)
	sent, err := json.Marshal(*messages[0].ToolCalls)
	require.NoError(t, err)
	assert.JSONEq(t, fmt.Sprintf(wantFormat, agentToolName, extraContent), string(sent))
}

func TestAgent_RunWithStream(t *testing.T) {
	tests := []struct {
		name              string
		setupMocks        func(*mocks.MockLogger, *mcpmocks.MockMCPClientInterface, *providers.MockIProvider)
		request           *types.CreateChatCompletionRequest
		expectError       bool
		expectedResponses []string
		timeout           time.Duration
		setupContext      func() (context.Context, context.CancelFunc)
		validateResponse  func(*testing.T, []string, error)
	}{
		{
			name: "no tool calls streaming",
			setupMocks: func(mockLogger *mocks.MockLogger, mockMCPClient *mcpmocks.MockMCPClientInterface, mockProvider *providers.MockIProvider) {
				streamCh := make(chan []byte, 10)
				go func() {
					streamCh <- []byte(`data: {"id":"test","choices":[{"index":0,"delta":{"content":"Hello"},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					streamCh <- []byte(`data: {"id":"test","choices":[{"index":0,"delta":{"content":" ther"},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					streamCh <- []byte(`data: {"id":"test","choices":[{"index":0,"delta":{"content":"e!"},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					streamCh <- []byte(`data: {"id":"test","choices":[{"index":0,"delta":{},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":3,"total_tokens":13}}`)
					time.Sleep(10 * time.Millisecond)
					streamCh <- []byte(`data: [DONE]`)
					defer close(streamCh)
				}()

				mockLogger.EXPECT().Debug("starting agent streaming", "model", "test-model", "max_iterations", 10).Times(1)
				mockLogger.EXPECT().Debug("streaming iteration", "iteration", 1, "max_iterations", 10).Times(1)
				mockLogger.EXPECT().Debug("stream completing due to stop finish reason", "finish_reason", "stop", "iteration", 1).Times(1)
				mockLogger.EXPECT().Debug("stream completed for iteration", "iteration", 1, "has_tool_calls", false).Times(1)
				mockLogger.EXPECT().Debug("no tool calls found, ending agent loop", "iteration", 1).Times(1)
				mockLogger.EXPECT().Debug("sending agent completion signal").Times(1)
				mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any()).AnyTimes()
				mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
				mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
				mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

				mockProvider.EXPECT().StreamChatCompletions(gomock.Any(), gomock.Any()).Return(streamCh, nil).Times(1)
			},
			request: &types.CreateChatCompletionRequest{
				Model: "test-model",
				Messages: []types.Message{
					typestest.NewTextMessage(t, types.User, "Hello"),
				},
			},
			expectError:       false,
			expectedResponses: []string{"Hello there!"},
			timeout:           5 * time.Second,
			setupContext: func() (context.Context, context.CancelFunc) {
				return context.Background(), nil
			},
			validateResponse: func(t *testing.T, responses []string, err error) {
				assert.NoError(t, err)
				assert.True(t, len(responses) > 0, "Should receive at least one response chunk")

				var combinedContent strings.Builder
				for _, response := range responses {
					if strings.HasPrefix(response, "data: ") {
						jsonStr := strings.TrimPrefix(response, "data: ")
						jsonStr = strings.TrimSpace(jsonStr)

						var streamResp map[string]any
						if err := json.Unmarshal([]byte(jsonStr), &streamResp); err == nil {
							if choices, ok := streamResp["choices"].([]any); ok && len(choices) > 0 {
								if choice, ok := choices[0].(map[string]any); ok {
									if delta, ok := choice["delta"].(map[string]any); ok {
										if content, ok := delta["content"].(string); ok {
											combinedContent.WriteString(content)
										}
									}
								}
							}
						}
					}
				}

				extractedContent := combinedContent.String()

				for _, expectedContent := range []string{"Hello there!"} {
					assert.Contains(t, extractedContent, expectedContent, "Response should contain expected content")
				}
			},
		},
		{
			name: "provider error",
			setupMocks: func(mockLogger *mocks.MockLogger, mockMCPClient *mcpmocks.MockMCPClientInterface, mockProvider *providers.MockIProvider) {
				mockLogger.EXPECT().Debug("starting agent streaming", "model", "test-model", "max_iterations", 10).Times(1)
				mockLogger.EXPECT().Debug("streaming iteration", "iteration", 1, "max_iterations", 10).Times(1)
				mockLogger.EXPECT().Error("failed to start streaming", gomock.Any(), "iteration", 1, "model", "test-model").Times(1)
				mockLogger.EXPECT().Debug("sending agent completion signal").Times(1)

				mockProvider.EXPECT().StreamChatCompletions(gomock.Any(), gomock.Any()).Return(nil, fmt.Errorf("provider streaming failed")).Times(1)
			},
			request: &types.CreateChatCompletionRequest{
				Model: "test-model",
				Messages: []types.Message{
					typestest.NewTextMessage(t, types.User, "Hello"),
				},
			},
			expectError:       true,
			expectedResponses: nil,
			timeout:           1 * time.Second,
			setupContext: func() (context.Context, context.CancelFunc) {
				return context.Background(), nil
			},
			validateResponse: func(t *testing.T, responses []string, err error) {
				assert.Error(t, err)
			},
		},
		{
			name: "context cancellation",
			setupMocks: func(mockLogger *mocks.MockLogger, mockMCPClient *mcpmocks.MockMCPClientInterface, mockProvider *providers.MockIProvider) {
				streamCh := make(chan []byte)

				mockLogger.EXPECT().Debug("starting agent streaming", "model", "test-model", "max_iterations", 10).Times(1)
				mockLogger.EXPECT().Debug("streaming iteration", "iteration", 1, "max_iterations", 10).Times(1)
				mockLogger.EXPECT().Debug("context cancelled during streaming", "iteration", 1).Times(1)
				mockLogger.EXPECT().Debug("sending agent completion signal").Times(1)

				mockProvider.EXPECT().StreamChatCompletions(gomock.Any(), gomock.Any()).Return(streamCh, nil).Times(1)
			},
			request: &types.CreateChatCompletionRequest{
				Model: "test-model",
				Messages: []types.Message{
					typestest.NewTextMessage(t, types.User, "Hello"),
				},
			},
			expectError:       true,
			expectedResponses: nil,
			timeout:           1 * time.Second,
			setupContext: func() (context.Context, context.CancelFunc) {
				ctx, cancel := context.WithCancel(context.Background())
				go func() {
					time.Sleep(100 * time.Millisecond)
					cancel()
				}()
				return ctx, cancel
			},
			validateResponse: func(t *testing.T, responses []string, err error) {
				assert.Error(t, err)
			},
		},
		{
			name: "executing multiple mcp tools",
			setupMocks: func(mockLogger *mocks.MockLogger, mockMCPClient *mcpmocks.MockMCPClientInterface, mockProvider *providers.MockIProvider) {
				firstStreamCh := make(chan []byte, 15)
				go func() {
					time.Sleep(10 * time.Millisecond)

					firstStreamCh <- []byte(`data: {"id":"test","choices":[{"index":0,"delta":{"content":"I'll "},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					firstStreamCh <- []byte(`data: {"id":"test","choices":[{"index":0,"delta":{"content":"use "},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					firstStreamCh <- []byte(`data: {"id":"test","choices":[{"index":0,"delta":{"content":"both "},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					firstStreamCh <- []byte(`data: {"id":"test","choices":[{"index":0,"delta":{"content":"tools"},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					firstStreamCh <- []byte(`data: {"id":"test","choices":[{"index":0,"delta":{"content":" to "},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					firstStreamCh <- []byte(`data: {"id":"test","choices":[{"index":0,"delta":{"content":"help "},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					firstStreamCh <- []byte(`data: {"id":"test","choices":[{"index":0,"delta":{"content":"you."},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)

					firstStreamCh <- []byte(`data: {"id":"test","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"call_123","type":"function","function":{"name":"mcp_test_tool","arguments":"{\"param\":"}}]},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					firstStreamCh <- []byte(`data: {"id":"test","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"value\"}"}}]},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					firstStreamCh <- []byte(`data: {"id":"test","choices":[{"index":0,"delta":{"tool_calls":[{"index":1,"id":"call_456","type":"function","function":{"name":"mcp_other_tool","arguments":"{\"action\":"}}]},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					firstStreamCh <- []byte(`data: {"id":"test","choices":[{"index":0,"delta":{"tool_calls":[{"index":1,"function":{"arguments":"\"execute\"}"}}]},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					firstStreamCh <- []byte(`data: {"id":"test","choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":15,"completion_tokens":8,"total_tokens":23}}`)
					time.Sleep(10 * time.Millisecond)
					firstStreamCh <- []byte(`data: [DONE]`)
					close(firstStreamCh)
				}()

				secondStreamCh := make(chan []byte, 15)
				go func() {
					time.Sleep(50 * time.Millisecond)
					secondStreamCh <- []byte(`data: {"id":"test2","choices":[{"index":0,"delta":{"content":"Based"},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					secondStreamCh <- []byte(`data: {"id":"test2","choices":[{"index":0,"delta":{"content":" on "},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					secondStreamCh <- []byte(`data: {"id":"test2","choices":[{"index":0,"delta":{"content":"the "},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					secondStreamCh <- []byte(`data: {"id":"test2","choices":[{"index":0,"delta":{"content":"tool "},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					secondStreamCh <- []byte(`data: {"id":"test2","choices":[{"index":0,"delta":{"content":"resul"},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					secondStreamCh <- []byte(`data: {"id":"test2","choices":[{"index":0,"delta":{"content":"ts, "},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					secondStreamCh <- []byte(`data: {"id":"test2","choices":[{"index":0,"delta":{"content":"both "},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					secondStreamCh <- []byte(`data: {"id":"test2","choices":[{"index":0,"delta":{"content":"tools"},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					secondStreamCh <- []byte(`data: {"id":"test2","choices":[{"index":0,"delta":{"content":" exec"},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					secondStreamCh <- []byte(`data: {"id":"test2","choices":[{"index":0,"delta":{"content":"uted "},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					secondStreamCh <- []byte(`data: {"id":"test2","choices":[{"index":0,"delta":{"content":"succe"},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					secondStreamCh <- []byte(`data: {"id":"test2","choices":[{"index":0,"delta":{"content":"ssful"},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)
					secondStreamCh <- []byte(`data: {"id":"test2","choices":[{"index":0,"delta":{"content":"ly!"},"finish_reason":null}]}`)
					time.Sleep(10 * time.Millisecond)

					secondStreamCh <- []byte(`data: {"id":"test2","choices":[{"index":0,"delta":{},"finish_reason":"stop"}],"usage":{"prompt_tokens":25,"completion_tokens":12,"total_tokens":37}}`)
					time.Sleep(10 * time.Millisecond)
					secondStreamCh <- []byte(`data: [DONE]`)
					close(secondStreamCh)
				}()

				mockLogger.EXPECT().Debug("starting agent streaming", "model", "test-model", "max_iterations", 10).Times(1)
				mockLogger.EXPECT().Debug("streaming iteration", "iteration", 1, "max_iterations", 10).Times(1)
				mockLogger.EXPECT().Debug("found tool calls in delta", "count", gomock.Any(), "iteration", 1).AnyTimes()
				mockLogger.EXPECT().Debug("valid tool call detected", "id", gomock.Any(), "function_name", gomock.Any()).AnyTimes()
				mockLogger.EXPECT().Debug("stream completing due to tool calls finish reason", "finish_reason", "tool_calls", "iteration", 1).Times(1)
				mockLogger.EXPECT().Debug("stream completed for iteration", "iteration", 1, "has_tool_calls", true).Times(1)
				mockLogger.EXPECT().Debug("parsed tool calls from stream", "count", 2, "iteration", 1).Times(1)
				mockLogger.EXPECT().Debug("final parsed tool call", "tool_call", gomock.Any()).AnyTimes()
				mockLogger.EXPECT().Debug("executing tool calls", "count", 2, "iteration", 1).Times(1)
				mockLogger.EXPECT().Info("executing tool call", "tool_call", "name=test_tool args=map[param:value] server=testsrv").Times(1)
				mockLogger.EXPECT().Info("executing tool call", "tool_call", "name=other_tool args=map[action:execute] server=testsrv").Times(1)
				mockLogger.EXPECT().Debug("tool execution complete, continuing to next iteration", "tool_results", 2, "total_messages", gomock.Any(), "iteration", 1).Times(1)

				mockLogger.EXPECT().Debug("streaming iteration", "iteration", 2, "max_iterations", 10).Times(1)
				mockLogger.EXPECT().Debug("processing chunk", "chunk", gomock.Any(), "iteration", 2).AnyTimes()
				mockLogger.EXPECT().Debug("stream completing due to stop finish reason", "finish_reason", "stop", "iteration", 2).Times(1)
				mockLogger.EXPECT().Debug("stream completed for iteration", "iteration", 2, "has_tool_calls", false).Times(1)
				mockLogger.EXPECT().Debug("no tool calls found, ending agent loop", "iteration", 2).Times(1)
				mockLogger.EXPECT().Debug("sending agent completion signal").Times(1)

				mockLogger.EXPECT().Debug(gomock.Any()).AnyTimes()
				mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any()).AnyTimes()
				mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
				mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
				mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()
				mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).AnyTimes()

				mockMCPClient.EXPECT().ResolveTool("mcp_test_tool").Return("testsrv", "test_tool", nil).Times(1)
				mockMCPClient.EXPECT().ResolveTool("mcp_other_tool").Return("testsrv", "other_tool", nil).Times(1)
				mockMCPClient.EXPECT().ExecuteTool(
					gomock.Any(),
					mcp.Request{
						Method: "tools/call",
						Params: map[string]any{
							"name":      "test_tool",
							"arguments": map[string]any{"param": "value"},
						},
					},
					"testsrv",
				).Return(&mcp.CallToolResult{
					Content: []mcp.ContentBlock{
						mcp.TextContent{
							Type: "text",
							Text: "First tool executed successfully",
						},
					},
				}, nil).Times(1)

				mockMCPClient.EXPECT().ExecuteTool(
					gomock.Any(),
					mcp.Request{
						Method: "tools/call",
						Params: map[string]any{
							"name":      "other_tool",
							"arguments": map[string]any{"action": "execute"},
						},
					},
					"testsrv",
				).Return(&mcp.CallToolResult{
					Content: []mcp.ContentBlock{
						mcp.TextContent{
							Type: "text",
							Text: "Second tool executed successfully",
						},
					},
				}, nil).Times(1)

				mockProvider.EXPECT().StreamChatCompletions(gomock.Any(), gomock.Any()).Return(firstStreamCh, nil).Times(1)
				mockProvider.EXPECT().StreamChatCompletions(gomock.Any(), gomock.Any()).Return(secondStreamCh, nil).Times(1)
			},
			request: &types.CreateChatCompletionRequest{
				Model: "test-model",
				Messages: []types.Message{
					typestest.NewTextMessage(t, types.User, "Use the test tool and the other tool"),
				},
			},
			expectError:       false,
			expectedResponses: []string{"I'll use both tools to help you.", "Based on the tool results, both tools executed successfully!"},
			timeout:           3 * time.Second,
			setupContext: func() (context.Context, context.CancelFunc) {
				return context.Background(), nil
			},
			validateResponse: func(t *testing.T, responses []string, err error) {
				assert.NoError(t, err)
				assert.True(t, len(responses) > 0, "Should receive at least one response chunk")

				fullResponse := strings.Join(responses, "")

				var combinedContent strings.Builder
				for _, response := range responses {
					if strings.HasPrefix(response, "data: ") {
						jsonStr := strings.TrimPrefix(response, "data: ")
						jsonStr = strings.TrimSpace(jsonStr)

						var streamResp map[string]any
						if err := json.Unmarshal([]byte(jsonStr), &streamResp); err == nil {
							if choices, ok := streamResp["choices"].([]any); ok && len(choices) > 0 {
								if choice, ok := choices[0].(map[string]any); ok {
									if delta, ok := choice["delta"].(map[string]any); ok {
										if content, ok := delta["content"].(string); ok {
											combinedContent.WriteString(content)
										}
									}
								}
							}
						}
					}
				}

				extractedContent := combinedContent.String()

				expectedContents := []string{
					"I'll use both tools to help you.",
					"Based on the tool results, both tools executed successfully!",
				}
				for _, expectedContent := range expectedContents {
					assert.Contains(t, extractedContent, expectedContent, "Response should contain expected content: %s", expectedContent)
				}

				assert.NotContains(t, fullResponse, "test_tool", "Agent tool calls should not reach the client")
				assert.NotContains(t, fullResponse, "other_tool", "Agent tool calls should not reach the client")
				assert.NotContains(t, fullResponse, string(types.ToolCalls), "Agent tool-call finish reason should not reach the client")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockLogger := mocks.NewMockLogger(ctrl)
			mockMCPClient := mcpmocks.NewMockMCPClientInterface(ctrl)
			mockProvider := providers.NewMockIProvider(ctrl)

			tt.setupMocks(mockLogger, mockMCPClient, mockProvider)

			agentInstance := mcp.NewAgent(mockLogger, mockMCPClient)

			middlewareStreamCh := make(chan []byte, 10)

			ctx, cancel := tt.setupContext()
			if cancel != nil {
				defer cancel()
			}

			errCh := make(chan error, 1)
			go func() {
				err := agentInstance.RunWithStream(ctx, mockProvider, tt.request.Model, middlewareStreamCh, tt.request)
				errCh <- err
			}()

			var responses []string
			timeout := time.After(tt.timeout)
			var finalErr error

			collectingResponses := true
			for collectingResponses {
				select {
				case data, ok := <-middlewareStreamCh:
					if !ok {
						collectingResponses = false
						break
					}
					dataStr := string(data)
					if dataStr != "data: [DONE]\n\n" {
						responses = append(responses, dataStr)
					}
				case err := <-errCh:
					finalErr = err
					collectingResponses = false
				case <-timeout:
					if tt.expectError {
						finalErr = fmt.Errorf("test timed out")
					} else {
						t.Fatal("Test timed out waiting for stream completion")
					}
					collectingResponses = false
				}
			}

			tt.validateResponse(t, responses, finalErr)
		})
	}
}

// TestInitializeAllWithUnreachableServersAndReconnect verifies that with every MCP
// server unreachable at startup InitializeAll returns nil, not ErrNoClientsInitialized,
// while EnableReconnect is true, so the gateway keeps serving instead of crash-looping.
// Regression test for: https://github.com/inference-gateway/inference-gateway/issues/304
func TestInitializeAllWithUnreachableServersAndReconnect(t *testing.T) {
	unreachableURL := reserveUnreachableURL(t)

	t.Run("EnableReconnect=true returns nil (non-fatal)", func(t *testing.T) {
		cfg := config.Config{
			MCP: &config.MCPConfig{
				DialTimeout:           100 * time.Millisecond,
				TlsHandshakeTimeout:   100 * time.Millisecond,
				ResponseHeaderTimeout: 100 * time.Millisecond,
				ExpectContinueTimeout: 100 * time.Millisecond,
				ClientTimeout:         200 * time.Millisecond,
				RequestTimeout:        500 * time.Millisecond,
				MaxRetries:            1,
				RetryInterval:         10 * time.Millisecond,
				InitialBackoff:        10 * time.Millisecond,
				EnableReconnect:       true,
				ReconnectInterval:     30 * time.Second,
			},
		}

		testLogger, err := logger.NewLogger("test")
		require.NoError(t, err)

		mcpClient := mcp.NewMCPClient([]mcp.ServerSpec{{Alias: "unreachable", URL: unreachableURL}}, testLogger, cfg)

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		initErr := mcpClient.InitializeAll(ctx)
		assert.NoError(t, initErr,
			"InitializeAll must not return a fatal error when reconnect is enabled - background reconnection takes over")
		assert.True(t, mcpClient.IsInitialized(),
			"client should report as initialized so the gateway pipeline can continue")
	})

	t.Run("StopBackgroundReconnection cancels the loop cleanly", func(t *testing.T) {
		cfg := config.Config{
			MCP: &config.MCPConfig{
				DialTimeout:           100 * time.Millisecond,
				TlsHandshakeTimeout:   100 * time.Millisecond,
				ResponseHeaderTimeout: 100 * time.Millisecond,
				ExpectContinueTimeout: 100 * time.Millisecond,
				ClientTimeout:         200 * time.Millisecond,
				RequestTimeout:        500 * time.Millisecond,
				MaxRetries:            1,
				RetryInterval:         10 * time.Millisecond,
				InitialBackoff:        10 * time.Millisecond,
				EnableReconnect:       true,
				ReconnectInterval:     1 * time.Hour,
			},
		}

		testLogger, err := logger.NewLogger("test")
		require.NoError(t, err)

		mcpClient := mcp.NewMCPClient([]mcp.ServerSpec{{Alias: "unreachable", URL: unreachableURL}}, testLogger, cfg)

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		require.NoError(t, mcpClient.InitializeAll(ctx))

		stopped := make(chan struct{})
		go func() {
			mcpClient.StopBackgroundReconnection()
			close(stopped)
		}()

		select {
		case <-stopped:
		case <-time.After(5 * time.Second):
			t.Fatal("StopBackgroundReconnection blocked - reconnect goroutine is not respecting cancellation")
		}

		mcpClient.StopBackgroundReconnection()
	})

	t.Run("EnableReconnect=false still returns ErrNoClientsInitialized", func(t *testing.T) {
		cfg := config.Config{
			MCP: &config.MCPConfig{
				DialTimeout:           100 * time.Millisecond,
				TlsHandshakeTimeout:   100 * time.Millisecond,
				ResponseHeaderTimeout: 100 * time.Millisecond,
				ExpectContinueTimeout: 100 * time.Millisecond,
				ClientTimeout:         200 * time.Millisecond,
				RequestTimeout:        500 * time.Millisecond,
				MaxRetries:            1,
				RetryInterval:         10 * time.Millisecond,
				InitialBackoff:        10 * time.Millisecond,
				EnableReconnect:       false,
			},
		}

		testLogger, err := logger.NewLogger("test")
		require.NoError(t, err)

		mcpClient := mcp.NewMCPClient([]mcp.ServerSpec{{Alias: "unreachable", URL: unreachableURL}}, testLogger, cfg)

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		initErr := mcpClient.InitializeAll(ctx)
		require.Error(t, initErr,
			"InitializeAll must still surface a fatal error when reconnect is disabled")
		assert.ErrorIs(t, initErr, mcp.ErrNoClientsInitialized)
	})
}

// reserveUnreachableURL returns an http URL pointing at a port that was bound
// briefly and then released - there is a non-zero chance the OS rebinds the
// port to something else, so the test falls back to httptest.NewServer's closed
// listener pattern.
func reserveUnreachableURL(t *testing.T) string {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	addr := srv.Listener.Addr().(*net.TCPAddr)
	srv.Close()

	return "http://" + addr.String() + "/mcp"
}

func TestAgent_WithClientDeclaredTools(t *testing.T) {
	const (
		clientTool = "bash"
		mcpTool    = "mcp_time"
		mcpServer  = "http://time-server:8081/mcp"
		mcpResult  = "The current time is 12:00:00"
		finalReply = "It is noon."
		model      = "test-model"
	)
	declared := []types.ChatCompletionTool{
		{Type: types.Function, Function: types.FunctionObject{Name: clientTool}},
		{Type: types.Function, Function: types.FunctionObject{Name: mcpTool}},
	}
	toolCall := func(id, name string) types.ChatCompletionMessageToolCall {
		return types.ChatCompletionMessageToolCall{
			ID:       id,
			Type:     types.Function,
			Function: types.ChatCompletionMessageToolCallFunction{Name: name, Arguments: "{}"},
		}
	}
	newAgent := func(t *testing.T) (*mcp.Agent, *mcpmocks.MockMCPClientInterface, *providers.MockIProvider) {
		ctrl := gomock.NewController(t)
		mockLogger := mocks.NewMockLogger(ctrl)
		mockLogger.EXPECT().Debug(gomock.Any(), gomock.Any()).AnyTimes()
		mockLogger.EXPECT().Info(gomock.Any(), gomock.Any()).AnyTimes()
		mockMCPClient := mcpmocks.NewMockMCPClientInterface(ctrl)
		mockMCPClient.EXPECT().GetAllChatCompletionTools().Return(declared[1:]).AnyTimes()
		return mcp.NewAgent(mockLogger, mockMCPClient), mockMCPClient, providers.NewMockIProvider(ctrl)
	}

	t.Run("mcp call still runs server-side", func(t *testing.T) {
		agent, mockMCPClient, provider := newAgent(t)
		mockMCPClient.EXPECT().ResolveTool(mcpTool).Return(mcpServer, strings.TrimPrefix(mcpTool, mcp.ToolNamePrefix), nil).Times(1)
		mockMCPClient.EXPECT().ExecuteTool(gomock.Any(), gomock.Any(), mcpServer).Return(&mcp.CallToolResult{
			Content: []mcp.ContentBlock{mcp.TextContent{Type: "text", Text: mcpResult}},
		}, nil).Times(1)
		provider.EXPECT().ChatCompletions(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, req types.CreateChatCompletionRequest) (types.CreateChatCompletionResponse, error) {
			toolResult, err := req.Messages[len(req.Messages)-1].Content.AsMessageContent0()
			assert.NoError(t, err)
			assert.Contains(t, toolResult, mcpResult, "the tool result should be fed back to the model")
			return types.CreateChatCompletionResponse{Choices: []types.ChatCompletionChoice{{
				Message:      typestest.NewTextMessage(t, types.Assistant, finalReply),
				FinishReason: types.Stop,
			}}}, nil
		}).Times(1)

		toolCalls := []types.ChatCompletionMessageToolCall{toolCall("call_1", mcpTool)}
		request := &types.CreateChatCompletionRequest{Model: model, Tools: &declared}
		response := &types.CreateChatCompletionResponse{Choices: []types.ChatCompletionChoice{{
			Message:      typestest.NewAssistantMessage(t, "", &toolCalls),
			FinishReason: types.ToolCalls,
		}}}

		require.NoError(t, agent.Run(context.Background(), provider, model, request, response))

		content, err := response.Choices[0].Message.Content.AsMessageContent0()
		require.NoError(t, err)
		assert.Equal(t, finalReply, content)
		assert.Nil(t, response.Choices[0].Message.ToolCalls)
	})

	for _, tt := range []struct {
		name      string
		toolCalls []types.ChatCompletionMessageToolCall
	}{
		{name: "client call only", toolCalls: []types.ChatCompletionMessageToolCall{toolCall("call_1", clientTool)}},
		{name: "mixed turn drops the mcp call", toolCalls: []types.ChatCompletionMessageToolCall{toolCall("call_1", clientTool), toolCall("call_2", mcpTool)}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			agent, _, provider := newAgent(t)
			request := &types.CreateChatCompletionRequest{Model: model, Tools: &declared}
			response := &types.CreateChatCompletionResponse{Choices: []types.ChatCompletionChoice{{
				Message:      typestest.NewAssistantMessage(t, "", &tt.toolCalls),
				FinishReason: types.ToolCalls,
			}}}

			require.NoError(t, agent.Run(context.Background(), provider, model, request, response))

			require.NotNil(t, response.Choices[0].Message.ToolCalls)
			assert.Equal(t, []types.ChatCompletionMessageToolCall{toolCall("call_1", clientTool)}, *response.Choices[0].Message.ToolCalls)
			assert.Equal(t, types.ToolCalls, response.Choices[0].FinishReason)
		})
	}

	for _, prefix := range []string{"data: ", "data:"} {
		t.Run("streaming "+prefix, func(t *testing.T) {
			agent, _, provider := newAgent(t)
			upstream := make(chan []byte, 3)
			upstream <- []byte(prefix + `{"id":"chunk","model":"test-model","choices":[{"index":0,"delta":{"role":"assistant","tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"bash","arguments":"{}"}}]},"finish_reason":null}]}`)
			upstream <- []byte(prefix + `{"id":"chunk","model":"test-model","choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}`)
			upstream <- []byte(prefix + `[DONE]`)
			close(upstream)
			provider.EXPECT().StreamChatCompletions(gomock.Any(), gomock.Any()).Return(upstream, nil).Times(1)

			downstream := make(chan []byte, 10)
			require.NoError(t, agent.RunWithStream(context.Background(), provider, model, downstream, &types.CreateChatCompletionRequest{Model: model, Tools: &declared}))
			close(downstream)

			var body strings.Builder
			for chunk := range downstream {
				body.Write(chunk)
			}
			assert.Equal(t, []types.ChatCompletionMessageToolCall{toolCall("call_1", clientTool)}, types.AccumulateStreamingToolCalls(body.String()))
			assert.Contains(t, body.String(), `"finish_reason":"tool_calls"`)
			assert.True(t, strings.HasSuffix(body.String(), types.SSEDoneEvent))
		})
	}
}
