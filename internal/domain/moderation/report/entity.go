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
)

type Report struct {
	Id         uuid.UUID
	SourceId   uuid.UUID
	SourceRef  string
	CategoryId uuid.UUID
	Payload    json.RawMessage
	CreatedAt  time.Time
	ReviewdAt  *time.Time
	ResolvedAt *time.Time
	Status     ReportStatus
}

func NewReport(sourceId uuid.UUID, sourceRef string, categoryId uuid.UUID, payload json.RawMessage) (*Report, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	if payload == nil || len(payload) == 0 {
		return nil, fmt.Errorf("payload cannot be nil or empty")
	}

	return &Report{
		Id:         id,
		SourceId:   sourceId,
		SourceRef:  sourceRef,
		CategoryId: categoryId,
		Payload:    payload,
		CreatedAt:  time.Now(),
		Status:     ReportStatusPending,
	}, nil
}

func (r *Report) MarkReviewed() error {
	if r.Status != ReportStatusPending {
		return fmt.Errorf("cannot mark report at status %d as reviewed", r.Status)
	}
	r.Status = ReportStatusReviewed
	now := time.Now()
	r.ReviewdAt = &now
	return nil
}

func (r *Report) MarkResolved() error {
	if r.Status != ReportStatusReviewed {
		return fmt.Errorf("cannot mark report at status %d as resolved", r.Status)
	}
	r.Status = ReportStatusResolved
	now := time.Now()
	r.ResolvedAt = &now
	return nil
}
