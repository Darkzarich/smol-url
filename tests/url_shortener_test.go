//go:build functional

package tests

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"smol-url/internal/handlers/url/save"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/gavv/httpexpect/v2"
)

const (
	host         = "localhost:8080"
	authUser     = "admin"
	authPassword = "secret"
)

func TestURLShortener_HappyPath(t *testing.T) {
	u := url.URL{
		Scheme: "http",
		Host:   host,
	}

	e := httpexpect.WithConfig(httpexpect.Config{
		TestName: t.Name(),
		BaseURL:  u.String(),
		Client: &http.Client{
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		Reporter: httpexpect.NewAssertReporter(t),
	})

	alias := "Test_" + gofakeit.LetterN(10) + "-1"
	longURL := "https://example.com/a%2Fb?search=one+two#results"

	e.POST("/url").
		WithJSON(save.Request{
			URL:   longURL,
			Alias: alias,
		}).
		WithBasicAuth(authUser, authPassword).
		Expect().
		Status(http.StatusOK).
		JSON().Object().
		HasValue("alias", alias)

	e.POST("/url").
		WithJSON(save.Request{
			URL:   "https://example.com/other",
			Alias: alias,
		}).
		WithBasicAuth(authUser, authPassword).
		Expect().
		Status(http.StatusConflict).
		JSON().Object().
		HasValue("error", "alias already taken")

	e.GET("/" + alias).
		Expect().
		Status(http.StatusFound).
		Header("Location").IsEqual(longURL)

	e.GET("/" + strings.ToLower(alias)).
		Expect().
		Status(http.StatusNotFound)

	e.DELETE("/url/"+alias).
		WithBasicAuth(authUser, authPassword).
		Expect().
		Status(http.StatusOK).
		JSON().Object().
		HasValue("status", "OK")

	e.GET("/" + alias).
		Expect().
		Status(http.StatusNotFound)
}
