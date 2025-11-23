package realtime

import (
	"sync"
	"time"
)

// Push tracks individual message pushes and their acknowledgments
type Push struct {
	channel      *Channel
	event        string
	payload      map[string]interface{}
	timeout      int
	receivedResp bool
	timeoutTimer *time.Timer
	recHooks     map[string][]func(interface{})
	sent         bool
	mu           sync.RWMutex
}

// NewPush creates a new Push instance
func NewPush(channel *Channel, event string, payload map[string]interface{}, timeout int) *Push {
	return &Push{
		channel:  channel,
		event:    event,
		payload:  payload,
		timeout:  timeout,
		recHooks: make(map[string][]func(interface{})),
	}
}

// Receive registers a callback for a specific response status
func (p *Push) Receive(status string, callback func(interface{})) *Push {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.recHooks[status] = append(p.recHooks[status], callback)
	return p
}

// Send sends the push message
func (p *Push) Send() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.sent {
		return nil
	}

	ref := p.channel.client.makeRef()
	p.sent = true

	msg := RealtimeMessage{
		Topic:   p.channel.topic,
		Event:   p.event,
		Payload: p.payload,
		Ref:     ref,
		JoinRef: p.channel.joinRef,
	}

	// Start timeout timer
	if p.timeout > 0 {
		p.timeoutTimer = time.AfterFunc(time.Duration(p.timeout)*time.Millisecond, func() {
			p.trigger("timeout", nil)
		})
	}

	return p.channel.client.sendMessage(msg)
}

// UpdatePayload updates the payload for retry
func (p *Push) UpdatePayload(payload map[string]interface{}) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.payload = payload
}

// Destroy cleans up the push
func (p *Push) Destroy() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.timeoutTimer != nil {
		p.timeoutTimer.Stop()
		p.timeoutTimer = nil
	}
	p.recHooks = make(map[string][]func(interface{}))
}

// StartTimeout starts the timeout timer
func (p *Push) StartTimeout() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.timeout > 0 && p.timeoutTimer == nil {
		p.timeoutTimer = time.AfterFunc(time.Duration(p.timeout)*time.Millisecond, func() {
			p.trigger("timeout", nil)
		})
	}
}

// trigger executes callbacks for a specific status
func (p *Push) trigger(status string, response interface{}) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if callbacks, exists := p.recHooks[status]; exists {
		for _, callback := range callbacks {
			callback(response)
		}
	}

	p.receivedResp = true

	// Stop timeout timer if response received
	if p.timeoutTimer != nil {
		p.timeoutTimer.Stop()
	}
}
