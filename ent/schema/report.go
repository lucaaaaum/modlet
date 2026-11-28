package schema

import (
	"modlet/internal/domain/ai"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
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

// Fields of the Report. The model is the provider's own identifier for it;
// together with the provider's name it forms the "provider/model" reference.
func (Report) Fields() []ent.Field {
	return []ent.Field{
		field.Enum("severity").Values("low", "medium", "high", "extreme").Default("medium"),
		field.JSON("payload", []byte{}).Default([]byte("{}")),
		field.Time("reviewed_at").Optional().Nillable(),
		field.Time("resolved_at").Optional().Nillable(),
		field.Enum("status").Values("pending", "reviewed", "resolved", "canceled").Default("pending"),
		varchar(field.String("model"), 200).NotEmpty().Immutable(),
		field.Enum("effort").GoType(ai.Effort("")).Optional().Nillable().Immutable(),
		field.UUID("category_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("provider_id", uuid.UUID{}).Immutable(),
		field.UUID("profile_id", uuid.UUID{}).Optional().Nillable().Immutable(),
	}
}

// Edges of the Report.
func (Report) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("mcp_servers", MCPServer.Type),
		edge.To("category", ReportCategory.Type).Field("category_id").Unique().
			Annotations(entsql.OnDelete(entsql.SetNull)),
		edge.To("reviews", Review.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("provider", Provider.Type).Field("provider_id").Unique().Required().Immutable().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("profile", Profile.Type).Field("profile_id").Unique().Immutable().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("configuration", ReportConfiguration.Type).Unique().
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}
