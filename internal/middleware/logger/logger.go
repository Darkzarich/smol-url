package logger

import (
	"log/slog"
	"time"

	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"
)

func New(log *slog.Logger) gin.HandlerFunc {
	log = log.With(
		slog.String("component", "middleware/logger"),
	)

	log.Info("logger middleware enabled")

	return func(c *gin.Context) {
		entry := log.With(
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
			slog.String("query", c.Request.URL.RawQuery),
			slog.String("remote_addr", c.ClientIP()), // or c.Request.RemoteAddr
			slog.String("user_agent", c.Request.UserAgent()),
			slog.String("ip", c.ClientIP()),
			slog.String("request_id", requestid.Get(c)),
		)

		t1 := time.Now()

		defer func() {
			entry.Info("request completed",
				slog.Int("status", c.Writer.Status()),
				slog.Int("bytes", c.Writer.Size()),
				slog.String("duration", time.Since(t1).String()),
			)
		}()

		c.Next()
	}
}
