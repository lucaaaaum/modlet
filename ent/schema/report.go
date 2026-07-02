package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Report holds the schema definition for the Report entity.
type Report struct {
	ent.Schema
}

// Fields of the Report.
func (Report) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(func() uuid.UUID {
			id, _ := uuid.NewV7()
			return id
		}),
		field.Enum("severity").Values("low", "medium", "high", "extreme").Default("medium"),
		field.JSON("payload", []byte{}).Default([]byte("{}")),
		field.Time("created_at").Default(func() time.Time { return time.Now().UTC() }),
		field.Time("reviewed_at").Optional().Nillable(),
		field.Time("resolved_at").Optional().Nillable(),
		field.Enum("status").Values("pending", "reviewed", "resolved", "canceled").Default("pending"),
	}
}

// Edges of the Report.
func (Report) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("ai_model", AIModel.Type).Unique().Required(),
		edge.To("review", Review.Type).Unique(),
		edge.To("category", ReportCategory.Type).Unique(),
		edge.To("mcp_servers", MCPServer.Type),
	}
}
