package main

import (
	"log/slog"
	"smol-url/internal/config"
	"smol-url/internal/logger"
	"smol-url/internal/storage/sqlite"
)

func main() {
	cfg := config.MustLoad()

	log := logger.NewLogger(cfg.Env)
	log = log.With(slog.String("env", string(cfg.Env)))

	storage, err := sqlite.New(cfg.StoragePath)
	if err != nil {
		log.Error("failed to initialize storage", logger.ErrAttr(err))
	}

	log.Info("initializing server", slog.String("address", cfg.Address))
	log.Debug("logger debug mode enabled")
}
