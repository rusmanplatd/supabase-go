package storage

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewStorageAnalyticsClient(t *testing.T) {
	headers := map[string]string{
		"Authorization": "Bearer test-token",
	}
	client := NewStorageAnalyticsClient("https://test.supabase.co/storage/v1/iceberg", headers, nil)

	if client == nil {
		t.Fatal("Expected client to be created")
	}
	if client.url != "https://test.supabase.co/storage/v1/iceberg" {
		t.Errorf("Expected URL to be set correctly, got %s", client.url)
	}
	if client.httpClient == nil {
		t.Error("Expected httpClient to be set to default")
	}
	if client.shouldThrowOnError {
		t.Error("Expected shouldThrowOnError to be false by default")
	}
}

func TestStorageAnalyticsClient_ThrowOnError(t *testing.T) {
	client := NewStorageAnalyticsClient("https://test.supabase.co/storage/v1/iceberg", nil, nil)

	result := client.ThrowOnError()

	if !client.shouldThrowOnError {
		t.Error("Expected shouldThrowOnError to be true")
	}
	if result != client {
		t.Error("Expected ThrowOnError to return the same instance")
	}
}

func TestStorageAnalyticsClient_CreateBucket(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.Method != "POST" {
			t.Errorf("Expected POST request, got %s", r.Method)
		}
		if r.URL.Path != "/bucket" {
			t.Errorf("Expected path /bucket, got %s", r.URL.Path)
		}

		// Verify request body
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("Failed to decode request body: %v", err)
		}
		if payload["name"] != "test-bucket" {
			t.Errorf("Expected name to be test-bucket, got %v", payload["name"])
		}

		// Send response
		response := AnalyticBucket{
			Name:      "test-bucket",
			Type:      "ANALYTICS",
			Format:    "iceberg",
			CreatedAt: "2024-05-22T22:26:05.100Z",
			UpdatedAt: "2024-05-22T22:26:05.100Z",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewStorageAnalyticsClient(server.URL, nil, nil)
	bucket, err := client.CreateBucket("test-bucket")

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if bucket == nil {
		t.Fatal("Expected bucket to be returned")
	}
	if bucket.Name != "test-bucket" {
		t.Errorf("Expected bucket name to be test-bucket, got %s", bucket.Name)
	}
	if bucket.Type != "ANALYTICS" {
		t.Errorf("Expected bucket type to be ANALYTICS, got %s", bucket.Type)
	}
}

func TestStorageAnalyticsClient_ListBuckets(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.Method != "GET" {
			t.Errorf("Expected GET request, got %s", r.Method)
		}
		if r.URL.Path != "/bucket" {
			t.Errorf("Expected path /bucket, got %s", r.URL.Path)
		}

		// Verify query parameters
		query := r.URL.Query()
		if query.Get("limit") != "10" {
			t.Errorf("Expected limit=10, got %s", query.Get("limit"))
		}
		if query.Get("sortColumn") != "created_at" {
			t.Errorf("Expected sortColumn=created_at, got %s", query.Get("sortColumn"))
		}

		// Send response
		response := []AnalyticBucket{
			{
				Name:      "bucket1",
				Type:      "ANALYTICS",
				Format:    "iceberg",
				CreatedAt: "2024-05-22T22:26:05.100Z",
				UpdatedAt: "2024-05-22T22:26:05.100Z",
			},
			{
				Name:      "bucket2",
				Type:      "ANALYTICS",
				Format:    "iceberg",
				CreatedAt: "2024-05-22T22:27:05.100Z",
				UpdatedAt: "2024-05-22T22:27:05.100Z",
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewStorageAnalyticsClient(server.URL, nil, nil)
	limit := 10
	sortColumn := "created_at"
	buckets, err := client.ListBuckets(&ListBucketOptions{
		Limit:      &limit,
		SortColumn: &sortColumn,
	})

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(buckets) != 2 {
		t.Errorf("Expected 2 buckets, got %d", len(buckets))
	}
	if buckets[0].Name != "bucket1" {
		t.Errorf("Expected first bucket name to be bucket1, got %s", buckets[0].Name)
	}
}

func TestStorageAnalyticsClient_DeleteBucket(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.Method != "DELETE" {
			t.Errorf("Expected DELETE request, got %s", r.Method)
		}
		if r.URL.Path != "/bucket/test-bucket" {
			t.Errorf("Expected path /bucket/test-bucket, got %s", r.URL.Path)
		}

		// Send response
		response := MessageResponse{
			Message: "Successfully deleted",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewStorageAnalyticsClient(server.URL, nil, nil)
	result, err := client.DeleteBucket("test-bucket")

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Fatal("Expected result to be returned")
	}
	if result.Message != "Successfully deleted" {
		t.Errorf("Expected message 'Successfully deleted', got %s", result.Message)
	}
}

func TestStorageAnalyticsClient_ErrorHandling(t *testing.T) {
	// Create a test server that returns an error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		response := StorageError{
			ErrorCode: "invalid_bucket_name",
			Message:   "Bucket name is invalid",
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewStorageAnalyticsClient(server.URL, nil, nil)
	_, err := client.CreateBucket("invalid-name")

	if err == nil {
		t.Fatal("Expected error, got nil")
	}

	storageErr, ok := err.(*StorageError)
	if !ok {
		t.Fatalf("Expected StorageError, got %T", err)
	}
	if storageErr.ErrorCode != "invalid_bucket_name" {
		t.Errorf("Expected error code 'invalid_bucket_name', got %s", storageErr.ErrorCode)
	}
	if storageErr.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code %d, got %d", http.StatusBadRequest, storageErr.StatusCode)
	}
}

func TestClient_Analytics(t *testing.T) {
	headers := map[string]string{
		"Authorization": "Bearer test-token",
	}
	client := NewClient("https://test.supabase.co/storage/v1", &ClientOptions{Headers: headers})

	analytics := client.Analytics()

	if analytics == nil {
		t.Fatal("Expected analytics client to be created")
	}
	if analytics.url != "https://test.supabase.co/storage/v1/iceberg" {
		t.Errorf("Expected analytics URL to have /iceberg suffix, got %s", analytics.url)
	}
}
