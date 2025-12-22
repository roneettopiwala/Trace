package config


import(
	"os"

	"github.com/joho/godotenv"
)


type Config struct {
	DatabaseURL           string
	GoogleAPIKey          string
	GoogleSearchEngineID  string
	Port                  string
}

func Load() *Config {
	godotenv.Load()

	return &Config{
		DatabaseURL:          os.Getenv("DATABASE_URL"),
		GoogleAPIKey:         os.Getenv("GOOGLE_API_KEY"),
		GoogleSearchEngineID: os.Getenv("GOOGLE_SEARCH_ENGINE_ID"),
		Port:                 getEnvOrDefault("PORT", "8080"),
	}
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}