package rest

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"yadro.com/course/api/core"
)

type pingResponse struct {
	Replies map[string]string
}

func NewPingHandler(log *slog.Logger, pingers map[string]core.Pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		replies := map[string]string{}

		for service, pinger := range pingers {
			err := pinger.Ping(ctx)
			if err == nil {
				replies[service] = "ok"
			} else {
				replies[service] = "unavailable"
			}

		}

		response := pingResponse{Replies: replies}
		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.Error("failed to encode ping response", "error", err)
			http.Error(w, "failed to write response", http.StatusInternalServerError)
			return
		}

	}
}

func NewWordsHandler(log *slog.Logger, normalizer core.Normalizer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		phrase := r.URL.Query().Get("phrase")
		if phrase == "" {
			http.Error(w, "phrase missing", http.StatusBadRequest)
			return
		}

		norm, err := normalizer.Norm(ctx, phrase)

		if err != nil {
			log.Error("failed to get normalized response", "error", err)

			if errors.Is(err, core.ErrPhraseTooLarge) {
				http.Error(w, "phrase too large", http.StatusBadRequest)
				return
			}

			http.Error(w, "failed to normalize", http.StatusInternalServerError)
			return
		}

		response := map[string]interface{}{
			"words": norm,
			"total": len(norm),
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.Error("failed to encode response", "error", err)
			http.Error(w, "failed to write response", http.StatusInternalServerError)
			return
		}

	}
}

func NewUpdateHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		err := updater.Update(ctx)

		if err != nil {
			if errors.Is(err, core.ErrUpdateAccepted) {
				w.WriteHeader(http.StatusAccepted)
				return
			}

			log.Error("failed to Update", "error", err)
			http.Error(w, "failed to Update", http.StatusInternalServerError)
			return
		}
	}
}

func NewUpdateStatsHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		stats, err := updater.Stats(ctx)
		if err != nil {
			log.Error("failed to get db stats", "error", err)
			http.Error(w, "failed to get db stats", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		resp := struct {
			WordsTotal    int `json:"words_total"`
			WordsUnique   int `json:"words_unique"`
			ComicsFetched int `json:"comics_fetched"`
			ComicsTotal   int `json:"comics_total"`
		}(stats)

		if err := json.NewEncoder(w).Encode(resp); err != nil {
			log.Error("failed to encode response", "error", err)
			http.Error(w, "failed to write response", http.StatusInternalServerError)
			return
		}

	}
}

func NewUpdateStatusHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		status, err := updater.Status(ctx)
		if err != nil {
			log.Error("failed to get status", "error", err, "status", status)
			http.Error(w, "failed to get status", http.StatusInternalServerError)
			return
		}

		reply := map[string]string{"status": string(status)}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(reply); err != nil {
			log.Error("failed to encode response", "error", err)
			http.Error(w, "failed to write response", http.StatusInternalServerError)
			return
		}
	}
}

func NewDropHandler(log *slog.Logger, updater core.Updater) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		err := updater.Drop(ctx)
		if err != nil {
			log.Error("failed to drop db", "error", err)
			http.Error(w, "failed to drop db", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}

func NewSearchHandler(log *slog.Logger, searcher core.Searcher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		phrase := r.URL.Query().Get("phrase")
		limitStr := r.URL.Query().Get("limit")

		if phrase == "" {
			http.Error(w, "phrase is required", http.StatusBadRequest)
			return
		}

		// Парсинг limit
		limit := 10 // default
		if limitStr != "" {
			l, err := strconv.Atoi(limitStr)
			if err != nil || l <= 0 {
				http.Error(w, "invalid limit", http.StatusBadRequest)
				return
			}
			limit = l
		}

		comics, total, err := searcher.Search(ctx, phrase, int32(limit))
		if err != nil {
			if err == core.ErrServiceUnavailable {
				log.Error("service unavailible, limit exceeded", "error", err)
				http.Error(w, "service unavailible", http.StatusServiceUnavailable)
				return
			}

			log.Error("failed to search for comics", "error", err)
			http.Error(w, "failed to search for comics", http.StatusInternalServerError)
			return
		}

		resp := struct {
			Comics []*core.Comics `json:"comics"`
			Total  int32          `json:"total"`
		}{
			Comics: comics,
			Total:  total,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		if err := json.NewEncoder(w).Encode(resp); err != nil {
			log.Error("failed to encode response", "error", err)
		}
	}
}

func NewISearchHandler(log *slog.Logger, searcher core.Searcher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		phrase := r.URL.Query().Get("phrase")
		limitStr := r.URL.Query().Get("limit")

		if phrase == "" {
			http.Error(w, "phrase is required", http.StatusBadRequest)
			return
		}

		// Парсинг limit
		limit := 10 // default
		if limitStr != "" {
			l, err := strconv.Atoi(limitStr)
			if err != nil || l <= 0 {
				http.Error(w, "invalid limit", http.StatusBadRequest)
				return
			}
			limit = l
		}

		comics, total, err := searcher.IndexSearch(ctx, phrase, int32(limit))
		if err != nil {
			log.Error("failed to index-search comics", "error", err)
			http.Error(w, "failed to search for comics", http.StatusInternalServerError)
			return
		}

		resp := struct {
			Comics []*core.Comics `json:"comics"`
			Total  int32          `json:"total"`
		}{
			Comics: comics,
			Total:  total,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		if err := json.NewEncoder(w).Encode(resp); err != nil {
			log.Error("failed to encode response", "error", err)
		}
	}
}

type loginRequest struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

func NewLoginHandler(log *slog.Logger, a core.Authenticator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := r.Body.Close(); err != nil {
				log.Error("failed to close request body", "error", err)
			}
		}()

		var req loginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Warn("invalid login request", "error", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		token, err := a.Login(req.Name, req.Password)
		if err != nil {
			log.Warn("login failed", "user", req.Name, "error", err)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)

		if _, err := w.Write([]byte(token)); err != nil {
			log.Error("failed to write response", "error", err)
		}
	}
}
