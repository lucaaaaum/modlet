package handlers

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"modlet/ent"
	_ "modlet/ent/runtime"
	"modlet/internal/application/uow"
	"modlet/internal/infrastructure/database/databasetest"
	"modlet/internal/infrastructure/encryption"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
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

// newTestApi serves every resource but tokens and groups, without the token
// check, which auth_test.go covers on its own.
func newTestApi(t *testing.T) (*ent.Client, humatest.TestAPI) {
	t.Helper()
	client, manager, db := newTestDatabase(t)
	_, api := humatest.New(t)
	cipher, err := encryption.NewCipher(bytes.Repeat([]byte{1}, encryption.KeySize))
	if err != nil {
		t.Fatal(err)
	}
	NewReportHandler(manager, newTestJobInserter(t, db), guarded).MapEndpoints(api)
	NewReviewHandler(manager).MapEndpoints(api)
	NewWebhookHandler(manager).MapEndpoints(api)
	ai := huma.NewGroup(api, "/ai")
	NewMcpHandler(manager).MapEndpoints(ai)
	NewProviderHandler(manager, cipher).MapEndpoints(ai)
	NewProfileHandler(manager).MapEndpoints(ai)
	return client, api
}

// call makes a request, checks its status and decodes the answer.
func call(t *testing.T, api humatest.TestAPI, method, path string, body any, status int) map[string]any {
	t.Helper()
	var args []any
	if body != nil {
		args = append(args, body)
	}
	response := api.Do(method, path, args...)
	if response.Code != status {
		t.Fatalf("%s %s = %d, want %d: %s", method, path, response.Code, status, response.Body)
	}
	decoded := map[string]any{}
	if response.Body.Len() > 0 {
		if err := json.Unmarshal(response.Body.Bytes(), &decoded); err != nil {
			t.Fatalf("decoding %s %s: %v", method, path, err)
		}
	}
	return decoded
}

func items(page map[string]any) []any {
	list, _ := page["items"].([]any)
	return list
}
