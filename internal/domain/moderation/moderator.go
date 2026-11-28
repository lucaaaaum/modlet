package moderation

import (
	"context"
	"modlet/internal/domain/ai"
)

type Moderator interface {
	Moderate(ctx context.Context, request ModerationRequest) (*ModerationResponse, error)
}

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
