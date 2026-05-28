package middleware

import (
	"net/http"
)

func Concurrency(next http.HandlerFunc, limit int) http.HandlerFunc {
	sem := make(chan struct{}, limit)

	return func(w http.ResponseWriter, r *http.Request) {
		select {
		case sem <- struct{}{}:
			// заняли слот
			defer func() { <-sem }()
			next(w, r)

		default:
			// лимит достигнут
			http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		}
	}
}
