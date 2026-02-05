package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
)

// RequestIDKey — ключ контекста для request ID (опционально, если нужен в хендлерах).
const RequestIDHeader = "X-Request-ID"

// RequestID добавляет или пропагирует X-Request-ID.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(RequestIDHeader)
		if id == "" {
			id = generateRequestID()
		}
		w.Header().Set(RequestIDHeader, id)
		next.ServeHTTP(w, r)
	})
}

func generateRequestID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "0"
	}
	return hex.EncodeToString(b)
}
