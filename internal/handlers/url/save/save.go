package save

import (
	"errors"
	"io"
	"log/slog"
	"net/http"

	"smol-url/internal/logger"
	"smol-url/internal/storage"
	"smol-url/internal/types"

	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"
	gonanoid "github.com/matoous/go-nanoid/v2"
)

const aliasLength = 6

type Request struct {
	URL   string `json:"url" binding:"required,url"`
	Alias string `json:"alias,omitempty"`
}

type Response struct {
	types.Response
	Alias string `json:"alias,omitempty"`
}

type URLSaver interface {
	SaveURL(URL, alias string) (int64, error)
}

func New(log *slog.Logger, urlSaver URLSaver) gin.HandlerFunc {
	return func(c *gin.Context) {
		const op = "handlers.url.save.New"

		log = log.With(
			slog.String("op", op),
			slog.String("request_id", requestid.Get(c)),
		)

		var req Request

		err := c.ShouldBindJSON(&req)
		if errors.Is(err, io.EOF) {
			log.Error("request body is empty")

			c.JSON(http.StatusBadRequest, types.Error("empty request"))

			return
		}
		if err != nil {
			log.Error("failed to decode request body", logger.ErrAttr(err))

			c.JSON(http.StatusBadRequest, types.Error("failed to decode request"))

			return
		}

		log.Info("request body decoded", slog.Any("req", req))

		alias := req.Alias
		if alias == "" {
			alias, err = gonanoid.New(aliasLength)
			if err != nil {
				log.Error("failed to generate random alias", logger.ErrAttr(err))

				return
			}
		}

		id, err := urlSaver.SaveURL(req.URL, alias)
		if errors.Is(err, storage.ErrURLExists) {
			log.Info("url already exists", slog.String("url", req.URL))

			c.JSON(http.StatusBadRequest, types.Error("url already exists"))

			return
		}
		if err != nil {
			log.Error("failed to add url", logger.ErrAttr(err))
			c.JSON(http.StatusInternalServerError, types.Error("failed to add url"))
			return
		}

		log.Info("url added", slog.Int64("id", id))

		responseOK(c, alias)
	}
}

func responseOK(c *gin.Context, alias string) {
	c.JSON(http.StatusOK, Response{
		Response: types.OK(),
		Alias:    alias,
	})
}
