package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

const webhookDeliveryAttemptErrorMaxLen = 2000

// WebhookDeliveryAttempt holds the schema definition for the
// WebhookDeliveryAttempt entity.
type WebhookDeliveryAttempt struct {
	ent.Schema
}

// Mixin of the WebhookDeliveryAttempt.
func (WebhookDeliveryAttempt) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

// Fields of the WebhookDeliveryAttempt. The response status is absent when no
// answer came back, such as on a timeout.
func (WebhookDeliveryAttempt) Fields() []ent.Field {
	return []ent.Field{
		field.Enum("status").Values("succeeded", "failed").Immutable(),
		field.Int("response_status").Optional().Nillable().Immutable(),
		varchar(field.String("error"), webhookDeliveryAttemptErrorMaxLen).Optional().Nillable().Immutable(),
		field.Time("started_at").Immutable(),
		field.Time("finished_at").Immutable(),
		field.UUID("delivery_id", uuid.UUID{}).Immutable(),
	}
}

// Edges of the WebhookDeliveryAttempt.
func (WebhookDeliveryAttempt) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("delivery", WebhookDelivery.Type).Ref("attempts").Field("delivery_id").Unique().Required().Immutable(),
	}
}

// Hooks of the WebhookDeliveryAttempt.
func (WebhookDeliveryAttempt) Hooks() []ent.Hook {
	return []ent.Hook{truncateField("error", webhookDeliveryAttemptErrorMaxLen)}
}

// Annotations of the WebhookDeliveryAttempt.
func (WebhookDeliveryAttempt) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Checks(map[string]string{
			"webhook_delivery_attempts_error_iff_failed": "(status = 'failed') = (error IS NOT NULL)",
		}),
	}
}
