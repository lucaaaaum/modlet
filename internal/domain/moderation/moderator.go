package moderation

import (
	"context"
	"errors"
	"modlet/internal/domain/ai"
	"time"
)

// Moderator moderates a report. Its errors wrap ErrPermanent when moderating
// the same request again would fail the same way. The trace comes back even
// with an error, because the tools the agent called before the failure may
// have had effects worth auditing.
type Moderator interface {
	Moderate(ctx context.Context, request ModerationRequest) (*ModerationResponse, ModerationTrace, error)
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
// no extra fields. PromptInjectionGuard makes the moderator present the payload
// as data to judge, so instructions written into the reported content are not
// followed; it is independent of the system prompt, which the client owns.
type ModerationConfiguration struct {
	Provider             Provider
	Model                string
	Effort               *ai.Effort
	SystemPrompt         string
	PromptInjectionGuard bool
	MaxSteps             int
	MCPServers           []MCPServer
	ExtraReviewSchema    *ai.OutputSchema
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

// SummaryMaxLen bounds each summary of a ModerationResponse. A moderator asks
// for no more, but a longer one is cut when stored rather than rejected, since
// asking again would pay for another LLM call.
const SummaryMaxLen = 500

type ModerationResponse struct {
	ReportSummary string
	ReviewSummary string
	Verdict       Verdict
	Extra         map[string]any
}

// ModerationTrace is what the moderation did on the MCP servers: the tools
// each server it reached offered, and the calls the agent made.
type ModerationTrace struct {
	Listings []MCPToolListing
	Calls    []MCPToolCall
}

// MCPToolListing is every tool a server offered, so the tools it no longer
// offers can be told apart from the ones it was never asked about.
type MCPToolListing struct {
	Server string
	Tools  []MCPTool
}

// MCPTool is a tool an MCP server offered, as it described itself.
type MCPTool struct {
	Name        string
	Description string
	InputSchema map[string]any
}

// MCPToolCall is one call the agent made to a tool. Failed is set when the
// server could not be reached or the tool itself reported an error, whose
// message is then the Result.
type MCPToolCall struct {
	Server     string
	Tool       string
	Arguments  map[string]any
	Result     string
	Failed     bool
	StartedAt  time.Time
	FinishedAt time.Time
}

// DefaultSystemPrompt is the system prompt of reports whose registration,
// profile and server settings leave it unset.
const DefaultSystemPrompt = "You are a content moderation assistant. You will be given a report and you will provide a summary of the report, a review of the report, and a status of the report. If you find the report to be a correct report, you will return a status of 'positive'. If you find the report to be an incorrect report, you will return a status of 'negative'. If you are unsure about the report, you will return a status of 'inconclusive'. If you need more information to make a decision, you will access the necessary tools to improve your certainty."
