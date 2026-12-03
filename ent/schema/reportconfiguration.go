package schema

import (
	"modlet/internal/domain/ai"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// ReportConfiguration holds the schema definition for the ReportConfiguration entity.
type ReportConfiguration struct {
	ent.Schema
}

// Mixin of the ReportConfiguration.
func (ReportConfiguration) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

// Fields of the ReportConfiguration. It is the profile's setup with the
// request's overrides applied, kept immutable as the record of how the report
// was moderated. The model is the provider's own identifier for it; together
// with the provider's name it forms the "provider/model" reference.
func (ReportConfiguration) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("report_id", uuid.UUID{}).Immutable(),
		field.UUID("provider_id", uuid.UUID{}).Immutable(),
		varchar(field.String("model"), 200).NotEmpty().Immutable(),
		field.Enum("effort").GoType(ai.Effort("")).Optional().Nillable().Immutable(),
		varchar(field.String("system_prompt"), 20000).Optional().Immutable(),
		field.Bool("prompt_injection_guard").Immutable(),
		field.Int("max_steps").Range(1, 50).Default(10).Immutable(),
		outputSchema(field.Bytes("extra_review_schema")).Optional().Immutable(),
	}
}

// Edges of the ReportConfiguration.
func (ReportConfiguration) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("report", Report.Type).Ref("configuration").Field("report_id").Unique().Required().Immutable(),
		edge.To("provider", Provider.Type).Field("provider_id").Unique().Required().Immutable().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("mcp_servers", MCPServer.Type).Immutable(),
		edge.To("webhooks", Webhook.Type).Immutable(),
	}
}
