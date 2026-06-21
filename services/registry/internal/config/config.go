package config

import (
	"os"
)

type Config struct {
	Port        string
	DatabaseURL string
}

func LoadConfig() Config {

	return Config{
		Port:        getenv("PORT", "8080"),
		DatabaseURL: getenv("DATABASE_URL", "postgres://dev:dev@localhost:5432/handover?sslmode=disable"),
	}
}

func getenv(key, fallback string) string {

	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
