package user

import "time"

// User — доменная модель без привязки к HTTP/DB.
type User struct {
	ID        int64
	Email     string
	PasswordHash string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Для регистрации/обновления пароля — хэш считается в сервисе, в модель попадает уже хэш.
