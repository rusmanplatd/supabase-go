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

// AuthWeakPasswordError indicates a weak password was provided
type AuthWeakPasswordError struct {
	AuthError
	Reasons []WeakPasswordReason
}

// NewAuthWeakPasswordError creates a new weak password error
func NewAuthWeakPasswordError(message string, reasons []WeakPasswordReason) *AuthWeakPasswordError {
	return &AuthWeakPasswordError{
		AuthError: AuthError{
			Message:    message,
			StatusCode: http.StatusBadRequest,
			Code:       "weak_password",
		},
		Reasons: reasons,
	}
}

// IsAuthWeakPasswordError checks if an error is a weak password error
func IsAuthWeakPasswordError(err error) bool {
	var weakPassErr *AuthWeakPasswordError
	return errors.As(err, &weakPassErr)
}

// AuthPKCEError indicates a PKCE-related error
type AuthPKCEError struct {
	AuthError
}

// NewAuthPKCEError creates a new PKCE error
func NewAuthPKCEError(message string, code string) *AuthPKCEError {
	if code == "" {
		code = "pkce_error"
	}
	return &AuthPKCEError{
		AuthError: AuthError{
			Message:    message,
			StatusCode: http.StatusBadRequest,
			Code:       code,
		},
	}
}

// AuthImplicitGrantRedirectError indicates an implicit grant redirect error
type AuthImplicitGrantRedirectError struct {
	AuthError
}

// NewAuthImplicitGrantRedirectError creates a new implicit grant redirect error
func NewAuthImplicitGrantRedirectError(message string) *AuthImplicitGrantRedirectError {
	return &AuthImplicitGrantRedirectError{
		AuthError: AuthError{
			Message:    message,
			StatusCode: http.StatusBadRequest,
			Code:       "implicit_grant_redirect",
		},
	}
}

// IsAuthImplicitGrantRedirectError checks if an error is an implicit grant redirect error
func IsAuthImplicitGrantRedirectError(err error) bool {
	var implicitErr *AuthImplicitGrantRedirectError
	return errors.As(err, &implicitErr)
}

// AuthEmailNotConfirmedError indicates email is not confirmed
type AuthEmailNotConfirmedError struct {
	AuthError
}

// NewAuthEmailNotConfirmedError creates a new email not confirmed error
func NewAuthEmailNotConfirmedError() *AuthEmailNotConfirmedError {
	return &AuthEmailNotConfirmedError{
		AuthError: AuthError{
			Message:    "email not confirmed",
			StatusCode: http.StatusForbidden,
			Code:       "email_not_confirmed",
		},
	}
}

// AuthPhoneNotVerifiedError indicates phone is not verified
type AuthPhoneNotVerifiedError struct {
	AuthError
}

// NewAuthPhoneNotVerifiedError creates a new phone not verified error
func NewAuthPhoneNotVerifiedError() *AuthPhoneNotVerifiedError {
	return &AuthPhoneNotVerifiedError{
		AuthError: AuthError{
			Message:    "phone not verified",
			StatusCode: http.StatusForbidden,
			Code:       "phone_not_verified",
		},
	}
}

// AuthRateLimitExceededError indicates rate limit was exceeded
type AuthRateLimitExceededError struct {
	AuthError
}

// NewAuthRateLimitExceededError creates a new rate limit exceeded error
func NewAuthRateLimitExceededError(message string) *AuthRateLimitExceededError {
	if message == "" {
		message = "rate limit exceeded"
	}
	return &AuthRateLimitExceededError{
		AuthError: AuthError{
			Message:    message,
			StatusCode: http.StatusTooManyRequests,
			Code:       "over_request_rate_limit",
		},
	}
}

// Standard errors
var (
	ErrSessionNotFound           = NewAuthSessionMissingError()
	ErrInvalidToken              = NewAuthInvalidTokenError()
	ErrEmailNotConfirmed         = NewAuthEmailNotConfirmedError()
	ErrPhoneNotVerified          = NewAuthPhoneNotVerifiedError()
)

// isAuthError checks if an error is an AuthError
func isAuthError(err error) bool {
	var authErr *AuthError
	return errors.As(err, &authErr)
}

// GetErrorCode extracts the error code from an error
func GetErrorCode(err error) string {
	var authErr *AuthError
	if errors.As(err, &authErr) {
		return authErr.Code
	}
	return ""
}

// GetErrorStatusCode extracts the HTTP status code from an error
func GetErrorStatusCode(err error) int {
	var authErr *AuthError
	if errors.As(err, &authErr) {
		return authErr.StatusCode
	}
	return http.StatusInternalServerError
}
