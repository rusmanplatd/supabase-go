package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rusmanplatd/supabase-go/pkg/realtime"
)

func main() {
	// Get Supabase URL and API key from environment
	supabaseURL := os.Getenv("SUPABASE_URL")
	supabaseKey := os.Getenv("SUPABASE_KEY")

	if supabaseURL == "" || supabaseKey == "" {
		log.Fatal("Please set SUPABASE_URL and SUPABASE_KEY environment variables")
	}

	// Create realtime client
	client := realtime.NewClient(supabaseURL+"/realtime/v1", &realtime.ClientOptions{
		APIKey: supabaseKey,
		Params: map[string]string{
			"apikey": supabaseKey,
		},
		Logger: func(kind, msg string, data interface{}) {
			log.Printf("[%s] %s: %v", kind, msg, data)
		},
	})

	// Connect to realtime server
	if err := client.Connect(); err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}

	log.Println("✓ Connected to realtime server")

	// Create a channel with broadcast configuration
	channel := client.Channel("broadcast-room", &realtime.ChannelOptions{
		Config: realtime.ChannelConfig{
			Broadcast: &realtime.BroadcastConfig{
				Self: true, // Receive own messages
				Ack:  true, // Request acknowledgment from server
			},
		},
	})

	// Subscribe to channel
	channel.Subscribe(func(status realtime.RealtimeSubscribeState, err error) {
		if err != nil {
			log.Printf("Subscribe error: %v", err)
			return
		}
		log.Printf("Subscription status: %s", status)

		if status == realtime.SubscribeStateSubscribed {
			log.Println("✓ Successfully subscribed to broadcast channel")
			log.Println("Sending broadcast messages...")

			// Send multiple broadcast messages
			go func() {
				time.Sleep(1 * time.Second)

				// Send message 1
				log.Println("Sending message 1...")
				status, err := channel.Send(map[string]interface{}{
					"type":  "broadcast",
					"event": "chat",
					"payload": map[string]interface{}{
						"user":      "Alice",
						"message":   "Hello everyone!",
						"timestamp": time.Now().Unix(),
					},
				}, nil)
				log.Printf("Message 1 status: %s, error: %v", status, err)

				time.Sleep(2 * time.Second)

				// Send message 2
				log.Println("Sending message 2...")
				status, err = channel.Send(map[string]interface{}{
					"type":  "broadcast",
					"event": "chat",
					"payload": map[string]interface{}{
						"user":      "Bob",
						"message":   "Hi Alice!",
						"timestamp": time.Now().Unix(),
					},
				}, nil)
				log.Printf("Message 2 status: %s, error: %v", status, err)

				time.Sleep(2 * time.Second)

				// Send message using HTTP API (REST fallback)
				log.Println("Sending message via HTTP...")
				err = channel.HttpSend("chat", map[string]interface{}{
					"user":      "Charlie",
					"message":   "Hello via HTTP!",
					"timestamp": time.Now().Unix(),
				}, nil)
				if err != nil {
					log.Printf("HTTP send error: %v", err)
				} else {
					log.Println("✓ HTTP message sent successfully")
				}
			}()
		}
	}, 0)

	// Listen for chat messages
	channel.On(realtime.ListenTypeBroadcast, map[string]string{"event": "chat"}, func(payload interface{}) {
		log.Println("========================================")
		log.Println("Received chat message:")
		if pMap, ok := payload.(map[string]interface{}); ok {
			if p, ok := pMap["payload"].(map[string]interface{}); ok {
				log.Printf("  User: %v", p["user"])
				log.Printf("  Message: %v", p["message"])
				log.Printf("  Timestamp: %v", p["timestamp"])
			}
		}
		log.Println("========================================")
	})

	// Listen for all broadcast events
	channel.On(realtime.ListenTypeBroadcast, map[string]string{"event": "*"}, func(payload interface{}) {
		log.Printf("Received broadcast event: %+v", payload)
	})

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down...")

	// Cleanup
	channel.Unsubscribe(0)
	client.Disconnect(0, "")

	log.Println("Goodbye!")
}
