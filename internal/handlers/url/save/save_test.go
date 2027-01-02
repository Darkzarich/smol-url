package save_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"smol-url/internal/handlers/url/save"
	"smol-url/internal/storage"
	"smol-url/internal/types"

	"github.com/gin-gonic/gin"
	"github.com/go-openapi/testify/v2/require"
	mock "github.com/stretchr/testify/mock"
)

func TestSaveHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	log := slog.New(slog.DiscardHandler)
	const (
		invalidDestination = "url must be an absolute HTTP or HTTPS URL with a hostname"
		invalidAlias       = "alias must contain 1 to 64 letters, digits, underscores, or hyphens"
		destinationPrefix  = "https://example.com/"
		bodyLimit          = 16 << 10
	)
	maxDestination := destinationPrefix + strings.Repeat("a", 2048-len(destinationPrefix))
	maxAlias := strings.Repeat("a", 64)
	validBody := `{"url":"` + maxDestination + `","alias":"` + maxAlias + `"}`
	maxBody := validBody + strings.Repeat(" ", bodyLimit-len(validBody))

	cases := []struct {
		name           string
		rawBody        string // overrides JSON marshaling when set (e.g., empty body / broken JSON)
		alias          string
		url            string
		expectedStatus int
		respError      string
		mockError      error
		expectMockCall bool
		collisions     int
		unknownLength  bool
	}{
		{
			name:           "Success with custom alias",
			alias:          "A" + strings.Repeat("a", 60) + "_1-",
			url:            "https://example.com/a%2Fb?search=one+two#results",
			expectedStatus: http.StatusOK,
			expectMockCall: true,
		},
		{
			name:           "Success with one-character alias and HTTP destination",
			alias:          "_",
			url:            "http://example.com:8080/path",
			expectedStatus: http.StatusOK,
			expectMockCall: true,
		},
		{
			name:           "Success with url as the custom alias",
			alias:          "url",
			url:            "https://example.com",
			expectedStatus: http.StatusOK,
			expectMockCall: true,
		},
		{
			name:           "Success with generated alias",
			alias:          "",
			url:            "https://google.com",
			expectedStatus: http.StatusOK,
			expectMockCall: true,
		},
		{
			name:           "Success at body and field limits",
			rawBody:        maxBody,
			alias:          maxAlias,
			url:            maxDestination,
			expectedStatus: http.StatusOK,
			expectMockCall: true,
		},
		{
			name:           "Oversized body with a content length",
			rawBody:        maxBody + " ",
			expectedStatus: http.StatusRequestEntityTooLarge,
			respError:      "request body exceeds 16 KiB",
		},
		{
			name:           "Oversized body with an unknown length after a valid JSON object",
			rawBody:        maxBody + " ",
			unknownLength:  true,
			expectedStatus: http.StatusRequestEntityTooLarge,
			respError:      "request body exceeds 16 KiB",
		},
		{
			name:           "Destination exceeds its byte limit",
			url:            maxDestination + "a",
			expectedStatus: http.StatusBadRequest,
			respError:      "url must be at most 2048 bytes",
		},
		{
			name:           "Empty request body",
			rawBody:        "",
			expectedStatus: http.StatusBadRequest,
			respError:      "empty request",
		},
		{
			name:           "Invalid JSON",
			rawBody:        `{"url":`,
			expectedStatus: http.StatusBadRequest,
			respError:      "failed to decode request",
		},
		{
			name:           "Missing URL",
			alias:          "some_alias",
			url:            "",
			expectedStatus: http.StatusBadRequest,
			respError:      "failed to decode request",
		},
		{
			name:           "Invalid URL format",
			alias:          "some_alias",
			url:            "not-a-valid-url",
			expectedStatus: http.StatusBadRequest,
			respError:      invalidDestination,
		},
		{
			name:           "Destination scheme is unsupported",
			url:            "ftp://example.com/path",
			expectedStatus: http.StatusBadRequest,
			respError:      invalidDestination,
		},
		{
			name:           "Destination host is missing",
			url:            "https:///path",
			expectedStatus: http.StatusBadRequest,
			respError:      invalidDestination,
		},
		{
			name:           "Destination host only has a port",
			url:            "https://:443/path",
			expectedStatus: http.StatusBadRequest,
			respError:      invalidDestination,
		},
		{
			name:           "Destination scheme is missing",
			url:            "//example.com/path",
			expectedStatus: http.StatusBadRequest,
			respError:      invalidDestination,
		},
		{
			name:           "Custom alias spans multiple path segments",
			alias:          "test/alias",
			url:            "https://example.com",
			expectedStatus: http.StatusBadRequest,
			respError:      invalidAlias,
		},
		{
			name:           "Custom alias includes a percent escape",
			alias:          "test%2Falias",
			url:            "https://example.com",
			expectedStatus: http.StatusBadRequest,
			respError:      invalidAlias,
		},
		{
			name:           "Custom alias is too long",
			alias:          strings.Repeat("a", 65),
			url:            "https://example.com",
			expectedStatus: http.StatusBadRequest,
			respError:      invalidAlias,
		},
		{
			name:           "Custom alias already taken",
			alias:          "test_alias",
			url:            "https://google.com",
			expectedStatus: http.StatusConflict,
			respError:      "alias already taken",
			mockError:      storage.ErrAliasTaken,
			expectMockCall: true,
		},
		{
			name:           "Generated alias succeeds after two collisions",
			url:            "https://example.com",
			expectedStatus: http.StatusOK,
			collisions:     2,
			expectMockCall: true,
		},
		{
			name:           "Generated alias exhausts attempts after three collisions",
			url:            "https://example.com",
			expectedStatus: http.StatusInternalServerError,
			respError:      "failed to allocate alias",
			collisions:     3,
		},
		{
			name:           "Generated alias does not retry on storage error",
			url:            "https://google.com",
			expectedStatus: http.StatusInternalServerError,
			respError:      "failed to add url",
			mockError:      errors.New("unexpected db error"),
			expectMockCall: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			urlSaverMock := save.NewMockURLSaver(t)

			if tc.collisions > 0 {
				urlSaverMock.On("SaveURL", t.Context(), tc.url, mock.AnythingOfType("string")).
					Return(int64(0), storage.ErrAliasTaken).
					Times(tc.collisions)
			}
			if tc.expectMockCall {
				var aliasMatcher any = mock.AnythingOfType("string")
				if tc.alias != "" {
					aliasMatcher = tc.alias
				}

				urlSaverMock.On("SaveURL", t.Context(), tc.url, aliasMatcher).
					Return(int64(1), tc.mockError).
					Once()
			}

			handler := save.New(log, urlSaverMock)

			router := gin.New()
			router.POST("/url", handler)

			var bodyBytes []byte
			if tc.rawBody != "" || tc.name == "Empty request body" {
				bodyBytes = []byte(tc.rawBody)
			} else {
				var err error
				bodyBytes, err = json.Marshal(map[string]string{
					"url":   tc.url,
					"alias": tc.alias,
				})
				require.NoError(t, err)
			}

			req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "/url", bytes.NewReader(bodyBytes))
			require.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")
			if tc.unknownLength {
				req.ContentLength = -1
			}

			rr := httptest.NewRecorder()
			router.ServeHTTP(rr, req)

			require.Equal(t, tc.expectedStatus, rr.Code)

			var resp save.Response
			require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &resp))
			require.Equal(t, tc.respError, resp.Error)

			if tc.expectedStatus == http.StatusOK {
				require.Equal(t, types.StatusOK, resp.Status)
				if tc.alias != "" {
					require.Equal(t, tc.alias, resp.Alias)
				} else {
					require.Regexp(t, `^[A-Za-z0-9_-]{6}$`, resp.Alias)
				}
			} else {
				require.Equal(t, types.StatusError, resp.Status)
			}
		})
	}
}
