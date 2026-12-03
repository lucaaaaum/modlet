package notification

// EventType names what happened, as Standard Webhooks' full-stop delimited
// type.
type EventType string

const (
	EventReportReviewed EventType = "report.reviewed"
	EventReportFailed   EventType = "report.failed"
)
