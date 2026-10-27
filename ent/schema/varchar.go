package schema

import (
	"fmt"

	"entgo.io/ent/dialect"
)

// varchar sets the column type alongside MaxLen because ent maps strings to an
// unbounded varchar on PostgreSQL, leaving the limit to its Go validators.
func varchar[B interface {
	MaxLen(int) B
	SchemaType(map[string]string) B
}](builder B, size int) B {
	return builder.MaxLen(size).SchemaType(map[string]string{dialect.Postgres: fmt.Sprintf("varchar(%d)", size)})
}
