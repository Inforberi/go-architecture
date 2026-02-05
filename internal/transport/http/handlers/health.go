package handlers

import (
	"encoding/json"
	"net/http"

	"go-archeticture/internal/infrastructure/postgres"
	"go-archeticture/internal/infrastructure/redis"
)

// Health возвращает 200 и статус зависимостей. Для k8s/load balancer.
func Health(pg *postgres.Pool, rdb *redis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		checks := map[string]string{"postgres": "ok", "redis": "ok"}
		if err := pg.Ping(ctx); err != nil {
			checks["postgres"] = err.Error()
		}
		if err := rdb.Ping(ctx).Err(); err != nil {
			checks["redis"] = err.Error()
		}
		status := http.StatusOK
		if checks["postgres"] != "ok" || checks["redis"] != "ok" {
			status = http.StatusServiceUnavailable
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok", "checks": checks})
	}
}

// Ready — лёгкая проверка (без зависимостей), для readiness probe.
func Ready() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}
}
