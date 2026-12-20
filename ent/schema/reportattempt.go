package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

const reportAttemptErrorMaxLen = 2000

// ReportAttempt holds the schema definition for the ReportAttempt entity.
type ReportAttempt struct {
	ent.Schema
}

// Mixin of the ReportAttempt.
func (ReportAttempt) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

// Fields of the ReportAttempt.
func (ReportAttempt) Fields() []ent.Field {
	return []ent.Field{
		field.Enum("status").Values("succeeded", "failed").Immutable(),
		varchar(field.String("error"), reportAttemptErrorMaxLen).Optional().Nillable().Immutable(),
		field.Time("started_at").Immutable(),
		field.Time("finished_at").Immutable(),
		field.UUID("report_id", uuid.UUID{}).Immutable(),
		field.Int64("input_tokens").Default(0).Immutable(),
		field.Int64("output_tokens").Default(0).Immutable(),
		field.Int64("reasoning_tokens").Default(0).Immutable(),
		field.Int64("cache_creation_tokens").Default(0).Immutable(),
		field.Int64("cache_read_tokens").Default(0).Immutable(),
	}
}

// Edges of the ReportAttempt.
func (ReportAttempt) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("report", Report.Type).Ref("attempts").Field("report_id").Unique().Required().Immutable(),
		edge.To("review", Review.Type).Unique().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("mcp_tool_calls", MCPToolCall.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

// Hooks of the ReportAttempt.
func (ReportAttempt) Hooks() []ent.Hook {
	return []ent.Hook{truncateField("error", reportAttemptErrorMaxLen)}
}

// Annotations of the ReportAttempt.
func (ReportAttempt) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Checks(map[string]string{
			"report_attempts_error_iff_failed": "(status = 'failed') = (error IS NOT NULL)",
		}),
	}
}
