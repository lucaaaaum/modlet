package config

import "os"

type Config struct {
	DatabaseURL  string
	OpenAIAPIKey string
}

func Load() Config {
	return Config{
		DatabaseURL:  getEnv("DATABASE_URL", "postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable"),
		OpenAIAPIKey: os.Getenv("OPENAI_API_KEY"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
