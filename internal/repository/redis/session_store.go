package redis

import (
	"context"
	"strconv"
	"time"

	"go-archeticture/internal/domain/auth"
	infraredis "go-archeticture/internal/infrastructure/redis"
)

// sessionStore реализует auth.SessionStore через Redis с TTL.
type sessionStore struct {
	client *infraredis.Client
}

// NewSessionStore возвращает реализацию auth.SessionStore.
func NewSessionStore(client *infraredis.Client) auth.SessionStore {
	return &sessionStore{client: client}
}

func (s *sessionStore) Create(ctx context.Context, sessionID string, userID int64, ttlSec int) error {
	key := infraredis.KeySession(sessionID)
	return s.client.Set(ctx, key, strconv.FormatInt(userID, 10), time.Duration(ttlSec)*time.Second).Err()
}

func (s *sessionStore) Get(ctx context.Context, sessionID string) (int64, error) {
	key := infraredis.KeySession(sessionID)
	val, err := s.client.Get(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	userID, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return 0, err
	}
	return userID, nil
}

func (s *sessionStore) Delete(ctx context.Context, sessionID string) error {
	return s.client.Del(ctx, infraredis.KeySession(sessionID)).Err()
}

func (s *sessionStore) RefreshTTL(ctx context.Context, sessionID string, ttlSec int) error {
	return s.client.Expire(ctx, infraredis.KeySession(sessionID), time.Duration(ttlSec)*time.Second).Err()
}
