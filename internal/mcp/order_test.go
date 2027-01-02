package mcp

import (
	"testing"

	assert "github.com/stretchr/testify/assert"

	config "github.com/inference-gateway/inference-gateway/config"
	logger "github.com/inference-gateway/inference-gateway/internal/platform/logger"
)

const orderRebuilds = 50

func newOrderClient() *MCPClient {
	return &MCPClient{
		Logger:      logger.NewNoopLogger(),
		Config:      config.Config{MCP: &config.MCPConfig{}},
		initialized: true,
		serverTools: map[string][]Tool{
			"wiki":   {{Name: "find"}, {Name: "read"}},
			"crm":    {{Name: "find"}, {Name: "read"}},
			"search": {{Name: "find"}, {Name: "read"}},
			"mail":   {{Name: "find"}, {Name: "read"}},
			"files":  {{Name: "find"}, {Name: "read"}},
		},
	}
}

func TestToolOrderIsSortedByServerAlias(t *testing.T) {
	expected := []string{
		"mcp_crm_find", "mcp_crm_read",
		"mcp_files_find", "mcp_files_read",
		"mcp_mail_find", "mcp_mail_read",
		"mcp_search_find", "mcp_search_read",
		"mcp_wiki_find", "mcp_wiki_read",
	}
	mc := newOrderClient()

	for range orderRebuilds {
		mc.rebuildChatCompletionToolsLocked()
		names := make([]string, 0, len(expected))
		for _, tool := range mc.GetAllChatCompletionTools() {
			names = append(names, tool.Function.Name)
		}
		assert.Equal(t, expected, names)

		catalog := make([]string, 0, len(expected))
		for _, entry := range mc.GetToolsCatalog("", nil) {
			catalog = append(catalog, entry.Name)
		}
		assert.Equal(t, expected, catalog)
	}
}
