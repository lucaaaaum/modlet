package schema

import (
	"modlet/internal/infrastructure/persistence"
	"modlet/internal/infrastructure/time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// MCPToolCall holds the schema definition for the MCPToolCall entity.
type MCPToolCall struct {
	ent.Schema
}

// Fields of the MCPToolCall.
func (MCPToolCall) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(persistence.GenerateId).Immutable(),
		field.Time("timestamp").Default(time.NowUTC).Immutable(),
	}
}

// Edges of the MCPToolCall.
func (MCPToolCall) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("mcp_tool", MCPTool.Type).Unique().Required().Immutable(),
	}
}
