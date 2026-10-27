package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// MCPServer holds the schema definition for the MCPServer entity.
type MCPServer struct {
	ent.Schema
}

// Mixin of the MCPServer.
func (MCPServer) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

// Fields of the MCPServer.
func (MCPServer) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").MaxLen(100).Unique(),
		field.String("description").MaxLen(500).Optional(),
		field.String("url").MaxLen(200).Unique(),
		field.Enum("status").Values("active", "inactive").Default("active"),
	}
}

// Edges of the MCPServer.
func (MCPServer) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("report", Report.Type).Ref("mcp_servers"),
		edge.From("profiles", Profile.Type).Ref("mcp_servers"),
		edge.From("mcp_tool", MCPTool.Type).Ref("mcp_server"),
	}
}
