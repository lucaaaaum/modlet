package notification

import (
	"encoding/json"
	"modlet/ent"
	"modlet/ent/webhook"
	"modlet/ent/webhookdelivery"
	"modlet/ent/webhookdeliveryattempt"
	"modlet/internal/domain/notification"
	"time"

	"github.com/google/uuid"
)

type WebhookDto struct {
	Id          uuid.UUID                `json:"id" doc:"Unique identifier of the webhook (UUIDv7)"`
	Name        string                   `json:"name" doc:"Unique name of the webhook"`
	URL         string                   `json:"url" doc:"Endpoint that receives the deliveries"`
	Description string                   `json:"description,omitempty" doc:"Free-text description of the webhook"`
	Status      webhook.Status           `json:"status" enum:"active,inactive" doc:"Inactive webhooks receive no deliveries, not even those of reports registered while they were active"`
	Global      bool                     `json:"global" doc:"Whether the webhook receives the events of every report"`
	Events      []notification.EventType `json:"events" doc:"Events the webhook receives"`
	CreatedAt   time.Time                `json:"created_at" doc:"When the webhook was registered (RFC 3339, UTC)"`
	UpdatedAt   time.Time                `json:"updated_at" doc:"When the webhook was last changed (RFC 3339, UTC)"`
}

func ToWebhookDto(entity *ent.Webhook) *WebhookDto {
	return &WebhookDto{
		Id:          entity.ID,
		Name:        entity.Name,
		URL:         entity.URL,
		Description: entity.Description,
		Status:      entity.Status,
		Global:      entity.Global,
		Events:      receivedEvents(entity.Events),
		CreatedAt:   entity.CreatedAt,
		UpdatedAt:   entity.UpdatedAt,
	}
}

// receivedEvents shows the defaults a webhook that chose no events receives,
// rather than an empty list that reads as receiving nothing.
func receivedEvents(events []notification.EventType) []notification.EventType {
	if len(events) == 0 {
		return notification.DefaultEvents
	}
	return events
}

type WebhookWithSecretDto struct {
	WebhookDto
	Secret string `json:"secret" doc:"Secret that signs the deliveries, following Standard Webhooks. It is shown only now: store it to verify the webhook-signature header"`
}

func ToWebhookWithSecretDto(entity *ent.Webhook) *WebhookWithSecretDto {
	return &WebhookWithSecretDto{WebhookDto: *ToWebhookDto(entity), Secret: entity.Secret}
}

type WebhookDeliveryDto struct {
	Id        uuid.UUID              `json:"id" doc:"Unique identifier of the delivery (UUIDv7)"`
	WebhookId uuid.UUID              `json:"webhook_id" doc:"Webhook the event is delivered to"`
	ReportId  uuid.UUID              `json:"report_id" doc:"Report the event is about"`
	EventId   uuid.UUID              `json:"event_id" doc:"Identifier of the event, sent as the webhook-id header and shared by its deliveries to every webhook"`
	EventType notification.EventType `json:"event_type" doc:"Type of the event"`
	Status    webhookdelivery.Status `json:"status" enum:"pending,succeeded,failed,skipped" doc:"pending while modlet still tries; failed once it gave up; skipped when the webhook was inactive by the time of the delivery"`
	CreatedAt time.Time              `json:"created_at" doc:"When the event happened (RFC 3339, UTC)"`
	UpdatedAt time.Time              `json:"updated_at" doc:"When the delivery last changed status (RFC 3339, UTC)"`
}

func ToWebhookDeliveryDto(entity *ent.WebhookDelivery) *WebhookDeliveryDto {
	return &WebhookDeliveryDto{
		Id:        entity.ID,
		WebhookId: entity.WebhookID,
		ReportId:  entity.ReportID,
		EventId:   entity.EventID,
		EventType: entity.EventType,
		Status:    entity.Status,
		CreatedAt: entity.CreatedAt,
		UpdatedAt: entity.UpdatedAt,
	}
}

type WebhookDeliveryDetailsDto struct {
	WebhookDeliveryDto
	Body     json.RawMessage             `json:"body" doc:"The event exactly as it was signed and sent"`
	Attempts []WebhookDeliveryAttemptDto `json:"attempts" doc:"Every attempt to post the event, in the order they were made"`
}

// ToWebhookDeliveryDetailsDto takes the delivery with its attempts loaded.
func ToWebhookDeliveryDetailsDto(entity *ent.WebhookDelivery) *WebhookDeliveryDetailsDto {
	dto := &WebhookDeliveryDetailsDto{
		WebhookDeliveryDto: *ToWebhookDeliveryDto(entity),
		Body:               entity.Body,
		Attempts:           make([]WebhookDeliveryAttemptDto, len(entity.Edges.Attempts)),
	}
	for i, attempt := range entity.Edges.Attempts {
		dto.Attempts[i] = WebhookDeliveryAttemptDto{
			Id:             attempt.ID,
			Status:         attempt.Status,
			ResponseStatus: attempt.ResponseStatus,
			Error:          attempt.Error,
			StartedAt:      attempt.StartedAt,
			FinishedAt:     attempt.FinishedAt,
		}
	}
	return dto
}

type WebhookDeliveryAttemptDto struct {
	Id             uuid.UUID                     `json:"id" doc:"Unique identifier of the attempt (UUIDv7)"`
	Status         webhookdeliveryattempt.Status `json:"status" enum:"succeeded,failed" doc:"succeeded when the webhook answered with a 2xx status"`
	ResponseStatus *int                          `json:"response_status,omitempty" doc:"HTTP status the webhook answered with; absent when no answer came back, such as on a timeout"`
	Error          *string                       `json:"error,omitempty" doc:"What went wrong, cut to 2000 bytes; only on failed attempts"`
	StartedAt      time.Time                     `json:"started_at" doc:"When the event was posted (RFC 3339, UTC)"`
	FinishedAt     time.Time                     `json:"finished_at" doc:"When the answer came back or the attempt gave up (RFC 3339, UTC)"`
}
