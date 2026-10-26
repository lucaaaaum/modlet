package moderation

import (
	"context"
	"modlet/ent/review"
	"modlet/internal/domain/ai"
)

// ModerationRequest is one report to moderate and how to moderate it. A zero
// SystemPrompt or MaxSteps falls back to the moderator's default.
type ModerationRequest struct {
	Model        string
	Effort       *ai.Effort
	SystemPrompt string
	MaxSteps     int
	MCPServers   []MCPServer
	Payload      []byte
}

// MCPServer is a tool server the moderator may consult.
type MCPServer struct {
	Name string
	URL  string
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
