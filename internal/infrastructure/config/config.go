package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	DatabaseURL  string
	OpenAIAPIKey string
	// PromptInjectionGuard is the guard reports get when neither their
	// registration nor their profile chooses.
	PromptInjectionGuard bool
}

func Load() (Config, error) {
	promptInjectionGuard, err := getBoolEnv("PROMPT_INJECTION_GUARD", true)
	if err != nil {
		return Config{}, err
	}
	return Config{
		DatabaseURL:          getEnv("DATABASE_URL", "postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable"),
		OpenAIAPIKey:         os.Getenv("OPENAI_API_KEY"),
		PromptInjectionGuard: promptInjectionGuard,
	}, nil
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

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
