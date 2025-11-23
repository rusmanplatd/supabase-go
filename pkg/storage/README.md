# Supabase Storage Client - JavaScript vs Golang Implementation

This document provides a comprehensive comparison between the JavaScript (`@supabase/storage-js`) and Golang (`pkg/storage`) implementations of the Supabase Storage client.

## Table of Contents

- [Architecture Overview](#architecture-overview)
- [Quick Start](#quick-start)
- [Bucket Management](#bucket-management)
- [File Operations](#file-operations)
- [Upload & Download](#upload--download)
- [Signed URLs](#signed-urls)
- [Image Transformations](#image-transformations)
- [Cross-Bucket Operations](#cross-bucket-operations)
- [Analytics Buckets (Iceberg)](#analytics-buckets-iceberg)
- [Type Safety & Error Handling](#type-safety--error-handling)
- [Key Differences](#key-differences)
- [Usage Examples](#usage-examples)

## Architecture Overview

### JavaScript (TypeScript)

```typescript
import { StorageClient } from "@supabase/storage-js";

const storageClient = new StorageClient(url, {
  apikey: key,
  Authorization: `Bearer ${key}`,
});
```

**Characteristics:**

- Class-based client design
- Promise-based async/await API
- Browser and Node.js compatible
- Built-in FormData handling
- Automatic content-type detection

### Golang

```go
type Client struct {
    url                string
    httpClient         *http.Client
    headers            map[string]string
    shouldThrowOnError bool
}

type StorageFileApi struct {
    url                string
    headers            map[string]string
    bucketId           *string
    fetch              *http.Client
    shouldThrowOnError bool
}
```

**Characteristics:**

- Struct-based composition pattern
- Synchronous API with explicit error returns
- io.Reader interface for files
- Manual content-type specification
- Explicit header management

## Quick Start

### Installation

#### JavaScript

```bash
npm install @supabase/supabase-js
```

#### Golang

```bash
go get github.com/rusmanplatd/supabase-go/pkg/storage
```

### Initialize Client

#### JavaScript

```javascript
import { createClient } from '@supabase/supabase-js'

const supabase = createClient(
  'https://your-project.supabase.co',
  'your-anon-key'
)

const storage = supabase.storage
```

#### Golang

```go
import "github.com/rusmanplatd/supabase-go/pkg/storage"

headers := map[string]string{
    "apikey":        supabaseKey,
    "Authorization": "Bearer " + supabaseKey,
}

client := storage.NewClient(
    supabaseURL + "/storage/v1",
    &storage.ClientOptions{
        HTTPClient: http.DefaultClient,
        Headers:    headers,
    },
)
```

### Basic Usage

#### JavaScript

```javascript
// List buckets
const { data: buckets } = await storage.listBuckets()

// Create bucket
const { data } = await storage.createBucket('avatars', {
  public: false,
  fileSizeLimit: 1024 * 1024 * 10 // 10MB
})

// Access bucket files
const avatars = storage.from('avatars')
```

#### Golang

```go
// List buckets
buckets, err := client.ListBuckets(nil)
if err != nil {
    log.Fatal(err)
}

// Create bucket
fileSizeLimit := 1024 * 1024 * 10 // 10MB
result, err := client.CreateBucket("avatars", &storage.CreateBucketOptions{
    Public:        false,
    FileSizeLimit: &fileSizeLimit,
})
if err != nil {
    log.Fatal(err)
}

// Access bucket files
avatars := client.From("avatars")
```

## Bucket Management

### List Buckets

#### JavaScript

```javascript
const { data, error } = await storage.listBuckets({
  limit: 10,
  offset: 0,
  sortBy: { column: 'created_at', order: 'desc' }
})
```

#### Golang

```go
limit := 10
offset := 0
sortColumn := "created_at"
sortOrder := "desc"

buckets, err := client.ListBuckets(&storage.ListBucketOptions{
    Limit:      &limit,
    Offset:     &offset,
    SortColumn: &sortColumn,
    SortOrder:  &sortOrder,
})
```

### Get Bucket

#### JavaScript

```javascript
const { data, error } = await storage.getBucket('avatars')
```

#### Golang

```go
bucket, err := client.GetBucket("avatars")
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Bucket: %s\n", bucket.Name)
fmt.Printf("Public: %v\n", bucket.Public)
fmt.Printf("Created: %s\n", bucket.CreatedAt)
```

### Create Bucket

#### JavaScript

```javascript
const { data, error } = await storage.createBucket('documents', {
  public: false,
  fileSizeLimit: 1024 * 1024 * 50, // 50MB
  allowedMimeTypes: ['application/pdf', 'text/plain']
})
```

#### Golang

```go
fileSizeLimit := 1024 * 1024 * 50 // 50MB
result, err := client.CreateBucket("documents", &storage.CreateBucketOptions{
    Public:        false,
    FileSizeLimit: &fileSizeLimit,
    AllowedMimeTypes: []string{
        "application/pdf",
        "text/plain",
    },
})
```

### Update Bucket

#### JavaScript

```javascript
const { data, error } = await storage.updateBucket('documents', {
  public: true,
  fileSizeLimit: 1024 * 1024 * 100 // 100MB
})
```

#### Golang

```go
fileSizeLimit := 1024 * 1024 * 100 // 100MB
resp, err := client.UpdateBucket("documents", &storage.UpdateBucketOptions{
    Public:        true,
    FileSizeLimit: &fileSizeLimit,
})
```

### Empty Bucket

#### JavaScript

```javascript
const { data, error } = await storage.emptyBucket('avatars')
```

#### Golang

```go
resp, err := client.EmptyBucket("avatars")
if err != nil {
    log.Fatal(err)
}
fmt.Println(resp.Message)
```

### Delete Bucket

#### JavaScript

```javascript
const { data, error } = await storage.deleteBucket('avatars')
```

#### Golang

```go
resp, err := client.DeleteBucket("avatars")
if err != nil {
    log.Fatal(err)
}
fmt.Println(resp.Message)
```

## File Operations

### Upload File

#### JavaScript

```javascript
const file = event.target.files[0]
const { data, error } = await storage
  .from('avatars')
  .upload('public/avatar1.png', file, {
    cacheControl: '3600',
    upsert: false,
    metadata: {
      author: 'John Doe',
      description: 'Profile picture'
    }
  })
```

#### Golang

```go
fileContent := []byte("Hello from Supabase Storage!")
cacheControl := "3600"
contentType := "text/plain"
upsert := false
metadata := map[string]interface{}{
    "author":      "John Doe",
    "description": "Profile picture",
}

fileApi := client.From("avatars")
uploadResp, err := fileApi.Upload(
    "public/avatar1.png",
    bytes.NewReader(fileContent),
    &storage.FileOptions{
        CacheControl: &cacheControl,
        ContentType:  &contentType,
        Upsert:       &upsert,
        Metadata:     metadata,
    },
)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Uploaded: %s\n", uploadResp.Path)
```

### Update File

#### JavaScript

```javascript
const { data, error } = await storage
  .from('avatars')
  .update('public/avatar1.png', file, {
    cacheControl: '3600',
    upsert: true
  })
```

#### Golang

```go
updatedContent := []byte("Updated content")
upsertTrue := true

updateResp, err := fileApi.Update(
    "public/avatar1.png",
    bytes.NewReader(updatedContent),
    &storage.FileOptions{
        ContentType: &contentType,
        Upsert:      &upsertTrue,
    },
)
```

### Download File

#### JavaScript

```javascript
const { data, error } = await storage
  .from('avatars')
  .download('public/avatar1.png')
```

#### Golang

```go
data, err := fileApi.Download("public/avatar1.png", nil)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Downloaded %d bytes\n", len(data))
```

### Download with Transformations

#### JavaScript

```javascript
const { data, error } = await storage
  .from('avatars')
  .download('public/avatar1.png', {
    transform: {
      width: 200,
      height: 200,
      quality: 80
    }
  })
```

#### Golang

```go
width := 200
height := 200
quality := 80

data, err := fileApi.Download("public/avatar1.png", &storage.DownloadOptions{
    Transform: &storage.TransformOptions{
        Width:   &width,
        Height:  &height,
        Quality: &quality,
    },
})
```

### List Files

#### JavaScript

```javascript
const { data, error } = await storage
  .from('avatars')
  .list('public', {
    limit: 10,
    offset: 0,
    sortBy: { column: 'name', order: 'asc' },
    search: 'avatar'
  })
```

#### Golang

```go
path := "public"
limit := 10
offset := 0
search := "avatar"

files, err := fileApi.List(&path, &storage.SearchOptions{
    Limit:  &limit,
    Offset: &offset,
    Search: &search,
    SortBy: &storage.SortBy{
        Column: "name",
        Order:  "asc",
    },
}, nil)
```

### List Files V2 (with pagination)

#### JavaScript

```javascript
const { data, error } = await storage
  .from('avatars')
  .listV2({
    prefix: 'public/',
    limit: 10,
    offset: 0
  })

console.log('Has next page:', data.hasNext)
console.log('Next cursor:', data.nextCursor)
```

#### Golang

```go
prefix := "public/"
limit := 10

result, err := fileApi.ListV2(&storage.SearchV2Options{
    Prefix: &prefix,
    Limit:  &limit,
}, nil)

if err != nil {
    log.Fatal(err)
}

fmt.Printf("Found %d objects\n", len(result.Objects))
fmt.Printf("Has next page: %v\n", result.HasNext)
if result.NextCursor != nil {
    fmt.Printf("Next cursor: %s\n", *result.NextCursor)
}
```

### Get File Info

#### JavaScript

```javascript
const { data, error } = await storage
  .from('avatars')
  .info('public/avatar1.png')
```

#### Golang

```go
fileInfo, err := fileApi.Info("public/avatar1.png")
if err != nil {
    log.Fatal(err)
}

fmt.Printf("File: %s\n", fileInfo.Name)
fmt.Printf("ID: %s\n", fileInfo.ID)
if fileInfo.Size != nil {
    fmt.Printf("Size: %d bytes\n", *fileInfo.Size)
}
```

### Check File Exists

#### JavaScript

```javascript
const { data, error } = await storage
  .from('avatars')
  .exists('public/avatar1.png')

console.log('File exists:', data)
```

#### Golang

```go
exists, err := fileApi.Exists("public/avatar1.png")
if err != nil {
    log.Fatal(err)
}
fmt.Printf("File exists: %v\n", exists)
```

### Remove Files

#### JavaScript

```javascript
const { data, error } = await storage
  .from('avatars')
  .remove(['public/avatar1.png', 'public/avatar2.png'])
```

#### Golang

```go
removedFiles, err := fileApi.Remove([]string{
    "public/avatar1.png",
    "public/avatar2.png",
})
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Removed %d files\n", len(removedFiles))
```

## Signed URLs

### Create Signed URL

#### JavaScript

```javascript
const { data, error } = await storage
  .from('avatars')
  .createSignedUrl('private/avatar.jpg', 60, {
    download: true, // or 'avatar.jpg' for custom filename
    transform: {
      width: 200,
      height: 200
    }
  })

console.log('Signed URL:', data.signedUrl)
```

#### Golang

```go
download := "avatar.jpg"
width := 200
height := 200

signedURL, err := fileApi.CreateSignedUrl(
    "private/avatar.jpg",
    60, // expires in 60 seconds
    &storage.CreateSignedUrlOptions{
        Download: download,
        Transform: &storage.TransformOptions{
            Width:  &width,
            Height: &height,
        },
    },
)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Signed URL: %s\n", signedURL.SignedUrl)
```

### Create Multiple Signed URLs

#### JavaScript

```javascript
const { data, error } = await storage
  .from('avatars')
  .createSignedUrls(['avatar1.jpg', 'avatar2.jpg'], 60)
```

#### Golang

```go
signedURLs, err := fileApi.CreateSignedUrls(
    []string{"avatar1.jpg", "avatar2.jpg"},
    60,
    nil,
)
if err != nil {
    log.Fatal(err)
}

for _, url := range signedURLs {
    if url.Path != nil {
        fmt.Printf("%s -> %s\n", *url.Path, url.SignedUrl)
    }
}
```

### Create Signed Upload URL

#### JavaScript

```javascript
const { data, error } = await storage
  .from('avatars')
  .createSignedUploadUrl('private/new-avatar.jpg', {
    upsert: true
  })

console.log('Upload URL:', data.signedUrl)
console.log('Token:', data.token)
```

#### Golang

```go
signedUploadURL, err := fileApi.CreateSignedUploadUrl(
    "private/new-avatar.jpg",
    &storage.CreateSignedUploadUrlOptions{
        Upsert: true,
    },
)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Upload URL: %s\n", signedUploadURL.SignedURL)
fmt.Printf("Token: %s\n", signedUploadURL.Token)
```

### Upload to Signed URL

#### JavaScript

```javascript
const { data: uploadData, error: uploadError } = await storage
  .from('avatars')
  .uploadToSignedUrl('private/new-avatar.jpg', token, file)
```

#### Golang

```go
fileContent := []byte("Upload via signed URL")
contentType := "text/plain"

uploadResp, err := fileApi.UploadToSignedUrl(
    "private/new-avatar.jpg",
    signedUploadURL.Token,
    bytes.NewReader(fileContent),
    &storage.FileOptions{
        ContentType: &contentType,
    },
)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Uploaded: %s\n", uploadResp.Path)
```

### Get Public URL

#### JavaScript

```javascript
const { data } = storage
  .from('avatars')
  .getPublicUrl('public/avatar.jpg')

console.log('Public URL:', data.publicUrl)
```

#### Golang

```go
publicURL := fileApi.GetPublicUrl("public/avatar.jpg", nil)
fmt.Printf("Public URL: %s\n", publicURL.PublicURL)
```

## Image Transformations

Both implementations support comprehensive image transformations:

### Transformation Options

#### JavaScript

```javascript
const transformOptions = {
  width: 800,
  height: 600,
  resize: 'cover', // 'cover' | 'contain' | 'fill'
  format: 'webp',  // 'webp' | 'jpeg' | 'png' | 'avif'
  quality: 85
}

const { data } = storage
  .from('images')
  .getPublicUrl('photo.jpg', {
    transform: transformOptions
  })
```

#### Golang

```go
width := 800
height := 600
resize := "cover"
format := "webp"
quality := 85

publicURL := fileApi.GetPublicUrl("photo.jpg", &storage.PublicURLOptions{
    Transform: &storage.TransformOptions{
        Width:   &width,
        Height:  &height,
        Resize:  &resize,
        Format:  &format,
        Quality: &quality,
    },
})
```

### Supported Transformations

- **Resize modes**: `cover`, `contain`, `fill`
- **Formats**: `webp`, `jpeg`, `png`, `avif`
- **Quality**: 1-100 (compression level)
- **Dimensions**: Width and/or height in pixels

## Cross-Bucket Operations

### Copy File

#### JavaScript

```javascript
const { data, error } = await storage
  .from('source-bucket')
  .copy('file.txt', 'new-file.txt', {
    destinationBucket: 'destination-bucket'
  })
```

#### Golang

```go
destinationBucket := "destination-bucket"

copyResp, err := fileApi.Copy(
    "file.txt",
    "new-file.txt",
    &storage.DestinationOptions{
        DestinationBucket: &destinationBucket,
    },
)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Copied to: %s\n", copyResp.Path)
```

### Move File

#### JavaScript

```javascript
const { data, error } = await storage
  .from('source-bucket')
  .move('file.txt', 'moved-file.txt', {
    destinationBucket: 'destination-bucket'
  })
```

#### Golang

```go
destinationBucket := "destination-bucket"

moveResp, err := fileApi.Move(
    "file.txt",
    "moved-file.txt",
    &storage.DestinationOptions{
        DestinationBucket: &destinationBucket,
    },
)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Move result: %s\n", moveResp.Message)
```

## Analytics Buckets (Iceberg)

Both implementations support Analytics Buckets using Apache Iceberg table format for analytical workloads.

> [!IMPORTANT]
> Analytics buckets are an **alpha feature** and may not be available for all account types.

### Create Analytics Bucket

#### JavaScript

```javascript
const { data, error } = await storage
  .analytics()
  .createBucket('analytics-data')
```

#### Golang

```go
analytics := client.Analytics()
bucket, err := analytics.CreateBucket("analytics-data")
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Created analytics bucket: %s\n", bucket.Name)
fmt.Printf("Format: %s\n", bucket.Format) // "iceberg"
```

### List Analytics Buckets

#### JavaScript

```javascript
const { data, error } = await storage
  .analytics()
  .listBuckets({
    limit: 10,
    sortBy: { column: 'created_at', order: 'desc' }
  })
```

#### Golang

```go
limit := 10
sortColumn := "created_at"
sortOrder := "desc"

buckets, err := analytics.ListBuckets(&storage.ListBucketOptions{
    Limit:      &limit,
    SortColumn: &sortColumn,
    SortOrder:  &sortOrder,
})
if err != nil {
    log.Fatal(err)
}

for _, bucket := range buckets {
    fmt.Printf("Bucket: %s (Type: %s, Format: %s)\n", 
        bucket.Name, bucket.Type, bucket.Format)
}
```

### Delete Analytics Bucket

#### JavaScript

```javascript
const { data, error } = await storage
  .analytics()
  .deleteBucket('analytics-data')
```

#### Golang

```go
resp, err := analytics.DeleteBucket("analytics-data")
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Result: %s\n", resp.Message)
```

### Analytics Bucket Features

**Characteristics:**

- **Format**: Apache Iceberg tables
- **Type**: `ANALYTICS` (vs. `STANDARD`)
- **Use Case**: Optimized for analytical queries and data processing
- **Integration**: Compatible with analytics engines and data processing frameworks
- **Limitations**: Cannot be used for regular file storage operations

## Type Safety & Error Handling

### JavaScript Errors

```javascript
try {
  const { data, error } = await storage
    .from('avatars')
    .upload('file.txt', file)
  
  if (error) {
    console.error('Upload failed:', error.message)
    console.error('Status:', error.statusCode)
  }
} catch (err) {
  console.error('Network error:', err)
}
```

### Golang Errors

```go
uploadResp, err := fileApi.Upload("file.txt", reader, nil)
if err != nil {
    // Type assertion for specific error handling
    if storageErr, ok := err.(*storage.StorageError); ok {
        fmt.Printf("Storage error: %s\n", storageErr.Message)
        fmt.Printf("Status: %d\n", storageErr.StatusCode)
        fmt.Printf("Error: %s\n", storageErr.Error)
    } else {
        fmt.Printf("Network error: %v\n", err)
    }
    return
}
```

### StorageError Structure

#### JavaScript

```typescript
interface StorageError {
  message: string
  statusCode?: number
  error?: string
}
```

#### Golang

```go
type StorageError struct {
    StatusCode int    `json:"statusCode"`
    Error      string `json:"error"`
    Message    string `json:"message"`
}

func (e *StorageError) Error() string {
    return fmt.Sprintf("storage error: %s (status: %d)", e.Message, e.StatusCode)
}
```

### ThrowOnError Pattern

Both implementations support a `throwOnError` pattern for simplified error handling:

#### JavaScript

```javascript
const client = storage.throwOnError()
// Errors will be thrown instead of returned
```

#### Golang

```go
client := storage.NewClient(url, options).ThrowOnError()
// Errors will panic instead of being returned

defer func() {
    if r := recover(); r != nil {
        fmt.Printf("Caught panic: %v\n", r)
    }
}()

// This will panic on error
_, _ = client.GetBucket("nonexistent")
```

## Key Differences

### 1. API Design Philosophy

**JavaScript:**
- Promise-based async operations
- Returns `{ data, error }` tuples
- Implicit error handling

**Golang:**
- Synchronous operations
- Returns `(data, error)` tuples
- Explicit error handling required

### 2. File Handling

**JavaScript:**
- Native File/Blob objects
- FormData support
- Automatic content-type detection

**Golang:**
- `io.Reader` interface
- Manual content-type specification
- Explicit header management

### 3. Type System

**JavaScript:**
- TypeScript interfaces (optional)
- Runtime type checking
- Flexible type coercion

**Golang:**
- Compile-time type safety
- Strict type checking
- No implicit conversions

### 4. Options Handling

**JavaScript:**
- Optional parameters with defaults
- Object destructuring

**Golang:**
- Pointer-based optional fields
- Explicit nil checking

### 5. HTTP Client

**JavaScript:**
- Fetch API (browser/Node.js)
- Automatic retry logic
- Built-in timeout handling

**Golang:**
- `net/http` package
- Manual retry implementation
- Configurable HTTP client

## Usage Examples

### Complete Upload Flow

#### JavaScript

```javascript
async function uploadAvatar(file) {
  const storage = createClient(url, key).storage
  
  // Upload file
  const { data, error } = await storage
    .from('avatars')
    .upload(`user-${userId}/avatar.jpg`, file, {
      cacheControl: '3600',
      upsert: true,
      metadata: {
        uploadedBy: userId,
        timestamp: new Date().toISOString()
      }
    })
  
  if (error) throw error
  
  // Get public URL
  const { data: urlData } = storage
    .from('avatars')
    .getPublicUrl(data.path, {
      transform: {
        width: 200,
        height: 200,
        resize: 'cover'
      }
    })
  
  return urlData.publicUrl
}
```

#### Golang

```go
func uploadAvatar(reader io.Reader, userID string) (string, error) {
    fileApi := client.From("avatars")
    
    // Upload file
    cacheControl := "3600"
    contentType := "image/jpeg"
    upsert := true
    metadata := map[string]interface{}{
        "uploadedBy": userID,
        "timestamp":  time.Now().Format(time.RFC3339),
    }
    
    uploadResp, err := fileApi.Upload(
        fmt.Sprintf("user-%s/avatar.jpg", userID),
        reader,
        &storage.FileOptions{
            CacheControl: &cacheControl,
            ContentType:  &contentType,
            Upsert:       &upsert,
            Metadata:     metadata,
        },
    )
    if err != nil {
        return "", err
    }
    
    // Get public URL with transformations
    width := 200
    height := 200
    resize := "cover"
    
    publicURL := fileApi.GetPublicUrl(uploadResp.Path, &storage.PublicURLOptions{
        Transform: &storage.TransformOptions{
            Width:  &width,
            Height: &height,
            Resize: &resize,
        },
    })
    
    return publicURL.PublicURL, nil
}
```

### Complete Download Flow with Signed URL

#### JavaScript

```javascript
async function downloadPrivateFile(path) {
  const storage = createClient(url, key).storage
  
  // Create signed URL valid for 1 hour
  const { data, error } = await storage
    .from('private-docs')
    .createSignedUrl(path, 3600, {
      download: 'document.pdf'
    })
  
  if (error) throw error
  
  // Download file from signed URL
  const response = await fetch(data.signedUrl)
  const blob = await response.blob()
  
  return blob
}
```

#### Golang

```go
func downloadPrivateFile(path string) ([]byte, error) {
    fileApi := client.From("private-docs")
    
    // Create signed URL valid for 1 hour
    download := "document.pdf"
    signedURL, err := fileApi.CreateSignedUrl(
        path,
        3600, // 1 hour
        &storage.CreateSignedUrlOptions{
            Download: download,
        },
    )
    if err != nil {
        return nil, err
    }
    
    // Download file from signed URL
    resp, err := http.Get(signedURL.SignedUrl)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    return io.ReadAll(resp.Body)
}
```

### Batch Operations

#### JavaScript

```javascript
async function batchUpload(files) {
  const storage = createClient(url, key).storage
  const bucket = storage.from('documents')
  
  const promises = files.map(file => 
    bucket.upload(`batch/${file.name}`, file, {
      cacheControl: '3600',
      upsert: false
    })
  )
  
  const results = await Promise.all(promises)
  return results.filter(r => !r.error)
}
```

#### Golang

```go
func batchUpload(files map[string]io.Reader) ([]*storage.FileUploadResponse, error) {
    fileApi := client.From("documents")
    
    results := make([]*storage.FileUploadResponse, 0, len(files))
    cacheControl := "3600"
    upsert := false
    
    var wg sync.WaitGroup
    var mu sync.Mutex
    
    for filename, reader := range files {
        wg.Add(1)
        go func(name string, r io.Reader) {
            defer wg.Done()
            
            resp, err := fileApi.Upload(
                fmt.Sprintf("batch/%s", name),
                r,
                &storage.FileOptions{
                    CacheControl: &cacheControl,
                    Upsert:       &upsert,
                },
            )
            
            if err == nil {
                mu.Lock()
                results = append(results, resp)
                mu.Unlock()
            }
        }(filename, reader)
    }
    
    wg.Wait()
    return results, nil
}
```

## Feature Parity Matrix

| Feature                    | JavaScript | Golang | Notes                          |
| -------------------------- | ---------- | ------ | ------------------------------ |
| **Bucket Management**      | ✅         | ✅     | Full parity                    |
| List Buckets               | ✅         | ✅     | With filtering/sorting         |
| Get Bucket                 | ✅         | ✅     |                                |
| Create Bucket              | ✅         | ✅     | With options                   |
| Update Bucket              | ✅         | ✅     |                                |
| Empty Bucket               | ✅         | ✅     |                                |
| Delete Bucket              | ✅         | ✅     |                                |
| **File Operations**        | ✅         | ✅     | Full parity                    |
| Upload File                | ✅         | ✅     | With metadata                  |
| Update File                | ✅         | ✅     |                                |
| Download File              | ✅         | ✅     | With transformations           |
| List Files                 | ✅         | ✅     | With search/sorting            |
| List Files V2              | ✅         | ✅     | Pagination support             |
| Get File Info              | ✅         | ✅     |                                |
| Check File Exists          | ✅         | ✅     |                                |
| Remove Files               | ✅         | ✅     | Batch deletion                 |
| **Signed URLs**            | ✅         | ✅     | Full parity                    |
| Create Signed URL          | ✅         | ✅     | With download option           |
| Create Multiple URLs       | ✅         | ✅     | Batch operations               |
| Create Upload URL          | ✅         | ✅     | Pre-signed uploads             |
| Upload to Signed URL       | ✅         | ✅     |                                |
| Get Public URL             | ✅         | ✅     | For public buckets             |
| **Transformations**        | ✅         | ✅     | Full parity                    |
| Resize Images              | ✅         | ✅     | Width/height/resize mode       |
| Format Conversion          | ✅         | ✅     | webp, jpeg, png, avif          |
| Quality Control            | ✅         | ✅     | 1-100 compression              |
| Transform on Download      | ✅         | ✅     |                                |
| Transform on Public URL    | ✅         | ✅     |                                |
| Transform on Signed URL    | ✅         | ✅     |                                |
| **Cross-Bucket Ops**       | ✅         | ✅     | Full parity                    |
| Copy Files                 | ✅         | ✅     | Within/across buckets          |
| Move Files                 | ✅         | ✅     | Within/across buckets          |
| **Analytics Buckets**      | ✅         | ✅     | Full parity (Alpha)            |
| Create Analytics Bucket    | ✅         | ✅     | Iceberg tables                 |
| List Analytics Buckets     | ✅         | ✅     | Filter by type                 |
| Delete Analytics Bucket    | ✅         | ✅     |                                |
| **Advanced Features**      | ✅         | ✅     | Full parity                    |
| Custom Metadata            | ✅         | ✅     |                                |
| File Size Limits           | ✅         | ✅     |                                |
| MIME Type Restrictions     | ✅         | ✅     |                                |
| Cache Control              | ✅         | ✅     |                                |
| Upsert Operations          | ✅         | ✅     |                                |
| ThrowOnError Pattern       | ✅         | ✅     | Simplified error handling      |
| **Error Handling**         | ✅         | ✅     | Different approaches           |
| Structured Errors          | ✅         | ✅     | StorageError type              |
| Status Codes               | ✅         | ✅     |                                |
| Error Messages             | ✅         | ✅     |                                |

## Conclusion

Both implementations provide **complete feature parity** with comprehensive support for:

- ✅ Bucket management (create, update, delete)
- ✅ File operations (upload, download, list, remove)
- ✅ Signed URLs (download, upload, public)
- ✅ Image transformations (resize, format, quality)
- ✅ Cross-bucket operations (copy, move)
- ✅ Analytics buckets (Apache Iceberg)

**Choose JavaScript/TypeScript when:**

- Building browser-based applications
- Need integration with frontend frameworks (React, Vue, etc.)
- Want automatic FormData handling
- Prefer promise-based async patterns
- Working with File/Blob objects

**Choose Golang when:**

- Building backend services or APIs
- Need high-performance file processing
- Want compile-time type safety
- Prefer explicit error handling
- Building CLI tools or workers
- Need concurrent batch operations
- Working with `io.Reader` streams

Both implementations follow Supabase Storage best practices and maintain API consistency where language idioms allow. The naming conventions are 1:1 wherever possible, making it easy to migrate code or maintain cross-platform applications.
