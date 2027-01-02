package save

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"

	"smol-url/internal/logger"
	"smol-url/internal/storage"
	"smol-url/internal/types"

	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"
	gonanoid "github.com/matoous/go-nanoid/v2"
)

const (
	aliasLength          = 6
	maxGeneratedAttempts = 3
	maxDestinationBytes  = 2048
)

var customAliasPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

type Request struct {
	URL   string `json:"url" binding:"required"`
	Alias string `json:"alias,omitempty"`
}

type Response struct {
	types.Response
	Alias string `json:"alias,omitempty"`
}

type URLSaver interface {
	SaveURL(ctx context.Context, URL, alias string) (int64, error)
}

func New(log *slog.Logger, urlSaver URLSaver) gin.HandlerFunc {
	handlerLog := log.With(slog.String("op", "handlers.url.save.New"))

	return func(c *gin.Context) {
		requestLog := handlerLog.With(slog.String("request_id", requestid.Get(c)))

		var req Request

		err := c.ShouldBindJSON(&req)
		if errors.Is(err, io.EOF) {
			requestLog.Error("request body is empty")

			c.JSON(http.StatusBadRequest, types.Error("empty request"))

			return
		}
		if err != nil {
			requestLog.Error("failed to decode request body", logger.ErrAttr(err))

			c.JSON(http.StatusBadRequest, types.Error("failed to decode request"))

			return
		}

		if len(req.URL) > maxDestinationBytes {
			c.JSON(http.StatusBadRequest, types.Error("url must be at most 2048 bytes"))
			return
		}

		destination, err := url.Parse(req.URL)
		if err != nil || (destination.Scheme != "http" && destination.Scheme != "https") || destination.Hostname() == "" {
			c.JSON(http.StatusBadRequest, types.Error("url must be an absolute HTTP or HTTPS URL with a hostname"))
			return
		}

		if req.Alias != "" && !customAliasPattern.MatchString(req.Alias) {
			c.JSON(http.StatusBadRequest, types.Error("alias must contain 1 to 64 letters, digits, underscores, or hyphens"))
			return
		}

		requestLog.Info("request body decoded", slog.Any("req", req))

		for range maxGeneratedAttempts {
			alias := req.Alias
			if alias == "" {
				alias, err = gonanoid.New(aliasLength)
				if err != nil {
					requestLog.Error("failed to generate random alias", logger.ErrAttr(err))
					c.JSON(http.StatusInternalServerError, types.Error("failed to generate alias"))
					return
				}
			}

			id, err := urlSaver.SaveURL(c.Request.Context(), req.URL, alias)
			if errors.Is(err, storage.ErrAliasTaken) {
				if req.Alias == "" {
					continue
				}

				requestLog.Info("alias already taken", slog.String("alias", alias))
				c.JSON(http.StatusConflict, types.Error("alias already taken"))
				return
			}
			if err != nil {
				requestLog.Error("failed to add url", logger.ErrAttr(err))
				c.JSON(http.StatusInternalServerError, types.Error("failed to add url"))
				return
			}

			requestLog.Info("url added", slog.Int64("id", id))
			responseOK(c, alias)
			return
		}

		requestLog.Error("generated alias attempts exhausted")
		c.JSON(http.StatusInternalServerError, types.Error("failed to allocate alias"))
	}
}

func responseOK(c *gin.Context, alias string) {
	c.JSON(http.StatusOK, Response{
		Response: types.OK(),
		Alias:    alias,
	})
}
