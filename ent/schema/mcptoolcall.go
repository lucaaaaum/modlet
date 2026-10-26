package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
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
	return nil
}

// Edges of the MCPToolCall.
func (MCPToolCall) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("mcp_tool", MCPTool.Type).Unique().Required().Immutable().
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}
