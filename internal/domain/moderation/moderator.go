package moderation

import (
	"context"
	"errors"
	"modlet/internal/domain/ai"
)

// Moderator moderates a report. Its errors wrap ErrPermanent when moderating
// the same request again would fail the same way.
type Moderator interface {
	Moderate(ctx context.Context, request ModerationRequest) (*ModerationResponse, error)
}

// ErrPermanent marks a moderation failure that retrying cannot fix, such as a
// rejected API key or an unknown model, so callers give up instead of paying
// for the same failure again.
var ErrPermanent = errors.New("permanent moderation failure")

type ModerationRequest struct {
	Configuration ModerationConfiguration
	Payload       []byte
}

// ModerationConfiguration is how a report is moderated. An empty SystemPrompt
// falls back to the moderator's default, and a nil ExtraReviewSchema asks for
// no extra fields.
type ModerationConfiguration struct {
	Provider          Provider
	Model             string
	Effort            *ai.Effort
	SystemPrompt      string
	MaxSteps          int
	MCPServers        []MCPServer
	ExtraReviewSchema *ai.OutputSchema
}

// Provider is the LLM API account a report is moderated through. An empty
// BaseURL means the provider's public endpoint (or, for ollama, a local server).
type Provider struct {
	Kind    ai.ProviderKind
	BaseURL string
	APIKey  string
}

// MCPServer is a tool server the moderator may consult.
type MCPServer struct {
	Name string
	URL  string
}

type ModerationResponse struct {
	ReportSummary string
	ReviewSummary string
	Verdict       Verdict
	Extra         map[string]any
}
