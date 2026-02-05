package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go-archeticture/internal/config"
)

// Client — обёртка над redis.Client с таймаутами и закрытием.
type Client struct {
	*redis.Client
}

// NewClient создаёт клиент Redis и пингует. При ошибке клиент не создаётся.
func NewClient(cfg *config.Redis) (*Client, error) {
	opt := &redis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		DialTimeout:  time.Duration(cfg.DialTimeout) * time.Second,
		ReadTimeout:  time.Duration(cfg.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.WriteTimeout) * time.Second,
	}
	if opt.PoolSize <= 0 {
		opt.PoolSize = 10
	}
	cli := redis.NewClient(opt)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := cli.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping: %w", err)
	}
	return &Client{Client: cli}, nil
}

// Close закрывает соединения. Safe to call multiple times.
func (c *Client) Close() error {
	return c.Client.Close()
}
