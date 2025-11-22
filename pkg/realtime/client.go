package realtime

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Client is the realtime WebSocket client
type Client struct {
	url                 string
	apiKey              string
	httpClient          *http.Client
	headers             map[string]string
	heartbeatIntervalMs int
	timeout             int

	conn    *websocket.Conn
	connMu  sync.RWMutex
	state   ConnectionState
	stateMu sync.RWMutex

	channels  map[string]*Channel
	channelMu sync.RWMutex

	refCounter int
	refMu      sync.Mutex

	accessToken string
	tokenMu     sync.RWMutex

	stopChan chan struct{}
	doneChan chan struct{}
}

// NewClient creates a new realtime client
func NewClient(baseURL string, options *ClientOptions) *Client {
	if options == nil {
		options = &ClientOptions{
			HTTPClient:          &http.Client{Timeout: 30 * time.Second},
			Headers:             make(map[string]string),
			HeartbeatIntervalMs: 30000,
			Timeout:             10000,
		}
	}

	if options.HTTPClient == nil {
		options.HTTPClient = &http.Client{Timeout: 30 * time.Second}
	}

	// Convert HTTP(S) URL to WS(S)
	wsURL := baseURL
	wsURL = replaceProtocol(wsURL, "http", "ws")
	wsURL = replaceProtocol(wsURL, "https", "wss")

	return &Client{
		url:                 wsURL,
		apiKey:              options.APIKey,
		httpClient:          options.HTTPClient,
		headers:             options.Headers,
		heartbeatIntervalMs: options.HeartbeatIntervalMs,
		timeout:             options.Timeout,
		channels:            make(map[string]*Channel),
		state:               ConnectionStateClosed,
		stopChan:            make(chan struct{}),
		doneChan:            make(chan struct{}),
	}
}

func replaceProtocol(urlStr, old, new string) string {
	if len(urlStr) >= len(old) && urlStr[:len(old)] == old {
		return new + urlStr[len(old):]
	}
	return urlStr
}

// Connect establishes the WebSocket connection
func (c *Client) Connect() error {
	c.stateMu.Lock()
	if c.state == ConnectionStateOpen || c.state == ConnectionStateConnecting {
		c.stateMu.Unlock()
		return nil
	}
	c.state = ConnectionStateConnecting
	c.stateMu.Unlock()

	// Build WebSocket URL with parameters
	u, parseErr := url.Parse(c.url + "/websocket")
	if parseErr != nil {
		return parseErr
	}

	q := u.Query()
	q.Set("apikey", c.apiKey)
	q.Set("vsn", "1.0.0")
	u.RawQuery = q.Encode()

	// Create WebSocket connection
	header := http.Header{}
	for k, v := range c.headers {
		header.Set(k, v)
	}

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), header)
	if err != nil {
		c.stateMu.Lock()
		c.state = ConnectionStateClosed
		c.stateMu.Unlock()
		return err
	}

	c.connMu.Lock()
	c.conn = conn
	c.connMu.Unlock()

	c.stateMu.Lock()
	c.state = ConnectionStateOpen
	c.stateMu.Unlock()

	// Start message handler
	go c.handleMessages()

	// Start heartbeat
	go c.heartbeat()

	return nil
}

// Disconnect closes the WebSocket connection
func (c *Client) Disconnect(code int, reason string) error {
	c.stateMu.Lock()
	if c.state == ConnectionStateClosed || c.state == ConnectionStateClosing {
		c.stateMu.Unlock()
		return nil
	}
	c.state = ConnectionStateClosing
	c.stateMu.Unlock()

	// Signal goroutines to stop
	close(c.stopChan)

	c.connMu.Lock()
	if c.conn != nil {
		if code == 0 {
			code = websocket.CloseNormalClosure
		}
		_ = c.conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(code, reason))
		c.conn.Close()
		c.conn = nil
	}
	c.connMu.Unlock()

	c.stateMu.Lock()
	c.state = ConnectionStateClosed
	c.stateMu.Unlock()

	// Wait for goroutines to finish
	<-c.doneChan

	return nil
}

// Channel creates or returns an existing channel
func (c *Client) Channel(name string, options *ChannelOptions) *Channel {
	c.channelMu.Lock()
	defer c.channelMu.Unlock()

	if ch, exists := c.channels[name]; exists {
		return ch
	}

	if options == nil {
		options = &ChannelOptions{}
	}

	ch := &Channel{
		client:   c,
		topic:    name,
		config:   options.Config,
		state:    ChannelStateClosed,
		bindings: make(map[string][]func(interface{})),
	}

	c.channels[name] = ch
	return ch
}

// GetChannels returns all channels
func (c *Client) GetChannels() []*Channel {
	c.channelMu.RLock()
	defer c.channelMu.RUnlock()

	channels := make([]*Channel, 0, len(c.channels))
	for _, ch := range c.channels {
		channels = append(channels, ch)
	}
	return channels
}

// RemoveChannel removes a channel
func (c *Client) RemoveChannel(channel *Channel) error {
	if err := channel.Unsubscribe(); err != nil {
		return err
	}

	c.channelMu.Lock()
	delete(c.channels, channel.topic)
	c.channelMu.Unlock()

	return nil
}

// RemoveAllChannels removes all channels
func (c *Client) RemoveAllChannels() error {
	c.channelMu.RLock()
	channels := make([]*Channel, 0, len(c.channels))
	for _, ch := range c.channels {
		channels = append(channels, ch)
	}
	c.channelMu.RUnlock()

	for _, ch := range channels {
		if err := c.RemoveChannel(ch); err != nil {
			return err
		}
	}

	return nil
}

// SetAuth sets the access token
func (c *Client) SetAuth(token string) {
	c.tokenMu.Lock()
	c.accessToken = token
	c.tokenMu.Unlock()

	// Send access token to server
	c.sendMessage(RealtimeMessage{
		Topic:   "phoenix",
		Event:   "access_token",
		Payload: map[string]interface{}{"access_token": token},
		Ref:     c.makeRef(),
	})
}

// ConnectionState returns the current connection state
func (c *Client) ConnectionState() ConnectionState {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.state
}

func (c *Client) makeRef() string {
	c.refMu.Lock()
	defer c.refMu.Unlock()
	c.refCounter++
	return fmt.Sprintf("%d", c.refCounter)
}

func (c *Client) sendMessage(msg RealtimeMessage) error {
	c.connMu.RLock()
	conn := c.conn
	c.connMu.RUnlock()

	if conn == nil {
		return fmt.Errorf("not connected")
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	return conn.WriteMessage(websocket.TextMessage, data)
}

func (c *Client) handleMessages() {
	defer close(c.doneChan)

	for {
		select {
		case <-c.stopChan:
			return
		default:
			c.connMu.RLock()
			conn := c.conn
			c.connMu.RUnlock()

			if conn == nil {
				return
			}

			_, message, err := conn.ReadMessage()
			if err != nil {
				// Connection closed or error
				return
			}

			var msg RealtimeMessage
			if err := json.Unmarshal(message, &msg); err != nil {
				continue
			}

			// Route message to appropriate channel
			c.channelMu.RLock()
			if ch, exists := c.channels[msg.Topic]; exists {
				ch.handleMessage(msg)
			}
			c.channelMu.RUnlock()
		}
	}
}

func (c *Client) heartbeat() {
	ticker := time.NewTicker(time.Duration(c.heartbeatIntervalMs) * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-c.stopChan:
			return
		case <-ticker.C:
			c.sendMessage(RealtimeMessage{
				Topic:   "phoenix",
				Event:   "heartbeat",
				Payload: map[string]interface{}{},
				Ref:     c.makeRef(),
			})
		}
	}
}

// Channel represents a realtime channel
type Channel struct {
	client  *Client
	topic   string
	config  ChannelConfig
	state   ChannelState
	stateMu sync.RWMutex
	joinRef string

	bindings map[string][]func(interface{})
	bindMu   sync.RWMutex

	presence   PresenceState
	presenceMu sync.RWMutex
}

// Subscribe subscribes to the channel
func (ch *Channel) Subscribe(callback func(status string)) *Channel {
	ch.stateMu.Lock()
	if ch.state == ChannelStateJoined || ch.state == ChannelStateJoining {
		ch.stateMu.Unlock()
		return ch
	}
	ch.state = ChannelStateJoining
	ch.stateMu.Unlock()

	ch.joinRef = ch.client.makeRef()

	payload := map[string]interface{}{
		"config": ch.config,
	}

	err := ch.client.sendMessage(RealtimeMessage{
		Topic:   ch.topic,
		Event:   "phx_join",
		Payload: payload,
		Ref:     ch.joinRef,
		JoinRef: ch.joinRef,
	})

	if err != nil {
		ch.stateMu.Lock()
		ch.state = ChannelStateErrored
		ch.stateMu.Unlock()
		if callback != nil {
			callback("error")
		}
	} else {
		ch.stateMu.Lock()
		ch.state = ChannelStateJoined
		ch.stateMu.Unlock()
		if callback != nil {
			callback("joined")
		}
	}

	return ch
}

// Unsubscribe unsubscribes from the channel
func (ch *Channel) Unsubscribe() error {
	ch.stateMu.Lock()
	if ch.state == ChannelStateClosed || ch.state == ChannelStateLeaving {
		ch.stateMu.Unlock()
		return nil
	}
	ch.state = ChannelStateLeaving
	ch.stateMu.Unlock()

	err := ch.client.sendMessage(RealtimeMessage{
		Topic:   ch.topic,
		Event:   "phx_leave",
		Payload: map[string]interface{}{},
		Ref:     ch.client.makeRef(),
		JoinRef: ch.joinRef,
	})

	ch.stateMu.Lock()
	ch.state = ChannelStateClosed
	ch.stateMu.Unlock()

	return err
}

// On registers an event handler
func (ch *Channel) On(event string, filter map[string]string, callback func(payload interface{})) *Channel {
	ch.bindMu.Lock()
	defer ch.bindMu.Unlock()

	eventKey := event
	if filter != nil {
		// Create a unique key based on event and filter
		eventKey = fmt.Sprintf("%s:%v", event, filter)
	}

	ch.bindings[eventKey] = append(ch.bindings[eventKey], callback)
	return ch
}

// Send sends a message on the channel
func (ch *Channel) Send(event string, payload interface{}) error {
	return ch.client.sendMessage(RealtimeMessage{
		Topic:   ch.topic,
		Event:   event,
		Payload: map[string]interface{}{"payload": payload},
		Ref:     ch.client.makeRef(),
		JoinRef: ch.joinRef,
	})
}

// Track tracks presence
func (ch *Channel) Track(payload map[string]interface{}) error {
	return ch.Send("presence", map[string]interface{}{
		"type":    "track",
		"payload": payload,
	})
}

// Untrack untracks presence
func (ch *Channel) Untrack() error {
	return ch.Send("presence", map[string]interface{}{
		"type": "untrack",
	})
}

func (ch *Channel) handleMessage(msg RealtimeMessage) {
	ch.bindMu.RLock()
	defer ch.bindMu.RUnlock()

	// Handle presence events
	if msg.Event == "presence_state" || msg.Event == "presence_diff" {
		ch.handlePresence(msg)
	}

	// Trigger event handlers
	if handlers, exists := ch.bindings[msg.Event]; exists {
		for _, handler := range handlers {
			go handler(msg.Payload)
		}
	}

	// Also trigger wildcard handlers
	if handlers, exists := ch.bindings["*"]; exists {
		for _, handler := range handlers {
			go handler(msg.Payload)
		}
	}
}

func (ch *Channel) handlePresence(msg RealtimeMessage) {
	ch.presenceMu.Lock()
	defer ch.presenceMu.Unlock()

	if msg.Event == "presence_state" {
		// Initialize presence state
		if state, ok := msg.Payload["state"].(map[string]interface{}); ok {
			ch.presence = make(PresenceState)
			for key, value := range state {
				if metas, ok := value.([]interface{}); ok {
					presenceMetas := make([]PresenceMeta, 0, len(metas))
					for _, meta := range metas {
						if metaMap, ok := meta.(map[string]interface{}); ok {
							pm := PresenceMeta{}
							if phxRef, ok := metaMap["phx_ref"].(string); ok {
								pm.PhxRef = phxRef
							}
							if data, ok := metaMap["data"].(map[string]interface{}); ok {
								pm.Data = data
							}
							presenceMetas = append(presenceMetas, pm)
						}
					}
					ch.presence[key] = presenceMetas
				}
			}
		}
	} else if msg.Event == "presence_diff" {
		// Handle presence diff
		// This would update the presence state based on joins and leaves
		// Simplified implementation for now
	}
}
