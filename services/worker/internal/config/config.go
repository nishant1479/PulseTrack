package config

import "os"

type Config struct {
	RedisAddr   string
	RedisStream string
	Group       string
	Consumer    string
	DBURL       string
	MetricsPort string
}

func LoadFromEnv() *Config {
	return &Config{
		RedisAddr:   getenv("REDIS_ADDR", "localhost:6379"),
		RedisStream: getenv("REDIS_STREAM", "pulsetrack:events"),
		Group:       getenv("REDIS_GROUP", "pulsetrack-group"),
		Consumer:    getenv("REDIS_CONSUMER", "worker-1"),
		DBURL:       getenv("DB_URL", "postgres://user:pass@localhost:5432/pulsetrack?sslmode=disable"),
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
