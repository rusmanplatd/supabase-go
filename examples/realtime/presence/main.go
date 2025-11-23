package main

import (
	"fmt"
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
	userID := os.Getenv("USER_ID") // Unique user identifier

	if supabaseURL == "" || supabaseKey == "" {
		log.Fatal("Please set SUPABASE_URL and SUPABASE_KEY environment variables")
	}
	if userID == "" {
		userID = fmt.Sprintf("user_%d", time.Now().Unix())
		log.Printf("Using generated user ID: %s", userID)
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

	// Create a channel with presence enabled
	channel := client.Channel("online-users", &realtime.ChannelOptions{
		Config: realtime.ChannelConfig{
			Presence: &realtime.PresenceConfig{
				Key: userID,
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
			log.Println("✓ Successfully subscribed to presence channel")

			// Track presence
			go func() {
				time.Sleep(1 * time.Second)
				log.Println("Tracking presence...")
				status, err := channel.Track(map[string]interface{}{
					"user_id":   userID,
					"online_at": time.Now().Unix(),
					"status":    "active",
					"username":  "User " + userID,
				}, nil)
				if err != nil {
					log.Printf("Track error: %v", err)
				} else {
					log.Printf("Track status: %s", status)
				}

				// After 10 seconds, untrack
				time.AfterFunc(10*time.Second, func() {
					log.Println("Untracking presence...")
					status, err := channel.Untrack(nil)
					if err != nil {
						log.Printf("Untrack error: %v", err)
					} else {
						log.Printf("Untrack status: %s", status)
					}
				})
			}()
		}
	}, 0)

	// Listen for presence sync events
	channel.On(realtime.ListenTypePresence, map[string]string{"event": string(realtime.PresenceSync)}, func(payload interface{}) {
		log.Println("========================================")
		log.Println("Presence synced")
		state := channel.PresenceState()
		log.Printf("Current presence state: %d users online", len(state))
		for key, presences := range state {
			log.Printf("  Key: %s", key)
			for i, p := range presences {
				log.Printf("    [%d] %+v", i, p.Data)
			}
		}
		log.Println("========================================")
	})

	// Listen for presence join events
	channel.On(realtime.ListenTypePresence, map[string]string{"event": string(realtime.PresenceJoin)}, func(payload interface{}) {
		log.Println("========================================")
		log.Println("User joined!")
		if p, ok := payload.(realtime.PresenceJoinPayload); ok {
			log.Printf("  Key: %s", p.Key)
			log.Printf("  New presences: %d", len(p.NewPresences))
			for i, presence := range p.NewPresences {
				log.Printf("    [%d] %+v", i, presence.Data)
			}
		}
		log.Println("========================================")
	})

	// Listen for presence leave events
	channel.On(realtime.ListenTypePresence, map[string]string{"event": string(realtime.PresenceLeave)}, func(payload interface{}) {
		log.Println("========================================")
		log.Println("User left!")
		if p, ok := payload.(realtime.PresenceLeavePayload); ok {
			log.Printf("  Key: %s", p.Key)
			log.Printf("  Left presences: %d", len(p.LeftPresences))
			for i, presence := range p.LeftPresences {
				log.Printf("    [%d] %+v", i, presence.Data)
			}
		}
		log.Println("========================================")
	})

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down...")

	// Cleanup (untrack will be called automatically on unsubscribe)
	channel.Unsubscribe(0)
	client.Disconnect(0, "")

	log.Println("Goodbye!")
}
