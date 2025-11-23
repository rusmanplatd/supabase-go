package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/rusmanplatd/supabase-go"
)

func main() {
	// Example 1: Basic initialization
	fmt.Println("=== Basic Initialization ===")
	client, err := supabase.NewClient(
		"https://your-project.supabase.co",
		"your-anon-key",
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	fmt.Printf("Base URL: %s\n", client.BaseURL)
	fmt.Printf("Headers: %+v\n", client.Headers)
	fmt.Println("✓ Basic client created successfully")

	// Example 2: Advanced initialization with options
	fmt.Println("\n=== Advanced Initialization ===")
	options := &supabase.ClientOptions{
		HTTPClient: &http.Client{
			Timeout: 60 * time.Second,
		},
		Headers: map[string]string{
			"X-Custom-Header": "my-value",
		},
		Schema:             "custom_schema",
		AutoRefreshToken:   true,
		PersistSession:     true,
		DetectSessionInURL: true,
		FlowType:           "pkce",
		Debug:              true,
		HasCustomAuthorizationHeader: false,
		RealtimeHeartbeatInterval: 30000,
		RealtimeTimeout:           60000,
		Global: &supabase.GlobalOptions{
			Headers: map[string]string{
				"X-Global-Header": "global-value",
			},
		},
		DB: &supabase.DBOptions{
			Schema: "db_schema",
		},
	}

	advancedClient, err := supabase.NewClient(
		"https://your-project.supabase.co",
		"your-anon-key",
		options,
	)
	if err != nil {
		log.Fatalf("Failed to create advanced client: %v", err)
	}
	defer advancedClient.Close()

	fmt.Printf("Base URL: %s\n", advancedClient.BaseURL)
	fmt.Printf("Headers count: %d\n", len(advancedClient.Headers))
	fmt.Println("✓ Advanced client created successfully")

	// Example 3: Third-party auth integration
	fmt.Println("\n=== Third-party Auth Integration ===")
	authOptions := &supabase.ClientOptions{
		Headers: map[string]string{
			"Authorization": "Bearer third-party-token",
		},
		HasCustomAuthorizationHeader: true,
		AccessToken: func() (string, error) {
			// This would integrate with your third-party auth SDK
			return "third-party-jwt-token", nil
		},
	}

	authClient, err := supabase.NewClient(
		"https://your-project.supabase.co",
		"your-anon-key",
		authOptions,
	)
	if err != nil {
		log.Fatalf("Failed to create auth client: %v", err)
	}
	defer authClient.Close()

	fmt.Println("✓ Third-party auth client created successfully")

	// Example 4: Test client methods
	fmt.Println("\n=== Test Client Methods ===")

	// Test database access
	queryBuilder := client.From("users")
	fmt.Printf("✓ Database query builder created: %T\n", queryBuilder)

	// Test schema switching
	schemaClient := client.Schema("public")
	fmt.Printf("✓ Schema client created: %T\n", schemaClient)

	// Test realtime channel
	channel := client.Channel("test-channel", nil)
	fmt.Printf("✓ Realtime channel created: %T\n", channel)

	// Test function access
	rpcBuilder := client.Rpc("my_function", map[string]interface{}{
		"param1": "value1",
	}, nil)
	fmt.Printf("✓ RPC builder created: %T\n", rpcBuilder)

	fmt.Println("\n✅ All client initialization tests passed!")
}