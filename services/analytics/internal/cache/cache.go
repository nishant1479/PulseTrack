package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/yourname/pulsetrack/services/analytics/internal/config"
)

type Cache struct {
	rdb *redis.Client
}

func NewRedis(cfg *config.Config) *Cache {
	return &Cache{
		rdb: redis.NewClient(&redis.Options{Addr: cfg.RedisAddr}),
	}
}

func (c *Cache) Get(ctx context.Context, key string) (string, error) {
	return c.rdb.Get(ctx, key).Result()
}

func (c *Cache) Set(ctx context.Context, key, val string, ttl time.Duration) error {
	return c.rdb.Set(ctx, key, val, ttl).Err()
}
