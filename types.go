package supabase

import (
	"net/http"
	"time"
)

// ClientOptions holds configuration options for the Supabase client
type ClientOptions struct {
	// HTTPClient is a custom HTTP client to use for requests
	HTTPClient *http.Client

	// Headers are additional headers to send with each request
	Headers map[string]string

	// Schema is the Postgres schema to use (default: "public")
	Schema string

	// AutoRefreshToken enables automatic token refresh for auth
	AutoRefreshToken bool

	// PersistSession enables session persistence
	PersistSession bool

	// DetectSessionInURL enables automatic OAuth session detection from URL
	DetectSessionInURL bool

	// RealtimeHeartbeatInterval is the interval for realtime heartbeat messages in milliseconds
	RealtimeHeartbeatInterval int

	// RealtimeTimeout is the default timeout for realtime operations in milliseconds
	RealtimeTimeout int

	// RealtimeLogger is a custom logger function for realtime events
	RealtimeLogger func(kind, msg string, data interface{})
}

// DefaultClientOptions returns the default client options
func DefaultClientOptions() *ClientOptions {
	return &ClientOptions{
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		Headers:            make(map[string]string),
		Schema:             "public",
		AutoRefreshToken:   true,
		PersistSession:     true,
		DetectSessionInURL: true,
	}
}

// Fetch is an interface for making HTTP requests
type Fetch interface {
	Do(req *http.Request) (*http.Response, error)
}

// Response represents a generic API response
type Response struct {
	Data       interface{}       `json:"data,omitempty"`
	Error      *SupabaseError    `json:"error,omitempty"`
	StatusCode int               `json:"status_code,omitempty"`
	Headers    map[string]string `json:"headers,omitempty"`
}

// QueryResult represents the result of a database query
type QueryResult struct {
	Data       interface{}    `json:"data,omitempty"`
	Error      *SupabaseError `json:"error,omitempty"`
	Count      *int           `json:"count,omitempty"`
	StatusCode int            `json:"status_code,omitempty"`
}
