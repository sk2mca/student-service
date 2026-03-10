package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	APP_ENV              string
	VAULT_URL            string
	VAULT_TOKEN          string
	POSTGRES_SECRET_PATH string
	MINIO_SECRET_PATH    string
}

func Load() *Config {

	// Try loading .env (works in local only)
	if _, err := os.Stat(".env"); err == nil {
		err := godotenv.Load(".env")
		if err != nil {
			log.Println("Error loading .env")
		}
		log.Println("Running in LOCAL mode")
	} else {
		log.Println("Running in KUBERNETES mode")
	}

	return &Config{
		APP_ENV:              getEnv("APP_ENV", "dev"),
		VAULT_URL:            getEnv("VAULT_URL", ""),
		VAULT_TOKEN:          getEnv("VAULT_TOKEN", ""),
		POSTGRES_SECRET_PATH: getEnv("POSTGRES_SECRET_PATH", ""),
		MINIO_SECRET_PATH:    getEnv("MINIO_SECRET_PATH", ""),
	}
}

func getEnv(key string, fallback string) string {

	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}
