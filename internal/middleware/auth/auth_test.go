package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"smol-url/internal/middleware/auth"

	"github.com/gin-gonic/gin"
	"github.com/go-openapi/testify/v2/require"
)

func TestBasicAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const (
		user     = "admin"
		password = "secret"
	)

	cases := []struct {
		name           string
		setAuth        bool
		authUser       string
		authPassword   string
		expectedStatus int
		expectHandler  bool
	}{
		{
			name:           "Valid credentials",
			setAuth:        true,
			authUser:       user,
			authPassword:   password,
			expectedStatus: http.StatusOK,
			expectHandler:  true,
		},
		{
			name:           "Missing credentials",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Wrong password",
			setAuth:        true,
			authUser:       user,
			authPassword:   "wrong",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "Wrong user",
			setAuth:        true,
			authUser:       "other",
			authPassword:   password,
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			handlerCalled := false

			router := gin.New()
			router.GET("/protected", auth.New(user, password), func(c *gin.Context) {
				handlerCalled = true
				c.Status(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tc.setAuth {
				req.SetBasicAuth(tc.authUser, tc.authPassword)
			}

			rr := httptest.NewRecorder()
			router.ServeHTTP(rr, req)

			require.Equal(t, tc.expectedStatus, rr.Code)
			require.Equal(t, tc.expectHandler, handlerCalled)
		})
	}
}
