package app

import (
	"context"
	"net/http"

	"go-archeticture/internal/infrastructure/postgres"
	"go-archeticture/internal/infrastructure/redis"
	"go-archeticture/internal/log"
)

// shutdown останавливает HTTP-сервер с таймаутомом, затем закрывает pool и redis.
func shutdown(ctx context.Context, logger log.Logger, srv *http.Server, pg *postgres.Pool, rdb *redis.Client) error {
	if srv != nil {
		if err := srv.Shutdown(ctx); err != nil {
			logger.Warn("http shutdown", "error", err)
		}
	}
	if pg != nil {
		pg.Close()
	}
	if rdb != nil {
		if err := rdb.Close(); err != nil {
			logger.Warn("redis close", "error", err)
		}
	}
	return nil
}
