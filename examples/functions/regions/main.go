package main

import (
	"fmt"
	"log"

	"github.com/rusmanplatd/supabase-go/pkg/functions"
)

func main() {
	// Example 1: Using a specific region in client initialization
	fmt.Println("Example 1: Client with default region")
	client := functions.NewClient(
		"https://your-project.supabase.co/functions/v1",
		&functions.ClientOptions{
			Headers: map[string]string{
				"Authorization": "Bearer your-anon-key",
			},
			Region: string(functions.FunctionRegionUsEast1),
		},
	)

	// This invocation will use us-east-1 region by default
	resp, err := client.Invoke("hello-world", nil)
	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Response: %v\n", resp.Data)
	}

	// Example 2: Override region per invocation
	fmt.Println("\nExample 2: Override region per invocation")
	resp2, err := client.Invoke("hello-world", &functions.InvokeOptions{
		Region: string(functions.FunctionRegionEuWest1),
		Body: map[string]string{
			"message": "Hello from Europe!",
		},
	})

	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Response: %v\n", resp2.Data)
		// Check the x-region header was set
		if resp2.Response != nil {
			fmt.Printf("Request sent to region via x-region header\n")
		}
	}

	// Example 3: Using different regions
	fmt.Println("\nExample 3: Available regions")
	regions := []functions.FunctionRegion{
		functions.FunctionRegionAny,
		functions.FunctionRegionApNortheast1,
		functions.FunctionRegionApNortheast2,
		functions.FunctionRegionApSouth1,
		functions.FunctionRegionApSoutheast1,
		functions.FunctionRegionApSoutheast2,
		functions.FunctionRegionCaCentral1,
		functions.FunctionRegionEuCentral1,
		functions.FunctionRegionEuWest1,
		functions.FunctionRegionEuWest2,
		functions.FunctionRegionEuWest3,
		functions.FunctionRegionSaEast1,
		functions.FunctionRegionUsEast1,
		functions.FunctionRegionUsWest1,
		functions.FunctionRegionUsWest2,
	}

	fmt.Println("All available regions:")
	for _, region := range regions {
		fmt.Printf("  - %s\n", region)
	}

	// Example 4: Invoke with Asia Pacific region
	fmt.Println("\nExample 4: Asia Pacific invocation")
	resp4, err := client.Invoke("hello-world", &functions.InvokeOptions{
		Region: string(functions.FunctionRegionApSoutheast1),
		Body: map[string]string{
			"region": "Singapore",
		},
	})

	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Response from APAC: %v\n", resp4.Data)
	}

	// Example 5: Set region to "any" to let Supabase decide
	fmt.Println("\nExample 5: Use 'any' region (automatic routing)")
	resp5, err := client.Invoke("hello-world", &functions.InvokeOptions{
		Region: string(functions.FunctionRegionAny),
		Body: map[string]string{
			"routing": "automatic",
		},
	})

	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Response with automatic routing: %v\n", resp5.Data)
	}
}
