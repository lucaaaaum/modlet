package moderation

import (
	"context"
	"modlet/ent"
	"modlet/ent/review"
)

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

// Moderator moderates a report's payload with the report's configuration. The
// configuration must come with its provider and MCP servers loaded: the
// moderator runs outside any transaction, so it can't query them itself.
type Moderator interface {
	Moderate(ctx context.Context, configuration *ent.ReportConfiguration, payload []byte) (*ModerationResponse, error)
}
