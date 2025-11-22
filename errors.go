package supabase

import (
	"errors"
	"fmt"
	"net/http"
)

// Common error types
var (
	ErrInvalidURL     = errors.New("invalid Supabase URL")
	ErrMissingAPIKey  = errors.New("Supabase API key is required")
	ErrUnauthorized   = errors.New("unauthorized")
	ErrNotFound       = errors.New("resource not found")
	ErrInternalServer = errors.New("internal server error")
	ErrBadRequest     = errors.New("bad request")
)

// SupabaseError represents a generic Supabase error
type SupabaseError struct {
	Message    string `json:"message"`
	StatusCode int    `json:"status_code,omitempty"`
	Details    string `json:"details,omitempty"`
}

func (e *SupabaseError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("%s: %s", e.Message, e.Details)
	}
	return e.Message
}

// NewSupabaseError creates a new SupabaseError
func NewSupabaseError(message string, statusCode int, details string) *SupabaseError {
	return &SupabaseError{
		Message:    message,
		StatusCode: statusCode,
		Details:    details,
	}
}

// HTTPError represents an HTTP error response
type HTTPError struct {
	StatusCode int
	Message    string
	Response   *http.Response
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("HTTP %d: %s", e.StatusCode, e.Message)
}

// NewHTTPError creates a new HTTPError
func NewHTTPError(statusCode int, message string, response *http.Response) *HTTPError {
	return &HTTPError{
		StatusCode: statusCode,
		Message:    message,
		Response:   response,
	}
}

// IsHTTPError checks if an error is an HTTPError with the given status code
func IsHTTPError(err error, statusCode int) bool {
	var httpErr *HTTPError
	if errors.As(err, &httpErr) {
		return httpErr.StatusCode == statusCode
	}
	return false
}
