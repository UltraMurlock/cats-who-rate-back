package main

import (
	_ "embed"
	"log/slog"
	"os"
	"unnamed-app-back/internal/common/config"
	"unnamed-app-back/internal/repository"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	db, err := repository.NewDB(cfg.Database)
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}

	if err := repository.Migrate(db, cfg.Database.Driver); err != nil {
		logger.Error("failed to migrate database", "error", err)
		os.Exit(1)
	}
}
