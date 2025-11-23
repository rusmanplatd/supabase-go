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

	// Set up connection callbacks
	client.OnOpen(func() {
		log.Println("✓ Connected to realtime server")
	})

	client.OnClose(func(event interface{}) {
		log.Println("✗ Disconnected from realtime server")
	})

	client.OnError(func(err error) {
		log.Printf("✗ Connection error: %v", err)
	})

	// Connect to realtime server
	if err := client.Connect(); err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}

	// Create a channel
	channel := client.Channel("public:messages", &realtime.ChannelOptions{
		Config: realtime.ChannelConfig{
			Broadcast: &realtime.BroadcastConfig{
				Self: true,
				Ack:  false,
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
			log.Println("✓ Successfully subscribed to channel")

			// Send a test broadcast message
			go func() {
				time.Sleep(2 * time.Second)
				log.Println("Sending broadcast message...")
				_, err := channel.Send(map[string]interface{}{
					"type":  "broadcast",
					"event": "test",
					"payload": map[string]interface{}{
						"message":   "Hello from Go!",
						"timestamp": time.Now().Unix(),
					},
				}, nil)
				if err != nil {
					log.Printf("Send error: %v", err)
				} else {
					log.Println("✓ Message sent")
				}
			}()
		}
	}, 0)

	// Listen for broadcast messages
	channel.On(realtime.ListenTypeBroadcast, map[string]string{"event": "test"}, func(payload interface{}) {
		log.Printf("Received broadcast: %+v", payload)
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
