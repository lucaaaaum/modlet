package ai

import (
	"errors"
	"fmt"
	"slices"
	"unicode/utf8"
)

// OutputSchema describes a structured output a model must produce, in the
// subset of JSON Schema that every provider accepts. Every property is
// required: providers such as OpenAI refuse optional ones in strict mode.
type OutputSchema struct {
	Type        SchemaType
	Description string
	Properties  map[string]*OutputSchema
	Items       *OutputSchema
	Enum        []any
	Minimum     *float64
	Maximum     *float64
	MinLength   *int
	MaxLength   *int
}

type SchemaType string

const (
	SchemaTypeObject  SchemaType = "object"
	SchemaTypeArray   SchemaType = "array"
	SchemaTypeString  SchemaType = "string"
	SchemaTypeNumber  SchemaType = "number"
	SchemaTypeInteger SchemaType = "integer"
	SchemaTypeBoolean SchemaType = "boolean"
)

// The limits keep a schema within the strictest ones providers set for
// structured output, so a schema that passes them doesn't fail at moderation
// time.
const (
	maxSchemaDepth      = 5
	maxSchemaProperties = 100
)

// Validate checks that the schema describes an object every provider accepts.
func (s *OutputSchema) Validate() error {
	if s.Type != SchemaTypeObject {
		return errors.New("the root of an output schema must be an object")
	}
	properties := 0
	return s.validate("", 1, &properties)
}

func (s *OutputSchema) validate(path string, depth int, properties *int) error {
	if depth > maxSchemaDepth {
		return fmt.Errorf("%s: nested deeper than %d levels", where(path), maxSchemaDepth)
	}
	if err := s.validateKeywords(); err != nil {
		return fmt.Errorf("%s: %w", where(path), err)
	}

	switch s.Type {
	case SchemaTypeObject:
		*properties += len(s.Properties)
		if *properties > maxSchemaProperties {
			return fmt.Errorf("more than %d properties in all", maxSchemaProperties)
		}
		for _, name := range sortedNames(s.Properties) {
			property := s.Properties[name]
			if name == "" {
				return fmt.Errorf("%s: has a property with no name", where(path))
			}
			if property == nil {
				return fmt.Errorf("%s: has no schema", where(path+"."+name))
			}
			if err := property.validate(path+"."+name, depth+1, properties); err != nil {
				return err
			}
		}
	case SchemaTypeArray:
		return s.Items.validate(path+"[]", depth+1, properties)
	}
	return nil
}

func where(path string) string {
	if path == "" {
		return "the schema"
	}
	return path[1:]
}

func (s *OutputSchema) validateKeywords() error {
	if !slices.Contains([]SchemaType{SchemaTypeObject, SchemaTypeArray, SchemaTypeString, SchemaTypeNumber, SchemaTypeInteger, SchemaTypeBoolean}, s.Type) {
		return fmt.Errorf("unknown type %q", s.Type)
	}
	if (s.Type == SchemaTypeObject) != (len(s.Properties) > 0) {
		return errors.New("properties belong to objects, and every object needs at least one")
	}
	if (s.Type == SchemaTypeArray) != (s.Items != nil) {
		return errors.New("items belong to arrays, and every array needs them")
	}
	numeric := s.Type == SchemaTypeNumber || s.Type == SchemaTypeInteger
	if (s.Minimum != nil || s.Maximum != nil) && !numeric {
		return errors.New("minimum and maximum belong to numbers and integers")
	}
	if s.Minimum != nil && s.Maximum != nil && *s.Minimum > *s.Maximum {
		return errors.New("minimum is greater than maximum")
	}
	if (s.MinLength != nil || s.MaxLength != nil) && s.Type != SchemaTypeString {
		return errors.New("minLength and maxLength belong to strings")
	}
	if s.MinLength != nil && s.MaxLength != nil && *s.MinLength > *s.MaxLength {
		return errors.New("minLength is greater than maxLength")
	}
	return s.validateEnum()
}

func (s *OutputSchema) validateEnum() error {
	if len(s.Enum) == 0 {
		return nil
	}
	if s.Type != SchemaTypeString && s.Type != SchemaTypeNumber && s.Type != SchemaTypeInteger {
		return errors.New("enum belongs to strings, numbers and integers")
	}
	for _, value := range s.Enum {
		if !s.Type.accepts(value) {
			return fmt.Errorf("enum value %v doesn't fit type %s", value, s.Type)
		}
	}
	return nil
}

func (t SchemaType) accepts(value any) bool {
	switch v := value.(type) {
	case string:
		return t == SchemaTypeString
	case int, int64:
		return t == SchemaTypeNumber || t == SchemaTypeInteger
	case float64:
		return t == SchemaTypeNumber || (t == SchemaTypeInteger && v == float64(int64(v)))
	default:
		return false
	}
}

func sortedNames(properties map[string]*OutputSchema) []string {
	names := make([]string, 0, len(properties))
	for name := range properties {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// ValidateValue checks that a value has the shape the schema describes, with
// every property present and none other. Objects are map[string]any and arrays
// are []any.
func (s *OutputSchema) ValidateValue(value any) error {
	return s.validateValue("", value)
}

func (s *OutputSchema) validateValue(path string, value any) error {
	switch s.Type {
	case SchemaTypeObject:
		return s.validateObject(path, value)
	case SchemaTypeArray:
		items, ok := value.([]any)
		if !ok {
			return fmt.Errorf("%s: want an array, got %T", where(path), value)
		}
		for i, item := range items {
			if err := s.Items.validateValue(fmt.Sprintf("%s[%d]", path, i), item); err != nil {
				return err
			}
		}
		return nil
	case SchemaTypeString:
		text, ok := value.(string)
		if !ok {
			return fmt.Errorf("%s: want a string, got %T", where(path), value)
		}
		return s.validateString(path, text)
	case SchemaTypeNumber, SchemaTypeInteger:
		if !s.Type.accepts(value) {
			return fmt.Errorf("%s: want a %s, got %v", where(path), s.Type, value)
		}
		return s.validateNumber(path, value)
	case SchemaTypeBoolean:
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("%s: want a boolean, got %T", where(path), value)
		}
		return nil
	default:
		return fmt.Errorf("%s: unknown type %q", where(path), s.Type)
	}
}

func (s *OutputSchema) validateObject(path string, value any) error {
	fields, ok := value.(map[string]any)
	if !ok {
		return fmt.Errorf("%s: want an object, got %T", where(path), value)
	}
	for _, name := range sortedNames(s.Properties) {
		field, present := fields[name]
		if !present {
			return fmt.Errorf("%s: missing", where(path+"."+name))
		}
		if err := s.Properties[name].validateValue(path+"."+name, field); err != nil {
			return err
		}
	}
	for name := range fields {
		if _, known := s.Properties[name]; !known {
			return fmt.Errorf("%s: not in the schema", where(path+"."+name))
		}
	}
	return nil
}

func (s *OutputSchema) validateString(path, text string) error {
	length := utf8.RuneCountInString(text)
	if s.MinLength != nil && length < *s.MinLength {
		return fmt.Errorf("%s: shorter than %d characters", where(path), *s.MinLength)
	}
	if s.MaxLength != nil && length > *s.MaxLength {
		return fmt.Errorf("%s: longer than %d characters", where(path), *s.MaxLength)
	}
	if len(s.Enum) > 0 && !slices.Contains(s.Enum, any(text)) {
		return fmt.Errorf("%s: %q is not one of %v", where(path), text, s.Enum)
	}
	return nil
}

func (s *OutputSchema) validateNumber(path string, value any) error {
	number := toFloat(value)
	if s.Minimum != nil && number < *s.Minimum {
		return fmt.Errorf("%s: %v is below %v", where(path), value, *s.Minimum)
	}
	if s.Maximum != nil && number > *s.Maximum {
		return fmt.Errorf("%s: %v is above %v", where(path), value, *s.Maximum)
	}
	if len(s.Enum) > 0 && !slices.ContainsFunc(s.Enum, func(option any) bool { return toFloat(option) == number }) {
		return fmt.Errorf("%s: %v is not one of %v", where(path), value, s.Enum)
	}
	return nil
}

func toFloat(value any) float64 {
	switch v := value.(type) {
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case float64:
		return v
	default:
		return 0
	}
}
