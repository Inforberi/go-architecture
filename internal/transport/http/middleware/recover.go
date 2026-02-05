package middleware

import (
	"net/http"
	"runtime/debug"

	"go-archeticture/internal/log"
)

// Recover логирует panic и отдаёт 500. Должен быть первым в цепочке (внешний слой).
func Recover(logger log.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if v := recover(); v != nil {
					logger.Error("panic recovered", "panic", v, "stack", string(debug.Stack()))
					w.WriteHeader(http.StatusInternalServerError)
					w.Write([]byte(`{"error":"internal","message":"internal server error"}`))
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
