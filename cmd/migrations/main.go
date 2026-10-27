package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"text/template"
	"time"

	atlasmigrate "ariga.io/atlas/sql/migrate"
	"ariga.io/atlas/sql/sqltool"
	"charm.land/log/v2"
	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/schema"
	"entgo.io/ent/schema/field"
	"github.com/lib/pq"
	"modlet/ent/migrate"
	"modlet/internal/infrastructure/config"
)

const migrationsDir = "internal/infrastructure/database/migrations"

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: go run ./cmd/migrations <name>")
	}
	if err := generate(context.Background(), os.Args[1]); err != nil {
		log.Fatal("failed to generate the migration: " + err.Error())
	}
}

func generate(ctx context.Context, name string) (err error) {
	serverConfig, err := pq.NewConfig(config.Load().DatabaseURL)
	if err != nil {
		return err
	}
	devConfig, drop, err := createDevDatabase(ctx, serverConfig)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, drop()) }()

	connector, err := pq.NewConnectorConfig(devConfig)
	if err != nil {
		return err
	}
	db := sql.OpenDB(connector)
	defer db.Close()

	dir, err := sqltool.NewGolangMigrateDir(migrationsDir)
	if err != nil {
		return err
	}
	formatter, err := newFormatter()
	if err != nil {
		return err
	}
	boundStrings(migrate.Tables)
	err = migrate.NewSchema(entsql.OpenDB(dialect.Postgres, db)).NamedDiff(ctx, name,
		schema.WithDir(dir),
		schema.WithFormatter(formatter),
		schema.WithMigrationMode(schema.ModeReplay),
		schema.WithDialect(dialect.Postgres),
		schema.WithDropColumn(true),
		schema.WithDropIndex(true),
		schema.WithErrNoPlan(true),
	)
	if errors.Is(err, atlasmigrate.ErrNoPlan) {
		log.Info("the migrations already match the ent schema")
		return nil
	}
	return err
}

// createDevDatabase gives Atlas the empty database it replays the migrations
// on, so computing a diff needs nothing but the server already in DATABASE_URL.
func createDevDatabase(ctx context.Context, serverConfig pq.Config) (pq.Config, func() error, error) {
	serverConfig.Database = "postgres"
	connector, err := pq.NewConnectorConfig(serverConfig)
	if err != nil {
		return pq.Config{}, nil, err
	}
	server := sql.OpenDB(connector)

	suffix := make([]byte, 8)
	rand.Read(suffix)
	name := "modlet_migrations_" + hex.EncodeToString(suffix)
	if _, err := server.ExecContext(ctx, "CREATE DATABASE "+pq.QuoteIdentifier(name)); err != nil {
		server.Close()
		return pq.Config{}, nil, fmt.Errorf("creating the dev database: %w", err)
	}

	drop := func() error {
		defer server.Close()
		_, err := server.ExecContext(context.Background(), "DROP DATABASE "+pq.QuoteIdentifier(name)+" WITH (FORCE)")
		return err
	}
	devConfig := serverConfig
	devConfig.Database = name
	return devConfig, drop, nil
}

// newFormatter writes golang-migrate files with no down migration, since the
// schema only rolls forward.
func newFormatter() (atlasmigrate.Formatter, error) {
	name, err := template.New("name").Funcs(template.FuncMap{"now": now}).
		Parse("{{ now }}{{ with .Name }}_{{ . }}{{ end }}.up.sql")
	if err != nil {
		return nil, err
	}
	content, err := template.New("content").
		Parse(`{{ range .Changes }}{{ with .Comment }}-- {{ println . }}{{ end }}{{ printf "%s;\n" .Cmd }}{{ end }}`)
	if err != nil {
		return nil, err
	}
	return atlasmigrate.NewTemplateFormatter(name, content)
}

func now() string {
	return time.Now().UTC().Format("20060102150405")
}

// boundStrings makes Postgres enforce every MaxLen, since ent maps strings to
// an unbounded varchar there and leaves the limit to its Go validators.
func boundStrings(tables []*schema.Table) {
	for _, table := range tables {
		for _, column := range table.Columns {
			if column.Type != field.TypeString || column.Size == 0 || column.SchemaType[dialect.Postgres] != "" {
				continue
			}
			if column.SchemaType == nil {
				column.SchemaType = map[string]string{}
			}
			column.SchemaType[dialect.Postgres] = fmt.Sprintf("varchar(%d)", column.Size)
		}
	}
}
