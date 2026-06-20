package report

import (
	"encoding/json"
	"modlet/internal/domain/moderation/report"
	"time"

	"github.com/google/uuid"
)

type ReportDto struct {
	Id         uuid.UUID             `json:"id"`
	SourceId   uuid.UUID             `json:"source_id"`
	SourceRef  string                `json:"source_ref"`
	Category   string                `json:"category"`
	Severity   report.ReportSeverity `json:"severity"`
	Payload    json.RawMessage       `json:"payload" swaggertype:"object"`
	CreatedAt  time.Time             `json:"created_at"`
	ReviewdAt  *time.Time            `json:"reviewed_at,omitempty"`
	ResolvedAt *time.Time            `json:"resolved_at,omitempty"`
	Status     report.ReportStatus   `json:"status"`
}

func FromEntity(r *report.Report) *ReportDto {
	return &ReportDto{
		Id:         r.Id,
		SourceId:   r.SourceId,
		SourceRef:  r.SourceRef,
		Category:   r.Category,
		Severity:   r.Severity,
		Payload:    r.Payload,
		CreatedAt:  r.CreatedAt,
		ReviewdAt:  r.ReviewdAt,
		ResolvedAt: r.ResolvedAt,
		Status:     r.Status,
	}
}
