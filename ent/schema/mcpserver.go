package schema

import (
	"errors"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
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

// Fields of the MCPServer. Clients refer to a server by its Id or by its name,
// so the name never changes and never reads as an Id.
func (MCPServer) Fields() []ent.Field {
	return []ent.Field{
		varchar(field.String("name"), 100).Unique().Immutable().Validate(notAnId),
		varchar(field.String("description"), 500).Optional(),
		varchar(field.String("url"), 200).Unique(),
		field.Enum("status").Values("active", "inactive").Default("active"),
	}
}

// Edges of the MCPServer.
func (MCPServer) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("profiles", Profile.Type).Ref("mcp_servers"),
		edge.From("report_configurations", ReportConfiguration.Type).Ref("mcp_servers"),
		edge.From("mcp_tool", MCPTool.Type).Ref("mcp_server"),
	}
}

func notAnId(name string) error {
	if _, err := uuid.Parse(name); err == nil {
		return errors.New("must not be a UUID, which would read as an Id")
	}
	return nil
}
