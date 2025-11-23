package realtime

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Client is the realtime WebSocket client
type Client struct {
	url                 string
	httpEndpoint        string
	apiKey              string
	httpClient          *http.Client
	headers             map[string]string
	heartbeatIntervalMs int
	timeout             int
	vsn                 string
	logger              func(kind, msg string, data interface{})
	logLevel            LogLevel
	encoder             func(interface{}, func([]byte)) error
	decoder             func([]byte, func(RealtimeMessage)) error
	reconnectAfterMs    func(int) int
	params              map[string]string
	accessToken         func() (string, error)

	conn    *websocket.Conn
	connMu  sync.RWMutex
	state   ConnectionState
	stateMu sync.RWMutex

	channels  []*Channel
	channelMu sync.RWMutex

	refCounter int
	refMu      sync.Mutex

	accessTokenValue string
	tokenMu          sync.RWMutex

	pendingHeartbeatRef string
	heartbeatCallback   HeartbeatCallback
	heartbeatTimer      *time.Ticker
	heartbeatMu         sync.Mutex

	reconnectTimer      *Timer
	wasManualDisconnect bool
	authPromise         bool
	authPromiseMu       sync.Mutex

	sendBuffer   []func()
	sendBufferMu sync.Mutex

	stateChangeCallbacks struct {
		open    []StateCallback
		close   []CloseCallback
		error   []ErrorCallback
		message []MessageCallback
	}
	callbacksMu sync.RWMutex

	stopChan chan struct{}
	doneChan chan struct{}
}

// NewClient creates a new realtime client
func NewClient(endPoint string, options *ClientOptions) *Client {
	if options == nil {
		options = &ClientOptions{}
	}

	// Set defaults
	if options.HTTPClient == nil {
		options.HTTPClient = &http.Client{Timeout: 30 * time.Second}
	}
	if options.HeartbeatIntervalMs == 0 {
		options.HeartbeatIntervalMs = DefaultHeartbeat
	}
	if options.Timeout == 0 {
		options.Timeout = DefaultTimeout
	}
	if options.VSN == "" {
		options.VSN = DefaultVSN
	}
	if options.Headers == nil {
		options.Headers = make(map[string]string)
	}
	if options.Params == nil {
		options.Params = make(map[string]string)
	}
	if options.ReconnectAfterMs == nil {
		options.ReconnectAfterMs = DefaultReconnectFunc()
	}

	// Convert HTTP(S) URL to WS(S) for endPoint
	wsURL := endPoint + "/websocket"
	wsURL = strings.Replace(wsURL, "http://", "ws://", 1)
	wsURL = strings.Replace(wsURL, "https://", "wss://", 1)

	// Build HTTP endpoint
	httpEndpoint := strings.Replace(endPoint, "ws://", "http://", 1)
	httpEndpoint = strings.Replace(httpEndpoint, "wss://", "https://", 1)

	client := &Client{
		url:                 wsURL,
		httpEndpoint:        httpEndpoint,
		apiKey:              options.APIKey,
		httpClient:          options.HTTPClient,
		headers:             options.Headers,
		heartbeatIntervalMs: options.HeartbeatIntervalMs,
		timeout:             options.Timeout,
		vsn:                 options.VSN,
		logger:              options.Logger,
		logLevel:            options.LogLevel,
		encoder:             options.Encode,
		decoder:             options.Decode,
		reconnectAfterMs:    options.ReconnectAfterMs,
		params:              options.Params,
		accessToken:         options.AccessToken,
		channels:            make([]*Channel, 0),
		state:               ConnectionStateClosed,
		stopChan:            make(chan struct{}),
		doneChan:            make(chan struct{}),
		sendBuffer:          make([]func(), 0),
		heartbeatCallback:   func(status HeartbeatStatus) {},
	}

	// Initialize reconnection timer
	client.reconnectTimer = NewTimer(func() {
		if client.IsConnected() {
			return
		}
		client.Connect()
	}, client.reconnectAfterMs)

	return client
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

	// Call auth if token callback is set
	if c.accessToken != nil {
		c.performAuth("")
	}

	// Build WebSocket URL with parameters
	endpointURL := c.endpointURL()

	// Create WebSocket connection
	header := http.Header{}
	for k, v := range c.headers {
		header.Set(k, v)
	}

	conn, _, err := websocket.DefaultDialer.Dial(endpointURL, header)
	if err != nil {
		c.stateMu.Lock()
		c.state = ConnectionStateClosed
		c.stateMu.Unlock()
		return err
	}

	c.connMu.Lock()
	c.conn = conn
	c.conn.SetReadDeadline(time.Time{}) // No read deadline
	c.connMu.Unlock()

	c.stateMu.Lock()
	c.state = ConnectionStateOpen
	c.stateMu.Unlock()

	// Reset stop and done channels
	c.stopChan = make(chan struct{})
	c.doneChan = make(chan struct{})

	// Start message handler
	go c.handleMessages()

	// Start heartbeat
	c.startHeartbeat()

	// Trigger callbacks
	c.onConnOpen()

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
	c.wasManualDisconnect = true
	c.stateMu.Unlock()

	// Stop heartbeat
	c.stopHeartbeat()

	// Signal goroutines to stop
	close(c.stopChan)

	c.connMu.Lock()
	if c.conn != nil {
		if code == 0 {
			code = WsCloseNormal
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
func (c *Client) Channel(topic string, options *ChannelOptions) *Channel {
	realtimeTopic := "realtime:" + topic

	c.channelMu.Lock()
	defer c.channelMu.Unlock()

	// Check if channel already exists
	for _, ch := range c.channels {
		if ch.topic == realtimeTopic {
			return ch
		}
	}

	// Create new channel
	ch := NewChannel(realtimeTopic, options, c)
	c.channels = append(c.channels, ch)

	return ch
}

// GetChannels returns all channels
func (c *Client) GetChannels() []*Channel {
	c.channelMu.RLock()
	defer c.channelMu.RUnlock()

	channels := make([]*Channel, len(c.channels))
	copy(channels, c.channels)
	return channels
}

// RemoveChannel removes a channel
func (c *Client) RemoveChannel(channel *Channel) (string, error) {
	status, err := channel.Unsubscribe(channel.timeout)

	c.channelMu.Lock()
	for i, ch := range c.channels {
		if ch == channel {
			c.channels = append(c.channels[:i], c.channels[i+1:]...)
			break
		}
	}
	c.channelMu.Unlock()

	// Disconnect if no more channels
	if len(c.channels) == 0 {
		c.Disconnect(0, "")
	}

	return status, err
}

// RemoveAllChannels removes all channels
func (c *Client) RemoveAllChannels() ([]string, error) {
	c.channelMu.RLock()
	channels := make([]*Channel, len(c.channels))
	copy(channels, c.channels)
	c.channelMu.RUnlock()

	statuses := make([]string, 0, len(channels))
	for _, ch := range channels {
		status, _ := ch.Unsubscribe(ch.timeout)
		statuses = append(statuses, status)
	}

	c.channelMu.Lock()
	c.channels = make([]*Channel, 0)
	c.channelMu.Unlock()

	c.Disconnect(0, "")

	return statuses, nil
}

// SetAuth sets the access token
func (c *Client) SetAuth(token string) error {
	return c.performAuth(token)
}

// OnHeartbeat sets the heartbeat callback
func (c *Client) OnHeartbeat(callback HeartbeatCallback) {
	c.heartbeatMu.Lock()
	defer c.heartbeatMu.Unlock()
	c.heartbeatCallback = callback
}

// OnOpen registers a callback for connection open
func (c *Client) OnOpen(callback StateCallback) {
	c.callbacksMu.Lock()
	defer c.callbacksMu.Unlock()
	c.stateChangeCallbacks.open = append(c.stateChangeCallbacks.open, callback)
}

// OnClose registers a callback for connection close
func (c *Client) OnClose(callback CloseCallback) {
	c.callbacksMu.Lock()
	defer c.callbacksMu.Unlock()
	c.stateChangeCallbacks.close = append(c.stateChangeCallbacks.close, callback)
}

// OnError registers a callback for connection errors
func (c *Client) OnError(callback ErrorCallback) {
	c.callbacksMu.Lock()
	defer c.callbacksMu.Unlock()
	c.stateChangeCallbacks.error = append(c.stateChangeCallbacks.error, callback)
}

// OnMessage registers a callback for messages
func (c *Client) OnMessage(callback MessageCallback) {
	c.callbacksMu.Lock()
	defer c.callbacksMu.Unlock()
	c.stateChangeCallbacks.message = append(c.stateChangeCallbacks.message, callback)
}

// IsConnected returns true if the connection is open
func (c *Client) IsConnected() bool {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.state == ConnectionStateOpen
}

// IsConnecting returns true if the connection is connecting
func (c *Client) IsConnecting() bool {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.state == ConnectionStateConnecting
}

// IsDisconnecting returns true if the connection is disconnecting
func (c *Client) IsDisconnecting() bool {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.state == ConnectionStateClosing
}

// ConnectionState returns the current connection state
func (c *Client) ConnectionState() ConnectionState {
	c.stateMu.RLock()
	defer c.stateMu.RUnlock()
	return c.state
}

// Log logs a message
func (c *Client) Log(kind, msg string, data interface{}) {
	if c.logger != nil {
		c.logger(kind, msg, data)
	}
}

// Internal methods

func (c *Client) endpointURL() string {
	u, _ := url.Parse(c.url)
	q := u.Query()

	// Add API key
	if c.apiKey != "" {
		q.Set("apikey", c.apiKey)
	}

	// Add VSN
	q.Set("vsn", c.vsn)

	// Add custom params
	for k, v := range c.params {
		q.Set(k, v)
	}

	u.RawQuery = q.Encode()
	return u.String()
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

	var data []byte
	var err error

	if c.encoder != nil {
		c.encoder(msg, func(encoded []byte) {
			data = encoded
		})
	} else {
		data, err = json.Marshal(msg)
		if err != nil {
			return err
		}
	}

	return conn.WriteMessage(websocket.TextMessage, data)
}

func (c *Client) push(data RealtimeMessage) {
	callback := func() {
		if c.encoder != nil {
			c.encoder(data, func(result []byte) {
				c.connMu.RLock()
				if c.conn != nil {
					c.conn.WriteMessage(websocket.TextMessage, result)
				}
				c.connMu.RUnlock()
			})
		} else {
			c.sendMessage(data)
		}
	}

	c.Log("push", fmt.Sprintf("%s %s (%s)", data.Topic, data.Event, data.Ref), data.Payload)

	if c.IsConnected() {
		callback()
	} else {
		c.sendBufferMu.Lock()
		c.sendBuffer = append(c.sendBuffer, callback)
		c.sendBufferMu.Unlock()
	}
}

func (c *Client) flushSendBuffer() {
	c.sendBufferMu.Lock()
	buffer := c.sendBuffer
	c.sendBuffer = make([]func(), 0)
	c.sendBufferMu.Unlock()

	for _, callback := range buffer {
		callback()
	}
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
				c.onConnError(fmt.Errorf("read error: %w", err))
				c.onConnClose(nil)
				return
			}

			var msg RealtimeMessage
			if c.decoder != nil {
				c.decoder(message, func(decoded RealtimeMessage) {
					msg = decoded
				})
			} else {
				if err := json.Unmarshal(message, &msg); err != nil {
					continue
				}
			}

			c.onConnMessage(msg)
		}
	}
}

func (c *Client) onConnMessage(msg RealtimeMessage) {
	// Handle heartbeat responses
	if msg.Topic == "phoenix" && msg.Event == "phx_reply" {
		if payload, ok := msg.Payload["status"].(string); ok {
			if payload == "ok" {
				c.heartbeatCallback(HeartbeatOK)
			} else {
				c.heartbeatCallback(HeartbeatError)
			}
		}
	}

	// Clear pending heartbeat
	if msg.Ref != "" && msg.Ref == c.pendingHeartbeatRef {
		c.pendingHeartbeatRef = ""
	}

	// Log message
	refString := ""
	if msg.Ref != "" {
		refString = fmt.Sprintf("(%s)", msg.Ref)
	}
	status := ""
	if s, ok := msg.Payload["status"].(string); ok {
		status = s
	}
	c.Log("receive", fmt.Sprintf("%s %s %s %s", status, msg.Topic, msg.Event, refString), msg.Payload)

	// Route to channels
	c.channelMu.RLock()
	for _, ch := range c.channels {
		if ch.topic == msg.Topic {
			ch.trigger(msg.Event, msg.Payload)
		}
	}
	c.channelMu.RUnlock()

	// Trigger message callbacks
	c.triggerStateCallbacks("message", msg)
}

func (c *Client) startHeartbeat() {
	c.heartbeatMu.Lock()
	defer c.heartbeatMu.Unlock()

	if c.heartbeatTimer != nil {
		c.heartbeatTimer.Stop()
	}

	c.heartbeatTimer = time.NewTicker(time.Duration(c.heartbeatIntervalMs) * time.Millisecond)
	go func() {
		for {
			select {
			case <-c.stopChan:
				return
			case <-c.heartbeatTimer.C:
				c.sendHeartbeat()
			}
		}
	}()
}

func (c *Client) stopHeartbeat() {
	c.heartbeatMu.Lock()
	defer c.heartbeatMu.Unlock()

	if c.heartbeatTimer != nil {
		c.heartbeatTimer.Stop()
		c.heartbeatTimer = nil
	}
}

func (c *Client) sendHeartbeat() {
	if !c.IsConnected() {
		c.heartbeatCallback(HeartbeatDisconnected)
		return
	}

	// Check for heartbeat timeout
	if c.pendingHeartbeatRef != "" {
		c.pendingHeartbeatRef = ""
		c.Log("transport", "heartbeat timeout. Attempting to re-establish connection", nil)
		c.heartbeatCallback(HeartbeatTimeout)

		// Force reconnection
		c.wasManualDisconnect = false
		c.connMu.RLock()
		if c.conn != nil {
			c.conn.Close()
		}
		c.connMu.RUnlock()

		time.AfterFunc(time.Duration(HeartbeatTimeoutFB)*time.Millisecond, func() {
			if !c.IsConnected() {
				c.reconnectTimer.ScheduleTimeout()
			}
		})
		return
	}

	// Send heartbeat
	c.pendingHeartbeatRef = c.makeRef()
	c.push(RealtimeMessage{
		Topic:   "phoenix",
		Event:   "heartbeat",
		Payload: map[string]interface{}{},
		Ref:     c.pendingHeartbeatRef,
	})
	c.heartbeatCallback(HeartbeatSent)

	// Schedule auth refresh
	if c.accessToken != nil {
		go c.performAuth("")
	}
}

func (c *Client) onConnOpen() {
	c.Log("transport", fmt.Sprintf("connected to %s", c.endpointURL()), nil)

	// Flush send buffer
	c.flushSendBuffer()

	// Reset reconnect timer
	c.reconnectTimer.Reset()

	// Trigger open callbacks
	c.triggerStateCallbacks("open", nil)
}

func (c *Client) onConnClose(event interface{}) {
	c.Log("transport", "close", event)

	// Stop heartbeat
	c.stopHeartbeat()

	// Trigger channel errors
	c.channelMu.RLock()
	for _, ch := range c.channels {
		ch.trigger(string(ChannelEventError), nil)
	}
	c.channelMu.RUnlock()

	// Schedule reconnection if not manual disconnect
	if !c.wasManualDisconnect {
		c.reconnectTimer.ScheduleTimeout()
	}

	// Trigger close callbacks
	c.triggerStateCallbacks("close", event)
}

func (c *Client) onConnError(err error) {
	c.Log("transport", fmt.Sprintf("error: %v", err), nil)

	// Trigger channel errors
	c.channelMu.RLock()
	for _, ch := range c.channels {
		ch.trigger(string(ChannelEventError), nil)
	}
	c.channelMu.RUnlock()

	// Trigger error callbacks
	c.triggerStateCallbacks("error", err)
}

func (c *Client) triggerStateCallbacks(event string, data interface{}) {
	c.callbacksMu.RLock()
	defer c.callbacksMu.RUnlock()

	switch event {
	case "open":
		for _, cb := range c.stateChangeCallbacks.open {
			go cb()
		}
	case "close":
		for _, cb := range c.stateChangeCallbacks.close {
			go cb(data)
		}
	case "error":
		if err, ok := data.(error); ok {
			for _, cb := range c.stateChangeCallbacks.error {
				go cb(err)
			}
		}
	case "message":
		if msg, ok := data.(RealtimeMessage); ok {
			for _, cb := range c.stateChangeCallbacks.message {
				go cb(msg)
			}
		}
	}
}

func (c *Client) performAuth(token string) error {
	c.authPromiseMu.Lock()
	if c.authPromise {
		c.authPromiseMu.Unlock()
		return nil
	}
	c.authPromise = true
	c.authPromiseMu.Unlock()

	defer func() {
		c.authPromiseMu.Lock()
		c.authPromise = false
		c.authPromiseMu.Unlock()
	}()

	var tokenToSend string
	var err error

	if token != "" {
		tokenToSend = token
	} else if c.accessToken != nil {
		tokenToSend, err = c.accessToken()
		if err != nil {
			return err
		}
	} else {
		c.tokenMu.RLock()
		tokenToSend = c.accessTokenValue
		c.tokenMu.RUnlock()
	}

	c.tokenMu.Lock()
	if c.accessTokenValue != tokenToSend {
		c.accessTokenValue = tokenToSend

		// Update all channels
		c.channelMu.RLock()
		for _, ch := range c.channels {
			payload := map[string]interface{}{
				"access_token": tokenToSend,
			}
			if tokenToSend != "" {
				ch.UpdateJoinPayload(payload)
			}
		}
		c.channelMu.RUnlock()
	}
	c.tokenMu.Unlock()

	return nil
}

func (c *Client) remove(channel *Channel) {
	c.channelMu.Lock()
	defer c.channelMu.Unlock()

	for i, ch := range c.channels {
		if ch == channel {
			c.channels = append(c.channels[:i], c.channels[i+1:]...)
			break
		}
	}
}
