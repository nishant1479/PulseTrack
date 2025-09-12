package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/yourname/pulsetrack/services/common/logger"
	"github.com/yourname/pulsetrack/services/common/metrics"
	ingest "github.com/yourname/pulsetrack/services/ingestion/internal/handlers"
	"github.com/yourname/pulsetrack/services/ingestion/internal/config"
)

func main() {
	// init logger
	logger.Init()
	defer logger.Sync()

	cfg := config.LoadFromEnv()

	// start prometheus metrics server
	go metrics.StartServer(cfg.MetricsPort)

	// init ingestion handlers (includes Redis client)
	h, err := ingest.NewHandler(cfg)
	if err != nil {
		logger.Log.Sugar().Fatalw("failed to create ingestion handler", "error", err)
	}

	// start HTTP server
	httpSrv := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.HTTPPort),
		Handler: h.Router(), // Gin/chi or net/http handler
	}

	// start gRPC server
	grpcLis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		logger.Log.Sugar().Fatalw("failed to listen grpc", "error", err)
	}
	grpcSrv := h.GRPCServer(grpcLis)

	// graceful shutdown
	go func() {
		logger.Log.Sugar().Infow("starting http server", "addr", httpSrv.Addr)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Sugar().Errorw("http server error", "error", err)
		}
	}()

	go func() {
		logger.Log.Sugar().Infow("starting grpc server", "addr", grpcLis.Addr().String())
		if err := grpcSrv.Serve(grpcLis); err != nil {
			logger.Log.Sugar().Errorw("grpc server error", "error", err)
		}
	}()

	// wait for SIGINT
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit
	logger.Log.Sugar().Infow("shutting down ingestion service")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpSrv.Shutdown(ctx); err != nil {
		logger.Log.Sugar().Errorw("http shutdown error", "error", err)
	}
	grpcSrv.GracefulStop()
	logger.Log.Sugar().Infow("service stopped")
}
