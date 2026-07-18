package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"modlet/ent/review"
	"modlet/internal/application/ai"
	"modlet/internal/domain/moderation"
	"strings"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ollama/ollama/api"
)

type OllamaModerator struct {
	ollamaClient   api.Client
	model          string
	mcpServers     []ai.McpServerDto
	openedSessions map[uuid.UUID]*mcp.ClientSession
}

func NewOllamaModerator(ollamaClient api.Client, model string) *OllamaModerator {
	return &OllamaModerator{
		ollamaClient:   ollamaClient,
		openedSessions: make(map[uuid.UUID]*mcp.ClientSession),
		model:          model,
	}
}

type ollamaReview struct {
	ReportSummary string        `json:"report_summary"`
	ReviewSummary string        `json:"review_summary"`
	Status        review.Status `json:"status"`
}

var reviewSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
	"report_summary": {"type": "string"},
	"review_summary": {"type": "string"},
	"status": {"type": "string", "enum": ["positive", "negative", "inconclusive"]}
  },
  "required": ["report_summary", "review_summary", "status"]
}`)

var defaultSystemMessage = api.Message{Role: "system", Content: "You are a content moderation assistant. You will be given a report and you will provide a summary of the report, a review of the report, and a status of the report. If you find the report to be a correct report, you will return a status of 'positive'. If you find the report to be an incorrect report, you will return a status of 'negative'. If you are unsure about the report, you will return a status of 'inconclusive'. If you need more information to make a decision, you will access the necessary tools to improve your certainty."}

const toolUsageLimit = 10

func (o OllamaModerator) Moderate(ctx context.Context, request moderation.ModerationRequest) (*moderation.ModerationResponse, error) {
	defer func() {
		for _, s := range o.openedSessions {
			_ = s.Close()
		}
	}()

	tools, err := o.listTools(ctx, o.mcpServers)
	if err != nil {
		return nil, fmt.Errorf("listing tools: %w", err)
	}

	messages := []api.Message{
		defaultSystemMessage,
		{Role: "user", Content: string(request.Payload)},
	}

	for i := range toolUsageLimit {
		final := i == toolUsageLimit-1
		falsePtr := false
		request := &api.ChatRequest{
			Model:    o.model,
			Messages: messages,
			Stream:   &falsePtr,
			Format:   reviewSchema,
		}

		if !final {
			request.Tools = tools
		}

		var response api.ChatResponse
		err := o.ollamaClient.Chat(ctx, request, func(cr api.ChatResponse) error {
			response = cr
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("chat request: %w", err)
		}

		if len(response.Message.ToolCalls) == 0 {
			final = true
		}

		if final {
			var review ollamaReview
			if err := json.Unmarshal([]byte(response.Message.Content), &review); err != nil {
				return nil, fmt.Errorf("parsing model output %q: %w", response.Message.Content, err)
			}

			reviewDto := moderation.NewModerationResponse(review.ReportSummary, review.ReviewSummary, review.Status)
			return reviewDto, nil
		}

		for _, toolCall := range response.Message.ToolCalls {
			response := o.callTool(ctx, toolCall)
			messages = append(messages, response)
		}
	}

	return nil, fmt.Errorf("tool calls were made but no final review was returned after %d iterations", toolUsageLimit)
}

func (o *OllamaModerator) listTools(ctx context.Context, mcpServers []ai.McpServerDto) ([]api.Tool, error) {
	tools := make([]api.Tool, 0)
	for _, mcpServer := range mcpServers {
		mcpClient := mcp.NewClient(&mcp.Implementation{Name: "moderation-api", Version: "0.0.0-alpha"}, nil)
		transport := &mcp.StreamableClientTransport{Endpoint: mcpServer.URL}
		session, err := mcpClient.Connect(ctx, transport, nil)
		if err != nil {
			return nil, err
		}
		o.openedSessions[mcpServer.Id] = session

		result, err := session.ListTools(ctx, &mcp.ListToolsParams{})
		if err != nil {
			return nil, err
		}

		tools = append(tools, toOllamaTools(mcpServer.Id, result.Tools)...)
	}
	return tools, nil
}

func toOllamaTools(serverID uuid.UUID, tools []*mcp.Tool) []api.Tool {
	out := make([]api.Tool, 0, len(tools))
	for _, t := range tools {
		schemaBytes, _ := json.Marshal(t.InputSchema)
		var params api.ToolFunctionParameters
		json.Unmarshal(schemaBytes, &params)

		out = append(out, api.Tool{
			Type: "function",
			Function: api.ToolFunction{
				Name:        fmt.Sprintf("%s__%s", serverID.String(), t.Name),
				Description: t.Description,
				Parameters:  params,
			},
		})
	}
	return out
}

func (o *OllamaModerator) callTool(ctx context.Context, toolCall api.ToolCall) api.Message {
	parts := strings.SplitN(toolCall.Function.Name, "__", 2)
	if len(parts) != 2 {
		return api.Message{
			Role:    "tool",
			Content: fmt.Sprintf("Invalid tool name format: %s", toolCall.Function.Name),
		}
	}

	serverID, err := uuid.Parse(parts[0])
	if err != nil {
		return api.Message{
			Role:    "tool",
			Content: fmt.Sprintf("Invalid server ID in tool name: %s", parts[0]),
		}
	}

	realName := parts[1]

	session, ok := o.openedSessions[serverID]
	if !ok {
		return api.Message{
			Role:    "tool",
			Content: fmt.Sprintf("No session found for server ID: %s", serverID),
		}
	}

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      realName,
		Arguments: toolCall.Function.Arguments,
	})
	content := ""
	if err != nil {
		content = fmt.Sprintf(`{"error": "tool call failed: %s"}`, err.Error())
	} else {
		contentBytes, _ := json.Marshal(result)
		content = string(contentBytes)
	}

	return api.Message{Role: "tool", Content: content}
}
