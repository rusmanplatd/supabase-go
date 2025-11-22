package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/rusmanplatd/supabase-go/pkg/postgrest"
)

func main() {
	// Create a PostgREST client
	client := postgrest.NewClient("https://your-project.supabase.co/rest/v1", &postgrest.ClientOptions{
		Headers: map[string]string{
			"apikey": "your-anon-key",
		},
		Schema: "public",
	})

	// Example 1: Basic SELECT query
	fmt.Println("=== Example 1: Basic SELECT ===")
	resp, err := client.From("users").
		Select("id,name,email", nil).
		Eq("status", "active").
		Order("created_at", &postgrest.OrderOptions{Ascending: false}).
		Limit(10).
		Execute()

	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Data: %+v\n", resp.Data)
	}

	// Example 2: INSERT with returning
	fmt.Println("\n=== Example 2: INSERT ===")
	newUser := map[string]interface{}{
		"name":  "John Doe",
		"email": "john@example.com",
	}

	insertResp, err := client.From("users").
		Insert(newUser, nil).
		Select("*").
		ExecuteSingle()

	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Inserted: %+v\n", insertResp.Data)
	}

	// Example 3: Advanced filters
	fmt.Println("\n=== Example 3: Advanced Filters ===")
	advResp, err := client.From("products").
		Select("*", nil).
		LikeAnyOf("name", []string{"%phone%", "%tablet%"}).
		Gte("price", "100").
		Lte("price", "1000").
		Execute()

	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Products: %+v\n", advResp.Data)
	}

	// Example 4: Regex matching
	fmt.Println("\n=== Example 4: Regex Matching ===")
	regexResp, err := client.From("posts").
		Select("title,content", nil).
		RegexIMatch("title", "^(news|update)").
		Execute()

	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Posts: %+v\n", regexResp.Data)
	}

	// Example 5: Context cancellation
	fmt.Println("\n=== Example 5: With Context ===")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	ctxResp, err := client.From("large_table").
		Select("*", nil).
		AbortSignal(ctx).
		Execute()

	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Data count: %d\n", len(ctxResp.Data.([]interface{})))
	}

	// Example 6: Single result
	fmt.Println("\n=== Example 6: Single Result ===")
	singleResp, err := client.From("users").
		Select("*", nil).
		Eq("id", "123").
		Single().
		Execute()

	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("User: %+v\n", singleResp.Data)
	}

	// Example 7: RPC call
	fmt.Println("\n=== Example 7: RPC Function ===")
	rpcResp, err := client.Rpc("get_user_stats", map[string]interface{}{
		"user_id": 123,
	}, nil).Execute()

	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Stats: %+v\n", rpcResp.Data)
	}

	// Example 8: CSV export
	fmt.Println("\n=== Example 8: CSV Export ===")
	csvResp, err := client.From("users").
		Select("name,email", nil).
		Csv().
		Execute()

	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("CSV: %s\n", csvResp.Data)
	}
}
