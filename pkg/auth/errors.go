package auth

import (
	"errors"
)

// Common auth errors
var (
	ErrInvalidCredentials = errors.New("invalid login credentials")
	ErrUserNotFound       = errors.New("user not found")
	ErrSessionNotFound    = errors.New("session not found")
	ErrInvalidToken       = errors.New("invalid token")
	ErrEmailNotConfirmed  = errors.New("email not confirmed")
)

// AuthError represents an authentication error
type AuthError struct {
	Message    string `json:"message"`
	StatusCode int    `json:"status_code,omitempty"`
	Code       string `json:"code,omitempty"`
}

func (e *AuthError) Error() string {
	if e.Code != "" {
		return e.Code + ": " + e.Message
	}
	return e.Message
}

// NewAuthError creates a new AuthError
func NewAuthError(message, code string, statusCode int) *AuthError {
	return &AuthError{
		Message:    message,
		Code:       code,
		StatusCode: statusCode,
	}
}
