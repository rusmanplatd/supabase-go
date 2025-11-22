package storage

import (
	"net/http"
	"time"
)

// ClientOptions holds configuration for the storage client
type ClientOptions struct {
	HTTPClient *http.Client
	Headers    map[string]string
}

// Bucket represents a storage bucket
type Bucket struct {
	ID               string    `json:"id"`
	Name             string    `json:"name"`
	Owner            string    `json:"owner,omitempty"`
	Public           bool      `json:"public"`
	FileSizeLimit    *int64    `json:"file_size_limit,omitempty"`
	AllowedMimeTypes []string  `json:"allowed_mime_types,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// BucketOptions contains options for bucket operations
type BucketOptions struct {
	Public           bool     `json:"public"`
	FileSizeLimit    *int64   `json:"file_size_limit,omitempty"`
	AllowedMimeTypes []string `json:"allowed_mime_types,omitempty"`
}

// FileObject represents a file in storage
type FileObject struct {
	Name           string                 `json:"name"`
	ID             *string                `json:"id,omitempty"`
	UpdatedAt      *time.Time             `json:"updated_at,omitempty"`
	CreatedAt      *time.Time             `json:"created_at,omitempty"`
	LastAccessedAt *time.Time             `json:"last_accessed_at,omitempty"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
	Buckets        *Bucket                `json:"buckets,omitempty"`
}

// FileUploadResponse represents the response from file upload
type FileUploadResponse struct {
	Key  string `json:"Key"`
	Path string `json:"path,omitempty"`
	ID   string `json:"id,omitempty"`
}

// UploadOptions contains options for file upload
type UploadOptions struct {
	CacheControl string
	ContentType  string
	Upsert       bool
	Metadata     map[string]interface{}
}

// UpdateOptions contains options for file update
type UpdateOptions struct {
	CacheControl string
	ContentType  string
	Upsert       bool
}

// ListOptions contains options for listing files
type ListOptions struct {
	Limit  int
	Offset int
	SortBy *SortBy
	Search string
}

// SortBy specifies sorting options
type SortBy struct {
	Column string
	Order  string // "asc" or "desc"
}

// SignedURLOptions contains options for signed URLs
type SignedURLOptions struct {
	Download  bool
	Transform *TransformOptions
}

// TransformOptions contains image transformation options
type TransformOptions struct {
	Width   int
	Height  int
	Resize  string // "cover", "contain", "fill"
	Format  string // "origin", "webp", "avif"
	Quality int
}

// SignedURLResponse represents a signed URL response
type SignedURLResponse struct {
	SignedURL string        `json:"signedURL"`
	Path      string        `json:"path,omitempty"`
	Error     *StorageError `json:"error,omitempty"`
}

// PublicURLOptions contains options for public URLs
type PublicURLOptions struct {
	Download  bool
	Transform *TransformOptions
}

// PublicURLResponse represents a public URL response
type PublicURLResponse struct {
	PublicURL string `json:"publicURL"`
	Path      string `json:"path,omitempty"`
}

// StorageError represents a storage error
type StorageError struct {
	StatusCode int    `json:"statusCode,omitempty"`
	ErrorMsg   string `json:"error"`
	Message    string `json:"message"`
}

func (e *StorageError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.ErrorMsg
}
