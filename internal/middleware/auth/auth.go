package auth

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net/http"

	"smol-url/internal/types"

	"github.com/gin-gonic/gin"
)

func New(user, password string) gin.HandlerFunc {
	if user == "" {
		panic("basic auth user must not be empty")
	}
	expected := sha256.Sum256([]byte("Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+password))))

	return func(c *gin.Context) {
		provided := sha256.Sum256([]byte(c.GetHeader("Authorization")))
		if subtle.ConstantTimeCompare(provided[:], expected[:]) != 1 {
			c.Header("WWW-Authenticate", `Basic realm="Authorization Required"`)
			c.AbortWithStatusJSON(http.StatusUnauthorized, types.Error("unauthorized"))
			return
		}

		c.Set(gin.AuthUserKey, user)
	}
}
