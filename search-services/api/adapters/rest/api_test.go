package rest_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"yadro.com/course/api/adapters/rest"
	"yadro.com/course/api/core"
	"yadro.com/course/api/core/mocks"
)

func TestPingHandler(t *testing.T) {
	ctrl := gomock.NewController(t)

	pinger := mocks.NewMockPinger(ctrl)
	pinger.EXPECT().
		Ping(gomock.Any()).
		Return(nil)

	handler := rest.NewPingHandler(slog.Default(), map[string]core.Pinger{
		"service": pinger,
	})

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), "ok")
}

func TestWordsHandler_Success(t *testing.T) {
	ctrl := gomock.NewController(t)

	n := mocks.NewMockNormalizer(ctrl)
	n.EXPECT().
		Norm(gomock.Any(), "hello").
		Return([]string{"hello"}, nil)

	handler := rest.NewWordsHandler(slog.Default(), n)

	req := httptest.NewRequest(http.MethodGet, "/words?phrase=hello", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	require.Equal(t, float64(1), resp["total"])
}

func TestWordsHandler_BadRequest(t *testing.T) {
	ctrl := gomock.NewController(t)

	n := mocks.NewMockNormalizer(ctrl)

	handler := rest.NewWordsHandler(slog.Default(), n)

	req := httptest.NewRequest(http.MethodGet, "/words", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUpdateHandler_Success(t *testing.T) {
	ctrl := gomock.NewController(t)

	u := mocks.NewMockUpdater(ctrl)
	u.EXPECT().
		Update(gomock.Any()).
		Return(nil)

	handler := rest.NewUpdateHandler(slog.Default(), u)

	req := httptest.NewRequest(http.MethodPost, "/update", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
}

func TestUpdateHandler_Accepted(t *testing.T) {
	ctrl := gomock.NewController(t)

	u := mocks.NewMockUpdater(ctrl)
	u.EXPECT().
		Update(gomock.Any()).
		Return(core.ErrUpdateAccepted)

	handler := rest.NewUpdateHandler(slog.Default(), u)

	req := httptest.NewRequest(http.MethodPost, "/update", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusAccepted, w.Code)
}

func TestDropHandler_Success(t *testing.T) {
	ctrl := gomock.NewController(t)

	u := mocks.NewMockUpdater(ctrl)
	u.EXPECT().
		Drop(gomock.Any()).
		Return(nil)

	handler := rest.NewDropHandler(slog.Default(), u)

	req := httptest.NewRequest(http.MethodDelete, "/drop", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
}

func TestSearchHandler_Success(t *testing.T) {
	ctrl := gomock.NewController(t)

	s := mocks.NewMockSearcher(ctrl)
	s.EXPECT().
		Search(gomock.Any(), "test", int32(10)).
		Return([]*core.Comics{}, int32(0), nil)

	handler := rest.NewSearchHandler(slog.Default(), s)

	req := httptest.NewRequest(http.MethodGet, "/search?phrase=test", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
}

func TestSearchHandler_ServiceUnavailable(t *testing.T) {
	ctrl := gomock.NewController(t)

	s := mocks.NewMockSearcher(ctrl)
	s.EXPECT().
		Search(gomock.Any(), "test", int32(10)).
		Return(nil, int32(0), core.ErrServiceUnavailable)

	handler := rest.NewSearchHandler(slog.Default(), s)

	req := httptest.NewRequest(http.MethodGet, "/search?phrase=test", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusServiceUnavailable, w.Code)
}

func TestLoginHandler_Success(t *testing.T) {
	ctrl := gomock.NewController(t)

	a := mocks.NewMockAuthenticator(ctrl)
	a.EXPECT().
		Login("user", "pass").
		Return("token123", nil)

	body, _ := json.Marshal(map[string]string{
		"name":     "user",
		"password": "pass",
	})

	handler := rest.NewLoginHandler(slog.Default(), a)

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "token123", w.Body.String())
}

func TestUpdateStatsHandler_Success(t *testing.T) {
	ctrl := gomock.NewController(t)

	u := mocks.NewMockUpdater(ctrl)
	u.EXPECT().
		Stats(gomock.Any()).
		Return(core.UpdateStats{
			WordsTotal:    10,
			WordsUnique:   5,
			ComicsFetched: 3,
			ComicsTotal:   20,
		}, nil)

	handler := rest.NewUpdateStatsHandler(slog.Default(), u)

	req := httptest.NewRequest(http.MethodGet, "/stats", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp map[string]int
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)

	require.Equal(t, 10, resp["words_total"])
	require.Equal(t, 5, resp["words_unique"])
	require.Equal(t, 3, resp["comics_fetched"])
	require.Equal(t, 20, resp["comics_total"])
}

func TestUpdateStatsHandler_Error(t *testing.T) {
	ctrl := gomock.NewController(t)

	u := mocks.NewMockUpdater(ctrl)
	u.EXPECT().
		Stats(gomock.Any()).
		Return(core.UpdateStats{}, errors.New("fail"))

	handler := rest.NewUpdateStatsHandler(slog.Default(), u)

	req := httptest.NewRequest(http.MethodGet, "/stats", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestUpdateStatusHandler_Success(t *testing.T) {
	ctrl := gomock.NewController(t)

	u := mocks.NewMockUpdater(ctrl)
	u.EXPECT().
		Status(gomock.Any()).
		Return(core.StatusUpdateRunning, nil)

	handler := rest.NewUpdateStatusHandler(slog.Default(), u)

	req := httptest.NewRequest(http.MethodGet, "/status", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)

	require.Equal(t, string(core.StatusUpdateRunning), resp["status"])
}

func TestUpdateStatusHandler_Error(t *testing.T) {
	ctrl := gomock.NewController(t)

	u := mocks.NewMockUpdater(ctrl)
	u.EXPECT().
		Status(gomock.Any()).
		Return(core.StatusUpdateUnknown, errors.New("fail"))

	handler := rest.NewUpdateStatusHandler(slog.Default(), u)

	req := httptest.NewRequest(http.MethodGet, "/status", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestISearchHandler_Success(t *testing.T) {
	ctrl := gomock.NewController(t)

	s := mocks.NewMockSearcher(ctrl)
	s.EXPECT().
		IndexSearch(gomock.Any(), "test", int32(10)).
		Return([]*core.Comics{
			{ID: 1, URL: "u1"},
		}, int32(1), nil)

	handler := rest.NewISearchHandler(slog.Default(), s)

	req := httptest.NewRequest(http.MethodGet, "/isearch?phrase=test", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)

	require.Equal(t, float64(1), resp["total"])
}

func TestISearchHandler_NoPhrase(t *testing.T) {
	ctrl := gomock.NewController(t)

	s := mocks.NewMockSearcher(ctrl)

	handler := rest.NewISearchHandler(slog.Default(), s)

	req := httptest.NewRequest(http.MethodGet, "/isearch", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestISearchHandler_InvalidLimit(t *testing.T) {
	ctrl := gomock.NewController(t)

	s := mocks.NewMockSearcher(ctrl)

	handler := rest.NewISearchHandler(slog.Default(), s)

	req := httptest.NewRequest(http.MethodGet, "/isearch?phrase=test&limit=abc", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestISearchHandler_LimitZero(t *testing.T) {
	ctrl := gomock.NewController(t)

	s := mocks.NewMockSearcher(ctrl)

	handler := rest.NewISearchHandler(slog.Default(), s)

	req := httptest.NewRequest(http.MethodGet, "/isearch?phrase=test&limit=0", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestISearchHandler_SearchError(t *testing.T) {
	ctrl := gomock.NewController(t)

	s := mocks.NewMockSearcher(ctrl)
	s.EXPECT().
		IndexSearch(gomock.Any(), "test", int32(10)).
		Return(nil, int32(0), errors.New("fail"))

	handler := rest.NewISearchHandler(slog.Default(), s)

	req := httptest.NewRequest(http.MethodGet, "/isearch?phrase=test", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	require.Equal(t, http.StatusInternalServerError, w.Code)
}
