package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port          string
	DatabaseURL   string
	RegistryURL   string
	NATSURL       string
	ChainID       int64
	AuditContract string
	DomainName    string
	DomainVersion string
	DemoMode      bool
}

func Load() Config {

	return Config{
		Port:          getenv("PORT", "8080"),
		DatabaseURL:   getenv("DATABASE_URL", "postgres://dev:dev@localhost:5432/handover?sslmode=disable"),
		RegistryURL:   getenv("REGISTRY_URL", "http://localhost:8081"),
		NATSURL:       getenv("NATS_URL", "nats://localhost:4222"),
		ChainID:       getenvInt("CHAIN_ID", 31337),
		AuditContract: getenv("AUDIT_CONTRACT", "0x0000000000000000000000000000000000000000"),
		DomainName:    getenv("EIP712_DOMAIN_NAME", "HandoverVerification"),
		DomainVersion: getenv("EIP712_DOMAIN_VERSION", "1"),
		DemoMode:      getenv("DEMO_MODE", "false") == "true",
	}
}

func getenv(key, fallback string) string {

	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getenvInt(key string, fallback int64) int64 {

	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return fallback
}
