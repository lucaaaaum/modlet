package report

import (
	"encoding/json"
	"modlet/ent"
	"modlet/ent/report"
	"modlet/internal/application/ai/models"
	"time"

	"github.com/google/uuid"
)

type ReportDto struct {
	Id         uuid.UUID         `json:"id"`
	AIModel    models.AIModelDto `json:"ai_model"`
	Category   string            `json:"category"`
	Severity   report.Severity   `json:"severity"`
	Payload    json.RawMessage   `json:"payload" swaggertype:"object"`
	CreatedAt  time.Time         `json:"created_at"`
	ReviewdAt  *time.Time        `json:"reviewed_at,omitempty"`
	ResolvedAt *time.Time        `json:"resolved_at,omitempty"`
	Status     report.Status     `json:"status"`
}

func FromEntity(r *ent.Report) *ReportDto {
	category := r.Edges.Category
	categoryName := ""

	if category != nil {
		categoryName = category.Name
	}

	aiModel := r.Edges.AiModel
	aiModelDto := models.FromEntity(aiModel)

	return &ReportDto{
		Id:         r.ID,
		AIModel:    *aiModelDto,
		Category:   categoryName,
		Severity:   r.Severity,
		Payload:    r.Payload,
		CreatedAt:  r.CreatedAt,
		ReviewdAt:  r.ReviewedAt,
		ResolvedAt: r.ResolvedAt,
		Status:     r.Status,
	}
}
