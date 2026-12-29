package delete

import (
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
	DeleteURL(alias string) error
}

func New(log *slog.Logger, urlDeleter URLDeleter) gin.HandlerFunc {
	return func(c *gin.Context) {
		const op = "handlers.url.delete.New"

		log = log.With(
			slog.String("op", op),
			slog.String("request_id", requestid.Get(c)),
		)

		alias := c.Param("alias")
		if alias == "" {
			log.Info("alias is empty")

			c.JSON(http.StatusBadRequest, types.Error("no alias"))

			return
		}

		err := urlDeleter.DeleteURL(alias)
		if errors.Is(err, storage.ErrURLNotFound) {
			log.Info("url not found", "alias", alias)

			c.JSON(http.StatusNotFound, types.Error("url not found"))

			return
		}
		if err != nil {
			log.Error("failed to delete url", logger.ErrAttr(err))

			c.JSON(http.StatusInternalServerError, types.Error("failed to delete url"))

			return
		}

		log.Info("url deleted", slog.String("alias", alias))

		c.JSON(http.StatusOK, types.OK())
	}
}
