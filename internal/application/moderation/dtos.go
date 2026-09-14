package moderation

import (
	"encoding/json"
	"modlet/ent"
	"modlet/ent/report"
	"modlet/ent/review"
	"modlet/internal/application/ai"
	"time"

	"github.com/google/uuid"
)

type ReportDto struct {
	Id         uuid.UUID       `json:"id"`
	AIModel    ai.AIModelDto   `json:"ai_model"`
	Category   string          `json:"category"`
	Severity   report.Severity `json:"severity"`
	Payload    json.RawMessage `json:"payload" swaggertype:"object"`
	CreatedAt  time.Time       `json:"created_at"`
	ReviewdAt  *time.Time      `json:"reviewed_at,omitempty"`
	ResolvedAt *time.Time      `json:"resolved_at,omitempty"`
	Status     report.Status   `json:"status"`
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
		ReviewdAt:  r.ReviewedAt,
		ResolvedAt: r.ResolvedAt,
		Status:     r.Status,
	}

	if r.Edges.AiModel != nil {
		dto.AIModel = *ai.ToAIModelDto(r.Edges.AiModel)
	}

	return dto
}

type ReviewDto struct {
	Id            uuid.UUID     `json:"id"`
	ReportId      uuid.UUID     `json:"report_id"`
	AIModel       ai.AIModelDto `json:"ai_model"`
	ReportSummary string        `json:"report_summary"`
	ReviewSummary string        `json:"review_summary"`
	Status        review.Status `json:"status"`
}

func FromReviewEntity(r *ent.Review) *ReviewDto {
	dto := &ReviewDto{
		Id:            r.ID,
		ReportSummary: r.ReportSummary,
		ReviewSummary: r.ReviewSummary,
		Status:        r.Status,
	}

	if r.Edges.Report != nil {
		dto.ReportId = r.Edges.Report.ID
	}

	if r.Edges.AiModel != nil {
		dto.AIModel = *ai.ToAIModelDto(r.Edges.AiModel)
	}

	return dto
}
