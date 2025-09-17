package config

import "os"

type Config struct {
	PostgresDSN string
	RedisAddr   string
	HTTPPort    string
	MetricsPort string
}

func LoadFromEnv() *Config {
	return &Config{
		PostgresDSN: getenv("POSTGRES_DSN", "postgres://user:pass@localhost:5432/pulsetrack?sslmode=disable"),
		RedisAddr:   getenv("REDIS_ADDR", "localhost:6379"),
		HTTPPort:    getenv("HTTP_PORT", "8081"),
		MetricsPort: getenv("METRICS_PORT", "9091"),
	}
}

func getenv(k, def string) string {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	return v
}
