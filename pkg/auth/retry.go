package auth

import (
	"context"
	"errors"
	"math"
	"net"
	"time"
)

// RetryConfig defines the retry behavior
type RetryConfig struct {
	// MaxAttempts is the maximum number of retry attempts (including initial attempt)
	MaxAttempts int
	// InitialBackoff is the initial backoff duration
	InitialBackoff time.Duration
	// MaxBackoff is the maximum backoff duration
	MaxBackoff time.Duration
	// BackoffMultiplier is the multiplier for exponential backoff
	BackoffMultiplier float64
	// RetryableFunc determines if an error is retryable
	RetryableFunc func(error) bool
}

// DefaultRetryConfig returns a sensible default retry configuration
func DefaultRetryConfig() *RetryConfig {
	return &RetryConfig{
		MaxAttempts:      3,
		InitialBackoff:   100 * time.Millisecond,
		MaxBackoff:       5 * time.Second,
		BackoffMultiplier: 2.0,
		RetryableFunc:     isRetryable,
	}
}

// RetryResult contains the result of a retry operation
type RetryResult[T any] struct {
	Value      T
	Attempt    int
	TotalTime  time.Duration
	LastError  error
	Succeeded  bool
}

// ExecuteWithRetry executes a function with retry logic
func ExecuteWithRetry[T any](ctx context.Context, config *RetryConfig, fn func(context.Context) (T, error)) (*RetryResult[T], error) {
	if config == nil {
		config = DefaultRetryConfig()
	}

	startTime := time.Now()
	var lastErr error
	var result T

	for attempt := 1; attempt <= config.MaxAttempts; attempt++ {
		// Check context before attempting
		if ctx.Err() != nil {
			return &RetryResult[T]{
				Attempt:   attempt,
				TotalTime: time.Since(startTime),
				LastError: ctx.Err(),
				Succeeded: false,
			}, ctx.Err()
		}

		// Execute the function
		result, lastErr = fn(ctx)
		if lastErr == nil {
			// Success!
			return &RetryResult[T]{
				Value:     result,
				Attempt:   attempt,
				TotalTime: time.Since(startTime),
				Succeeded: true,
			}, nil
		}

		// Check if this is the last attempt or if the error is not retryable
		if attempt == config.MaxAttempts || (config.RetryableFunc != nil && !config.RetryableFunc(lastErr)) {
			break
		}

		// Calculate backoff duration
		backoffDuration := calculateBackoff(attempt-1, config)

		// Log retry attempt if debug logging is enabled
		// (This could be enhanced with proper logging)
		if attempt < config.MaxAttempts {
			// Wait before retrying
			select {
			case <-ctx.Done():
				return &RetryResult[T]{
					Attempt:   attempt,
					TotalTime: time.Since(startTime),
					LastError: ctx.Err(),
					Succeeded: false,
				}, ctx.Err()
			case <-time.After(backoffDuration):
				// Continue to next attempt
			}
		}
	}

	// All attempts failed
	return &RetryResult[T]{
		Value:     result,
		Attempt:   config.MaxAttempts,
		TotalTime: time.Since(startTime),
		LastError: lastErr,
		Succeeded: false,
	}, lastErr
}

// calculateBackoff calculates the backoff duration using exponential backoff with jitter
func calculateBackoff(attempt int, config *RetryConfig) time.Duration {
	if attempt <= 0 {
		return config.InitialBackoff
	}

	// Calculate exponential backoff
	exponentialBackoff := float64(config.InitialBackoff) * math.Pow(config.BackoffMultiplier, float64(attempt-1))

	// Apply maximum limit
	if exponentialBackoff > float64(config.MaxBackoff) {
		exponentialBackoff = float64(config.MaxBackoff)
	}

	// Add jitter (±25% random variation)
	jitter := exponentialBackoff * 0.25 * (2*randomFloat() - 1)
	backoffDuration := time.Duration(exponentialBackoff + jitter)

	// Ensure we don't go below minimum
	if backoffDuration < 0 {
		backoffDuration = config.InitialBackoff
	}

	return backoffDuration
}

// randomFloat generates a random float between 0 and 1
func randomFloat() float64 {
	return float64(time.Now().UnixNano()%1000) / 1000.0
}

// IsRetryableError determines if an error is retryable
func IsRetryableError(err error) bool {
	return isRetryable(err)
}

// NetworkErrorTypes defines common network error types that are retryable
func NetworkErrorTypes() func(error) bool {
	return func(err error) bool {
		// Check for network errors
		if isRetryable(err) {
			return true
		}

		// Additional network-specific checks
		if netErr, ok := err.(net.Error); ok {
			return netErr.Timeout() || netErr.Temporary()
		}

		return false
	}
}

// ServerErrorTypes defines server error types (5xx) that are retryable
func ServerErrorTypes() func(error) bool {
	return func(err error) bool {
		var authErr *AuthError
		if isRetryable(err) {
			return true
		}

		if errors.As(err, &authErr) {
			return authErr.StatusCode >= 500 && authErr.StatusCode < 600
		}

		return false
	}
}

// RetryableHTTPStatus creates a retryable function based on HTTP status codes
func RetryableHTTPStatus(retryableStatusCodes ...int) func(error) bool {
	return func(err error) bool {
		if isRetryable(err) {
			return true
		}

		var authErr *AuthError
		if errors.As(err, &authErr) {
			for _, code := range retryableStatusCodes {
				if authErr.StatusCode == code {
					return true
				}
			}
		}

		return false
	}
}

// CombinedRetryable combines multiple retryable functions with OR logic
func CombinedRetryable(retryableFuncs ...func(error) bool) func(error) bool {
	return func(err error) bool {
		for _, fn := range retryableFuncs {
			if fn(err) {
				return true
			}
		}
		return false
	}
}

// RetryWithTimeout creates a retry config with a timeout
func RetryWithTimeout(maxAttempts int, timeout time.Duration) *RetryConfig {
	return &RetryConfig{
		MaxAttempts:      maxAttempts,
		InitialBackoff:   timeout / time.Duration(maxAttempts*2),
		MaxBackoff:       timeout / 2,
		BackoffMultiplier: 2.0,
		RetryableFunc:     isRetryable,
	}
}

// NoRetry returns a config that disables retries
func NoRetry() *RetryConfig {
	return &RetryConfig{
		MaxAttempts:      1,
		InitialBackoff:   0,
		MaxBackoff:       0,
		BackoffMultiplier: 1.0,
		RetryableFunc:     func(err error) bool { return false },
	}
}