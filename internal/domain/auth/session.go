package auth

import "context"

// Session — данные сессии в хранилище.
type Session struct {
	ID     string
	UserID int64
}

// SessionStore — порт для хранения сессий (Redis и т.д.).
type SessionStore interface {
	Create(ctx context.Context, sessionID string, userID int64, ttlSec int) error
	Get(ctx context.Context, sessionID string) (userID int64, err error)
	Delete(ctx context.Context, sessionID string) error
	RefreshTTL(ctx context.Context, sessionID string, ttlSec int) error
}
