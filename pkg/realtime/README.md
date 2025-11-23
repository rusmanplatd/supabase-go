# Supabase Realtime Client - JavaScript vs Golang Implementation

This document provides a comprehensive comparison between the JavaScript (`@supabase/realtime-js`) and Golang (`pkg/realtime`) implementations of the Supabase Realtime client.

## Table of Contents

- [Architecture Overview](#architecture-overview)
- [Quick Start](#quick-start)
- [Core Features](#core-features)
- [Connection Management](#connection-management)
- [Channel Operations](#channel-operations)
- [Broadcast](#broadcast)
- [Presence](#presence)
- [Postgres Change Data Capture (CDC)](#postgres-change-data-capture-cdc)
- [Event Handling](#event-handling)
- [Type Safety & Error Handling](#type-safety--error-handling)
- [Key Differences](#key-differences)
- [Feature Parity Matrix](#feature-parity-matrix)

## Architecture Overview

### JavaScript (TypeScript)

```typescript
import { RealtimeClient } from '@supabase/realtime-js';

export class RealtimeClient {
  constructor(endPoint: string, options: RealtimeClientOptions) {
    // Initialize WebSocket client
  }
}
```

**Characteristics:**

- Class-based architecture
- Promise-based async/await API
- Browser and Node.js compatible
- Built on Phoenix Channels protocol
- Automatic reconnection with exponential backoff
- Native WebSocket support

### Golang

```go
type Client struct {
    url                 string
    httpEndpoint        string
    apiKey              string
    httpClient          *http.Client
    headers             map[string]string
    
    conn                *websocket.Conn
    channels            map[string]*Channel
    stateChangeCallbacks map[string]StateCallback
    
    reconnectTimer      *ReconnectTimer
    heartbeatTimer      *time.Timer
    sendBuffer          []RealtimeMessage
    
    mu                  sync.RWMutex
}
```

**Characteristics:**

- Struct-based composition pattern
- Synchronous API with explicit error returns
- Thread-safe channel management using mutexes
- Gorilla WebSocket for WS connections
- Manual reconnection handling
- Built-in heartbeat monitoring
- Concurrent-safe state management

## Quick Start

### Installation

#### JavaScript

```bash
npm install @supabase/realtime-js
```

#### Golang

```bash
go get github.com/yourusername/supabase-go/pkg/realtime
```

### Initialize Client

#### JavaScript

```javascript
import { RealtimeClient } from '@supabase/realtime-js'

const client = new RealtimeClient('wss://project.supabase.co/realtime/v1', {
  params: {
    apikey: 'your-anon-key',
  },
})
```

#### Golang

```go
import "github.com/yourusername/supabase-go/pkg/realtime"

client := realtime.NewClient("wss://project.supabase.co/realtime/v1", &realtime.ClientOptions{
    APIKey: "your-anon-key",
    Headers: map[string]string{
        "Authorization": "Bearer your-anon-key",
    },
})
```

## Core Features

### Three Primary Features

Both implementations support the following Supabase Realtime features:

1. **Broadcast**: Send ephemeral messages from client to clients with minimal latency
2. **Presence**: Track and synchronize shared state across clients using CRDTs
3. **Postgres CDC**: Listen for changes in PostgreSQL database and receive them in real-time

## Connection Management

### Connect to Server

#### JavaScript

```javascript
const client = new RealtimeClient(REALTIME_URL, {
  params: { apikey: API_KEY },
})

// Connection is established when first channel subscribes
```

#### Golang

```go
client := realtime.NewClient(REALTIME_URL, &realtime.ClientOptions{
    APIKey: API_KEY,
})

// Explicit connection
err := client.Connect()
if err != nil {
    log.Fatal(err)
}
defer client.Disconnect(realtime.WsCloseNormal, "closing")
```

### Connection State

#### JavaScript

```javascript
client.onOpen(() => console.log('Connected'))
client.onClose(() => console.log('Disconnected'))
client.onError((error) => console.error('Error:', error))
```

#### Golang

```go
client.OnOpen(func() {
    fmt.Println("Connected")
})

client.OnClose(func(event interface{}) {
    fmt.Println("Disconnected")
})

client.OnError(func(err error) {
    fmt.Printf("Error: %v\n", err)
})

// Check connection state
if client.IsConnected() {
    fmt.Println("Client is connected")
}
```

### Disconnect

#### JavaScript

```javascript
await client.disconnect()
```

#### Golang

```go
err := client.Disconnect(realtime.WsCloseNormal, "client disconnect")
if err != nil {
    log.Printf("Error disconnecting: %v", err)
}
```

## Channel Operations

### Create a Channel

#### JavaScript

```javascript
const channel = client.channel('room-1', {
  config: {
    broadcast: { self: true, ack: false },
    presence: { key: 'user-id' },
  },
})
```

#### Golang

```go
channel := client.Channel("room-1", &realtime.ChannelOptions{
    Config: realtime.ChannelConfig{
        Broadcast: &realtime.BroadcastConfig{
            Self: true,
            Ack:  false,
        },
        Presence: &realtime.PresenceConfig{
            Key:     "user-id",
            Enabled: true,
        },
    },
})
```

### Subscribe to Channel

#### JavaScript

```javascript
channel.subscribe((status, err) => {
  if (status === 'SUBSCRIBED') {
    console.log('Connected to channel!')
  }
  
  if (status === 'CHANNEL_ERROR') {
    console.log(`Error: ${err.message}`)
  }
  
  if (status === 'TIMED_OUT') {
    console.log('Connection timed out')
  }
  
  if (status === 'CLOSED') {
    console.log('Channel closed')
  }
})
```

#### Golang

```go
channel.Subscribe(func(state realtime.RealtimeSubscribeState, err error) {
    switch state {
    case realtime.SubscribeStateSubscribed:
        fmt.Println("Connected to channel!")
    case realtime.SubscribeStateChannelError:
        fmt.Printf("Error: %v\n", err)
    case realtime.SubscribeStateTimedOut:
        fmt.Println("Connection timed out")
    case realtime.SubscribeStateClosed:
        fmt.Println("Channel closed")
    }
}, realtime.DefaultTimeout)
```

### Unsubscribe from Channel

#### JavaScript

```javascript
await channel.unsubscribe()
```

#### Golang

```go
status, err := channel.Unsubscribe(realtime.DefaultTimeout)
if err != nil {
    log.Printf("Error unsubscribing: %v", err)
}
fmt.Printf("Unsubscribed with status: %s\n", status)
```

### Remove Channels

#### JavaScript

```javascript
// Remove single channel
client.removeChannel(channel)

// Remove all channels
client.removeAllChannels()
```

#### Golang

```go
// Remove single channel
status, err := client.RemoveChannel(channel)
if err != nil {
    log.Printf("Error removing channel: %v", err)
}

// Remove all channels
statuses, err := client.RemoveAllChannels()
if err != nil {
    log.Printf("Error removing all channels: %v", err)
}
```

### Get All Channels

#### JavaScript

```javascript
const channels = client.getChannels()
console.log('Active channels:', channels.length)
```

#### Golang

```go
channels := client.GetChannels()
fmt.Printf("Active channels: %d\n", len(channels))
```

## Broadcast

Send ephemeral messages between clients with minimal latency.

### Send Broadcast Message

#### JavaScript

```javascript
const channel = client.channel('broadcast-test', {
  config: { broadcast: { ack: false, self: false } },
})

channel.on('broadcast', { event: 'cursor-pos' }, (payload) => {
  console.log('Cursor position:', payload)
})

channel.subscribe(async (status) => {
  if (status === 'SUBSCRIBED') {
    await channel.send({
      type: 'broadcast',
      event: 'cursor-pos',
      payload: { x: 100, y: 200 },
    })
  }
})
```

#### Golang

```go
channel := client.Channel("broadcast-test", &realtime.ChannelOptions{
    Config: realtime.ChannelConfig{
        Broadcast: &realtime.BroadcastConfig{
            Ack:  false,
            Self: false,
        },
    },
})

// Listen for broadcast events
channel.On(realtime.ListenTypeBroadcast, map[string]string{
    "event": "cursor-pos",
}, func(payload interface{}) {
    fmt.Printf("Cursor position: %v\n", payload)
})

// Subscribe to channel
channel.Subscribe(func(state realtime.RealtimeSubscribeState, err error) {
    if state == realtime.SubscribeStateSubscribed {
        // Send broadcast message
        _, err := channel.Send(map[string]interface{}{
            "type":  "broadcast",
            "event": "cursor-pos",
            "payload": map[string]interface{}{
                "x": 100,
                "y": 200,
            },
        }, nil)
        if err != nil {
            log.Printf("Error sending: %v", err)
        }
    }
}, realtime.DefaultTimeout)
```

### HTTP Broadcast (REST API)

#### JavaScript

```javascript
// Not directly supported in JS client
// Use server-side implementation
```

#### Golang

```go
// Send broadcast via HTTP (useful for server-to-client messages)
err := channel.HttpSend("cursor-pos", map[string]interface{}{
    "x": 100,
    "y": 200,
}, nil)
if err != nil {
    log.Printf("Error sending HTTP broadcast: %v", err)
}
```

### Broadcast Replay

Replay messages sent earlier (only for private channels with database-triggered broadcasts).

#### JavaScript

```typescript
const twelveHours = 12 * 60 * 60 * 1000
const twelveHoursAgo = Date.now() - twelveHours

const channel = client.channel('main:room', {
  config: {
    private: true,
    broadcast: { replay: { since: twelveHoursAgo, limit: 10 } },
  },
})

channel.on('broadcast', { event: 'my_event' }, (payload) => {
  if (payload?.meta?.replayed) {
    console.log('Replayed message:', payload)
  } else {
    console.log('New message:', payload)
  }
})
```

#### Golang

```go
twelveHours := 12 * 60 * 60 * 1000
twelveHoursAgo := time.Now().UnixMilli() - int64(twelveHours)

channel := client.Channel("main:room", &realtime.ChannelOptions{
    Config: realtime.ChannelConfig{
        Private: true,
        Broadcast: &realtime.BroadcastConfig{
            Replay: &realtime.ReplayConfig{
                Since: int(twelveHoursAgo),
                Limit: 10,
            },
        },
    },
})

channel.On(realtime.ListenTypeBroadcast, map[string]string{
    "event": "my_event",
}, func(payload interface{}) {
    if meta, ok := payload.(map[string]interface{})["meta"]; ok {
        if metaMap, ok := meta.(map[string]interface{}); ok {
            if replayed, ok := metaMap["replayed"].(bool); ok && replayed {
                fmt.Println("Replayed message:", payload)
                return
            }
        }
    }
    fmt.Println("New message:", payload)
})
```

## Presence

Track and synchronize shared state across clients with Conflict-free Replicated Data Types (CRDTs).

### Track Presence

#### JavaScript

```javascript
const channel = client.channel('presence-test', {
  config: {
    presence: { key: 'user-id' },
  },
})

channel.on('presence', { event: 'sync' }, () => {
  const state = channel.presenceState()
  console.log('Online users:', state)
})

channel.on('presence', { event: 'join' }, ({ newPresences }) => {
  console.log('New users joined:', newPresences)
})

channel.on('presence', { event: 'leave' }, ({ leftPresences }) => {
  console.log('Users left:', leftPresences)
})

channel.subscribe(async (status) => {
  if (status === 'SUBSCRIBED') {
    await channel.track({
      user_id: 1,
      username: 'Alice',
      status: 'online',
    })
  }
})
```

#### Golang

```go
channel := client.Channel("presence-test", &realtime.ChannelOptions{
    Config: realtime.ChannelConfig{
        Presence: &realtime.PresenceConfig{
            Key:     "user-id",
            Enabled: true,
        },
    },
})

// Listen for presence sync
channel.On(realtime.ListenTypePresence, map[string]string{
    "event": string(realtime.PresenceSync),
}, func(payload interface{}) {
    state := channel.PresenceState()
    fmt.Printf("Online users: %v\n", state)
})

// Listen for presence join
channel.On(realtime.ListenTypePresence, map[string]string{
    "event": string(realtime.PresenceJoin),
}, func(payload interface{}) {
    fmt.Printf("New users joined: %v\n", payload)
})

// Listen for presence leave
channel.On(realtime.ListenTypePresence, map[string]string{
    "event": string(realtime.PresenceLeave),
}, func(payload interface{}) {
    fmt.Printf("Users left: %v\n", payload)
})

// Subscribe and track presence
channel.Subscribe(func(state realtime.RealtimeSubscribeState, err error) {
    if state == realtime.SubscribeStateSubscribed {
        _, err := channel.Track(map[string]interface{}{
            "user_id":  1,
            "username": "Alice",
            "status":   "online",
        }, nil)
        if err != nil {
            log.Printf("Error tracking: %v", err)
        }
    }
}, realtime.DefaultTimeout)
```

### Untrack Presence

#### JavaScript

```javascript
await channel.untrack()
```

#### Golang

```go
_, err := channel.Untrack(nil)
if err != nil {
    log.Printf("Error untracking: %v", err)
}
```

### Get Presence State

#### JavaScript

```javascript
const presenceState = channel.presenceState()
console.log('Current presence:', presenceState)
```

#### Golang

```go
presenceState := channel.PresenceState()
fmt.Printf("Current presence: %v\n", presenceState)
```

## Postgres Change Data Capture (CDC)

Listen to database changes in real-time.

### Listen to All Changes

#### JavaScript

```javascript
const channel = client.channel('db-changes')

channel.on('postgres_changes', { event: '*', schema: 'public' }, (payload) => {
  console.log('Database change:', payload)
})

channel.subscribe()
```

#### Golang

```go
channel := client.Channel("db-changes", &realtime.ChannelOptions{
    Config: realtime.ChannelConfig{
        PostgresChanges: []realtime.PostgresChangesConfig{
            {
                Event:  "*",
                Schema: "public",
            },
        },
    },
})

channel.On(realtime.ListenTypePostgresChanges, map[string]string{
    "event":  "*",
    "schema": "public",
}, func(payload interface{}) {
    fmt.Printf("Database change: %v\n", payload)
})

channel.Subscribe(nil, realtime.DefaultTimeout)
```

### Listen to Specific Events

#### JavaScript

```javascript
// Listen to INSERT events
channel.on(
  'postgres_changes',
  { event: 'INSERT', schema: 'public', table: 'messages' },
  (payload) => {
    console.log('New message inserted:', payload.new)
  }
)

// Listen to UPDATE events
channel.on(
  'postgres_changes',
  { event: 'UPDATE', schema: 'public', table: 'users' },
  (payload) => {
    console.log('User updated:', payload.old, '->', payload.new)
  }
)

// Listen to DELETE events
channel.on(
  'postgres_changes',
  { event: 'DELETE', schema: 'public', table: 'posts' },
  (payload) => {
    console.log('Post deleted:', payload.old)
  }
)
```

#### Golang

```go
// Listen to INSERT events
channel.On(realtime.ListenTypePostgresChanges, map[string]string{
    "event":  string(realtime.PostgresChangesInsert),
    "schema": "public",
    "table":  "messages",
}, func(payload interface{}) {
    data := payload.(map[string]interface{})
    fmt.Printf("New message inserted: %v\n", data["new"])
})

// Listen to UPDATE events
channel.On(realtime.ListenTypePostgresChanges, map[string]string{
    "event":  string(realtime.PostgresChangesUpdate),
    "schema": "public",
    "table":  "users",
}, func(payload interface{}) {
    data := payload.(map[string]interface{})
    fmt.Printf("User updated: %v -> %v\n", data["old"], data["new"])
})

// Listen to DELETE events
channel.On(realtime.ListenTypePostgresChanges, map[string]string{
    "event":  string(realtime.PostgresChangesDelete),
    "schema": "public",
    "table":  "posts",
}, func(payload interface{}) {
    data := payload.(map[string]interface{})
    fmt.Printf("Post deleted: %v\n", data["old"])
})
```

### Listen with Filters

#### JavaScript

```javascript
channel.on(
  'postgres_changes',
  { event: 'UPDATE', schema: 'public', table: 'users', filter: 'username=eq.Alice' },
  (payload) => {
    console.log('Alice updated:', payload)
  }
)
```

#### Golang

```go
channel := client.Channel("db-changes", &realtime.ChannelOptions{
    Config: realtime.ChannelConfig{
        PostgresChanges: []realtime.PostgresChangesConfig{
            {
                Event:  string(realtime.PostgresChangesUpdate),
                Schema: "public",
                Table:  "users",
                Filter: "username=eq.Alice",
            },
        },
    },
})

channel.On(realtime.ListenTypePostgresChanges, map[string]string{
    "event":  string(realtime.PostgresChangesUpdate),
    "schema": "public",
    "table":  "users",
    "filter": "username=eq.Alice",
}, func(payload interface{}) {
    fmt.Printf("Alice updated: %v\n", payload)
})
```

## Event Handling

### Heartbeat Monitoring

#### JavaScript

```javascript
// Internal heartbeat handling
// No direct API exposure
```

#### Golang

```go
// Monitor heartbeat status
client.OnHeartbeat(func(status realtime.HeartbeatStatus) {
    switch status {
    case realtime.HeartbeatOK:
        fmt.Println("Heartbeat OK")
    case realtime.HeartbeatTimeout:
        fmt.Println("Heartbeat timeout - connection may be unstable")
    case realtime.HeartbeatError:
        fmt.Println("Heartbeat error")
    }
})
```

### Authentication

#### JavaScript

```javascript
// Set access token
client.setAuth('new-access-token')
```

#### Golang

```go
// Set access token (triggers re-authentication on all channels)
err := client.SetAuth("new-access-token")
if err != nil {
    log.Printf("Error setting auth: %v", err)
}
```

### Custom Logging

#### JavaScript

```javascript
const client = new RealtimeClient(REALTIME_URL, {
  logger: (kind, msg, data) => {
    console.log(`[${kind}] ${msg}`, data)
  },
})
```

#### Golang

```go
client := realtime.NewClient(REALTIME_URL, &realtime.ClientOptions{
    Logger: func(kind, msg string, data interface{}) {
        fmt.Printf("[%s] %s: %v\n", kind, msg, data)
    },
    LogLevel: realtime.LogLevelInfo, // or LogLevelWarn, LogLevelError
})
```

## Type Safety & Error Handling

### JavaScript (TypeScript)

```typescript
import { RealtimeClient, RealtimeChannel, REALTIME_SUBSCRIBE_STATES } from '@supabase/realtime-js'

type Message = {
  id: string
  text: string
  user_id: number
}

const channel: RealtimeChannel = client.channel('messages')

channel.on<Message>('postgres_changes', { event: 'INSERT', schema: 'public', table: 'messages' }, (payload) => {
  const newMessage: Message = payload.new
  console.log('New message:', newMessage.text)
})
```

### Golang

```go
type Message struct {
    ID     string `json:"id"`
    Text   string `json:"text"`
    UserID int    `json:"user_id"`
}

channel := client.Channel("messages", nil)

channel.On(realtime.ListenTypePostgresChanges, map[string]string{
    "event":  string(realtime.PostgresChangesInsert),
    "schema": "public",
    "table":  "messages",
}, func(payload interface{}) {
    data := payload.(map[string]interface{})
    newData := data["new"].(map[string]interface{})
    
    // Parse into struct
    var msg Message
    jsonData, _ := json.Marshal(newData)
    json.Unmarshal(jsonData, &msg)
    
    fmt.Printf("New message: %s\n", msg.Text)
})
```

### Error Types

#### JavaScript

```javascript
channel.subscribe((status, err) => {
  if (err) {
    console.error('Subscription error:', err.message)
  }
})
```

#### Golang

```go
// RealtimeError type
type RealtimeError struct {
    Message string `json:"message"`
    Code    string `json:"code,omitempty"`
}

func (e *RealtimeError) Error() string {
    if e.Code != "" {
        return e.Code + ": " + e.Message
    }
    return e.Message
}

// Error handling
_, err := channel.Subscribe(nil, realtime.DefaultTimeout)
if err != nil {
    if realtimeErr, ok := err.(*realtime.RealtimeError); ok {
        fmt.Printf("Realtime error [%s]: %s\n", realtimeErr.Code, realtimeErr.Message)
    } else {
        fmt.Printf("Error: %v\n", err)
    }
}
```

## Key Differences

### 1. **Connection Model**

| Feature | JavaScript | Golang |
|---------|-----------|--------|
| Connection Initiation | Lazy (on first subscribe) | Explicit (`Connect()`) |
| Reconnection | Automatic | Manual or via timer |
| Heartbeat | Automatic | Explicit monitoring available |

### 2. **Concurrency**

| Feature | JavaScript | Golang |
|---------|-----------|--------|
| Thread Safety | Single-threaded (event loop) | Mutex-protected concurrent access |
| Callbacks | Async callbacks | Synchronous callbacks with goroutines |
| State Management | Internal promise chains | Explicit mutexes and channels |

### 3. **API Style**

| Feature | JavaScript | Golang |
|---------|-----------|--------|
| Error Handling | Promises/callbacks | Explicit error returns |
| Async Operations | `async/await` | Goroutines + channels |
| Type Safety | TypeScript generics | Interface{} + type assertions |

### 4. **Channel Lifecycle**

| Operation | JavaScript | Golang |
|-----------|-----------|--------|
| Create | `client.channel(name, opts)` | `client.Channel(name, opts)` |
| Subscribe | `channel.subscribe(callback)` | `channel.Subscribe(callback, timeout)` |
| Unsubscribe | `channel.unsubscribe()` | `channel.Unsubscribe(timeout)` |
| Remove | `client.removeChannel(ch)` | `client.RemoveChannel(ch)` |

### 5. **Presence Implementation**

| Feature | JavaScript | Golang |
|---------|-----------|--------|
| CRDT Sync | Built-in | Custom implementation |
| State Clone | Automatic | Manual deep copy |
| Diff Handling | Internal | Exposed via callbacks |

## Feature Parity Matrix

| Feature | JavaScript | Golang | Notes |
|---------|-----------|--------|-------|
| **Connection Management** | | | |
| WebSocket Connection | ✅ | ✅ | Both use WS protocol |
| Automatic Reconnection | ✅ | ⚠️ | Go requires manual setup |
| Connection State Callbacks | ✅ | ✅ | Full parity |
| Heartbeat Monitoring | ✅ | ✅ | Go exposes more control |
| Custom Headers | ✅ | ✅ | Full parity |
| Access Token Management | ✅ | ✅ | Full parity |
| **Channel Operations** | | | |
| Create Channel | ✅ | ✅ | Full parity |
| Subscribe/Unsubscribe | ✅ | ✅ | Full parity |
| Remove Channel | ✅ | ✅ | Full parity |
| Get All Channels | ✅ | ✅ | Full parity |
| Private Channels | ✅ | ✅ | Full parity |
| Channel States | ✅ | ✅ | Full parity |
| **Broadcast** | | | |
| Send Broadcast | ✅ | ✅ | Full parity |
| Receive Broadcast | ✅ | ✅ | Full parity |
| Acknowledgment (`ack`) | ✅ | ✅ | Full parity |
| Self Broadcast | ✅ | ✅ | Full parity |
| Broadcast Replay | ✅ | ✅ | Full parity |
| HTTP Broadcast | ❌ | ✅ | Go-specific feature |
| **Presence** | | | |
| Track Presence | ✅ | ✅ | Full parity |
| Untrack Presence | ✅ | ✅ | Full parity |
| Presence State | ✅ | ✅ | Full parity |
| Join Events | ✅ | ✅ | Full parity |
| Leave Events | ✅ | ✅ | Full parity |
| Sync Events | ✅ | ✅ | Full parity |
| CRDT State Sync | ✅ | ✅ | Full parity |
| **Postgres CDC** | | | |
| Listen to Changes | ✅ | ✅ | Full parity |
| INSERT Events | ✅ | ✅ | Full parity |
| UPDATE Events | ✅ | ✅ | Full parity |
| DELETE Events | ✅ | ✅ | Full parity |
| Wildcard Events (`*`) | ✅ | ✅ | Full parity |
| Table Filtering | ✅ | ✅ | Full parity |
| Column Filtering | ✅ | ✅ | Full parity |
| Schema Selection | ✅ | ✅ | Full parity |
| **Event System** | | | |
| Event Callbacks | ✅ | ✅ | Full parity |
| Multiple Event Handlers | ✅ | ✅ | Full parity |
| Event Filtering | ✅ | ✅ | Full parity |
| Custom Events | ✅ | ✅ | Full parity |
| System Events | ✅ | ✅ | Full parity |
| **Configuration** | | | |
| Custom Timeout | ✅ | ✅ | Full parity |
| Heartbeat Interval | ✅ | ✅ | Full parity |
| Custom Logger | ✅ | ✅ | Full parity |
| Log Levels | ✅ | ✅ | Full parity |
| Custom Encoder/Decoder | ✅ | ✅ | Full parity |
| Protocol Version | ✅ | ✅ | Supports v1.0.0, v2.0.0 |
| **Advanced Features** | | | |
| Message Buffering | ✅ | ✅ | Full parity |
| Push Retry Logic | ✅ | ✅ | Full parity |
| Timer Management | ✅ | ✅ | Full parity |
| Worker Threads | ✅ | ✅ | Different approaches |

### Legend
- ✅ Fully Implemented
- ⚠️ Partially Implemented / Different Implementation
- ❌ Not Implemented

## Credits

This package draws heavily from:
- [phoenix-js](https://github.com/phoenixframework/phoenix/tree/master/assets/js/phoenix) - Phoenix Framework JavaScript client
- [@supabase/realtime-js](https://github.com/supabase/supabase-js/tree/master/packages/core/realtime-js) - Supabase JavaScript Realtime client

## License

MIT
