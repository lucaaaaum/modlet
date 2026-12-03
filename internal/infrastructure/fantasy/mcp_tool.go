package fantasy

import (
	"context"
	"encoding/json"
	"fmt"
	"modlet/internal/domain/moderation"
	"strings"
	"time"

	"charm.land/fantasy"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type mcpAgentTool struct {
	session         *mcp.ClientSession
	server          string
	tool            *mcp.Tool
	recorder        *traceRecorder
	providerOptions fantasy.ProviderOptions
}

func newMCPAgentTool(session *mcp.ClientSession, server string, tool *mcp.Tool, recorder *traceRecorder) fantasy.AgentTool {
	return &mcpAgentTool{session: session, server: server, tool: tool, recorder: recorder}
}

func (t *mcpAgentTool) Info() fantasy.ToolInfo {
	parameters := make(map[string]any)
	required := []string{}

	if schema, ok := t.tool.InputSchema.(map[string]any); ok {
		if properties, ok := schema["properties"].(map[string]any); ok {
			parameters = properties
		}
		if rawRequired, ok := schema["required"].([]any); ok {
			for _, r := range rawRequired {
				if name, ok := r.(string); ok {
					required = append(required, name)
				}
			}
		}
	}

	return fantasy.ToolInfo{
		Name:        t.tool.Name,
		Description: t.tool.Description,
		Parameters:  parameters,
		Required:    required,
	}
}

func (t *mcpAgentTool) Run(ctx context.Context, call fantasy.ToolCall) (fantasy.ToolResponse, error) {
	var arguments map[string]any
	if err := json.Unmarshal([]byte(call.Input), &arguments); err != nil {
		return fantasy.NewTextErrorResponse(fmt.Sprintf("invalid parameters: %s", err)), nil
	}

	record := moderation.MCPToolCall{Server: t.server, Tool: t.tool.Name, Arguments: arguments, StartedAt: time.Now().UTC()}
	response := t.call(ctx, arguments)
	record.FinishedAt = time.Now().UTC()
	record.Result = response.Content
	record.Failed = response.IsError
	t.recorder.recordCall(record)
	return response, nil
}

func (t *mcpAgentTool) call(ctx context.Context, arguments map[string]any) fantasy.ToolResponse {
	result, err := t.session.CallTool(ctx, &mcp.CallToolParams{
		Name:      t.tool.Name,
		Arguments: arguments,
	})
	if err != nil {
		return fantasy.NewTextErrorResponse(err.Error())
	}

	var text strings.Builder
	for _, content := range result.Content {
		if textContent, ok := content.(*mcp.TextContent); ok {
			text.WriteString(textContent.Text)
		}
	}

	response := fantasy.NewTextResponse(text.String())
	response.IsError = result.IsError
	return response
}

func (t *mcpAgentTool) ProviderOptions() fantasy.ProviderOptions {
	return t.providerOptions
}

func (t *mcpAgentTool) SetProviderOptions(opts fantasy.ProviderOptions) {
	t.providerOptions = opts
}
