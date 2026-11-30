package moderation

import (
	"encoding/json"
	"modlet/ent"
	"modlet/ent/report"
	"modlet/ent/reportfailure"
	appai "modlet/internal/application/ai"
	"modlet/internal/domain/ai"
	domainmoderation "modlet/internal/domain/moderation"
	"time"

	"github.com/google/uuid"
)

type ReportDto struct {
	Id            uuid.UUID               `json:"id" doc:"Unique identifier of the report (UUIDv7)"`
	ProfileId     *uuid.UUID              `json:"profile,omitempty" doc:"Profile the report was registered with, when it used one"`
	Category      string                  `json:"category,omitempty" doc:"Name of the report's category, when it has one"`
	Severity      report.Severity         `json:"severity" enum:"low,medium,high,extreme" doc:"How severe the reported content is"`
	Payload       json.RawMessage         `json:"payload" doc:"Reported content, as submitted by the client"`
	CreatedAt     time.Time               `json:"created_at" doc:"When the report was registered (RFC 3339, UTC)"`
	ReviewedAt    *time.Time              `json:"reviewed_at,omitempty" doc:"When the report was last reviewed (RFC 3339, UTC)"`
	ResolvedAt    *time.Time              `json:"resolved_at,omitempty" doc:"When the report was resolved (RFC 3339, UTC)"`
	Status        report.Status           `json:"status" enum:"pending,reviewed,resolved,canceled,failed" doc:"Where the report is in its lifecycle; failed when moderation gave up on it"`
	Configuration *ReportConfigurationDto `json:"configuration,omitempty" doc:"Setup the report is moderated with: the profile's, with the overrides given at registration applied"`
	Failures      []ReportFailureDto      `json:"failures" doc:"Why moderation attempts failed, oldest first, kept as history even once the report is reviewed"`
}

func FromEntity(r *ent.Report) *ReportDto {
	category := r.Edges.Category
	categoryName := ""

	if category != nil {
		categoryName = category.Name
	}

	dto := &ReportDto{
		Id:         r.ID,
		Category:   categoryName,
		Severity:   r.Severity,
		Payload:    r.Payload,
		CreatedAt:  r.CreatedAt,
		ReviewedAt: r.ReviewedAt,
		ResolvedAt: r.ResolvedAt,
		Status:     r.Status,
		ProfileId:  r.ProfileID,
	}

	if r.Edges.Configuration != nil {
		dto.Configuration = FromConfigurationEntity(r.Edges.Configuration)
	}
	dto.Failures = make([]ReportFailureDto, len(r.Edges.Failures))
	for i, failure := range r.Edges.Failures {
		dto.Failures[i] = FromFailureEntity(failure)
	}

	return dto
}

type ReportConfigurationDto struct {
	Model             string                 `json:"model" doc:"Model that moderates the report, as \"provider/model\""`
	Effort            *ai.Effort             `json:"effort,omitempty" enum:"none,minimal,low,medium,high,xhigh,max" doc:"Reasoning effort requested for the model; absent means the provider's default"`
	SystemPrompt      string                 `json:"system_prompt,omitempty" doc:"Instructions given to the model; absent means the built-in moderation prompt"`
	MaxSteps          int                    `json:"max_steps" doc:"Maximum number of agent steps (model calls) in the moderation"`
	McpServers        []uuid.UUID            `json:"mcp_servers" doc:"MCP servers the agent may consult while moderating"`
	ExtraReviewSchema *appai.OutputSchemaDto `json:"extra_review_schema,omitempty" doc:"Extra fields the review carries, beyond the summaries and the verdict"`
}

func FromConfigurationEntity(c *ent.ReportConfiguration) *ReportConfigurationDto {
	dto := &ReportConfigurationDto{
		Model:             c.Model,
		Effort:            c.Effort,
		SystemPrompt:      c.SystemPrompt,
		MaxSteps:          c.MaxSteps,
		McpServers:        make([]uuid.UUID, len(c.Edges.McpServers)),
		ExtraReviewSchema: appai.ToOutputSchemaDto(c.ExtraReviewSchema),
	}
	if c.Edges.Provider != nil {
		dto.Model = ai.ModelRef{Provider: c.Edges.Provider.Name, Model: c.Model}.String()
	}
	for i, mcpServer := range c.Edges.McpServers {
		dto.McpServers[i] = mcpServer.ID
	}
	return dto
}

type ReportFailureDto struct {
	Kind        reportfailure.Kind `json:"kind" enum:"attempt,final" doc:"attempt when one try failed and moderation goes on; final when moderation gave up and the report failed"`
	Description string             `json:"description" doc:"What went wrong, cut to 2000 bytes"`
	CreatedAt   time.Time          `json:"created_at" doc:"When the failure happened (RFC 3339, UTC)"`
}

func FromFailureEntity(f *ent.ReportFailure) ReportFailureDto {
	return ReportFailureDto{Kind: f.Kind, Description: f.Description, CreatedAt: f.CreatedAt}
}

type ReviewDto struct {
	Id            uuid.UUID                `json:"id" doc:"Unique identifier of the review (UUIDv7)"`
	ReportId      uuid.UUID                `json:"report_id" doc:"Report the review is about"`
	ReportSummary string                   `json:"report_summary" doc:"Summary of the reported content"`
	ReviewSummary string                   `json:"review_summary" doc:"Reasoning behind the verdict"`
	Status        domainmoderation.Verdict `json:"status" enum:"inconclusive,positive,negative" doc:"Moderation verdict"`
	Extra         map[string]any           `json:"extra,omitempty" doc:"Extra fields the report's configuration asked for, shaped by its extra_review_schema"`
	CreatedAt     time.Time                `json:"created_at" doc:"When the review was produced (RFC 3339, UTC)"`
}

func FromReviewEntity(r *ent.Review) *ReviewDto {
	dto := &ReviewDto{
		Id:            r.ID,
		ReportSummary: r.ReportSummary,
		ReviewSummary: r.ReviewSummary,
		Status:        r.Status,
		Extra:         r.Extra,
		CreatedAt:     r.CreatedAt,
	}

	if r.Edges.Report != nil {
		dto.ReportId = r.Edges.Report.ID
	}

	return dto
}
