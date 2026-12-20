package schema

import (
	"modlet/internal/domain/ai"
	"regexp"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// Provider holds the schema definition for the Provider entity.
type Provider struct {
	ent.Schema
}

// Mixin of the Provider.
func (Provider) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

// Fields of the Provider. The name prefixes model references
// ("provider/model"), so it can't contain a slash and never changes.
func (Provider) Fields() []ent.Field {
	return []ent.Field{
		varchar(field.String("name"), 50).Match(regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)).Unique().Immutable(),
		field.Enum("kind").GoType(ai.ProviderKind("")).Immutable(),
		varchar(field.String("description"), 500).Optional(),
		varchar(field.String("base_url"), 200).Optional(),
		field.Bytes("encrypted_api_key").Optional().Sensitive().Comment("The API key sealed with the encryption key: the API needs it back to call the provider, so it can't be hashed like a token."),
		field.Enum("status").Values("active", "inactive").Default("active"),
	}
}

// Edges of the Provider.
func (Provider) Edges() []ent.Edge {
	return nil
}
