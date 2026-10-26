package moderation

import (
	"encoding/json"
	"modlet/ent"
	"modlet/ent/report"
	"modlet/ent/review"
	"modlet/internal/domain/ai"
	"time"

	"github.com/google/uuid"
)

type ReportDto struct {
	Id         uuid.UUID       `json:"id" doc:"Unique identifier of the report (UUIDv7)"`
	Model      string          `json:"model" doc:"Model that moderates the report, as \"provider/model\""`
	Effort     *ai.Effort      `json:"effort,omitempty" enum:"none,minimal,low,medium,high,xhigh,max" doc:"Reasoning effort requested for the model; absent means the provider's default"`
	Profile    string          `json:"profile,omitempty" doc:"Name of the profile the report was registered with, when it used one"`
	Category   string          `json:"category,omitempty" doc:"Name of the report's category, when it has one"`
	Severity   report.Severity `json:"severity" enum:"low,medium,high,extreme" doc:"How severe the reported content is"`
	Payload    json.RawMessage `json:"payload" doc:"Reported content, as submitted by the client"`
	CreatedAt  time.Time       `json:"created_at" doc:"When the report was registered (RFC 3339, UTC)"`
	ReviewedAt *time.Time      `json:"reviewed_at,omitempty" doc:"When the report was last reviewed (RFC 3339, UTC)"`
	ResolvedAt *time.Time      `json:"resolved_at,omitempty" doc:"When the report was resolved (RFC 3339, UTC)"`
	Status     report.Status   `json:"status" enum:"pending,reviewed,resolved,canceled" doc:"Where the report is in its lifecycle"`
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
		Model:      r.Model,
		Effort:     r.Effort,
	}

	if r.Edges.Provider != nil {
		dto.Model = ai.ModelRef{Provider: r.Edges.Provider.Name, Model: r.Model}.String()
	}

	if r.Edges.Profile != nil {
		dto.Profile = r.Edges.Profile.Name
	}

	return dto
}

type ReviewDto struct {
	Id            uuid.UUID     `json:"id" doc:"Unique identifier of the review (UUIDv7)"`
	ReportId      uuid.UUID     `json:"report_id" doc:"Report the review is about"`
	ReportSummary string        `json:"report_summary" doc:"Summary of the reported content"`
	ReviewSummary string        `json:"review_summary" doc:"Reasoning behind the verdict"`
	Status        review.Status `json:"status" enum:"inconclusive,positive,negative" doc:"Moderation verdict"`
	CreatedAt     time.Time     `json:"created_at" doc:"When the review was produced (RFC 3339, UTC)"`
}

func FromReviewEntity(r *ent.Review) *ReviewDto {
	dto := &ReviewDto{
		Id:            r.ID,
		ReportSummary: r.ReportSummary,
		ReviewSummary: r.ReviewSummary,
		Status:        r.Status,
		CreatedAt:     r.CreatedAt,
	}

	if r.Edges.Report != nil {
		dto.ReportId = r.Edges.Report.ID
	}

	return dto
}
