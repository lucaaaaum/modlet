// Package database opens modlet's PostgreSQL connection and keeps its schema
// up to date.
package database

import (
	"context"
	"database/sql"
	"embed"
	"errors"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/lib/pq"
)

//go:embed migrations/*.up.sql
var migrations embed.FS

// Open connects to the database at url with the session time zone pinned to
// UTC whatever the DSN or the server say, because lib/pq returns timestamps in
// the session's time zone and the API promises UTC.
func Open(url string) (*sql.DB, error) {
	config, err := pq.NewConfig(url)
	if err != nil {
		return nil, err
	}
	if config.Runtime == nil {
		config.Runtime = map[string]string{}
	}
	config.Runtime["timezone"] = "UTC"

	connector, err := pq.NewConnectorConfig(config)
	if err != nil {
		return nil, err
	}
	return sql.OpenDB(connector), nil
}

// Migrate applies the embedded migrations db has not run yet. An advisory lock
// serializes concurrent calls, so instances booting together are safe.
func Migrate(ctx context.Context, db *sql.DB) (err error) {
	source, err := iofs.New(migrations, "migrations")
	if err != nil {
		return err
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	// The driver's Close closes only the connection given to WithConnection,
	// while WithInstance would also close db, which the application keeps using.
	driver, err := postgres.WithConnection(ctx, conn, &postgres.Config{})
	if err != nil {
		return errors.Join(err, conn.Close())
	}
	migrator, err := migrate.NewWithInstance("iofs", source, "postgres", driver)
	if err != nil {
		return errors.Join(err, driver.Close())
	}
	defer func() {
		sourceErr, driverErr := migrator.Close()
		err = errors.Join(err, sourceErr, driverErr)
	}()

	if err := migrator.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}
