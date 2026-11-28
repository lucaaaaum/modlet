package schema

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"modlet/internal/domain/ai"

	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/field"
)

// outputSchema makes a bytes field a jsonb column holding an ai.OutputSchema.
// ent runs the schema's own Validate on every write that sets the field, since
// the type implements ent's Validator, so no invalid schema reaches the
// database.
func outputSchema[B interface {
	GoType(any) B
	ValueScanner(any) B
	SchemaType(map[string]string) B
}](builder B) B {
	return builder.
		GoType(&ai.OutputSchema{}).
		ValueScanner(field.ValueScannerFunc[*ai.OutputSchema, *sql.NullString]{
			V: outputSchemaValue,
			S: scanOutputSchema,
		}).
		SchemaType(map[string]string{dialect.Postgres: "jsonb"})
}

func outputSchemaValue(schema *ai.OutputSchema) (driver.Value, error) {
	if schema == nil {
		return nil, nil
	}
	return json.Marshal(toOutputSchemaJson(schema))
}

// outputSchemaJson only gives an ai.OutputSchema its JSON shape in the column.
type outputSchemaJson struct {
	Type        ai.SchemaType                `json:"type"`
	Description string                       `json:"description,omitempty"`
	Properties  map[string]*outputSchemaJson `json:"properties,omitempty"`
	Items       *outputSchemaJson            `json:"items,omitempty"`
	Enum        []any                        `json:"enum,omitempty"`
	Minimum     *float64                     `json:"minimum,omitempty"`
	Maximum     *float64                     `json:"maximum,omitempty"`
	MinLength   *int                         `json:"minLength,omitempty"`
	MaxLength   *int                         `json:"maxLength,omitempty"`
}

func toOutputSchemaJson(schema *ai.OutputSchema) *outputSchemaJson {
	if schema == nil {
		return nil
	}
	var properties map[string]*outputSchemaJson
	if schema.Properties != nil {
		properties = make(map[string]*outputSchemaJson, len(schema.Properties))
		for name, property := range schema.Properties {
			properties[name] = toOutputSchemaJson(property)
		}
	}
	return &outputSchemaJson{
		Type:        schema.Type,
		Description: schema.Description,
		Properties:  properties,
		Items:       toOutputSchemaJson(schema.Items),
		Enum:        schema.Enum,
		Minimum:     schema.Minimum,
		Maximum:     schema.Maximum,
		MinLength:   schema.MinLength,
		MaxLength:   schema.MaxLength,
	}
}

func scanOutputSchema(column *sql.NullString) (*ai.OutputSchema, error) {
	if !column.Valid {
		return nil, nil
	}
	var schema outputSchemaJson
	if err := json.Unmarshal([]byte(column.String), &schema); err != nil {
		return nil, err
	}
	return schema.toOutputSchema(), nil
}

func (j *outputSchemaJson) toOutputSchema() *ai.OutputSchema {
	if j == nil {
		return nil
	}
	var properties map[string]*ai.OutputSchema
	if j.Properties != nil {
		properties = make(map[string]*ai.OutputSchema, len(j.Properties))
		for name, property := range j.Properties {
			properties[name] = property.toOutputSchema()
		}
	}
	return &ai.OutputSchema{
		Type:        j.Type,
		Description: j.Description,
		Properties:  properties,
		Items:       j.Items.toOutputSchema(),
		Enum:        j.Enum,
		Minimum:     j.Minimum,
		Maximum:     j.Maximum,
		MinLength:   j.MinLength,
		MaxLength:   j.MaxLength,
	}
}
