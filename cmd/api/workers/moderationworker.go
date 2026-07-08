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
	ollama api.Client
	client *ent.Client
	river.WorkerDefaults[ModerationArgs]
}

func NewModerationWorker(ollama api.Client, client *ent.Client) *ModerationWorker {
	return &ModerationWorker{
		ollama: ollama,
		client: client,
	}
}

func (w *ModerationWorker) Work(ctx context.Context, job *river.Job[ModerationArgs]) error {
	fmt.Printf("starting job %v with args: %+v\n", job.ID, job.Args)

	// local, per-job map — not shared across concurrent Work() calls
	openedSessions := make(map[uuid.UUID]*mcp.ClientSession)
	defer func() {
		for _, s := range openedSessions {
			_ = s.Close()
		}
	}()

	report, err := w.client.Report.Get(ctx, job.Args.ReportId)
	if err != nil {
		return fmt.Errorf("loading report %s: %w", job.Args.ReportId, err)
	}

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
			return fmt.Errorf("connecting to mcp server %s: %w", mcpServer.ID, err)
		}

		openedSessions[mcpServer.ID] = session

		result, err := session.ListTools(ctx, &mcp.ListToolsParams{})
		if err != nil {
			return fmt.Errorf("listing tools for mcp server %s: %w", mcpServer.ID, err)
		}

		// prefix each tool name with its owning server's ID so we can route
		// tool calls back to the right session later
		tools = append(tools, toOllamaTools(mcpServer.ID, result.Tools)...)
	}

	messages := []api.Message{
		{Role: "system", Content: "You are a content moderation assistant. You will be given a report and you will provide a summary of the report, a review of the report, and a status of the report. If you find the report to be a correct report, you will return a status of 'positive'. If you find the report to be an incorrect report, you will return a status of 'negative'. If you are unsure about the report, you will return a status of 'inconclusive'. If you need more information to make a decision, you will access the necessary tools to improve your certainty."},
		{Role: "user", Content: string(report.Payload)},
	}

	for i := range 1 {
		println("Moderation iteration", i+1)
		final := true

		falsePtr := false
		request := &api.ChatRequest{
			Model:    "gemma4",
			Messages: messages,
			Stream:   &falsePtr,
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
			return fmt.Errorf("ollama chat: %w", err)
		}

		messages = append(messages, response.Message)

		if len(response.Message.ToolCalls) == 0 {
			var review ollamaReview
			if err := json.Unmarshal([]byte(response.Message.Content), &review); err != nil {
				return fmt.Errorf("parsing model output %q: %w", response.Message.Content, err)
			}

			reviewEntity, err := w.client.Review.Create().
				SetReportID(report.ID).
				SetReportSummary(review.ReportSummary).
				SetReviewSummary(review.ReviewSummary).
				SetStatus(review.Status).
				Save(ctx)
			if err != nil {
				return fmt.Errorf("saving review for report %s: %w", report.ID, err)
			}

			if _, err := report.Update().SetReviewID(reviewEntity.ID).Save(ctx); err != nil {
				return fmt.Errorf("linking review %s to report %s: %w", reviewEntity.ID, report.ID, err)
			}

			return nil
		}

		for _, tc := range response.Message.ToolCalls {
			// tool name is "<serverID>__<realToolName>" — route to that server's session
			parts := strings.SplitN(tc.Function.Name, "__", 2)
			if len(parts) != 2 {
				messages = append(messages, api.Message{
					Role:    "tool",
					Content: fmt.Sprintf(`{"error": "malformed tool name %s"}`, tc.Function.Name),
				})
				continue
			}

			serverID, err := uuid.Parse(parts[0])
			if err != nil {
				messages = append(messages, api.Message{
					Role:    "tool",
					Content: fmt.Sprintf(`{"error": "invalid server id in tool name %s"}`, tc.Function.Name),
				})
				continue
			}
			realName := parts[1]

			session, ok := openedSessions[serverID]
			if !ok {
				messages = append(messages, api.Message{
					Role:    "tool",
					Content: fmt.Sprintf(`{"error": "unknown tool %s"}`, tc.Function.Name),
				})
				continue
			}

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

type ollamaReview struct {
	ReportSummary string        `json:"report_summary"`
	ReviewSummary string        `json:"review_summary"`
	Status        review.Status `json:"status"`
}
