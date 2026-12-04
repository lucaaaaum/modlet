package notification

import (
	"modlet/ent"
	"modlet/internal/application/moderation"
	"modlet/internal/domain/notification"
	"time"
)

// EventDto is the body of a webhook delivery, shaped as Standard Webhooks
// recommends. Its report and review are the API's own DTOs, so clients parse
// them with the code they already have.
type EventDto struct {
	Type      notification.EventType `json:"type"`
	Timestamp time.Time              `json:"timestamp"`
	Data      EventDataDto           `json:"data"`
}

type EventDataDto struct {
	Report *moderation.ReportDto `json:"report"`
	Review *moderation.ReviewDto `json:"review,omitempty"`
}

// NewEventDto takes the report with its configuration loaded, and the review
// only for a reviewed report.
func NewEventDto(eventType notification.EventType, timestamp time.Time, reportEntity *ent.Report, review *ent.Review) EventDto {
	data := EventDataDto{Report: moderation.FromEntity(reportEntity)}
	if review != nil {
		data.Review = moderation.FromReviewEntity(review)
	}
	return EventDto{Type: eventType, Timestamp: timestamp, Data: data}
}
