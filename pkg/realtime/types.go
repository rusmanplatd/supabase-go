package realtime

import (
	"net/http"
)

// Constants
const (
	DefaultTimeout     = 10000 // milliseconds
	WsCloseNormal      = 1000
	MaxPushBufferSize  = 100
	DefaultVersion     = "realtime-go/1.0.0"
	VSN_1_0_0          = "1.0.0"
	VSN_2_0_0          = "2.0.0"
	DefaultVSN         = VSN_1_0_0
	DefaultHeartbeat   = 25000 // milliseconds
	ReconnectDelay     = 10
	HeartbeatTimeoutFB = 100 // milliseconds
	ReconnectFallback  = 10000
)

// ReconnectIntervals defines the backoff intervals for reconnection
var ReconnectIntervals = []int{1000, 2000, 5000, 10000}

// LogLevel represents logging level
type LogLevel string

const (
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
)

// HeartbeatStatus represents heartbeat status
type HeartbeatStatus string

const (
	HeartbeatSent         HeartbeatStatus = "sent"
	HeartbeatOK           HeartbeatStatus = "ok"
	HeartbeatError        HeartbeatStatus = "error"
	HeartbeatTimeout      HeartbeatStatus = "timeout"
	HeartbeatDisconnected HeartbeatStatus = "disconnected"
)

// RealtimeSubscribeState represents subscription state
type RealtimeSubscribeState string

const (
	SubscribeStateSubscribed   RealtimeSubscribeState = "SUBSCRIBED"
	SubscribeStateTimedOut     RealtimeSubscribeState = "TIMED_OUT"
	SubscribeStateClosed       RealtimeSubscribeState = "CLOSED"
	SubscribeStateChannelError RealtimeSubscribeState = "CHANNEL_ERROR"
)

// ChannelEvent represents channel lifecycle events
type ChannelEvent string

const (
	ChannelEventClose       ChannelEvent = "phx_close"
	ChannelEventError       ChannelEvent = "phx_error"
	ChannelEventJoin        ChannelEvent = "phx_join"
	ChannelEventReply       ChannelEvent = "phx_reply"
	ChannelEventLeave       ChannelEvent = "phx_leave"
	ChannelEventAccessToken ChannelEvent = "access_token"
)

// RealtimeListenType represents listen event types
type RealtimeListenType string

const (
	ListenTypeBroadcast       RealtimeListenType = "broadcast"
	ListenTypePresence        RealtimeListenType = "presence"
	ListenTypePostgresChanges RealtimeListenType = "postgres_changes"
	ListenTypeSystem          RealtimeListenType = "system"
)

// PostgresChangesListenEvent represents postgres change events
type PostgresChangesListenEvent string

const (
	PostgresChangesAll    PostgresChangesListenEvent = "*"
	PostgresChangesInsert PostgresChangesListenEvent = "INSERT"
	PostgresChangesUpdate PostgresChangesListenEvent = "UPDATE"
	PostgresChangesDelete PostgresChangesListenEvent = "DELETE"
)

// PresenceListenEvent represents presence events
type PresenceListenEvent string

const (
	PresenceSync  PresenceListenEvent = "sync"
	PresenceJoin  PresenceListenEvent = "join"
	PresenceLeave PresenceListenEvent = "leave"
)

// ClientOptions holds configuration for the realtime client
type ClientOptions struct {
	HTTPClient          *http.Client
	Headers             map[string]string
	APIKey              string
	HeartbeatIntervalMs int
	Timeout             int
	VSN                 string
	Logger              func(kind, msg string, data interface{})
	LogLevel            LogLevel
	Encode              func(interface{}, func([]byte)) error
	Decode              func([]byte, func(RealtimeMessage)) error
	ReconnectAfterMs    func(int) int
	Params              map[string]string
	AccessToken         func() (string, error)
	Worker              bool
	WorkerURL           string
}

// ChannelOptions contains options for creating a channel
type ChannelOptions struct {
	Config ChannelConfig
}

// ChannelConfig contains channel configuration
type ChannelConfig struct {
	Broadcast       *BroadcastConfig        `json:"broadcast,omitempty"`
	Presence        *PresenceConfig         `json:"presence,omitempty"`
	PostgresChanges []PostgresChangesConfig `json:"postgres_changes,omitempty"`
	Private         bool                    `json:"private,omitempty"`
}

// BroadcastConfig contains broadcast configuration
type BroadcastConfig struct {
	Self   bool          `json:"self"`
	Ack    bool          `json:"ack"`
	Replay *ReplayConfig `json:"replay,omitempty"`
}

// ReplayConfig contains replay configuration
type ReplayConfig struct {
	Since int `json:"since"`
	Limit int `json:"limit,omitempty"`
}

// PresenceConfig contains presence configuration
type PresenceConfig struct {
	Key     string `json:"key"`
	Enabled bool   `json:"enabled"`
}

// PostgresChangesConfig contains postgres changes configuration
type PostgresChangesConfig struct {
	ID     string `json:"id,omitempty"`
	Event  string `json:"event"` // "INSERT", "UPDATE", "DELETE", "*"
	Schema string `json:"schema"`
	Table  string `json:"table,omitempty"`
	Filter string `json:"filter,omitempty"`
}

// RealtimeMessage represents a realtime message
type RealtimeMessage struct {
	Topic   string                 `json:"topic"`
	Event   string                 `json:"event"`
	Payload map[string]interface{} `json:"payload"`
	Ref     string                 `json:"ref,omitempty"`
	JoinRef string                 `json:"join_ref,omitempty"`
}

// ChannelState represents the state of a channel
type ChannelState string

const (
	ChannelStateClosed  ChannelState = "closed"
	ChannelStateErrored ChannelState = "errored"
	ChannelStateJoined  ChannelState = "joined"
	ChannelStateJoining ChannelState = "joining"
	ChannelStateLeaving ChannelState = "leaving"
)

// ConnectionState represents the connection state
type ConnectionState string

const (
	ConnectionStateConnecting ConnectionState = "connecting"
	ConnectionStateOpen       ConnectionState = "open"
	ConnectionStateClosing    ConnectionState = "closing"
	ConnectionStateClosed     ConnectionState = "closed"
)

// SocketState represents WebSocket ready state
type SocketState int

const (
	SocketStateConnecting SocketState = 0
	SocketStateOpen       SocketState = 1
	SocketStateClosing    SocketState = 2
	SocketStateClosed     SocketState = 3
)

// PresenceState represents presence state
type PresenceState map[string][]Presence

// Presence represents a single presence entry
type Presence struct {
	PresenceRef string                 `json:"presence_ref"`
	Data        map[string]interface{} `json:"-"`
}

// RawPresenceState represents raw presence state from server
type RawPresenceState map[string]RawPresenceMetas

// RawPresenceMetas contains presence metas
type RawPresenceMetas struct {
	Metas []RawPresenceMeta `json:"metas"`
}

// RawPresenceMeta represents raw presence metadata
type RawPresenceMeta struct {
	PhxRef     string                 `json:"phx_ref"`
	PhxRefPrev string                 `json:"phx_ref_prev,omitempty"`
	Data       map[string]interface{} `json:"-"`
}

// PresenceDiff represents presence changes
type PresenceDiff struct {
	Joins  PresenceState `json:"joins"`
	Leaves PresenceState `json:"leaves"`
}

// RawPresenceDiff represents raw presence diff from server
type RawPresenceDiff struct {
	Joins  RawPresenceState `json:"joins"`
	Leaves RawPresenceState `json:"leaves"`
}

// PresenceJoinPayload represents join event payload
type PresenceJoinPayload struct {
	Event            PresenceListenEvent `json:"event"`
	Key              string              `json:"key"`
	CurrentPresences []Presence          `json:"current_presences"`
	NewPresences     []Presence          `json:"new_presences"`
}

// PresenceLeavePayload represents leave event payload
type PresenceLeavePayload struct {
	Event            PresenceListenEvent `json:"event"`
	Key              string              `json:"key"`
	CurrentPresences []Presence          `json:"current_presences"`
	LeftPresences    []Presence          `json:"left_presences"`
}

// PostgresChangePayload represents a postgres change payload
type PostgresChangePayload struct {
	Schema          string                 `json:"schema"`
	Table           string                 `json:"table"`
	CommitTimestamp string                 `json:"commit_timestamp"`
	EventType       string                 `json:"eventType"` // "INSERT", "UPDATE", "DELETE"
	New             map[string]interface{} `json:"new,omitempty"`
	Old             map[string]interface{} `json:"old,omitempty"`
	Errors          []string               `json:"errors,omitempty"`
}

// BroadcastPayload represents a broadcast message payload
type BroadcastPayload struct {
	Type    RealtimeListenType     `json:"type"`
	Event   string                 `json:"event"`
	Payload map[string]interface{} `json:"payload,omitempty"`
	Meta    *BroadcastMeta         `json:"meta,omitempty"`
}

// BroadcastMeta contains broadcast metadata
type BroadcastMeta struct {
	Replayed bool   `json:"replayed,omitempty"`
	ID       string `json:"id,omitempty"`
}

// RealtimeError represents a realtime error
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

// Callback function types
type (
	// StateCallback is called on connection state changes
	StateCallback func()

	// ErrorCallback is called on errors
	ErrorCallback func(error)

	// MessageCallback is called on messages
	MessageCallback func(RealtimeMessage)

	// CloseCallback is called on close
	CloseCallback func(interface{})

	// HeartbeatCallback is called on heartbeat events
	HeartbeatCallback func(HeartbeatStatus)

	// SubscribeCallback is called on subscription state changes
	SubscribeCallback func(RealtimeSubscribeState, error)

	// EventCallback is called on channel events
	EventCallback func(interface{})

	// PresenceOnJoinCallback is called when presence joins
	PresenceOnJoinCallback func(key string, currentPresences, newPresences []Presence)

	// PresenceOnLeaveCallback is called when presence leaves
	PresenceOnLeaveCallback func(key string, currentPresences, leftPresences []Presence)

	// PresenceOnSyncCallback is called when presence syncs
	PresenceOnSyncCallback func()
)
