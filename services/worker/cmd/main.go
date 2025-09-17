package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yourname/pulsetrack/services/common/logger"
	"github.com/yourname/pulsetrack/services/common/metrics"
	"github.com/yourname/pulsetrack/services/worker/internal/config"
	"github.com/yourname/pulsetrack/services/worker/internal/consumer"
	"github.com/yourname/pulsetrack/services/worker/internal/storage"
)

func main() {
	logger.Init()
	defer logger.Sync()

	cfg := config.LoadFromEnv()

	// Start metrics server
	go metrics.StartServer(cfg.MetricsPort)

	// Init DB
	db, err := storage.NewDB(cfg)
	if err != nil {
		logger.Log.Sugar().Fatalw("failed to init db", "err", err)
	}
	defer db.Close()

	// Start consumer
	c := consumer.NewConsumer(cfg, db)
	ctx, cancel := context.WithCancel(context.Background())
	go c.Start(ctx)

	// Wait for termination
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh
	logger.Log.Sugar().Infow("shutting down worker...")

	cancel()
	time.Sleep(2 * time.Second)
}
