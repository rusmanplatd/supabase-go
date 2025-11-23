package main

import (
	"fmt"
	"log"

	"github.com/rusmanplatd/supabase-go/pkg/functions"
)

func main() {
	client := functions.NewClient(
		"https://your-project.supabase.co/functions/v1",
		&functions.ClientOptions{
			Headers: map[string]string{
				"Authorization": "Bearer your-anon-key",
			},
		},
	)

	// Example 1: Handling different error types
	fmt.Println("Example 1: Error type detection")
	resp, err := client.Invoke("test-function", &functions.InvokeOptions{
		Body: map[string]string{"test": "data"},
	})

	if err != nil {
		// Check the specific error type
		switch e := err.(type) {
		case *functions.FunctionsFetchError:
			fmt.Printf("Network error occurred: %s\n", e.Message)
			fmt.Printf("Error context: %v\n", e.Context)
		case *functions.FunctionsRelayError:
			fmt.Printf("Relay error occurred: %s\n", e.Message)
			fmt.Printf("HTTP Status: %d\n", e.Response.StatusCode)
		case *functions.FunctionsHttpError:
			fmt.Printf("HTTP error occurred: %s\n", e.Message)
			fmt.Printf("HTTP Status: %d\n", e.Response.StatusCode)
		default:
			fmt.Printf("Unknown error: %v\n", err)
		}
		return
	}

	// Also check resp.Error which is set even when err is nil in some cases
	if resp.Error != nil {
		fmt.Printf("Response contains error: %v\n", resp.Error)

		// Type assertion for response error
		if fetchErr, ok := resp.Error.(*functions.FunctionsFetchError); ok {
			fmt.Printf("Fetch error in response: %s\n", fetchErr.Message)
		}
	} else {
		fmt.Printf("Success! Data: %v\n", resp.Data)
	}

	// Example 2: Checking HTTP status code
	fmt.Println("\nExample 2: HTTP Status Code checking")
	resp2, _ := client.Invoke("another-function", nil)

	if resp2.Response != nil {
		statusCode := resp2.Response.StatusCode
		fmt.Printf("HTTP Status Code: %d\n", statusCode)

		// Custom handling based on status code
		switch {
		case statusCode >= 200 && statusCode < 300:
			fmt.Println("Success!")
		case statusCode >= 400 && statusCode < 500:
			fmt.Println("Client error (4xx)")
		case statusCode >= 500:
			fmt.Println("Server error (5xx)")
		}
	}

	// Example 3: Relay error detection
	fmt.Println("\nExample 3: Relay error handling")
	resp3, err := client.Invoke("protected-function", &functions.InvokeOptions{
		Headers: map[string]string{
			"Authorization": "Bearer invalid-token",
		},
	})

	if relayErr, ok := err.(*functions.FunctionsRelayError); ok {
		fmt.Printf("Relay error detected!\n")
		fmt.Printf("Message: %s\n", relayErr.Message)
		fmt.Printf("Error Name: %s\n", relayErr.Name)
		if relayErr.Response != nil {
			fmt.Printf("Response status: %d\n", relayErr.Response.StatusCode)
		}
	} else if resp3.Error != nil {
		log.Printf("Other error: %v\n", resp3.Error)
	}
}
