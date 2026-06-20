package report

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type ReportStatus int

const (
	ReportStatusPending ReportStatus = iota
	ReportStatusReviewed
	ReportStatusResolved
	ReportStatusCanceled
)

type ReportSeverity int

const (
	ReportSeverityLow ReportSeverity = iota
	ReportSeverityMedium
	ReportSeverityHigh
	ReportSeverityExtreme
)

type Report struct {
	Id         uuid.UUID       `db:"id"`
	SourceId   uuid.UUID       `db:"source_id"`
	SourceRef  string          `db:"source_ref"`
	Category   string          `db:"category"`
	Severity   ReportSeverity  `db:"severity"`
	Payload    json.RawMessage `db:"payload"`
	CreatedAt  time.Time       `db:"created_at"`
	ReviewdAt  *time.Time      `db:"reviewed_at"`
	ResolvedAt *time.Time      `db:"resolved_at"`
	Status     ReportStatus    `db:"status"`
}

func NewReport(sourceId uuid.UUID, sourceRef string, payload json.RawMessage) (*Report, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	if len(payload) == 0 {
		return nil, fmt.Errorf("payload cannot be nil or empty")
	}

	return &Report{
		Id:        id,
		SourceId:  sourceId,
		SourceRef: sourceRef,
		Payload:   payload,
		CreatedAt: time.Now().UTC(),
		Status:    ReportStatusPending,
	}, nil
}

func (r *Report) MarkAsReviewed(category string, severity ReportSeverity) error {
	if r.Status != ReportStatusPending {
		return fmt.Errorf("cannot mark report at status %d as reviewed", r.Status)
	}
	r.Status = ReportStatusReviewed
	r.Category = category
	r.Severity = severity
	now := time.Now().UTC()
	r.ReviewdAt = &now
	return nil
}

func (r *Report) MarkAsResolved() error {
	if r.Status != ReportStatusReviewed {
		return fmt.Errorf("cannot mark report at status %d as resolved", r.Status)
	}
	r.Status = ReportStatusResolved
	now := time.Now().UTC()
	r.ResolvedAt = &now
	return nil
}

func (r *Report) Cancel() error {
	if r.Status == ReportStatusResolved {
		return fmt.Errorf("cannot cancel a resolved report")
	}
	r.Status = ReportStatusCanceled
	return nil
}
