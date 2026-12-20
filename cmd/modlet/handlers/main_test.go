package handlers

import (
	"database/sql"
	"modlet/ent"
	_ "modlet/ent/runtime"
	"modlet/internal/application/uow"
	"modlet/internal/infrastructure/database/databasetest"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/rivermigrate"
)

func TestMain(m *testing.M) {
	databasetest.Main(m)
}

func newTestClient(t *testing.T) *ent.Client {
	t.Helper()
	client, _, _ := newTestDatabase(t)
	return client
}

func newTestDatabase(t *testing.T) (*ent.Client, *uow.Manager, *sql.DB) {
	t.Helper()
	db := databasetest.Open(t)
	return ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, db))), uow.NewManager(db), db
}

// newTestJobInserter migrates River into the test's database, which only
// modlet's own migrations prepared, and returns an insert-only client on it,
// as main.go gives the handlers.
func newTestJobInserter(t *testing.T, db *sql.DB) *river.Client[*sql.Tx] {
	t.Helper()
	migrator, err := rivermigrate.New(riverdatabasesql.New(db), nil)
	if err != nil {
		t.Fatalf("creating the River migrator: %v", err)
	}
	if _, err := migrator.Migrate(t.Context(), rivermigrate.DirectionUp, nil); err != nil {
		t.Fatalf("migrating River: %v", err)
	}
	inserter, err := river.NewClient(riverdatabasesql.New(db), &river.Config{})
	if err != nil {
		t.Fatalf("creating the River client: %v", err)
	}
	return inserter
}
