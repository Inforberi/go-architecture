package dto

// UserResponse — пользователь в ответе API (без пароля).
type UserResponse struct {
	ID        int64  `json:"id"`
	Email     string `json:"email"`
	CreatedAt string `json:"created_at"`
}

// LoginResponse — ответ после успешного логина (session в cookie, тело опционально).
type LoginResponse struct {
	OK bool `json:"ok"`
}
