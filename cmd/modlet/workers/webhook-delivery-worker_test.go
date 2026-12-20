package workers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"modlet/ent"
	"modlet/ent/webhook"
	"modlet/ent/webhookdelivery"
	"modlet/ent/webhookdeliveryattempt"
	appnotification "modlet/internal/application/notification"
	"modlet/internal/application/uow"
	"modlet/internal/domain/ai"
	"modlet/internal/domain/moderation"
	"modlet/internal/domain/notification"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

// recordingInserter keeps what the workers enqueue instead of writing River's
// tables, which the test databases don't have.
type recordingInserter struct {
	params []river.InsertManyParams
}

func (r *recordingInserter) InsertManyTx(_ context.Context, tx *sql.Tx, params []river.InsertManyParams) ([]*rivertype.JobInsertResult, error) {
	if tx == nil {
		return nil, sql.ErrTxDone
	}
	r.params = append(r.params, params...)
	return nil, nil
}

type recordedDelivery struct {
	webhookId uuid.UUID
	eventId   uuid.UUID
	event     appnotification.EventDto
}

func (r *recordingInserter) deliveries(t *testing.T, client *ent.Client) []recordedDelivery {
	t.Helper()
	deliveries := make([]recordedDelivery, len(r.params))
	for i, param := range r.params {
		args, ok := param.Args.(WebhookDeliveryArgs)
		if !ok {
			t.Fatalf("enqueued %T, want WebhookDeliveryArgs", param.Args)
		}
		delivery := client.WebhookDelivery.GetX(t.Context(), args.DeliveryId)
		if delivery.Status != webhookdelivery.StatusPending {
			t.Errorf("delivery %s is %s, want pending", delivery.ID, delivery.Status)
		}
		deliveries[i] = recordedDelivery{webhookId: delivery.WebhookID, eventId: delivery.EventID}
		if err := json.Unmarshal(delivery.Body, &deliveries[i].event); err != nil {
			t.Fatalf("decoding a delivery body: %v", err)
		}
		if deliveries[i].event.Type != delivery.EventType {
			t.Errorf("delivery %s records %s, want the %s of its body", delivery.ID, delivery.EventType, deliveries[i].event.Type)
		}
	}
	return deliveries
}

func TestModerationWorkerNotifiesTheActiveWebhooksOfAReviewedReport(t *testing.T) {
	client, manager := newTestDatabase(t)
	ctx := t.Context()
	providerEntity := client.Provider.Create().SetName("fake").SetKind(ai.ProviderKindOllama).SaveX(ctx)
	first := client.Webhook.Create().SetName("first").SetURL("https://first.test").SetSecret("whsec_c2VjcmV0").SaveX(ctx)
	second := client.Webhook.Create().SetName("second").SetURL("https://second.test").SetSecret("whsec_c2VjcmV0").SaveX(ctx)
	inactive := client.Webhook.Create().SetName("inactive").SetURL("https://inactive.test").SetSecret("whsec_c2VjcmV0").
		SetStatus(webhook.StatusInactive).SaveX(ctx)
	reportId := newReport(t, client, providerEntity, func(create *ent.ReportConfigurationCreate) {
		create.AddWebhooks(first, second, inactive)
	})
	inserter := &recordingInserter{}
	worker := NewModerationWorker(manager, &fakeModerator{response: &moderation.ModerationResponse{
		ReportSummary: "r", ReviewSummary: "v", Verdict: moderation.VerdictNegative,
	}}, inserter)

	if err := worker.Work(ctx, &river.Job[ModerationArgs]{JobRow: &rivertype.JobRow{ID: 1}, Args: ModerationArgs{ReportId: reportId}}); err != nil {
		t.Fatalf("Work() error = %v", err)
	}

	deliveries := inserter.deliveries(t, client)
	if len(deliveries) != 2 {
		t.Fatalf("enqueued %d deliveries, want one per active webhook", len(deliveries))
	}
	targets := map[uuid.UUID]bool{}
	for _, delivery := range deliveries {
		targets[delivery.webhookId] = true
		event := delivery.event
		if delivery.eventId != deliveries[0].eventId {
			t.Errorf("deliveries of the same event have ids %s and %s", deliveries[0].eventId, delivery.eventId)
		}
		if event.Type != notification.EventReportReviewed || event.Data.Report.Id != reportId || event.Data.Report.Status != "reviewed" ||
			event.Data.Review == nil || event.Data.Review.Status != moderation.VerdictNegative || event.Data.Review.ReportId != reportId {
			t.Errorf("event = %+v, want report.reviewed with the reviewed report and its review", event)
		}
	}
	if !targets[first.ID] || !targets[second.ID] {
		t.Errorf("delivered to %v, want %s and %s", targets, first.ID, second.ID)
	}
}

func TestModerationWorkerNotifiesNoneWithoutWebhooks(t *testing.T) {
	client, manager := newTestDatabase(t)
	providerEntity := client.Provider.Create().SetName("fake").SetKind(ai.ProviderKindOllama).SaveX(t.Context())
	reportId := newReport(t, client, providerEntity, nil)
	inserter := &recordingInserter{}
	worker := NewModerationWorker(manager, &fakeModerator{response: &moderation.ModerationResponse{
		ReportSummary: "r", ReviewSummary: "v", Verdict: moderation.VerdictPositive,
	}}, inserter)

	if err := worker.Work(t.Context(), &river.Job[ModerationArgs]{JobRow: &rivertype.JobRow{ID: 1}, Args: ModerationArgs{ReportId: reportId}}); err != nil {
		t.Fatalf("Work() error = %v", err)
	}

	if len(inserter.params) != 0 {
		t.Errorf("enqueued %d jobs, want none", len(inserter.params))
	}
}

func TestWebhookDeliveryWorkerPostsASignedEvent(t *testing.T) {
	client, manager := newTestDatabase(t)
	secret := notification.NewSecret()
	var received *http.Request
	var receivedBody []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received = r
		receivedBody, _ = io.ReadAll(r.Body)
	}))
	defer server.Close()
	target := client.Webhook.Create().SetName("hook").SetURL(server.URL).SetSecret(secret).SaveX(t.Context())
	delivery := newDelivery(t, client, target)

	if err := deliver(t, manager, delivery.ID, 1); err != nil {
		t.Fatalf("Work() error = %v", err)
	}

	if received == nil {
		t.Fatal("the webhook got no request")
	}
	if string(receivedBody) != string(delivery.Body) || received.Method != http.MethodPost || received.Header.Get("Content-Type") != "application/json" {
		t.Errorf("got %s with %q (%s), want a JSON POST of the body", received.Method, receivedBody, received.Header.Get("Content-Type"))
	}
	if received.Header.Get("webhook-id") != delivery.EventID.String() {
		t.Errorf("webhook-id = %q, want %s", received.Header.Get("webhook-id"), delivery.EventID)
	}
	timestamp, err := strconv.ParseInt(received.Header.Get("webhook-timestamp"), 10, 64)
	if err != nil || time.Since(time.Unix(timestamp, 0)).Abs() > time.Minute {
		t.Errorf("webhook-timestamp = %q, want the current Unix time", received.Header.Get("webhook-timestamp"))
	}
	want, _ := notification.Sign(secret, delivery.EventID.String(), time.Unix(timestamp, 0), delivery.Body)
	if received.Header.Get("webhook-signature") != want {
		t.Errorf("webhook-signature = %q, want %q", received.Header.Get("webhook-signature"), want)
	}

	settled := client.WebhookDelivery.Query().Where(webhookdelivery.ID(delivery.ID)).WithAttempts().OnlyX(t.Context())
	if settled.Status != webhookdelivery.StatusSucceeded || len(settled.Edges.Attempts) != 1 {
		t.Fatalf("delivery = %s with %d attempts, want succeeded with one", settled.Status, len(settled.Edges.Attempts))
	}
	attempt := settled.Edges.Attempts[0]
	if attempt.Status != webhookdeliveryattempt.StatusSucceeded || attempt.ResponseStatus == nil || *attempt.ResponseStatus != http.StatusOK ||
		attempt.Error != nil || attempt.FinishedAt.Before(attempt.StartedAt) {
		t.Errorf("attempt = %+v, want a succeeded one answered 200", attempt)
	}
}

func TestWebhookDeliveryWorkerFailsOnAnythingButSuccess(t *testing.T) {
	for _, status := range []int{http.StatusInternalServerError, http.StatusBadRequest, http.StatusFound} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			client, manager := newTestDatabase(t)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Location", "https://elsewhere.test")
				w.WriteHeader(status)
			}))
			defer server.Close()
			target := client.Webhook.Create().SetName("hook").SetURL(server.URL).SetSecret(notification.NewSecret()).SaveX(t.Context())
			delivery := newDelivery(t, client, target)

			if err := deliver(t, manager, delivery.ID, 1); err == nil {
				t.Errorf("Work() succeeded on a %d answer, want an error for River to retry", status)
			}

			pending := client.WebhookDelivery.Query().Where(webhookdelivery.ID(delivery.ID)).WithAttempts().OnlyX(t.Context())
			if pending.Status != webhookdelivery.StatusPending || len(pending.Edges.Attempts) != 1 {
				t.Fatalf("delivery = %s with %d attempts, want pending with one", pending.Status, len(pending.Edges.Attempts))
			}
			attempt := pending.Edges.Attempts[0]
			if attempt.Status != webhookdeliveryattempt.StatusFailed || attempt.ResponseStatus == nil || *attempt.ResponseStatus != status || attempt.Error == nil {
				t.Errorf("attempt = %+v, want a failed one answered %d", attempt, status)
			}
		})
	}
}

func TestWebhookDeliveryWorkerFailsTheDeliveryOnTheLastAttempt(t *testing.T) {
	client, manager := newTestDatabase(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	target := client.Webhook.Create().SetName("hook").SetURL(server.URL).SetSecret(notification.NewSecret()).SaveX(t.Context())
	delivery := newDelivery(t, client, target)

	if err := deliver(t, manager, delivery.ID, deliveryMaxAttempts); err == nil {
		t.Fatal("Work() error = nil, want the endpoint's failure")
	}

	failed := client.WebhookDelivery.Query().Where(webhookdelivery.ID(delivery.ID)).WithAttempts().OnlyX(t.Context())
	if failed.Status != webhookdelivery.StatusFailed || len(failed.Edges.Attempts) != 1 {
		t.Errorf("delivery = %s with %d attempts, want failed with one", failed.Status, len(failed.Edges.Attempts))
	}
}

func TestWebhookDeliveryWorkerRecordsAnUnreachableEndpoint(t *testing.T) {
	client, manager := newTestDatabase(t)
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()
	target := client.Webhook.Create().SetName("hook").SetURL(server.URL).SetSecret(notification.NewSecret()).SaveX(t.Context())
	delivery := newDelivery(t, client, target)

	if err := deliver(t, manager, delivery.ID, 1); err == nil {
		t.Fatal("Work() error = nil, want the connection's failure")
	}

	attempt := client.WebhookDeliveryAttempt.Query().Where(webhookdeliveryattempt.DeliveryID(delivery.ID)).OnlyX(t.Context())
	if attempt.Status != webhookdeliveryattempt.StatusFailed || attempt.ResponseStatus != nil || attempt.Error == nil {
		t.Errorf("attempt = %+v, want a failed one without a response status", attempt)
	}
}

func TestWebhookDeliveryWorkerSkipsAnInactiveWebhook(t *testing.T) {
	client, manager := newTestDatabase(t)
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	defer server.Close()
	target := client.Webhook.Create().SetName("hook").SetURL(server.URL).SetSecret(notification.NewSecret()).
		SetStatus(webhook.StatusInactive).SaveX(t.Context())
	delivery := newDelivery(t, client, target)

	if err := deliver(t, manager, delivery.ID, 1); err != nil {
		t.Fatalf("Work() error = %v", err)
	}

	if called {
		t.Error("an inactive webhook got a delivery")
	}
	if got := client.WebhookDelivery.GetX(t.Context(), delivery.ID).Status; got != webhookdelivery.StatusSkipped {
		t.Errorf("delivery status = %s, want skipped", got)
	}
}

func TestWebhookDeliveryWorkerLeavesASettledDelivery(t *testing.T) {
	client, manager := newTestDatabase(t)
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	defer server.Close()
	target := client.Webhook.Create().SetName("hook").SetURL(server.URL).SetSecret(notification.NewSecret()).SaveX(t.Context())
	delivery := newDelivery(t, client, target)
	client.WebhookDelivery.UpdateOne(delivery).SetStatus(webhookdelivery.StatusSucceeded).ExecX(t.Context())

	if err := deliver(t, manager, delivery.ID, 2); err != nil {
		t.Fatalf("Work() error = %v", err)
	}

	if called {
		t.Error("a delivery that already succeeded was sent again")
	}
}

const deliveryMaxAttempts = 5

func newDelivery(t *testing.T, client *ent.Client, target *ent.Webhook) *ent.WebhookDelivery {
	t.Helper()
	providerEntity := client.Provider.Create().SetName("fake").SetKind(ai.ProviderKindOllama).SaveX(t.Context())
	return client.WebhookDelivery.Create().
		SetEventID(uuid.New()).
		SetEventType(notification.EventReportReviewed).
		SetBody([]byte(`{"type":"report.reviewed"}`)).
		SetWebhook(target).
		SetReportID(newReport(t, client, providerEntity, nil)).
		SaveX(t.Context())
}

func deliver(t *testing.T, manager *uow.Manager, deliveryId uuid.UUID, attempt int) error {
	t.Helper()
	return NewWebhookDeliveryWorker(manager).Work(t.Context(), &river.Job[WebhookDeliveryArgs]{
		JobRow: &rivertype.JobRow{ID: 1, Attempt: attempt, MaxAttempts: deliveryMaxAttempts},
		Args:   WebhookDeliveryArgs{DeliveryId: deliveryId},
	})
}

func TestModerationWorkerTellsEachWebhookTheEventsItChose(t *testing.T) {
	client, manager := newTestDatabase(t)
	ctx := t.Context()
	providerEntity := client.Provider.Create().SetName("fake").SetKind(ai.ProviderKindOllama).SaveX(ctx)
	server := client.MCPServer.Create().SetName("search").SetDescription("x").SetURL("http://mcp.test/search").SaveX(ctx)
	newWebhook := func(name string, global bool, events ...notification.EventType) *ent.Webhook {
		return client.Webhook.Create().SetName(name).SetURL("https://" + name + ".test").SetSecret("whsec_c2VjcmV0").
			SetGlobal(global).SetEvents(events).SaveX(ctx)
	}
	dashboard := newWebhook("dashboard", true, notification.EventToolCallFinished, notification.EventAttemptFinished, notification.EventReportReviewed)
	forum := newWebhook("forum", false)
	both := newWebhook("both", false)
	reportId := newReport(t, client, providerEntity, func(create *ent.ReportConfigurationCreate) {
		create.AddMcpServers(server).AddWebhooks(forum, both)
	})
	client.Webhook.UpdateOne(both).SetGlobal(true).ExecX(ctx)
	started := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	inserter := &recordingInserter{}
	worker := NewModerationWorker(manager, &fakeModerator{
		trace: moderation.ModerationTrace{
			Listings: []moderation.MCPToolListing{{Server: "search", Tools: []moderation.MCPTool{{Name: "lookup"}}}},
			Calls:    []moderation.MCPToolCall{{Server: "search", Tool: "lookup", Result: "found", StartedAt: started, FinishedAt: started.Add(time.Second)}},
		},
		response: &moderation.ModerationResponse{ReportSummary: "r", ReviewSummary: "v", Verdict: moderation.VerdictPositive},
	}, inserter)

	if err := worker.Work(ctx, &river.Job[ModerationArgs]{JobRow: &rivertype.JobRow{ID: 1}, Args: ModerationArgs{ReportId: reportId}}); err != nil {
		t.Fatalf("Work() error = %v", err)
	}

	received := map[uuid.UUID][]notification.EventType{}
	for _, delivery := range inserter.deliveries(t, client) {
		received[delivery.webhookId] = append(received[delivery.webhookId], delivery.event.Type)
		switch delivery.event.Type {
		case notification.EventToolCallFinished:
			if call := delivery.event.Data.ToolCall; call == nil || call.Tool != "lookup" || call.McpServerId != server.ID || delivery.event.Data.Attempt == nil {
				t.Errorf("tool_call.finished data = %+v, want the lookup call and its attempt", delivery.event.Data)
			}
		case notification.EventAttemptFinished:
			if attempt := delivery.event.Data.Attempt; attempt == nil || attempt.Status != "succeeded" {
				t.Errorf("attempt.finished data = %+v, want the succeeded attempt", delivery.event.Data)
			}
		}
	}
	want := map[uuid.UUID][]notification.EventType{
		dashboard.ID: {notification.EventToolCallFinished, notification.EventAttemptFinished, notification.EventReportReviewed},
		forum.ID:     {notification.EventReportReviewed},
		both.ID:      {notification.EventReportReviewed},
	}
	for id, events := range want {
		if !slices.Equal(received[id], events) {
			t.Errorf("webhook %s received %v, want %v", id, received[id], events)
		}
	}
}

func TestModerationWorkerTellsOfAFailedAttempt(t *testing.T) {
	client, manager := newTestDatabase(t)
	providerEntity := client.Provider.Create().SetName("fake").SetKind(ai.ProviderKindOllama).SaveX(t.Context())
	dashboard := client.Webhook.Create().SetName("dashboard").SetURL("https://dashboard.test").SetSecret("whsec_c2VjcmV0").
		SetGlobal(true).SetEvents([]notification.EventType{notification.EventAttemptFinished}).SaveX(t.Context())
	reportId := newReport(t, client, providerEntity, nil)
	inserter := &recordingInserter{}
	worker := NewModerationWorker(manager, &fakeModerator{err: errors.New("rate limited")}, inserter)

	if err := worker.Work(t.Context(), &river.Job[ModerationArgs]{JobRow: &rivertype.JobRow{ID: 1}, Args: ModerationArgs{ReportId: reportId}}); err == nil {
		t.Fatal("Work() error = nil, want the moderator's")
	}

	deliveries := inserter.deliveries(t, client)
	if len(deliveries) != 1 || deliveries[0].webhookId != dashboard.ID || deliveries[0].event.Type != notification.EventAttemptFinished ||
		deliveries[0].event.Data.Attempt == nil || deliveries[0].event.Data.Attempt.Status != "failed" {
		t.Errorf("deliveries = %+v, want one attempt.finished of the failed attempt", deliveries)
	}
}
