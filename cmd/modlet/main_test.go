package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"io/fs"
	"modlet/internal/infrastructure/database/databasetest"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	databasetest.Main(m)
}

const testKey = "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8="

func TestRunServesTheAPIUntilItsContextEnds(t *testing.T) {
	databasetest.Open(t)
	port := freePort(t)
	getenv := environment(map[string]string{
		"MODLET_DATABASE_URL":     databasetest.URL(t),
		"MODLET_PORT":             fmt.Sprint(port),
		"MODLET_ENCRYPTION_KEY":   testKey,
		"MODLET_JOB_GRACE_PERIOD": "1s",
	})

	ctx, cancel := context.WithCancel(t.Context())
	stopped := make(chan error, 1)
	go func() { stopped <- run(ctx, getenv, noFiles) }()
	base := fmt.Sprintf("http://localhost:%d", port)
	waitUntilServing(t, base+"/ping", stopped)

	var out bytes.Buffer
	if err := runCommand(t.Context(), []string{"token", "create", "-name", "ci", "-never-expires"}, getenv, noFiles, &out); err != nil {
		t.Fatalf("token create error = %v", err)
	}
	token := strings.TrimSpace(out.String())

	tests := []struct {
		path   string
		token  string
		status int
	}{
		{"/reports", token, http.StatusOK},
		{"/reports", "", http.StatusUnauthorized},
		{"/system/settings", token, http.StatusOK},
		{"/openapi.json", "", http.StatusOK},
	}
	for _, test := range tests {
		request, _ := http.NewRequest(http.MethodGet, base+test.path, nil)
		if test.token != "" {
			request.Header.Set("Authorization", "Bearer "+test.token)
		}
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, response.Body)
		response.Body.Close()
		if response.StatusCode != test.status {
			t.Errorf("GET %s = %d, want %d", test.path, response.StatusCode, test.status)
		}
	}

	cancel()
	select {
	case err := <-stopped:
		if err != nil {
			t.Errorf("run() = %v, want nil once stopped", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("run did not stop")
	}
}

func TestRunStopsOnAnInvalidSetup(t *testing.T) {
	databasetest.Open(t)
	busy, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	busyPort := busy.Addr().(*net.TCPAddr).Port

	tests := []struct {
		name string
		env  map[string]string
		want string
	}{
		{"invalid configuration", map[string]string{"MODLET_PORT": "0"}, "invalid configuration"},
		{"no encryption key", map[string]string{}, "MODLET_ENCRYPTION_KEY"},
		{"unreachable database", map[string]string{
			"MODLET_ENCRYPTION_KEY": testKey,
			"MODLET_DATABASE_URL":   "postgresql://nobody@localhost:1/modlet?sslmode=disable&connect_timeout=1",
		}, "database"},
		{"port taken", map[string]string{
			"MODLET_ENCRYPTION_KEY":   testKey,
			"MODLET_DATABASE_URL":     databasetest.URL(t),
			"MODLET_PORT":             fmt.Sprint(busyPort),
			"MODLET_JOB_GRACE_PERIOD": "1s",
		}, "failed to serve"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := run(t.Context(), environment(test.env), noFiles)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("run() = %v, want an error mentioning %q", err, test.want)
			}
		})
	}
}

func TestRunCommand(t *testing.T) {
	databasetest.Open(t)
	getenv := environment(map[string]string{"MODLET_DATABASE_URL": databasetest.URL(t)})
	tests := []struct {
		name    string
		args    []string
		wantOut string
		wantErr string
	}{
		{"version", []string{"version"}, buildVersion(), ""},
		{"unknown command", []string{"tokens"}, "", "usage:"},
		{"extra arguments", []string{"token", "create", "-name", "a", "-never-expires", "more"}, "", "usage:"},
		{"unknown flag", []string{"token", "create", "-forever"}, "", "flag provided but not defined"},
		{"no expiration", []string{"token", "create", "-name", "a"}, "", "expir"},
		{"unknown group", []string{"token", "create", "-name", "a", "-never-expires", "-group", "nobody"}, "", `no group is named "nobody"`},
		{"a token", []string{"token", "create", "-name", "a", "-expires-in-days", "30", "-group", "read"}, "modlet_", ""},
		{"a name taken", []string{"token", "create", "-name", "a", "-never-expires"}, "", "token"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var out bytes.Buffer
			err := runCommand(t.Context(), test.args, getenv, noFiles, &out)
			if test.wantErr == "" && err != nil {
				t.Fatalf("runCommand() error = %v", err)
			}
			if test.wantErr != "" && (err == nil || !strings.Contains(err.Error(), test.wantErr)) {
				t.Fatalf("runCommand() error = %v, want one mentioning %q", err, test.wantErr)
			}
			if !strings.Contains(out.String(), test.wantOut) {
				t.Errorf("runCommand() printed %q, want %q", out.String(), test.wantOut)
			}
		})
	}
}

func TestCommandsNeedAValidConfiguration(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
	}{
		{"invalid configuration", map[string]string{"MODLET_PORT": "0"}},
		{"unreachable database", map[string]string{"MODLET_DATABASE_URL": "postgresql://nobody@localhost:1/modlet?sslmode=disable&connect_timeout=1"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := runCommand(t.Context(), []string{"token", "create", "-name", "a", "-never-expires"}, environment(test.env), noFiles, io.Discard)
			if err == nil {
				t.Error("runCommand() error = nil, want the setup refused")
			}
		})
	}
}

func environment(values map[string]string) func(string) string {
	return func(name string) string { return values[name] }
}

func noFiles(path string) ([]byte, error) {
	return nil, fmt.Errorf("open %s: %w", path, fs.ErrNotExist)
}

func freePort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port
}

func waitUntilServing(t *testing.T, url string, stopped <-chan error) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-stopped:
			t.Fatalf("run stopped before serving: %v", err)
		default:
		}
		if response, err := http.Get(url); err == nil {
			response.Body.Close()
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("the server never answered")
}
