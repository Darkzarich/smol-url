package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"smol-url/internal/config"
	"smol-url/internal/handlers/url/delete"
	"smol-url/internal/handlers/url/redirect"
	"smol-url/internal/handlers/url/save"
	"smol-url/internal/logger"
	"smol-url/internal/middleware/auth"
	ml "smol-url/internal/middleware/logger"
	"smol-url/internal/storage/sqlite"
	"smol-url/internal/types"

	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"
)

const shutdownTimeout = 5 * time.Second

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	err := run(ctx, os.Getenv("CONFIG_PATH"))

	stop()

	if err != nil {
		slog.Error("smol-url stopped with an error", logger.ErrAttr(err))
		os.Exit(1)
	}
}

func run(ctx context.Context, configPath string) (err error) {
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("load configuration from CONFIG_PATH: %w", err)
	}

	log := logger.NewLogger(cfg.Env)
	log = log.With(slog.String("env", string(cfg.Env)))

	storage, err := sqlite.New(cfg.StoragePath)
	if err != nil {
		return fmt.Errorf("initialize storage: %w", err)
	}
	defer func() {
		if closeErr := storage.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close storage: %w", closeErr))
		}
	}()

	r := newRouter(log, storage, cfg.User, cfg.Password)

	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", cfg.Address)
	if err != nil {
		return fmt.Errorf("listen on %q: %w", cfg.Address, err)
	}

	// Let in-flight requests finish during shutdown, then cancel any remaining work before closing SQLite
	requestCtx, cancelRequests := context.WithCancel(context.Background())
	defer cancelRequests()

	server := &http.Server{
		Handler:      r.Handler(),
		ReadTimeout:  cfg.ReadWriteTimeout,
		WriteTimeout: cfg.ReadWriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
		BaseContext: func(net.Listener) context.Context {
			return requestCtx
		},
	}

	log.Info("HTTP server listening", slog.String("address", listener.Addr().String()))

	return serve(ctx, server, listener)
}

func newRouter(log *slog.Logger, store *sqlite.Storage, user, password string) *gin.Engine {
	r := gin.New()
	r.Use(requestid.New())
	r.Use(gin.CustomRecovery(func(c *gin.Context, _ any) {
		c.Abort()
		if !c.Writer.Written() {
			c.JSON(http.StatusInternalServerError, types.Error("internal server error"))
		}
	}))
	r.Use(ml.New(log))
	r.NoRoute(func(c *gin.Context) {
		c.AbortWithStatusJSON(http.StatusNotFound, types.Error("route not found"))
	})

	basicAuth := auth.New(user, password)
	r.POST("/url", basicAuth, save.New(log, store))
	r.DELETE("/url/:alias", basicAuth, delete.New(log, store))
	r.GET("/:alias", redirect.New(log, store))

	return r
}

func serve(ctx context.Context, server *http.Server, listener net.Listener) error {
	served := make(chan struct{})

	var serveErr error

	go func() {
		defer close(served)
		serveErr = server.Serve(listener)
	}()

	select {
	case <-served:
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	shutdownErr := server.Shutdown(shutdownCtx)
	if shutdownErr != nil {
		shutdownErr = fmt.Errorf("shut down HTTP server: %w", errors.Join(shutdownErr, server.Close()))
	}

	<-served

	if errors.Is(serveErr, http.ErrServerClosed) {
		return shutdownErr
	}

	return errors.Join(fmt.Errorf("serve HTTP: %w", serveErr), shutdownErr)
}
