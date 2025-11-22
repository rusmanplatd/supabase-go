package postgrest

import (
	"net/http"
)

// ClientOptions holds configuration for the PostgREST client
type ClientOptions struct {
	HTTPClient *http.Client
	Headers    map[string]string
	Schema     string
}

// RpcOptions contains options for RPC calls
type RpcOptions struct {
	Head  bool
	Get   bool
	Count string // "exact", "planned", "estimated"
}

// SelectOptions contains options for select queries
type SelectOptions struct {
	Head  bool
	Count string // "exact", "planned", "estimated"
}

// InsertOptions contains options for insert operations
type InsertOptions struct {
	Returning     string // "minimal", "representation"
	Count         string // "exact", "planned", "estimated"
	OnConflict    string
	DefaultToNull bool
}

// UpdateOptions contains options for update operations
type UpdateOptions struct {
	Returning string // "minimal", "representation"
	Count     string // "exact", "planned", "estimated"
}

// UpsertOptions contains options for upsert operations
type UpsertOptions struct {
	OnConflict       string
	Returning        string // "minimal", "representation"
	Count            string // "exact", "planned", "estimated"
	IgnoreDuplicates bool
	DefaultToNull    bool
}

// DeleteOptions contains options for delete operations
type DeleteOptions struct {
	Returning string // "minimal", "representation"
	Count     string // "exact", "planned", "estimated"
}

// OrderOptions contains options for ordering
type OrderOptions struct {
	Ascending    bool
	NullsFirst   bool
	ForeignTable string
}

// PostgrestResponse represents a PostgREST response
type PostgrestResponse struct {
	Data       interface{}     `json:"data"`
	Error      *PostgrestError `json:"error,omitempty"`
	Count      *int            `json:"count,omitempty"`
	StatusCode int             `json:"status_code"`
}

// PostgrestSingleResponse represents a single row response
type PostgrestSingleResponse struct {
	Data       interface{}     `json:"data"`
	Error      *PostgrestError `json:"error,omitempty"`
	StatusCode int             `json:"status_code"`
}

// PostgrestError represents a PostgREST error
type PostgrestError struct {
	Message    string `json:"message"`
	Details    string `json:"details,omitempty"`
	Hint       string `json:"hint,omitempty"`
	Code       string `json:"code,omitempty"`
	StatusCode int    `json:"status_code,omitempty"`
}

func (e *PostgrestError) Error() string {
	if e.Details != "" {
		return e.Message + ": " + e.Details
	}
	return e.Message
}

// TextSearchOptions contains options for full-text search
type TextSearchOptions struct {
	Type   string // "plain", "phrase", "websearch"
	Config string // "english", etc.
}
