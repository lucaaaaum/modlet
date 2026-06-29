package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Review holds the schema definition for the Review entity.
type Review struct {
	ent.Schema
}

// Fields of the Review.
func (Review) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(func() uuid.UUID {
			id, _ := uuid.NewV7()
			return id
		}),
		field.String("report_summary").MaxLen(500),
		field.String("review_summary").MaxLen(500),
		field.Enum("status").Values("inconclusive", "positive", "negative").Default("inconclusive"),
	}
}

// Edges of the Review.
func (Review) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("report", Report.Type).Ref("review").Unique().Required(),
	}
}
