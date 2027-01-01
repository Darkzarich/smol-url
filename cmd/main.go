package main

import (
	"log/slog"
	"net/http"
	"os"

	"smol-url/internal/config"
	"smol-url/internal/handlers/url/delete"
	"smol-url/internal/handlers/url/redirect"
	"smol-url/internal/handlers/url/save"
	"smol-url/internal/logger"
	"smol-url/internal/middleware/auth"
	ml "smol-url/internal/middleware/logger"
	"smol-url/internal/storage/sqlite"

	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load(os.Getenv("CONFIG_PATH"))
	if err != nil {
		slog.Error("failed to load configuration from CONFIG_PATH", logger.ErrAttr(err))
		os.Exit(1)
	}

	log := logger.NewLogger(cfg.Env)
	log = log.With(slog.String("env", string(cfg.Env)))

	storage, err := sqlite.New(cfg.StoragePath)
	if err != nil {
		log.Error("failed to initialize storage", logger.ErrAttr(err))
		os.Exit(1)
	}

	r := gin.New()

	r.Use(requestid.New())
	r.Use(gin.CustomRecovery(func(c *gin.Context, recovered any) {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"error": "internal server error",
		})
	}))
	r.Use(ml.New(log))

	basicAuth := auth.New(cfg.User, cfg.Password)

	r.POST("/url", basicAuth, save.New(log, storage))
	r.DELETE("/url/:alias", basicAuth, delete.New(log, storage))
	r.GET("/:alias", redirect.New(log, storage))

	log.Info("initializing server", slog.String("address", cfg.Address))
	log.Debug("logger debug mode enabled")

	if err := r.Run(cfg.Address); err != nil {
		log.Error("failed to run HTTP server", logger.ErrAttr(err))
		os.Exit(1)
	}
}
