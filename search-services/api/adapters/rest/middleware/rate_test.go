package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"yadro.com/course/api/adapters/rest/middleware"
)

func TestRate_Disabled(t *testing.T) {
	handler := middleware.Rate(okHandler, 0)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
}

func TestRate_AllowsRequest(t *testing.T) {
	handler := middleware.Rate(okHandler, 1000)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	done := make(chan struct{})

	go func() {
		handler.ServeHTTP(w, req)
		close(done)
	}()

	select {
	case <-done:
		require.Equal(t, http.StatusOK, w.Code)
	case <-time.After(200 * time.Millisecond):
		t.Fatal("request was not processed in time")
	}
}

func TestRate_ContextCancelled(t *testing.T) {
	handler := middleware.Rate(okHandler, 100)

	req := httptest.NewRequest(http.MethodGet, "/", nil)

	ctx, cancel := context.WithCancel(req.Context())
	req = req.WithContext(ctx)

	cancel()

	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusRequestTimeout, w.Code)
}

func TestRate_SkipWhenNoTick(t *testing.T) {
	handler := middleware.Rate(okHandler, 1)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Contains(t, []int{
		http.StatusOK,
		http.StatusRequestTimeout,
	}, w.Code)
}
