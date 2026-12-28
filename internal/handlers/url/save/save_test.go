package save_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"smol-url/internal/handlers/url/save"

	"github.com/gin-gonic/gin"
	"github.com/go-openapi/testify/v2/require"
	mock "github.com/stretchr/testify/mock"
)

func TestSaveHandler(t *testing.T) {
	cases := []struct {
		name      string // Test title
		alias     string
		url       string
		respError string // Expected err
		mockError error
	}{
		{
			name:  "Success",
			alias: "test_alias",
			url:   "https://google.com",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			urlSaverMock := save.NewMockURLSaver(t)

			if tc.respError == "" || tc.mockError != nil {
				urlSaverMock.On("SaveURL", tc.url, mock.AnythingOfType("string")).
					Return(int64(1), tc.mockError).
					Once()
			}

			log := slog.New(slog.DiscardHandler)

			handler := save.New(log, urlSaverMock)

			router := gin.New()
			router.POST("/url", handler)

			input := fmt.Sprintf(`{"url": "%s", "alias": "%s"}`, tc.url, tc.alias)

			req, err := http.NewRequest(http.MethodPost, "/url", bytes.NewReader([]byte(input)))

			rr := httptest.NewRecorder()
			router.ServeHTTP(rr, req)

			body := rr.Body.String()

			var resp save.Response

			require.NoError(t, err)
			require.Equal(t, rr.Code, http.StatusOK)
			require.NoError(t, json.Unmarshal([]byte(body), &resp))
			require.Equal(t, tc.respError, resp.Error)
		})
	}
}
