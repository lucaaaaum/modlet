package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

const mcpToolCallResultMaxLen = 10000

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
		field.JSON("arguments", map[string]any{}).Optional().Immutable(),
		field.Enum("status").Values("succeeded", "failed").Immutable(),
		varchar(field.String("result"), mcpToolCallResultMaxLen).Immutable(),
		field.Time("started_at").Immutable(),
		field.Time("finished_at").Immutable(),
		field.UUID("mcp_tool_id", uuid.UUID{}).Immutable(),
		field.UUID("attempt_id", uuid.UUID{}).Immutable(),
	}
}

// Edges of the MCPToolCall.
func (MCPToolCall) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("mcp_tool", MCPTool.Type).Field("mcp_tool_id").Unique().Required().Immutable().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.From("attempt", ReportAttempt.Type).Ref("mcp_tool_calls").Field("attempt_id").Unique().Required().Immutable(),
	}
}

// Hooks of the MCPToolCall.
func (MCPToolCall) Hooks() []ent.Hook {
	return []ent.Hook{truncateField("result", mcpToolCallResultMaxLen)}
}
