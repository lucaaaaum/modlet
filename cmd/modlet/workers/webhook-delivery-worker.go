package workers

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"modlet/ent"
	"modlet/ent/report"
	"modlet/ent/webhook"
	appnotification "modlet/internal/application/notification"
	"modlet/internal/application/uow"
	"modlet/internal/domain/notification"
	"net/http"
	"slices"
	"strconv"
	"time"

	"charm.land/log/v2"
	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

// WebhookQueue keeps deliveries apart from moderation, so a slow endpoint
// can't hold the workers moderation needs, nor the other way around.
const WebhookQueue = "webhook"

// JobInserter enqueues jobs in the unit of work's transaction, so they commit
// with what they act on.
type JobInserter interface {
	InsertManyTx(ctx context.Context, tx *sql.Tx, params []river.InsertManyParams) ([]*rivertype.JobInsertResult, error)
}

// WebhookDeliveryArgs carries the body as bytes, so the delivery signs and
// sends exactly what was built when the event happened, whatever PostgreSQL
// does to the job's JSON arguments.
type WebhookDeliveryArgs struct {
	WebhookId uuid.UUID `json:"webhook_id"`
	EventId   uuid.UUID `json:"event_id"`
	Body      []byte    `json:"body"`
}

func (WebhookDeliveryArgs) Kind() string {
	return "webhook_delivery"
}

func (WebhookDeliveryArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: WebhookQueue}
}

// NotifyWebhooks enqueues one delivery of each event per active webhook that
// receives it, the report's own and the global ones, one job each so an
// endpoint that is down delays no other.
func NotifyWebhooks(ctx context.Context, inserter JobInserter, events ...appnotification.Event) error {
	client, err := uow.Client(ctx)
	if err != nil {
		return err
	}
	globals, err := client.Webhook.Query().
		Where(webhook.Global(true), webhook.StatusEQ(webhook.StatusActive)).
		All(ctx)
	if err != nil {
		return fmt.Errorf("loading the global webhooks: %w", err)
	}

	reports := map[uuid.UUID]*ent.Report{}
	var params []river.InsertManyParams
	for _, event := range events {
		reportEntity, loaded := reports[event.ReportId]
		if !loaded {
			reportEntity, err = client.Report.Query().
				Where(report.ID(event.ReportId)).
				WithConfiguration(func(query *ent.ReportConfigurationQuery) {
					query.WithProvider().WithMcpServers().WithWebhooks()
				}).
				Only(ctx)
			if err != nil {
				return fmt.Errorf("loading report %s to notify its webhooks: %w", event.ReportId, err)
			}
			reports[event.ReportId] = reportEntity
		}

		recipients := recipientsOf(reportEntity, globals, event.Type)
		if len(recipients) == 0 {
			continue
		}
		body, err := json.Marshal(appnotification.NewEventDto(event, time.Now().UTC(), reportEntity))
		if err != nil {
			return err
		}
		eventId := uuid.Must(uuid.NewV7())
		for _, target := range recipients {
			params = append(params, river.InsertManyParams{Args: WebhookDeliveryArgs{WebhookId: target.ID, EventId: eventId, Body: body}})
		}
	}
	if len(params) == 0 {
		return nil
	}

	transaction, err := uow.Transaction(ctx)
	if err != nil {
		return err
	}
	if _, err := inserter.InsertManyTx(ctx, transaction, params); err != nil {
		return fmt.Errorf("enqueueing webhook deliveries: %w", err)
	}
	return nil
}

// recipientsOf lists each webhook once, even one the report's configuration
// lists that became global since.
func recipientsOf(reportEntity *ent.Report, globals []*ent.Webhook, eventType notification.EventType) []*ent.Webhook {
	candidates := globals
	if configuration := reportEntity.Edges.Configuration; configuration != nil {
		candidates = append(slices.Clone(configuration.Edges.Webhooks), globals...)
	}
	var recipients []*ent.Webhook
	for _, target := range candidates {
		if target.Status != webhook.StatusActive || !notification.Subscribed(target.Events, eventType) {
			continue
		}
		if slices.ContainsFunc(recipients, func(recipient *ent.Webhook) bool { return recipient.ID == target.ID }) {
			continue
		}
		recipients = append(recipients, target)
	}
	return recipients
}

// webhookTimeout is the shortest Standard Webhooks recommends.
const webhookTimeout = 15 * time.Second

// WebhookDeliveryWorker posts an event to one webhook. Anything but a 2xx
// answer fails the attempt, and River retries it with a growing backoff for
// days, so an endpoint that was down still gets the event.
type WebhookDeliveryWorker struct {
	uow        *uow.Manager
	httpClient *http.Client
	river.WorkerDefaults[WebhookDeliveryArgs]
}

func NewWebhookDeliveryWorker(uow *uow.Manager) *WebhookDeliveryWorker {
	return &WebhookDeliveryWorker{
		uow: uow,
		httpClient: &http.Client{
			Timeout: webhookTimeout,
			// A redirect fails the delivery instead of being followed, as
			// Standard Webhooks asks: the webhook's URL should be fixed.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

func (w *WebhookDeliveryWorker) Work(ctx context.Context, job *river.Job[WebhookDeliveryArgs]) error {
	target, err := w.load(ctx, job.Args.WebhookId)
	if err != nil {
		return err
	}
	if target == nil || target.Status != webhook.StatusActive {
		log.Info("skipping a delivery to a webhook that is gone or inactive", "webhook_id", job.Args.WebhookId, "event_id", job.Args.EventId)
		return nil
	}
	return w.deliver(ctx, target, job.Args)
}

func (w *WebhookDeliveryWorker) load(ctx context.Context, webhookId uuid.UUID) (*ent.Webhook, error) {
	var target *ent.Webhook
	err := w.uow.Read(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		target, err = client.Webhook.Get(ctx, webhookId)
		if ent.IsNotFound(err) {
			return nil
		}
		return err
	})
	return target, err
}

// deliver signs with the webhook's current secret, so a rotated secret stops
// signing at once, retries of earlier events included.
func (w *WebhookDeliveryWorker) deliver(ctx context.Context, target *ent.Webhook, args WebhookDeliveryArgs) error {
	now := time.Now()
	signature, err := notification.Sign(target.Secret, args.EventId.String(), now, args.Body)
	if err != nil {
		return river.JobCancel(fmt.Errorf("signing a delivery to webhook %s: %w", target.Name, err))
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, target.URL, bytes.NewReader(args.Body))
	if err != nil {
		return fmt.Errorf("building a delivery to webhook %s: %w", target.Name, err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("webhook-id", args.EventId.String())
	request.Header.Set("webhook-timestamp", strconv.FormatInt(now.Unix(), 10))
	request.Header.Set("webhook-signature", signature)

	response, err := w.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("delivering to webhook %s: %w", target.Name, err)
	}
	defer response.Body.Close()
	io.Copy(io.Discard, io.LimitReader(response.Body, 64<<10))
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return fmt.Errorf("webhook %s answered %s", target.Name, response.Status)
	}
	return nil
}
