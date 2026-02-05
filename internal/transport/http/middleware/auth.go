package middleware

import (
	"context"
	"net/http"

	"go-archeticture/internal/domain/auth"
	domainerrors "go-archeticture/internal/domain/errors"
	"go-archeticture/internal/transport/http/encode"
)

type contextKey string

const userIDKey contextKey = "user_id"

// UserID из контекста (после Auth middleware). Ок если не найден — 0.
func UserID(ctx context.Context) int64 {
	id, _ := ctx.Value(userIDKey).(int64)
	return id
}

// Auth достаёт сессию из cookie, валидирует через SessionStore, кладёт user ID в context.
func Auth(authSvc *auth.Service, cookieName string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(cookieName)
			if err != nil || cookie.Value == "" {
				next.ServeHTTP(w, r)
				return
			}
			userID, err := authSvc.GetUserID(r.Context(), cookie.Value)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
			ctx := context.WithValue(r.Context(), userIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireAuth возвращает 401 если в контексте нет user ID (должен идти после Auth).
func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if UserID(r.Context()) == 0 {
			encode.WriteError(w, domainerrors.ErrUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
