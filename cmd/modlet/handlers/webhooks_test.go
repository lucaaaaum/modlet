package handlers

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"modlet/cmd/modlet/workers"
	"modlet/ent"
	"modlet/ent/report"
	"modlet/ent/webhookdelivery"
	"modlet/ent/webhookdeliveryattempt"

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
	NewReportHandler(manager, newTestJobInserter(t, db), guarded).MapEndpoints(api)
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
	NewReportHandler(manager, inserter, guarded).MapEndpoints(api)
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

func TestWebhookDeliveries(t *testing.T) {
	client, manager, _ := newTestDatabase(t)
	_, api := humatest.New(t)
	NewWebhookHandler(manager).MapEndpoints(api)
	ctx := t.Context()
	providerEntity := client.Provider.Create().SetName("local").SetKind(ai.ProviderKindOllama).SaveX(ctx)
	newReport := func() uuid.UUID {
		reportEntity := client.Report.Create().SetPayload([]byte(`{}`)).SaveX(ctx)
		client.ReportConfiguration.Create().SetReport(reportEntity).SetProvider(providerEntity).SetModel("llama").SetPromptInjectionGuard(true).SaveX(ctx)
		return reportEntity.ID
	}
	hook := client.Webhook.Create().SetName("dashboard").SetURL("https://dashboard.test/hook").SetSecret("whsec_x").SaveX(ctx)
	other := client.Webhook.Create().SetName("forum-bot").SetURL("https://forum.test/hook").SetSecret("whsec_y").SaveX(ctx)
	first, second := newReport(), newReport()
	newDelivery := func(target uuid.UUID, reportId uuid.UUID, status webhookdelivery.Status) *ent.WebhookDelivery {
		return client.WebhookDelivery.Create().SetWebhookID(target).SetReportID(reportId).SetEventID(uuid.New()).
			SetEventType(notification.EventReportReviewed).SetBody([]byte(`{"type":"report.reviewed"}`)).SetStatus(status).SaveX(ctx)
	}
	failed := newDelivery(hook.ID, first, webhookdelivery.StatusFailed)
	succeeded := newDelivery(hook.ID, second, webhookdelivery.StatusSucceeded)
	newDelivery(other.ID, first, webhookdelivery.StatusSucceeded)
	started := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	answered := http.StatusServiceUnavailable
	client.WebhookDeliveryAttempt.Create().SetDeliveryID(failed.ID).SetStatus(webhookdeliveryattempt.StatusFailed).
		SetError("webhook dashboard answered 503").SetResponseStatus(answered).SetStartedAt(started.Add(time.Minute)).SetFinishedAt(started.Add(time.Minute)).SaveX(ctx)
	client.WebhookDeliveryAttempt.Create().SetDeliveryID(failed.ID).SetStatus(webhookdeliveryattempt.StatusFailed).
		SetError("timeout").SetStartedAt(started).SetFinishedAt(started.Add(15 * time.Second)).SaveX(ctx)

	list := func(query string) PageBody[appnotification.WebhookDeliveryDto] {
		t.Helper()
		response := api.Get("/webhooks/" + hook.ID.String() + "/deliveries" + query)
		if response.Code != http.StatusOK {
			t.Fatalf("GET deliveries%s = %d: %s", query, response.Code, response.Body)
		}
		var page PageBody[appnotification.WebhookDeliveryDto]
		json.Unmarshal(response.Body.Bytes(), &page)
		return page
	}
	if page := list(""); page.TotalCount != 2 || len(page.Items) != 2 || page.Items[0].Id != succeeded.ID || page.Items[1].Id != failed.ID {
		t.Errorf("deliveries = %+v, want the webhook's two, newest first", page)
	}
	if page := list("?status=failed"); page.TotalCount != 1 || page.Items[0].Id != failed.ID {
		t.Errorf("failed deliveries = %+v, want only the failed one", page)
	}
	if page := list("?report_id=" + second.String()); page.TotalCount != 1 || page.Items[0].Id != succeeded.ID {
		t.Errorf("deliveries of the second report = %+v, want only its own", page)
	}

	response := api.Get("/webhooks/" + hook.ID.String() + "/deliveries/" + failed.ID.String())
	if response.Code != http.StatusOK {
		t.Fatalf("GET delivery = %d: %s", response.Code, response.Body)
	}
	var details appnotification.WebhookDeliveryDetailsDto
	json.Unmarshal(response.Body.Bytes(), &details)
	if string(details.Body) != `{"type":"report.reviewed"}` || details.EventId != failed.EventID || details.Status != webhookdelivery.StatusFailed {
		t.Errorf("delivery = %+v, want the failed one with its body", details)
	}
	if len(details.Attempts) != 2 || details.Attempts[0].Error == nil || *details.Attempts[0].Error != "timeout" || details.Attempts[0].ResponseStatus != nil ||
		details.Attempts[1].ResponseStatus == nil || *details.Attempts[1].ResponseStatus != answered {
		t.Errorf("attempts = %+v, want the timeout, then the 503", details.Attempts)
	}

	for path, why := range map[string]string{
		"/webhooks/" + other.ID.String() + "/deliveries/" + failed.ID.String(): "another webhook's delivery",
		"/webhooks/" + uuid.NewString() + "/deliveries":                        "an unknown webhook",
	} {
		if response := api.Get(path); response.Code != http.StatusNotFound {
			t.Errorf("%s = %d, want 404", why, response.Code)
		}
	}
}

func TestWebhooksThroughTheAPI(t *testing.T) {
	_, api := newTestApi(t)

	created := call(t, api, http.MethodPost, "/webhooks", map[string]any{"name": "hook", "url": "https://hook.test", "events": []string{"report.registered"}}, http.StatusCreated)
	call(t, api, http.MethodPost, "/webhooks", map[string]any{"name": "hook", "url": "https://other.test"}, http.StatusConflict)
	call(t, api, http.MethodPost, "/webhooks", map[string]any{"name": "plain", "url": "http://example.com"}, http.StatusUnprocessableEntity)
	id := created["id"].(string)
	secret := created["secret"]

	if got := call(t, api, http.MethodGet, "/webhooks/"+id, nil, http.StatusOK); got["name"] != "hook" || got["secret"] != nil {
		t.Errorf("GET /webhooks/%s = %v, want it without its secret", id, got)
	}
	call(t, api, http.MethodGet, "/webhooks/"+uuid.NewString(), nil, http.StatusNotFound)
	if page := call(t, api, http.MethodGet, "/webhooks", nil, http.StatusOK); len(items(page)) != 1 {
		t.Errorf("GET /webhooks = %v, want one webhook", page)
	}

	updated := call(t, api, http.MethodPatch, "/webhooks/"+id, map[string]any{
		"url": "https://new.test", "description": "the forum", "status": "inactive", "global": true, "events": []string{},
	}, http.StatusOK)
	if updated["url"] != "https://new.test" || updated["status"] != "inactive" || updated["global"] != true {
		t.Errorf("PATCH /webhooks/%s = %v", id, updated)
	}
	call(t, api, http.MethodPatch, "/webhooks/"+id, map[string]any{"url": "ftp://new.test"}, http.StatusUnprocessableEntity)
	call(t, api, http.MethodPatch, "/webhooks/"+uuid.NewString(), map[string]any{"description": "x"}, http.StatusNotFound)

	rotated := call(t, api, http.MethodPost, "/webhooks/"+id+"/rotate-secret", nil, http.StatusOK)
	if rotated["secret"] == nil || rotated["secret"] == secret {
		t.Errorf("rotated secret = %v, want a new one", rotated["secret"])
	}
	call(t, api, http.MethodPost, "/webhooks/"+uuid.NewString()+"/rotate-secret", nil, http.StatusNotFound)

	if page := call(t, api, http.MethodGet, "/webhooks/"+id+"/deliveries", nil, http.StatusOK); len(items(page)) != 0 {
		t.Errorf("GET deliveries = %v, want none", page)
	}
	call(t, api, http.MethodGet, "/webhooks/"+id+"/deliveries/"+uuid.NewString(), nil, http.StatusNotFound)
}
