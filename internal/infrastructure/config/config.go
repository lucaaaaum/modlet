package config

import "os"

type Config struct {
	DatabaseURL  string
	OpenAIAPIKey string
	OllamaHost   string
}

func Load() Config {
	return Config{
		DatabaseURL:  getEnv("DATABASE_URL", "postgresql://postgres:pass@localhost:5432/modlet?sslmode=disable"),
		OpenAIAPIKey: os.Getenv("OPENAI_API_KEY"),
		OllamaHost:   getEnv("OLLAMA_HOST", "http://localhost:11434"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
