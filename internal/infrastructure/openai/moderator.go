package openai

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

	openaisdk "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/shared"
)

type OpenAIModerator struct {
	openaiClient   openaisdk.Client
	model          string
	mcpServers     []ai.McpServerDto
	openedSessions map[uuid.UUID]*mcp.ClientSession
}

func NewOpenAIModerator(client openaisdk.Client, model string) *OpenAIModerator {
	return &OpenAIModerator{
		openaiClient:   client,
		model:          model,
		openedSessions: make(map[uuid.UUID]*mcp.ClientSession),
	}
}

type openaiReview struct {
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
  "required": ["report_summary", "review_summary", "status"],
  "additionalProperties": false
}`)

var defaultSystemMessage = "You are a content moderation assistant. You will be given a report and you will provide a summary of the report, a review of the report, and a status of the report. If you find the report to be a correct report, you will return a status of 'positive'. If you find the report to be an incorrect report, you will return a status of 'negative'. If you are unsure about the report, you will return a status of 'inconclusive'. If you need more information to make a decision, you will access the necessary tools to improve your certainty."

const toolUsageLimit = 10

func (o OpenAIModerator) Moderate(ctx context.Context, request moderation.ModerationRequest) (*moderation.ModerationResponse, error) {
	defer func() {
		for _, s := range o.openedSessions {
			_ = s.Close()
		}
	}()

	tools, err := o.listTools(ctx, o.mcpServers)
	if err != nil {
		return nil, fmt.Errorf("listing tools: %w", err)
	}

	messages := []openaisdk.ChatCompletionMessageParamUnion{
		openaisdk.SystemMessage(defaultSystemMessage),
		openaisdk.UserMessage(string(request.Payload)),
	}

	responseFormat := openaisdk.ChatCompletionNewParamsResponseFormatUnion{
		OfJSONSchema: &shared.ResponseFormatJSONSchemaParam{
			JSONSchema: shared.ResponseFormatJSONSchemaJSONSchemaParam{
				Name:   "moderation_review",
				Schema: reviewSchema,
				Strict: openaisdk.Bool(true),
			},
		},
	}

	for i := range toolUsageLimit {
		final := i == toolUsageLimit-1

		params := openaisdk.ChatCompletionNewParams{
			Model:          o.model,
			Messages:       messages,
			ResponseFormat: responseFormat,
		}
		if !final {
			params.Tools = tools
		}

		completion, err := o.openaiClient.Chat.Completions.New(ctx, params)
		if err != nil {
			return nil, fmt.Errorf("chat request: %w", err)
		}

		msg := completion.Choices[0].Message

		if len(msg.ToolCalls) == 0 {
			final = true
		}

		if final {
			var parsed openaiReview
			if err := json.Unmarshal([]byte(msg.Content), &parsed); err != nil {
				return nil, fmt.Errorf("parsing model output %q: %w", msg.Content, err)
			}

			reviewDto := moderation.NewModerationResponse(parsed.ReportSummary, parsed.ReviewSummary, parsed.Status)
			return reviewDto, nil
		}

		messages = append(messages, msg.ToParam())

		for _, toolCall := range msg.ToolCalls {
			messages = append(messages, o.callTool(ctx, toolCall))
		}
	}

	return nil, fmt.Errorf("tool calls were made but no final review was returned after %d iterations", toolUsageLimit)
}

func (o *OpenAIModerator) listTools(ctx context.Context, mcpServers []ai.McpServerDto) ([]openaisdk.ChatCompletionToolUnionParam, error) {
	tools := make([]openaisdk.ChatCompletionToolUnionParam, 0)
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

		tools = append(tools, toOpenAITools(mcpServer.Id, result.Tools)...)
	}
	return tools, nil
}

func toOpenAITools(serverID uuid.UUID, tools []*mcp.Tool) []openaisdk.ChatCompletionToolUnionParam {
	out := make([]openaisdk.ChatCompletionToolUnionParam, 0, len(tools))
	for _, t := range tools {
		schemaBytes, _ := json.Marshal(t.InputSchema)
		var params openaisdk.FunctionParameters
		json.Unmarshal(schemaBytes, &params)

		out = append(out, openaisdk.ChatCompletionFunctionTool(shared.FunctionDefinitionParam{
			Name:        fmt.Sprintf("%s__%s", serverID.String(), t.Name),
			Description: openaisdk.String(t.Description),
			Parameters:  params,
		}))
	}
	return out
}

func (o *OpenAIModerator) callTool(ctx context.Context, toolCall openaisdk.ChatCompletionMessageToolCallUnion) openaisdk.ChatCompletionMessageParamUnion {
	parts := strings.SplitN(toolCall.Function.Name, "__", 2)
	if len(parts) != 2 {
		return openaisdk.ToolMessage(fmt.Sprintf("Invalid tool name format: %s", toolCall.Function.Name), toolCall.ID)
	}

	serverID, err := uuid.Parse(parts[0])
	if err != nil {
		return openaisdk.ToolMessage(fmt.Sprintf("Invalid server ID in tool name: %s", parts[0]), toolCall.ID)
	}

	realName := parts[1]

	session, ok := o.openedSessions[serverID]
	if !ok {
		return openaisdk.ToolMessage(fmt.Sprintf("No session found for server ID: %s", serverID), toolCall.ID)
	}

	var args map[string]any
	if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args); err != nil {
		return openaisdk.ToolMessage(fmt.Sprintf(`{"error": "invalid tool arguments: %s"}`, err.Error()), toolCall.ID)
	}

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      realName,
		Arguments: args,
	})
	content := ""
	if err != nil {
		content = fmt.Sprintf(`{"error": "tool call failed: %s"}`, err.Error())
	} else {
		contentBytes, _ := json.Marshal(result)
		content = string(contentBytes)
	}

	return openaisdk.ToolMessage(content, toolCall.ID)
}
