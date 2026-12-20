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
	"github.com/lib/pq"
	"modlet/ent/migrate"
	"modlet/internal/infrastructure/config"
)

const migrationsDir = "internal/infrastructure/database/migrations"

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: go run ./cmd/migrations <name> | -hash")
	}
	if os.Args[1] == "-hash" {
		if err := hash(); err != nil {
			log.Fatal("failed to hash the migrations", "error", err)
		}
		return
	}
	if err := generate(context.Background(), os.Args[1]); err != nil {
		log.Fatal("failed to generate the migration", "error", err)
	}
}

// hash rewrites atlas.sum after a generated migration is edited by hand, for
// changes Atlas can't plan on its own, such as renaming a column without
// dropping its data.
func hash() error {
	dir, err := sqltool.NewGolangMigrateDir(migrationsDir)
	if err != nil {
		return err
	}
	sum, err := dir.Checksum()
	if err != nil {
		return err
	}
	return atlasmigrate.WriteSumFile(dir, sum)
}

func generate(ctx context.Context, name string) (err error) {
	cfg, err := config.Load(os.Getenv, os.ReadFile)
	if err != nil {
		return err
	}
	serverConfig, err := pq.NewConfig(cfg.DatabaseURL)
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
// on, so computing a diff needs nothing but the server already in MODLET_DATABASE_URL.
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
