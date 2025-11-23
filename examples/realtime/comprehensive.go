package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rusmanplatd/supabase-go"
	"github.com/rusmanplatd/supabase-go/pkg/realtime"
)

func main() {
	// Get environment variables
	supabaseURL := os.Getenv("SUPABASE_URL")
	supabaseKey := os.Getenv("SUPABASE_KEY")
	userEmail := os.Getenv("USER_EMAIL")
	userPassword := os.Getenv("USER_PASSWORD")

	if supabaseURL == "" || supabaseKey == "" {
		log.Fatal("Please set SUPABASE_URL and SUPABASE_KEY environment variables")
	}

	// Create Supabase client with realtime options
	client, err := supabase.NewClient(supabaseURL, supabaseKey, &supabase.ClientOptions{
		AutoRefreshToken: true,
		RealtimeLogger: func(kind, msg string, data interface{}) {
			log.Printf("[REALTIME %s] %s", kind, msg)
		},
	})
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	log.Println("✓ Supabase client created")

	// Authenticate if credentials provided
	if userEmail != "" && userPassword != "" {
		log.Println("Authenticating...")
		session, err := client.Auth.SignInWithPassword(userEmail, userPassword)
		if err != nil {
			log.Printf("Auth failed: %v (continuing without auth)", err)
		} else {
			log.Printf("✓ Authenticated as: %s", session.User.Email)
		}
	}

	// Connect to realtime
	if err := client.Realtime.Connect(); err != nil {
		log.Fatalf("Failed to connect to realtime: %v", err)
	}

	// Set up connection callbacks
	client.Realtime.OnOpen(func() {
		log.Println("========================================")
		log.Println("✓ Realtime connection established")
		log.Println("========================================")
	})

	client.Realtime.OnClose(func(event interface{}) {
		log.Println("✗ Realtime connection closed")
	})

	client.Realtime.OnError(func(err error) {
		log.Printf("✗ Realtime error: %v", err)
	})

	client.Realtime.OnHeartbeat(func(status realtime.HeartbeatStatus) {
		if status == realtime.HeartbeatTimeout {
			log.Println("⚠ Heartbeat timeout - reconnecting...")
		}
	})

	// FEATURE 1: PostgreSQL Changes
	log.Println("\n[1] Setting up PostgreSQL changes listener...")
	dbChannel := client.Channel("db-changes", &realtime.ChannelOptions{
		Config: realtime.ChannelConfig{
			PostgresChanges: []realtime.PostgresChangesConfig{
				{
					Event:  "*",
					Schema: "public",
					Table:  "messages",
				},
			},
		},
	})

	dbChannel.Subscribe(func(status realtime.RealtimeSubscribeState, err error) {
		if err != nil {
			log.Printf("DB channel error: %v", err)
			return
		}
		if status == realtime.SubscribeStateSubscribed {
			log.Println("✓ Subscribed to database changes")
		}
	}, 0)

	dbChannel.On(realtime.ListenTypePostgresChanges, map[string]string{
		"event": "*",
	}, func(payload interface{}) {
		log.Println("----------------------------------------")
		log.Println("📊 Database change detected:")
		if pMap, ok := payload.(map[string]interface{}); ok {
			if eventType, ok := pMap["eventType"].(string); ok {
				log.Printf("  Event: %s", eventType)
			}
			if table, ok := pMap["table"].(string); ok {
				log.Printf("  Table: %s", table)
			}
			if record, ok := pMap["record"].(map[string]interface{}); ok {
				log.Printf("  Record: %+v", record)
			}
		}
		log.Println("----------------------------------------")
	})

	// FEATURE 2: Broadcast Messaging
	log.Println("\n[2] Setting up broadcast channel...")
	broadcastChannel := client.Channel("room:lobby", &realtime.ChannelOptions{
		Config: realtime.ChannelConfig{
			Broadcast: &realtime.BroadcastConfig{
				Self: true,
				Ack:  true,
			},
		},
	})

	broadcastChannel.Subscribe(func(status realtime.RealtimeSubscribeState, err error) {
		if err != nil {
			log.Printf("Broadcast channel error: %v", err)
			return
		}
		if status == realtime.SubscribeStateSubscribed {
			log.Println("✓ Subscribed to broadcast channel")

			// Send a test message after subscribing
			go func() {
				time.Sleep(2 * time.Second)
				log.Println("\n📤 Sending broadcast message...")
				status, err := broadcastChannel.Send(map[string]interface{}{
					"type":  "broadcast",
					"event": "message",
					"payload": map[string]interface{}{
						"user":      "System",
						"text":      "Hello from comprehensive example!",
						"timestamp": time.Now().Unix(),
					},
				}, nil)
				if err != nil {
					log.Printf("Send error: %v", err)
				} else {
					log.Printf("✓ Message sent with status: %s", status)
				}
			}()
		}
	}, 0)

	broadcastChannel.On(realtime.ListenTypeBroadcast, map[string]string{"event": "message"}, func(payload interface{}) {
		log.Println("----------------------------------------")
		log.Println("💬 Broadcast message received:")
		if pMap, ok := payload.(map[string]interface{}); ok {
			if p, ok := pMap["payload"].(map[string]interface{}); ok {
				log.Printf("  From: %v", p["user"])
				log.Printf("  Message: %v", p["text"])
			}
		}
		log.Println("----------------------------------------")
	})

	// FEATURE 3: Presence Tracking
	log.Println("\n[3] Setting up presence tracking...")
	userID := fmt.Sprintf("user_%d", time.Now().Unix())
	presenceChannel := client.Channel("presence:online", &realtime.ChannelOptions{
		Config: realtime.ChannelConfig{
			Presence: &realtime.PresenceConfig{
				Key: userID,
			},
		},
	})

	presenceChannel.Subscribe(func(status realtime.RealtimeSubscribeState, err error) {
		if err != nil {
			log.Printf("Presence channel error: %v", err)
			return
		}
		if status == realtime.SubscribeStateSubscribed {
			log.Println("✓ Subscribed to presence channel")

			// Track presence
			go func() {
				time.Sleep(1 * time.Second)
				log.Println("\n👤 Tracking user presence...")
				status, err := presenceChannel.Track(map[string]interface{}{
					"user_id":   userID,
					"username":  "Demo User",
					"status":    "online",
					"joined_at": time.Now().Unix(),
				}, nil)
				if err != nil {
					log.Printf("Track error: %v", err)
				} else {
					log.Printf("✓ Presence tracked with status: %s", status)
				}
			}()
		}
	}, 0)

	// Presence join event
	presenceChannel.On(realtime.ListenTypePresence, map[string]string{"event": "join"}, func(payload interface{}) {
		log.Println("----------------------------------------")
		log.Println("👋 User joined:")
		if p, ok := payload.(realtime.PresenceJoinPayload); ok {
			log.Printf("  Key: %s", p.Key)
			log.Printf("  Count: %d new user(s)", len(p.NewPresences))
			for i, presence := range p.NewPresences {
				log.Printf("  [%d] Data: %+v", i, presence.Data)
			}
		}
		log.Println("----------------------------------------")
	})

	// Presence leave event
	presenceChannel.On(realtime.ListenTypePresence, map[string]string{"event": "leave"}, func(payload interface{}) {
		log.Println("----------------------------------------")
		log.Println("👋 User left:")
		if p, ok := payload.(realtime.PresenceLeavePayload); ok {
			log.Printf("  Key: %s", p.Key)
			log.Printf("  Count: %d user(s) left", len(p.LeftPresences))
		}
		log.Println("----------------------------------------")
	})

	// Presence sync event
	presenceChannel.On(realtime.ListenTypePresence, map[string]string{"event": "sync"}, func(payload interface{}) {
		state := presenceChannel.PresenceState()
		log.Println("----------------------------------------")
		log.Printf("🔄 Presence synced: %d users online", len(state))
		for key, presences := range state {
			log.Printf("  %s: %d presence(s)", key, len(presences))
		}
		log.Println("----------------------------------------")
	})

	// Periodic status report
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				log.Println("\n========================================")
				log.Println("📊 Status Report:")
				log.Printf("  Connection: %s", client.Realtime.ConnectionState())
				log.Printf("  Channels: %d", len(client.Realtime.GetChannels()))
				state := presenceChannel.PresenceState()
				log.Printf("  Online users: %d", len(state))
				log.Println("========================================\n")
			}
		}
	}()

	// Wait for interrupt
	log.Println("\n✅ All features initialized!")
	log.Println("The example is now running. Press Ctrl+C to exit.")
	log.Println("Try:")
	log.Println("  - Insert/update/delete rows in the 'messages' table to see database changes")
	log.Println("  - Open multiple instances to see broadcast and presence in action")
	log.Println("")

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("\n🛑 Shutting down gracefully...")

	// Cleanup
	presenceChannel.Untrack(nil)
	time.Sleep(500 * time.Millisecond)

	dbChannel.Unsubscribe(0)
	broadcastChannel.Unsubscribe(0)
	presenceChannel.Unsubscribe(0)

	client.Realtime.Disconnect(0, "User shutdown")

	log.Println("✓ Goodbye!")
}
