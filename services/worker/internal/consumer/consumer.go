package consumer

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/yourname/pulsetrack/services/common/logger"
	"github.com/yourname/pulsetrack/services/common/metrics"
	"github.com/yourname/pulsetrack/services/worker/internal/config"
	"github.com/yourname/pulsetrack/services/worker/internal/processor"
	"github.com/yourname/pulsetrack/services/worker/internal/storage"
)

type Consumer struct {
	rdb   *redis.Client
	cfg   *config.Config
	db    *storage.DB
	proc  *processor.Processor
}

func NewConsumer(cfg *config.Config, db *storage.DB) *Consumer {
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	return &Consumer{
		rdb:  rdb,
		cfg:  cfg,
		db:   db,
		proc: processor.NewProcessor(),
	}
}

func (c *Consumer) Start(ctx context.Context) {
	logger.Log.Sugar().Infow("worker started", "stream", c.cfg.RedisStream, "group", c.cfg.Group)

	for {
		select {
		case <-ctx.Done():
			return
		default:
			res, err := c.rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
				Group:    c.cfg.Group,
				Consumer: c.cfg.Consumer,
				Streams:  []string{c.cfg.RedisStream, ">"},
				Count:    10,
				Block:    5 * time.Second,
			}).Result()

			if err != nil && err != redis.Nil {
				logger.Log.Sugar().Errorw("XReadGroup error", "err", err)
				continue
			}
			for _, stream := range res {
				for _, msg := range stream.Messages {
					val := msg.Values["event"].(string)
					var event map[string]interface{}
					if err := json.Unmarshal([]byte(val), &event); err != nil {
						logger.Log.Sugar().Errorw("unmarshal error", "err", err)
						continue
					}

					// Process + store
					enriched := c.proc.Enrich(event)
					if err := c.db.InsertEvent(ctx, enriched); err != nil {
						logger.Log.Sugar().Errorw("db insert error", "err", err)
						continue
					}
					metrics.IncrementCounter("pulsetrack_worker_events_processed_total")

					// Acknowledge
					c.rdb.XAck(ctx, c.cfg.RedisStream, c.cfg.Group, msg.ID)
				}
			}
		}
	}
}
