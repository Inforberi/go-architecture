package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"go-archeticture/internal/config"
	"go-archeticture/internal/domain/auth"
	"go-archeticture/internal/transport/http/handlers"
)

// Auth возвращает chi.Router с роутами /auth/*. Когда методов на группу станет много — разбить на auth_login.go, auth_logout.go или оставить один файл.
func Auth(cfg *config.Config, authSvc *auth.Service) func(chi.Router) {
	return func(r chi.Router) {
		h := handlers.NewAuthHandlers(authSvc, cfg.Auth.SessionCookieName, cfg.Redis.SessionTTL)
		r.Post("/login", h.Login)
		r.Post("/logout", h.Logout)
	}
}
