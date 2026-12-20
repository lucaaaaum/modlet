package schema

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Token holds the schema definition for the Token entity.
type Token struct {
	ent.Schema
}

// Mixin of the Token.
func (Token) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

// Fields of the Token. Only the hash of the secret is stored, and a token
// without expires_at never expires.
func (Token) Fields() []ent.Field {
	return []ent.Field{
		varchar(field.String("name"), 100).Match(regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)).Unique().Immutable(),
		field.Bytes("token_hash").Unique().Immutable().Sensitive(),
		field.Time("expires_at").Optional().Nillable().Immutable(),
		field.Enum("status").Values("active", "revoked").Default("active"),
		field.Time("revoked_at").Optional().Nillable(),
		// Written by the usage flush in SQL, so a use doesn't count as a change
		// in updated_at.
		field.Time("last_used_at").Optional().Nillable(),
		field.UUID("group_id", uuid.UUID{}).Immutable(),
	}
}

// Edges of the Token.
func (Token) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("group", Group.Type).Ref("tokens").Field("group_id").Unique().Required().Immutable(),
	}
}

// Hooks of the Token.
func (Token) Hooks() []ent.Hook {
	return []ent.Hook{revocationIsFinal}
}

// revocationIsFinal keeps a revoked token revoked: tokens are usually revoked
// because they leaked, and bringing one back would hand access back to whoever
// holds it.
func revocationIsFinal(next ent.Mutator) ent.Mutator {
	return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
		if !m.Op().Is(ent.OpCreate) {
			if status, ok := m.Field("status"); ok && fmt.Sprint(status) != "revoked" {
				return nil, errors.New("a revoked token can't be reactivated")
			}
		}
		return next.Mutate(ctx, m)
	})
}

// Annotations of the Token.
func (Token) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Checks(map[string]string{
			"tokens_revoked_at_iff_revoked": "(status = 'revoked') = (revoked_at IS NOT NULL)",
		}),
	}
}
