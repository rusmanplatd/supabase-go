package auth

import (
	"encoding/json"
	"fmt"
	"math"
	"time"
)

// Auto-refresh and utility methods for the auth client

// startAutoRefresh starts the background token refresh goroutine
func (c *Client) startAutoRefresh() {
	c.refreshMu.Lock()
	defer c.refreshMu.Unlock()

	if c.refreshTicker != nil {
		return // Already running
	}

	// Check session every 30 seconds
	c.refreshTicker = time.NewTicker(30 * time.Second)

	go func() {
		for {
			select {
			case <-c.refreshTicker.C:
				c.checkAndRefreshSession()
			case <-c.refreshStop:
				return
			}
		}
	}()

	c.debug("auto-refresh started")
}

// stopAutoRefresh stops the background token refresh goroutine
func (c *Client) stopAutoRefresh() {
	c.refreshMu.Lock()
	defer c.refreshMu.Unlock()

	if c.refreshTicker != nil {
		c.refreshTicker.Stop()
		c.refreshTicker = nil
	}

	c.debug("auto-refresh stopped")
}

// checkAndRefreshSession checks if the session needs refresh and refreshes it
func (c *Client) checkAndRefreshSession() {
	c.sessionMu.RLock()
	session := c.currentSession
	c.sessionMu.RUnlock()

	if session == nil {
		return
	}

	// Check if session will expire within the margin
	expiresAt := session.ExpiresAt
	now := time.Now().Unix()

	if now+ExpiryMargin >= expiresAt {
		c.debug("session expiring soon, refreshing...")

		// Refresh the session
		_, err := c.RefreshSession(session.RefreshToken)
		if err != nil {
			c.debug("failed to refresh session: %v", err)
		} else {
			c.debug("session refreshed successfully")
		}
	}
}

// Close stops the auto-refresh goroutine and cleans up resources
func (c *Client) Close() error {
	c.stopAutoRefresh()
	close(c.refreshStop)
	return nil
}

// requestWithRetry makes an HTTP request with exponential backoff retry logic
func (c *Client) requestWithRetry(method, path string, body interface{}, token string) ([]byte, error) {
	maxRetries := 3
	var lastErr error

	for attempt := 0; attempt < maxRetries; attempt++ {
		resp, err := c.requestWithAuth(method, path, body, token)
		if err == nil {
			return resp, nil
		}

		// Check if error is retryable
		if !isRetryable(err) {
			return nil, err
		}

		lastErr = err

		// Don't sleep on last attempt
		if attempt < maxRetries-1 {
			backoff := time.Duration(200*math.Pow(2, float64(attempt))) * time.Millisecond
			c.debug("request failed (attempt %d/%d), retrying in %v: %v", attempt+1, maxRetries, backoff, err)
			time.Sleep(backoff)
		}
	}

	c.debug("request failed after %d attempts", maxRetries)
	return nil, NewAuthRetryableError(fmt.Sprintf("request failed after %d attempts: %v", maxRetries, lastErr), maxRetries)
}

// debug logs a debug message if debug mode is enabled
func (c *Client) debug(format string, args ...interface{}) {
	if c.options.Debug && c.options.Logger != nil {
		c.options.Logger.Printf("[supabase-auth] "+format, args...)
	}
}

// saveSessionWithStorage saves the session to both memory and storage
func (c *Client) saveSessionWithStorage(session *Session) error {
	c.sessionMu.Lock()
	c.currentSession = session
	c.sessionMu.Unlock()

	// Persist to storage if available
	if c.options.Storage != nil && c.options.PersistSession {
		data, err := json.Marshal(session)
		if err != nil {
			return fmt.Errorf("failed to marshal session: %w", err)
		}

		if err := c.options.Storage.Set(c.options.StorageKey, data); err != nil {
			return fmt.Errorf("failed to save session to storage: %w", err)
		}

		c.debug("session saved to storage")
	}

	return nil
}

// loadSessionFromStorage loads the session from storage
func (c *Client) loadSessionFromStorage() (*Session, error) {
	if c.options.Storage == nil {
		return nil, nil
	}

	data, err := c.options.Storage.Get(c.options.StorageKey)
	if err != nil {
		return nil, fmt.Errorf("failed to load session from storage: %w", err)
	}

	var session Session
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, fmt.Errorf("failed to unmarshal session: %w", err)
	}

	c.debug("session loaded from storage")
	return &session, nil
}

// clearSessionFromStorage clears the session from storage
func (c *Client) clearSessionFromStorage() error {
	if c.options.Storage == nil {
		return nil
	}

	if err := c.options.Storage.Delete(c.options.StorageKey); err != nil {
		return fmt.Errorf("failed to clear session from storage: %w", err)
	}

	c.debug("session cleared from storage")
	return nil
}
