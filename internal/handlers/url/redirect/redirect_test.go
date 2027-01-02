package redirect_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"smol-url/internal/handlers/url/redirect"
	"smol-url/internal/storage"
	"smol-url/internal/types"

	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"
	"github.com/go-openapi/testify/v2/require"
)

func TestRedirectHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	log := slog.New(slog.DiscardHandler)

	cases := []struct {
		name           string
		path           string
		alias          string
		url            string
		mockError      error
		expectedStatus int
		respError      string
		expectMockCall bool
	}{
		{
			name:           "Success",
			path:           "/url/test_alias",
			alias:          "test_alias",
			url:            "https://google.com",
			expectedStatus: http.StatusFound,
			expectMockCall: true,
		},
		{
			name:           "Empty alias",
			path:           "/",
			expectedStatus: http.StatusBadRequest,
			respError:      "no alias",
		},
		{
			name:           "URL not found",
			path:           "/url/missing_alias",
			alias:          "missing_alias",
			mockError:      storage.ErrURLNotFound,
			expectedStatus: http.StatusNotFound,
			respError:      "url not found",
			expectMockCall: true,
		},
		{
			name:           "GetURL internal error",
			path:           "/url/test_alias",
			alias:          "test_alias",
			mockError:      errors.New("unexpected db error"),
			expectedStatus: http.StatusInternalServerError,
			respError:      "internal error",
			expectMockCall: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			urlGetterMock := redirect.NewMockURLGetter(t)

			if tc.expectMockCall {
				urlGetterMock.EXPECT().
					GetURL(t.Context(), tc.alias).
					Return(tc.url, tc.mockError).
					Once()
			}

			handler := redirect.New(log, urlGetterMock)

			router := gin.New()
			router.GET("/", handler)
			router.GET("/url/:alias", handler)

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.path, nil)
			rr := httptest.NewRecorder()

			router.ServeHTTP(rr, req)

			require.Equal(t, tc.expectedStatus, rr.Code)

			if tc.expectedStatus == http.StatusFound {
				require.Equal(t, tc.url, rr.Header().Get("Location"))

				return
			}

			var resp types.Response
			require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
			require.Equal(t, types.StatusError, resp.Status)
			require.Equal(t, tc.respError, resp.Error)
		})
	}
}

func TestRedirectHandlerLogsEachRequestIDOnce(t *testing.T) {
	gin.SetMode(gin.TestMode)

	requestIDs := []string{"first-request", "second-request"}
	getter := redirect.NewMockURLGetter(t)
	getter.EXPECT().GetURL(t.Context(), "example").Return("https://example.com", nil).Times(len(requestIDs))

	var output bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&output, nil))
	router := gin.New()
	router.Use(requestid.New())
	router.GET("/:alias", redirect.New(log, getter))

	var requests sync.WaitGroup
	start := make(chan struct{})
	for _, id := range requestIDs {
		requests.Go(func() {
			<-start
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/example", nil)
			req.Header.Set("X-Request-ID", id)
			router.ServeHTTP(httptest.NewRecorder(), req)
		})
	}
	close(start)
	requests.Wait()

	logs := output.String()
	for _, id := range requestIDs {
		require.Equal(t, 1, strings.Count(logs, `"request_id":"`+id+`"`), logs)
	}
}
