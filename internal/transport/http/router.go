package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"go-archeticture/internal/config"
	"go-archeticture/internal/domain/auth"
	"go-archeticture/internal/domain/user"
	"go-archeticture/internal/infrastructure/postgres"
	"go-archeticture/internal/infrastructure/redis"
	"go-archeticture/internal/log"
	"go-archeticture/internal/transport/http/handlers"
	"go-archeticture/internal/transport/http/middleware"
	"go-archeticture/internal/transport/http/routes"
)

// NewRouter собирает chi router: глобальные middleware, затем монтирование групп роутов.
func NewRouter(
	cfg *config.Config,
	logger log.Logger,
	userSvc *user.Service,
	authSvc *auth.Service,
	pg *postgres.Pool,
	rdb *redis.Client,
) http.Handler {
	r := chi.NewRouter()

	// Глобальные middleware (порядок: первый — внешний слой).
	r.Use(middleware.Recover(logger))
	r.Use(chimw.RequestID)
	r.Use(middleware.Auth(authSvc, cfg.Auth.SessionCookieName))
	r.Use(log.AccessLog(logger))
	r.Use(middleware.LimitBody(cfg.HTTP.MaxBodyBytes))

	// Health без группы
	r.Get("/health", handlers.Health(pg, rdb))
	r.Get("/ready", handlers.Ready())

	// Группы: когда роутов много — выносить в routes/*.go и монтировать (см. routes/auth.go, routes/users.go).
	r.Route("/auth", routes.Auth(cfg, authSvc))
	r.Route("/users", routes.Users(userSvc))

	return r
}
