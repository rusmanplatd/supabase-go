package functions

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Test client initialization
func TestNewClient(t *testing.T) {
	client := NewClient("https://test.supabase.co/functions/v1", nil)

	if client == nil {
		t.Fatal("Expected client to be created")
	}

	if client.url != "https://test.supabase.co/functions/v1" {
		t.Errorf("Expected URL to be set correctly, got %s", client.url)
	}

	if client.region != FunctionRegionAny {
		t.Errorf("Expected default region to be 'any', got %s", client.region)
	}
}

// Test client initialization with options
func TestNewClientWithOptions(t *testing.T) {
	headers := map[string]string{
		"Authorization": "Bearer test-token",
		"Custom-Header": "custom-value",
	}

	client := NewClient("https://test.supabase.co/functions/v1", &ClientOptions{
		Headers: headers,
		Region:  string(FunctionRegionUsEast1),
	})

	if client.region != FunctionRegionUsEast1 {
		t.Errorf("Expected region to be us-east-1, got %s", client.region)
	}

	if client.headers["Authorization"] != "Bearer test-token" {
		t.Error("Expected Authorization header to be set")
	}
}

// Test SetAuth method
func TestSetAuth(t *testing.T) {
	client := NewClient("https://test.supabase.co/functions/v1", nil)
	client.SetAuth("new-token")

	if client.headers["Authorization"] != "Bearer new-token" {
		t.Errorf("Expected Authorization to be 'Bearer new-token', got %s", client.headers["Authorization"])
	}
}

// Test successful function invocation
func TestInvokeSuccess(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Hello World",
		})
	}))
	defer server.Close()

	client := NewClient(server.URL, nil)
	resp, err := client.Invoke("test-function", nil)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if resp.Error != nil {
		t.Fatalf("Expected no error in response, got %v", resp.Error)
	}

	if resp.Response.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.Response.StatusCode)
	}
}

// Test function invocation with JSON body
func TestInvokeWithJSONBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify content type
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Expected Content-Type application/json, got %s", r.Header.Get("Content-Type"))
		}

		// Read and verify body
		body, _ := io.ReadAll(r.Body)
		var data map[string]interface{}
		json.Unmarshal(body, &data)

		if data["name"] != "test" {
			t.Errorf("Expected name=test in body")
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}))
	defer server.Close()

	client := NewClient(server.URL, nil)
	resp, err := client.Invoke("test", &InvokeOptions{
		Body: map[string]string{"name": "test"},
	})

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if resp.Error != nil {
		t.Fatalf("Expected no error in response")
	}
}

// Test function invocation with string body
func TestInvokeWithStringBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "text/plain" {
			t.Errorf("Expected Content-Type text/plain, got %s", r.Header.Get("Content-Type"))
		}

		body, _ := io.ReadAll(r.Body)
		if string(body) != "test string" {
			t.Errorf("Expected body 'test string', got %s", string(body))
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}))
	defer server.Close()

	client := NewClient(server.URL, nil)
	resp, err := client.Invoke("test", &InvokeOptions{
		Body: "test string",
	})

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if resp.Data != "ok" {
		t.Errorf("Expected data 'ok', got %v", resp.Data)
	}
}

// Test function invocation with byte body
func TestInvokeWithByteBody(t *testing.T) {
	testData := []byte{0x48, 0x65, 0x6C, 0x6C, 0x6F}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/octet-stream" {
			t.Errorf("Expected Content-Type application/octet-stream, got %s", r.Header.Get("Content-Type"))
		}

		body, _ := io.ReadAll(r.Body)
		if string(body) != string(testData) {
			t.Errorf("Expected body to match test data")
		}

		w.Header().Set("Content-Type", "application/octet-stream")
		w.WriteHeader(http.StatusOK)
		w.Write(testData)
	}))
	defer server.Close()

	client := NewClient(server.URL, nil)
	resp, err := client.Invoke("test", &InvokeOptions{
		Body: testData,
	})

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Binary responses should be []byte
	if data, ok := resp.Data.([]byte); ok {
		if string(data) != string(testData) {
			t.Errorf("Expected response data to match test data")
		}
	} else {
		t.Errorf("Expected response data to be []byte")
	}
}

// Test HTTP error response
func TestInvokeHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Bad Request"))
	}))
	defer server.Close()

	client := NewClient(server.URL, nil)
	resp, err := client.Invoke("test", nil)

	if err == nil {
		t.Fatal("Expected error")
	}

	if _, ok := err.(*FunctionsHttpError); !ok {
		t.Errorf("Expected FunctionsHttpError, got %T", err)
	}

	if resp.Response.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.Response.StatusCode)
	}
}

// Test relay error
func TestInvokeRelayError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("x-relay-error", "true")
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte("Relay Error"))
	}))
	defer server.Close()

	client := NewClient(server.URL, nil)
	resp, err := client.Invoke("test", nil)

	if err == nil {
		t.Fatal("Expected error")
	}

	relayErr, ok := err.(*FunctionsRelayError)
	if !ok {
		t.Fatalf("Expected FunctionsRelayError, got %T", err)
	}

	if relayErr.Message != "Relay Error invoking the Edge Function" {
		t.Errorf("Unexpected error message: %s", relayErr.Message)
	}

	if resp.Response.StatusCode != http.StatusBadGateway {
		t.Errorf("Expected status 502, got %d", resp.Response.StatusCode)
	}
}

// Test region header
func TestInvokeWithRegion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check x-region header
		if r.Header.Get("x-region") != string(FunctionRegionUsEast1) {
			t.Errorf("Expected x-region header to be us-east-1, got %s", r.Header.Get("x-region"))
		}

		// Check query parameter
		if r.URL.Query().Get("forceFunctionRegion") != string(FunctionRegionUsEast1) {
			t.Errorf("Expected forceFunctionRegion query param")
		}

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(server.URL, nil)
	_, err := client.Invoke("test", &InvokeOptions{
		Region: string(FunctionRegionUsEast1),
	})

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}

// Test custom headers
func TestInvokeWithCustomHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Custom-Header") != "custom-value" {
			t.Errorf("Expected X-Custom-Header to be custom-value")
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(server.URL, nil)
	_, err := client.Invoke("test", &InvokeOptions{
		Headers: map[string]string{
			"X-Custom-Header": "custom-value",
		},
	})

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}

// Test header priority (invoke > client)
func TestHeaderPriority(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer invoke-token" {
			t.Errorf("Expected Authorization to be invoke-token, got %s", auth)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(server.URL, &ClientOptions{
		Headers: map[string]string{
			"Authorization": "Bearer client-token",
		},
	})

	_, err := client.Invoke("test", &InvokeOptions{
		Headers: map[string]string{
			"Authorization": "Bearer invoke-token",
		},
	})

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}

// Test timeout
func TestInvokeTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Simulate slow response
		time.Sleep(2 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(server.URL, nil)
	_, err := client.Invoke("test", &InvokeOptions{
		Timeout: 500, // 500ms timeout
	})

	if err == nil {
		t.Fatal("Expected timeout error")
	}

	if _, ok := err.(*FunctionsFetchError); !ok {
		t.Errorf("Expected FunctionsFetchError for timeout, got %T", err)
	}
}

// Test different HTTP methods
func TestInvokeDifferentMethods(t *testing.T) {
	methods := []string{"GET", "POST", "PUT", "PATCH", "DELETE"}

	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != method {
					t.Errorf("Expected method %s, got %s", method, r.Method)
				}
				w.WriteHeader(http.StatusOK)
			}))
			defer server.Close()

			client := NewClient(server.URL, nil)
			_, err := client.Invoke("test", &InvokeOptions{
				Method: method,
			})

			if err != nil {
				t.Fatalf("Expected no error for %s, got %v", method, err)
			}
		})
	}
}

// Test content-type override
func TestContentTypeOverride(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/x-custom" {
			t.Errorf("Expected Content-Type to be application/x-custom, got %s", r.Header.Get("Content-Type"))
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(server.URL, nil)
	_, err := client.Invoke("test", &InvokeOptions{
		Body: map[string]string{"test": "data"},
		Headers: map[string]string{
			"Content-Type": "application/x-custom",
		},
	})

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}

// Test io.Reader body
func TestInvokeWithIOReader(t *testing.T) {
	testString := "test reader content"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if string(body) != testString {
			t.Errorf("Expected body '%s', got '%s'", testString, string(body))
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(server.URL, nil)
	reader := strings.NewReader(testString)

	_, err := client.Invoke("test", &InvokeOptions{
		Body: reader,
		Headers: map[string]string{
			"Content-Type": "text/plain",
		},
	})

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}

// Test region in client options
func TestClientRegion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-region") != string(FunctionRegionEuWest1) {
			t.Errorf("Expected x-region to be eu-west-1")
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(server.URL, &ClientOptions{
		Region: string(FunctionRegionEuWest1),
	})

	_, err := client.Invoke("test", nil)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}

// Test region override
func TestRegionOverride(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-region") != string(FunctionRegionApSouth1) {
			t.Errorf("Expected x-region to be ap-south-1 (overridden)")
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(server.URL, &ClientOptions{
		Region: string(FunctionRegionEuWest1),
	})

	// Override region in invoke options
	_, err := client.Invoke("test", &InvokeOptions{
		Region: string(FunctionRegionApSouth1),
	})

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}
