package report

import (
	"context"

	"github.com/google/uuid"
)

type ReportRepository interface {
	AddReport(ctx context.Context, report *Report) error
	UpdateReport(ctx context.Context, report *Report) error
	RemoveReport(ctx context.Context, id uuid.UUID) error
	GetReportById(ctx context.Context, id uuid.UUID) (*Report, error)
	GetReportsBySource(ctx context.Context, sourceId uuid.UUID) ([]*Report, error)
	GetReportsByCategory(ctx context.Context, categoryId uuid.UUID) ([]*Report, error)
	GetReportsByStatus(ctx context.Context, status ReportStatus) ([]*Report, error)
}
