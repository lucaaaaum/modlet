package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

const mcpToolDescriptionMaxLen = 2000

// MCPTool holds the schema definition for the MCPTool entity.
type MCPTool struct {
	ent.Schema
}

// Mixin of the MCPTool.
func (MCPTool) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

// Fields of the MCPTool.
func (MCPTool) Fields() []ent.Field {
	return []ent.Field{
		varchar(field.String("name"), 250).NotEmpty().Immutable(),
		varchar(field.String("description"), mcpToolDescriptionMaxLen).Optional(),
		field.JSON("input_schema", map[string]any{}).Optional(),
		field.Enum("status").Values("available", "unavailable").Default("available"),
		field.UUID("mcp_server_id", uuid.UUID{}).Immutable(),
	}
}

// Edges of the MCPTool.
func (MCPTool) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("mcp_server", MCPServer.Type).Field("mcp_server_id").Unique().Required().Immutable().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.From("mcp_tool_call", MCPToolCall.Type).Ref("mcp_tool").Immutable(),
	}
}

// Indexes of the MCPTool.
func (MCPTool) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("name").Edges("mcp_server").Unique(),
	}
}

// Hooks of the MCPTool.
func (MCPTool) Hooks() []ent.Hook {
	return []ent.Hook{truncateField("description", mcpToolDescriptionMaxLen)}
}
