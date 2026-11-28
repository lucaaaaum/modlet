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
		varchar(field.String("name"), 100).Unique(),
		varchar(field.String("description"), 500).Optional(),
		varchar(field.String("url"), 200).Unique(),
		field.Enum("status").Values("active", "inactive").Default("active"),
	}
}

// Edges of the MCPServer.
func (MCPServer) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("report", Report.Type).Ref("mcp_servers"),
		edge.From("profiles", Profile.Type).Ref("mcp_servers"),
		edge.From("report_configurations", ReportConfiguration.Type).Ref("mcp_servers"),
		edge.From("mcp_tool", MCPTool.Type).Ref("mcp_server"),
	}
}
