package encode

import (
	"errors"
	"net/http"

	domainerrors "go-archeticture/internal/domain/errors"
)

// APIError — единый формат ошибки API.
type APIError struct {
	Error   string `json:"error"`
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

// DomainToHTTP маппит доменные ошибки на HTTP status и тело.
func DomainToHTTP(err error) (status int, body APIError) {
	body = APIError{Error: "internal error"}
	status = http.StatusInternalServerError
	if err == nil {
		return http.StatusOK, APIError{}
	}
	switch {
	case errors.Is(err, domainerrors.ErrNotFound):
		status = http.StatusNotFound
		body = APIError{Error: "not_found", Message: err.Error()}
	case errors.Is(err, domainerrors.ErrConflict):
		status = http.StatusConflict
		body = APIError{Error: "conflict", Message: "resource already exists"}
	case errors.Is(err, domainerrors.ErrBadInput):
		status = http.StatusBadRequest
		body = APIError{Error: "bad_input", Message: err.Error()}
	case errors.Is(err, domainerrors.ErrUnauthorized), errors.Is(err, domainerrors.ErrInvalidAuth), errors.Is(err, domainerrors.ErrSessionExpired):
		status = http.StatusUnauthorized
		body = APIError{Error: "unauthorized", Message: "authentication required or invalid"}
	case errors.Is(err, domainerrors.ErrForbidden):
		status = http.StatusForbidden
		body = APIError{Error: "forbidden", Message: err.Error()}
	default:
		body = APIError{Error: "internal", Message: "internal server error"}
	}
	return status, body
}

// WriteError пишет JSON ошибки и status.
func WriteError(w http.ResponseWriter, err error) {
	status, body := DomainToHTTP(err)
	EncodeJSON(w, status, body)
}
