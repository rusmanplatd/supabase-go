package main

import (
	"fmt"
	"log"

	"github.com/rusmanplatd/supabase-go/pkg/functions"
)

func main() {
	// Create a new functions client
	client := functions.NewClient(
		"https://your-project.supabase.co/functions/v1",
		&functions.ClientOptions{
			Headers: map[string]string{
				"Authorization": "Bearer your-anon-key",
			},
		},
	)

	// Example 1: Simple function invocation with JSON body
	fmt.Println("Example 1: Simple JSON invocation")
	resp, err := client.Invoke("hello-world", &functions.InvokeOptions{
		Body: map[string]interface{}{
			"name": "Functions",
		},
	})

	if err != nil {
		log.Printf("Error invoking function: %v\n", err)
	} else if resp.Error != nil {
		log.Printf("Function returned error: %v\n", resp.Error)
	} else {
		fmt.Printf("Success! Data: %v\n", resp.Data)
	}

	// Example 2: Using SetAuth to update the authorization token
	fmt.Println("\nExample 2: Using SetAuth")
	client.SetAuth("new-jwt-token")

	resp2, err := client.Invoke("hello-world", nil)
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Response: %v\n", resp2.Data)
	}

	// Example 3: GET request
	fmt.Println("\nExample 3: GET request")
	resp3, err := client.Invoke("hello-world", &functions.InvokeOptions{
		Method: "GET",
	})

	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Response: %v\n", resp3.Data)
	}

	// Example 4: Custom headers
	fmt.Println("\nExample 4: Custom headers")
	resp4, err := client.Invoke("hello-world", &functions.InvokeOptions{
		Headers: map[string]string{
			"Custom-Header": "custom-value",
		},
		Body: map[string]string{
			"message": "Hello from Go!",
		},
	})

	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Response: %v\n", resp4.Data)
		fmt.Printf("HTTP Status: %d\n", resp4.Response.StatusCode)
	}
}
