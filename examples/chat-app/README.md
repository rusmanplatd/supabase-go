# Realtime Chat App Example

A real-time chat application built with Supabase Go client demonstrating:

- Real-time messaging
- User presence (Online/Offline)
- Typing indicators
- Channel management (Public/Private)
- Message history
- File sharing in chat

## Database Schema

```sql
-- Rooms table
CREATE TABLE rooms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    type TEXT DEFAULT 'public', -- public, private, direct
    created_by UUID REFERENCES auth.users(id),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Room members
CREATE TABLE room_members (
    room_id UUID REFERENCES rooms(id) ON DELETE CASCADE,
    user_id UUID REFERENCES auth.users(id) ON DELETE CASCADE,
    role TEXT DEFAULT 'member',
    joined_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (room_id, user_id)
);

-- Messages table
CREATE TABLE messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id UUID REFERENCES rooms(id) ON DELETE CASCADE,
    user_id UUID REFERENCES auth.users(id),
    content TEXT,
    type TEXT DEFAULT 'text', -- text, image, file
    file_url TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Enable RLS
ALTER TABLE rooms ENABLE ROW LEVEL SECURITY;
ALTER TABLE messages ENABLE ROW LEVEL SECURITY;

-- Policies
CREATE POLICY "Public rooms are viewable by everyone" ON rooms FOR SELECT USING (type = 'public');
CREATE POLICY "Room members can view messages" ON messages FOR SELECT USING (
    EXISTS (
        SELECT 1 FROM room_members 
        WHERE room_id = messages.room_id 
        AND user_id = auth.uid()
    )
);
```

## Features

### 1. Real-time Messaging

- Subscribe to new messages via Postgres Changes
- Broadcast ephemeral events (typing indicators)
- Optimistic UI updates

### 2. Presence

- Track online users in a room
- Handle user disconnects
- Sync state across clients

### 3. Channels

- Join/Leave rooms
- Private messaging
- Channel authorization

## Usage

```go
// Initialize chat service
chat := NewChatService(url, key)

// Join a room
chat.JoinRoom("room-id", currentUser)

// Send message
chat.SendMessage("room-id", "Hello everyone!")

// Listen for typing
chat.OnTyping("room-id", func(user string) {
    fmt.Printf("%s is typing...\n", user)
})
```

## Running the Example

```bash
export SUPABASE_URL=...
export SUPABASE_KEY=...
go run main.go
```
