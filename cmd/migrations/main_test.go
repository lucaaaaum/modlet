package main

import (
	"io/fs"
	"modlet/internal/infrastructure/database/databasetest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	databasetest.Main(m)
}

func TestTheMigrationsMatchTheEntSchema(t *testing.T) {
	databasetest.Open(t)
	dir := copyOfMigrations(t)
	before := migrationFiles(t, dir)

	if err := run(t.Context(), []string{"check"}, dir, serverEnvironment(t), noFiles); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	if after := migrationFiles(t, dir); !slices.Equal(after, before) {
		t.Errorf("migrations = %v, want them unchanged, since the schema has no change to migrate", after)
	}
}

func TestGenerateWritesTheMissingMigration(t *testing.T) {
	databasetest.Open(t)
	dir := copyOfMigrations(t)
	files := migrationFiles(t, dir)
	last := files[len(files)-1]
	if err := os.Remove(filepath.Join(dir, last)); err != nil {
		t.Fatal(err)
	}
	if err := run(t.Context(), []string{"-hash"}, dir, serverEnvironment(t), noFiles); err != nil {
		t.Fatalf("run(-hash) error = %v", err)
	}

	if err := run(t.Context(), []string{"again"}, dir, serverEnvironment(t), noFiles); err != nil {
		t.Fatalf("run() error = %v", err)
	}

	written := slices.DeleteFunc(migrationFiles(t, dir), func(name string) bool { return slices.Contains(files, name) })
	if len(written) != 1 || !strings.HasSuffix(written[0], "_again.up.sql") {
		t.Fatalf("new files = %v, want one migration named again", written)
	}
	content, err := os.ReadFile(filepath.Join(dir, written[0]))
	if err != nil {
		t.Fatal(err)
	}
	removed, err := os.ReadFile(filepath.Join("..", "..", migrationsDir, last))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(content)) != strings.TrimSpace(string(removed)) {
		t.Errorf("generated migration =\n%s\nwant the one removed =\n%s", content, removed)
	}
}

func TestRunRefusesBadArguments(t *testing.T) {
	tests := []struct {
		name string
		args []string
		dir  string
		env  map[string]string
	}{
		{"no name", nil, migrationsDir, nil},
		{"two names", []string{"a", "b"}, migrationsDir, nil},
		{"hash of a missing directory", []string{"-hash"}, filepath.Join(t.TempDir(), "missing", "dir"), nil},
		{"invalid configuration", []string{"a"}, migrationsDir, map[string]string{"MODLET_PORT": "0"}},
		{"unreachable server", []string{"a"}, migrationsDir, map[string]string{"MODLET_DATABASE_URL": "postgresql://nobody@localhost:1/modlet?sslmode=disable&connect_timeout=1"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			getenv := func(name string) string { return test.env[name] }
			if err := run(t.Context(), test.args, test.dir, getenv, noFiles); err == nil {
				t.Error("run() error = nil, want it refused")
			}
		})
	}
}

func serverEnvironment(t *testing.T) func(string) string {
	url := databasetest.URL(t)
	return func(name string) string {
		if name == "MODLET_DATABASE_URL" {
			return url
		}
		return ""
	}
}

func noFiles(string) ([]byte, error) {
	return nil, fs.ErrNotExist
}

func copyOfMigrations(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("..", "..", migrationsDir))); err != nil {
		t.Fatal(err)
	}
	return dir
}

// migrationFiles lists the migrations alone, leaving out atlas.sum.
func migrationFiles(t *testing.T, dir string) []string {
	t.Helper()
	names, err := filepath.Glob(filepath.Join(dir, "*.up.sql"))
	if err != nil {
		t.Fatal(err)
	}
	for i, name := range names {
		names[i] = filepath.Base(name)
	}
	return names
}
