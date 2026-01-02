package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ElasticsearchURL      string
	ElasticsearchUsername string
	ElasticsearchPassword string
	ServerPort            string
}

func Load() *Config {
	// Load .env file if it exists (optional)
	_ = godotenv.Load()

	cfg := &Config{
		ElasticsearchURL:      getEnv("ELASTICSEARCH_URL", "http://localhost:9200"),
		ElasticsearchUsername: getEnv("ELASTICSEARCH_USERNAME", ""),
		ElasticsearchPassword: getEnv("ELASTICSEARCH_PASSWORD", ""),
		ServerPort:            getEnv("SERVER_PORT", "8080"),
	}

	log.Printf("Configuration loaded: ES URL=%s, Server Port=%s", cfg.ElasticsearchURL, cfg.ServerPort)
	return cfg
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
