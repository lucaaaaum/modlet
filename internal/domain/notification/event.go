package notification

import "slices"

// EventType names what happened, as Standard Webhooks' full-stop delimited
// type.
type EventType string

const (
	EventReportRegistered  EventType = "report.registered"
	EventReportReviewed    EventType = "report.reviewed"
	EventReportFailed      EventType = "report.failed"
	EventReportCanceled    EventType = "report.canceled"
	EventReportReprocessed EventType = "report.reprocessed"
	EventAttemptFinished   EventType = "attempt.finished"
	EventToolCallFinished  EventType = "tool_call.finished"
)

var eventTypes = []EventType{
	EventReportRegistered,
	EventReportReviewed,
	EventReportFailed,
	EventReportCanceled,
	EventReportReprocessed,
	EventAttemptFinished,
	EventToolCallFinished,
}

func (EventType) Values() []string {
	values := make([]string, len(eventTypes))
	for i, eventType := range eventTypes {
		values[i] = string(eventType)
	}
	return values
}

// DefaultEvents are what a webhook that chooses none receives: the events
// every webhook received before they could choose, so existing ones aren't
// flooded with new kinds.
var DefaultEvents = []EventType{EventReportReviewed, EventReportFailed}

// Subscribed reports whether a webhook that chose events receives eventType.
func Subscribed(events []EventType, eventType EventType) bool {
	if len(events) == 0 {
		events = DefaultEvents
	}
	return slices.Contains(events, eventType)
}
