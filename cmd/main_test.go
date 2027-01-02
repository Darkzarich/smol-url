package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"smol-url/internal/storage/sqlite"

	"github.com/gin-gonic/gin"
	"github.com/go-openapi/testify/v2/require"
)

func TestRouterErrorResponses(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store, err := sqlite.New(filepath.Join(t.TempDir(), "storage.db"))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, store.Close()) })

	router := newRouter(slog.New(slog.DiscardHandler), store, "admin", "secret")
	router.GET("/test/panic", func(_ *gin.Context) { panic("test panic") })

	cases := []struct {
		path   string
		status int
		body   string
	}{
		{path: "/", status: http.StatusNotFound, body: `{"status":"Error","error":"route not found"}`},
		{path: "/test/panic", status: http.StatusInternalServerError, body: `{"status":"Error","error":"internal server error"}`},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.path, nil)
			router.ServeHTTP(recorder, req)

			require.Equal(t, tc.status, recorder.Code)
			require.JSONEq(t, tc.body, recorder.Body.String())
		})
	}
}

func TestServeDrainsActiveRequest(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	serverCtx, stop := context.WithCancel(ctx)
	defer stop()
	releaseCtx, release := context.WithCancel(ctx)
	defer release()

	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	requestStarted := make(chan struct{})
	shutdownStarted := make(chan struct{})
	server := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			close(requestStarted)
			<-releaseCtx.Done()
			w.WriteHeader(http.StatusNoContent)
		}),
	}
	server.RegisterOnShutdown(func() { close(shutdownStarted) })
	serverDone := make(chan error, 1)
	go func() { serverDone <- serve(serverCtx, server, listener) }()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+listener.Addr().String(), nil)
	require.NoError(t, err)
	responseDone := make(chan struct{})
	var response *http.Response
	var requestErr error
	go func() {
		defer close(responseDone)
		response, requestErr = http.DefaultClient.Do(req)
	}()

	select {
	case <-requestStarted:
	case <-ctx.Done():
		t.Fatal("request did not reach the handler")
	}
	stop()
	select {
	case <-shutdownStarted:
	case <-ctx.Done():
		t.Fatal("server did not start shutting down")
	}
	select {
	case err := <-serverDone:
		t.Fatalf("server stopped while a request was active: %v", err)
	default:
	}

	release()
	<-responseDone
	require.NoError(t, requestErr)
	require.NoError(t, response.Body.Close())
	require.Equal(t, http.StatusNoContent, response.StatusCode)
	select {
	case err := <-serverDone:
		require.NoError(t, err)
	case <-ctx.Done():
		t.Fatal("server did not stop after the request completed")
	}
}
