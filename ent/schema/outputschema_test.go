package schema

import (
	"database/sql"
	"modlet/internal/domain/ai"
	"reflect"
	"testing"
)

func TestOutputSchemaSurvivesTheColumn(t *testing.T) {
	schema := &ai.OutputSchema{Type: ai.SchemaTypeObject, Properties: map[string]*ai.OutputSchema{
		"severity": {Type: ai.SchemaTypeString, Description: "How bad it is", Enum: []any{"low", "high"}},
		"score":    {Type: ai.SchemaTypeNumber, Minimum: new(0.0), Maximum: new(1.0)},
		"swears":   {Type: ai.SchemaTypeArray, Items: &ai.OutputSchema{Type: ai.SchemaTypeString, MaxLength: new(30)}},
	}}

	value, err := outputSchemaValue(schema)
	if err != nil {
		t.Fatalf("outputSchemaValue() error = %v", err)
	}
	got, err := scanOutputSchema(&sql.NullString{String: string(value.([]byte)), Valid: true})
	if err != nil {
		t.Fatalf("scanOutputSchema() error = %v", err)
	}
	if !reflect.DeepEqual(got, schema) {
		t.Errorf("scanned %+v, want %+v", got, schema)
	}
}

func TestOutputSchemaColumnRejectsInvalidSchemas(t *testing.T) {
	_, err := outputSchemaValue(&ai.OutputSchema{Type: ai.SchemaTypeString})
	if err == nil {
		t.Error("outputSchemaValue() error = nil, want the schema's validation error")
	}
}

func TestOutputSchemaColumnKeepsNullAsNil(t *testing.T) {
	if value, err := outputSchemaValue(nil); value != nil || err != nil {
		t.Errorf("outputSchemaValue(nil) = %v, %v, want nil, nil", value, err)
	}
	if schema, err := scanOutputSchema(&sql.NullString{}); schema != nil || err != nil {
		t.Errorf("scanOutputSchema(NULL) = %v, %v, want nil, nil", schema, err)
	}
}
