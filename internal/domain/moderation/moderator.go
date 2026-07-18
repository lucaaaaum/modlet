package moderation

import (
	"context"
	"modlet/ent/review"
)

type ModerationRequest struct {
	Payload []byte
}

func NewModerationRequest(payload []byte) ModerationRequest {
	return ModerationRequest{
		Payload: payload,
	}
}

type ModerationResponse struct {
	ReportSummary string
	ReviewSummary string
	Status        review.Status
}

func NewModerationResponse(reportSummary, reviewSummary string, status review.Status) *ModerationResponse {
	return &ModerationResponse{
		ReportSummary: reportSummary,
		ReviewSummary: reviewSummary,
		Status:        status,
	}
}

type Moderator interface {
	Moderate(ctx context.Context, request ModerationRequest) (*ModerationResponse, error)
}
