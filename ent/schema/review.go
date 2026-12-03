package schema

import (
	"modlet/internal/domain/moderation"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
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
		varchar(field.String("report_summary"), moderation.SummaryMaxLen).Immutable(),
		varchar(field.String("review_summary"), moderation.SummaryMaxLen).Immutable(),
		field.Enum("status").GoType(moderation.Verdict("")).Default(string(moderation.VerdictInconclusive)).Immutable(),
		field.UUID("report_id", uuid.UUID{}).Immutable(),
		field.JSON("extra", map[string]any{}).Optional().Immutable(),
		field.UUID("attempt_id", uuid.UUID{}).Unique().Immutable(),
	}
}

// Edges of the Review.
func (Review) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("report", Report.Type).Ref("reviews").Field("report_id").Unique().Required().Immutable(),
		edge.From("attempt", ReportAttempt.Type).Ref("review").Field("attempt_id").Unique().Required().Immutable(),
	}
}

// Hooks of the Review.
func (Review) Hooks() []ent.Hook {
	return []ent.Hook{
		truncateField("report_summary", moderation.SummaryMaxLen),
		truncateField("review_summary", moderation.SummaryMaxLen),
	}
}
