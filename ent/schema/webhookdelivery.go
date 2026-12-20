package schema

import (
	"modlet/internal/domain/notification"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// WebhookDelivery holds the schema definition for the WebhookDelivery entity.
type WebhookDelivery struct {
	ent.Schema
}

// Mixin of the WebhookDelivery.
func (WebhookDelivery) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

// Fields of the WebhookDelivery. The body is kept as bytes, so every attempt
// signs and sends exactly what was built when the event happened, whatever
// PostgreSQL would do to it as JSON.
func (WebhookDelivery) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("event_id", uuid.UUID{}).Immutable(),
		field.Enum("event_type").GoType(notification.EventType("")).Immutable(),
		field.Bytes("body").Immutable(),
		field.Enum("status").Values("pending", "succeeded", "failed", "skipped").Default("pending"),
		field.UUID("webhook_id", uuid.UUID{}).Immutable(),
		field.UUID("report_id", uuid.UUID{}).Immutable(),
	}
}

// Edges of the WebhookDelivery.
func (WebhookDelivery) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("webhook", Webhook.Type).Ref("deliveries").Field("webhook_id").Unique().Required().Immutable(),
		edge.From("report", Report.Type).Ref("webhook_deliveries").Field("report_id").Unique().Required().Immutable(),
		edge.To("attempts", WebhookDeliveryAttempt.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}
