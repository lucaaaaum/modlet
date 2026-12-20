// Package databasetest gives tests a migrated PostgreSQL database of their own,
// on a throwaway server started from the binaries the dev shell provides, so
// the tests need no server of their own.
package databasetest

import (
	"database/sql"
	"fmt"
	"modlet/internal/infrastructure/database"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// port is the port of the throwaway server Main starts, or zero when
// PostgreSQL's binaries are not on PATH.
var port int

// Main runs a package's tests with one throwaway server for all of them. Call
// it from the package's TestMain.
func Main(m *testing.M) {
	stop, err := start()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	stop()
	os.Exit(code)
}

func start() (func(), error) {
	if _, err := exec.LookPath("initdb"); err != nil {
		return func() {}, nil
	}
	dir, err := os.MkdirTemp("", "modlet-postgres-")
	if err != nil {
		return nil, err
	}
	stop := func() {
		exec.Command("pg_ctl", "-D", dir, "-m", "immediate", "stop").Run()
		os.RemoveAll(dir)
	}
	if output, err := exec.Command("initdb", "-D", dir, "-U", "postgres", "--auth=trust").CombinedOutput(); err != nil {
		stop()
		return nil, fmt.Errorf("initdb: %w: %s", err, output)
	}
	free, err := freePort()
	if err != nil {
		stop()
		return nil, err
	}
	// No Unix socket: a temporary directory's path can be longer than a socket
	// path may be.
	options := fmt.Sprintf("-p %d -c listen_addresses=localhost -c unix_socket_directories=''", free)
	if output, err := exec.Command("pg_ctl", "-D", dir, "-o", options, "-l", filepath.Join(dir, "log"), "-w", "start").CombinedOutput(); err != nil {
		stop()
		return nil, fmt.Errorf("pg_ctl: %w: %s", err, output)
	}
	port = free
	return stop, nil
}

func freePort() (int, error) {
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		return 0, err
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port, nil
}

// Open creates the test's own database, named after it, migrates it and
// returns it. It skips the test when Main found no PostgreSQL to start.
func Open(t *testing.T) *sql.DB {
	t.Helper()
	if port == 0 {
		t.Skip("initdb is not on PATH; run the tests from the dev shell")
	}
	server, err := database.Open(url("postgres"))
	if err != nil {
		t.Fatalf("connecting to the test server: %v", err)
	}
	defer server.Close()
	if _, err := server.Exec("CREATE DATABASE " + name(t)); err != nil {
		t.Fatalf("creating the test database: %v", err)
	}

	db, err := database.Open(URL(t))
	if err != nil {
		t.Fatalf("opening the test database: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := database.Migrate(t.Context(), db); err != nil {
		t.Fatalf("migrating the test database: %v", err)
	}
	return db
}

func url(database string) string {
	return fmt.Sprintf("postgresql://postgres@localhost:%d/%s?sslmode=disable", port, database)
}

func name(t *testing.T) string {
	return strings.ToLower(strings.ReplaceAll(t.Name(), "/", "_"))
}

// URL is the connection string of the database Open created for the test, for
// clients that connect on their own, such as River's.
func URL(t *testing.T) string {
	return url(name(t))
}
