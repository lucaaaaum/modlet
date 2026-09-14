package schema

import (
	"modlet/internal/infrastructure/persistence"
	"modlet/internal/infrastructure/time"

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
		field.UUID("id", uuid.UUID{}).Default(persistence.GenerateId),
		field.Enum("severity").Values("low", "medium", "high", "extreme").Default("medium"),
		field.JSON("payload", []byte{}).Default([]byte("{}")),
		field.Time("created_at").Default(time.NowUTC),
		field.Time("reviewed_at").Optional().Nillable(),
		field.Time("resolved_at").Optional().Nillable(),
		field.Enum("status").Values("pending", "reviewed", "resolved", "canceled").Default("pending"),
	}
}

// Edges of the Report.
func (Report) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("mcp_servers", MCPServer.Type),
		edge.To("category", ReportCategory.Type).Unique(),
		edge.To("reviews", Review.Type),
		edge.To("ai_model", AIModel.Type).Unique().Required().Immutable(),
	}
}
