package middleware_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"yadro.com/course/api/adapters/rest/middleware"
	"yadro.com/course/api/core/mocks"
)

func okHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func TestAuth_NoHeader(t *testing.T) {
	ctrl := gomock.NewController(t)

	v := mocks.NewMockAuthenticator(ctrl)

	handler := middleware.Auth(okHandler, v)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuth_BadPrefix(t *testing.T) {
	ctrl := gomock.NewController(t)

	v := mocks.NewMockAuthenticator(ctrl)

	handler := middleware.Auth(okHandler, v)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer token123") // ❌ wrong prefix

	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuth_InvalidToken(t *testing.T) {
	ctrl := gomock.NewController(t)

	v := mocks.NewMockAuthenticator(ctrl)
	v.EXPECT().
		Verify("token123").
		Return(errors.New("invalid token"))

	handler := middleware.Auth(okHandler, v)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Token token123")

	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuth_Success(t *testing.T) {
	ctrl := gomock.NewController(t)

	v := mocks.NewMockAuthenticator(ctrl)
	v.EXPECT().
		Verify("token123").
		Return(nil)

	called := false

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	handler := middleware.Auth(next, v)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Token token123")

	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.True(t, called)
	require.Equal(t, http.StatusOK, w.Code)
}
