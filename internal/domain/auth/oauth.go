package auth

import "context"

// Заготовка под OAuth: интерфейсы провайдеров и модели токенов.
// Реализация — при добавлении OAuth (Google/GitHub и т.д.).

// OAuthProvider — контракт для OAuth-провайдера.
type OAuthProvider interface {
	// AuthURL возвращает URL для редиректа пользователя.
	AuthURL(state string) string
	// Exchange обменивает code на токены и возвращает идентификатор пользователя провайдера.
	Exchange(ctx context.Context, code string) (providerUserID string, email string, err error)
}

// Позже: модели токенов (access/refresh), хранение привязки provider_user_id -> internal user_id.
