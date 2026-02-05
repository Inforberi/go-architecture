package handlers

import (
	"net/http"
	"time"

	"go-archeticture/internal/domain/auth"
	domainerrors "go-archeticture/internal/domain/errors"
	"go-archeticture/internal/transport/http/dto"
	"go-archeticture/internal/transport/http/encode"
)

// AuthHandlers — логин/логаут.
type AuthHandlers struct {
	authSvc     *auth.Service
	cookieName  string
	cookieMaxAge int
}

// NewAuthHandlers создаёт хендлеры auth.
func NewAuthHandlers(authSvc *auth.Service, cookieName string, cookieMaxAge int) *AuthHandlers {
	if cookieMaxAge <= 0 {
		cookieMaxAge = 86400
	}
	return &AuthHandlers{authSvc: authSvc, cookieName: cookieName, cookieMaxAge: cookieMaxAge}
}

// Login POST /auth/login — email, password → session cookie.
func (h *AuthHandlers) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := encode.DecodeJSON(r, &req, 0); err != nil {
		encode.WriteError(w, domainerrors.ErrBadInput)
		return
	}
	sessionID, err := h.authSvc.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		encode.WriteError(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     h.cookieName,
		Value:    sessionID,
		Path:     "/",
		MaxAge:   h.cookieMaxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   false, // true в prod за HTTPS
	})
	encode.EncodeJSON(w, http.StatusOK, dto.LoginResponse{OK: true})
}

// Logout POST /auth/logout — удаляет cookie и сессию.
func (h *AuthHandlers) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, _ := r.Cookie(h.cookieName)
	if cookie != nil {
		_ = h.authSvc.Logout(r.Context(), cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     h.cookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
	})
	encode.EncodeJSON(w, http.StatusOK, dto.LoginResponse{OK: true})
}
