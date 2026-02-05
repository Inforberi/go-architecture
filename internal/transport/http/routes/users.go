package routes

import (
	"github.com/go-chi/chi/v5"

	"go-archeticture/internal/domain/user"
	"go-archeticture/internal/transport/http/handlers"
	"go-archeticture/internal/transport/http/middleware"
)

// Users возвращает chi.Router с роутами /users/*.
// Вариант «много методов на один ресурс»: добавить сюда же r.Get("/", h.List), r.Get("/{id}", h.GetByID), r.Patch("/{id}", h.Update), r.Delete("/{id}", h.Delete).
// ID из path — chi.URLParam(r, "id"). Если файл разрастётся — разбить на routes/users_public.go и routes/users_me.go или вынести регистрацию в отдельный тип (см. README).
func Users(userSvc *user.Service) func(chi.Router) {
	return func(r chi.Router) {
		h := handlers.NewUserHandlers(userSvc)
		r.Post("/register", h.Register)
		r.With(middleware.RequireAuth).Get("/me", h.Me)
	}
}
