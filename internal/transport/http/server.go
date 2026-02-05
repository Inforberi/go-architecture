package http

import (
	"net/http"
	"time"

	"go-archeticture/internal/config"
	"go-archeticture/internal/domain/auth"
	"go-archeticture/internal/domain/user"
	"go-archeticture/internal/infrastructure/postgres"
	"go-archeticture/internal/infrastructure/redis"
	"go-archeticture/internal/log"
	postgresrepo "go-archeticture/internal/repository/postgres"
	redisrepo "go-archeticture/internal/repository/redis"
)

// NewServer создаёт *http.Server с таймаутами и DI: config, logger, pg, redis → services → router.
func NewServer(cfg *config.Config, logger log.Logger, pg *postgres.Pool, rdb *redis.Client) (*http.Server, error) {
	userRepo := postgresrepo.NewUserRepo(pg)
	sessionStore := redisrepo.NewSessionStore(rdb)
	userSvc := user.NewService(userRepo, cfg.Auth.BcryptCost)
	authSvc := auth.NewService(userSvc, sessionStore, cfg.Redis.SessionTTL)

	handler := NewRouter(cfg, logger, userSvc, authSvc, pg, rdb)

	srv := &http.Server{
		Handler:           handler,
		ReadTimeout:       time.Duration(cfg.HTTP.ReadTimeout) * time.Second,
		WriteTimeout:      time.Duration(cfg.HTTP.WriteTimeout) * time.Second,
		IdleTimeout:       time.Duration(cfg.HTTP.IdleTimeout) * time.Second,
		ReadHeaderTimeout: time.Duration(cfg.HTTP.ReadHeaderTimeout) * time.Second,
	}
	return srv, nil
}
