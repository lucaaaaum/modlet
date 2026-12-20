package config

import (
	"io/fs"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"modlet/internal/domain/moderation"
)

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(environment(nil), files(nil))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	want := Config{
		DatabaseURL:          "postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable",
		Given:                map[string]bool{},
		DefaultSystemPrompt:  moderation.DefaultSystemPrompt,
		Port:                 8080,
		PromptInjectionGuard: true,
		JobGracePeriod:       60 * time.Second,
		SweepInterval:        time.Minute,
	}
	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("Load() = %+v, want %+v", cfg, want)
	}
}

func TestLoadReadsTheFileAndLetsTheEnvironmentOverrideIt(t *testing.T) {
	file := `
[database]
url = "postgresql://file/modlet"

[server]
port = 9000

[moderation]
default_system_prompt = """
Be strict.
Very strict."""
prompt_injection_guard = false

[jobs]
grace_period = "2m"
sweep_interval = "30s"

[encryption]
key = "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8="

[retention]
positive_days = 365
unreviewed_days = 7
`
	cfg, err := Load(
		environment(map[string]string{"MODLET_PORT": "9100", "MODLET_RETENTION_NEGATIVE_DAYS": "30"}),
		files(map[string]string{"modlet.toml": file}),
	)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	want := Config{
		File: "modlet.toml",
		Given: map[string]bool{
			"database.url": true, "server.port": true, "moderation.default_system_prompt": true,
			"moderation.prompt_injection_guard": true, "jobs.grace_period": true, "jobs.sweep_interval": true,
			"encryption.key": true, "retention.positive_days": true, "retention.negative_days": true, "retention.unreviewed_days": true,
		},
		DefaultSystemPrompt:     "Be strict.\nVery strict.",
		DatabaseURL:             "postgresql://file/modlet",
		Port:                    9100,
		PromptInjectionGuard:    false,
		JobGracePeriod:          2 * time.Minute,
		SweepInterval:           30 * time.Second,
		EncryptionKey:           []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31},
		RetentionPositiveDays:   365,
		RetentionNegativeDays:   30,
		RetentionUnreviewedDays: 7,
	}
	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("Load() = %+v, want %+v", cfg, want)
	}
}

func TestLoadFindsTheFile(t *testing.T) {
	everywhere := map[string]string{
		"modlet.toml":                              "[server]\nport = 1001",
		"/xdg/modlet/modlet.toml":                  "[server]\nport = 1002",
		"/home/someone/.config/modlet/modlet.toml": "[server]\nport = 1003",
		"/etc/modlet/modlet.toml":                  "[server]\nport = 1004",
		"/elsewhere.toml":                          "[server]\nport = 1005",
	}
	without := func(paths ...string) map[string]string {
		left := map[string]string{}
		for path, content := range everywhere {
			left[path] = content
		}
		for _, path := range paths {
			delete(left, path)
		}
		return left
	}
	home := map[string]string{"XDG_CONFIG_HOME": "/xdg", "HOME": "/home/someone"}

	tests := []struct {
		name  string
		env   map[string]string
		files map[string]string
		want  string
	}{
		{"working directory first", home, everywhere, "modlet.toml"},
		{"then XDG_CONFIG_HOME", home, without("modlet.toml"), "/xdg/modlet/modlet.toml"},
		{"then ~/.config", home, without("modlet.toml", "/xdg/modlet/modlet.toml"), "/home/someone/.config/modlet/modlet.toml"},
		{"a relative XDG_CONFIG_HOME is ignored", map[string]string{"XDG_CONFIG_HOME": "xdg"}, without("modlet.toml"), "/etc/modlet/modlet.toml"},
		{"MODLET_CONFIG_FILE wins", map[string]string{"MODLET_CONFIG_FILE": "/elsewhere.toml", "HOME": "/home/someone"}, everywhere, "/elsewhere.toml"},
		{"none", home, nil, ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cfg, err := Load(environment(test.env), files(test.files))
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if cfg.File != test.want {
				t.Errorf("Load().File = %q, want %q", cfg.File, test.want)
			}
		})
	}
}

func TestLoadRejectsInvalidSettings(t *testing.T) {
	tests := []struct {
		name  string
		env   map[string]string
		file  string
		wants []string
	}{
		{"port out of range", map[string]string{"MODLET_PORT": "0"}, "", []string{"MODLET_PORT must be a port"}},
		{"port not a number", map[string]string{"MODLET_PORT": "http"}, "", []string{"MODLET_PORT must be a port"}},
		{"guard not a boolean", map[string]string{"MODLET_PROMPT_INJECTION_GUARD": "maybe"}, "", []string{"MODLET_PROMPT_INJECTION_GUARD must be true or false"}},
		{"blank prompt", map[string]string{"MODLET_DEFAULT_SYSTEM_PROMPT": "  "}, "", []string{"MODLET_DEFAULT_SYSTEM_PROMPT must be a prompt"}},
		{"prompt too long", map[string]string{"MODLET_DEFAULT_SYSTEM_PROMPT": strings.Repeat("a", 20001)}, "", []string{"MODLET_DEFAULT_SYSTEM_PROMPT must be a prompt"}},
		{"grace period zero", map[string]string{"MODLET_JOB_GRACE_PERIOD": "0s"}, "", []string{"MODLET_JOB_GRACE_PERIOD must be a positive duration"}},
		{"sweep interval zero", map[string]string{"MODLET_SWEEP_INTERVAL": "0s"}, "", []string{"MODLET_SWEEP_INTERVAL must be a positive duration"}},
		{"retention negative", map[string]string{"MODLET_RETENTION_POSITIVE_DAYS": "-1"}, "", []string{"MODLET_RETENTION_POSITIVE_DAYS must be a number of days"}},
		{"retention over ten years", nil, "[retention]\nunreviewed_days = 3651", []string{"retention.unreviewed_days must be a number of days"}},
		{"encryption key too short", map[string]string{"MODLET_ENCRYPTION_KEY": "AAECAwQFBgcICQoLDA0ODw=="}, "", []string{"MODLET_ENCRYPTION_KEY must be 32 random bytes in base64"}},
		{"encryption key not base64", map[string]string{"MODLET_ENCRYPTION_KEY": "not a key!"}, "", []string{"MODLET_ENCRYPTION_KEY must be 32 random bytes"}},
		{"file value named by its key", nil, "[server]\nport = 70000", []string{"modlet.toml: server.port must be a port"}},
		{"unknown key", nil, "[server]\naddr = \":80\"", []string{`unknown setting "server.addr"`}},
		{"wrong type", nil, "[server]\nport = \"80\"", []string{"server.port: want an integer"}},
		{"not TOML", nil, "port =", []string{"modlet.toml:"}},
		{"every error at once", map[string]string{"MODLET_PORT": "0"}, "[jobs]\ngrace_period = \"-1s\"", []string{"MODLET_PORT", "jobs.grace_period"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fileSystem := map[string]string{}
			if test.file != "" {
				fileSystem["modlet.toml"] = test.file
			}
			_, err := Load(environment(test.env), files(fileSystem))
			if err == nil {
				t.Fatal("Load() error = nil")
			}
			for _, want := range test.wants {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("Load() error = %q, want it to mention %q", err, want)
				}
			}
		})
	}
}

func TestLoadReportsAMissingConfigFile(t *testing.T) {
	_, err := Load(environment(map[string]string{"MODLET_CONFIG_FILE": "/missing.toml"}), files(nil))
	if err == nil || !strings.Contains(err.Error(), "MODLET_CONFIG_FILE") {
		t.Errorf("Load() error = %v, want MODLET_CONFIG_FILE's file reported missing", err)
	}
}

func environment(variables map[string]string) func(string) string {
	return func(name string) string { return variables[name] }
}

func files(contents map[string]string) func(string) ([]byte, error) {
	return func(path string) ([]byte, error) {
		content, ok := contents[path]
		if !ok {
			return nil, fs.ErrNotExist
		}
		return []byte(content), nil
	}
}

func TestTheExampleFileShowsTheDefaults(t *testing.T) {
	content, err := os.ReadFile("../../../modlet.example.toml")
	if err != nil {
		t.Fatal(err)
	}
	uncommented := regexp.MustCompile(`(?m)^# (\w+ = .*)$`).ReplaceAllString(string(content), "$1")

	cfg, err := Load(environment(nil), files(map[string]string{"modlet.toml": uncommented}))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	defaults, _ := Load(environment(nil), files(nil))
	defaults.File = "modlet.toml"
	defaults.Given = cfg.Given
	// encryption.key has no default to show.
	if want := len(settings) - 1; len(cfg.Given) != want {
		t.Errorf("the example shows %d keys, want all %d", len(cfg.Given), want)
	}
	if !reflect.DeepEqual(cfg, defaults) {
		t.Errorf("the example's keys give %+v, want the defaults %+v", cfg, defaults)
	}
}
