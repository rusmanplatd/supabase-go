package main

import (
	"fmt"
	"log"

	supabase "github.com/rusmanplatd/supabase-go"
	"github.com/rusmanplatd/supabase-go/pkg/postgrest"
)

func main() {
	// Create a new Supabase client
	client, err := supabase.NewClient(
		"https://your-project.supabase.co",
		"your-anon-key",
		nil,
	)
	if err != nil {
		log.Fatal(err)
	}

	// Example 1: Select all rows
	fmt.Println("=== Select All ===")
	resp, err := client.From("posts").
		Select("*", nil).
		Execute()
	if err != nil {
		log.Printf("Select error: %v\n", err)
	} else {
		fmt.Printf("Data: %+v\n", resp.Data)
	}

	// Example 2: Select with filters
	fmt.Println("\n=== Select with Filters ===")
	resp, err = client.From("posts").
		Select("id, title, content", nil).
		Eq("published", "true").
		Order("created_at", &postgrest.OrderOptions{Ascending: false}).
		Limit(10).
		Execute()
	if err != nil {
		log.Printf("Select error: %v\n", err)
	} else {
		fmt.Printf("Filtered data: %+v\n", resp.Data)
	}

	// Example 3: Select with joins
	fmt.Println("\n=== Select with Joins ===")
	resp, err = client.From("posts").
		Select("id, title, author:users(id, name, email)", nil).
		Execute()
	if err != nil {
		log.Printf("Select error: %v\n", err)
	} else {
		fmt.Printf("Data with joins: %+v\n", resp.Data)
	}

	// Example 4: Insert data
	fmt.Println("\n=== Insert ===")
	newPost := map[string]interface{}{
		"title":     "Hello World",
		"content":   "This is my first post",
		"user_id":   "123",
		"published": true,
	}
	resp, err = client.From("posts").
		Insert(newPost, nil).
		Execute()
	if err != nil {
		log.Printf("Insert error: %v\n", err)
	} else {
		fmt.Printf("Inserted: %+v\n", resp.Data)
	}

	// Example 5: Insert multiple rows
	fmt.Println("\n=== Insert Multiple ===")
	posts := []map[string]interface{}{
		{
			"title":     "Post 1",
			"content":   "Content 1",
			"user_id":   "123",
			"published": true,
		},
		{
			"title":     "Post 2",
			"content":   "Content 2",
			"user_id":   "123",
			"published": false,
		},
	}
	resp, err = client.From("posts").
		Insert(posts, nil).
		Execute()
	if err != nil {
		log.Printf("Insert error: %v\n", err)
	} else {
		fmt.Printf("Inserted multiple: %+v\n", resp.Data)
	}

	// Example 6: Update data
	fmt.Println("\n=== Update ===")
	updates := map[string]interface{}{
		"title":     "Updated Title",
		"published": true,
	}
	resp, err = client.From("posts").
		Update(updates, nil).
		Eq("id", "1").
		Execute()
	if err != nil {
		log.Printf("Update error: %v\n", err)
	} else {
		fmt.Printf("Updated: %+v\n", resp.Data)
	}

	// Example 7: Upsert data
	fmt.Println("\n=== Upsert ===")
	upsertData := map[string]interface{}{
		"id":        "1",
		"title":     "Upserted Post",
		"content":   "This will insert or update",
		"user_id":   "123",
		"published": true,
	}
	resp, err = client.From("posts").
		Upsert(upsertData, &postgrest.UpsertOptions{
			OnConflict: "id",
		}).
		Execute()
	if err != nil {
		log.Printf("Upsert error: %v\n", err)
	} else {
		fmt.Printf("Upserted: %+v\n", resp.Data)
	}

	// Example 8: Delete data
	fmt.Println("\n=== Delete ===")
	resp, err = client.From("posts").
		Delete(nil).
		Eq("id", "1").
		Execute()
	if err != nil {
		log.Printf("Delete error: %v\n", err)
	} else {
		fmt.Printf("Deleted: %+v\n", resp.Data)
	}

	// Example 9: Complex filters
	fmt.Println("\n=== Complex Filters ===")
	resp, err = client.From("posts").
		Select("*", nil).
		Gte("created_at", "2024-01-01").
		Lt("created_at", "2024-12-31").
		Ilike("title", "%golang%").
		In("status", []string{"published", "draft"}).
		Order("created_at", &postgrest.OrderOptions{Ascending: false}).
		Limit(20).
		Execute()
	if err != nil {
		log.Printf("Select error: %v\n", err)
	} else {
		fmt.Printf("Complex filtered data: %+v\n", resp.Data)
	}

	// Example 10: RPC function call
	fmt.Println("\n=== RPC Call ===")
	rpcResp, err := client.Rpc("get_user_stats", map[string]interface{}{
		"user_id": "123",
	}, nil).Execute()
	if err != nil {
		log.Printf("RPC error: %v\n", err)
	} else {
		fmt.Printf("RPC result: %+v\n", rpcResp.Data)
	}

	// Example 11: Single row query
	fmt.Println("\n=== Single Row ===")
	singleResp, err := client.From("posts").
		Select("*", nil).
		Eq("id", "1").
		Single().
		ExecuteSingle()
	if err != nil {
		log.Printf("Single error: %v\n", err)
	} else {
		fmt.Printf("Single row: %+v\n", singleResp.Data)
	}

	// Example 12: Count rows
	fmt.Println("\n=== Count ===")
	resp, err = client.From("posts").
		Select("*", &postgrest.SelectOptions{
			Count: "exact",
		}).
		Eq("published", "true").
		Execute()
	if err != nil {
		log.Printf("Count error: %v\n", err)
	} else {
		if resp.Count != nil {
			fmt.Printf("Total count: %d\n", *resp.Count)
		}
	}
}
