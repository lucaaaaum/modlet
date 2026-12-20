package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	DatabaseURL string
	Port        int
	// PromptInjectionGuard is the guard reports get when neither their
	// registration nor their profile chooses.
	PromptInjectionGuard bool
	// JobGracePeriod is how long running moderations get to finish when the
	// API stops, before River cancels them and retries them later.
	JobGracePeriod time.Duration
	// SweepInterval is how often reports whose moderation River gave up on are
	// looked for and marked failed.
	SweepInterval time.Duration
}

func Load() (Config, error) {
	port, err := getPortEnv("PORT", 8080)
	if err != nil {
		return Config{}, err
	}
	promptInjectionGuard, err := getBoolEnv("PROMPT_INJECTION_GUARD", true)
	if err != nil {
		return Config{}, err
	}
	jobGracePeriod, err := getPositiveDurationEnv("JOB_GRACE_PERIOD", 60*time.Second)
	if err != nil {
		return Config{}, err
	}
	sweepInterval, err := getPositiveDurationEnv("SWEEP_INTERVAL", time.Minute)
	if err != nil {
		return Config{}, err
	}
	return Config{
		DatabaseURL:          getEnv("DATABASE_URL", "postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable"),
		Port:                 port,
		PromptInjectionGuard: promptInjectionGuard,
		JobGracePeriod:       jobGracePeriod,
		SweepInterval:        sweepInterval,
	}, nil
}

func getPortEnv(key string, fallback int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(v)
	if err != nil || parsed < 1 || parsed > 65535 {
		return 0, fmt.Errorf("%s must be a port from 1 to 65535, got %q", key, v)
	}
	return parsed, nil
}

func getBoolEnv(key string, fallback bool) (bool, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("%s must be true or false, got %q", key, v)
	}
	return parsed, nil
}

// getPositiveDurationEnv rejects a zero or negative duration, which River would
// take as waiting for running jobs forever, or as a periodic job that never
// runs.
func getPositiveDurationEnv(key string, fallback time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(v)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration such as 60s or 2m, got %q", key, v)
	}
	return parsed, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
