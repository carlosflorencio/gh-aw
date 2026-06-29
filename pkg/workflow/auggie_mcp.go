package workflow

import (
	"strings"

	"github.com/github/gh-aw/pkg/logger"
)

var auggieMCPLog = logger.New("workflow:auggie_mcp")

// RenderMCPConfig renders the MCP configuration for the Auggie engine.
// Auggie reads MCP server configuration from the JSON file passed via --mcp-config,
// using the standard {"mcpServers": {...}} schema.
func (e *AuggieEngine) RenderMCPConfig(yaml *strings.Builder, tools map[string]any, mcpTools []string, workflowData *WorkflowData) error {
	auggieMCPLog.Printf("Rendering MCP config for Auggie: tool_count=%d, mcp_tool_count=%d", len(tools), len(mcpTools))
	return renderDefaultJSONMCPConfig(yaml, tools, mcpTools, workflowData, "${RUNNER_TEMP}/gh-aw/mcp-config/mcp-servers.json")
}
