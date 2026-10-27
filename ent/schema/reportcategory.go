package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// ReportCategory holds the schema definition for the ReportCategory entity.
type ReportCategory struct {
	ent.Schema
}

// Mixin of the ReportCategory.
func (ReportCategory) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

// Fields of the ReportCategory.
func (ReportCategory) Fields() []ent.Field {
	return []ent.Field{
		varchar(field.String("name"), 100).Unique(),
		varchar(field.String("description"), 500).Optional(),
	}
}

// Edges of the ReportCategory.
func (ReportCategory) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("report", Report.Type).Ref("category"),
	}
}
