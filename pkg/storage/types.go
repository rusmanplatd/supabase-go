package storage

import (
	"context"
	"net/http"
)

// BucketType represents the type of storage bucket
// - STANDARD: Regular file storage buckets
// - ANALYTICS: Iceberg table-based buckets for analytical workloads
type BucketType string

const (
	BucketTypeStandard  BucketType = "STANDARD"
	BucketTypeAnalytics BucketType = "ANALYTICS"
)

// ClientOptions holds configuration for the storage client
type ClientOptions struct {
	HTTPClient     *http.Client
	Headers        map[string]string
	UseNewHostname *bool
}

// Bucket represents a storage bucket
type Bucket struct {
	ID               string     `json:"id"`
	Type             BucketType `json:"type,omitempty"`
	Name             string     `json:"name"`
	Owner            string     `json:"owner"`
	FileSizeLimit    *int       `json:"file_size_limit,omitempty"`
	AllowedMimeTypes []string   `json:"allowed_mime_types,omitempty"`
	CreatedAt        string     `json:"created_at"`
	UpdatedAt        string     `json:"updated_at"`
	Public           bool       `json:"public"`
}

// ListBucketOptions contains options for listing buckets
type ListBucketOptions struct {
	Limit      *int    `json:"limit,omitempty"`
	Offset     *int    `json:"offset,omitempty"`
	SortColumn *string `json:"sortColumn,omitempty"` // "id", "name", "created_at", "updated_at"
	SortOrder  *string `json:"sortOrder,omitempty"`  // "asc", "desc"
	Search     *string `json:"search,omitempty"`
}

// AnalyticBucket represents an Analytics Bucket using Apache Iceberg table format
type AnalyticBucket struct {
	Name      string `json:"name"`
	Type      string `json:"type"`
	Format    string `json:"format"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// FileObject represents a file in storage
type FileObject struct {
	Name           string                 `json:"name"`
	BucketID       string                 `json:"bucket_id"`
	Owner          string                 `json:"owner"`
	ID             string                 `json:"id"`
	UpdatedAt      string                 `json:"updated_at"`
	CreatedAt      string                 `json:"created_at"`
	LastAccessedAt string                 `json:"last_accessed_at"` // deprecated
	Metadata       map[string]interface{} `json:"metadata"`
	Buckets        Bucket                 `json:"buckets"`
}

// FileObjectV2 represents detailed file metadata
type FileObjectV2 struct {
	ID             string                 `json:"id"`
	Version        string                 `json:"version"`
	Name           string                 `json:"name"`
	BucketID       string                 `json:"bucket_id"`
	UpdatedAt      string                 `json:"updated_at"`
	CreatedAt      string                 `json:"created_at"`
	LastAccessedAt string                 `json:"last_accessed_at"` // deprecated
	Size           *int                   `json:"size,omitempty"`
	CacheControl   *string                `json:"cache_control,omitempty"`
	ContentType    *string                `json:"content_type,omitempty"`
	ETag           *string                `json:"etag,omitempty"`
	LastModified   *string                `json:"last_modified,omitempty"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
}

// SortBy specifies sorting options
type SortBy struct {
	Column string `json:"column,omitempty"`
	Order  string `json:"order,omitempty"`
}

// FileOptions contains options for file upload/update
type FileOptions struct {
	// The number of seconds the asset is cached in the browser and in the Supabase CDN
	// This is set in the Cache-Control: max-age=<seconds> header. Defaults to 3600 seconds.
	CacheControl *string `json:"cacheControl,omitempty"`

	// The Content-Type header value
	ContentType *string `json:"contentType,omitempty"`

	// When upsert is set to true, the file is overwritten if it exists
	Upsert *bool `json:"upsert,omitempty"`

	// The duplex option enables or disables duplex streaming
	Duplex *string `json:"duplex,omitempty"`

	// Additional metadata to store with the file
	Metadata map[string]interface{} `json:"metadata,omitempty"`

	// Extra headers to add to the request
	Headers map[string]string `json:"headers,omitempty"`
}

// DestinationOptions contains options for move/copy operations
type DestinationOptions struct {
	DestinationBucket *string `json:"destinationBucket,omitempty"`
}

// SearchOptions contains options for listing files
type SearchOptions struct {
	// The number of files you want to be returned (default: 100)
	Limit *int `json:"limit,omitempty"`

	// The starting position
	Offset *int `json:"offset,omitempty"`

	// The column to sort by
	SortBy *SortBy `json:"sortBy,omitempty"`

	// The search string to filter files by
	Search *string `json:"search,omitempty"`
}

// SortByV2 specifies sorting for ListV2
type SortByV2 struct {
	Column string `json:"column"` // "name", "updated_at", "created_at"
	Order  string `json:"order"`  // "asc", "desc"
}

// SearchV2Options contains options for ListV2
type SearchV2Options struct {
	// The number of files you want to be returned (default: 1000)
	Limit *int `json:"limit,omitempty"`

	// The prefix search string to filter files by
	Prefix *string `json:"prefix,omitempty"`

	// The cursor used for pagination
	Cursor *string `json:"cursor,omitempty"`

	// Whether to emulate a hierarchical listing of objects using delimiters
	WithDelimiter *bool `json:"with_delimiter,omitempty"`

	// The column and order to sort by
	SortBy *SortByV2 `json:"sortBy,omitempty"`
}

// SearchV2Object represents a file object in ListV2 response
type SearchV2Object struct {
	ID             string                 `json:"id"`
	Key            string                 `json:"key"`
	Name           string                 `json:"name"`
	UpdatedAt      string                 `json:"updated_at"`
	CreatedAt      string                 `json:"created_at"`
	Metadata       map[string]interface{} `json:"metadata"`
	LastAccessedAt string                 `json:"last_accessed_at"` // deprecated
}

// SearchV2Folder represents a folder in ListV2 response
type SearchV2Folder struct {
	Key       string `json:"key"`
	Name      string `json:"name"`
	UpdatedAt string `json:"updated_at"`
	CreatedAt string `json:"created_at"`
}

// SearchV2Result represents the response from ListV2
type SearchV2Result struct {
	HasNext    bool             `json:"hasNext"`
	Folders    []SearchV2Folder `json:"folders"`
	Objects    []SearchV2Object `json:"objects"`
	NextCursor *string          `json:"nextCursor,omitempty"`
}

// FetchParameters contains parameters for fetch operations
type FetchParameters struct {
	// Pass in a context for cancellation
	Signal context.Context
}

// TransformOptions contains image transformation options
type TransformOptions struct {
	// The width of the image in pixels
	Width *int `json:"width,omitempty"`

	// The height of the image in pixels
	Height *int `json:"height,omitempty"`

	// The resize mode: "cover", "contain", or "fill"
	Resize *string `json:"resize,omitempty"`

	// Set the quality of the returned image (20-100, default: 80)
	Quality *int `json:"quality,omitempty"`

	// Specify the format of the image requested ("origin")
	Format *string `json:"format,omitempty"`
}

// FileUploadResponse represents the response from file upload
type FileUploadResponse struct {
	ID       string `json:"Id"`
	Key      string `json:"Key"`
	Path     string `json:"path,omitempty"`
	FullPath string `json:"fullPath,omitempty"`
}

// SignedURLResponse represents a signed URL response
type SignedURLResponse struct {
	SignedURL string  `json:"signedURL,omitempty"`
	SignedUrl string  `json:"signedUrl,omitempty"` // Alternative field name
	Path      *string `json:"path,omitempty"`
	Error     *string `json:"error,omitempty"`
}

// SignedUploadURLResponse represents the response from createSignedUploadUrl
type SignedUploadURLResponse struct {
	SignedURL string `json:"signedUrl"`
	Token     string `json:"token"`
	Path      string `json:"path"`
}

// PublicURLOptions contains options for public URLs
type PublicURLOptions struct {
	Download  interface{}       `json:"download,omitempty"` // bool or string
	Transform *TransformOptions `json:"transform,omitempty"`
}

// PublicURLResponse represents a public URL response
type PublicURLResponse struct {
	PublicURL string `json:"publicUrl"`
}

// UploadOptions contains options for file upload
type UploadOptions = FileOptions

// UpdateOptions contains options for file update
type UpdateOptions = FileOptions

// CreateSignedUploadUrlOptions contains options for creating a signed upload URL
type CreateSignedUploadUrlOptions struct {
	// If set to true, allows the file to be overwritten if it already exists
	Upsert bool `json:"upsert,omitempty"`
}

// DownloadOptions contains options for downloading files
type DownloadOptions struct {
	// Transform the asset before serving it to the client
	Transform *TransformOptions `json:"transform,omitempty"`
}

// CopyResponse represents the response from a copy operation
type CopyResponse struct {
	// The path of the copied file
	Path string `json:"path"`
}

// CreateSignedUrlOptions contains options for creating signed URLs
type CreateSignedUrlOptions struct {
	// Triggers the file as a download if set to true
	// Set this parameter as the name of the file if you want to trigger the download with a different filename
	Download interface{} `json:"download,omitempty"` // bool or string
	// Transform the asset before serving it to the client
	Transform *TransformOptions `json:"transform,omitempty"`
}

// StorageError represents a storage error
type StorageError struct {
	StatusCode int    `json:"statusCode,omitempty"`
	ErrorCode  string `json:"error"`
	Message    string `json:"message"`
}

func (e *StorageError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.ErrorCode
}
