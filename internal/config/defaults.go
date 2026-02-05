package config

// Default возвращает конфиг с безопасными значениями по умолчанию.
// DSN/addr/secret должны быть заданы через файл или env (см. example.yaml и .env.example).
func Default() *Config {
	return &Config{
		HTTP: HTTP{
			Host:                "0.0.0.0",
			Port:                8080,
			ReadTimeout:         30,
			WriteTimeout:        30,
			IdleTimeout:         60,
			ReadHeaderTimeout:   10,
			MaxBodyBytes:        1 << 20, // 1 MiB
		},
		Log: Log{
			Level:  "info",
			Format: "json",
		},
		Postgres: Postgres{
			MaxConns:        20,
			MinConns:        2,
			MaxConnLifetime: 3600,
			MaxConnIdleTime: 600,
		},
		Redis: Redis{
			DB:           0,
			PoolSize:     10,
			DialTimeout:  5,
			ReadTimeout:  3,
			WriteTimeout: 3,
			SessionTTL:   86400, // 24h
		},
		Auth: Auth{
			SessionCookieName: "session_id",
			BcryptCost:        12,
		},
	}
}
