package schema

import (
	"modlet/internal/infrastructure/persistence"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// MCPTool holds the schema definition for the MCPTool entity.
type MCPTool struct {
	ent.Schema
}

// Fields of the MCPTool.
func (MCPTool) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(persistence.GenerateId).Immutable(),
		field.String("name").MaxLen(250).Unique().NotEmpty().Immutable(),
		field.String("description").MaxLen(500).Optional(),
		field.String("version").MaxLen(50).NotEmpty().Immutable(),
	}
}

// Edges of the MCPTool.
func (MCPTool) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("mcp_server", MCPServer.Type).Unique().Required().Immutable(),
		edge.From("mcp_tool_call", MCPToolCall.Type).Ref("mcp_tool").Immutable(),
	}
}
