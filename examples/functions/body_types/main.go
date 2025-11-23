package main

import (
	"bytes"
	"fmt"
	"log"
	"strings"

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

	// Example 1: JSON body (map/struct)
	fmt.Println("Example 1: JSON body")
	resp1, err := client.Invoke("echo", &functions.InvokeOptions{
		Body: map[string]interface{}{
			"name":   "John Doe",
			"age":    30,
			"active": true,
			"tags":   []string{"developer", "golang"},
		},
	})

	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Response: %v\n", resp1.Data)
		fmt.Printf("Content-Type: %s\n", resp1.Response.Header.Get("Content-Type"))
	}

	// Example 2: String body (plain text)
	fmt.Println("\nExample 2: Plain text body")
	resp2, err := client.Invoke("echo", &functions.InvokeOptions{
		Body: "Hello, this is plain text!",
	})

	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Response: %v\n", resp2.Data)
	}

	// Example 3: Binary body (bytes)
	fmt.Println("\nExample 3: Binary/byte body")
	binaryData := []byte{0x48, 0x65, 0x6C, 0x6C, 0x6F} // "Hello" in bytes
	resp3, err := client.Invoke("process-binary", &functions.InvokeOptions{
		Body: binaryData,
	})

	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		// Binary responses are returned as []byte
		if data, ok := resp3.Data.([]byte); ok {
			fmt.Printf("Binary response length: %d bytes\n", len(data))
		} else {
			fmt.Printf("Response: %v\n", resp3.Data)
		}
	}

	// Example 4: io.Reader body (stream)
	fmt.Println("\nExample 4: io.Reader body (streaming)")
	reader := strings.NewReader("Streamed content from io.Reader")
	resp4, err := client.Invoke("process-stream", &functions.InvokeOptions{
		Body: reader,
		Headers: map[string]string{
			"Content-Type": "text/plain", // Must specify content-type for io.Reader
		},
	})

	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Response: %v\n", resp4.Data)
	}

	// Example 5: Large binary buffer
	fmt.Println("\nExample 5: Large binary buffer")
	largeBuffer := bytes.NewBuffer(make([]byte, 1024*100)) // 100KB
	resp5, err := client.Invoke("upload", &functions.InvokeOptions{
		Body: largeBuffer,
		Headers: map[string]string{
			"Content-Type": "application/octet-stream",
		},
	})

	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Upload successful: %v\n", resp5.Data)
	}

	// Example 6: Custom content-type override
	fmt.Println("\nExample 6: Custom Content-Type override")
	resp6, err := client.Invoke("custom-parser", &functions.InvokeOptions{
		Body: `{"custom": "format"}`,
		Headers: map[string]string{
			"Content-Type": "application/x-custom", // Override default JSON content-type
		},
	})

	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Response: %v\n", resp6.Data)
	}

	// Example 7: Handling different response content types
	fmt.Println("\nExample 7: Different response types")

	// JSON response
	jsonResp, _ := client.Invoke("json-response", nil)
	if jsonResp != nil && jsonResp.Error == nil {
		// Response is automatically parsed as JSON
		if jsonData, ok := jsonResp.Data.(map[string]interface{}); ok {
			fmt.Printf("JSON response: %v\n", jsonData)
		}
	}

	// Binary/PDF response
	pdfResp, _ := client.Invoke("pdf-generator", nil)
	if pdfResp != nil && pdfResp.Error == nil {
		// Response is returned as []byte for binary content
		if pdfData, ok := pdfResp.Data.([]byte); ok {
			fmt.Printf("PDF size: %d bytes\n", len(pdfData))
			// You can save this to a file
			// os.WriteFile("output.pdf", pdfData, 0644)
		}
	}

	// Example 8: Empty body (GET-like POST)
	fmt.Println("\nExample 8: Empty body")
	resp8, err := client.Invoke("status", &functions.InvokeOptions{
		Method: "POST",
		Body:   nil, // No body
	})

	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Status: %v\n", resp8.Data)
	}
}
