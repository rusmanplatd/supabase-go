package auth

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// LockFunc represents a function that can be used for acquiring locks
type LockFunc[R any] func(name string, acquireTimeout int, fn func() (R, error)) (R, error)

// LockAcquireTimeoutError is thrown when a lock cannot be acquired after the timeout
type LockAcquireTimeoutError struct {
	LockName string
	Timeout  int
}

func (e *LockAcquireTimeoutError) Error() string {
	return fmt.Sprintf("Acquiring lock '%s' timed out after %dms", e.LockName, e.Timeout)
}

func (e *LockAcquireTimeoutError) IsAcquireTimeout() bool {
	return true
}

// ProcessLockAcquireTimeoutError is thrown when a process-level lock times out
type ProcessLockAcquireTimeoutError struct {
	LockAcquireTimeoutError
}

// NoOpLock is a lock implementation that does nothing - used when locking is disabled
func NoOpLock[R any](name string, acquireTimeout int, fn func() (R, error)) (R, error) {
	return fn()
}

// ProcessLock implements a global exclusive lock that works only in the current process.
// This is useful for environments like server-side applications or other non-browser
// single-process environments.
type ProcessLimiter struct {
	locks map[string]*processLock
	mutex sync.RWMutex
}

type processLock struct {
	current chan struct{}
	waiting int
	mutex   sync.Mutex
}

// NewProcessLimiter creates a new process-level lock limiter
func NewProcessLimiter() *ProcessLimiter {
	return &ProcessLimiter{
		locks: make(map[string]*processLock),
	}
}

// ExecuteWithLock acquires a process-level lock and executes the function
func ExecuteWithLock[R any](p *ProcessLimiter, name string, acquireTimeout int, fn func() (R, error)) (R, error) {
	lock := p.getOrCreateLock(name)

	// Try to acquire the lock immediately if timeout is 0
	if acquireTimeout == 0 {
		select {
		case lock.current <- struct{}{}:
			// Acquired lock immediately
			defer func() {
				<-lock.current
			}()
			return fn()
		default:
			var zero R
			return zero, &ProcessLockAcquireTimeoutError{
				LockAcquireTimeoutError: LockAcquireTimeoutError{
					LockName: name,
					Timeout:  acquireTimeout,
				},
			}
		}
	}

	// For negative timeout, wait indefinitely
	ctx := context.Background()
	if acquireTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(acquireTimeout)*time.Millisecond)
		defer cancel()
	}

	// Wait for lock to be available
	select {
	case lock.current <- struct{}{}:
		// Acquired lock
		defer func() {
			<-lock.current
		}()
		return fn()
	case <-ctx.Done():
		var zero R
		return zero, &ProcessLockAcquireTimeoutError{
			LockAcquireTimeoutError: LockAcquireTimeoutError{
				LockName: name,
				Timeout:  acquireTimeout,
			},
		}
	}
}

func (p *ProcessLimiter) getOrCreateLock(name string) *processLock {
	p.mutex.RLock()
	lock, exists := p.locks[name]
	p.mutex.RUnlock()

	if exists {
		return lock
	}

	p.mutex.Lock()
	defer p.mutex.Unlock()

	// Double-check after acquiring write lock
	if lock, exists := p.locks[name]; exists {
		return lock
	}

	lock = &processLock{
		current: make(chan struct{}, 1), // Buffered channel with capacity 1 for mutex-like behavior
	}
	p.locks[name] = lock
	return lock
}

// AcquireLock acquires a process lock and returns a release function
func (p *ProcessLimiter) AcquireLock(name string, acquireTimeout int) (func(), error) {
	lock := p.getOrCreateLock(name)

	// Try to acquire the lock immediately if timeout is 0
	if acquireTimeout == 0 {
		select {
		case lock.current <- struct{}{}:
			return func() {
				<-lock.current
			}, nil
		default:
			return nil, &ProcessLockAcquireTimeoutError{
				LockAcquireTimeoutError: LockAcquireTimeoutError{
					LockName: name,
					Timeout:  acquireTimeout,
				},
			}
		}
	}

	// For negative timeout, wait indefinitely
	ctx := context.Background()
	if acquireTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(acquireTimeout)*time.Millisecond)
		defer cancel()
	}

	// Wait for lock to be available
	select {
	case lock.current <- struct{}{}:
		return func() {
			<-lock.current
		}, nil
	case <-ctx.Done():
		return nil, &ProcessLockAcquireTimeoutError{
			LockAcquireTimeoutError: LockAcquireTimeoutError{
				LockName: name,
				Timeout:  acquireTimeout,
			},
		}
	}
}

// TryLock attempts to acquire a lock without waiting
func (p *ProcessLimiter) TryLock(name string) (func(), bool) {
	lock := p.getOrCreateLock(name)

	select {
	case lock.current <- struct{}{}:
		return func() {
			<-lock.current
		}, true
	default:
		return nil, false
	}
}

// LockInfo provides information about a lock
type LockInfo struct {
	Name       string `json:"name"`
	Waiting    int    `json:"waiting"`
	Acquired   bool   `json:"acquired"`
	Locked     bool   `json:"locked"`
}

// GetLockInfo returns information about all current locks
func (p *ProcessLimiter) GetLockInfo() map[string]LockInfo {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	info := make(map[string]LockInfo)
	for name, lock := range p.locks {
		lock.mutex.Lock()
		waiting := lock.waiting
		locked := len(lock.current) == 1
		lock.mutex.Unlock()

		info[name] = LockInfo{
			Name:     name,
			Waiting:  waiting,
			Acquired: locked,
			Locked:   locked,
		}
	}
	return info
}

// ClearLocks removes all locks (use with caution)
func (p *ProcessLimiter) ClearLocks() {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.locks = make(map[string]*processLock)
}

// Global process limiter instance
var globalProcessLimiter = NewProcessLimiter()

// ProcessLock is a convenience function that uses the global process limiter
func ProcessLock[R any](name string, acquireTimeout int, fn func() (R, error)) (R, error) {
	return ExecuteWithLock[R](globalProcessLimiter, name, acquireTimeout, fn)
}

// IsLockTimeoutError checks if an error is a lock timeout error
func IsLockTimeoutError(err error) bool {
	var timeoutErr *LockAcquireTimeoutError
	return errors.As(err, &timeoutErr)
}

// WithLock is a helper that executes a function with a lock, returning only the result
func WithLock[R any](lockFunc LockFunc[R], name string, acquireTimeout int, fn func() (R, error)) (R, error) {
	if lockFunc == nil {
		lockFunc = NoOpLock[R]
	}
	return lockFunc(name, acquireTimeout, fn)
}

// LockConfig holds configuration for lock behavior
type LockConfig struct {
	Enabled       bool          `json:"enabled"`
	DefaultTimeout time.Duration `json:"default_timeout"`
	Debug         bool          `json:"debug"`
}

// DefaultLockConfig returns a default lock configuration
func DefaultLockConfig() *LockConfig {
	return &LockConfig{
		Enabled:         false, // Disabled by default for backward compatibility
		DefaultTimeout:  5000 * time.Millisecond,
		Debug:          false,
	}
}