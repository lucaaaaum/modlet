package handlers

import (
	"modlet/ent"
	_ "modlet/ent/runtime"
	"modlet/internal/infrastructure/database/databasetest"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
)

func TestMain(m *testing.M) {
	databasetest.Main(m)
}

func newTestClient(t *testing.T) *ent.Client {
	t.Helper()
	return ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, databasetest.Open(t))))
}
