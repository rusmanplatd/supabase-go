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

	// FlowType specifies the OAuth flow ("implicit" or "pkce")
	// PKCE is recommended for mobile and server-side applications
	FlowType string

	// Debug enables debug logging for the auth client
	Debug bool

	// ThrowOnError makes auth methods throw errors instead of returning them
	ThrowOnError bool

	// UserStorage is an experimental storage provider for storing user profile
	// separately from the session. Useful for cookie-based sessions.
	UserStorage interface{}

	// StorageKey is the key for storing the session in storage
	StorageKey string

	// RealtimeHeartbeatInterval is the interval for realtime heartbeat messages in milliseconds
	RealtimeHeartbeatInterval int

	// RealtimeTimeout is the default timeout for realtime operations in milliseconds
	RealtimeTimeout int

	// RealtimeLogger is a custom logger function for realtime events
	RealtimeLogger func(kind, msg string, data interface{})

	// Fetch is a custom fetch implementation for HTTP requests.
	// This allows you to customize how HTTP requests are made,
	// for example to add custom retry logic or request interception.
	// If not provided, http.DefaultClient.Do will be used.
	Fetch func(*http.Request) (*http.Response, error)

	// AccessToken is a callback function for third-party auth systems.
	// When set, the auth namespace cannot be used.
	// The function should return an access token or ID token (JWT) from the third-party SDK.
	AccessToken func() (string, error)

	// HasCustomAuthorizationHeader indicates if custom authorization headers are being used
	// This affects how the client handles authentication headers
	HasCustomAuthorizationHeader bool

	// PostgresVersion specifies the target PostgreSQL version for compatibility features
	PostgresVersion string

	// Lock enables experimental locking mechanism for auth operations
	Lock bool

	// DB specific options
	DB *DBOptions `json:"db,omitempty"`

	// Storage specific options
	Storage interface{} `json:"storage,omitempty"`

	// Global options
	Global *GlobalOptions `json:"global,omitempty"`
}

// DBOptions holds database-specific configuration
type DBOptions struct {
	// Schema is the Postgres schema to use (default: "public")
	Schema string
}

// GlobalOptions holds global configuration options
type GlobalOptions struct {
	// Headers are global headers that override defaults
	Headers map[string]string
}

// DefaultClientOptions returns the default client options
func DefaultClientOptions() *ClientOptions {
	return &ClientOptions{
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		Headers:                      make(map[string]string),
		Schema:                       "public",
		AutoRefreshToken:             true,
		PersistSession:               true,
		DetectSessionInURL:           true,
		FlowType:                     "implicit",
		HasCustomAuthorizationHeader: false,
		PostgresVersion:              "",
		Lock:                         false,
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
