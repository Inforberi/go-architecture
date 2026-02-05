package handlers

import (
	"net/http"

	domainerrors "go-archeticture/internal/domain/errors"
	"go-archeticture/internal/domain/user"
	"go-archeticture/internal/transport/http/dto"
	"go-archeticture/internal/transport/http/encode"
	"go-archeticture/internal/transport/http/middleware"
)

// UserHandlers — регистрация и текущий пользователь.
type UserHandlers struct {
	userSvc *user.Service
}

// NewUserHandlers создаёт хендлеры users.
func NewUserHandlers(userSvc *user.Service) *UserHandlers {
	return &UserHandlers{userSvc: userSvc}
}

// Register POST /users/register — создаёт пользователя.
func (h *UserHandlers) Register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterRequest
	if err := encode.DecodeJSON(r, &req, 0); err != nil {
		encode.WriteError(w, domainerrors.ErrBadInput)
		return
	}
	u, err := h.userSvc.Create(r.Context(), req.Email, req.Password)
	if err != nil {
		encode.WriteError(w, err)
		return
	}
	encode.EncodeJSON(w, http.StatusCreated, dto.UserResponse{
		ID:        u.ID,
		Email:     u.Email,
		CreatedAt: u.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

// Me GET /users/me — текущий пользователь (требует auth).
func (h *UserHandlers) Me(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	if userID == 0 {
		encode.WriteError(w, domainerrors.ErrUnauthorized)
		return
	}
	u, err := h.userSvc.GetByID(r.Context(), userID)
	if err != nil {
		encode.WriteError(w, err)
		return
	}
	encode.EncodeJSON(w, http.StatusOK, dto.UserResponse{
		ID:        u.ID,
		Email:     u.Email,
		CreatedAt: u.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}
