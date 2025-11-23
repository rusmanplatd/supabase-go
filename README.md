# Supabase Go Client

A comprehensive Golang client library for [Supabase](https://supabase.com), providing idiomatic Go interfaces for authentication, database operations, storage, edge functions, and real-time subscriptions.

## Features

- **🔐 Authentication** - Complete auth support including sign up, sign in (password, OAuth, phone, OTP, SSO, anonymous), session management, and user updates
- **👤 Admin API** - Server-side user management with service role key (list, create, update, delete users)
- **📊 Database** - Full PostgREST integration with query builder, comprehensive filtering, and advanced operators
- **📁 Storage** - File upload/download, bucket management, signed URLs, and image transformations
- **⚡ Functions** - Edge function invocation with timeout and region support
- **🔄 Realtime** - WebSocket-based real-time subscriptions with channels, presence, and postgres changes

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
    
    supabase "github.com/rusmanplatd/supabase-go"
)

func main() {
    // Create a new Supabase client
    client, err := supabase.NewClient(
        "https://your-project.supabase.co",
        "your-anon-key",
        nil, // use default options
    )
    if err != nil {
        log.Fatal(err)
    }
    
    // Query the database
    resp, err := client.From("users").
        Select("*", nil).
        Eq("status", "active").
        Limit(10).
        Execute()
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Data: %+v\n", resp.Data)
}
```

## Usage

### Authentication

```go
// Sign up a new user
authResp, err := client.Auth.SignUp("user@example.com", "password", nil)
if err != nil {
    log.Fatal(err)
}

// Sign in with password
authResp, err = client.Auth.SignInWithPassword("user@example.com", "password")
if err != nil {
    log.Fatal(err)
}

// Sign in with phone
authResp, err = client.Auth.SignInWithPhone("+1234567890", "password")
if err != nil {
    log.Fatal(err)
}

// Sign in with OTP
authResp, err = client.Auth.SignInWithOtp(&auth.SignInWithOtpParams{
    Email: "user@example.com",
    CreateUser: true,
})
if err != nil {
    log.Fatal(err)
}

// Sign in with SSO
ssoResp, err := client.Auth.SignInWithSSO(&auth.SignInWithSSOParams{
    ProviderId: "google",
})
if err != nil {
    log.Fatal(err)
}

// Get current session
session, err := client.Auth.GetSession()
if err != nil {
    log.Fatal(err)
}

// Sign out
err = client.Auth.SignOut()
```

### Admin API (Server-side only)

```go
// List all users
userList, err := client.Auth.Admin.ListUsers(&auth.ListUsersParams{
    Page: 1,
    PerPage: 10,
})
if err != nil {
    log.Fatal(err)
}

// Create a new user
newUser, err := client.Auth.Admin.CreateUser(&auth.AdminUserAttributes{
    Email: "admin-created@example.com",
    Password: "password",
    EmailConfirm: true,
})
if err != nil {
    log.Fatal(err)
}

// Update user by ID
userId := newUser.ID // Assuming newUser was created above
updated, err := client.Auth.Admin.UpdateUserById(userId, &auth.AdminUserAttributes{
    UserMetadata: map[string]interface{}{"role": "admin"},
})
if err != nil {
    log.Fatal(err)
}

// Delete user
deleted, err := client.Auth.Admin.DeleteUser(userId, false)
if err != nil {
    log.Fatal(err)
}

// Generate magic link
link, err := client.Auth.Admin.GenerateLink(&auth.GenerateLinkParams{
    Type: "magiclink",
    Email: "user@example.com",
})
if err != nil {
    log.Fatal(err)
}
```

### Database Operations

```go
// Select with filters
resp, err := client.From("posts").
    Select("id, title, content, author:users(name)", nil).
    Eq("published", "true").
    Order("created_at", &postgrest.OrderOptions{Ascending: false}).
    Limit(20).
    Execute()

// Advanced filters
resp, err = client.From("posts").
    Select("*", nil).
    Not("status", "eq", "draft").
    Or("featured.eq.true,priority.gte.5").
    Contains("tags", []string{"golang", "supabase"}).
    TextSearch("content", "search query", &postgrest.TextSearchOptions{
        Type: "websearch",
        Config: "english",
    }).
    Execute()

// Insert data
newPost := map[string]interface{}{
    "title":   "Hello World",
    "content": "This is my first post",
    "user_id": "123",
}
resp, err = client.From("posts").
    Insert(newPost, nil).
    Execute()

// Update data
updates := map[string]interface{}{
    "title": "Updated Title",
}
resp, err = client.From("posts").
    Update(updates, nil).
    Eq("id", "1").
    Execute()

// Delete data
resp, err = client.From("posts").
    Delete(nil).
    Eq("id", "1").
    Execute()

// Call RPC function
resp, err = client.Rpc("get_user_stats", map[string]interface{}{
    "user_id": "123",
}, nil).Execute()
```

### Storage

```go
// Upload a file
file, _ := os.Open("avatar.jpg")
defer file.Close()

uploadResp, err := client.Storage.From("avatars").
    Upload("user123/avatar.jpg", file, &storage.UploadOptions{
        ContentType: "image/jpeg",
        Upsert:      true,
    })

// Download a file
data, err := client.Storage.From("avatars").
    Download("user123/avatar.jpg")

// Create signed URL
signedURL, err := client.Storage.From("avatars").
    CreateSignedURL("user123/avatar.jpg", 3600, nil)

// Get public URL
publicURL, err := client.Storage.From("avatars").
    GetPublicURL("user123/avatar.jpg", nil)

// List files
files, err := client.Storage.From("avatars").
    List("user123/", &storage.ListOptions{
        Limit: 100,
    })
```

### Edge Functions

```go
// Invoke a function
resp, err := client.Functions.Invoke("hello-world", &functions.InvokeOptions{
    Body: map[string]interface{}{
        "name": "Ada",
    },
})

// Invoke with timeout
resp, err = client.Functions.Invoke("long-running-task", &functions.InvokeOptions{
    Timeout: 30000, // 30 seconds
    Body: map[string]interface{}{
        "task": "process-data",
    },
})
```

### Realtime

```go
// Connect to realtime
err := client.Realtime.Connect()
if err != nil {
    log.Fatal(err)
}

// Subscribe to a channel
channel := client.Channel("public:posts", nil)
channel.Subscribe(func(status string) {
    fmt.Printf("Channel status: %s\n", status)
})

// Listen for postgres changes
channel.On("postgres_changes", map[string]string{
    "event": "*",
    "schema": "public",
    "table": "posts",
}, func(payload interface{}) {
    fmt.Printf("Change received: %+v\n", payload)
})

// Send broadcast messages
err = channel.Send("custom_event", map[string]interface{}{
    "message": "Hello from Go!",
})

// Track presence
err = channel.Track(map[string]interface{}{
    "user_id": "123",
    "status":  "online",
})

// Channel management
channels := client.GetChannels()
fmt.Printf("Active channels: %d\n", len(channels))

// Remove a specific channel
status, _ := client.RemoveChannel(channel)
fmt.Printf("Channel removed: %s\n", status)

// Remove all channels
statuses, _ := client.RemoveAllChannels()
fmt.Printf("All channels removed\n")
```

## Configuration Options

```go
options := &supabase.ClientOptions{
    HTTPClient: &http.Client{
        Timeout: 60 * time.Second,
    },
    Headers: map[string]string{
        "X-Custom-Header": "value",
    },
    Schema:             "public",
    AutoRefreshToken:   true,
    PersistSession:     true,
    DetectSessionInURL: true,
    
    // OAuth flow type ("implicit" or "pkce")
    FlowType:           "pkce",
    
    // Enable debug logging
    Debug:              true,
    
    // Custom storage key for session
    StorageKey:         "my-app-auth-token",
    
    // Third-party auth integration
    // When set, client.Auth cannot be used
    AccessToken: func() (string, error) {
        // Return JWT from your auth provider
        return getMyAuthToken(), nil
    },
}

client, err := supabase.NewClient(supabaseURL, supabaseKey, options)
```

## Examples

See the [examples](./examples) directory for complete working examples:

- [Authentication](./examples/auth/main.go)
- [Database Operations](./examples/database/main.go)
- [Storage](./examples/storage/main.go)
- [Edge Functions](./examples/functions/main.go)
- [Realtime](./examples/realtime/main.go)
- [Advanced Client Options](./examples/client/advanced_options.go)

## API Reference

### Client

The main `Client` provides access to all Supabase services:

- `client.Auth` - Authentication client
- `client.DB` - Database (PostgREST) client
- `client.Storage` - Storage client
- `client.Functions` - Edge Functions client
- `client.Realtime` - Realtime client

### Helper Methods

```go
// Shorthand for database operations
client.From("table")        // Same as client.DB.From("table")
client.Schema("schema")     // Same as client.DB.Schema("schema")
client.Rpc("function", ...) // Same as client.DB.Rpc("function", ...)

// Shorthand for realtime
client.Channel("name", ...)            // Same as client.Realtime.Channel("name", ...)
client.GetChannels()                   // Same as client.Realtime.GetChannels()
client.RemoveChannel(channel)          // Same as client.Realtime.RemoveChannel(channel)
client.RemoveAllChannels()             // Same as client.Realtime.RemoveAllChannels()
```

## Testing

```bash
# Run unit tests
go test ./pkg/... -v

# Run integration tests (requires Supabase project)
export SUPABASE_URL="https://your-project.supabase.co"
export SUPABASE_KEY="your-anon-key"
go test ./tests/integration/... -v
```

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

MIT License - see LICENSE file for details

## Acknowledgments

This library is inspired by the official [supabase-js](https://github.com/supabase/supabase-js) TypeScript client and aims to provide similar functionality for Go developers.

## Related Projects

- [supabase-js](https://github.com/supabase/supabase-js) - Official JavaScript client
- [postgrest-go](https://github.com/supabase-community/postgrest-go) - PostgREST client for Go
- [gotrue-go](https://github.com/supabase-community/gotrue-go) - GoTrue client for Go
