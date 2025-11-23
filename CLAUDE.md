# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repository Overview

This is **supabase-go**, a comprehensive Golang client library for Supabase providing idiomatic Go interfaces for authentication, database operations, storage, edge functions, and real-time subscriptions. It maintains 1:1 API naming parity with the official `@supabase/supabase-js` TypeScript client.

## Development Commands

### Build and Dependencies

```bash
# Build the library
go build ./...

# Install dependencies
go mod tidy

# Verify dependencies
go mod verify
```

### Testing

```bash
# Run unit tests
go test ./pkg/... -v

# Run specific package tests
go test ./pkg/auth -v
go test ./pkg/postgrest -v
go test ./pkg/storage -v
go test ./pkg/realtime -v
go test ./pkg/functions -v

# Run with coverage
go test ./pkg/... -cover

# Run integration tests (requires Supabase project credentials)
export SUPABASE_URL="https://your-project.supabase.co"
export SUPABASE_KEY="your-anon-key"
go test ./tests/integration/... -v
```

### Code Quality

```bash
# Format code
go fmt ./...

# Run linter (requires golangci-lint)
golangci-lint run

# Vet code for potential issues
go vet ./...
```

### Examples

```bash
# Run authentication example
go run examples/auth/main.go

# Run database example
go run examples/database/main.go

# Run storage example
go run examples/storage/main.go

# Run advanced filters example
go run examples/advanced_filters/main.go

# Run MFA example
go run examples/mfa/main.go

# Run Web3 example
go run examples/web3/main.go

# Run admin example
go run examples/admin/main.go
```

## Architecture and Code Structure

### Core Components

This Go implementation follows a modular architecture with separate packages for each Supabase service:

- **`client.go`** - Main Supabase client that orchestrates all sub-clients
- **`pkg/auth/`** - Authentication client with complete auth, MFA, Web3, OAuth, and Admin APIs
- **`pkg/postgrest/`** - PostgREST client with full query builder and filtering capabilities
- **`pkg/storage/`** - Storage client with file operations, analytics, and transformation support
- **`pkg/realtime/`** - Real-time WebSocket client for subscriptions
- **`pkg/functions/`** - Edge Functions invocation client

### Main Client Architecture

The main `Client` struct in [`client.go`](client.go) uses composition pattern:

- Each sub-client (Auth, DB, Storage, Functions, Realtime) is independently initialized
- Shared HTTP client and headers are passed to all sub-clients
- Helper methods provide convenient access (e.g., `client.From()` → `client.DB.From()`)
- **Functions uses getter pattern**: `client.Functions()` returns a new instance on each call (matching supabase-js)
- **Auth-Realtime sync**: Auth state changes automatically update realtime WebSocket authentication

### Client Initialization Features

**Automatic Auth-Realtime Synchronization:**
- When users sign in, the realtime client automatically receives the auth token
- Token refreshes propagate to realtime automatically
- Sign out clears realtime authentication
- Matches supabase-js `_listenForAuthEvents` and `_handleTokenChanged` behavior

**Functions Getter Pattern:**
- `Functions()` is a method, not a field
- Returns fresh instance with current headers on each call
- Prevents stale configuration issues
- Usage: `client.Functions().Invoke(...)`

### Sub-Client Patterns

All sub-clients follow consistent patterns:

- **Constructor**: `NewClient(url, options)`
- **Options struct**: Optional configuration with HTTP client, headers, etc.
- **Error handling**: Return `(result, error)` tuples following Go conventions
- **Method naming**: 1:1 parity with JavaScript/TypeScript APIs (capitalized for Go export)

### Authentication (`pkg/auth/`)

The most comprehensive package with modular APIs:

- **Core Client**: Basic auth operations (sign up/in/out, session management)
- **Admin API**: Server-side user management (requires service role key)
- **MFA API**: Multi-factor authentication (TOTP, Phone, WebAuthn)
- **Web3 API**: Ethereum and Solana wallet authentication
- **OAuth Server API**: OAuth consent and grant management
- **PKCE helpers**: Proof Key for Code Exchange implementation

Key features:

- Thread-safe session management with mutex protection
- Automatic token refresh via goroutines when enabled
- Custom storage interface for session persistence
- Retry logic with exponential backoff for transient failures

### PostgREST (`pkg/postgrest/`)

Sophisticated query builder with three-tier inheritance:

- **Builder** → **TransformBuilder** → **FilterBuilder**

Comprehensive filtering support:

- Basic filters: `Eq`, `Neq`, `Gt`, `Gte`, `Lt`, `Lte`
- Pattern matching: `Like`, `Ilike`, `LikeAllOf`, `LikeAnyOf`
- Regex: `RegexMatch`, `RegexIMatch`
- Array operations: `In`, `Contains`, `ContainedBy`, `Overlaps`
- Full-text search: `TextSearch` with multiple configurations
- Logical operators: `Not`, `Or`, `Filter`, `Match`

Advanced features:

- RPC function calls with GET/POST support
- Referenced table operations for joins
- Format conversions (CSV, GeoJSON)
- Query analysis with EXPLAIN
- Context-based cancellation

### Storage (`pkg/storage/`)

Complete file management with advanced features:

- **Bucket operations**: CRUD operations with metadata and search
- **File operations**: Upload, download, move, copy, delete with transformations
- **Analytics buckets**: Alpha feature using Apache Iceberg format
- **Signed URLs**: Create signed URLs for temporary access
- **Image transformations**: Resize, quality control, format conversion

Key capabilities:

- Cursor-based pagination with `ListV2()`
- Cross-bucket operations
- Metadata and custom headers support
- Public URL generation
- Duplex streaming for large files

### Realtime (`pkg/realtime/`)

WebSocket-based real-time subscriptions:

- Channel-based subscriptions with presence
- Postgres changes event handling
- Broadcast messages
- Connection management with heartbeat

### Functions (`pkg/functions/`)

Edge Functions invocation:

- HTTP request forwarding with proper headers
- Timeout and region configuration
- JSON body marshaling/unmarshaling

## API Design Principles

### 1:1 JavaScript Parity

The Go implementation maintains method naming parity with `@supabase/supabase-js`:

```go
// JavaScript: supabase.from('users').select('*').eq('active', true)
resp, err := client.From("users").
    Select("*", nil).
    Eq("active", true).
    Execute()
```

### Idiomatic Go Patterns

- **Error handling**: Explicit `(result, error)` returns
- **Optional fields**: Pointer types to distinguish zero from unset
- **Context support**: Cancellation via `context.Context`
- **Interface-based design**: Customizable HTTP clients and storage

### Builder Pattern

Used extensively for query construction:

```go
// PostgREST queries
query := client.From("posts").
    Select("title,author:users(name)", nil).
    Not("status", "eq", "draft").
    Order("created_at", &postgrest.OrderOptions{Ascending: false}).
    Limit(20)

// Storage options
options := &storage.FileOptions{
    ContentType: &contentType,
    Upsert:      &upsert,
    Metadata:    metadata,
}
```

## Testing Strategy

### Unit Tests

- Located in each package (e.g., `pkg/auth/*_test.go`)
- Mock external dependencies (HTTP clients, WebSocket connections)
- Test public APIs thoroughly with edge cases

### Integration Tests

- Require live Supabase project credentials
- Test actual API interactions
- Located in `tests/integration/` (when present)

### Example Tests

All examples in `examples/` directory are functional and can be run as tests or demonstrations.

## Key Implementation Details

### Session Management

- Thread-safe with `sync.RWMutex`
- Automatic background refresh via goroutines
- Custom storage interface for persistence
- Graceful cleanup with `defer client.Close()`

### Error Handling

Consistent error types across packages:

- `*AuthError` for authentication errors
- `*StorageError` for storage operations
- `*HTTPError` for HTTP response errors
- Custom error wrapping with context

### Concurrency

- All public APIs are goroutine-safe
- Shared state protected by mutexes
- Background operations use proper lifecycle management

### HTTP Client Configuration

Shared HTTP client with:

- Configurable timeouts
- Custom headers support
- Retry logic for transient failures
- Proper connection reuse

## When Making Changes

### For Bug Fixes

1. Reproduce the issue with a test case
2. Fix the root cause in the appropriate package
3. Update examples if the fix affects public APIs
4. Run full test suite

### For New Features

1. Implement in the relevant `pkg/` subdirectory
2. Follow existing naming conventions and patterns
3. Add comprehensive tests
4. Update examples to demonstrate usage
5. Ensure 1:1 JavaScript parity where applicable

### For Authentication Changes

The auth package is complex - be extra careful with:

- Session management thread safety
- Auto-refresh goroutine lifecycle
- Token storage and retrieval
- MFA factor management
- Web3 signature verification

### For PostgREST Changes

Maintain backward compatibility in:

- Query builder method signatures
- Filter behavior and SQL generation
- Response format and structure
- Error handling patterns

## Security Considerations

- **API Keys**: Never commit hardcoded API keys
- **Session Storage**: Use secure storage for session persistence
- **Token Handling**: Proper JWT validation and refresh
- **Input Validation**: Sanitize all user inputs
- **HTTPS**: Always use HTTPS in production

## Performance Notes

- **Connection Reuse**: HTTP client properly reuses connections
- **Memory Management**: Close clients to cleanup goroutines
- **Bulk Operations**: Use batch operations where available
- **Context Usage**: Use timeouts for long-running operations

## Common Patterns

### Client Initialization

```go
client, err := supabase.NewClient(
    "https://your-project.supabase.co",
    "your-anon-key",
    &supabase.ClientOptions{
        HTTPClient: &http.Client{Timeout: 60 * time.Second},
        Headers: map[string]string{
            "X-Custom-Header": "value",
        },
        Schema:             "public",
        AutoRefreshToken:   true,
        PersistSession:     true,
        DetectSessionInURL: true,
    },
)
defer client.Close() // Important for cleanup
```

### Error Handling

```go
result, err := client.From("users").Select("*", nil).Execute()
if err != nil {
    // Handle error
    if httpErr, ok := err.(*postgrest.HTTPError); ok {
        // Handle HTTP-specific error
    }
    return err
}
// Use result
```

### Database Queries

```go
// Simple query
resp, err := client.From("users").
    Select("*", nil).
    Eq("active", true).
    Limit(10).
    Execute()

// Advanced query with joins and filters
resp, err = client.From("posts").
    Select("id,title,author:users(name,email)", nil).
    Not("status", "eq", "draft").
    Or("featured.eq.true,priority.gte.5").
    Order("created_at", &postgrest.OrderOptions{Ascending: false}).
    Limit(20).
    Execute()
```

### Authentication Flow

```go
// Sign up
authResp, err := client.Auth.SignUp("user@example.com", "password", nil)
if err != nil {
    return err
}

// Sign in
authResp, err = client.Auth.SignInWithPassword("user@example.com", "password")
if err != nil {
    return err
}

// Get current session
session, err := client.Auth.GetSession()
if err != nil {
    return err
}
```

### File Operations

```go
// Upload file
file, _ := os.Open("avatar.jpg")
defer file.Close()

uploadResp, err := client.Storage.From("avatars").
    Upload("user123/avatar.jpg", file, &storage.FileOptions{
        ContentType: "image/jpeg",
        Upsert:      true,
    })

// Download with transformations
data, err := client.Storage.From("avatars").
    Download("user123/avatar.jpg", &storage.DownloadOptions{
        Transform: &storage.TransformOptions{
            Width:   &width,
            Height:  &height,
            Quality: &quality,
        },
    })
```

This Go implementation provides comprehensive Supabase functionality while maintaining idiomatic Go patterns and 1:1 API compatibility with the JavaScript/TypeScript client.
