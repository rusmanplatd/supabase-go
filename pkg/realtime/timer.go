package realtime

import (
	"sync"
	"time"
)

// Timer implements reconnection with exponential backoff
type Timer struct {
	callback  func()
	timerCalc func(int) int
	timer     *time.Timer
	tries     int
	mu        sync.Mutex
}

// NewTimer creates a new timer with callback and calculation function
func NewTimer(callback func(), timerCalc func(int) int) *Timer {
	return &Timer{
		callback:  callback,
		timerCalc: timerCalc,
		tries:     0,
	}
}

// Reset resets the timer and tries counter
func (t *Timer) Reset() {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.tries = 0
	if t.timer != nil {
		t.timer.Stop()
		t.timer = nil
	}
}

// ScheduleTimeout schedules the next timeout using backoff calculation
func (t *Timer) ScheduleTimeout() {
	t.mu.Lock()
	defer t.mu.Unlock()

	// Stop existing timer if any
	if t.timer != nil {
		t.timer.Stop()
	}

	// Calculate next timeout duration
	timeout := t.timerCalc(t.tries + 1)
	t.tries++

	// Create new timer
	t.timer = time.AfterFunc(time.Duration(timeout)*time.Millisecond, func() {
		t.callback()
	})
}

// DefaultReconnectFunc returns the default reconnection calculation function
func DefaultReconnectFunc() func(int) int {
	return func(tries int) int {
		if tries-1 < len(ReconnectIntervals) {
			return ReconnectIntervals[tries-1]
		}
		return ReconnectFallback
	}
}
