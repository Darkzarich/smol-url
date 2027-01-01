package delete_test

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"smol-url/internal/handlers/url/delete"
	"smol-url/internal/storage"
	"smol-url/internal/types"

	"github.com/gin-gonic/gin"
	"github.com/go-openapi/testify/v2/require"
)

func TestDeleteHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	log := slog.New(slog.DiscardHandler)

	cases := []struct {
		name           string
		path           string
		alias          string
		mockError      error
		expectedStatus int
		respError      string
		expectMockCall bool
	}{
		{
			name:           "Success",
			path:           "/url/test_alias",
			alias:          "test_alias",
			expectedStatus: http.StatusOK,
			expectMockCall: true,
		},
		{
			name:           "Empty alias",
			path:           "/url",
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
			name:           "DeleteURL internal error",
			path:           "/url/test_alias",
			alias:          "test_alias",
			mockError:      errors.New("unexpected db error"),
			expectedStatus: http.StatusInternalServerError,
			respError:      "failed to delete url",
			expectMockCall: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			urlDeleterMock := delete.NewMockURLDeleter(t)

			if tc.expectMockCall {
				urlDeleterMock.EXPECT().
					DeleteURL(t.Context(), tc.alias).
					Return(tc.mockError).
					Once()
			}

			handler := delete.New(log, urlDeleterMock)

			router := gin.New()
			router.DELETE("/url", handler)
			router.DELETE("/url/:alias", handler)

			req := httptest.NewRequestWithContext(t.Context(), http.MethodDelete, tc.path, nil)
			rr := httptest.NewRecorder()

			router.ServeHTTP(rr, req)

			require.Equal(t, tc.expectedStatus, rr.Code)

			var resp types.Response
			require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))

			if tc.expectedStatus == http.StatusOK {
				require.Equal(t, types.StatusOK, resp.Status)
				require.Empty(t, resp.Error)

				return
			}

			require.Equal(t, types.StatusError, resp.Status)
			require.Equal(t, tc.respError, resp.Error)
		})
	}
}
