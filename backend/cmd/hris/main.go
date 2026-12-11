package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"hr-information-system/internal/config"
	httpapi "hr-information-system/internal/handler/http"
	"hr-information-system/internal/repository/postgres"
	"hr-information-system/internal/repository/redis"
	"hr-information-system/internal/service"
	"hr-information-system/migrations"
)

func main() {
	cfg := config.MustLoad()
	logger := NewLogger(cfg.Env)
	if err := run(cfg, logger); err != nil {
		logger.Error("server stopped", zap.Error(err))
		logger.Sync()
		os.Exit(1)
	}
	logger.Sync()
}

func run(cfg *config.Config, logger *zap.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	startup, cancel := context.WithTimeout(ctx, 15*time.Second)

	db, err := postgres.Open(startup, cfg.DBConnString())
	cancel()
	if err != nil {
		return err
	}
	defer db.Close()
	migrationCtx, finishMigration := context.WithTimeout(ctx, 5*time.Minute)
	err = migrations.Apply(migrationCtx, db.Pool)
	finishMigration()
	if err != nil {
		return fmt.Errorf("подготовка схемы PostgreSQL: %w", err)
	}

	startup, cancel = context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	sessions := redis.New(cfg.RedisDB.Address)
	defer sessions.Close()
	if err = sessions.Ping(startup).Err(); err != nil {
		return err
	}

	auth := service.NewAuth(db, sessions)
	personnel := service.NewPersonnel(db)
	admin := service.NewAdmin(db)
	health := service.NewHealth(db, sessions)
	for role, prefix := range map[string]string{"admin": "ADMIN", "hr": "HR"} {
		if err = auth.Bootstrap(startup, os.Getenv("BOOTSTRAP_"+prefix+"_EMAIL"), os.Getenv("BOOTSTRAP_"+prefix+"_PASSWORD"), role); err != nil {
			return err
		}
	}

	srv := &http.Server{
		Addr:              cfg.HTTPServer.Address,
		Handler:           httpapi.NewRouter(auth, personnel, admin, health, logger, cfg.Env == "production", cfg.Author),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	done := make(chan error, 1)
	go func() { done <- srv.ListenAndServe() }()
	logger.Info("HTTP server starting", zap.String("address", srv.Addr))

	select {
	case err = <-done:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}

func NewLogger(envCfg string) *zap.Logger {
	var cfgLog zap.Config
	level := zapcore.DebugLevel

	switch envCfg {
	case "production":
		cfgLog = zap.NewProductionConfig()
		level = zapcore.InfoLevel
	default:
		cfgLog = zap.NewDevelopmentConfig()
	}

	cfgLog.Level = zap.NewAtomicLevelAt(level)
	logger, err := cfgLog.Build()
	if err != nil {
		log.Fatalf("cannot build logger: %s", err)
	}

	return logger
}
