package redirect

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

type URLGetter interface {
	GetURL(ctx context.Context, alias string) (string, error)
}

func New(log *slog.Logger, urlGetter URLGetter) gin.HandlerFunc {
	handlerLog := log.With(slog.String("op", "handlers.url.redirect.New"))

	return func(c *gin.Context) {
		requestLog := handlerLog.With(slog.String("request_id", requestid.Get(c)))

		alias := c.Param("alias")
		if alias == "" {
			requestLog.Info("alias is empty")

			c.JSON(http.StatusBadRequest, types.Error("no alias"))

			return
		}

		resURL, err := urlGetter.GetURL(c.Request.Context(), alias)
		if errors.Is(err, storage.ErrURLNotFound) {
			requestLog.Info("url not found", "alias", alias)

			c.JSON(http.StatusNotFound, types.Error("url not found"))

			return
		}
		if err != nil {
			requestLog.Error("failed to get url", logger.ErrAttr(err))

			c.JSON(http.StatusInternalServerError, types.Error("internal error"))

			return
		}

		requestLog.Info("got url", slog.String("url", resURL))

		c.Redirect(http.StatusFound, resURL)
	}
}
