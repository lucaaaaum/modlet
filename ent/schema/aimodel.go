package schema

import (
	"modlet/internal/infrastructure/persistence"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// AIModel holds the schema definition for the AIModel entity.
type AIModel struct {
	ent.Schema
}

// Fields of the AIModel.
func (AIModel) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(persistence.GenerateId).Immutable(),
		field.Enum("provider").Values("openai", "anthropic", "google", "ollama", "custom").Immutable(),
		field.String("model").NotEmpty().Immutable(),
		field.String("model_tag").Optional().Immutable(),
		field.Int("version").Default(1).Immutable(),
		field.String("name").NotEmpty().Immutable(),
		field.String("description").Optional().Immutable(),
		field.String("url").Optional().Immutable(),
		field.Bool("supports_mcp").Default(false).Immutable(),
		field.String("api_key").Optional().Immutable(),
		field.Enum("status").Values("active", "inactive").Default("active"),
	}
}

// Edges of the AIModel.
func (AIModel) Edges() []ent.Edge {
	return nil
}
