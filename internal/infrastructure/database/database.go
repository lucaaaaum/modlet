// Package database opens modlet's PostgreSQL connection.
package database

import (
	"database/sql"

	"github.com/lib/pq"
)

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
