package queue

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/yourname/pulsetrack/services/ingestion/internal/config"
	"github.com/yourname/pulsetrack/services/ingestion/internal/models"
	"github.com/yourname/pulsetrack/services/common/logger"
)

type Publisher struct {
	client *redis.Client
	stream string
}

func NewPublisher(cfg *config.Config) *Publisher {
	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
	})
	return &Publisher{
		client: rdb,
		stream: cfg.RedisStream,
	}
}

// Publish pushes event JSON into Redis Stream (XADD)
func (p *Publisher) Publish(ctx context.Context, ev *models.Event) (string, error) {
	b, err := json.Marshal(ev)
	if err != nil {
		return "", err
	}
	args := &redis.XAddArgs{
		Stream: p.stream,
		ID:     "*",
		Values: map[string]interface{}{
			"event": string(b),
		},
		MaxLen: 0,
	}
	res, err := p.client.XAdd(ctx, args).Result()
	if err != nil {
		logger.Log.Sugar().Errorw("redis xadd error", "err", err)
		return "", err
	}
	return res, nil
}

// Ping for health checks
func (p *Publisher) Ping(ctx context.Context) error {
	_, err := p.client.Ping(ctx).Result()
	return err
}

// Close closes redis client
func (p *Publisher) Close() error {
	return p.client.Close()
}
