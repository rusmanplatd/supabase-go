package main

import (
	"fmt"
	"log"
	"time"

	supabase "github.com/rusmanplatd/supabase-go"
)

func main() {
	// Example 1: Using AccessToken callback for third-party auth
	fmt.Println("=== Example 1: Third-Party Auth with AccessToken Callback ===")
	exampleAccessTokenCallback()

	fmt.Println("\n=== Example 2: Channel Management Methods ===")
	exampleChannelManagement()

	fmt.Println("\n=== Example 3: Advanced Auth Options ===")
	exampleAdvancedAuthOptions()
}

// Example 1: Using AccessToken callback for third-party authentication
func exampleAccessTokenCallback() {
	// Simulate a third-party auth system (e.g., Firebase, Auth0)
	getThirdPartyToken := func() (string, error) {
		// In a real application, this would call your third-party auth SDK
		// to get a fresh JWT token
		return "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.example.token", nil
	}

	client, err := supabase.NewClient(
		"https://your-project.supabase.co",
		"your-anon-key",
		&supabase.ClientOptions{
			// When AccessToken is set, the auth namespace cannot be used
			AccessToken: getThirdPartyToken,
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("✓ Client created with third-party auth")
	fmt.Println("  Note: client.Auth methods are disabled when AccessToken is provided")

	// The AccessToken callback will be used automatically for:
	// - Database queries (PostgREST authorization)
	// - Storage operations
	// - Realtime connections
	// - Edge Functions

	// Example: Query database with third-party token
	resp, err := client.From("users").Select("*", nil).Limit(10).Execute()
	if err != nil {
		fmt.Printf("  Query error (expected if not configured): %v\n", err)
	} else {
		fmt.Printf("  ✓ Database query successful with third-party token\n")
		fmt.Printf("    Response status: %d\n", resp.StatusCode)
	}
}

// Example 2: Demonstrate channel management methods
func exampleChannelManagement() {
	client, err := supabase.NewClient(
		"https://your-project.supabase.co",
		"your-anon-key",
		nil, // use defaults
	)
	if err != nil {
		log.Fatal(err)
	}

	// Create multiple channels
	channel1 := client.Channel("room:1", nil)
	_ = client.Channel("room:2", nil) // create but don't use
	_ = client.Channel("room:3", nil) // create but don't use

	fmt.Printf("✓ Created 3 channels\n")

	// Use GetChannels to list all channels
	channels := client.GetChannels()
	fmt.Printf("✓ Active channels: %d\n", len(channels))
	for i := range channels {
		fmt.Printf("  %d. Channel %d\n", i+1, i+1)
	}

	// Remove a specific channel
	status, err := client.RemoveChannel(channel1)
	if err != nil {
		fmt.Printf("  Error removing channel: %v\n", err)
	} else {
		fmt.Printf("✓ Removed channel 1 (status: %s)\n", status)
	}

	// Check remaining channels
	channels = client.GetChannels()
	fmt.Printf("✓ Remaining channels: %d\n", len(channels))

	// Remove all channels
	statuses, err := client.RemoveAllChannels()
	if err != nil {
		fmt.Printf("  Error removing all channels: %v\n", err)
	} else {
		fmt.Printf("✓ Removed all channels (statuses: %v)\n", statuses)
	}

	// Verify all channels removed
	channels = client.GetChannels()
	fmt.Printf("✓ Final channel count: %d\n", len(channels))
}

// Example 3: Advanced auth options
func exampleAdvancedAuthOptions() {
	client, err := supabase.NewClient(
		"https://your-project.supabase.co",
		"your-anon-key",
		&supabase.ClientOptions{
			// OAuth Flow Type
			FlowType: "pkce", // Use PKCE flow (recommended for mobile/server)

			// Enable debug logging
			Debug: true,

			// Custom storage key
			StorageKey: "my-app-auth-token",

			// Auto-refresh token before expiry
			AutoRefreshToken: true,

			// Persist session across browser restarts
			PersistSession: true,

			// Detect OAuth session in URL
			DetectSessionInURL: true,

			// Realtime options
			RealtimeHeartbeatInterval: 30000, // 30 seconds
			RealtimeTimeout:           10000, // 10 seconds

			// Custom realtime logger
			RealtimeLogger: func(kind, msg string, data interface{}) {
				fmt.Printf("[Realtime %s] %s: %+v\n", kind, msg, data)
			},
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("✓ Client created with advanced options:")
	fmt.Println("  - PKCE OAuth flow")
	fmt.Println("  - Debug logging enabled")
	fmt.Println("  - Custom storage key")
	fmt.Println("  - Custom realtime configuration")

	// Try to sign in (this will use debug logging if enabled)
	resp, err := client.Auth.SignInWithPassword("user@example.com", "password")
	if err != nil {
		fmt.Printf("  Sign in error (expected if no user): %v\n", err)
	} else if resp.Session != nil {
		fmt.Printf("✓ Signed in successfully\n")
		fmt.Printf("  User ID: %s\n", resp.User.ID)
		fmt.Printf("  Token expires at: %s\n", time.Unix(resp.Session.ExpiresAt, 0))
	}

	// The session will be:
	// - Automatically refreshed before expiry (AutoRefreshToken)
	// - Persisted to storage (PersistSession)
	// - Stored with custom key "my-app-auth-token" (StorageKey)
}
