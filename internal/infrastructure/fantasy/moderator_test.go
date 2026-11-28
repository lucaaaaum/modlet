package fantasy

import (
	"modlet/internal/domain/ai"
	"slices"
	"testing"
)

func TestToFantasySchemaRequiresEveryProperty(t *testing.T) {
	schema := &ai.OutputSchema{Type: ai.SchemaTypeObject, Properties: map[string]*ai.OutputSchema{
		"severity": {Type: ai.SchemaTypeString, Enum: []any{"low", "high"}},
		"author": {Type: ai.SchemaTypeObject, Properties: map[string]*ai.OutputSchema{
			"name": {Type: ai.SchemaTypeString},
			"age":  {Type: ai.SchemaTypeInteger},
		}},
		"swears": {Type: ai.SchemaTypeArray, Items: &ai.OutputSchema{Type: ai.SchemaTypeObject, Properties: map[string]*ai.OutputSchema{
			"word": {Type: ai.SchemaTypeString},
		}}},
	}}

	got := toFantasySchema(schema)

	if want := []string{"author", "severity", "swears"}; !slices.Equal(got.Required, want) {
		t.Errorf("root required = %v, want %v", got.Required, want)
	}
	if want := []string{"age", "name"}; !slices.Equal(got.Properties["author"].Required, want) {
		t.Errorf("author required = %v, want %v", got.Properties["author"].Required, want)
	}
	if want := []string{"word"}; !slices.Equal(got.Properties["swears"].Items.Required, want) {
		t.Errorf("swears items required = %v, want %v", got.Properties["swears"].Items.Required, want)
	}
	if got.Properties["severity"].Required != nil || !slices.Equal(got.Properties["severity"].Enum, []any{"low", "high"}) {
		t.Errorf("severity = %+v, want a plain string enum", got.Properties["severity"])
	}
}
