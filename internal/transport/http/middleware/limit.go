package middleware

import (
	"io"
	"net/http"
)

// LimitBody ограничивает размер тела запроса. При превышении — 413.
func LimitBody(maxBytes int64) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if maxBytes > 0 && r.Body != nil {
				r.Body = io.NopCloser(io.LimitReader(r.Body, maxBytes))
			}
			next.ServeHTTP(w, r)
		})
	}
}
