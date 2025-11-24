package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/rusmanplatd/supabase-go"
	"github.com/rusmanplatd/supabase-go/pkg/realtime"
)

type Message struct {
	ID        string    `json:"id"`
	RoomID    string    `json:"room_id"`
	UserID    string    `json:"user_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type ChatService struct {
	client *supabase.Client
	userID string
}

func NewChatService(url, key, userID string) (*ChatService, error) {
	client, err := supabase.NewClient(url, key, nil)
	if err != nil {
		return nil, err
	}
	return &ChatService{client: client, userID: userID}, nil
}

func (s *ChatService) JoinRoom(roomID string) {
	channel := s.client.Channel(fmt.Sprintf("room:%s", roomID), nil)

	// Listen for new messages
	channel.On(realtime.ListenTypePostgresChanges, map[string]string{
		"event":  "INSERT",
		"schema": "public",
		"table":  "messages",
		"filter": fmt.Sprintf("room_id=eq.%s", roomID),
	}, func(payload interface{}) {
		// Parse payload
		data, _ := json.Marshal(payload)
		// In a real app, you'd parse the 'new' field from the payload
		fmt.Printf("\n[New Message Event]: %s\n", string(data))
	})

	// Listen for typing indicators (Broadcast)
	channel.On(realtime.ListenTypeBroadcast, map[string]string{
		"event": "typing",
	}, func(payload interface{}) {
		// Parse payload
		// This is simplified; actual payload structure depends on the event
		fmt.Printf("\n[Typing Event]: %v\n", payload)
	})

	// Track presence
	channel.On(realtime.ListenTypePresence, map[string]string{
		"event": "sync",
	}, func(payload interface{}) {
		fmt.Println("\nPresence update:", payload)
	})

	channel.Subscribe(nil, 0)

	// Track self
	channel.Track(map[string]interface{}{
		"user_id":   s.userID,
		"online_at": time.Now(),
	}, nil)
}

func (s *ChatService) SendMessage(ctx context.Context, roomID, content string) error {
	_, err := s.client.From("messages").
		Insert(map[string]interface{}{
			"room_id": roomID,
			"user_id": s.userID,
			"content": content,
		}, nil).
		Execute()
	return err
}

func (s *ChatService) SendTyping(roomID string) error {
	channel := s.client.Channel(fmt.Sprintf("room:%s", roomID), nil)
	_, err := channel.Send(map[string]interface{}{
		"type":  "broadcast",
		"event": "typing",
		"payload": map[string]interface{}{
			"user": s.userID,
		},
	}, nil)
	return err
}

func main() {
	url := os.Getenv("SUPABASE_URL")
	key := os.Getenv("SUPABASE_KEY")
	userID := "user-123" // Simulated user ID

	if url == "" || key == "" {
		log.Fatal("SUPABASE_URL and SUPABASE_KEY are required")
	}

	chat, err := NewChatService(url, key, userID)
	if err != nil {
		log.Fatal(err)
	}

	roomID := "general"
	fmt.Printf("Joining room: %s\n", roomID)
	chat.JoinRoom(roomID)

	// Simulate interaction
	ctx := context.Background()

	go func() {
		time.Sleep(2 * time.Second)
		fmt.Println("\nSending typing indicator...")
		chat.SendTyping(roomID)

		time.Sleep(1 * time.Second)
		fmt.Println("Sending message...")
		chat.SendMessage(ctx, roomID, "Hello from Go client!")
	}()

	// Keep alive
	select {}
}
