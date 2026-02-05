package dto

// RegisterRequest — тело запроса регистрации.
type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginRequest — тело запроса логина.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
