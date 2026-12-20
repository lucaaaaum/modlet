package handlers

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"modlet/cmd/modlet/workers"
	"modlet/ent/report"

	"modlet/internal/application/moderation"
	appnotification "modlet/internal/application/notification"
	"modlet/internal/domain/ai"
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

func TestGlobalWebhooksAreNeverAttached(t *testing.T) {
	client, manager, db := newTestDatabase(t)
	_, api := humatest.New(t)
	NewProfileHandler(manager).MapEndpoints(api)
	NewReportHandler(manager, newTestJobInserter(t, db), true).MapEndpoints(api)
	client.Provider.Create().SetName("local").SetKind(ai.ProviderKindOllama).SaveX(t.Context())
	global := client.Webhook.Create().SetName("dashboard").SetURL("https://dashboard.test/hook").SetSecret("whsec_x").SetGlobal(true).SaveX(t.Context())
	later := client.Webhook.Create().SetName("forum-bot").SetURL("https://forum.test/hook").SetSecret("whsec_y").SaveX(t.Context())

	response := api.Post("/profiles", map[string]any{"name": "with-global", "model": "local/llama", "webhooks": []string{global.ID.String()}})
	if response.Code != http.StatusUnprocessableEntity {
		t.Errorf("a profile with a global webhook = %d, want 422", response.Code)
	}
	response = api.Post("/reports", map[string]any{"payload": map[string]any{}, "configuration": map[string]any{"model": "local/llama", "webhooks": []string{global.ID.String()}}})
	if response.Code != http.StatusUnprocessableEntity {
		t.Errorf("a report with a global webhook = %d, want 422", response.Code)
	}

	response = api.Post("/profiles", map[string]any{"name": "forum", "model": "local/llama", "webhooks": []string{later.ID.String()}})
	if response.Code != http.StatusCreated {
		t.Fatalf("POST /profiles = %d: %s", response.Code, response.Body)
	}
	var profileBody struct{ Id string }
	json.Unmarshal(response.Body.Bytes(), &profileBody)
	client.Webhook.UpdateOne(later).SetGlobal(true).ExecX(t.Context())

	response = api.Post("/reports", map[string]any{"payload": map[string]any{}, "profile": profileBody.Id})
	if response.Code != http.StatusCreated {
		t.Fatalf("POST /reports with the profile = %d: %s", response.Code, response.Body)
	}
	var reportBody moderation.ReportDto
	json.Unmarshal(response.Body.Bytes(), &reportBody)
	if len(reportBody.Configuration.Webhooks) != 0 {
		t.Errorf("report webhooks = %v, want the now global one left out", reportBody.Configuration.Webhooks)
	}
	if linked := client.Webhook.QueryProfiles(later).CountX(t.Context()); linked != 1 {
		t.Errorf("the profile's link = %d, want it kept", linked)
	}
}

func TestReportLifecycleEventsReachGlobalWebhooks(t *testing.T) {
	client, manager, db := newTestDatabase(t)
	inserter := newTestJobInserter(t, db)
	_, api := humatest.New(t)
	NewReportHandler(manager, inserter, true).MapEndpoints(api)
	client.Provider.Create().SetName("local").SetKind(ai.ProviderKindOllama).SaveX(t.Context())
	client.Webhook.Create().SetName("dashboard").SetURL("https://dashboard.test/hook").SetSecret("whsec_x").SetGlobal(true).
		SetEvents([]notification.EventType{notification.EventReportRegistered, notification.EventReportCanceled, notification.EventReportReprocessed}).
		SaveX(t.Context())
	client.Webhook.Create().SetName("quiet").SetURL("https://quiet.test/hook").SetSecret("whsec_y").SetGlobal(true).SaveX(t.Context())

	register := func() string {
		response := api.Post("/reports", map[string]any{"payload": map[string]any{}, "configuration": map[string]any{"model": "local/llama"}})
		if response.Code != http.StatusCreated {
			t.Fatalf("POST /reports = %d: %s", response.Code, response.Body)
		}
		var body struct{ Id string }
		json.Unmarshal(response.Body.Bytes(), &body)
		return body.Id
	}
	canceled := register()
	api.Post("/reports/" + canceled + "/cancel")
	reprocessed := register()
	client.Report.UpdateOneID(uuid.MustParse(reprocessed)).SetStatus(report.StatusReviewed).ExecX(t.Context())
	api.Post("/reports/" + reprocessed + "/reprocess")

	jobs, err := inserter.JobList(t.Context(), river.NewJobListParams().Kinds(workers.WebhookDeliveryArgs{}.Kind()).OrderBy(river.JobListOrderByID, river.SortOrderAsc))
	if err != nil {
		t.Fatal(err)
	}
	var got []notification.EventType
	for _, job := range jobs.Jobs {
		var args workers.WebhookDeliveryArgs
		json.Unmarshal(job.EncodedArgs, &args)
		var event appnotification.EventDto
		json.Unmarshal(client.WebhookDelivery.GetX(t.Context(), args.DeliveryId).Body, &event)
		got = append(got, event.Type)
	}
	want := []notification.EventType{notification.EventReportRegistered, notification.EventReportCanceled, notification.EventReportRegistered, notification.EventReportReprocessed}
	if !slices.Equal(got, want) {
		t.Errorf("deliveries = %v, want %v, all to the dashboard", got, want)
	}
}
