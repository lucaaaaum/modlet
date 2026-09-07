package fantasy

import (
	"context"
	"encoding/json"
	"fmt"
	"modlet/ent/review"
	"modlet/internal/application/ai"
	"modlet/internal/domain/moderation"

	"charm.land/fantasy"
	"charm.land/fantasy/providers/openrouter"
	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type FantasyModerator struct {
	model           string
	credentials     string
	mcpServers      []ai.McpServerDto
	openConnections map[uuid.UUID]*mcp.ClientSession
}

func NewFantasyModerator(model string, credentials string, mcpServers []ai.McpServerDto) *FantasyModerator {
	return &FantasyModerator{
		credentials:     credentials,
		model:           model,
		mcpServers:      mcpServers,
		openConnections: make(map[uuid.UUID]*mcp.ClientSession),
	}
}

var defaultSystemMessage = "You are a content moderation assistant. You will be given a report and you will provide a summary of the report, a review of the report, and a status of the report. If you find the report to be a correct report, you will return a status of 'positive'. If you find the report to be an incorrect report, you will return a status of 'negative'. If you are unsure about the report, you will return a status of 'inconclusive'. If you need more information to make a decision, you will access the necessary tools to improve your certainty."

func (f FantasyModerator) Moderate(ctx context.Context, request moderation.ModerationRequest) (*moderation.ModerationResponse, error) {
	provider, err := openrouter.New(openrouter.WithAPIKey(f.credentials))
	if err != nil {
		return nil, err
	}

	model, err := provider.LanguageModel(ctx, f.model)
	if err != nil {
		return nil, err
	}

	mcpClient := mcp.NewClient(&mcp.Implementation{Name: "modlet", Version: "1.0.0"}, nil)

	tools := make([]fantasy.AgentTool, 0)
	for _, mcpServer := range f.mcpServers {
		transport := &mcp.StreamableClientTransport{Endpoint: mcpServer.URL}
		session, err := mcpClient.Connect(ctx, transport, nil)
		if err != nil {
			return nil, err
		}
		f.openConnections[mcpServer.Id] = session

		result, err := session.ListTools(ctx, &mcp.ListToolsParams{})
		if err != nil {
			return nil, err
		}

		for _, tool := range result.Tools {
			tools = append(tools, newMCPAgentTool(session, tool))
		}
	}

	agent := fantasy.NewAgent(model, fantasy.WithSystemPrompt(defaultSystemMessage), fantasy.WithTools(tools...))

	messages := []fantasy.Message{
		fantasy.NewUserMessage(string(request.Payload)),
	}

	result, err := agent.Generate(ctx, fantasy.AgentCall{
		Messages: messages,
		StopWhen: []fantasy.StopCondition{fantasy.StepCountIs(10)},
	})
	if err != nil {
		return nil, err
	}

	transcript := []fantasy.Message{fantasy.NewSystemMessage(defaultSystemMessage)}
	transcript = append(transcript, messages...)
	for _, step := range result.Steps {
		transcript = append(transcript, step.Messages...)
	}
	transcript = append(transcript, fantasy.NewUserMessage(
		"Based on the above, provide your final report summary, review summary, and status.",
	))

	verdictSchema := fantasy.Schema{
		Type: "object",
		Properties: map[string]*fantasy.Schema{
			"report_summary": {
				Type:        "string",
				Description: "A concise summary of the report being moderated.",
			},
			"review_summary": {
				Type:        "string",
				Description: "A summary of the review and the reasoning behind the status.",
			},
			"status": {
				Type:        "string",
				Description: "The moderation verdict for the report.",
				Enum: []any{
					string(review.StatusPositive),
					string(review.StatusNegative),
					string(review.StatusInconclusive),
				},
			},
		},
		Required: []string{"report_summary", "review_summary", "status"},
	}

	objectResponse, err := model.GenerateObject(ctx, fantasy.ObjectCall{
		Prompt:            fantasy.Prompt(transcript),
		Schema:            verdictSchema,
		SchemaName:        "moderation_verdict",
		SchemaDescription: "The final moderation verdict for the report.",
	})
	if err != nil {
		return nil, err
	}

	var verdict struct {
		ReportSummary string `json:"report_summary"`
		ReviewSummary string `json:"review_summary"`
		Status        string `json:"status"`
	}
	objectBytes, err := json.Marshal(objectResponse.Object)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(objectBytes, &verdict); err != nil {
		return nil, err
	}

	status := review.Status(verdict.Status)
	if err := review.StatusValidator(status); err != nil {
		return nil, fmt.Errorf("moderation model returned invalid status %q: %w", verdict.Status, err)
	}

	return moderation.NewModerationResponse(verdict.ReportSummary, verdict.ReviewSummary, status), nil
}
