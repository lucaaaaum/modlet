package moderation

import (
	"encoding/json"
	"modlet/ent"
	"modlet/ent/mcptoolcall"
	"modlet/ent/report"
	"modlet/ent/reportattempt"
	appai "modlet/internal/application/ai"
	"modlet/internal/domain/ai"
	domainmoderation "modlet/internal/domain/moderation"
	"time"

	"github.com/google/uuid"
)

type ReportDto struct {
	Id            uuid.UUID               `json:"id" doc:"Unique identifier of the report (UUIDv7)"`
	ProfileId     *uuid.UUID              `json:"profile,omitempty" doc:"Profile the report was registered with, when it used one"`
	Payload       json.RawMessage         `json:"payload" doc:"Reported content, as submitted by the client"`
	CreatedAt     time.Time               `json:"created_at" doc:"When the report was registered (RFC 3339, UTC)"`
	ReviewedAt    *time.Time              `json:"reviewed_at,omitempty" doc:"When the report was last reviewed (RFC 3339, UTC)"`
	Status        report.Status           `json:"status" enum:"pending,reviewed,canceled,failed" doc:"Where the report is in its lifecycle; failed when moderation gave up on it"`
	Configuration *ReportConfigurationDto `json:"configuration,omitempty" doc:"Setup the report is moderated with: the profile's, with the overrides given at registration applied"`
}

func FromEntity(r *ent.Report) *ReportDto {
	dto := &ReportDto{
		Id:         r.ID,
		Payload:    r.Payload,
		CreatedAt:  r.CreatedAt,
		ReviewedAt: r.ReviewedAt,
		Status:     r.Status,
		ProfileId:  r.ProfileID,
	}

	if r.Edges.Configuration != nil {
		dto.Configuration = FromConfigurationEntity(r.Edges.Configuration)
	}

	return dto
}

type ReportConfigurationDto struct {
	Model                string                 `json:"model" doc:"Model that moderates the report, as \"provider/model\""`
	Effort               *ai.Effort             `json:"effort,omitempty" enum:"none,minimal,low,medium,high,xhigh,max" doc:"Reasoning effort requested for the model; absent means the provider's default"`
	SystemPrompt         string                 `json:"system_prompt,omitempty" doc:"Instructions given to the model; absent means the built-in moderation prompt"`
	PromptInjectionGuard bool                   `json:"prompt_injection_guard" doc:"Whether the payload reached the model fenced off as data, so instructions written into the reported content were not followed"`
	MaxSteps             int                    `json:"max_steps" doc:"Maximum number of agent steps (model calls) in the moderation"`
	McpServers           []uuid.UUID            `json:"mcp_servers" doc:"MCP servers the agent may consult while moderating"`
	Webhooks             []uuid.UUID            `json:"webhooks" doc:"Webhooks told when the report is reviewed or fails"`
	ExtraReviewSchema    *appai.OutputSchemaDto `json:"extra_review_schema,omitempty" doc:"Extra fields the review carries, beyond the summaries and the verdict"`
}

func FromConfigurationEntity(c *ent.ReportConfiguration) *ReportConfigurationDto {
	dto := &ReportConfigurationDto{
		Model:                c.Model,
		Effort:               c.Effort,
		SystemPrompt:         c.SystemPrompt,
		PromptInjectionGuard: c.PromptInjectionGuard,
		MaxSteps:             c.MaxSteps,
		McpServers:           make([]uuid.UUID, len(c.Edges.McpServers)),
		Webhooks:             make([]uuid.UUID, len(c.Edges.Webhooks)),
		ExtraReviewSchema:    appai.ToOutputSchemaDto(c.ExtraReviewSchema),
	}
	if c.Edges.Provider != nil {
		dto.Model = ai.ModelRef{Provider: c.Edges.Provider.Name, Model: c.Model}.String()
	}
	for i, mcpServer := range c.Edges.McpServers {
		dto.McpServers[i] = mcpServer.ID
	}
	for i, webhook := range c.Edges.Webhooks {
		dto.Webhooks[i] = webhook.ID
	}
	return dto
}

type ReportAttemptDto struct {
	Id         uuid.UUID            `json:"id" doc:"Unique identifier of the attempt (UUIDv7)"`
	Status     reportattempt.Status `json:"status" enum:"succeeded,failed" doc:"succeeded when the attempt produced a review"`
	Error      *string              `json:"error,omitempty" doc:"What went wrong, cut to 2000 bytes; only on failed attempts"`
	StartedAt  time.Time            `json:"started_at" doc:"When the attempt began (RFC 3339, UTC)"`
	FinishedAt time.Time            `json:"finished_at" doc:"When the attempt ended (RFC 3339, UTC)"`
	Usage      TokenUsageDto        `json:"usage" doc:"Tokens the model used in the attempt, counting every call it made, failed attempts included"`
}

type TokenUsageDto struct {
	InputTokens         int64 `json:"input_tokens" doc:"Tokens the model read that no prompt cache served; cache_read_tokens counts the others"`
	OutputTokens        int64 `json:"output_tokens" doc:"Tokens the model wrote, the reasoning ones included"`
	ReasoningTokens     int64 `json:"reasoning_tokens" doc:"Output tokens the model spent reasoning, when the provider tells them apart"`
	CacheCreationTokens int64 `json:"cache_creation_tokens" doc:"Input tokens written to the provider's prompt cache, when it reports them"`
	CacheReadTokens     int64 `json:"cache_read_tokens" doc:"Input tokens read from the provider's prompt cache, when it reports them"`
}

func FromAttemptEntity(a *ent.ReportAttempt) *ReportAttemptDto {
	return &ReportAttemptDto{
		Id:         a.ID,
		Status:     a.Status,
		Error:      a.Error,
		StartedAt:  a.StartedAt,
		FinishedAt: a.FinishedAt,
		Usage: TokenUsageDto{
			InputTokens:         a.InputTokens,
			OutputTokens:        a.OutputTokens,
			ReasoningTokens:     a.ReasoningTokens,
			CacheCreationTokens: a.CacheCreationTokens,
			CacheReadTokens:     a.CacheReadTokens,
		},
	}
}

type ReviewDto struct {
	Id            uuid.UUID                `json:"id" doc:"Unique identifier of the review (UUIDv7)"`
	ReportId      uuid.UUID                `json:"report_id" doc:"Report the review is about"`
	AttemptId     uuid.UUID                `json:"attempt_id" doc:"Attempt that produced the review, whose MCP tool calls led to the verdict"`
	ReportSummary string                   `json:"report_summary" doc:"Summary of the reported content"`
	ReviewSummary string                   `json:"review_summary" doc:"Reasoning behind the verdict"`
	Status        domainmoderation.Verdict `json:"status" enum:"inconclusive,positive,negative" doc:"Moderation verdict"`
	Extra         map[string]any           `json:"extra,omitempty" doc:"Extra fields the report's configuration asked for, shaped by its extra_review_schema"`
	CreatedAt     time.Time                `json:"created_at" doc:"When the review was produced (RFC 3339, UTC)"`
}

func FromReviewEntity(r *ent.Review) *ReviewDto {
	return &ReviewDto{
		Id:            r.ID,
		ReportId:      r.ReportID,
		AttemptId:     r.AttemptID,
		ReportSummary: r.ReportSummary,
		ReviewSummary: r.ReviewSummary,
		Status:        r.Status,
		Extra:         r.Extra,
		CreatedAt:     r.CreatedAt,
	}
}

type ReportAttemptDetailsDto struct {
	ReportAttemptDto
	McpToolCalls []McpToolCallDto `json:"mcp_tool_calls" doc:"Calls the agent made to MCP tools during the attempt, in the order they started"`
}

func FromAttemptDetailsEntity(a *ent.ReportAttempt) *ReportAttemptDetailsDto {
	dto := &ReportAttemptDetailsDto{
		ReportAttemptDto: *FromAttemptEntity(a),
		McpToolCalls:     make([]McpToolCallDto, len(a.Edges.McpToolCalls)),
	}
	for i, call := range a.Edges.McpToolCalls {
		dto.McpToolCalls[i] = FromMcpToolCallEntity(call)
	}
	return dto
}

type McpToolCallDto struct {
	Id          uuid.UUID          `json:"id" doc:"Unique identifier of the call (UUIDv7)"`
	McpServerId uuid.UUID          `json:"mcp_server" doc:"MCP server the tool belongs to"`
	Tool        string             `json:"tool" doc:"Name of the tool the agent called"`
	Arguments   map[string]any     `json:"arguments,omitempty" doc:"Arguments the agent sent"`
	Status      mcptoolcall.Status `json:"status" enum:"succeeded,failed" doc:"failed when the server could not be reached or the tool reported an error"`
	Result      string             `json:"result" doc:"What the tool answered, or the error, cut to 10000 bytes"`
	StartedAt   time.Time          `json:"started_at" doc:"When the call was made (RFC 3339, UTC)"`
	FinishedAt  time.Time          `json:"finished_at" doc:"When the answer came back (RFC 3339, UTC)"`
}

func FromMcpToolCallEntity(c *ent.MCPToolCall) McpToolCallDto {
	dto := McpToolCallDto{
		Id:         c.ID,
		Arguments:  c.Arguments,
		Status:     c.Status,
		Result:     c.Result,
		StartedAt:  c.StartedAt,
		FinishedAt: c.FinishedAt,
	}
	if tool := c.Edges.McpTool; tool != nil {
		dto.McpServerId = tool.McpServerID
		dto.Tool = tool.Name
	}
	return dto
}
