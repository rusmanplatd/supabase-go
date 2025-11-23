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

	// Example 1: NOT filter
	fmt.Println("=== NOT Filter ===")
	resp, err := client.From("posts").
		Select("*", nil).
		Not("status", "eq", "draft").
		Execute()
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Posts not in draft: %+v\n", resp.Data)
	}

	// Example 2: OR filter
	fmt.Println("\n=== OR Filter ===")
	resp, err = client.From("posts").
		Select("*", nil).
		Or("status.eq.published,status.eq.archived", nil).
		Execute()
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Published or archived posts: %+v\n", resp.Data)
	}

	// Example 3: Match multiple columns
	fmt.Println("\n=== Match Filter ===")
	resp, err = client.From("posts").
		Select("*", nil).
		Match(map[string]interface{}{
			"published": true,
			"featured":  true,
		}).
		Execute()
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Published and featured posts: %+v\n", resp.Data)
	}

	// Example 4: Contains (array contains)
	fmt.Println("\n=== Contains Filter ===")
	resp, err = client.From("posts").
		Select("*", nil).
		Contains("tags", []string{"golang", "supabase"}).
		Execute()
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Posts with golang and supabase tags: %+v\n", resp.Data)
	}

	// Example 5: Overlaps (array overlap)
	fmt.Println("\n=== Overlaps Filter ===")
	resp, err = client.From("posts").
		Select("*", nil).
		Overlaps("categories", []string{"tech", "programming"}).
		Execute()
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Posts in tech or programming: %+v\n", resp.Data)
	}

	// Example 6: Full-text search
	fmt.Println("\n=== Text Search ===")
	resp, err = client.From("posts").
		Select("*", nil).
		TextSearch("content", "golang supabase", &postgrest.TextSearchOptions{
			Type:   "websearch",
			Config: "english",
		}).
		Execute()
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Posts matching search: %+v\n", resp.Data)
	}

	// Example 7: Range filters
	fmt.Println("\n=== Range Filters ===")
	resp, err = client.From("events").
		Select("*", nil).
		RangeGt("date_range", "[2024-01-01,2024-12-31]").
		Execute()
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Events in range: %+v\n", resp.Data)
	}

	// Example 8: Complex query with multiple advanced filters
	fmt.Println("\n=== Complex Query ===")
	resp, err = client.From("posts").
		Select("id, title, content, tags, author:users(name)", nil).
		Or("status.eq.published,featured.eq.true", nil).
		Not("deleted_at", "is", "null").
		Contains("tags", []string{"golang"}).
		TextSearch("title", "supabase", &postgrest.TextSearchOptions{
			Type: "plain",
		}).
		Order("created_at", &postgrest.OrderOptions{Ascending: false}).
		Limit(20).
		Execute()
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Complex query results: %+v\n", resp.Data)
	}
}
