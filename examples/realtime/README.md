# Realtime Examples

This directory contains multiple example programs demonstrating different aspects of the Supabase Realtime client.

## Important Note About Building

Each `.go` file in this directory is a **separate, standalone executable program** with its own `main()` function. This is why running `go build ./...` from the repository root will show "main redeclared" errors for this directory - Go is trying to build all files together as one package.

This is **expected and correct** behavior for example directories.

## How to Build and Run

Build each example individually:

```bash
# Build a specific example
go build basic.go
go build broadcast.go
go build postgres_changes.go
go build presence.go
go build comprehensive.go

# Or run directly without building
go run basic.go
go run broadcast.go
# etc...
```

## Examples

### 1. `basic.go`
Basic channel subscription and broadcast messaging.

**Features:**
- Client creation with logging
- Connection callbacks
- Channel subscription
- Sending and receiving broadcast messages

```bash
SUPABASE_URL="your-url" SUPABASE_KEY="your-key" go run basic.go
```

### 2. `broadcast.go`
Advanced broadcast messaging with acknowledgment and HTTP fallback.

**Features:**
- Broadcast configuration (self, ack)
- WebSocket broadcasting
- HTTP REST API fallback
- Message acknowledgment

```bash
SUPABASE_URL="your-url" SUPABASE_KEY="your-key" go run broadcast.go
```

### 3. `postgres_changes.go`
Listen to PostgreSQL database changes in real-time.

**Features:**
- Database change listening
- Event filtering (INSERT, UPDATE, DELETE)
- Row-level filters
- Table-specific subscriptions

```bash
SUPABASE_URL="your-url" SUPABASE_KEY="your-key" go run postgres_changes.go
```

### 4. `presence.go`
Track online users and their presence state.

**Features:**
- Presence tracking
- Join/leave/sync events
- Presence state access
- Track/untrack functionality

```bash
SUPABASE_URL="your-url" USER_ID="user123" go run presence.go
```

### 5. `comprehensive.go` ⭐
Complete example demonstrating all features integrated together.

**Features:**
- Main Supabase client integration
- Authentication with automatic token passing
- All three realtime features simultaneously:
  - PostgreSQL changes
  - Broadcast messaging
  - Presence tracking
- Connection state monitoring
- Heartbeat callbacks
- Periodic status reports
- Graceful shutdown

```bash
# Without authentication
SUPABASE_URL="your-url" SUPABASE_KEY="your-key" go run comprehensive.go

# With authentication (recommended)
SUPABASE_URL="your-url" SUPABASE_KEY="your-key" \
USER_EMAIL="user@example.com" USER_PASSWORD="password" \
go run comprehensive.go
```

## Prerequisites

Make sure you have:
- A Supabase project with Realtime enabled
- Your project URL and anon key
- (Optional) Test data in your database for postgres_changes

## Next Steps

After running these examples, check out:
- [Realtime Package README](../../pkg/realtime/README.md) - Full API documentation
- [Walkthrough](../../../.gemini/antigravity/brain/*/walkthrough.md) - Implementation details

## Troubleshooting

**"main redeclared" errors when building:**
- This is expected - each file is a separate program
- Build/run files individually, not as a package

**Connection errors:**
- Verify your SUPABASE_URL and SUPABASE_KEY
- Ensure Realtime is enabled in your Supabase project
- Check your network connection

**No messages received:**
- Ensure you have subscribed to the channel
- For postgres_changes, make actual database changes
- For broadcast, run multiple instances
- For presence, run with different USER_IDs
