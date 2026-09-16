package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port            string
	DatabaseURL     string
	NATSURL         string
	OMSURL          string
	EthRPCURL       string
	AuditLogAddress string
	ChainKey        string
	ChainID         int64
	DomainName      string
	DomainVersion   string
	EIP712Contract  string
}

func Load() Config {

	return Config{
		Port:            getenv("PORT", "8080"),
		DatabaseURL:     getenv("DATABASE_URL", "postgres://dev:dev@localhost:5432/handover?sslmode=disable"),
		NATSURL:         getenv("NATS_URL", "nats://localhost:4222"),
		OMSURL:          getenv("OMS_URL", "http://localhost:8082"),
		EthRPCURL:       getenv("ETH_RPC_URL", "http://localhost:8545"),
		AuditLogAddress: getenv("AUDITLOG_ADDRESS", "0x5FbDB2315678afecb367f032d93F642f64180aa3"),
		ChainKey:        getenv("CHAIN_KEY", "0x59c6995e998f97a5a0044966f0945389dc9e86dae88c7a8412f4603b6b78690d"),
		ChainID:         getenvInt("CHAIN_ID", 31337),
		DomainName:      getenv("EIP712_DOMAIN_NAME", "HandoverVerification"),
		DomainVersion:   getenv("EIP712_DOMAIN_VERSION", "1"),
		EIP712Contract:  getenv("EIP712_VERIFYING_CONTRACT", "0x0000000000000000000000000000000000000000"),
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
