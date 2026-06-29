package review

import (
	"fmt"

	"github.com/google/uuid"
)

type ReviewStatus int

const (
	ReviewStatusInconclusive ReviewStatus = iota
	ReviewStatusPositive
	ReviewStatusNegative
)

type Review struct {
	Id            uuid.UUID    `db:"id"`
	ReportId      uuid.UUID    `db:"report_id"`
	ReportSummary string       `db:"report_summary"`
	ReviewSummary string       `db:"review_summary"`
	Status        ReviewStatus `db:"status"`
}

func NewReview(
	reportId uuid.UUID,
	reportSummary string,
	reviewSummary string,
	status ReviewStatus,
) (*Review, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	if reportSummary == "" {
		return nil, fmt.Errorf("report summary cannot be empty")
	}

	if reviewSummary == "" {
		return nil, fmt.Errorf("review summary cannot be empty")
	}

	return &Review{
		Id:            id,
		ReportId:      reportId,
		ReportSummary: reportSummary,
		ReviewSummary: reviewSummary,
		Status:        status,
	}, nil
}

func (r *Review) OverrideReportSummary(newSummary string) error {
	if newSummary == "" {
		return fmt.Errorf("new report summary cannot be empty")
	}
	r.ReportSummary = newSummary
	return nil
}

func (r *Review) OverrideReviewSummary(newSummary string) error {
	if newSummary == "" {
		return fmt.Errorf("new review summary cannot be empty")
	}
	r.ReviewSummary = newSummary
	return nil
}
