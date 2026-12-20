package schema

import (
	"regexp"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// SystemSettings holds the schema definition for the SystemSettings entity:
// the settings changed through the API, in a single row. A field left unset
// keeps the value of the configuration file, the environment or the default,
// and a value the file or the environment sets wins over the one saved here.
type SystemSettings struct {
	ent.Schema
}

// Mixin of the SystemSettings.
func (SystemSettings) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

// Fields of the SystemSettings.
func (SystemSettings) Fields() []ent.Field {
	return []ent.Field{
		varchar(field.String("default_system_prompt"), 20000).Match(regexp.MustCompile(`\S`)).Optional().Nillable(),
		field.Bool("prompt_injection_guard").Optional().Nillable(),
		field.Int("retention_positive_days").Range(0, 3650).Optional().Nillable(),
		field.Int("retention_negative_days").Range(0, 3650).Optional().Nillable(),
		field.Int("retention_inconclusive_days").Range(0, 3650).Optional().Nillable(),
		field.Int("retention_unreviewed_days").Range(0, 3650).Optional().Nillable(),
	}
}
