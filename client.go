package supabase

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/rusmanplatd/supabase-go/pkg/auth"
	"github.com/rusmanplatd/supabase-go/pkg/functions"
	"github.com/rusmanplatd/supabase-go/pkg/postgrest"
	"github.com/rusmanplatd/supabase-go/pkg/realtime"
	"github.com/rusmanplatd/supabase-go/pkg/storage"
)

// Client is the main Supabase client
type Client struct {
	// BaseURL is the Supabase project URL
	BaseURL string

	// APIKey is the Supabase API key
	APIKey string

	// Auth provides authentication functionality
	Auth *auth.Client

	// DB provides database query functionality via PostgREST
	DB *postgrest.Client

	// Storage provides file storage functionality
	Storage *storage.Client

	// Realtime provides real-time subscription functionality
	Realtime *realtime.Client

	// HTTPClient is the underlying HTTP client
	HTTPClient *http.Client

	// Headers are the default headers sent with each request
	Headers map[string]string

	// Internal fields for state tracking
	options            *ClientOptions
	functionsURL       string
	changedAccessToken string
}

// NewClient creates a new Supabase client
//
// Example:
//
//	client, err := supabase.NewClient(
//	    "https://xyzcompany.supabase.co",
//	    "public-anon-key",
//	    nil,
//	)
func NewClient(supabaseURL, supabaseKey string, options *ClientOptions) (*Client, error) {
	if supabaseURL == "" {
		return nil, ErrInvalidURL
	}
	if supabaseKey == "" {
		return nil, ErrMissingAPIKey
	}

	// Validate and normalize the URL
	baseURL, err := validateSupabaseURL(supabaseURL)
	if err != nil {
		return nil, err
	}

	// Use default options if none provided
	if options == nil {
		options = DefaultClientOptions()
	}

	// Initialize default headers with X-Client-Info
	defaultHeaders := DefaultHeaders()
	headers := make(map[string]string)

	// Copy default headers
	for k, v := range defaultHeaders {
		headers[k] = v
	}

	// Add auth headers (unless custom auth is being used)
	if !options.HasCustomAuthorizationHeader {
		headers["apikey"] = supabaseKey
		headers["Authorization"] = fmt.Sprintf("Bearer %s", supabaseKey)
	}

	// Merge global headers
	if options.Global != nil && options.Global.Headers != nil {
		for k, v := range options.Global.Headers {
			headers[k] = v
		}
	}

	// Merge custom headers (highest priority)
	for k, v := range options.Headers {
		headers[k] = v
	}

	// Determine the schema to use
	schema := options.Schema
	if options.DB != nil && options.DB.Schema != "" {
		schema = options.DB.Schema
	}
	if schema == "" {
		schema = "public"
	}

	// Create the client
	client := &Client{
		BaseURL:      baseURL,
		APIKey:       supabaseKey,
		HTTPClient:   options.HTTPClient,
		Headers:      headers,
		options:      options,
		functionsURL: fmt.Sprintf("%s/functions/v1", baseURL),
	}

	// Initialize sub-clients
	// If AccessToken callback is provided, disable auth client (matching supabase-js)
	if options.AccessToken != nil {
		// Create a proxy that throws errors when auth methods are called
		// Set to nil since auth should be disabled
		client.Auth = nil
	} else {
		client.Auth = auth.NewClient(
			fmt.Sprintf("%s/auth/v1", baseURL),
			supabaseKey,
			&auth.ClientOptions{
				HTTPClient:         options.HTTPClient,
				Headers:            headers,
				AutoRefreshToken:   options.AutoRefreshToken,
				PersistSession:     options.PersistSession,
				DetectSessionInURL: options.DetectSessionInURL,
				StorageKey:         options.StorageKey,
				Debug:              options.Debug,
			},
		)
	}

	client.DB = postgrest.NewClient(
		fmt.Sprintf("%s/rest/v1", baseURL),
		&postgrest.ClientOptions{
			HTTPClient: options.HTTPClient,
			Headers:    headers,
			Schema:     schema,
		},
	)

	client.Storage = storage.NewClient(
		fmt.Sprintf("%s/storage/v1", baseURL),
		&storage.ClientOptions{
			HTTPClient: options.HTTPClient,
			Headers:    headers,
		},
	)

	// Note: Functions is now accessed via getter method Functions()
	// to match supabase-js behavior

	// Initialize realtime client with auth token callback
	client.Realtime = realtime.NewClient(
		fmt.Sprintf("%s/realtime/v1", baseURL),
		&realtime.ClientOptions{
			HTTPClient:          options.HTTPClient,
			Headers:             headers,
			APIKey:              supabaseKey,
			HeartbeatIntervalMs: options.RealtimeHeartbeatInterval,
			Timeout:             options.RealtimeTimeout,
			// Automatically provide fresh auth token
			AccessToken: func() (string, error) {
				// If custom AccessToken callback is provided, use it
				if options.AccessToken != nil {
					return options.AccessToken()
				}
				// Otherwise use auth session
				session, err := client.Auth.GetSession()
				if err == nil && session != nil && session.AccessToken != "" {
					return session.AccessToken, nil
				}
				return "", nil
			},
			Logger: options.RealtimeLogger,
		},
	)

	// Listen for auth state changes to sync with realtime (matching supabase-js)
	if options.AccessToken == nil {
		client.listenForAuthEvents()
	}

	return client, nil
}

// validateSupabaseURL validates and normalizes a Supabase URL
// This closely matches the JavaScript implementation
func validateSupabaseURL(supabaseURL string) (string, error) {
	trimmedURL := strings.TrimSpace(supabaseURL)

	if trimmedURL == "" {
		return "", fmt.Errorf("%w: URL is required", ErrInvalidURL)
	}

	// Check if URL has valid protocol prefix (matches JS regex /^https?:\/\//i)
	if !strings.HasPrefix(strings.ToLower(trimmedURL), "http://") &&
		!strings.HasPrefix(strings.ToLower(trimmedURL), "https://") {
		return "", fmt.Errorf("%w: must be a valid HTTP or HTTPS URL", ErrInvalidURL)
	}

	// Parse the URL
	u, err := url.Parse(trimmedURL)
	if err != nil {
		return "", fmt.Errorf("%w: provided URL is malformed - %v", ErrInvalidURL, err)
	}

	// Ensure host is present
	if u.Host == "" {
		return "", fmt.Errorf("%w: provided URL is missing host", ErrInvalidURL)
	}

	// Ensure trailing slash for consistency with JavaScript ensureTrailingSlash
	if !strings.HasSuffix(trimmedURL, "/") {
		trimmedURL += "/"
	}

	// Re-parse to ensure consistency after adding trailing slash
	if u, err = url.Parse(trimmedURL); err != nil {
		return "", fmt.Errorf("%w: failed to normalize URL", ErrInvalidURL)
	}

	// Remove trailing slash for final output to match existing Go expectations
	baseURL := strings.TrimSuffix(u.String(), "/")

	return baseURL, nil
}

// From performs a query on a table or view
func (c *Client) From(table string) *postgrest.QueryBuilder {
	return c.DB.From(table)
}

// Schema switches to a different Postgres schema
func (c *Client) Schema(schema string) *postgrest.Client {
	return c.DB.Schema(schema)
}

// Rpc calls a Postgres function
func (c *Client) Rpc(fn string, args map[string]interface{}, options *postgrest.RpcOptions) *postgrest.FilterBuilder {
	return c.DB.Rpc(fn, args, options)
}

// Functions returns a new Functions client instance.
// This uses a getter pattern (matching supabase-js) to ensure
// a fresh instance is created on each access with current headers.
//
// Example:
//
//	resp, err := client.Functions().Invoke("hello-world", &functions.InvokeOptions{
//	    Body: map[string]interface{}{"name": "Ada"},
//	})
func (c *Client) Functions() *functions.Client {
	return functions.NewClient(c.functionsURL, &functions.ClientOptions{
		HTTPClient: c.HTTPClient,
		Headers:    c.Headers,
	})
}

// listenForAuthEvents sets up a listener for auth state changes
// to automatically sync the realtime client's authentication.
// This matches the behavior in supabase-js where auth state changes
// automatically update the realtime WebSocket connection.
func (c *Client) listenForAuthEvents() {
	if c.Auth == nil {
		return
	}

	c.Auth.OnAuthStateChange(func(event auth.AuthChangeEvent, session *auth.Session) {
		c.handleTokenChanged(event, "CLIENT", session)
	})
}

// handleTokenChanged updates the realtime client's auth token
// when authentication state changes. This ensures realtime subscriptions
// always use fresh authentication tokens.
//
// This method is called by listenForAuthEvents and matches the
// _handleTokenChanged behavior in supabase-js.
func (c *Client) handleTokenChanged(event auth.AuthChangeEvent, source string, session *auth.Session) {
	var token string
	if session != nil {
		token = session.AccessToken
	}

	// Update realtime auth on sign in or token refresh
	if (event == auth.TokenRefreshed || event == auth.SignedIn) &&
		c.changedAccessToken != token {
		c.changedAccessToken = token
		c.Realtime.SetAuth(token)
	} else if event == auth.SignedOut {
		// Clear realtime auth on sign out
		c.Realtime.SetAuth("")
		// If sign out was triggered by storage (another tab), sign out the auth client too
		if source == "STORAGE" {
			c.Auth.SignOut(nil)
		}
		c.changedAccessToken = ""
	}
}

// Channel creates a new Realtime channel
func (c *Client) Channel(name string, options *realtime.ChannelOptions) *realtime.Channel {
	return c.Realtime.Channel(name, options)
}

// GetChannels returns all Realtime channels
func (c *Client) GetChannels() []*realtime.Channel {
	return c.Realtime.GetChannels()
}

// RemoveChannel unsubscribes and removes a Realtime channel from Realtime client
func (c *Client) RemoveChannel(channel *realtime.Channel) (string, error) {
	return c.Realtime.RemoveChannel(channel)
}

// RemoveAllChannels unsubscribes and removes all Realtime channels from Realtime client
func (c *Client) RemoveAllChannels() ([]string, error) {
	return c.Realtime.RemoveAllChannels()
}

// Close closes the Supabase client and cleans up resources
// This should be called when the client is no longer needed
// to properly clean up goroutines and other resources
func (c *Client) Close() error {
	var errs []error

	// Close auth client
	if c.Auth != nil {
		if err := c.Auth.Close(); err != nil {
			errs = append(errs, fmt.Errorf("auth client close error: %w", err))
		}
	}

	// Disconnect all realtime channels
	if c.Realtime != nil {
		if _, err := c.Realtime.RemoveAllChannels(); err != nil {
			errs = append(errs, fmt.Errorf("realtime disconnect error: %w", err))
		}
	}

	// Note: DB, Storage, and Functions clients don't require explicit cleanup
	// as they only use HTTP clients without persistent connections

	if len(errs) > 0 {
		return fmt.Errorf("multiple errors during close: %v", errs)
	}

	return nil
}
