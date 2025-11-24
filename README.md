# Supabase Go Client

> A comprehensive, production-ready Golang client for [Supabase](https://supabase.com) with full feature parity to [supabase-js](https://github.com/supabase/supabase-js).

[![Go Reference](https://pkg.go.dev/badge/github.com/rusmanplatd/supabase-go.svg)](https://pkg.go.dev/github.com/rusmanplatd/supabase-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/rusmanplatd/supabase-go)](https://goreportcard.com/report/github.com/rusmanplatd/supabase-go)

## Features

This client provides a complete Golang implementation of the Supabase platform with **98%+ feature parity** with the official JavaScript client. Built with Go best practices including type safety, context support, and goroutine-based concurrency.

### 🔐 Authentication ([pkg/auth](./pkg/auth))

- **Sign-in Methods**: Password, OAuth, OTP, Phone, SSO, ID Token, Anonymous, Web3 (Ethereum & Solana)
- **Multi-Factor Authentication**: TOTP, Phone, WebAuthn/Passkeys
- **Session Management**: Auto-refresh, custom storage, state change listeners
- **User Management**: Admin API, bulk operations, metadata updates
- **OAuth Server API**: Authorization details, grant management
- **Advanced**: PKCE flow, weak password detection, debug logging

[→ Read Auth Documentation](./pkg/auth/README.md)

### 🗄️ Database ([pkg/postgrest](./pkg/postgrest))

- **Query Builder**: Select, Insert, Update, Upsert, Delete
- **Filters**: Equality, comparison, pattern matching, logical operators, full-text search
- **Transforms**: Ordering, pagination, response format, query explanation
- **Advanced**: Schema switching, referenced tables, context cancellation, max affected rows
- **RPC Functions**: Call Postgres functions with typed parameters

[→ Read PostgREST Documentation](./pkg/postgrest/README.md)

### 📦 Storage ([pkg/storage](./pkg/storage))

- **Bucket Management**: Create, list, update, delete, empty buckets
- **File Operations**: Upload (with streaming), download, move, copy, delete
- **Signed URLs**: Temporary access, batch generation, signed uploads
- **Image Transformations**: Resize, format conversion, quality adjustment
- **Cross-Bucket Operations**: Move and copy files between buckets
- **Analytics Buckets**: Automatic analytics tracking (alpha)

[→ Read Storage Documentation](./pkg/storage/README.md)

### 🔄 Realtime ([pkg/realtime](./pkg/realtime))

- **WebSocket Channels**: Subscribe to real-time events
- **Broadcast**: Send and receive custom messages
- **Presence**: Track user presence across clients
- **Postgres Changes**: Listen to database insert, update, delete events
- **Connection Management**: Auto-reconnect, heartbeat, auth token sync

[→ Read Realtime Documentation](./pkg/realtime/README.md)

### ⚡ Edge Functions ([pkg/functions](./pkg/functions))

- **Function Invocation**: Call Supabase Edge Functions
- **Request Types**: JSON, text, binary, streaming (io.Reader)
- **Response Parsing**: Automatic content-type detection
- **Error Handling**: Comprehensive error types (HTTP, relay, network, timeout)
- **Regional Deployment**: Multi-region support

[→ Read Functions Documentation](./pkg/functions/README.md)

## Installation

```bash
go get github.com/rusmanplatd/supabase-go
```

Requirements: Go 1.21 or higher

## Quick Start

```go
package main

import (
    "fmt"
    "log"

    "github.com/rusmanplatd/supabase-go"
)

func main() {
    // Initialize the Supabase client
    client, err := supabase.NewClient(
        "https://xyzcompany.supabase.co",
        "public-anon-key",
        nil, // use default options
    )
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()

    // Authentication
    session, err := client.Auth.SignInWithPassword(&supabase.SignInWithPasswordRequest{
        Email:    "user@example.com",
        Password: "your-password",
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Logged in as: %s\n", session.User.Email)

    // Database query
    type User struct {
        ID    string `json:"id"`
        Name  string `json:"name"`
        Email string `json:"email"`
    }
    
    var users []User
    _, err = client.From("users").
        Select("*").
        Eq("status", "active").
        Order("created_at", &supabase.OrderOptions{Ascending: false}).
        Limit(10).
        Execute(&users)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Found %d active users\n", len(users))

    // Storage
    downloadResp, err := client.Storage.From("avatars").Download("user-avatar.png", nil)
    if err != nil {
        log.Fatal(err)
    }
    defer downloadResp.Body.Close()
    fmt.Println("Downloaded avatar successfully")

    // Edge Functions
    resp, err := client.Functions().Invoke("hello-world", &supabase.InvokeOptions{
        Body: map[string]interface{}{"name": "Ada"},
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Function response: %s\n", resp.Data)

    // Realtime
    channel := client.Channel("public:posts", nil)
    channel.On("INSERT", func(payload supabase.Payload) {
        fmt.Printf("New post: %v\n", payload.Record)
    })
    channel.Subscribe()
}
```

## Configuration

The client supports extensive configuration options:

```go
client, err := supabase.NewClient(
    "https://xyzcompany.supabase.co",
    "public-anon-key",
    &supabase.ClientOptions{
        // HTTP Client
        HTTPClient: &http.Client{Timeout: 10 * time.Second},
        
        // Custom Headers
        Headers: map[string]string{
            "X-Custom-Header": "value",
        },
        
        // Auth Configuration
        AutoRefreshToken:   true,  // Auto-refresh expired tokens
        PersistSession:     true,  // Persist session to storage
        DetectSessionInURL: true,  // Detect session from URL fragments
        StorageKey:         "sb-auth-token", // Custom storage key
        
        // Database Configuration
        Schema: "public", // Default schema
        DB: &supabase.DBOptions{
            Schema: "custom_schema",
        },
        
        // Realtime Configuration
        RealtimeHeartbeatInterval: 30000, // 30 seconds
        RealtimeTimeout:           10000, // 10 seconds
        
        // Global Configuration
        Global: &supabase.GlobalOptions{
            Headers: map[string]string{
                "X-Global-Header": "value",
            },
        },
        
        // Custom Auth Token Callback
        AccessToken: func() (string, error) {
            // Return custom access token
            return getCustomToken(), nil
        },
        
        // Debug Logging
        Debug: true,
    },
)
```

## Architecture

The client follows a modular architecture with five main components:

```
supabase-go/
├── client.go              # Main client with unified API
├── pkg/
│   ├── auth/             # Authentication & user management
│   ├── postgrest/        # Database queries via PostgREST
│   ├── storage/          # File storage operations
│   ├── realtime/         # WebSocket-based real-time subscriptions
│   └── functions/        # Edge function invocations
└── examples/             # Comprehensive examples
```

Each package can be used independently or through the unified main client.

### Main Client Methods

The main `Client` provides convenient access to all sub-clients:

```go
// Database operations
client.From("table")          // Query builder
client.Schema("schema")       // Switch schema
client.Rpc("function", args)  // Call RPC function

// Realtime operations
client.Channel("channel-name", options) // Create channel
client.GetChannels()                    // List all channels
client.RemoveChannel(channel)           // Remove specific channel
client.RemoveAllChannels()              // Remove all channels

// Edge Functions (getter pattern)
client.Functions()  // Get Functions client with current auth

// Direct sub-client access
client.Auth      // Auth client
client.DB        // PostgREST client
client.Storage   // Storage client
client.Realtime  // Realtime client
```

## Examples

The [examples](./examples) directory contains comprehensive examples for all features:

### Authentication
- [Basic Auth](./examples/auth) - Sign up, sign in, sign out
- [MFA](./examples/mfa) - Multi-factor authentication (TOTP, Phone, WebAuthn)
- [Web3](./examples/web3) - Ethereum and Solana authentication
- [WebAuthn/Passkeys](./examples/webauthn_passkey) - Passwordless authentication
- [Admin](./examples/admin) - User management and admin operations
- [Session](./examples/session) - Session management and refresh

### Database
- [PostgREST](./examples/postgrest) - Basic CRUD operations
- [Advanced Filters](./examples/advanced_filters) - Complex queries and filters
- [Database](./examples/database) - Schema switching, RPC functions

### Storage
- [Storage](./examples/storage) - File upload, download, signed URLs
- [Storage Analytics](./examples/storage_analytics.go) - Analytics bucket tracking

### Realtime
- [Realtime](./examples/realtime) - Channels, broadcast, presence, Postgres changes

### Edge Functions
- [Functions](./examples/functions) - Function invocation, different body types

### Client
- [Client](./examples/client) - Main client initialization and usage

## Feature Parity

See [FEATURE_PARITY.md](./FEATURE_PARITY.md) for a detailed comparison with supabase-js.

| Component       | Feature Parity | Status           |
| --------------- | -------------- | ---------------- |
| **Auth**        | 98%            | ✅ Complete      |
| **PostgREST**   | 98%            | ✅ Complete      |
| **Storage**     | 98%            | ✅ Complete      |
| **Realtime**    | 95%            | ✅ Complete      |
| **Functions**   | 98%            | ✅ Complete      |
| **Main Client** | 99%            | ✅ Complete      |

## Go-Specific Advantages

This client leverages Go's strengths:

1. **🔒 Type Safety** - Compile-time type checking and strong typing
2. **⚡ Performance** - Efficient memory usage and fast execution
3. **🔄 Concurrency** - Goroutines for auto-refresh and background tasks
4. **📝 Context Support** - Native `context.Context` for cancellation and timeouts
5. **📤 Streaming** - `io.Reader` support for efficient file handling
6. **🔐 Thread Safety** - Mutex-protected shared state
7. **🎯 Idiomatic** - Follows Go best practices and conventions

## Documentation

Each package contains detailed documentation:

- [Auth README](./pkg/auth/README.md) - Authentication methods, MFA, OAuth, Web3
- [PostgREST README](./pkg/postgrest/README.md) - Query building, filters, transforms
- [Storage README](./pkg/storage/README.md) - File operations, signed URLs, transformations
- [Realtime README](./pkg/realtime/README.md) - Channels, broadcast, presence
- [Functions README](./pkg/functions/README.md) - Edge function invocation

Additionally, all types and methods have comprehensive inline documentation accessible via `go doc`:

```bash
# View package documentation
go doc github.com/rusmanplatd/supabase-go

# View specific type
go doc github.com/rusmanplatd/supabase-go/pkg/auth.Client

# View specific method
go doc github.com/rusmanplatd/supabase-go/pkg/auth.Client.SignInWithPassword
```

## Error Handling

The client provides typed errors for better error handling:

```go
// Main client errors
var (
    ErrInvalidURL    = errors.New("invalid Supabase URL")
    ErrMissingAPIKey = errors.New("missing API key")
)

// Auth errors
if err != nil {
    if errors.Is(err, auth.ErrSessionNotFound) {
        // Handle missing session
    } else if errors.Is(err, auth.ErrInvalidCredentials) {
        // Handle invalid credentials
    }
}

// PostgREST errors
if err != nil {
    var pgErr *postgrest.Error
    if errors.As(err, &pgErr) {
        fmt.Printf("PostgREST error: %s (code: %s)\n", pgErr.Message, pgErr.Code)
    }
}

// Storage errors
if err != nil {
    var storageErr *storage.StorageError
    if errors.As(err, &storageErr) {
        fmt.Printf("Storage error: %s (%d)\n", storageErr.Message, storageErr.StatusCode)
    }
}

// Functions errors
if err != nil {
    switch e := err.(type) {
    case *functions.FunctionsError:
        fmt.Printf("Function error: %s\n", e.Message)
    case *functions.FunctionsRelayError:
        fmt.Printf("Relay error: %s\n", e.Message)
    case *functions.FunctionsHTTPError:
        fmt.Printf("HTTP error: %d\n", e.StatusCode)
    }
}
```

## Thread Safety

The client is designed to be thread-safe:

- **Auth Client**: Session state is protected by mutexes, safe for concurrent access
- **PostgREST Client**: Immutable query builders, safe for concurrent queries
- **Storage Client**: Stateless operations, fully concurrent
- **Realtime Client**: Thread-safe channel management and event handling
- **Functions Client**: Stateless operations, fully concurrent

```go
// Safe to use from multiple goroutines
var wg sync.WaitGroup
for i := 0; i < 10; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        
        var users []User
        _, err := client.From("users").
            Select("*").
            Eq("id", id).
            Execute(&users)
        if err != nil {
            log.Printf("Error: %v", err)
        }
    }(i)
}
wg.Wait()
```

## Testing

The project includes comprehensive tests:

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific package tests
go test ./pkg/auth
go test ./pkg/postgrest
go test ./pkg/storage
go test ./pkg/realtime
go test ./pkg/functions

# Run with verbose output
go test -v ./...
```

## Contributing

Contributions are welcome! This project aims to maintain full feature parity with supabase-js while following Go best practices.

### Development Guidelines

1. **Feature Parity**: New features should match supabase-js behavior
2. **Naming**: Use 1:1 naming conventions with supabase-js
3. **Documentation**: Add inline documentation and update READMEs
4. **Tests**: Include comprehensive tests for new features
5. **Examples**: Add examples demonstrating new functionality
6. **Type Safety**: Leverage Go's type system
7. **Idiomatic Go**: Follow Go best practices and conventions

## Roadmap

The client is currently **production-ready** with comprehensive feature parity. Future enhancements may include:

- [x] [Enhanced schema type generation](./tools/schema-gen) (experimental)
- [x] [Additional real-world examples](./examples)
  - [E-Commerce](./examples/ecommerce)
  - [Blog CMS](./examples/blog-cms)
  - [Chat App](./examples/chat-app)
  - [File Sharing](./examples/file-sharing)
- [x] [Performance benchmark suite](./benchmarks)
- [x] [Expanded integration test suite](./tests/integration)
- [x] [Code generation from Supabase schema](./tools/codegen)

## Resources

- [Supabase Documentation](https://supabase.com/docs)
- [supabase-js Reference](https://supabase.com/docs/reference/javascript/introduction)
- [Go Package Documentation](https://pkg.go.dev/github.com/rusmanplatd/supabase-go)

## License

This project is licensed under the MIT License.

## Acknowledgments

This client is built to match the API and behavior of [supabase-js](https://github.com/supabase/supabase-js), the official JavaScript client maintained by Supabase.

---

**Built with ❤️ for the Go and Supabase communities**
