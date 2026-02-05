package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config — конфигурация приложения. Загрузка из YAML + переопределение из env.
type Config struct {
	HTTP    HTTP    `yaml:"http"`
	Log     Log     `yaml:"log"`
	Postgres Postgres `yaml:"postgres"`
	Redis   Redis   `yaml:"redis"`
	Auth    Auth    `yaml:"auth"`
}

type HTTP struct {
	Host            string `yaml:"host"`
	Port            int    `yaml:"port"`
	ReadTimeout     int    `yaml:"read_timeout_sec"`
	WriteTimeout    int    `yaml:"write_timeout_sec"`
	IdleTimeout     int    `yaml:"idle_timeout_sec"`
	ReadHeaderTimeout int  `yaml:"read_header_timeout_sec"`
	MaxBodyBytes    int64  `yaml:"max_body_bytes"`
}

type Log struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"` // json | console
}

type Postgres struct {
	DSN             string `yaml:"dsn"`
	MaxConns        int32  `yaml:"max_conns"`
	MinConns        int32  `yaml:"min_conns"`
	MaxConnLifetime int    `yaml:"max_conn_lifetime_sec"`
	MaxConnIdleTime int    `yaml:"max_conn_idle_time_sec"`
}

type Redis struct {
	Addr         string `yaml:"addr"`
	Password     string `yaml:"password"`
	DB           int    `yaml:"db"`
	PoolSize     int    `yaml:"pool_size"`
	DialTimeout  int    `yaml:"dial_timeout_sec"`
	ReadTimeout  int    `yaml:"read_timeout_sec"`
	WriteTimeout int    `yaml:"write_timeout_sec"`
	SessionTTL   int    `yaml:"session_ttl_sec"`
}

type Auth struct {
	SessionCookieName string `yaml:"session_cookie_name"`
	SessionSecret     string `yaml:"session_secret"`
	BcryptCost        int    `yaml:"bcrypt_cost"`
}

// Load загружает конфиг из файла path. Если path пустой — только env/defaults.
// Env-переменные не маппятся автоматически (можно добавить CONFIG_PATH, DB_DSN и т.д. в defaults).
func Load(path string) (*Config, error) {
	c := Default()
	if path == "" {
		c.EnvOverride()
		return c, c.Validate()
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open config: %w", err)
	}
	defer f.Close()
	dec := yaml.NewDecoder(f)
	dec.KnownFields(true)
	if err := dec.Decode(c); err != nil {
		return nil, fmt.Errorf("decode config: %w", err)
	}
	c.EnvOverride()
	return c, c.Validate()
}

// EnvOverride перезаписывает поля конфига из переменных окружения (если заданы).
func (c *Config) EnvOverride() {
	if v := os.Getenv("POSTGRES_DSN"); v != "" {
		c.Postgres.DSN = v
	}
	if v := os.Getenv("REDIS_ADDR"); v != "" {
		c.Redis.Addr = v
	}
	if v := os.Getenv("REDIS_PASSWORD"); v != "" {
		c.Redis.Password = v
	}
	if v := os.Getenv("AUTH_SESSION_SECRET"); v != "" {
		c.Auth.SessionSecret = v
	}
}

// Validate проверяет обязательные поля. Вызывать после Load/Default.
func (c *Config) Validate() error {
	if c.HTTP.Port <= 0 {
		return fmt.Errorf("config: http.port must be > 0")
	}
	if c.Postgres.DSN == "" {
		return fmt.Errorf("config: postgres.dsn is required")
	}
	if c.Redis.Addr == "" {
		return fmt.Errorf("config: redis.addr is required")
	}
	if c.Auth.SessionSecret == "" {
		return fmt.Errorf("config: auth.session_secret is required")
	}
	if c.Auth.BcryptCost < 10 || c.Auth.BcryptCost > 15 {
		return fmt.Errorf("config: auth.bcrypt_cost must be 10-15")
	}
	return nil
}
