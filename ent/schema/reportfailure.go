package schema

import (
	"context"
	"unicode/utf8"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

const reportFailureDescriptionMaxLen = 2000

// ReportFailure holds the schema definition for the ReportFailure entity.
type ReportFailure struct {
	ent.Schema
}

// Mixin of the ReportFailure.
func (ReportFailure) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

// Fields of the ReportFailure.
func (ReportFailure) Fields() []ent.Field {
	return []ent.Field{
		field.Enum("kind").Values("attempt", "final").Immutable(),
		varchar(field.String("description"), reportFailureDescriptionMaxLen).Immutable(),
		field.UUID("report_id", uuid.UUID{}).Immutable(),
	}
}

// Edges of the ReportFailure.
func (ReportFailure) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("report", Report.Type).Ref("failures").Field("report_id").Unique().Required().Immutable(),
	}
}

// Hooks of the ReportFailure.
func (ReportFailure) Hooks() []ent.Hook {
	return []ent.Hook{truncateDescription}
}

// truncateDescription keeps a failure recordable however long its error
// message, which can be as long as a provider's whole response.
func truncateDescription(next ent.Mutator) ent.Mutator {
	return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
		if value, ok := m.Field("description"); ok {
			if description, ok := value.(string); ok {
				if err := m.SetField("description", truncate(description, reportFailureDescriptionMaxLen)); err != nil {
					return nil, err
				}
			}
		}
		return next.Mutate(ctx, m)
	})
}

// truncate cuts at a rune boundary, because ent's length validator counts
// bytes while PostgreSQL's varchar counts characters.
func truncate(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	end := maxBytes
	for end > 0 && !utf8.RuneStart(s[end]) {
		end--
	}
	return s[:end]
}
