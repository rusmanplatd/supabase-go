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

	// Functions provides edge functions invocation
	Functions *functions.Client

	// Realtime provides real-time subscription functionality
	Realtime *realtime.Client

	// HTTPClient is the underlying HTTP client
	HTTPClient *http.Client

	// Headers are the default headers sent with each request
	Headers map[string]string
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

	// Initialize default headers
	headers := map[string]string{
		"apikey":        supabaseKey,
		"Authorization": fmt.Sprintf("Bearer %s", supabaseKey),
		"Content-Type":  "application/json",
	}

	// Merge custom headers
	for k, v := range options.Headers {
		headers[k] = v
	}

	// Create the client
	client := &Client{
		BaseURL:    baseURL,
		APIKey:     supabaseKey,
		HTTPClient: options.HTTPClient,
		Headers:    headers,
	}

	// Initialize sub-clients
	// If AccessToken callback is provided, disable auth client (matching supabase-js)
	if options.AccessToken != nil {
		// Create a proxy that throws errors when auth methods are called
		client.Auth = &auth.Client{}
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
			Schema:     options.Schema,
		},
	)

	client.Storage = storage.NewClient(
		fmt.Sprintf("%s/storage/v1", baseURL),
		&storage.ClientOptions{
			HTTPClient: options.HTTPClient,
			Headers:    headers,
		},
	)

	client.Functions = functions.NewClient(
		fmt.Sprintf("%s/functions/v1", baseURL),
		&functions.ClientOptions{
			HTTPClient: options.HTTPClient,
			Headers:    headers,
		},
	)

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

	return client, nil
}

// validateSupabaseURL validates and normalizes a Supabase URL
func validateSupabaseURL(supabaseURL string) (string, error) {
	// Parse the URL
	u, err := url.Parse(supabaseURL)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrInvalidURL, err)
	}

	// Ensure scheme is present
	if u.Scheme == "" {
		return "", fmt.Errorf("%w: missing scheme (http/https)", ErrInvalidURL)
	}

	// Ensure host is present
	if u.Host == "" {
		return "", fmt.Errorf("%w: missing host", ErrInvalidURL)
	}

	// Remove trailing slash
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
