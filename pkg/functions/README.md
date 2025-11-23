# Supabase Functions - Go Client

Go client for invoking Supabase Edge Functions with full feature parity with [`supabase-js`](https://github.com/supabase/supabase-js).

## Features

- ✅ **Simple function invocation** - Call your Edge Functions with ease
- ✅ **Multiple body types** - JSON, string, bytes, io.Reader support
- ✅ **Region selection** - 14 regions available for optimal performance
- ✅ **Error handling** - Specific error types (fetch, relay, HTTP)
- ✅ **Custom headers** - Full header customization support
- ✅ **Timeout control** - Per-request timeout configuration
- ✅ **HTTP methods** - GET, POST, PUT, PATCH, DELETE support
- ✅ **Response metadata** - Access to full HTTP response including headers

## Installation

```bash
go get github.com/rusmanplatd/supabase-go
```

## Quick Start

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/rusmanplatd/supabase-go/pkg/functions"
)

func main() {
    // Create a new functions client
    client := functions.NewClient(
        "https://your-project.supabase.co/functions/v1",
        &functions.ClientOptions{
            Headers: map[string]string{
                "Authorization": "Bearer your-anon-key",
            },
        },
    )

    // Invoke a function
    resp, err := client.Invoke("hello-world", &functions.InvokeOptions{
        Body: map[string]interface{}{
            "name": "Functions",
        },
    })

    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Response: %v\n", resp.Data)
}
```

## Usage Examples

### Basic Invocation

```go
// Simple POST with JSON body
resp, err := client.Invoke("my-function", &functions.InvokeOptions{
    Body: map[string]string{
        "message": "Hello!",
    },
})
```

### Using SetAuth

```go
// Update authorization token
client.SetAuth("new-jwt-token")

resp, err := client.Invoke("protected-function", nil)
```

### Different Body Types

```go
// JSON body (default)
client.Invoke("echo", &functions.InvokeOptions{
    Body: map[string]interface{}{
        "key": "value",
    },
})

// Plain text
client.Invoke("echo", &functions.InvokeOptions{
    Body: "plain text message",
})

// Binary data
client.Invoke("upload", &functions.InvokeOptions{
    Body: []byte{0x48, 0x65, 0x6C, 0x6C, 0x6F},
})

// io.Reader (streaming)
reader := strings.NewReader("streamed content")
client.Invoke("process-stream", &functions.InvokeOptions{
    Body: reader,
    Headers: map[string]string{
        "Content-Type": "text/plain",
    },
})
```

### Region Selection

```go
// Set default region in client
client := functions.NewClient(url, &functions.ClientOptions{
    Region: string(functions.FunctionRegionUsEast1),
})

// Override region per invocation
resp, err := client.Invoke("my-function", &functions.InvokeOptions{
    Region: string(functions.FunctionRegionEuWest1),
    Body: map[string]string{"data": "from Europe"},
})
```

#### Available Regions

- `FunctionRegionAny` - Automatic routing (default)
- `FunctionRegionApNortheast1` - Tokyo
- `FunctionRegionApNortheast2` - Seoul
- `FunctionRegionApSouth1` - Mumbai
- `FunctionRegionApSoutheast1` - Singapore
- `FunctionRegionApSoutheast2` - Sydney
- `FunctionRegionCaCentral1` - Canada
- `FunctionRegionEuCentral1` - Frankfurt
- `FunctionRegionEuWest1` - Ireland
- `FunctionRegionEuWest2` - London
- `FunctionRegionEuWest3` - Paris
- `FunctionRegionSaEast1` - São Paulo
- `FunctionRegionUsEast1` - N. Virginia
- `FunctionRegionUsWest1` - N. California
- `FunctionRegionUsWest2` - Oregon

### Error Handling

```go
resp, err := client.Invoke("my-function", nil)

if err != nil {
    switch e := err.(type) {
    case *functions.FunctionsFetchError:
        // Network/fetch error
        fmt.Printf("Network error: %s\n", e.Message)
    case *functions.FunctionsRelayError:
        // Relay error (can't reach function)
        fmt.Printf("Relay error: %s (status: %d)\n", 
            e.Message, e.Response.StatusCode)
    case *functions.FunctionsHttpError:
        // HTTP error (non-2xx)
        fmt.Printf("HTTP error: %s (status: %d)\n", 
            e.Message, e.Response.StatusCode)
    }
    return
}

// Check response
if resp.Error != nil {
    fmt.Printf("Function error: %v\n", resp.Error)
}
```

### Custom Headers

```go
resp, err := client.Invoke("my-function", &functions.InvokeOptions{
    Headers: map[string]string{
        "X-Custom-Header": "custom-value",
        "Accept-Language": "en-US",
    },
    Body: map[string]string{"data": "value"},
})
```

### Timeout

```go
// Set timeout in milliseconds
resp, err := client.Invoke("slow-function", &functions.InvokeOptions{
    Timeout: 5000, // 5 seconds
    Body: map[string]string{"task": "long-running"},
})
```

### HTTP Methods

```go
// GET request
resp, err := client.Invoke("get-data", &functions.InvokeOptions{
    Method: "GET",
})

// PUT request
resp, err := client.Invoke("update-resource", &functions.InvokeOptions{
    Method: "PUT",
    Body: map[string]string{"id": "123"},
})

// DELETE request
resp, err := client.Invoke("delete-resource", &functions.InvokeOptions{
    Method: "DELETE",
})
```

### Response Metadata

```go
resp, err := client.Invoke("my-function", nil)

if err == nil && resp.Response != nil {
    // Access HTTP status
    fmt.Printf("Status: %d\n", resp.Response.StatusCode)
    
    // Access response headers
    contentType := resp.Response.Header.Get("Content-Type")
    customHeader := resp.Response.Header.Get("X-Custom-Response")
    
    // List all headers
    for key, values := range resp.Response.Header {
        for _, value := range values {
            fmt.Printf("%s: %s\n", key, value)
        }
    }
}
```

## API Reference

### Types

#### `ClientOptions`

```go
type ClientOptions struct {
    HTTPClient *http.Client           // Custom HTTP client
    Headers    map[string]string      // Default headers for all requests
    Region     string                 // Default region
}
```

#### `InvokeOptions`

```go
type InvokeOptions struct {
    Headers map[string]string  // Request headers (override client headers)
    Method  string             // HTTP method (default: "POST")
    Body    interface{}        // Request body (JSON, string, []byte, io.Reader)
    Region  string             // Function region (override client region)
    Timeout int                // Timeout in milliseconds
}
```

#### `FunctionsResponse`

```go
type FunctionsResponse struct {
    Data     interface{}     // Response data
    Error    error           // Error if any
    Response *http.Response  // Full HTTP response
}
```

### Error Types

#### `FunctionsError`

Base error type for all function errors.

```go
type FunctionsError struct {
    Message string
    Name    string
    Context interface{}
}
```

#### `FunctionsFetchError`

Thrown when the network request fails.

```go
type FunctionsFetchError struct {
    FunctionsError
}
```

#### `FunctionsRelayError`

Thrown when the Supabase relay cannot reach the Edge Function.

```go
type FunctionsRelayError struct {
    FunctionsError
    Response *http.Response
}
```

#### `FunctionsHttpError`

Thrown when the Edge Function returns a non-2xx status code.

```go
type FunctionsHttpError struct {
    FunctionsError
    Response *http.Response
}
```

### Methods

#### `NewClient(url string, options *ClientOptions) *Client`

Creates a new Functions client.

#### `(c *Client) SetAuth(token string)`

Updates the authorization token.

#### `(c *Client) Invoke(functionName string, options *InvokeOptions) (*FunctionsResponse, error)`

Invokes an Edge Function.

## Content Type Handling

The client automatically handles different content types:

- **application/json** - Automatically parsed as JSON
- **application/octet-stream** - Returned as `[]byte`
- **application/pdf** - Returned as `[]byte`
- **text/plain** - Returned as `string`
- **text/event-stream** - Returned as `string`
- **multipart/form-data** - Returned as `[]byte`
- **Other** - Returned as `string` by default

## Header Priority

Headers are applied in the following order (later overrides earlier):

1. Client-level headers (from `ClientOptions`)
2. Headers set via `SetAuth()`
3. Request-level headers (from `InvokeOptions`)

## Examples

See the [examples/functions](../../examples/functions) directory for complete working examples:

- [`basic.go`](../../examples/functions/basic.go) - Basic function invocation
- [`error_handling.go`](../../examples/functions/error_handling.go) - Error type detection and handling
- [`regions.go`](../../examples/functions/regions.go) - Region selection
- [`body_types.go`](../../examples/functions/body_types.go) - Different request/response body types
- [`advanced.go`](../../examples/functions/advanced.go) - Timeouts, retries, and advanced usage

## Testing

Run the test suite:

```bash
go test -v ./pkg/functions/...
```

Run tests with coverage:

```bash
go test -v -cover ./pkg/functions/...
```

## Comparison with supabase-js

This Go implementation provides 1:1 feature parity with the TypeScript `supabase-js` functions client:

| Feature | supabase-js | supabase-go |
|---------|-------------|-------------|
| Function invocation | ✅ | ✅ |
| Body types (JSON, string, binary) | ✅ | ✅ |
| Custom headers | ✅ | ✅ |
| Region selection | ✅ | ✅ |
| Error types (Fetch, Relay, HTTP) | ✅ | ✅ |
| Timeout support | ✅ | ✅ |
| HTTP methods | ✅ | ✅ |
| Response metadata | ✅ | ✅ |
| SetAuth | ✅ | ✅ |
| FormData support | ✅ | ⚠️ (via io.Reader) |
| AbortSignal | ✅ | ⚠️ (via Timeout) |

## License

MIT
