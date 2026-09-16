package config

import (
	"os"
)

type Config struct {
	Port        string
	DatabaseURL string
	NATSURL     string
}

func Load() Config {

	return Config{
		Port:        getenv("PORT", "8080"),
		DatabaseURL: getenv("DATABASE_URL", "postgres://dev:dev@localhost:5432/handover?sslmode=disable"),
		NATSURL:     getenv("NATS_URL", "nats://localhost:4222"),
	}
}

func getenv(key, fallback string) string {

	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
