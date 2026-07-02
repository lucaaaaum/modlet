package schema

import (
	"entgo.io/ent"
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
		field.UUID("id", uuid.UUID{}).Default(func() uuid.UUID {
			id, _ := uuid.NewV7()
			return id
		}),
		field.String("name").MaxLen(100).Unique(),
		field.String("description").MaxLen(500).Optional(),
	}
}

// Edges of the ReportCategory.
func (ReportCategory) Edges() []ent.Edge {
	return nil
}
