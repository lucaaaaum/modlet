package report

import "github.com/google/uuid"

type ReportRepository interface {
	AddReport(report *Report) error
	UpdateReport(report *Report) error
	RemoveReport(id uuid.UUID) error
	GetReportById(id uuid.UUID) (*Report, error)
	GetReportsBySource(sourceId uuid.UUID) ([]*Report, error)
	GetReportsByCategory(categoryId uuid.UUID) ([]*Report, error)
	GetReportsByStatus(status ReportStatus) ([]*Report, error)
}
