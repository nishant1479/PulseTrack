package config

import (
	"os"
)

type Config struct {
	HTTPPort   string // e.g., "8080"
	GRPCPort   string // e.g., "50051"
	RedisAddr  string
	APIKey     string
	MetricsPort string // e.g., "9090"
	RedisStream string
}

func LoadFromEnv() *Config {
	c := &Config{
		HTTPPort:   getenv("HTTP_PORT", "8080"),
		GRPCPort:   getenv("GRPC_PORT", "50051"),
		RedisAddr:  getenv("REDIS_ADDR", "localhost:6379"),
		APIKey:     getenv("API_KEY", "secret123"),
		MetricsPort: getenv("METRICS_PORT", "9090"),
		RedisStream: getenv("REDIS_STREAM", "pulsetrack:events"),
	}
	return c
}

func getenv(k, def string) string {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	return v
}
