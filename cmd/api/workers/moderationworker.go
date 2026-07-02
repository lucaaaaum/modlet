package workers

import (
	"context"
	"encoding/json"
	"fmt"
	"modlet/ent"
	"modlet/ent/review"
	"strings"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ollama/ollama/api"
	"github.com/riverqueue/river"
)

type ModerationArgs struct {
	ReportId uuid.UUID `json:"report_id" binding:"required"`
}

func (ModerationArgs) Kind() string {
	return "moderation"
}

type ModerationWorker struct {
	ollama         api.Client
	client         *ent.Client
	openedSessions map[uuid.UUID]*mcp.ClientSession
	river.WorkerDefaults[ModerationArgs]
}

func NewModerationWorker(client *ent.Client) *ModerationWorker {
	return &ModerationWorker{
		client: client,
	}
}

func (w *ModerationWorker) Work(ctx context.Context, job *river.Job[ModerationArgs]) error {
	report := w.client.Report.GetX(ctx, job.Args.ReportId)

	reviewSchema := json.RawMessage(`{
	  "type": "object",
	  "properties": {
		"report_summary": {"type": "string"},
		"review_summary": {"type": "string"},
		"status": {"type": "string", "enum": ["positive", "negative", "inconclusive"]}
	  },
	  "required": ["report_summary", "review_summary", "status"]
	}`)

	tools := make([]api.Tool, 0)
	for _, mcpServer := range report.Edges.McpServers {
		mcpClient := mcp.NewClient(&mcp.Implementation{Name: "moderation-api", Version: "0.0.0-alpha"}, nil)
		transport := &mcp.StreamableClientTransport{Endpoint: mcpServer.URL}
		session, err := mcpClient.Connect(ctx, transport, nil)
		if err != nil {
			return err
		}

		w.openedSessions[mcpServer.ID] = session

		result, err := session.ListTools(ctx, &mcp.ListToolsParams{})
		if err != nil {
			return err
		}

		tools = append(tools, toOllamaTools(result.Tools)...)
	}

	messages := []api.Message{
		{Role: "system", Content: "You are a content moderation assistant. You will be given a report and you will provide a summary of the report, a review of the report, and a status of the report. If you find the report to be a correct report, you will return a status of 'positive'. If you find the report to be an incorrect report, you will return a status of 'negative'. If you are unsure about the report, you will return a status of 'inconclusive'. If you need more information to make a decision, you will access the necessary tools to improve your certainty."},
		{Role: "user", Content: string(report.Payload)},
	}

	for i := 0; i < 10; i++ {
		final := i == 9

		request := &api.ChatRequest{
			Model:    "gemma4",
			Messages: messages,
		}

		if final {
			request.Format = reviewSchema
		} else {
			request.Tools = tools
		}

		var response api.ChatResponse
		err := w.ollama.Chat(ctx, request, func(cr api.ChatResponse) error {
			response = cr
			return nil
		})

		if err != nil {
			return err
		}

		messages = append(messages, response.Message)

		if len(response.Message.ToolCalls) == 0 {
			var review ollamaReview
			err := json.Unmarshal([]byte(response.Message.Content), &review)
			if err != nil {
				return err
			}
			reviewEntity := w.client.Review.Create().
				SetReportID(report.ID).
				SetReportSummary(review.ReportSummary).
				SetReviewSummary(review.ReviewSummary).
				SetStatus(review.Status).
				SaveX(ctx)
			report.Update().SetReviewID(reviewEntity.ID).SaveX(ctx)
			return nil
		}

		for _, tc := range response.Message.ToolCalls {
			session, ok := w.openedSessions[report.Edges.McpServers[0].ID]
			if !ok {
				messages = append(messages, api.Message{
					Role:    "tool",
					Content: fmt.Sprintf(`{"error": "unknown tool %s"}`, tc.Function.Name),
				})
				continue
			}

			// strip server-id prefix before calling MCP
			realName := strings.SplitN(tc.Function.Name, "__", 2)[1]

			result, err := session.CallTool(ctx, &mcp.CallToolParams{
				Name:      realName,
				Arguments: tc.Function.Arguments,
			})
			content := ""
			if err != nil {
				content = fmt.Sprintf(`{"error": %q}`, err.Error())
			} else {
				b, _ := json.Marshal(result.Content)
				content = string(b)
			}

			messages = append(messages, api.Message{Role: "tool", Content: content})
		}
	}

	return nil
}

func toOllamaTools(tools []*mcp.Tool) []api.Tool {
	out := make([]api.Tool, 0, len(tools))
	for _, t := range tools {
		schemaBytes, _ := json.Marshal(t.InputSchema)
		var params api.ToolFunctionParameters
		json.Unmarshal(schemaBytes, &params)

		out = append(out, api.Tool{
			Type: "function",
			Function: api.ToolFunction{
				Name:        t.Name,
				Description: t.Description,
				Parameters:  params,
			},
		})
	}
	return out
}

type ollamaReview struct {
	ReportSummary string        `json:"report_summary"`
	ReviewSummary string        `json:"review_summary"`
	Status        review.Status `json:"status"`
}
