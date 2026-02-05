package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"go-archeticture/internal/domain/errors"
	"go-archeticture/internal/domain/user"
)

// Service — аутентификация: логин (сессии), позже OAuth через интерфейсы.
type Service struct {
	userSvc   *user.Service
	sessions  SessionStore
	sessionTTL int
}

// NewService создаёт auth service.
func NewService(userSvc *user.Service, sessions SessionStore, sessionTTL int) *Service {
	if sessionTTL <= 0 {
		sessionTTL = 86400
	}
	return &Service{userSvc: userSvc, sessions: sessions, sessionTTL: sessionTTL}
}

// Login проверяет email/password, создаёт сессию, возвращает session ID. ErrInvalidAuth при неверных данных.
func (s *Service) Login(ctx context.Context, email, password string) (sessionID string, err error) {
	u, err := s.userSvc.GetByEmail(ctx, email)
	if err != nil || u == nil {
		return "", errors.ErrInvalidAuth
	}
	if !s.userSvc.CheckPassword(u.PasswordHash, password) {
		return "", errors.ErrInvalidAuth
	}
	sessionID, err = generateSessionID()
	if err != nil {
		return "", fmt.Errorf("generate session: %w", err)
	}
	if err := s.sessions.Create(ctx, sessionID, u.ID, s.sessionTTL); err != nil {
		return "", err
	}
	return sessionID, nil
}

// Logout удаляет сессию.
func (s *Service) Logout(ctx context.Context, sessionID string) error {
	return s.sessions.Delete(ctx, sessionID)
}

// GetUserID по sessionID возвращает user ID. ErrUnauthorized если сессия не найдена/истекла.
func (s *Service) GetUserID(ctx context.Context, sessionID string) (int64, error) {
	userID, err := s.sessions.Get(ctx, sessionID)
	if err != nil {
		return 0, errors.ErrUnauthorized
	}
	return userID, nil
}

// RefreshTTL продлевает TTL сессии (sliding expiration).
func (s *Service) RefreshTTL(ctx context.Context, sessionID string) error {
	return s.sessions.RefreshTTL(ctx, sessionID, s.sessionTTL)
}

func generateSessionID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
