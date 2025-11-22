package storage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

// StorageAnalyticsClient provides methods for managing Analytics Buckets using Iceberg tables.
// Analytics buckets are optimized for analytical queries and data processing.
//
// This is an alpha feature and may not be available for all account types.
type StorageAnalyticsClient struct {
	url                string
	headers            map[string]string
	httpClient         *http.Client
	shouldThrowOnError bool
}

// NewStorageAnalyticsClient creates a new StorageAnalyticsClient instance.
//
// This is an alpha feature and may not be available for all account types.
//
// Parameters:
//   - url: The base URL for the analytics storage API (typically {baseURL}/iceberg)
//   - headers: HTTP headers to include in requests
//   - httpClient: HTTP client to use for requests
//
// Example:
//
//	client := storage.NewStorageAnalyticsClient(
//	    "https://project.supabase.co/storage/v1/iceberg",
//	    map[string]string{"Authorization": "Bearer token"},
//	    http.DefaultClient,
//	)
func NewStorageAnalyticsClient(url string, headers map[string]string, httpClient *http.Client) *StorageAnalyticsClient {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	if headers == nil {
		headers = make(map[string]string)
	}

	return &StorageAnalyticsClient{
		url:                url,
		headers:            headers,
		httpClient:         httpClient,
		shouldThrowOnError: false,
	}
}

// ThrowOnError enables throwing errors instead of returning them in the response.
// When enabled, failed operations will panic instead of returning an error.
//
// This is an alpha feature and may not be available for all account types.
//
// Returns this instance for method chaining.
//
// Example:
//
//	analytics := client.Analytics().ThrowOnError()
//	bucket, _ := analytics.CreateBucket("my-bucket") // Will panic on error
func (c *StorageAnalyticsClient) ThrowOnError() *StorageAnalyticsClient {
	c.shouldThrowOnError = true
	return c
}

// CreateBucket creates a new analytics bucket using Iceberg tables.
// Analytics buckets are optimized for analytical queries and data processing.
//
// This is an alpha feature and may not be available for all account types.
//
// Parameters:
//   - name: A unique name for the bucket you are creating
//
// Returns the newly created analytics bucket or an error.
//
// Example:
//
//	bucket, err := client.Analytics().CreateBucket("analytics-data")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Printf("Created bucket: %s\n", bucket.Name)
//
// Response:
//
//	&AnalyticBucket{
//	    Name:      "analytics-data",
//	    Type:      "ANALYTICS",
//	    Format:    "iceberg",
//	    CreatedAt: "2024-05-22T22:26:05.100Z",
//	    UpdatedAt: "2024-05-22T22:26:05.100Z",
//	}
func (c *StorageAnalyticsClient) CreateBucket(name string) (*AnalyticBucket, error) {
	payload := map[string]interface{}{
		"name": name,
	}

	resp, err := c.post(fmt.Sprintf("%s/bucket", c.url), payload)
	if err != nil {
		if c.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	var bucket AnalyticBucket
	if err := json.Unmarshal(resp, &bucket); err != nil {
		if c.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	return &bucket, nil
}

// ListBuckets retrieves the details of all Analytics Storage buckets within an existing project.
// Only returns buckets of type 'ANALYTICS'.
//
// This is an alpha feature and may not be available for all account types.
//
// Parameters:
//   - options: Query parameters for listing buckets (optional)
//   - Limit: Maximum number of buckets to return
//   - Offset: Number of buckets to skip
//   - SortColumn: Column to sort by ('id', 'name', 'created_at', 'updated_at')
//   - SortOrder: Sort order ('asc' or 'desc')
//   - Search: Search term to filter bucket names
//
// Returns a list of analytics buckets or an error.
//
// Example:
//
//	buckets, err := client.Analytics().ListBuckets(&storage.ListBucketOptions{
//	    Limit:      ptrInt(10),
//	    Offset:     ptrInt(0),
//	    SortColumn: ptrString("created_at"),
//	    SortOrder:  ptrString("desc"),
//	})
//	if err != nil {
//	    log.Fatal(err)
//	}
//	for _, bucket := range buckets {
//	    fmt.Printf("Bucket: %s (Type: %s)\n", bucket.Name, bucket.Type)
//	}
//
// Response:
//
//	[]AnalyticBucket{
//	    {
//	        Name:      "analytics-data",
//	        Type:      "ANALYTICS",
//	        Format:    "iceberg",
//	        CreatedAt: "2024-05-22T22:26:05.100Z",
//	        UpdatedAt: "2024-05-22T22:26:05.100Z",
//	    },
//	}
func (c *StorageAnalyticsClient) ListBuckets(options *ListBucketOptions) ([]AnalyticBucket, error) {
	queryString := c.listBucketOptionsToQueryString(options)
	reqURL := fmt.Sprintf("%s/bucket%s", c.url, queryString)

	resp, err := c.get(reqURL)
	if err != nil {
		if c.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	var buckets []AnalyticBucket
	if err := json.Unmarshal(resp, &buckets); err != nil {
		if c.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	return buckets, nil
}

// DeleteBucket deletes an existing analytics bucket.
// A bucket can't be deleted with existing objects inside it.
// You must first empty the bucket before deletion.
//
// This is an alpha feature and may not be available for all account types.
//
// Parameters:
//   - bucketName: The unique identifier of the bucket you would like to delete
//
// Returns a success message or an error.
//
// Example:
//
//	resp, err := client.Analytics().DeleteBucket("analytics-data")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Printf("Result: %s\n", resp.Message)
//
// Response:
//
//	&MessageResponse{
//	    Message: "Successfully deleted",
//	}
func (c *StorageAnalyticsClient) DeleteBucket(bucketName string) (*MessageResponse, error) {
	resp, err := c.delete(fmt.Sprintf("%s/bucket/%s", c.url, bucketName), map[string]interface{}{})
	if err != nil {
		if c.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	var result MessageResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		if c.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	return &result, nil
}

// Helper methods for HTTP requests

func (c *StorageAnalyticsClient) get(url string) ([]byte, error) {
	return c.request("GET", url, nil)
}

func (c *StorageAnalyticsClient) post(url string, body interface{}) ([]byte, error) {
	return c.request("POST", url, body)
}

func (c *StorageAnalyticsClient) delete(url string, body interface{}) ([]byte, error) {
	return c.request("DELETE", url, body)
}

func (c *StorageAnalyticsClient) request(method, reqURL string, body interface{}) ([]byte, error) {
	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequest(method, reqURL, bodyReader)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		var storageErr StorageError
		if err := json.Unmarshal(respBody, &storageErr); err != nil {
			return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBody))
		}
		storageErr.StatusCode = resp.StatusCode
		return nil, &storageErr
	}

	return respBody, nil
}

func (c *StorageAnalyticsClient) listBucketOptionsToQueryString(options *ListBucketOptions) string {
	if options == nil {
		return ""
	}

	params := url.Values{}
	if options.Limit != nil {
		params.Add("limit", strconv.Itoa(*options.Limit))
	}
	if options.Offset != nil {
		params.Add("offset", strconv.Itoa(*options.Offset))
	}
	if options.Search != nil {
		params.Add("search", *options.Search)
	}
	if options.SortColumn != nil {
		params.Add("sortColumn", *options.SortColumn)
	}
	if options.SortOrder != nil {
		params.Add("sortOrder", *options.SortOrder)
	}

	if len(params) > 0 {
		return "?" + params.Encode()
	}
	return ""
}
