package notification

import (
	"modlet/ent"
	"modlet/ent/webhook"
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
