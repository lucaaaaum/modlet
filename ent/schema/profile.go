package schema

import (
	"modlet/internal/domain/ai"
	"regexp"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Profile holds the schema definition for the Profile entity.
type Profile struct {
	ent.Schema
}

// Mixin of the Profile.
func (Profile) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

// Fields of the Profile. A profile is a named moderation setup clients can
// refer to instead of choosing a model themselves. Everything that changes how
// reports are moderated is immutable, so the reports that used a profile keep
// describing how they were moderated: create a new profile instead.
func (Profile) Fields() []ent.Field {
	return []ent.Field{
		varchar(field.String("name"), 100).Match(regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)).Unique().Immutable(),
		varchar(field.String("description"), 500).Optional(),
		varchar(field.String("model"), 200).NotEmpty().Immutable(),
		field.Enum("effort").GoType(ai.Effort("")).Optional().Nillable().Immutable(),
		varchar(field.String("system_prompt"), 20000).Optional().Immutable(),
		field.Bool("prompt_injection_guard").Optional().Nillable().Immutable(),
		field.Int("max_steps").Range(1, 50).Default(10).Immutable(),
		outputSchema(field.Bytes("extra_review_schema")).Optional().Immutable(),
		field.Enum("status").Values("active", "inactive").Default("active"),
		field.UUID("provider_id", uuid.UUID{}).Immutable(),
	}
}

// Edges of the Profile.
func (Profile) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("provider", Provider.Type).Field("provider_id").Unique().Required().Immutable().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("mcp_servers", MCPServer.Type),
		edge.To("webhooks", Webhook.Type),
	}
}
