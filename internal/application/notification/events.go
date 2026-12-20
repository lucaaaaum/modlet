package notification

import (
	"modlet/ent"
	"modlet/internal/application/moderation"
	"modlet/internal/domain/notification"
	"time"

	"github.com/google/uuid"
)

// Event is what happened to a report. The review, attempt and tool call are
// given only for the events about them; a tool call comes with its tool
// loaded.
type Event struct {
	Type     notification.EventType
	ReportId uuid.UUID
	Review   *ent.Review
	Attempt  *ent.ReportAttempt
	ToolCall *ent.MCPToolCall
}

// EventDto is the body of a webhook delivery, shaped as Standard Webhooks
// recommends. Its report, review, attempt and tool call are the API's own
// DTOs, so clients parse them with the code they already have.
type EventDto struct {
	Type      notification.EventType `json:"type"`
	Timestamp time.Time              `json:"timestamp"`
	Data      EventDataDto           `json:"data"`
}

type EventDataDto struct {
	Report   *moderation.ReportDto        `json:"report"`
	Review   *moderation.ReviewDto        `json:"review,omitempty"`
	Attempt  *moderation.ReportAttemptDto `json:"attempt,omitempty"`
	ToolCall *moderation.McpToolCallDto   `json:"tool_call,omitempty"`
}

// NewEventDto takes the event's report with its configuration loaded.
func NewEventDto(event Event, timestamp time.Time, reportEntity *ent.Report) EventDto {
	data := EventDataDto{Report: moderation.FromEntity(reportEntity)}
	if event.Review != nil {
		data.Review = moderation.FromReviewEntity(event.Review)
	}
	if event.Attempt != nil {
		data.Attempt = moderation.FromAttemptEntity(event.Attempt)
	}
	if event.ToolCall != nil {
		toolCall := moderation.FromMcpToolCallEntity(event.ToolCall)
		data.ToolCall = &toolCall
	}
	return EventDto{Type: event.Type, Timestamp: timestamp, Data: data}
}
