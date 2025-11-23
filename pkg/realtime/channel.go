package realtime

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// Channel represents a realtime channel
type Channel struct {
	client            *Client
	topic             string
	subTopic          string
	params            *ChannelOptions
	state             ChannelState
	stateMu           sync.RWMutex
	joinRef           string
	timeout           int
	bindings          map[string][]binding
	bindMu            sync.RWMutex
	joinPush          *Push
	rejoinTimer       *Timer
	pushBuffer        []*Push
	pushBufferMu      sync.Mutex
	presence          *RealtimePresence
	broadcastEndpoint string
	private           bool
	joinedOnce        bool
}

type binding struct {
	bindType string
	filter   map[string]string
	callback EventCallback
	id       string
}

// NewChannel creates a new realtime channel
func NewChannel(topic string, params *ChannelOptions, client *Client) *Channel {
	if params == nil {
		params = &ChannelOptions{
			Config: ChannelConfig{},
		}
	}

	// Set defaults
	if params.Config.Broadcast == nil {
		params.Config.Broadcast = &BroadcastConfig{
			Self: false,
			Ack:  false,
		}
	}
	if params.Config.Presence == nil {
		params.Config.Presence = &PresenceConfig{
			Key:     "",
			Enabled: false,
		}
	}

	// Extract subtopic (remove realtime: prefix if present)
	subTopic := topic
	if len(topic) > 9 && topic[:9] == "realtime:" {
		subTopic = topic[9:]
	}

	ch := &Channel{
		client:            client,
		topic:             topic,
		subTopic:          subTopic,
		params:            params,
		state:             ChannelStateClosed,
		timeout:           client.timeout,
		bindings:          make(map[string][]binding),
		pushBuffer:        make([]*Push, 0),
		private:           params.Config.Private,
		broadcastEndpoint: buildBroadcastEndpoint(client.httpEndpoint),
	}

	// Initialize join push
	ch.joinPush = NewPush(ch, string(ChannelEventJoin), ch.buildJoinPayload(), ch.timeout)

	// Set up join push handlers
	ch.joinPush.Receive("ok", func(response interface{}) {
		ch.stateMu.Lock()
		ch.state = ChannelStateJoined
		ch.stateMu.Unlock()

		ch.rejoinTimer.Reset()

		// Send all buffered messages
		ch.pushBufferMu.Lock()
		for _, push := range ch.pushBuffer {
			push.Send()
		}
		ch.pushBuffer = make([]*Push, 0)
		ch.pushBufferMu.Unlock()
	})

	ch.joinPush.Receive("error", func(response interface{}) {
		ch.stateMu.Lock()
		ch.state = ChannelStateErrored
		ch.stateMu.Unlock()

		if client.logger != nil {
			client.logger("channel", fmt.Sprintf("error %s", ch.topic), response)
		}

		ch.rejoinTimer.ScheduleTimeout()
	})

	ch.joinPush.Receive("timeout", func(response interface{}) {
		ch.stateMu.Lock()
		if ch.state != ChannelStateJoining {
			ch.stateMu.Unlock()
			return
		}
		ch.state = ChannelStateErrored
		ch.stateMu.Unlock()

		if client.logger != nil {
			client.logger("channel", fmt.Sprintf("timeout %s", ch.topic), ch.joinPush.timeout)
		}

		ch.rejoinTimer.ScheduleTimeout()
	})

	// Initialize rejoin timer
	reconnectFunc := client.reconnectAfterMs
	if reconnectFunc == nil {
		reconnectFunc = DefaultReconnectFunc()
	}
	ch.rejoinTimer = NewTimer(func() {
		if ch.isLeaving() || ch.isClosed() {
			return
		}
		ch.rejoin(ch.timeout)
	}, reconnectFunc)

	// Set up close handler
	ch.onClose(func(payload interface{}) {
		ch.rejoinTimer.Reset()
		if client.logger != nil {
			client.logger("channel", fmt.Sprintf("close %s %s", ch.topic, ch.joinRef), nil)
		}
		ch.stateMu.Lock()
		ch.state = ChannelStateClosed
		ch.stateMu.Unlock()
		client.remove(ch)
	})

	// Set up error handler
	ch.onError(func(reason interface{}) {
		if ch.isLeaving() || ch.isClosed() {
			return
		}
		if client.logger != nil {
			client.logger("channel", fmt.Sprintf("error %s", ch.topic), reason)
		}
		ch.stateMu.Lock()
		ch.state = ChannelStateErrored
		ch.stateMu.Unlock()
		ch.rejoinTimer.ScheduleTimeout()
	})

	// Set up reply handler
	ch.on(string(ChannelEventReply), map[string]string{}, func(payload interface{}) {
		//ch.trigger(ch.replyEventName(ref), payload)
	})

	// Initialize presence
	ch.presence = NewPresence(ch, nil)

	// Validate replay configuration
	if !ch.private && params.Config.Broadcast != nil && params.Config.Broadcast.Replay != nil {
		panic(fmt.Sprintf("tried to use replay on public channel '%s'. It must be a private channel.", ch.topic))
	}

	return ch
}

// Subscribe registers the client with the server
func (ch *Channel) Subscribe(callback SubscribeCallback, timeout int) *Channel {
	if timeout == 0 {
		timeout = ch.timeout
	}

	if !ch.client.IsConnected() {
		ch.client.Connect()
	}

	ch.stateMu.Lock()
	if ch.state == ChannelStateClosed {
		ch.stateMu.Unlock()

		// Build config for subscription
		postgresChanges := make([]PostgresChangesConfig, 0)
		if bindings, exists := ch.bindings[string(ListenTypePostgresChanges)]; exists {
			for _, b := range bindings {
				// Extract postgres changes config from filter
				if event, ok := b.filter["event"]; ok {
					pgConfig := PostgresChangesConfig{
						Event:  event,
						Schema: b.filter["schema"],
						Table:  b.filter["table"],
						Filter: b.filter["filter"],
					}
					postgresChanges = append(postgresChanges, pgConfig)
				}
			}
		}

		// Check if presence is enabled
		presenceEnabled := false
		if presenceBindings, exists := ch.bindings[string(ListenTypePresence)]; exists && len(presenceBindings) > 0 {
			presenceEnabled = true
		}
		if ch.params.Config.Presence != nil && ch.params.Config.Presence.Enabled {
			presenceEnabled = true
		}

		config := ChannelConfig{
			Broadcast:       ch.params.Config.Broadcast,
			Presence:        &PresenceConfig{Key: ch.params.Config.Presence.Key, Enabled: presenceEnabled},
			PostgresChanges: postgresChanges,
			Private:         ch.private,
		}

		// Update join payload with config
		payload := map[string]interface{}{
			"config": config,
		}
		if ch.client.accessTokenValue != "" {
			payload["access_token"] = ch.client.accessTokenValue
		}
		ch.joinPush.UpdatePayload(payload)

		// Set up handlers for this subscription
		if callback != nil {
			ch.onError(func(e interface{}) {
				var err error
				if e != nil {
					err = fmt.Errorf("%v", e)
				}
				callback(SubscribeStateChannelError, err)
			})

			ch.onClose(func(payload interface{}) {
				callback(SubscribeStateClosed, nil)
			})
		}

		ch.joinedOnce = true
		ch.rejoin(timeout)

		// Handle subscription response
		ch.joinPush.Receive("ok", func(response interface{}) {
			// Call setAuth to ensure fresh token
			if ch.client.accessToken != nil {
				ch.client.SetAuth("")
			}

			if callback != nil {
				callback(SubscribeStateSubscribed, nil)
			}
		})

		ch.joinPush.Receive("error", func(response interface{}) {
			ch.stateMu.Lock()
			ch.state = ChannelStateErrored
			ch.stateMu.Unlock()

			if callback != nil {
				err := fmt.Errorf("%v", response)
				callback(SubscribeStateChannelError, err)
			}
		})

		ch.joinPush.Receive("timeout", func(response interface{}) {
			if callback != nil {
				callback(SubscribeStateTimedOut, nil)
			}
		})
	} else {
		ch.stateMu.Unlock()
	}

	return ch
}

// Unsubscribe leaves the channel
func (ch *Channel) Unsubscribe(timeout int) (string, error) {
	if timeout == 0 {
		timeout = ch.timeout
	}

	ch.stateMu.Lock()
	ch.state = ChannelStateLeaving
	ch.stateMu.Unlock()

	ch.joinPush.Destroy()

	resultChan := make(chan string, 1)
	leavePush := NewPush(ch, string(ChannelEventLeave), map[string]interface{}{}, timeout)

	onClose := func() {
		if ch.client.logger != nil {
			ch.client.logger("channel", fmt.Sprintf("leave %s", ch.topic), nil)
		}
		ch.trigger(string(ChannelEventClose), "leave")
	}

	leavePush.Receive("ok", func(response interface{}) {
		onClose()
		resultChan <- "ok"
	})

	leavePush.Receive("timeout", func(response interface{}) {
		onClose()
		resultChan <- "timed out"
	})

	leavePush.Receive("error", func(response interface{}) {
		resultChan <- "error"
	})

	leavePush.Send()

	if !ch.canPush() {
		leavePush.trigger("ok", nil)
	}

	result := <-resultChan
	leavePush.Destroy()

	return result, nil
}

// On registers an event handler
func (ch *Channel) On(listenType RealtimeListenType, filter map[string]string, callback EventCallback) *Channel {
	// If subscribing to presence on joined channel, need to resubscribe
	ch.stateMu.RLock()
	state := ch.state
	ch.stateMu.RUnlock()

	if state == ChannelStateJoined && listenType == ListenTypePresence {
		if ch.client.logger != nil {
			ch.client.logger("channel", fmt.Sprintf("resubscribe to %s due to change in presence callbacks on joined channel", ch.topic), nil)
		}
		ch.Unsubscribe(ch.timeout)
		go func() {
			time.Sleep(100 * time.Millisecond)
			ch.Subscribe(nil, ch.timeout)
		}()
	}

	return ch.on(string(listenType), filter, callback)
}

// on is the internal event handler registration
func (ch *Channel) on(event string, filter map[string]string, callback EventCallback) *Channel {
	ch.bindMu.Lock()
	defer ch.bindMu.Unlock()

	b := binding{
		bindType: event,
		filter:   filter,
		callback: callback,
	}

	ch.bindings[event] = append(ch.bindings[event], b)
	return ch
}

// HttpSend sends a broadcast message via REST API
func (ch *Channel) HttpSend(event string, payload interface{}, opts map[string]interface{}) error {
	if payload == nil {
		return errors.New("payload is required for HttpSend()")
	}

	timeout := ch.timeout
	if opts != nil {
		if t, ok := opts["timeout"].(int); ok {
			timeout = t
		}
	}

	authorization := ""
	if ch.client.accessTokenValue != "" {
		authorization = "Bearer " + ch.client.accessTokenValue
	}

	reqBody := map[string]interface{}{
		"messages": []map[string]interface{}{
			{
				"topic":   ch.subTopic,
				"event":   event,
				"payload": payload,
				"private": ch.private,
			},
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", ch.broadcastEndpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", authorization)
	req.Header.Set("apikey", ch.client.apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := ch.client.httpClient
	if client == nil {
		client = &http.Client{Timeout: time.Duration(timeout) * time.Millisecond}
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 202 {
		return nil
	}

	bodyBytes, _ = io.ReadAll(resp.Body)
	return fmt.Errorf("http send failed: %s - %s", resp.Status, string(bodyBytes))
}

// Send sends a message on the channel
func (ch *Channel) Send(args map[string]interface{}, opts map[string]interface{}) (string, error) {
	msgType, _ := args["type"].(string)
	event, _ := args["event"].(string)
	payload := args["payload"]

	timeout := ch.timeout
	if opts != nil {
		if t, ok := opts["timeout"].(int); ok {
			timeout = t
		}
	}

	// If cannot push and it's broadcast, fall back to HTTP
	if !ch.canPush() && msgType == "broadcast" {
		fmt.Println("Realtime send() is automatically falling back to REST API. This behavior will be deprecated in the future. Please use HttpSend() explicitly for REST delivery.")

		err := ch.HttpSend(event, payload, opts)
		if err != nil {
			return "error", err
		}
		return "ok", nil
	}

	// Push via WebSocket
	resultChan := make(chan string, 1)
	push := ch.push(msgType, args, timeout)

	// If broadcast without ack, return immediately
	if msgType == "broadcast" && ch.params.Config.Broadcast != nil && !ch.params.Config.Broadcast.Ack {
		return "ok", nil
	}

	push.Receive("ok", func(response interface{}) {
		resultChan <- "ok"
	})

	push.Receive("error", func(response interface{}) {
		resultChan <- "error"
	})

	push.Receive("timeout", func(response interface{}) {
		resultChan <- "timed out"
	})

	result := <-resultChan
	return result, nil
}

// Track tracks presence
func (ch *Channel) Track(payload map[string]interface{}, opts map[string]interface{}) (string, error) {
	return ch.Send(map[string]interface{}{
		"type":    "presence",
		"event":   "track",
		"payload": payload,
	}, opts)
}

// Untrack untracks presence
func (ch *Channel) Untrack(opts map[string]interface{}) (string, error) {
	return ch.Send(map[string]interface{}{
		"type":  "presence",
		"event": "untrack",
	}, opts)
}

// PresenceState returns the current presence state
func (ch *Channel) PresenceState() PresenceState {
	if ch.presence == nil {
		return make(PresenceState)
	}
	ch.presence.mu.RLock()
	defer ch.presence.mu.RUnlock()
	return clonePresenceState(ch.presence.state)
}

// UpdateJoinPayload updates the join payload
func (ch *Channel) UpdateJoinPayload(payload map[string]interface{}) {
	ch.joinPush.UpdatePayload(payload)
}

// Teardown destroys and stops related timers
func (ch *Channel) Teardown() {
	ch.pushBufferMu.Lock()
	for _, push := range ch.pushBuffer {
		push.Destroy()
	}
	ch.pushBuffer = make([]*Push, 0)
	ch.pushBufferMu.Unlock()

	ch.rejoinTimer.Reset()
	ch.joinPush.Destroy()

	ch.stateMu.Lock()
	ch.state = ChannelStateClosed
	ch.stateMu.Unlock()

	ch.bindMu.Lock()
	ch.bindings = make(map[string][]binding)
	ch.bindMu.Unlock()
}

// Internal methods

func (ch *Channel) push(event string, payload map[string]interface{}, timeout int) *Push {
	if !ch.joinedOnce {
		panic(fmt.Sprintf("tried to push '%s' to '%s' before joining. Use channel.Subscribe() before pushing events", event, ch.topic))
	}

	push := NewPush(ch, event, payload, timeout)
	if ch.canPush() {
		push.Send()
	} else {
		ch.addToPushBuffer(push)
	}

	return push
}

func (ch *Channel) addToPushBuffer(push *Push) {
	ch.pushBufferMu.Lock()
	defer ch.pushBufferMu.Unlock()

	push.StartTimeout()
	ch.pushBuffer = append(ch.pushBuffer, push)

	if len(ch.pushBuffer) > MaxPushBufferSize {
		removed := ch.pushBuffer[0]
		ch.pushBuffer = ch.pushBuffer[1:]
		removed.Destroy()

		if ch.client.logger != nil {
			ch.client.logger("channel", fmt.Sprintf("discarded push due to buffer overflow: %s", removed.event), removed.payload)
		}
	}
}

func (ch *Channel) canPush() bool {
	ch.stateMu.RLock()
	defer ch.stateMu.RUnlock()
	return ch.client.IsConnected() && ch.state == ChannelStateJoined
}

func (ch *Channel) rejoin(timeout int) {
	if ch.isLeaving() {
		return
	}

	ch.stateMu.Lock()
	ch.state = ChannelStateJoining
	ch.stateMu.Unlock()

	ch.joinRef = ch.client.makeRef()
	ch.joinPush.Send()
}

func (ch *Channel) onClose(callback EventCallback) {
	ch.on(string(ChannelEventClose), map[string]string{}, callback)
}

func (ch *Channel) onError(callback EventCallback) {
	ch.on(string(ChannelEventError), map[string]string{}, callback)
}

func (ch *Channel) trigger(event string, payload interface{}) {
	ch.bindMu.RLock()
	defer ch.bindMu.RUnlock()

	if bindings, exists := ch.bindings[event]; exists {
		for _, b := range bindings {
			go b.callback(payload)
		}
	}
}

func (ch *Channel) isClosed() bool {
	ch.stateMu.RLock()
	defer ch.stateMu.RUnlock()
	return ch.state == ChannelStateClosed
}

func (ch *Channel) isErrored() bool {
	ch.stateMu.RLock()
	defer ch.stateMu.RUnlock()
	return ch.state == ChannelStateErrored
}

func (ch *Channel) isJoined() bool {
	ch.stateMu.RLock()
	defer ch.stateMu.RUnlock()
	return ch.state == ChannelStateJoined
}

func (ch *Channel) isJoining() bool {
	ch.stateMu.RLock()
	defer ch.stateMu.RUnlock()
	return ch.state == ChannelStateJoining
}

func (ch *Channel) isLeaving() bool {
	ch.stateMu.RLock()
	defer ch.stateMu.RUnlock()
	return ch.state == ChannelStateLeaving
}

func (ch *Channel) buildJoinPayload() map[string]interface{} {
	return map[string]interface{}{
		"config": ch.params.Config,
	}
}

func buildBroadcastEndpoint(httpEndpoint string) string {
	return httpEndpoint + "/api/broadcast"
}
