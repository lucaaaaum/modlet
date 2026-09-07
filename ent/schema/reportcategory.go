package schema

import (
	"modlet/internal/infrastructure/persistence"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// ReportCategory holds the schema definition for the ReportCategory entity.
type ReportCategory struct {
	ent.Schema
}

// Fields of the ReportCategory.
func (ReportCategory) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(persistence.GenerateId),
		field.String("name").MaxLen(100).Unique(),
		field.String("description").MaxLen(500).Optional(),
	}
}

// Edges of the ReportCategory.
func (ReportCategory) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("report", Report.Type).Ref("category"),
	}
}
