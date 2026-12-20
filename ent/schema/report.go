package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Report holds the schema definition for the Report entity.
type Report struct {
	ent.Schema
}

// Mixin of the Report.
func (Report) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

// Fields of the Report.
func (Report) Fields() []ent.Field {
	return []ent.Field{
		field.JSON("payload", []byte{}).Default([]byte("{}")),
		field.Time("reviewed_at").Optional().Nillable(),
		field.Enum("status").Values("pending", "reviewed", "canceled", "failed").Default("pending"),
		field.UUID("profile_id", uuid.UUID{}).Optional().Nillable().Immutable(),
	}
}

// Edges of the Report.
func (Report) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("reviews", Review.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("attempts", ReportAttempt.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("profile", Profile.Type).Field("profile_id").Unique().Immutable().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("configuration", ReportConfiguration.Type).Unique().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("webhook_deliveries", WebhookDelivery.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

// Indexes of the Report. The status index serves the moderation sweep, which
// looks for pending reports among every job River gave up on.
func (Report) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("status"),
	}
}
