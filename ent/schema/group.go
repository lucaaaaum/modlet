package schema

import (
	"modlet/internal/domain/access"
	"regexp"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Group holds the schema definition for the Group entity.
type Group struct {
	ent.Schema
}

// Mixin of the Group.
func (Group) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

// Fields of the Group. A built-in group takes its permissions from
// access.BuiltinGroups, so its stored list stays empty.
func (Group) Fields() []ent.Field {
	return []ent.Field{
		varchar(field.String("name"), 100).Match(regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)).Unique().Immutable(),
		varchar(field.String("description"), 500).Optional(),
		field.JSON("permissions", access.Permissions{}).Optional(),
		field.Bool("builtin").Default(false).Immutable(),
	}
}

// Edges of the Group.
func (Group) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("tokens", Token.Type).
			Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}
