package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"modlet/internal/infrastructure/encryption"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"modlet/internal/domain/moderation"

	"github.com/BurntSushi/toml"
)

type Config struct {
	// File is the configuration file the settings were read from, empty when
	// none was found.
	File string
	// Given holds the file keys, such as moderation.default_system_prompt, of
	// the settings the file or the environment set, which the API may not
	// change.
	Given       map[string]bool
	DatabaseURL string
	Port        int
	// DefaultSystemPrompt is the system prompt of reports whose registration
	// and profile leave it unset.
	DefaultSystemPrompt string
	// PromptInjectionGuard is the guard reports get when neither their
	// registration nor their profile chooses.
	PromptInjectionGuard bool
	// JobGracePeriod is how long running moderations get to finish when the
	// API stops, before River cancels them and retries them later.
	JobGracePeriod time.Duration
	// EncryptionKey seals provider API keys in the database. It is nil when
	// unset, which only the API refuses, since commands such as token create
	// never read a sealed value.
	EncryptionKey []byte
	// SweepInterval is how often reports whose moderation River gave up on are
	// looked for and marked failed.
	SweepInterval time.Duration
	// The retention periods are how many days reports are kept, by the verdict
	// of their latest review or, for failed and canceled ones, unreviewed; zero
	// keeps them forever.
	RetentionPositiveDays     int
	RetentionNegativeDays     int
	RetentionInconclusiveDays int
	RetentionUnreviewedDays   int
}

const envConfigFile = "MODLET_CONFIG_FILE"

const (
	fileName      = "modlet.toml"
	systemFile    = "/etc/modlet/modlet.toml"
	appConfigDir  = "modlet"
	userConfigDir = ".config"
)

type kind int

const (
	text kind = iota
	integer
	boolean
)

// setting is one configuration value, read from the environment variable env
// or from key in the configuration file.
type setting struct {
	env   string
	key   string
	kind  kind
	apply func(cfg *Config, source, v string) error
}

var settings = []setting{
	{env: "MODLET_DATABASE_URL", key: "database.url", apply: func(cfg *Config, _, v string) error {
		cfg.DatabaseURL = v
		return nil
	}},
	{env: "MODLET_PORT", key: "server.port", kind: integer, apply: func(cfg *Config, source, v string) (err error) {
		cfg.Port, err = parsePort(source, v)
		return err
	}},
	{env: "MODLET_DEFAULT_SYSTEM_PROMPT", key: "moderation.default_system_prompt", apply: func(cfg *Config, source, v string) (err error) {
		cfg.DefaultSystemPrompt, err = parseSystemPrompt(source, v)
		return err
	}},
	{env: "MODLET_PROMPT_INJECTION_GUARD", key: "moderation.prompt_injection_guard", kind: boolean, apply: func(cfg *Config, source, v string) (err error) {
		cfg.PromptInjectionGuard, err = parseBool(source, v)
		return err
	}},
	{env: "MODLET_JOB_GRACE_PERIOD", key: "jobs.grace_period", apply: func(cfg *Config, source, v string) (err error) {
		cfg.JobGracePeriod, err = parsePositiveDuration(source, v)
		return err
	}},
	{env: "MODLET_ENCRYPTION_KEY", key: "encryption.key", apply: func(cfg *Config, source, v string) (err error) {
		cfg.EncryptionKey, err = parseKey(source, v)
		return err
	}},
	{env: "MODLET_SWEEP_INTERVAL", key: "jobs.sweep_interval", apply: func(cfg *Config, source, v string) (err error) {
		cfg.SweepInterval, err = parsePositiveDuration(source, v)
		return err
	}},
	{env: "MODLET_RETENTION_POSITIVE_DAYS", key: "retention.positive_days", kind: integer, apply: func(cfg *Config, source, v string) (err error) {
		cfg.RetentionPositiveDays, err = parseRetentionDays(source, v)
		return err
	}},
	{env: "MODLET_RETENTION_NEGATIVE_DAYS", key: "retention.negative_days", kind: integer, apply: func(cfg *Config, source, v string) (err error) {
		cfg.RetentionNegativeDays, err = parseRetentionDays(source, v)
		return err
	}},
	{env: "MODLET_RETENTION_INCONCLUSIVE_DAYS", key: "retention.inconclusive_days", kind: integer, apply: func(cfg *Config, source, v string) (err error) {
		cfg.RetentionInconclusiveDays, err = parseRetentionDays(source, v)
		return err
	}},
	{env: "MODLET_RETENTION_UNREVIEWED_DAYS", key: "retention.unreviewed_days", kind: integer, apply: func(cfg *Config, source, v string) (err error) {
		cfg.RetentionUnreviewedDays, err = parseRetentionDays(source, v)
		return err
	}},
}

// value is a setting as text, the form the environment gives it, with where it
// came from for error messages.
type value struct {
	text   string
	source string
}

// Load reads the settings from the configuration file and the environment,
// through getenv and readFile, reporting every invalid setting at once. A
// variable overrides the file's key, so a secret can stay out of the file.
func Load(getenv func(string) string, readFile func(string) ([]byte, error)) (Config, error) {
	cfg := Config{
		DatabaseURL:          "postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable",
		Port:                 8080,
		DefaultSystemPrompt:  moderation.DefaultSystemPrompt,
		PromptInjectionGuard: true,
		JobGracePeriod:       60 * time.Second,
		SweepInterval:        time.Minute,
	}
	var errs []error

	values := map[string]value{}
	path, content, err := findFile(getenv, readFile)
	if err != nil {
		errs = append(errs, err)
	} else if path != "" {
		cfg.File = path
		fileValues, err := readSettings(path, content)
		errs = append(errs, err)
		maps.Copy(values, fileValues)
	}
	for _, s := range settings {
		if v := getenv(s.env); v != "" {
			values[s.env] = value{text: v, source: s.env}
		}
	}

	cfg.Given = map[string]bool{}
	for _, s := range settings {
		if _, ok := values[s.env]; ok {
			cfg.Given[s.key] = true
		}
	}
	for _, s := range settings {
		if v, ok := values[s.env]; ok {
			errs = append(errs, s.apply(&cfg, v.source, v.text))
		}
	}
	if err := errors.Join(errs...); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func findFile(getenv func(string) string, readFile func(string) ([]byte, error)) (string, []byte, error) {
	if path := getenv(envConfigFile); path != "" {
		content, err := readFile(path)
		if err != nil {
			return "", nil, fmt.Errorf("%s: %w", envConfigFile, err)
		}
		return path, content, nil
	}
	for _, path := range searchedFiles(getenv) {
		content, err := readFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", nil, err
		}
		return path, content, nil
	}
	return "", nil, nil
}

func searchedFiles(getenv func(string) string) []string {
	paths := []string{fileName}
	// The XDG Base Directory specification makes a relative
	// XDG_CONFIG_HOME invalid, to be ignored.
	if dir := getenv("XDG_CONFIG_HOME"); filepath.IsAbs(dir) {
		paths = append(paths, filepath.Join(dir, appConfigDir, fileName))
	}
	if home := getenv("HOME"); filepath.IsAbs(home) {
		path := filepath.Join(home, userConfigDir, appConfigDir, fileName)
		if !slices.Contains(paths, path) {
			paths = append(paths, path)
		}
	}
	return append(paths, systemFile)
}

func readSettings(path string, content []byte) (map[string]value, error) {
	var document map[string]any
	if _, err := toml.Decode(string(content), &document); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	keys := map[string]any{}
	flatten(document, "", keys)

	values := map[string]value{}
	var errs []error
	for _, key := range slices.Sorted(maps.Keys(keys)) {
		i := slices.IndexFunc(settings, func(s setting) bool { return s.key == key })
		if i < 0 {
			errs = append(errs, fmt.Errorf("%s: unknown setting %q", path, key))
			continue
		}
		v, err := textOf(settings[i].kind, keys[key])
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %s: %w", path, key, err))
			continue
		}
		values[settings[i].env] = value{text: v, source: path + ": " + key}
	}
	return values, errors.Join(errs...)
}

func flatten(table map[string]any, prefix string, keys map[string]any) {
	for name, v := range table {
		if prefix != "" {
			name = prefix + "." + name
		}
		if inner, ok := v.(map[string]any); ok {
			flatten(inner, name, keys)
		} else {
			keys[name] = v
		}
	}
}

func textOf(k kind, raw any) (string, error) {
	switch k {
	case integer:
		if n, ok := raw.(int64); ok {
			return strconv.FormatInt(n, 10), nil
		}
		return "", fmt.Errorf("want an integer, got %v", raw)
	case boolean:
		if b, ok := raw.(bool); ok {
			return strconv.FormatBool(b), nil
		}
		return "", fmt.Errorf("want true or false, got %v", raw)
	default:
		if s, ok := raw.(string); ok {
			return s, nil
		}
		return "", fmt.Errorf("want a string, got %v", raw)
	}
}

func parsePort(source, v string) (int, error) {
	parsed, err := strconv.Atoi(v)
	if err != nil || parsed < 1 || parsed > 65535 {
		return 0, fmt.Errorf("%s must be a port from 1 to 65535, got %q", source, v)
	}
	return parsed, nil
}

// maxSystemPromptLen matches the system_prompt column of profiles and report
// configurations, which store the prompt a report resolves to.
const maxSystemPromptLen = 20000

func parseSystemPrompt(source, v string) (string, error) {
	if strings.TrimSpace(v) == "" || utf8.RuneCountInString(v) > maxSystemPromptLen {
		return "", fmt.Errorf("%s must be a prompt of 1 to %d characters", source, maxSystemPromptLen)
	}
	return v, nil
}

func parseBool(source, v string) (bool, error) {
	parsed, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("%s must be true or false, got %q", source, v)
	}
	return parsed, nil
}

// parsePositiveDuration rejects a zero or negative duration, which River would
// take as waiting for running jobs forever, or as a periodic job that never
// runs.
func parsePositiveDuration(source, v string) (time.Duration, error) {
	parsed, err := time.ParseDuration(v)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration such as 60s or 2m, got %q", source, v)
	}
	return parsed, nil
}

func parseKey(source, v string) ([]byte, error) {
	parsed, err := base64.StdEncoding.DecodeString(v)
	if err != nil || len(parsed) != encryption.KeySize {
		return nil, fmt.Errorf("%s must be %d random bytes in base64, such as the output of openssl rand -base64 %d", source, encryption.KeySize, encryption.KeySize)
	}
	return parsed, nil
}

func parseRetentionDays(source, v string) (int, error) {
	parsed, err := strconv.Atoi(v)
	if err != nil || parsed < 0 || parsed > 3650 {
		return 0, fmt.Errorf("%s must be a number of days from 0 (keep forever) to 3650, got %q", source, v)
	}
	return parsed, nil
}
