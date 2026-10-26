package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// AIModel holds the schema definition for the AIModel entity.
type AIModel struct {
	ent.Schema
}

// Mixin of the AIModel.
func (AIModel) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

// Fields of the AIModel.
func (AIModel) Fields() []ent.Field {
	return []ent.Field{
		field.Enum("provider").Values("openai", "anthropic", "google", "ollama", "custom").Immutable(),
		field.String("model").MaxLen(100).NotEmpty().Immutable(),
		field.String("model_tag").MaxLen(100).Optional().Immutable(),
		field.Int("version").Default(1).Immutable(),
		field.String("name").MaxLen(100).NotEmpty().Immutable(),
		field.String("description").MaxLen(500).Optional().Immutable(),
		field.String("url").MaxLen(200).Optional().Immutable(),
		field.Bool("supports_mcp").Default(false).Immutable(),
		field.String("api_key").MaxLen(500).Optional().Sensitive().Immutable(),
		field.Enum("status").Values("active", "inactive").Default("active"),
	}
}

// Edges of the AIModel.
func (AIModel) Edges() []ent.Edge {
	return nil
}
