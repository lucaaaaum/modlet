package notification

import (
	"modlet/ent"
	"modlet/ent/webhook"
	"time"

	"github.com/google/uuid"
)

type WebhookDto struct {
	Id          uuid.UUID      `json:"id" doc:"Unique identifier of the webhook (UUIDv7)"`
	Name        string         `json:"name" doc:"Unique name of the webhook"`
	URL         string         `json:"url" doc:"Endpoint that receives the deliveries"`
	Description string         `json:"description,omitempty" doc:"Free-text description of the webhook"`
	Status      webhook.Status `json:"status" enum:"active,inactive" doc:"Inactive webhooks receive no deliveries, not even those of reports registered while they were active"`
	CreatedAt   time.Time      `json:"created_at" doc:"When the webhook was registered (RFC 3339, UTC)"`
	UpdatedAt   time.Time      `json:"updated_at" doc:"When the webhook was last changed (RFC 3339, UTC)"`
}

func ToWebhookDto(entity *ent.Webhook) *WebhookDto {
	return &WebhookDto{
		Id:          entity.ID,
		Name:        entity.Name,
		URL:         entity.URL,
		Description: entity.Description,
		Status:      entity.Status,
		CreatedAt:   entity.CreatedAt,
		UpdatedAt:   entity.UpdatedAt,
	}
}

type WebhookWithSecretDto struct {
	WebhookDto
	Secret string `json:"secret" doc:"Secret that signs the deliveries, following Standard Webhooks. It is shown only now: store it to verify the webhook-signature header"`
}

func ToWebhookWithSecretDto(entity *ent.Webhook) *WebhookWithSecretDto {
	return &WebhookWithSecretDto{WebhookDto: *ToWebhookDto(entity), Secret: entity.Secret}
}
