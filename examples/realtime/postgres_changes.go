package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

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

	// Create a channel to listen to database changes
	channel := client.Channel("schema-db-changes", &realtime.ChannelOptions{
		Config: realtime.ChannelConfig{
			PostgresChanges: []realtime.PostgresChangesConfig{
				{
					Event:  "*", // Listen to all events
					Schema: "public",
					Table:  "messages",
				},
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
			log.Println("✓ Successfully subscribed to postgres changes")
			log.Println("Listening for changes on public.messages table...")
		}
	}, 0)

	// Listen for INSERT events
	channel.On(realtime.ListenTypePostgresChanges, map[string]string{
		"event":  string(realtime.PostgresChangesInsert),
		"schema": "public",
		"table":  "messages",
	}, func(payload interface{}) {
		log.Println("INSERT detected:")
		if pMap, ok := payload.(map[string]interface{}); ok {
			if record, ok := pMap["record"].(map[string]interface{}); ok {
				log.Printf("  New record: %+v", record)
			}
		}
	})

	// Listen for UPDATE events
	channel.On(realtime.ListenTypePostgresChanges, map[string]string{
		"event":  string(realtime.PostgresChangesUpdate),
		"schema": "public",
		"table":  "messages",
	}, func(payload interface{}) {
		log.Println("UPDATE detected:")
		if pMap, ok := payload.(map[string]interface{}); ok {
			if record, ok := pMap["record"].(map[string]interface{}); ok {
				log.Printf("  Updated record: %+v", record)
			}
			if oldRecord, ok := pMap["old_record"].(map[string]interface{}); ok {
				log.Printf("  Old record: %+v", oldRecord)
			}
		}
	})

	// Listen for DELETE events
	channel.On(realtime.ListenTypePostgresChanges, map[string]string{
		"event":  string(realtime.PostgresChangesDelete),
		"schema": "public",
		"table":  "messages",
	}, func(payload interface{}) {
		log.Println("DELETE detected:")
		if pMap, ok := payload.(map[string]interface{}); ok {
			if oldRecord, ok := pMap["old_record"].(map[string]interface{}); ok {
				log.Printf("  Deleted record: %+v", oldRecord)
			}
		}
	})

	// Listen for all events on a specific filter
	channel.On(realtime.ListenTypePostgresChanges, map[string]string{
		"event":  "*",
		"schema": "public",
		"table":  "messages",
		"filter": "user_id=eq.123", // Only changes where user_id = 123
	}, func(payload interface{}) {
		log.Printf("Filtered change for user 123: %+v", payload)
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
