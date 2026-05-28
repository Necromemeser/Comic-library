package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"yadro.com/course/api/adapters/rest/middleware"
)

func TestConcurrency_AllowsRequest(t *testing.T) {
	handler := middleware.Concurrency(okHandler, 2)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "ok", w.Body.String())
}

func TestConcurrency_LimitExceeded(t *testing.T) {
	block := make(chan struct{})
	var started sync.WaitGroup

	longHandler := func(w http.ResponseWriter, r *http.Request) {
		started.Done()
		<-block
		w.WriteHeader(http.StatusOK)
	}

	handler := middleware.Concurrency(longHandler, 1)

	started.Add(1)

	req1 := httptest.NewRequest(http.MethodGet, "/", nil)
	w1 := httptest.NewRecorder()

	go handler.ServeHTTP(w1, req1)

	started.Wait()

	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	w2 := httptest.NewRecorder()

	handler.ServeHTTP(w2, req2)

	require.Equal(t, http.StatusServiceUnavailable, w2.Code)

	close(block)
}

func TestConcurrency_AllSlotsUsed(t *testing.T) {
	var mu sync.Mutex
	active := 0
	maxActive := 0

	start := make(chan struct{})
	release := make(chan struct{})

	slow := func(w http.ResponseWriter, r *http.Request) {
		<-start

		mu.Lock()
		active++
		if active > maxActive {
			maxActive = active
		}
		mu.Unlock()

		<-release

		mu.Lock()
		active--
		mu.Unlock()

		w.WriteHeader(http.StatusOK)
	}

	handler := middleware.Concurrency(slow, 3)

	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			w := httptest.NewRecorder()

			handler.ServeHTTP(w, req)
		}()
	}

	close(start)

	close(release)

	wg.Wait()

	require.LessOrEqual(t, maxActive, 3)
}
