package handlers

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"

	appnotification "modlet/internal/application/notification"
	"modlet/internal/domain/notification"
)

func TestWebhookEventsAndGlobal(t *testing.T) {
	_, manager, _ := newTestDatabase(t)
	_, api := humatest.New(t)
	NewWebhookHandler(manager).MapEndpoints(api)

	response := api.Post("/webhooks", map[string]any{
		"name": "dashboard", "url": "https://dashboard.test/hook", "global": true,
		"events": []string{"attempt.finished", "report.registered", "attempt.finished"},
	})
	if response.Code != http.StatusCreated {
		t.Fatalf("POST /webhooks = %d: %s", response.Code, response.Body)
	}
	var created appnotification.WebhookDto
	json.Unmarshal(response.Body.Bytes(), &created)
	if want := []notification.EventType{notification.EventAttemptFinished, notification.EventReportRegistered}; !created.Global || !slices.Equal(created.Events, want) {
		t.Errorf("created global = %v, events = %v, want global and %v", created.Global, created.Events, want)
	}

	response = api.Patch("/webhooks/"+created.Id.String(), map[string]any{"events": []string{}, "global": false})
	var updated appnotification.WebhookDto
	json.Unmarshal(response.Body.Bytes(), &updated)
	if updated.Global || !slices.Equal(updated.Events, notification.DefaultEvents) {
		t.Errorf("updated global = %v, events = %v, want not global and the defaults", updated.Global, updated.Events)
	}

	if response := api.Patch("/webhooks/"+created.Id.String(), map[string]any{"events": []string{"report.archived"}}); response.Code != http.StatusUnprocessableEntity {
		t.Errorf("an unknown event = %d, want 422", response.Code)
	}
}
