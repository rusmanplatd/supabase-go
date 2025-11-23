# Supabase Realtime Client for Go

A comprehensive Go client for Supabase Realtime, providing WebSocket-based real-time functionality including broadcast messaging, presence tracking, and PostgreSQL change listening.

## Features

✅ **Full Feature Parity** with `supabase-js` realtime client
✅ **WebSocket Connection** with automatic reconnection and exponential backoff
✅ **Channel Management** with proper lifecycle handling
✅ **Broadcast Messaging** with optional acknowledgment
✅ **Presence Tracking** for online users
✅ **PostgreSQL Changes** listening (INSERT, UPDATE, DELETE)
✅ **HTTP Fallback** for broadcast messages when WebSocket unavailable
✅ **State Callbacks** for connection events
✅ **Custom Serialization** support
✅ **Configurable Logging**
✅ **Thread-Safe** operations

## Installation

```bash
go get github.com/rusmanplatd/supabase-go/pkg/realtime
```

## Quick Start

```go
package main

import (
	"log"
	"github.com/rusmanplatd/supabase-go/pkg/realtime"
)

func main() {
	// Create client
	client := realtime.NewClient("https://your-project.supabase.co/realtime/v1", &realtime.ClientOptions{
		APIKey: "your-anon-key",
		Params: map[string]string{
			"apikey": "your-anon-key",
		},
	})

	// Connect
	client.Connect()

	// Create and subscribe to a channel
	channel := client.Channel("my-channel", nil)
	channel.Subscribe(func(status realtime.RealtimeSubscribeState, err error) {
		if status == realtime.SubscribeStateSubscribed {
			log.Println("Connected!")
		}
	}, 0)

	// Listen for messages
	channel.On(realtime.ListenTypeBroadcast, map[string]string{"event": "test"}, func(payload interface{}) {
		log.Printf("Received: %+v", payload)
	})

	// Send a message
	channel.Send(map[string]interface{}{
		"type":  "broadcast",
		"event": "test",
		"payload": map[string]interface{}{"message": "Hello!"},
	}, nil)
}
```

## Core Concepts

### Client

The `Client` manages the WebSocket connection to Supabase Realtime.

```go
client := realtime.NewClient(endpointURL, &realtime.ClientOptions{
	APIKey:              "your-key",
	HeartbeatIntervalMs: 25000,
	Timeout:             10000,
	Logger: func(kind, msg string, data interface{}) {
		log.Printf("[%s] %s: %v", kind, msg, data)
	},
})
```

**Options:**
- `APIKey` - Your Supabase API key
- `HeartbeatIntervalMs` - Interval for heartbeat messages (default: 25000ms)
- `Timeout` - Default timeout for operations (default: 10000ms)
- `VSN` - Protocol version (default: "1.0.0")
- `Logger` - Custom logging function
- `LogLevel` - Log level ("info", "warn", "error")
- `ReconnectAfterMs` - Custom reconnection backoff function
- `AccessToken` - Function to retrieve access token for auth

### Channels

Channels are the basic building block for real-time communication.

```go
channel := client.Channel("topic-name", &realtime.ChannelOptions{
	Config: realtime.ChannelConfig{
		Broadcast: &realtime.BroadcastConfig{
			Self: true,  // Receive own messages
			Ack:  false, // Request acknowledgment
		},
		Presence: &realtime.PresenceConfig{
			Key: "user-123",
		},
	},
})
```

## Use Cases

### 1. Broadcast Messaging

Send and receive messages across connected clients.

```go
// Configure channel for broadcast
channel := client.Channel("chat-room", &realtime.ChannelOptions{
	Config: realtime.ChannelConfig{
		Broadcast: &realtime.BroadcastConfig{
			Self: true,
			Ack:  true,
		},
	},
})

// Subscribe
channel.Subscribe(nil, 0)

// Listen for messages
channel.On(realtime.ListenTypeBroadcast, map[string]string{"event": "message"}, func(payload interface{}) {
	log.Printf("New message: %+v", payload)
})

// Send message
channel.Send(map[string]interface{}{
	"type":  "broadcast",
	"event": "message",
	"payload": map[string]interface{}{
		"user": "Alice",
		"text": "Hello!",
	},
}, nil)

// HTTP fallback (when WebSocket unavailable)
channel.HttpSend("message", map[string]interface{}{
	"user": "Bob",
	"text": "Hi via HTTP!",
}, nil)
```

### 2. PostgreSQL Changes

Listen to database changes in real-time.

```go
channel := client.Channel("db-changes", &realtime.ChannelOptions{
	Config: realtime.ChannelConfig{
		PostgresChanges: []realtime.PostgresChangesConfig{
			{
				Event:  "*",      // All events
				Schema: "public",
				Table:  "messages",
				Filter: "user_id=eq.123", // Optional filter
			},
		},
	},
})

// Listen for INSERT
channel.On(realtime.ListenTypePostgresChanges, map[string]string{
	"event":  "INSERT",
	"schema": "public",
	"table":  "messages",
}, func(payload interface{}) {
	log.Println("New row inserted:", payload)
})

// Listen for UPDATE
channel.On(realtime.ListenTypePostgresChanges, map[string]string{
	"event":  "UPDATE",
	"schema": "public",
	"table":  "messages",
}, func(payload interface{}) {
	log.Println("Row updated:", payload)
})

// Listen for DELETE
channel.On(realtime.ListenTypePostgresChanges, map[string]string{
	"event":  "DELETE",
	"schema": "public",
	"table":  "messages",
}, func(payload interface{}) {
	log.Println("Row deleted:", payload)
})
```

### 3. Presence Tracking

Track online users and their status.

```go
channel := client.Channel("online-users", &realtime.ChannelOptions{
	Config: realtime.ChannelConfig{
		Presence: &realtime.PresenceConfig{
			Key: "user-123", // Unique user identifier
		},
	},
})

channel.Subscribe(func(status realtime.RealtimeSubscribeState, err error) {
	if status == realtime.SubscribeStateSubscribed {
		// Track presence
		channel.Track(map[string]interface{}{
			"username": "Alice",
			"status":   "active",
		}, nil)
	}
}, 0)

// Listen for users joining
channel.On(realtime.ListenTypePresence, map[string]string{"event": "join"}, func(payload interface{}) {
	log.Println("User joined:", payload)
})

// Listen for users leaving
channel.On(realtime.ListenTypePresence, map[string]string{"event": "leave"}, func(payload interface{}) {
	log.Println("User left:", payload)
})

// Listen for presence sync
channel.On(realtime.ListenTypePresence, map[string]string{"event": "sync"}, func(payload interface{}) {
	state := channel.PresenceState()
	log.Printf("%d users online", len(state))
})

// Stop tracking
channel.Untrack(nil)
```

## Connection Management

### State Callbacks

Monitor connection state changes:

```go
client.OnOpen(func() {
	log.Println("Connected!")
})

client.OnClose(func(event interface{}) {
	log.Println("Disconnected")
})

client.OnError(func(err error) {
	log.Printf("Error: %v", err)
})

client.OnMessage(func(msg realtime.RealtimeMessage) {
	log.Printf("Message: %+v", msg)
})
```

### Heartbeat Monitoring

Track heartbeat health:

```go
client.OnHeartbeat(func(status realtime.HeartbeatStatus) {
	switch status {
	case realtime.HeartbeatSent:
		log.Println("Heartbeat sent")
	case realtime.HeartbeatOK:
		log.Println("Heartbeat OK")
	case realtime.HeartbeatTimeout:
		log.Println("Heartbeat timeout - reconnecting...")
	}
})
```

### Manual Reconnection Control

```go
// Check connection state
if client.IsConnected() {
	log.Println("Connected")
}

// Manual disconnect
client.Disconnect(0, "User logout")

// Reconnect
client.Connect()
```

## Advanced Features

### Custom Serialization

Provide custom encoder/decoder:

```go
client := realtime.NewClient(url, &realtime.ClientOptions{
	Encode: func(msg interface{}, callback func([]byte)) error {
		// Custom encoding logic
		data := customEncode(msg)
		callback(data)
		return nil
	},
	Decode: func(data []byte, callback func(realtime.RealtimeMessage)) error {
		// Custom decoding logic
		msg := customDecode(data)
		callback(msg)
		return nil
	},
})
```

### Custom Reconnection Logic

```go
client := realtime.NewClient(url, &realtime.ClientOptions{
	ReconnectAfterMs: func(tries int) int {
		// Custom backoff: double the delay each time, max 30s
		delay := 1000 * (1 << uint(tries-1))
		if delay > 30000 {
			delay = 30000
		}
		return delay
	},
})
```

### Authentication

```go
// Static token
client.SetAuth("your-jwt-token")

// Dynamic token (refreshed on each heartbeat)
client := realtime.NewClient(url, &realtime.ClientOptions{
	AccessToken: func() (string, error) {
		token, err := getLatestToken()
		return token, err
	},
})
```

## API Reference

### Client Methods

| Method | Description |
|--------|-------------|
| `Connect()` | Establish WebSocket connection |
| `Disconnect(code, reason)` | Close connection |
| `Channel(topic, options)` | Create/get a channel |
| `GetChannels()` | Get all channels |
| `RemoveChannel(channel)` | Remove a channel |
| `RemoveAllChannels()` | Remove all channels |
| `SetAuth(token)` | Set auth token |
| `IsConnected()` | Check if connected |
| `ConnectionState()` | Get connection state |
| `OnOpen(callback)` | Register open callback |
| `OnClose(callback)` | Register close callback |
| `OnError(callback)` | Register error callback |
| `OnMessage(callback)` | Register message callback |
| `OnHeartbeat(callback)` | Register heartbeat callback |

### Channel Methods

| Method | Description |
|--------|-------------|
| `Subscribe(callback, timeout)` | Subscribe to channel |
| `Unsubscribe(timeout)` | Unsubscribe from channel |
| `On(type, filter, callback)` | Register event handler |
| `Send(args, opts)` | Send message via WebSocket |
| `HttpSend(event, payload, opts)` | Send via HTTP API |
| `Track(payload, opts)` | Track presence |
| `Untrack(opts)` | Stop tracking presence |
| `PresenceState()` | Get current presence state |
| `UpdateJoinPayload(payload)` | Update join payload |
| `Teardown()` | Cleanup channel |

## Examples

See the [examples directory](../../examples/realtime/) for complete examples:

- `basic.go` - Basic channel subscription and messaging
- `postgres_changes.go` - Listen to database changes
- `broadcast.go` - Broadcast messaging with acknowledgment
- `presence.go` - Track online users

## Comparison with supabase-js

This Go implementation maintains 1:1 semantic mapping with the JavaScript client while following Go idioms:

| Feature | JavaScript | Go | Status |
|---------|-----------|-----|---------|
| Connection | `connect()` | `Connect()` | ✅ |
| Channel creation | `channel(topic, params)` | `Channel(topic, options)` | ✅ |
| Subscribe | `subscribe(callback)` | `Subscribe(callback, timeout)` | ✅ |
| Broadcast | `send({type: 'broadcast'})` | `Send(map[string]interface{}{...})` | ✅ |
| Presence | `track(state)` | `Track(payload, opts)` | ✅ |
| Postgres changes | Event filters | PostgresChangesConfig | ✅ |
| Reconnection | Automatic | Automatic with backoff | ✅ |
| HTTP fallback | Automatic | `HttpSend()` explicit | ✅ |
| Heartbeat | Automatic | Automatic with callbacks | ✅ |

## Contributing

Contributions are welcome! Please ensure:
- Code follows Go idioms and conventions
- Tests are included for new features
- Documentation is updated
- Examples demonstrate new functionality

## License

MIT License - see LICENSE file for details.
