package main

import (
	"log/slog"
	"smol-url/internal/config"
	"smol-url/internal/logger"
)

func main() {
	cfg := config.MustLoad()

	log := logger.NewLogger(cfg.Env)
	log = log.With(slog.String("env", string(cfg.Env)))

	log.Info("initializing server", slog.String("address", cfg.Address))
	log.Debug("logger debug mode enabled")
}
