package app

import (
	"context"
	"fmt"
	"net"
	"net/http"

	"go-archeticture/internal/config"
	"go-archeticture/internal/infrastructure/postgres"
	"go-archeticture/internal/infrastructure/redis"
	"go-archeticture/internal/log"
	httptransport "go-archeticture/internal/transport/http"
)

// App — композиция зависимостей и жизненный цикл.
type App struct {
	cfg    *config.Config
	log    log.Logger
	pg     *postgres.Pool
	rdb    *redis.Client
	server *http.Server
}

// New создаёт App: config → logger → db/redis → http server. Миграции не запускаются здесь (отдельная команда или явный вызов).
func New(ctx context.Context, cfgPath string) (*App, error) {
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	l, err := log.New(cfg.Log.Level, cfg.Log.Format)
	if err != nil {
		return nil, fmt.Errorf("logger: %w", err)
	}
	pg, err := postgres.NewPool(ctx, &cfg.Postgres)
	if err != nil {
		return nil, fmt.Errorf("postgres: %w", err)
	}
	rdb, err := redis.NewClient(&cfg.Redis)
	if err != nil {
		pg.Close()
		return nil, fmt.Errorf("redis: %w", err)
	}
	srv, err := httptransport.NewServer(cfg, l, pg, rdb)
	if err != nil {
		_ = rdb.Close()
		pg.Close()
		return nil, fmt.Errorf("http server: %w", err)
	}
	return &App{cfg: cfg, log: l, pg: pg, rdb: rdb, server: srv}, nil
}

// Start запускает HTTP-сервер в отдельной goroutine. Блокировка — в Run до сигнала.
func (a *App) Start() error {
	addr := net.JoinHostPort(a.cfg.HTTP.Host, fmt.Sprintf("%d", a.cfg.HTTP.Port))
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	go func() {
		if err := a.server.Serve(ln); err != nil && err != http.ErrServerClosed {
			a.log.Error("http serve", "error", err)
		}
	}()
	a.log.Info("http server listening", "addr", addr)
	return nil
}

// Stop выполняет graceful shutdown: контекст отмены, Shutdown сервера, закрытие pool и redis.
func (a *App) Stop(ctx context.Context) error {
	return shutdown(ctx, a.log, a.server, a.pg, a.rdb)
}

// Log возвращает логгер приложения.
func (a *App) Log() log.Logger {
	return a.log
}
