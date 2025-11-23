package supabase

import (
	"net/http"
)

// FetchFunc is a function type for making HTTP requests
// This provides an abstraction layer similar to JavaScript's fetch API
type FetchFunc func(*http.Request) (*http.Response, error)

// fetchWithAuth creates a wrapped HTTP client function that automatically
// injects authentication headers into every request.
// This matches the behavior of supabase-js's fetchWithAuth wrapper.
//
// The function follows this priority for authentication:
// 1. Custom access token from callback (if provided)
// 2. Current auth session access token
// 3. Fallback to API key
func fetchWithAuth(apiKey string, getAccessToken func() (string, error), customFetch FetchFunc) FetchFunc {
	// Use default HTTP client if no custom fetch provided
	if customFetch == nil {
		customFetch = http.DefaultClient.Do
	}

	return func(req *http.Request) (*http.Response, error) {
		// Get current access token
		token, err := getAccessToken()
		if err != nil || token == "" {
			// Fallback to API key if token retrieval fails
			token = apiKey
		}

		// Clone request to avoid modifying the original
		// This is important for retry logic and race conditions
		reqClone := req.Clone(req.Context())

		// Set authentication headers
		// Both Authorization and apikey headers are required by Supabase
		reqClone.Header.Set("Authorization", "Bearer "+token)
		reqClone.Header.Set("apikey", apiKey)

		// Execute the request with the custom or default fetch
		return customFetch(reqClone)
	}
}

// getAccessToken retrieves the current access token from various sources
// This method is called by fetchWithAuth to get fresh tokens for each request
func (c *Client) getAccessToken() (string, error) {
	// Priority 1: Custom AccessToken callback (for third-party auth)
	if c.options != nil && c.options.AccessToken != nil {
		token, err := c.options.AccessToken()
		if err != nil {
			return c.APIKey, err
		}
		if token != "" {
			return token, nil
		}
	}

	// Priority 2: Auth session (for Supabase Auth)
	if c.Auth != nil {
		session, err := c.Auth.GetSession()
		if err == nil && session != nil && session.AccessToken != "" {
			return session.AccessToken, nil
		}
	}

	// Priority 3: Fallback to API key
	return c.APIKey, nil
}
