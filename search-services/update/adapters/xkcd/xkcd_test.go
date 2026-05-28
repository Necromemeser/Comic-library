package xkcd_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"yadro.com/course/update/adapters/xkcd"
	"yadro.com/course/update/core"
)

func TestClient_Get_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := json.NewEncoder(w).Encode(map[string]any{
			"num":        1,
			"img":        "url",
			"title":      "title",
			"safe_title": "safe",
			"transcript": "tr",
			"alt":        "alt",
		})
		require.NoError(t, err)
	}))
	defer server.Close()

	client, err := xkcd.NewClient(server.URL, 1*time.Second, slog.Default())
	require.NoError(t, err)

	res, err := client.Get(context.Background(), 1)

	require.NoError(t, err)
	require.Equal(t, 1, res.ID)
	require.Equal(t, "url", res.URL)
}

func TestClient_Get_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client, err := xkcd.NewClient(server.URL, time.Second, slog.Default())
	require.NoError(t, err)

	_, err = client.Get(context.Background(), 1)

	require.ErrorIs(t, err, core.ErrNotFound)
}

func TestClient_Get_BadStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client, err := xkcd.NewClient(server.URL, time.Second, slog.Default())
	require.NoError(t, err)

	_, err = client.Get(context.Background(), 1)

	require.Error(t, err)
}

func TestClient_Get_BadJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := w.Write([]byte("not-json"))
		require.NoError(t, err)
	}))
	defer server.Close()

	client, err := xkcd.NewClient(server.URL, time.Second, slog.Default())
	require.NoError(t, err)

	_, err = client.Get(context.Background(), 1)

	require.Error(t, err)
}

func TestClient_LastID_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := json.NewEncoder(w).Encode(map[string]any{
			"num": 999,
		})
		require.NoError(t, err)
	}))
	defer server.Close()

	client, err := xkcd.NewClient(server.URL, time.Second, slog.Default())
	require.NoError(t, err)

	id, err := client.LastID(context.Background())

	require.NoError(t, err)
	require.Equal(t, 999, id)
}
