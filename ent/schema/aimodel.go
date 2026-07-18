package schema

import (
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
		field.UUID("id", uuid.UUID{}).Default(func() uuid.UUID {
			id, _ := uuid.NewV7()
			return id
		}),
		field.Enum("provider").Values("openai", "anthropic", "google", "ollama", "custom"),
		field.String("model").NotEmpty(),
		field.String("version").Optional(),
		field.String("name").NotEmpty().Unique(),
		field.String("description").Optional(),
		field.String("url").NotEmpty().Unique(),
		field.Bool("supports_mcp").Default(false),
		field.Enum("status").Values("active", "inactive").Default("active"),
		field.String("api_key").Optional(),
	}
}

// Edges of the AIModel.
func (AIModel) Edges() []ent.Edge {
	return nil
}
