package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/sudocod/open-insurance-api/pkg/config"
	"github.com/sudocod/open-insurance-api/pkg/logger"
	"github.com/sudocod/open-insurance-api/services/identity/server"
	"go.uber.org/zap"
)

func main() {
	_ = godotenv.Load()

	cfg := config.LoadService("identity")
	pgCfg := config.LoadPostgres()
	jwtCfg := config.LoadJWT()

	log, err := logger.New(cfg.LogLevel, cfg.Environment)
	if err != nil {
		panic(err)
	}
	defer func() { _ = log.Sync() }()

	log.Info("starting identity service",
		zap.String("env", cfg.Environment),
		zap.Int("http_port", cfg.HTTPPort),
		zap.Int("grpc_port", cfg.GRPCPort),
	)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	srv, err := server.New(cfg, pgCfg, jwtCfg, log)
	if err != nil {
		log.Fatal("failed to initialize identity service", zap.Error(err))
	}

	if err := srv.Run(ctx); err != nil {
		log.Fatal("identity service stopped with error", zap.Error(err))
		os.Exit(1)
	}
}
