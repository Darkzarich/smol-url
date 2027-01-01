package delete

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"smol-url/internal/logger"
	"smol-url/internal/storage"
	"smol-url/internal/types"

	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"
)

type URLDeleter interface {
	DeleteURL(ctx context.Context, alias string) error
}

func New(log *slog.Logger, urlDeleter URLDeleter) gin.HandlerFunc {
	handlerLog := log.With(slog.String("op", "handlers.url.delete.New"))

	return func(c *gin.Context) {
		requestLog := handlerLog.With(slog.String("request_id", requestid.Get(c)))

		alias := c.Param("alias")
		if alias == "" {
			requestLog.Info("alias is empty")

			c.JSON(http.StatusBadRequest, types.Error("no alias"))

			return
		}

		err := urlDeleter.DeleteURL(c.Request.Context(), alias)
		if errors.Is(err, storage.ErrURLNotFound) {
			requestLog.Info("url not found", "alias", alias)

			c.JSON(http.StatusNotFound, types.Error("url not found"))

			return
		}
		if err != nil {
			requestLog.Error("failed to delete url", logger.ErrAttr(err))

			c.JSON(http.StatusInternalServerError, types.Error("failed to delete url"))

			return
		}

		requestLog.Info("url deleted", slog.String("alias", alias))

		c.JSON(http.StatusOK, types.OK())
	}
}
