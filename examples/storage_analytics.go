package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/rusmanplatd/supabase-go/pkg/storage"
)

func main() {
	// Get Supabase URL and API key from environment variables
	supabaseURL := os.Getenv("SUPABASE_URL")
	supabaseKey := os.Getenv("SUPABASE_KEY")

	if supabaseURL == "" || supabaseKey == "" {
		log.Fatal("SUPABASE_URL and SUPABASE_KEY environment variables are required")
	}

	// Create storage client
	headers := map[string]string{
		"Authorization": fmt.Sprintf("Bearer %s", supabaseKey),
		"apikey":        supabaseKey,
	}

	client := storage.NewClient(
		fmt.Sprintf("%s/storage/v1", supabaseURL),
		&storage.ClientOptions{
			HTTPClient: http.DefaultClient,
			Headers:    headers,
		},
	)

	// Get analytics client
	analytics := client.Analytics()

	// Example 1: Create an analytics bucket
	fmt.Println("Creating analytics bucket...")
	bucket, err := analytics.CreateBucket("my-analytics-data")
	if err != nil {
		log.Printf("Error creating bucket: %v\n", err)
	} else {
		fmt.Printf("✓ Created analytics bucket: %s (Type: %s, Format: %s)\n",
			bucket.Name, bucket.Type, bucket.Format)
	}

	// Example 2: List all analytics buckets
	fmt.Println("\nListing analytics buckets...")
	limit := 10
	sortColumn := "created_at"
	sortOrder := "desc"

	buckets, err := analytics.ListBuckets(&storage.ListBucketOptions{
		Limit:      &limit,
		SortColumn: &sortColumn,
		SortOrder:  &sortOrder,
	})
	if err != nil {
		log.Printf("Error listing buckets: %v\n", err)
	} else {
		fmt.Printf("✓ Found %d analytics bucket(s):\n", len(buckets))
		for i, b := range buckets {
			fmt.Printf("  %d. %s (Created: %s)\n", i+1, b.Name, b.CreatedAt)
		}
	}

	// Example 3: List with search filter
	fmt.Println("\nSearching for analytics buckets...")
	search := "analytics"
	searchResults, err := analytics.ListBuckets(&storage.ListBucketOptions{
		Search: &search,
	})
	if err != nil {
		log.Printf("Error searching buckets: %v\n", err)
	} else {
		fmt.Printf("✓ Found %d bucket(s) matching '%s'\n", len(searchResults), search)
	}

	// Example 4: Delete an analytics bucket
	// Note: Bucket must be empty before deletion
	fmt.Println("\nDeleting analytics bucket...")
	result, err := analytics.DeleteBucket("my-analytics-data")
	if err != nil {
		log.Printf("Error deleting bucket: %v\n", err)
		fmt.Println("  Note: Make sure the bucket is empty before deletion")
	} else {
		fmt.Printf("✓ %s\n", result.Message)
	}

	// Example 5: Using ThrowOnError mode
	fmt.Println("\nUsing ThrowOnError mode...")
	analyticsWithThrow := client.Analytics().ThrowOnError()

	// This will panic if there's an error
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("✓ Caught panic (as expected): %v\n", r)
		}
	}()

	// Try to create a bucket with an invalid name (will panic)
	_, _ = analyticsWithThrow.CreateBucket("") // Empty name should cause error

	fmt.Println("\n✓ All examples completed!")
}
