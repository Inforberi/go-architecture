package user

import (
	"context"

	"go-archeticture/internal/domain/errors"
	"golang.org/x/crypto/bcrypt"
)

// Service — бизнес-логика пользователей: регистрация, получение по id/email.
type Service struct {
	repo   Repository
	bcryptCost int
}

// NewService создаёт сервис с заданной стоимостью bcrypt.
func NewService(repo Repository, bcryptCost int) *Service {
	if bcryptCost <= 0 {
		bcryptCost = 12
	}
	return &Service{repo: repo, bcryptCost: bcryptCost}
}

// Create регистрирует пользователя. Пароль хэшируется здесь. ErrConflict при дубликате email.
func (s *Service) Create(ctx context.Context, email, password string) (*User, error) {
	if email == "" || password == "" {
		return nil, errors.ErrBadInput
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.bcryptCost)
	if err != nil {
		return nil, err
	}
	u := &User{Email: email, PasswordHash: string(hash)}
	if err := s.repo.Create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

// GetByID возвращает пользователя по ID. ErrNotFound если нет.
func (s *Service) GetByID(ctx context.Context, id int64) (*User, error) {
	return s.repo.GetByID(ctx, id)
}

// GetByEmail возвращает пользователя по email. ErrNotFound если нет.
func (s *Service) GetByEmail(ctx context.Context, email string) (*User, error) {
	return s.repo.GetByEmail(ctx, email)
}

// CheckPassword сравнивает пароль с хэшем. Возвращает true если совпадает.
func (s *Service) CheckPassword(hash, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
