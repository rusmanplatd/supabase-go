package realtime

import (
	"net/http"
	"time"
)

// ClientOptions holds configuration for the realtime client
type ClientOptions struct {
	HTTPClient          *http.Client
	Headers             map[string]string
	APIKey              string
	HeartbeatIntervalMs int
	Timeout             int
}

// ChannelOptions contains options for creating a channel
type ChannelOptions struct {
	Config ChannelConfig
}

// ChannelConfig contains channel configuration
type ChannelConfig struct {
	Broadcast       BroadcastConfig         `json:"broadcast,omitempty"`
	Presence        PresenceConfig          `json:"presence,omitempty"`
	PostgresChanges []PostgresChangesConfig `json:"postgres_changes,omitempty"`
}

// BroadcastConfig contains broadcast configuration
type BroadcastConfig struct {
	Self bool `json:"self"`
	Ack  bool `json:"ack"`
}

// PresenceConfig contains presence configuration
type PresenceConfig struct {
	Key string `json:"key"`
}

// PostgresChangesConfig contains postgres changes configuration
type PostgresChangesConfig struct {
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

// PresenceState represents presence state
type PresenceState map[string][]PresenceMeta

// PresenceMeta represents presence metadata
type PresenceMeta struct {
	PhxRef string                 `json:"phx_ref"`
	Data   map[string]interface{} `json:"data,omitempty"`
}

// PostgresChangePayload represents a postgres change payload
type PostgresChangePayload struct {
	Schema          string                 `json:"schema"`
	Table           string                 `json:"table"`
	CommitTimestamp time.Time              `json:"commit_timestamp"`
	EventType       string                 `json:"eventType"` // "INSERT", "UPDATE", "DELETE"
	New             map[string]interface{} `json:"new,omitempty"`
	Old             map[string]interface{} `json:"old,omitempty"`
	Errors          []string               `json:"errors,omitempty"`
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
