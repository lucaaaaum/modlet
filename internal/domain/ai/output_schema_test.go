package ai

import (
	"strings"
	"testing"
)

func TestValidateAcceptsSupportedOutputSchemas(t *testing.T) {
	tests := []struct {
		name   string
		schema *OutputSchema
	}{
		{"flat object", object(map[string]*OutputSchema{
			"severity": {Type: SchemaTypeString, Enum: []any{"low", "high"}},
		})},
		{"every type", object(map[string]*OutputSchema{
			"category":  {Type: SchemaTypeString, MinLength: new(1), MaxLength: new(50)},
			"score":     {Type: SchemaTypeNumber, Minimum: new(0.0), Maximum: new(1.0)},
			"count":     {Type: SchemaTypeInteger, Enum: []any{1, int64(2), 3.0}},
			"offensive": {Type: SchemaTypeBoolean},
			"swears":    {Type: SchemaTypeArray, Items: &OutputSchema{Type: SchemaTypeString}},
			"author":    object(map[string]*OutputSchema{"name": {Type: SchemaTypeString}}),
		})},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.schema.Validate(); err != nil {
				t.Errorf("Validate() error = %v, want nil", err)
			}
		})
	}
}

func TestValidateRejectsUnsupportedOutputSchemas(t *testing.T) {
	str := &OutputSchema{Type: SchemaTypeString}
	tests := []struct {
		name     string
		property *OutputSchema
		want     string
	}{
		{"unknown type", &OutputSchema{Type: "date"}, `a: unknown type "date"`},
		{"object without properties", &OutputSchema{Type: SchemaTypeObject}, "a: properties"},
		{"properties outside an object", &OutputSchema{Type: SchemaTypeString, Properties: map[string]*OutputSchema{"b": str}}, "a: properties"},
		{"property without a schema", nil, "a: has no schema"},
		{"array without items", &OutputSchema{Type: SchemaTypeArray}, "a: items"},
		{"items outside an array", &OutputSchema{Type: SchemaTypeString, Items: str}, "a: items"},
		{"bad item", &OutputSchema{Type: SchemaTypeArray, Items: &OutputSchema{Type: "date"}}, "a[]: unknown type"},
		{"minimum on a string", &OutputSchema{Type: SchemaTypeString, Minimum: new(1.0)}, "a: minimum"},
		{"minimum above maximum", &OutputSchema{Type: SchemaTypeNumber, Minimum: new(2.0), Maximum: new(1.0)}, "a: minimum is greater"},
		{"maxLength on a number", &OutputSchema{Type: SchemaTypeNumber, MaxLength: new(1)}, "a: minLength and maxLength"},
		{"minLength above maxLength", &OutputSchema{Type: SchemaTypeString, MinLength: new(2), MaxLength: new(1)}, "a: minLength is greater"},
		{"enum on a boolean", &OutputSchema{Type: SchemaTypeBoolean, Enum: []any{true}}, "a: enum belongs"},
		{"enum value of another type", &OutputSchema{Type: SchemaTypeString, Enum: []any{"x", 1}}, "a: enum value 1 doesn't fit type string"},
		{"fractional enum on an integer", &OutputSchema{Type: SchemaTypeInteger, Enum: []any{1.5}}, "a: enum value 1.5 doesn't fit type integer"},
		{"too deep", object(map[string]*OutputSchema{"b": object(map[string]*OutputSchema{"c": object(map[string]*OutputSchema{"d": object(map[string]*OutputSchema{"e": str})})})}), "a.b.c.d.e: nested deeper"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := object(map[string]*OutputSchema{"a": test.property}).Validate()
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("Validate() error = %v, want one containing %q", err, test.want)
			}
		})
	}
}

func TestValidateRejectsARootThatIsNotAnObject(t *testing.T) {
	err := (&OutputSchema{Type: SchemaTypeString}).Validate()
	if err == nil || !strings.Contains(err.Error(), "root") {
		t.Errorf("Validate() error = %v, want the root rule", err)
	}
}

func TestValidateRejectsAPropertyWithoutAName(t *testing.T) {
	err := object(map[string]*OutputSchema{"": {Type: SchemaTypeString}}).Validate()
	if err == nil || !strings.Contains(err.Error(), "no name") {
		t.Errorf("Validate() error = %v, want the naming rule", err)
	}
}

func TestValidateLimitsTheTotalNumberOfProperties(t *testing.T) {
	properties := map[string]*OutputSchema{}
	for i := range maxSchemaProperties + 1 {
		properties[strings.Repeat("a", i+1)] = &OutputSchema{Type: SchemaTypeString}
	}

	err := object(properties).Validate()
	if err == nil || !strings.Contains(err.Error(), "properties in all") {
		t.Errorf("Validate() error = %v, want the property limit", err)
	}
}

func object(properties map[string]*OutputSchema) *OutputSchema {
	return &OutputSchema{Type: SchemaTypeObject, Properties: properties}
}

func TestValidateValueAcceptsMatchingValues(t *testing.T) {
	schema := object(map[string]*OutputSchema{
		"severity": {Type: SchemaTypeString, Enum: []any{"low", "high"}},
		"score":    {Type: SchemaTypeNumber, Minimum: new(0.0), Maximum: new(1.0)},
		"count":    {Type: SchemaTypeInteger, Enum: []any{1, 2}},
		"flagged":  {Type: SchemaTypeBoolean},
		"swears":   {Type: SchemaTypeArray, Items: &OutputSchema{Type: SchemaTypeString, MaxLength: new(4)}},
		"author":   object(map[string]*OutputSchema{"name": {Type: SchemaTypeString}}),
	})
	value := map[string]any{
		"severity": "high",
		"score":    0.5,
		"count":    2.0,
		"flagged":  true,
		"swears":   []any{"ção", "x"},
		"author":   map[string]any{"name": "ana"},
	}

	if err := schema.ValidateValue(value); err != nil {
		t.Errorf("ValidateValue() error = %v, want nil", err)
	}
}

func TestValidateValueRejectsMismatchingValues(t *testing.T) {
	tests := []struct {
		name     string
		property *OutputSchema
		value    any
		want     string
	}{
		{"wrong type", &OutputSchema{Type: SchemaTypeString}, 1.0, "a: want a string"},
		{"string outside the enum", &OutputSchema{Type: SchemaTypeString, Enum: []any{"low"}}, "mid", `a: "mid" is not one of`},
		{"string too short", &OutputSchema{Type: SchemaTypeString, MinLength: new(3)}, "ab", "a: shorter than 3"},
		{"string too long", &OutputSchema{Type: SchemaTypeString, MaxLength: new(2)}, "abc", "a: longer than 2"},
		{"fraction for an integer", &OutputSchema{Type: SchemaTypeInteger}, 1.5, "a: want a integer"},
		{"number below the minimum", &OutputSchema{Type: SchemaTypeNumber, Minimum: new(1.0)}, 0.5, "a: 0.5 is below 1"},
		{"number above the maximum", &OutputSchema{Type: SchemaTypeNumber, Maximum: new(1.0)}, 2.0, "a: 2 is above 1"},
		{"number outside the enum", &OutputSchema{Type: SchemaTypeInteger, Enum: []any{1, 2}}, 3.0, "a: 3 is not one of"},
		{"not a boolean", &OutputSchema{Type: SchemaTypeBoolean}, "yes", "a: want a boolean"},
		{"not an array", &OutputSchema{Type: SchemaTypeArray, Items: &OutputSchema{Type: SchemaTypeString}}, "x", "a: want an array"},
		{"bad item", &OutputSchema{Type: SchemaTypeArray, Items: &OutputSchema{Type: SchemaTypeString}}, []any{"x", 1.0}, "a[1]: want a string"},
		{"not an object", object(map[string]*OutputSchema{"b": {Type: SchemaTypeString}}), "x", "a: want an object"},
		{"missing property", object(map[string]*OutputSchema{"b": {Type: SchemaTypeString}}), map[string]any{}, "a.b: missing"},
		{"unknown property", object(map[string]*OutputSchema{"b": {Type: SchemaTypeString}}), map[string]any{"b": "x", "c": "y"}, "a.c: not in the schema"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			schema := object(map[string]*OutputSchema{"a": test.property})
			err := schema.ValidateValue(map[string]any{"a": test.value})
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("ValidateValue() error = %v, want one containing %q", err, test.want)
			}
		})
	}
}
