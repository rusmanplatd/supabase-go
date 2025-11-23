# Supabase Functions Client - JavaScript vs Golang Implementation

This document provides a comprehensive comparison between the JavaScript (`@supabase/functions-js`) and Golang (`pkg/functions`) implementations of the Supabase Edge Functions client.

## Table of Contents

- [Architecture Overview](#architecture-overview)
- [Quick Start](#quick-start)
- [Core Methods](#core-methods)
- [Request Configuration](#request-configuration)
- [Response Handling](#response-handling)
- [Error Handling](#error-handling)
- [Region Configuration](#region-configuration)
- [Body Types](#body-types)
- [Custom Headers](#custom-headers)
- [Authentication](#authentication)
- [Key Differences](#key-differences)
- [Feature Parity Matrix](#feature-parity-matrix)

## Architecture Overview

### JavaScript (TypeScript)

```typescript
import { FunctionsClient } from "@supabase/functions-js";

export class FunctionsClient {
  protected url: string;
  protected headers: { [key: string]: string };
  protected region?: string;

  constructor(url: string, options?: { headers?: { [key: string]: string }; region?: string }) {
    this.url = url;
    this.headers = options?.headers ?? {};
    this.region = options?.region;
  }
}
```

**Characteristics:**

- Class-based design with protected properties
- Promise-based async/await API
- Browser and Node.js compatible
- Built-in fetch for HTTP requests
- Automatic response parsing based on content-type

### Golang

```go
type Client struct {
    url        string
    httpClient *http.Client
    headers    map[string]string
    region     FunctionRegion
}
```

**Characteristics:**

- Struct-based composition pattern
- Synchronous API with explicit error returns
- Native `net/http` client
- Configurable timeout and transport
- Type-safe region constants
- Flexible body type handling (string, bytes, io.Reader, JSON)

## Quick Start

### Installation

#### JavaScript

```bash
npm install @supabase/supabase-js
```

#### Golang

```bash
go get github.com/yourusername/supabase-go/pkg/functions
```

### Initialize Client

#### JavaScript

```javascript
import { createClient } from '@supabase/supabase-js'

const supabase = createClient(
  'https://your-project.supabase.co',
  'your-anon-key'
)

// Access functions client
const functions = supabase.functions
```

#### Golang

```go
import "github.com/yourusername/supabase-go/pkg/functions"

client := functions.NewClient(
    "https://your-project.supabase.co/functions/v1",
    &functions.ClientOptions{
        Headers: map[string]string{
            "Authorization": "Bearer your-anon-key",
        },
    },
)
```

### Basic Usage

#### JavaScript

```javascript
// Invoke a function
const { data, error } = await supabase.functions.invoke('hello-world', {
  body: { name: 'Functions' }
})

if (error) {
  console.error('Error:', error)
} else {
  console.log('Data:', data)
}
```

#### Golang

```go
// Invoke a function
resp, err := client.Invoke("hello-world", &functions.InvokeOptions{
    Body: map[string]interface{}{
        "name": "Functions",
    },
})

if err != nil {
    log.Printf("Error: %v\n", err)
} else if resp.Error != nil {
    log.Printf("Function error: %v\n", resp.Error)
} else {
    fmt.Printf("Data: %v\n", resp.Data)
}
```

## Core Methods

### Invoke

The primary method for calling Edge Functions.

#### JavaScript

```javascript
const { data, error } = await client.functions.invoke('function-name', {
  headers?: { [key: string]: string },
  body?: object | string | Blob | ArrayBuffer | FormData,
  method?: 'POST' | 'GET' | 'PUT' | 'PATCH' | 'DELETE',
  region?: string,
})
```

#### Golang

```go
resp, err := client.Invoke(functionName string, options *InvokeOptions)

// InvokeOptions structure
type InvokeOptions struct {
    Headers map[string]string
    Method  string      // "POST", "GET", "PUT", "PATCH", "DELETE"
    Body    interface{} // string, []byte, io.Reader, or any JSON-serializable type
    Region  string
    Timeout int         // in milliseconds
}
```

### Set Authorization

Update the authorization token dynamically.

#### JavaScript

```javascript
// JavaScript typically sets auth during client creation
// or uses the session from the main Supabase client
```

#### Golang

```go
// Set or update authorization token
client.SetAuth("new-jwt-token")
```

## Request Configuration

### HTTP Methods

Both implementations support all standard HTTP methods.

#### JavaScript

```javascript
// POST (default)
await client.functions.invoke('my-function', {
  body: { data: 'value' }
})

// GET
await client.functions.invoke('my-function', {
  method: 'GET'
})

// PUT
await client.functions.invoke('my-function', {
  method: 'PUT',
  body: { update: 'data' }
})

// DELETE
await client.functions.invoke('my-function', {
  method: 'DELETE'
})
```

#### Golang

```go
// POST (default)
client.Invoke("my-function", &functions.InvokeOptions{
    Body: map[string]string{"data": "value"},
})

// GET
client.Invoke("my-function", &functions.InvokeOptions{
    Method: "GET",
})

// PUT
client.Invoke("my-function", &functions.InvokeOptions{
    Method: "PUT",
    Body:   map[string]string{"update": "data"},
})

// DELETE
client.Invoke("my-function", &functions.InvokeOptions{
    Method: "DELETE",
})
```

### Timeout Configuration

#### JavaScript

```javascript
// Set timeout in fetch options (implementation-dependent)
const controller = new AbortController()
const timeoutId = setTimeout(() => controller.abort(), 5000)

const { data, error } = await client.functions.invoke('my-function', {
  body: { data: 'value' },
  signal: controller.signal
})

clearTimeout(timeoutId)
```

#### Golang

```go
// Built-in timeout support (in milliseconds)
resp, err := client.Invoke("my-function", &functions.InvokeOptions{
    Body: map[string]string{"data": "value"},
    Timeout: 5000, // 5 seconds
})
```

## Response Handling

### Response Structure

#### JavaScript

```javascript
// FunctionsResponse interface
interface FunctionsResponse<T = any> {
  data: T | null
  error: FunctionsError | null
}
```

#### Golang

```go
// FunctionsResponse structure
type FunctionsResponse struct {
    Data     interface{}     // Parsed response data
    Error    error          // Error if invocation failed
    Response *http.Response // Raw HTTP response
}
```

### Accessing Response Data 

#### JavaScript

```javascript
const { data, error } = await client.functions.invoke('my-function')

if (error) {
  console.error('Error:', error.message)
  return
}

// Data is automatically parsed based on content-type
if (data) {
  console.log('Result:', data)
}
```

#### Golang

```go
resp, err := client.Invoke("my-function", nil)

if err != nil {
    log.Printf("Error: %v\n", err)
    return
}

if resp.Error != nil {
    log.Printf("Function error: %v\n", resp.Error)
    return
}

// Type assert based on expected content
switch data := resp.Data.(type) {
case map[string]interface{}:
    // JSON object
    fmt.Printf("JSON: %v\n", data)
case []byte:
    // Binary data
    fmt.Printf("Binary: %d bytes\n", len(data))
case string:
    // Text data
    fmt.Printf("Text: %s\n", data)
}

// Access raw HTTP response
fmt.Printf("Status: %d\n", resp.Response.StatusCode)
fmt.Printf("Headers: %v\n", resp.Response.Header)
```

### Content-Type Handling

Both implementations automatically handle different content types:

- **JSON** (`application/json`) - Parsed to objects/maps
- **Binary** (`application/octet-stream`, `application/pdf`) - Returned as bytes
- **Text** - Returned as strings
- **Event Streams** (`text/event-stream`) - Returned as strings

## Error Handling

### Error Types

Both implementations provide specific error types for different failure scenarios.

#### JavaScript

```javascript
// FunctionsError
class FunctionsError extends Error {
  name: string
  message: string
  context?: any
}

// FunctionsFetchError - Network/fetch errors
// FunctionsRelayError - Relay/gateway errors
// FunctionsHttpError - HTTP status errors
```

#### Golang

```go
// FunctionsError - Base error type
type FunctionsError struct {
    Message string
    Name    string
    Context interface{}
}

// FunctionsFetchError - Network request failures
type FunctionsFetchError struct {
    FunctionsError
}

// FunctionsRelayError - Relay cannot reach function
type FunctionsRelayError struct {
    FunctionsError
    Response *http.Response
}

// FunctionsHttpError - Non-2xx status codes
type FunctionsHttpError struct {
    FunctionsError
    Response *http.Response
}
```

### Error Handling Examples

#### JavaScript

```javascript
const { data, error } = await client.functions.invoke('my-function')

if (error) {
  if (error.name === 'FunctionsFetchError') {
    console.error('Network error:', error.message)
  } else if (error.name === 'FunctionsRelayError') {
    console.error('Relay error:', error.message)
  } else if (error.name === 'FunctionsHttpError') {
    console.error('HTTP error:', error.message)
  }
}
```

#### Golang

```go
resp, err := client.Invoke("my-function", nil)

if err != nil {
    // Type assertion to check specific error types
    switch e := err.(type) {
    case *functions.FunctionsFetchError:
        log.Printf("Network error: %v\n", e.Message)
    case *functions.FunctionsRelayError:
        log.Printf("Relay error: %v (status: %d)\n", 
            e.Message, e.Response.StatusCode)
    case *functions.FunctionsHttpError:
        log.Printf("HTTP error: %v (status: %d)\n", 
            e.Message, e.Response.StatusCode)
    default:
        log.Printf("Unknown error: %v\n", err)
    }
}
```

### Relay Error Detection

#### JavaScript

```javascript
// Automatic detection via x-relay-error header
const { data, error } = await client.functions.invoke('my-function')

if (error?.name === 'FunctionsRelayError') {
  console.error('Function unreachable via relay')
}
```

#### Golang

```go
// Automatic detection via x-relay-error header
resp, err := client.Invoke("my-function", nil)

if relayErr, ok := err.(*functions.FunctionsRelayError); ok {
    log.Printf("Relay error detected: %v\n", relayErr.Message)
    log.Printf("Response: %v\n", relayErr.Response)
}
```

## Region Configuration

Both implementations support geographic region selection for Edge Functions.

### Available Regions

#### JavaScript

```javascript
// String-based region specification
const regions = [
  'any',
  'ap-northeast-1', 'ap-northeast-2',
  'ap-south-1', 'ap-southeast-1', 'ap-southeast-2',
  'ca-central-1',
  'eu-central-1', 'eu-west-1', 'eu-west-2', 'eu-west-3',
  'sa-east-1',
  'us-east-1', 'us-west-1', 'us-west-2'
]
```

#### Golang

```go
// Type-safe region constants
const (
    FunctionRegionAny          FunctionRegion = "any"
    FunctionRegionApNortheast1 FunctionRegion = "ap-northeast-1"
    FunctionRegionApNortheast2 FunctionRegion = "ap-northeast-2"
    FunctionRegionApSouth1     FunctionRegion = "ap-south-1"
    FunctionRegionApSoutheast1 FunctionRegion = "ap-southeast-1"
    FunctionRegionApSoutheast2 FunctionRegion = "ap-southeast-2"
    FunctionRegionCaCentral1   FunctionRegion = "ca-central-1"
    FunctionRegionEuCentral1   FunctionRegion = "eu-central-1"
    FunctionRegionEuWest1      FunctionRegion = "eu-west-1"
    FunctionRegionEuWest2      FunctionRegion = "eu-west-2"
    FunctionRegionEuWest3      FunctionRegion = "eu-west-3"
    FunctionRegionSaEast1      FunctionRegion = "sa-east-1"
    FunctionRegionUsEast1      FunctionRegion = "us-east-1"
    FunctionRegionUsWest1      FunctionRegion = "us-west-1"
    FunctionRegionUsWest2      FunctionRegion = "us-west-2"
)
```

### Setting Region

#### JavaScript

```javascript
// Client-level region
const client = createClient(url, key, {
  functions: {
    region: 'eu-west-1'
  }
})

// Per-invocation region
const { data, error } = await client.functions.invoke('my-function', {
  region: 'us-east-1' // Override client region
})
```

#### Golang

```go
// Client-level region
client := functions.NewClient(baseURL, &functions.ClientOptions{
    Region: string(functions.FunctionRegionEuWest1),
})

// Per-invocation region (overrides client region)
resp, err := client.Invoke("my-function", &functions.InvokeOptions{
    Region: string(functions.FunctionRegionUsEast1),
})
```

### Region Headers

Both implementations set:
- `x-region` header
- `forceFunctionRegion` query parameter

## Body Types

Both implementations support multiple body types for flexibility.

### JSON Body

#### JavaScript

```javascript
await client.functions.invoke('my-function', {
  body: {
    name: 'John Doe',
    age: 30,
    tags: ['developer', 'golang']
  }
})
```

#### Golang

```go
client.Invoke("my-function", &functions.InvokeOptions{
    Body: map[string]interface{}{
        "name": "John Doe",
        "age":  30,
        "tags": []string{"developer", "golang"},
    },
})
```

### Plain Text

#### JavaScript

```javascript
await client.functions.invoke('my-function', {
  body: 'Plain text content'
})
```

#### Golang

```go
client.Invoke("my-function", &functions.InvokeOptions{
    Body: "Plain text content",
})
```

### Binary Data

#### JavaScript

```javascript
const blob = new Blob([new Uint8Array([0x48, 0x65, 0x6C, 0x6C, 0x6F])])

await client.functions.invoke('my-function', {
  body: blob
})
```

#### Golang

```go
binaryData := []byte{0x48, 0x65, 0x6C, 0x6C, 0x6F}

client.Invoke("my-function", &functions.InvokeOptions{
    Body: binaryData,
})
```

### Streaming (io.Reader in Go)

#### JavaScript

```javascript
const stream = new ReadableStream({
  start(controller) {
    controller.enqueue(new TextEncoder().encode('Chunk 1'))
    controller.enqueue(new TextEncoder().encode('Chunk 2'))
    controller.close()
  }
})

await client.functions.invoke('my-function', {
  body: stream
})
```

#### Golang

```go
import "strings"

reader := strings.NewReader("Streamed content")

client.Invoke("my-function", &functions.InvokeOptions{
    Body: reader,
    Headers: map[string]string{
        "Content-Type": "text/plain", // Must specify for io.Reader
    },
})
```

### FormData / Multipart

#### JavaScript

```javascript
const formData = new FormData()
formData.append('file', fileBlob, 'document.pdf')
formData.append('name', 'My Document')

await client.functions.invoke('upload', {
  body: formData
})
```

#### Golang

```go
// Use multipart writer
var buf bytes.Buffer
writer := multipart.NewWriter(&buf)

// Add file
fileWriter, _ := writer.CreateFormFile("file", "document.pdf")
io.Copy(fileWriter, fileReader)

// Add field
writer.WriteField("name", "My Document")
writer.Close()

client.Invoke("upload", &functions.InvokeOptions{
    Body: &buf,
    Headers: map[string]string{
        "Content-Type": writer.FormDataContentType(),
    },
})
```

## Custom Headers

### Client-Level Headers

#### JavaScript

```javascript
const client = createClient(url, key, {
  functions: {
    headers: {
      'Custom-Header': 'value',
      'X-API-Version': 'v2'
    }
  }
})
```

#### Golang

```go
client := functions.NewClient(baseURL, &functions.ClientOptions{
    Headers: map[string]string{
        "Custom-Header": "value",
        "X-API-Version": "v2",
    },
})
```

### Invocation-Level Headers

#### JavaScript

```javascript
await client.functions.invoke('my-function', {
  headers: {
    'X-Request-ID': 'unique-id',
    'Content-Type': 'application/json' // Override default
  }
})
```

#### Golang

```go
client.Invoke("my-function", &functions.InvokeOptions{
    Headers: map[string]string{
        "X-Request-ID": "unique-id",
        "Content-Type": "application/json", // Override default
    },
})
```

### Header Priority

Both implementations follow the same priority order:
1. **Invocation headers** (highest priority)
2. **Client headers**
3. **Default headers** (lowest priority)

## Authentication

### Setting Authorization

#### JavaScript

```javascript
// Usually handled by the main Supabase client
const client = createClient(url, anonKey)

// If using standalone functions client
const functions = new FunctionsClient(url, {
  headers: {
    Authorization: `Bearer ${token}`
  }
})
```

#### Golang

```go
// Option 1: During initialization
client := functions.NewClient(baseURL, &functions.ClientOptions{
    Headers: map[string]string{
        "Authorization": fmt.Sprintf("Bearer %s", token),
    },
})

// Option 2: Using SetAuth method
client.SetAuth(token)

// Option 3: Per-invocation
client.Invoke("my-function", &functions.InvokeOptions{
    Headers: map[string]string{
        "Authorization": fmt.Sprintf("Bearer %s", token),
    },
})
```

### JWT Token Refresh

#### JavaScript

```javascript
// Automatic with Supabase client
supabase.auth.onAuthStateChange((event, session) => {
  if (session?.access_token) {
    // Functions client automatically uses current session
  }
})
```

#### Golang

```go
// Manual token refresh
import "github.com/yourusername/supabase-go/pkg/auth"

authClient := auth.NewClient(authURL, apiKey, nil)

// After token refresh
newSession, err := authClient.RefreshSession(refreshToken)
if err == nil {
    functionsClient.SetAuth(newSession.AccessToken)
}
```

## Key Differences

| Feature | JavaScript | Golang |
|---------|-----------|---------|
| **API Style** | Promise-based (async/await) | Synchronous with error returns |
| **Error Handling** | Single error in response object | Error return + Error field in response |
| **Region Types** | String literals | Type-safe constants (`FunctionRegion`) |
| **Timeout** | Via AbortController | Built-in `Timeout` option (milliseconds) |
| **HTTP Client** | Built-in fetch | Configurable `*http.Client` |
| **Body Types** | object, string, Blob, ArrayBuffer, FormData | interface{}, string, []byte, io.Reader |
| **Response Access** | Data only (unless inspecting internals) | Data + Raw `*http.Response` |
| **Type Safety** | TypeScript generics for response types | Interface{} with type assertions |
| **SetAuth Method** | Not typically exposed | Explicit `SetAuth(token)` method |
| **Concurrency** | Single-threaded (event loop) | Thread-safe (Go runtime) |

## Feature Parity Matrix

| Feature | JavaScript | Golang | Notes |
|---------|:----------:|:------:|-------|
| **Core Invocation** |
| Basic invoke | ✅ | ✅ | Full parity |
| HTTP methods (GET, POST, etc.) | ✅ | ✅ | Full parity |
| Custom headers | ✅ | ✅ | Full parity |
| Request timeout | ⚠️ | ✅ | JS uses AbortController, Go has built-in |
| **Body Types** |
| JSON body | ✅ | ✅ | Full parity |
| String body | ✅ | ✅ | Full parity |
| Binary body | ✅ | ✅ | Full parity |
| Streaming (io.Reader) | ✅ | ✅ | ReadableStream in JS, io.Reader in Go |
| FormData | ✅ | ✅ | Native in JS, multipart.Writer in Go |
| **Response Handling** |
| Auto JSON parsing | ✅ | ✅ | Full parity |
| Binary response | ✅ | ✅ | Full parity |
| Text response | ✅ | ✅ | Full parity |
| Raw HTTP response | ⚠️ | ✅ | Go provides direct access |
| **Error Handling** |
| FunctionsFetchError | ✅ | ✅ | Full parity |
| FunctionsRelayError | ✅ | ✅ | Full parity |
| FunctionsHttpError | ✅ | ✅ | Full parity |
| Error context | ✅ | ✅ | Full parity |
| **Region Support** |
| Region configuration | ✅ | ✅ | Full parity |
| Client-level region | ✅ | ✅ | Full parity |
| Invocation-level region | ✅ | ✅ | Full parity |
| All geographic regions | ✅ | ✅ | Full parity |
| Type-safe regions | ❌ | ✅ | Go has `FunctionRegion` type |
| **Authentication** |
| Bearer token | ✅ | ✅ | Full parity |
| Custom auth headers | ✅ | ✅ | Full parity |
| SetAuth method | ❌ | ✅ | Go-specific convenience method |
| **Configuration** |
| Custom HTTP client | ⚠️ | ✅ | Go allows custom `*http.Client` |
| Default headers | ✅ | ✅ | Full parity |
| Header priority | ✅ | ✅ | Full parity |

**Legend:**
- ✅ Fully supported
- ⚠️ Partially supported or different approach
- ❌ Not supported

## Usage Examples

### Complete Example: File Upload with Progress

#### JavaScript

```javascript
const file = document.querySelector('input[type="file"]').files[0]

const { data, error } = await client.functions.invoke('upload-file', {
  body: file,
  headers: {
    'Content-Type': file.type
  }
})

if (error) {
  console.error('Upload failed:', error.message)
} else {
  console.log('File uploaded:', data.url)
}
```

#### Golang

```go
file, _ := os.Open("document.pdf")
defer file.Close()

stat, _ := file.Stat()

resp, err := client.Invoke("upload-file", &functions.InvokeOptions{
    Body: file,
    Headers: map[string]string{
        "Content-Type":   "application/pdf",
        "Content-Length": fmt.Sprintf("%d", stat.Size()),
    },
})

if err != nil {
    log.Printf("Upload failed: %v\n", err)
} else if resp.Error != nil {
    log.Printf("Function error: %v\n", resp.Error)
} else {
    data := resp.Data.(map[string]interface{})
    log.Printf("File uploaded: %s\n", data["url"])
}
```

### Complete Example: Error Handling with Retry

#### JavaScript

```javascript
async function invokeWithRetry(functionName, options, maxRetries = 3) {
  for (let i = 0; i < maxRetries; i++) {
    const { data, error } = await client.functions.invoke(functionName, options)
    
    if (!error) {
      return { data, error: null }
    }
    
    // Retry on network errors
    if (error.name === 'FunctionsFetchError') {
      console.log(`Retry ${i + 1}/${maxRetries}`)
      await new Promise(resolve => setTimeout(resolve, 1000 * (i + 1)))
      continue
    }
    
    // Don't retry on other errors
    return { data: null, error }
  }
  
  return { data: null, error: new Error('Max retries exceeded') }
}
```

#### Golang

```go
func invokeWithRetry(client *functions.Client, functionName string, options *functions.InvokeOptions, maxRetries int) (*functions.FunctionsResponse, error) {
    for i := 0; i < maxRetries; i++ {
        resp, err := client.Invoke(functionName, options)
        
        if err == nil && resp.Error == nil {
            return resp, nil
        }
        
        // Retry on network errors
        if _, ok := err.(*functions.FunctionsFetchError); ok {
            log.Printf("Retry %d/%d\n", i+1, maxRetries)
            time.Sleep(time.Duration(i+1) * time.Second)
            continue
        }
        
        // Don't retry on other errors
        return resp, err
    }
    
    return nil, fmt.Errorf("max retries exceeded")
}
```

### Complete Example: Multi-Region Failover

#### JavaScript

```javascript
const regions = ['us-east-1', 'eu-west-1', 'ap-southeast-1']

async function invokeWithFailover(functionName, options) {
  for (const region of regions) {
    const { data, error } = await client.functions.invoke(functionName, {
      ...options,
      region
    })
    
    if (!error) {
      return { data, error: null, region }
    }
    
    console.log(`Region ${region} failed, trying next...`)
  }
  
  return { data: null, error: new Error('All regions failed'), region: null }
}
```

#### Golang

```go
var regions = []functions.FunctionRegion{
    functions.FunctionRegionUsEast1,
    functions.FunctionRegionEuWest1,
    functions.FunctionRegionApSoutheast1,
}

func invokeWithFailover(client *functions.Client, functionName string, options *functions.InvokeOptions) (*functions.FunctionsResponse, functions.FunctionRegion, error) {
    for _, region := range regions {
        opts := *options
        opts.Region = string(region)
        
        resp, err := client.Invoke(functionName, &opts)
        
        if err == nil && resp.Error == nil {
            return resp, region, nil
        }
        
        log.Printf("Region %s failed, trying next...\n", region)
    }
    
    return nil, "", fmt.Errorf("all regions failed")
}
```

## Best Practices

### 1. Always Handle Errors

#### JavaScript

```javascript
const { data, error } = await client.functions.invoke('my-function')

// Always check error first
if (error) {
  handleError(error)
  return
}

// Safe to use data
processData(data)
```

#### Golang

```go
resp, err := client.Invoke("my-function", nil)

// Check both error and resp.Error
if err != nil {
    handleError(err)
    return
}

if resp.Error != nil {
    handleFunctionError(resp.Error)
    return
}

// Safe to use resp.Data
processData(resp.Data)
```

### 2. Use Timeouts

#### JavaScript

```javascript
const controller = new AbortController()
const timeoutId = setTimeout(() => controller.abort(), 5000)

try {
  const { data, error } = await client.functions.invoke('my-function', {
    signal: controller.signal
  })
  
  clearTimeout(timeoutId)
  // Process response
} catch (err) {
  // Handle timeout
}
```

#### Golang

```go
resp, err := client.Invoke("my-function", &functions.InvokeOptions{
    Timeout: 5000, // 5 seconds
})

// Timeout is handled automatically
```

### 3. Specify Content-Type for Streams

#### JavaScript

```javascript
await client.functions.invoke('my-function', {
  body: readableStream,
  headers: {
    'Content-Type': 'application/octet-stream'
  }
})
```

#### Golang

```go
client.Invoke("my-function", &functions.InvokeOptions{
    Body: ioReader,
    Headers: map[string]string{
        "Content-Type": "application/octet-stream",
    },
})
```

### 4. Use Type Assertions Safely in Go

```go
resp, err := client.Invoke("my-function", nil)
if err != nil {
    return err
}

// Safe type assertion
switch data := resp.Data.(type) {
case map[string]interface{}:
    // Handle JSON object
    log.Printf("JSON: %v\n", data)
case []byte:
    // Handle binary
    log.Printf("Binary: %d bytes\n", len(data))
case string:
    // Handle text
    log.Printf("Text: %s\n", data)
default:
    // Handle unexpected type
    log.Printf("Unexpected type: %T\n", data)
}
```

### 5. Reuse HTTP Client in Go

```go
// Create client once
httpClient := &http.Client{
    Timeout: 30 * time.Second,
    Transport: &http.Transport{
        MaxIdleConns:       10,
        IdleConnTimeout:    90 * time.Second,
    },
}

functionsClient := functions.NewClient(baseURL, &functions.ClientOptions{
    HTTPClient: httpClient,
})

// Reuse for all invocations
```

## Conclusion

The Golang implementation of the Supabase Functions client achieves full feature parity with the JavaScript implementation while providing Go-idiomatic patterns:

- **Type safety** with `FunctionRegion` constants
- **Explicit error handling** with specific error types
- **Flexible body handling** supporting io.Reader for streaming
- **Direct HTTP response access** for advanced use cases
- **Built-in timeout support** without manual controller management
- **Thread-safe operations** for concurrent usage

Both implementations provide a robust, production-ready client for invoking Supabase Edge Functions with comprehensive error handling, region selection, and support for multiple content types.
