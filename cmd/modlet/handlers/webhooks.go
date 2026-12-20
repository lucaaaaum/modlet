package handlers

import (
	"context"
	"fmt"
	"modlet/ent"
	"modlet/ent/webhook"
	"modlet/ent/webhookdelivery"
	"modlet/ent/webhookdeliveryattempt"
	appnotification "modlet/internal/application/notification"
	"modlet/internal/application/uow"
	domainaccess "modlet/internal/domain/access"
	"modlet/internal/domain/notification"
	"net/http"
	"slices"
	"strings"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
)

type WebhookHandler struct {
	uow *uow.Manager
}

func NewWebhookHandler(uow *uow.Manager) *WebhookHandler {
	return &WebhookHandler{
		uow: uow,
	}
}

func (h *WebhookHandler) MapEndpoints(api huma.API) {
	webhooks := huma.NewGroup(api, "/webhooks")
	webhooks.UseSimpleModifier(func(o *huma.Operation) {
		o.Tags = append(o.Tags, "Webhooks")
	})
	read, write := newReadWriteRouters(webhooks, h.uow, domainaccess.ResourceWebhooks)
	post(write, "", h.AddWebhook, func(o *huma.Operation) {
		o.Summary = "Add a new webhook"
		o.Description = "Registers an endpoint that profiles and reports can choose to be told about reviewed and failed reports. The response is the only one that shows the secret signing the deliveries."
		o.DefaultStatus = http.StatusCreated
	})
	get(read, "", h.ListWebhooks, func(o *huma.Operation) {
		o.Summary = "List all webhooks"
		o.Description = "Lists every webhook registered, newest first. Secrets are never returned."
	})
	get(read, "/{id}", h.GetWebhookById, func(o *huma.Operation) {
		o.Summary = "Get a webhook by ID"
		o.Description = "Retrieves a webhook by its unique identifier. Its secret is never returned."
	})
	patch(write, "/{id}", h.UpdateWebhook, func(o *huma.Operation) {
		o.Summary = "Update a webhook"
		o.Description = "Changes a webhook's URL or description, or activates or deactivates it. Omitted fields are kept."
	})
	post(write, "/{id}/rotate-secret", h.RotateWebhookSecret, func(o *huma.Operation) {
		o.Summary = "Rotate a webhook's secret"
		o.Description = "Replaces the secret signing a webhook's deliveries, for when it leaked. The old secret stops working at once, even for retries of earlier deliveries, and the new one is shown only in this response."
	})
	get(read, "/{id}/deliveries", h.ListWebhookDeliveries, func(o *huma.Operation) {
		o.Summary = "List the deliveries of a webhook"
		o.Description = "Lists the events sent or to be sent to a webhook, newest first, with whether each one reached it."
	})
	get(read, "/{id}/deliveries/{deliveryId}", h.GetWebhookDeliveryById, func(o *huma.Operation) {
		o.Summary = "Get a delivery of a webhook"
		o.Description = "Retrieves one delivery of a webhook with the event it carries and every attempt to post it."
	})
}

type AddWebhookRequest struct {
	Body struct {
		Name        string                   `json:"name" minLength:"1" maxLength:"100" pattern:"^[a-z0-9][a-z0-9_-]*$" doc:"Unique name of the webhook"`
		URL         string                   `json:"url" format:"uri" maxLength:"2000" doc:"Endpoint that receives the deliveries. Must use https, or http on localhost"`
		Description string                   `json:"description,omitempty" maxLength:"500" doc:"Free-text description of the webhook"`
		Global      bool                     `json:"global,omitempty" doc:"Whether the webhook receives the events of every report. A global webhook can't be attached to profiles or reports"`
		Events      []notification.EventType `json:"events,omitempty" enum:"report.registered,report.reviewed,report.failed,report.canceled,report.reprocessed,attempt.finished,tool_call.finished" doc:"Events the webhook receives; leave it out for report.reviewed and report.failed"`
	}
}

type WebhookWithSecretResponse struct {
	Body *appnotification.WebhookWithSecretDto
}

func (h *WebhookHandler) AddWebhook(ctx context.Context, request *AddWebhookRequest) (*WebhookWithSecretResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	newWebhook, err := client.Webhook.Create().
		SetName(request.Body.Name).
		SetURL(request.Body.URL).
		SetDescription(request.Body.Description).
		SetSecret(notification.NewSecret()).
		SetGlobal(request.Body.Global).
		SetEvents(distinctEvents(request.Body.Events)).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return &WebhookWithSecretResponse{Body: appnotification.ToWebhookWithSecretDto(newWebhook)}, nil
}

// distinctEvents keeps the first mention of each event, and returns an empty
// list rather than nil, which ent would store as no change.
func distinctEvents(events []notification.EventType) []notification.EventType {
	distinct := []notification.EventType{}
	for _, event := range events {
		if !slices.Contains(distinct, event) {
			distinct = append(distinct, event)
		}
	}
	return distinct
}

func (h *WebhookHandler) ListWebhooks(ctx context.Context, request *PageRequest) (*PageResponse[*appnotification.WebhookDto], error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	query := client.Webhook.Query()
	totalCount, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}

	webhooks, err := query.
		Order(webhook.ByID(entsql.OrderDesc())).
		Offset(request.Offset).
		Limit(request.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}

	webhookDtos := make([]*appnotification.WebhookDto, len(webhooks))
	for i, webhookEntity := range webhooks {
		webhookDtos[i] = appnotification.ToWebhookDto(webhookEntity)
	}
	return &PageResponse[*appnotification.WebhookDto]{
		Body: PageBody[*appnotification.WebhookDto]{
			TotalCount: totalCount,
			Items:      webhookDtos,
		},
	}, nil
}

type WebhookByIdRequest struct {
	Id uuid.UUID `path:"id" doc:"Unique identifier of the webhook (UUIDv7)"`
}

type WebhookResponse struct {
	Body *appnotification.WebhookDto
}

func (h *WebhookHandler) GetWebhookById(ctx context.Context, request *WebhookByIdRequest) (*WebhookResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	webhookEntity, err := client.Webhook.Get(ctx, request.Id)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("Webhook not found")
	}
	if err != nil {
		return nil, err
	}

	return &WebhookResponse{Body: appnotification.ToWebhookDto(webhookEntity)}, nil
}

type UpdateWebhookRequest struct {
	Id   uuid.UUID `path:"id" doc:"Unique identifier of the webhook (UUIDv7)"`
	Body struct {
		URL         *string                   `json:"url,omitempty" format:"uri" maxLength:"2000" doc:"Endpoint that receives the deliveries. Must use https, or http on localhost"`
		Description *string                   `json:"description,omitempty" maxLength:"500" doc:"Free-text description of the webhook"`
		Status      *webhook.Status           `json:"status,omitempty" enum:"active,inactive" doc:"Inactive webhooks receive no deliveries"`
		Global      *bool                     `json:"global,omitempty" doc:"Whether the webhook receives the events of every report. Profiles it was attached to before keep it, without sending it anything more"`
		Events      *[]notification.EventType `json:"events,omitempty" enum:"report.registered,report.reviewed,report.failed,report.canceled,report.reprocessed,attempt.finished,tool_call.finished" doc:"Events the webhook receives, replacing its list; an empty list restores report.reviewed and report.failed"`
	}
}

func (h *WebhookHandler) UpdateWebhook(ctx context.Context, request *UpdateWebhookRequest) (*WebhookResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	update := client.Webhook.UpdateOneID(request.Id).
		SetNillableURL(request.Body.URL).
		SetNillableDescription(request.Body.Description).
		SetNillableStatus(request.Body.Status).
		SetNillableGlobal(request.Body.Global)
	if request.Body.Events != nil {
		update.SetEvents(distinctEvents(*request.Body.Events))
	}
	updatedWebhook, err := update.
		Save(ctx)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("Webhook not found")
	}
	if err != nil {
		return nil, err
	}

	return &WebhookResponse{Body: appnotification.ToWebhookDto(updatedWebhook)}, nil
}

func (h *WebhookHandler) RotateWebhookSecret(ctx context.Context, request *WebhookByIdRequest) (*WebhookWithSecretResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	updatedWebhook, err := client.Webhook.UpdateOneID(request.Id).
		SetSecret(notification.NewSecret()).
		Save(ctx)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("Webhook not found")
	}
	if err != nil {
		return nil, err
	}

	return &WebhookWithSecretResponse{Body: appnotification.ToWebhookWithSecretDto(updatedWebhook)}, nil
}

type ListWebhookDeliveriesRequest struct {
	PageRequest
	Id       uuid.UUID              `path:"id" doc:"Unique identifier of the webhook (UUIDv7)"`
	Status   webhookdelivery.Status `query:"status" required:"false" enum:"pending,succeeded,failed,skipped" doc:"Only return deliveries in this status"`
	ReportId uuid.UUID              `query:"report_id" required:"false" doc:"Only return deliveries of this report's events"`
}

func (h *WebhookHandler) ListWebhookDeliveries(ctx context.Context, request *ListWebhookDeliveriesRequest) (*PageResponse[*appnotification.WebhookDeliveryDto], error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	exists, err := client.Webhook.Query().Where(webhook.ID(request.Id)).Exist(ctx)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, huma.Error404NotFound("Webhook not found")
	}

	query := client.WebhookDelivery.Query().Where(webhookdelivery.WebhookID(request.Id))
	if request.Status != "" {
		query.Where(webhookdelivery.StatusEQ(request.Status))
	}
	if request.ReportId != uuid.Nil {
		query.Where(webhookdelivery.ReportID(request.ReportId))
	}
	totalCount, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, err
	}

	deliveries, err := query.
		Order(webhookdelivery.ByID(entsql.OrderDesc())).
		Offset(request.Offset).
		Limit(request.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}

	deliveryDtos := make([]*appnotification.WebhookDeliveryDto, len(deliveries))
	for i, delivery := range deliveries {
		deliveryDtos[i] = appnotification.ToWebhookDeliveryDto(delivery)
	}
	return &PageResponse[*appnotification.WebhookDeliveryDto]{
		Body: PageBody[*appnotification.WebhookDeliveryDto]{
			TotalCount: totalCount,
			Items:      deliveryDtos,
		},
	}, nil
}

type GetWebhookDeliveryByIdRequest struct {
	Id         uuid.UUID `path:"id" doc:"Unique identifier of the webhook (UUIDv7)"`
	DeliveryId uuid.UUID `path:"deliveryId" doc:"Unique identifier of the delivery (UUIDv7)"`
}

type WebhookDeliveryResponse struct {
	Body *appnotification.WebhookDeliveryDetailsDto
}

func (h *WebhookHandler) GetWebhookDeliveryById(ctx context.Context, request *GetWebhookDeliveryByIdRequest) (*WebhookDeliveryResponse, error) {
	client, err := uow.Client(ctx)
	if err != nil {
		return nil, err
	}

	delivery, err := client.WebhookDelivery.Query().
		Where(webhookdelivery.ID(request.DeliveryId), webhookdelivery.WebhookID(request.Id)).
		WithAttempts(func(query *ent.WebhookDeliveryAttemptQuery) {
			query.Order(webhookdeliveryattempt.ByStartedAt(), webhookdeliveryattempt.ByID())
		}).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, huma.Error404NotFound("Delivery not found")
	}
	if err != nil {
		return nil, err
	}

	return &WebhookDeliveryResponse{Body: appnotification.ToWebhookDeliveryDetailsDto(delivery)}, nil
}

// rejectGlobalWebhooks refuses to attach a global webhook, which receives the
// events of every report already: attached too, it would look as though only
// those reports reached it.
func rejectGlobalWebhooks(ctx context.Context, client *ent.Client, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	names, err := client.Webhook.Query().
		Where(webhook.IDIn(ids...), webhook.Global(true)).
		Select(webhook.FieldName).
		Strings(ctx)
	if err != nil {
		return err
	}
	if len(names) > 0 {
		return huma.Error422UnprocessableEntity(fmt.Sprintf("global webhooks receive every report's events and can't be attached: %s", strings.Join(names, ", ")))
	}
	return nil
}
