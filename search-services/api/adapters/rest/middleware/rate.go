package middleware

import (
	"net/http"
	"time"
)

func Rate(next http.HandlerFunc, rps int) http.HandlerFunc {
	if rps <= 0 {
		return next
	}

	interval := time.Second / time.Duration(rps)
	ticker := time.NewTicker(interval)

	return func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-ticker.C:
			next(w, r)

		case <-r.Context().Done():
			http.Error(w, "request cancelled", http.StatusRequestTimeout)
		}
	}
}
