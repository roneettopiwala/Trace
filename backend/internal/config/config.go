package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL  string
	ClaudeAPIKey string
	ExaAPIKey    string
	Port         string
}

func Load() *Config {
	godotenv.Load()

	return &Config{
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		ClaudeAPIKey: os.Getenv("CLAUDE_API_KEY"),
		ExaAPIKey:    os.Getenv("EXA_API_KEY"),
		Port:         getEnvOrDefault("PORT", "8080"),
	}
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
