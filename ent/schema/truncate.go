package schema

import (
	"context"
	"unicode/utf8"

	"entgo.io/ent"
)

// truncateField keeps a write possible however long the text in name, for
// fields that record what some outside system said, such as an error or a
// tool's answer, which can be far longer than is worth storing.
func truncateField(name string, maxBytes int) ent.Hook {
	return func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			if value, ok := m.Field(name); ok {
				if text, ok := value.(string); ok {
					if err := m.SetField(name, truncate(text, maxBytes)); err != nil {
						return nil, err
					}
				}
			}
			return next.Mutate(ctx, m)
		})
	}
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
