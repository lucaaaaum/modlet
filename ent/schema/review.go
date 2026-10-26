package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Review holds the schema definition for the Review entity.
type Review struct {
	ent.Schema
}

// Mixin of the Review.
func (Review) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

// Fields of the Review.
func (Review) Fields() []ent.Field {
	return []ent.Field{
		field.String("report_summary").MaxLen(500).Immutable(),
		field.String("review_summary").MaxLen(500).Immutable(),
		field.Enum("status").Values("inconclusive", "positive", "negative").Default("inconclusive").Immutable(),
	}
}

// Edges of the Review.
func (Review) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("report", Report.Type).Ref("reviews").Unique().Required().Immutable(),
		edge.To("ai_model", AIModel.Type).Unique().Required().Immutable().
			Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}
