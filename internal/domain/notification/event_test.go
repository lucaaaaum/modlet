package notification

import "testing"

func TestSubscribed(t *testing.T) {
	tests := []struct {
		name      string
		events    []EventType
		eventType EventType
		want      bool
	}{
		{"no choice gets reviewed", nil, EventReportReviewed, true},
		{"no choice gets failed", nil, EventReportFailed, true},
		{"no choice skips the new kinds", nil, EventAttemptFinished, false},
		{"a chosen event", []EventType{EventAttemptFinished}, EventAttemptFinished, true},
		{"choosing replaces the defaults", []EventType{EventAttemptFinished}, EventReportReviewed, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := Subscribed(test.events, test.eventType); got != test.want {
				t.Errorf("Subscribed(%v, %s) = %v, want %v", test.events, test.eventType, got, test.want)
			}
		})
	}
}
