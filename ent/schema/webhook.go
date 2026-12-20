package schema

import (
	"modlet/internal/domain/notification"
	"regexp"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Webhook holds the schema definition for the Webhook entity.
type Webhook struct {
	ent.Schema
}

// Mixin of the Webhook.
func (Webhook) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

// Fields of the Webhook. The secret signs every delivery, so unlike a token's
// it is kept as is: modlet needs it, not just a way to recognize it.
func (Webhook) Fields() []ent.Field {
	return []ent.Field{
		varchar(field.String("name"), 100).Match(regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)).Unique().Immutable(),
		varchar(field.String("url"), 2000).Validate(notification.ValidateURL),
		varchar(field.String("description"), 500).Optional(),
		varchar(field.String("secret"), 100).Sensitive(),
		field.Enum("status").Values("active", "inactive").Default("active"),
		// A global webhook receives the events of every report, so it is never
		// attached to a profile or a report; links made before it became
		// global stay, and add nothing.
		field.Bool("global").Default(false),
		// The events the webhook receives; none means notification.DefaultEvents.
		field.JSON("events", []notification.EventType{}).Optional(),
	}
}

// Edges of the Webhook.
func (Webhook) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("profiles", Profile.Type).Ref("webhooks"),
		edge.From("report_configurations", ReportConfiguration.Type).Ref("webhooks"),
		edge.To("deliveries", WebhookDelivery.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}
