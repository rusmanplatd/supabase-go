# Supabase Storage Client for Go

A comprehensive Go client for Supabase Storage with 1:1 API naming from [`supabase-js`](https://github.com/supabase/supabase-js).

## Features

### Bucket Operations

- ✅ List buckets with query options (limit, offset, sorting, search)
- ✅ Get bucket details
- ✅ Create bucket with options (public/private, file size limits, MIME type restrictions)
- ✅ Update bucket settings
- ✅ Empty bucket
- ✅ Delete bucket
- ✅ Bucket type support (STANDARD/ANALYTICS)

### Analytics Buckets (Alpha)

- ✅ Create analytics buckets using Apache Iceberg tables
- ✅ List analytics buckets with query options
- ✅ Delete analytics buckets
- ✅ Optimized for analytical queries and data processing

### File Operations

- ✅ Upload files with metadata and custom headers
- ✅ Update/replace files
- ✅ Download files with transformations
- ✅ List files with search and sorting
- ✅ List files V2 with cursor-based pagination
- ✅ Get file info (detailed metadata)
- ✅ Check file existence
- ✅ Move files (including cross-bucket)
- ✅ Copy files (including cross-bucket)
- ✅ Remove files (batch delete)

### Signed URLs

- ✅ Create signed URLs for downloads
- ✅ Create multiple signed URLs
- ✅ Create signed upload URLs
- ✅ Upload to signed URLs
- ✅ Get public URLs

### Image Transformations

- ✅ Resize images (width, height)
- ✅ Resize modes (cover, contain, fill)
- ✅ Quality control
- ✅ Format conversion

### Advanced Features

- ✅ File metadata support
- ✅ Custom headers
- ✅ Duplex streaming
- ✅ Context-based cancellation
- ✅ Error handling with `throwOnError` pattern

## Installation

```bash
go get github.com/rusmanplatd/supabase-go/pkg/storage
```

## Quick Start

```go
package main

import (
    "bytes"
    "fmt"
    "net/http"

    "github.com/rusmanplatd/supabase-go/pkg/storage"
)

func main() {
    // Create client
    client := storage.NewClient(
        "https://your-project.supabase.co/storage/v1",
        &storage.ClientOptions{
            HTTPClient: http.DefaultClient,
            Headers: map[string]string{
                "apikey":        "your-anon-key",
                "Authorization": "Bearer your-anon-key",
            },
        },
    )

    // List buckets
    buckets, err := client.ListBuckets(nil)
    if err != nil {
        panic(err)
    }

    // Upload file
    fileApi := client.From("my-bucket")
    content := []byte("Hello, Supabase!")
    contentType := "text/plain"

    resp, err := fileApi.Upload("path/to/file.txt", bytes.NewReader(content), &storage.FileOptions{
        ContentType: &contentType,
    })
    if err != nil {
        panic(err)
    }

    fmt.Printf("Uploaded: %s\n", resp.Path)
}
```

## API Reference

### Client

#### `NewClient(url, options) *Client`

Creates a new storage client.

```go
client := storage.NewClient(
    "https://your-project.supabase.co/storage/v1",
    &storage.ClientOptions{
        HTTPClient: http.DefaultClient,
        Headers: map[string]string{
            "apikey":        "your-key",
            "Authorization": "Bearer your-key",
        },
        UseNewHostname: boolPtr(true), // Optional: use new storage hostname
    },
)
```

#### `client.ThrowOnError() *Client`

Enable throwing errors instead of returning them (panic on error).

```go
client := storage.NewClient(url, headers, httpClient, nil).ThrowOnError()
```

#### `client.From(bucketId) *StorageFileApi`

Get a file API instance for a specific bucket.

```go
fileApi := client.From("avatars")
```

### Bucket Operations

#### `client.ListBuckets(options) ([]Bucket, error)`

List all buckets with optional query parameters.

```go
limit := 10
sortColumn := "created_at"
sortOrder := "desc"
search := "public"

buckets, err := client.ListBuckets(&storage.ListBucketOptions{
    Limit:      &limit,
    Offset:     nil,
    SortColumn: &sortColumn,
    SortOrder:  &sortOrder,
    Search:     &search,
})
```

#### `client.GetBucket(id) (*Bucket, error)`

Get details of a specific bucket.

```go
bucket, err := client.GetBucket("avatars")
```

#### `client.CreateBucket(id, options) (*CreateBucketResponse, error)`

Create a new bucket.

```go
fileSizeLimit := 1024 * 1024 * 10 // 10MB
bucketType := storage.BucketTypeStandard

result, err := client.CreateBucket("my-bucket", &storage.CreateBucketOptions{
    Public:        false,
    FileSizeLimit: &fileSizeLimit,
    AllowedMimeTypes: []string{"image/png", "image/jpeg"},
    Type:          &bucketType,
})
```

#### `client.UpdateBucket(id, options) (*MessageResponse, error)`

Update bucket settings.

```go
result, err := client.UpdateBucket("my-bucket", &storage.UpdateBucketOptions{
    Public:        true,
    FileSizeLimit: &fileSizeLimit,
})
```

#### `client.EmptyBucket(id) (*MessageResponse, error)`

Remove all files from a bucket.

```go
result, err := client.EmptyBucket("my-bucket")
```

#### `client.DeleteBucket(id) (*MessageResponse, error)`

Delete a bucket (must be empty first).

```go
result, err := client.DeleteBucket("my-bucket")
```

### Analytics Buckets (Alpha)

Analytics buckets use Apache Iceberg table format and are optimized for analytical queries and data processing.

> **Note**: This is an alpha feature and may not be available for all account types.

#### `client.Analytics() *StorageAnalyticsClient`

Get an analytics client for managing analytics buckets.

```go
analytics := client.Analytics()
```

#### `analytics.CreateBucket(name) (*AnalyticBucket, error)`

Create a new analytics bucket.

```go
bucket, err := analytics.CreateBucket("my-analytics-data")
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Created: %s (Type: %s, Format: %s)\n",
    bucket.Name, bucket.Type, bucket.Format)
```

Response:

```go
&AnalyticBucket{
    Name:      "my-analytics-data",
    Type:      "ANALYTICS",
    Format:    "iceberg",
    CreatedAt: "2024-05-22T22:26:05.100Z",
    UpdatedAt: "2024-05-22T22:26:05.100Z",
}
```

#### `analytics.ListBuckets(options) ([]AnalyticBucket, error)`

List all analytics buckets with optional query parameters.

```go
limit := 10
sortColumn := "created_at"
sortOrder := "desc"
search := "analytics"

buckets, err := analytics.ListBuckets(&storage.ListBucketOptions{
    Limit:      &limit,
    SortColumn: &sortColumn,
    SortOrder:  &sortOrder,
    Search:     &search,
})
```

#### `analytics.DeleteBucket(bucketName) (*MessageResponse, error)`

Delete an analytics bucket (must be empty first).

```go
result, err := analytics.DeleteBucket("my-analytics-data")
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Result: %s\n", result.Message)
```

#### `analytics.ThrowOnError() *StorageAnalyticsClient`

Enable panic on error instead of returning errors.

```go
analytics := client.Analytics().ThrowOnError()
bucket, _ := analytics.CreateBucket("my-bucket") // Will panic on error
```

### File Operations

#### `fileApi.Upload(path, fileBody, options) (*FileUploadResponse, error)`

Upload a file to the bucket.

```go
cacheControl := "3600"
contentType := "image/png"
upsert := false

metadata := map[string]interface{}{
    "author": "John Doe",
    "tags":   []string{"profile", "avatar"},
}

resp, err := fileApi.Upload("avatars/user1.png", fileReader, &storage.FileOptions{
    CacheControl: &cacheControl,
    ContentType:  &contentType,
    Upsert:       &upsert,
    Metadata:     metadata,
})
```

#### `fileApi.Update(path, fileBody, options) (*FileUploadResponse, error)`

Replace an existing file.

```go
upsert := true
resp, err := fileApi.Update("avatars/user1.png", fileReader, &storage.FileOptions{
    Upsert: &upsert,
})
```

#### `fileApi.Download(path, options) ([]byte, error)`

Download a file.

```go
// Simple download
data, err := fileApi.Download("avatars/user1.png", nil)

// Download with transformations
width := 100
height := 100
quality := 80

data, err := fileApi.Download("avatars/user1.png", &storage.DownloadOptions{
    Transform: &storage.TransformOptions{
        Width:   &width,
        Height:  &height,
        Quality: &quality,
    },
})
```

#### `fileApi.Info(path) (*FileObjectV2, error)`

Get detailed file metadata.

```go
info, err := fileApi.Info("avatars/user1.png")
fmt.Printf("Size: %d bytes\n", *info.Size)
fmt.Printf("Content-Type: %s\n", *info.ContentType)
```

#### `fileApi.Exists(path) (bool, error)`

Check if a file exists.

```go
exists, err := fileApi.Exists("avatars/user1.png")
```

#### `fileApi.List(path, options, parameters) ([]FileObject, error)`

List files in a directory.

```go
path := "avatars"
limit := 100
search := "user"

files, err := fileApi.List(&path, &storage.SearchOptions{
    Limit:  &limit,
    Search: &search,
    SortBy: &storage.SortBy{
        Column: "created_at",
        Order:  "desc",
    },
}, nil)
```

#### `fileApi.ListV2(options, parameters) (*SearchV2Result, error)`

List files with cursor-based pagination.

```go
prefix := "avatars"
limit := 1000
withDelimiter := true

result, err := fileApi.ListV2(&storage.SearchV2Options{
    Prefix:        &prefix,
    Limit:         &limit,
    WithDelimiter: &withDelimiter,
    SortBy: &storage.SortByV2{
        Column: "name",
        Order:  "asc",
    },
}, nil)

fmt.Printf("Objects: %d\n", len(result.Objects))
fmt.Printf("Folders: %d\n", len(result.Folders))
fmt.Printf("Has next: %v\n", result.HasNext)

if result.NextCursor != nil {
    // Fetch next page
    nextResult, err := fileApi.ListV2(&storage.SearchV2Options{
        Cursor: result.NextCursor,
    }, nil)
}
```

#### `fileApi.Move(fromPath, toPath, options) (*MessageResponse, error)`

Move a file.

```go
// Move within same bucket
result, err := fileApi.Move("old/path.png", "new/path.png", nil)

// Move to different bucket
destBucket := "other-bucket"
result, err := fileApi.Move("old/path.png", "new/path.png", &storage.DestinationOptions{
    DestinationBucket: &destBucket,
})
```

#### `fileApi.Copy(fromPath, toPath, options) (*CopyResponse, error)`

Copy a file.

```go
// Copy within same bucket
result, err := fileApi.Copy("original.png", "copy.png", nil)

// Copy to different bucket
destBucket := "other-bucket"
result, err := fileApi.Copy("original.png", "copy.png", &storage.DestinationOptions{
    DestinationBucket: &destBucket,
})
```

#### `fileApi.Remove(paths) ([]FileObject, error)`

Delete multiple files.

```go
removed, err := fileApi.Remove([]string{
    "avatars/user1.png",
    "avatars/user2.png",
})
```

### Signed URLs

#### `fileApi.CreateSignedUrl(path, expiresIn, options) (*SignedURLResponse, error)`

Create a signed URL for temporary access.

```go
// Simple signed URL (expires in 60 seconds)
signedURL, err := fileApi.CreateSignedUrl("private/file.pdf", 60, nil)

// Signed URL with download trigger
download := true
signedURL, err := fileApi.CreateSignedUrl("private/file.pdf", 60, &storage.CreateSignedUrlOptions{
    Download: download,
})

// Signed URL with transformations
width := 200
signedURL, err := fileApi.CreateSignedUrl("private/image.png", 60, &storage.CreateSignedUrlOptions{
    Transform: &storage.TransformOptions{
        Width: &width,
    },
})
```

#### `fileApi.CreateSignedUrls(paths, expiresIn, options) ([]SignedURLResponse, error)`

Create multiple signed URLs.

```go
urls, err := fileApi.CreateSignedUrls([]string{
    "file1.pdf",
    "file2.pdf",
}, 60, nil)

for _, url := range urls {
    if url.Path != nil {
        fmt.Printf("%s -> %s\n", *url.Path, url.SignedUrl)
    }
}
```

#### `fileApi.CreateSignedUploadUrl(path, options) (*SignedUploadURLResponse, error)`

Create a signed URL for uploading (valid for 2 hours).

```go
uploadURL, err := fileApi.CreateSignedUploadUrl("uploads/file.pdf", &storage.CreateSignedUploadUrlOptions{
    Upsert: true,
})

fmt.Printf("Upload URL: %s\n", uploadURL.SignedURL)
fmt.Printf("Token: %s\n", uploadURL.Token)
```

#### `fileApi.UploadToSignedUrl(path, token, fileBody, options) (*FileUploadResponse, error)`

Upload using a signed upload URL.

```go
resp, err := fileApi.UploadToSignedUrl(
    "uploads/file.pdf",
    uploadURL.Token,
    fileReader,
    &storage.FileOptions{
        ContentType: &contentType,
    },
)
```

#### `fileApi.GetPublicUrl(path, options) *PublicURLResponse`

Get the public URL for a file (for public buckets).

```go
// Simple public URL
publicURL := fileApi.GetPublicUrl("avatars/user1.png", nil)

// Public URL with transformations
width := 100
height := 100
publicURL := fileApi.GetPublicUrl("avatars/user1.png", &storage.PublicURLOptions{
    Transform: &storage.TransformOptions{
        Width:  &width,
        Height: &height,
    },
})

// Public URL with download trigger
download := "avatar.png" // Custom filename
publicURL := fileApi.GetPublicUrl("avatars/user1.png", &storage.PublicURLOptions{
    Download: download,
})
```

## Image Transformations

All transformation options work with `Download`, `CreateSignedUrl`, and `GetPublicUrl`:

```go
width := 300
height := 200
quality := 80
resize := "cover"
format := "origin"

transform := &storage.TransformOptions{
    Width:   &width,   // Resize width in pixels
    Height:  &height,  // Resize height in pixels
    Quality: &quality, // Quality 20-100 (default: 80)
    Resize:  &resize,  // "cover", "contain", or "fill"
    Format:  &format,  // "origin" to keep original format
}
```

### Resize Modes

- **`cover`** (default): Maintains aspect ratio while filling entire width and height
- **`contain`**: Maintains aspect ratio while fitting within width and height
- **`fill`**: Fills entire width and height (may stretch image)

## Error Handling

### Standard Error Handling

```go
result, err := client.GetBucket("my-bucket")
if err != nil {
    if storageErr, ok := err.(*storage.StorageError); ok {
        fmt.Printf("Status: %d\n", storageErr.StatusCode)
        fmt.Printf("Message: %s\n", storageErr.Message)
    }
    return err
}
```

### ThrowOnError Pattern

```go
defer func() {
    if r := recover(); r != nil {
        fmt.Printf("Caught error: %v\n", r)
    }
}()

client := storage.NewClient(url, headers, httpClient, nil).ThrowOnError()
bucket, _ := client.GetBucket("nonexistent") // Will panic instead of returning error
```

## Context and Cancellation

Use `FetchParameters` to pass context for cancellation:

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

files, err := fileApi.List(&path, nil, &storage.FetchParameters{
    Signal: ctx,
})
```

## Comparison with supabase-js

This Go implementation maintains 1:1 API naming with `supabase-js`:

| JavaScript                 | Go                         | Notes                           |
| -------------------------- | -------------------------- | ------------------------------- |
| `new StorageClient()`      | `storage.NewClient()`      | Constructor                     |
| `storage.from(bucket)`     | `client.From(bucket)`      | Get file API                    |
| `storage.analytics`        | `client.Analytics()`       | Get analytics client (alpha)    |
| `listBuckets()`            | `ListBuckets()`            | List buckets                    |
| `getBucket()`              | `GetBucket()`              | Get bucket                      |
| `createBucket()`           | `CreateBucket()`           | Create bucket                   |
| `updateBucket()`           | `UpdateBucket()`           | Update bucket                   |
| `emptyBucket()`            | `EmptyBucket()`            | Empty bucket                    |
| `deleteBucket()`           | `DeleteBucket()`           | Delete bucket                   |
| `analytics.createBucket()` | `analytics.CreateBucket()` | Create analytics bucket (alpha) |
| `analytics.listBuckets()`  | `analytics.ListBuckets()`  | List analytics buckets (alpha)  |
| `analytics.deleteBucket()` | `analytics.DeleteBucket()` | Delete analytics bucket (alpha) |
| `upload()`                 | `Upload()`                 | Upload file                     |
| `update()`                 | `Update()`                 | Update file                     |
| `download()`               | `Download()`               | Download file                   |
| `info()`                   | `Info()`                   | Get file info                   |
| `exists()`                 | `Exists()`                 | Check existence                 |
| `list()`                   | `List()`                   | List files                      |
| `listV2()`                 | `ListV2()`                 | List with pagination            |
| `move()`                   | `Move()`                   | Move file                       |
| `copy()`                   | `Copy()`                   | Copy file                       |
| `remove()`                 | `Remove()`                 | Delete files                    |
| `createSignedUrl()`        | `CreateSignedUrl()`        | Create signed URL               |
| `createSignedUrls()`       | `CreateSignedUrls()`       | Create multiple signed URLs     |
| `createSignedUploadUrl()`  | `CreateSignedUploadUrl()`  | Create signed upload URL        |
| `uploadToSignedUrl()`      | `UploadToSignedUrl()`      | Upload to signed URL            |
| `getPublicUrl()`           | `GetPublicUrl()`           | Get public URL                  |

### Key Differences

1. **Options as Pointers**: Go uses pointers for optional fields to distinguish between zero values and unset values
2. **Error Handling**: Go returns `(result, error)` tuples instead of `{ data, error }` objects
3. **Context**: Go uses `context.Context` for cancellation instead of `AbortSignal`
4. **Type Safety**: Go provides compile-time type checking

## Examples

See the [examples/storage](../../examples/storage) directory for comprehensive examples covering all features.

## License

MIT
