package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// MCPToolCall holds the schema definition for the MCPToolCall entity.
type MCPToolCall struct {
	ent.Schema
}

// Mixin of the MCPToolCall.
func (MCPToolCall) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

// Fields of the MCPToolCall.
func (MCPToolCall) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("mcp_tool_id", uuid.UUID{}).Immutable(),
	}
}

// Edges of the MCPToolCall.
func (MCPToolCall) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("mcp_tool", MCPTool.Type).Field("mcp_tool_id").Unique().Required().Immutable().
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}
