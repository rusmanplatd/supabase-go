package auth

import (
	"errors"
	"fmt"
	"net"
	"net/http"
)

// AuthError represents an authentication error
type AuthError struct {
	Message    string `json:"message"`
	StatusCode int    `json:"status_code,omitempty"`
	Code       string `json:"code,omitempty"`
}

func (e *AuthError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("%s (code: %s)", e.Message, e.Code)
	}
	return e.Message
}

// AuthSessionMissingError indicates that no session is available
type AuthSessionMissingError struct {
	AuthError
}

// NewAuthSessionMissingError creates a new session missing error
func NewAuthSessionMissingError() *AuthSessionMissingError {
	return &AuthSessionMissingError{
		AuthError: AuthError{
			Message:    "session not found or expired",
			StatusCode: http.StatusUnauthorized,
			Code:       "session_missing",
		},
	}
}

// AuthInvalidCredentialsError indicates invalid credentials were provided
type AuthInvalidCredentialsError struct {
	AuthError
}

// NewAuthInvalidCredentialsError creates a new invalid credentials error
func NewAuthInvalidCredentialsError(msg string) *AuthInvalidCredentialsError {
	if msg == "" {
		msg = "invalid credentials provided"
	}
	return &AuthInvalidCredentialsError{
		AuthError: AuthError{
			Message:    msg,
			StatusCode: http.StatusBadRequest,
			Code:       "invalid_credentials",
		},
	}
}

// AuthRetryableError indicates a transient error that can be retried
type AuthRetryableError struct {
	AuthError
	Attempt int
}

// NewAuthRetryableError creates a new retryable error
func NewAuthRetryableError(msg string, attempt int) *AuthRetryableError {
	return &AuthRetryableError{
		AuthError: AuthError{
			Message:    msg,
			StatusCode: http.StatusServiceUnavailable,
			Code:       "retryable_error",
		},
		Attempt: attempt,
	}
}

// AuthInvalidTokenError indicates an invalid or expired token
type AuthInvalidTokenError struct {
	AuthError
}

// NewAuthInvalidTokenError creates a new invalid token error
func NewAuthInvalidTokenError() *AuthInvalidTokenError {
	return &AuthInvalidTokenError{
		AuthError: AuthError{
			Message:    "invalid or expired token",
			StatusCode: http.StatusUnauthorized,
			Code:       "invalid_token",
		},
	}
}

// Standard errors
var (
	ErrSessionNotFound = NewAuthSessionMissingError()
	ErrInvalidToken    = NewAuthInvalidTokenError()
)

// isRetryable checks if an error is retryable (network-related or 5xx status)
func isRetryable(err error) bool {
	if err == nil {
		return false
	}

	// Check for network errors
	var netErr net.Error
	if errors.As(err, &netErr) {
		return netErr.Temporary() || netErr.Timeout()
	}

	// Check for AuthError with 5xx status code
	var authErr *AuthError
	if errors.As(err, &authErr) {
		return authErr.StatusCode >= 500 && authErr.StatusCode < 600
	}

	// Check for AuthRetryableError
	var retryableErr *AuthRetryableError
	if errors.As(err, &retryableErr) {
		return true
	}

	return false
}

// isAuthError checks if an error is an AuthError
func isAuthError(err error) bool {
	var authErr *AuthError
	return errors.As(err, &authErr)
}
