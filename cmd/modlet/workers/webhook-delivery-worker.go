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
	"modlet/ent/webhookdelivery"
	"modlet/ent/webhookdeliveryattempt"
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

type WebhookDeliveryArgs struct {
	DeliveryId uuid.UUID `json:"delivery_id"`
}

func (WebhookDeliveryArgs) Kind() string {
	return "webhook_delivery"
}

func (WebhookDeliveryArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: WebhookQueue}
}

// NotifyWebhooks records one delivery of each event per active webhook that
// receives it, the report's own and the global ones, and enqueues a job for
// each, so an endpoint that is down delays no other.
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
	var deliveries []*ent.WebhookDeliveryCreate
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
			deliveries = append(deliveries, client.WebhookDelivery.Create().
				SetEventID(eventId).
				SetEventType(event.Type).
				SetBody(body).
				SetWebhookID(target.ID).
				SetReportID(event.ReportId))
		}
	}
	if len(deliveries) == 0 {
		return nil
	}

	saved, err := client.WebhookDelivery.CreateBulk(deliveries...).Save(ctx)
	if err != nil {
		return fmt.Errorf("recording webhook deliveries: %w", err)
	}
	params := make([]river.InsertManyParams, len(saved))
	for i, delivery := range saved {
		params[i] = river.InsertManyParams{Args: WebhookDeliveryArgs{DeliveryId: delivery.ID}}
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

// WebhookDeliveryWorker posts an event to one webhook and records the attempt.
// Anything but a 2xx answer fails the attempt, and River retries it with a
// growing backoff for days, so an endpoint that was down still gets the event.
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

// Work ends successfully for a delivery already settled, which happens when
// River retries a job whose record committed before the job was completed.
func (w *WebhookDeliveryWorker) Work(ctx context.Context, job *river.Job[WebhookDeliveryArgs]) error {
	delivery, err := w.load(ctx, job.Args.DeliveryId)
	if err != nil {
		return err
	}
	if delivery == nil || delivery.Status != webhookdelivery.StatusPending {
		log.Info("skipping a delivery that is gone or settled", "delivery_id", job.Args.DeliveryId)
		return nil
	}
	target := delivery.Edges.Webhook
	if target.Status != webhook.StatusActive {
		log.Info("skipping a delivery to an inactive webhook", "webhook_id", target.ID, "delivery_id", delivery.ID)
		return w.skip(ctx, delivery)
	}

	attempt := w.deliver(ctx, target, delivery)
	final := attempt.err == nil || attempt.permanent || job.Attempt >= job.MaxAttempts
	if err := w.record(ctx, delivery, attempt, final); err != nil {
		log.Errorf("recording an attempt of delivery %s: %v", delivery.ID, err)
		if attempt.err == nil {
			return err
		}
	}
	if attempt.permanent {
		return river.JobCancel(attempt.err)
	}
	return attempt.err
}

func (w *WebhookDeliveryWorker) load(ctx context.Context, deliveryId uuid.UUID) (*ent.WebhookDelivery, error) {
	var delivery *ent.WebhookDelivery
	err := w.uow.Read(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		delivery, err = client.WebhookDelivery.Query().
			Where(webhookdelivery.ID(deliveryId)).
			WithWebhook().
			Only(ctx)
		if ent.IsNotFound(err) {
			return nil
		}
		return err
	})
	return delivery, err
}

func (w *WebhookDeliveryWorker) skip(ctx context.Context, delivery *ent.WebhookDelivery) error {
	return w.uow.Write(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		return client.WebhookDelivery.Update().
			Where(webhookdelivery.ID(delivery.ID), webhookdelivery.StatusEQ(webhookdelivery.StatusPending)).
			SetStatus(webhookdelivery.StatusSkipped).
			Exec(ctx)
	})
}

// deliveryAttempt is what one POST of a delivery learned. A permanent failure
// would fail the same way on every retry.
type deliveryAttempt struct {
	startedAt      time.Time
	finishedAt     time.Time
	responseStatus *int
	err            error
	permanent      bool
}

// deliver signs with the webhook's current secret, so a rotated secret stops
// signing at once, retries of earlier events included.
func (w *WebhookDeliveryWorker) deliver(ctx context.Context, target *ent.Webhook, delivery *ent.WebhookDelivery) *deliveryAttempt {
	attempt := &deliveryAttempt{startedAt: time.Now().UTC()}
	defer func() { attempt.finishedAt = time.Now().UTC() }()

	signature, err := notification.Sign(target.Secret, delivery.EventID.String(), attempt.startedAt, delivery.Body)
	if err != nil {
		attempt.err, attempt.permanent = fmt.Errorf("signing a delivery to webhook %s: %w", target.Name, err), true
		return attempt
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, target.URL, bytes.NewReader(delivery.Body))
	if err != nil {
		attempt.err = fmt.Errorf("building a delivery to webhook %s: %w", target.Name, err)
		return attempt
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("webhook-id", delivery.EventID.String())
	request.Header.Set("webhook-timestamp", strconv.FormatInt(attempt.startedAt.Unix(), 10))
	request.Header.Set("webhook-signature", signature)

	response, err := w.httpClient.Do(request)
	if err != nil {
		attempt.err = fmt.Errorf("delivering to webhook %s: %w", target.Name, err)
		return attempt
	}
	defer response.Body.Close()
	io.Copy(io.Discard, io.LimitReader(response.Body, 64<<10))
	attempt.responseStatus = &response.StatusCode
	if response.StatusCode < 200 || response.StatusCode > 299 {
		attempt.err = fmt.Errorf("webhook %s answered %s", target.Name, response.Status)
	}
	return attempt
}

// attemptRecordTimeout bounds recording an attempt on a context of its own,
// since the failure being recorded is often the job's own context ending.
const attemptRecordTimeout = 10 * time.Second

// record settles the delivery on its final attempt: the first that succeeds,
// or the last River will make.
func (w *WebhookDeliveryWorker) record(ctx context.Context, delivery *ent.WebhookDelivery, attempt *deliveryAttempt, final bool) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), attemptRecordTimeout)
	defer cancel()

	return w.uow.Write(ctx, func(ctx context.Context) error {
		client, err := uow.Client(ctx)
		if err != nil {
			return err
		}
		create := client.WebhookDeliveryAttempt.Create().
			SetDeliveryID(delivery.ID).
			SetStatus(webhookdeliveryattempt.StatusSucceeded).
			SetNillableResponseStatus(attempt.responseStatus).
			SetStartedAt(attempt.startedAt).
			SetFinishedAt(attempt.finishedAt)
		if attempt.err != nil {
			create.SetStatus(webhookdeliveryattempt.StatusFailed).SetError(attempt.err.Error())
		}
		if err := create.Exec(ctx); err != nil {
			return err
		}
		if !final {
			return nil
		}
		status := webhookdelivery.StatusSucceeded
		if attempt.err != nil {
			status = webhookdelivery.StatusFailed
		}
		return client.WebhookDelivery.Update().
			Where(webhookdelivery.ID(delivery.ID), webhookdelivery.StatusEQ(webhookdelivery.StatusPending)).
			SetStatus(status).
			Exec(ctx)
	})
}
