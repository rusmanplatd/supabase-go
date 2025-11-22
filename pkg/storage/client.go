package storage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Client is the storage client
type Client struct {
	url        string
	httpClient *http.Client
	headers    map[string]string
}

// NewClient creates a new storage client
func NewClient(baseURL string, options *ClientOptions) *Client {
	if options == nil {
		options = &ClientOptions{
			HTTPClient: &http.Client{Timeout: 60 * time.Second},
			Headers:    make(map[string]string),
		}
	}

	if options.HTTPClient == nil {
		options.HTTPClient = &http.Client{Timeout: 60 * time.Second}
	}

	return &Client{
		url:        baseURL,
		httpClient: options.HTTPClient,
		headers:    options.Headers,
	}
}

// From creates a file API for a specific bucket
func (c *Client) From(bucket string) *FileAPI {
	return &FileAPI{
		client: c,
		bucket: bucket,
	}
}

// ListBuckets lists all buckets
func (c *Client) ListBuckets() ([]Bucket, error) {
	resp, err := c.request("GET", "/bucket", nil)
	if err != nil {
		return nil, err
	}

	var buckets []Bucket
	if err := json.Unmarshal(resp, &buckets); err != nil {
		return nil, err
	}

	return buckets, nil
}

// GetBucket gets a bucket by ID
func (c *Client) GetBucket(id string) (*Bucket, error) {
	resp, err := c.request("GET", fmt.Sprintf("/bucket/%s", id), nil)
	if err != nil {
		return nil, err
	}

	var bucket Bucket
	if err := json.Unmarshal(resp, &bucket); err != nil {
		return nil, err
	}

	return &bucket, nil
}

// CreateBucket creates a new bucket
func (c *Client) CreateBucket(id string, options *BucketOptions) (*Bucket, error) {
	if options == nil {
		options = &BucketOptions{}
	}

	payload := map[string]interface{}{
		"id":     id,
		"name":   id,
		"public": options.Public,
	}
	if options.FileSizeLimit != nil {
		payload["file_size_limit"] = *options.FileSizeLimit
	}
	if len(options.AllowedMimeTypes) > 0 {
		payload["allowed_mime_types"] = options.AllowedMimeTypes
	}

	resp, err := c.request("POST", "/bucket", payload)
	if err != nil {
		return nil, err
	}

	var bucket Bucket
	if err := json.Unmarshal(resp, &bucket); err != nil {
		return nil, err
	}

	return &bucket, nil
}

// UpdateBucket updates a bucket
func (c *Client) UpdateBucket(id string, options *BucketOptions) (*Bucket, error) {
	if options == nil {
		options = &BucketOptions{}
	}

	payload := map[string]interface{}{
		"public": options.Public,
	}
	if options.FileSizeLimit != nil {
		payload["file_size_limit"] = *options.FileSizeLimit
	}
	if len(options.AllowedMimeTypes) > 0 {
		payload["allowed_mime_types"] = options.AllowedMimeTypes
	}

	resp, err := c.request("PUT", fmt.Sprintf("/bucket/%s", id), payload)
	if err != nil {
		return nil, err
	}

	var bucket Bucket
	if err := json.Unmarshal(resp, &bucket); err != nil {
		return nil, err
	}

	return &bucket, nil
}

// EmptyBucket empties a bucket
func (c *Client) EmptyBucket(id string) error {
	_, err := c.request("POST", fmt.Sprintf("/bucket/%s/empty", id), nil)
	return err
}

// DeleteBucket deletes a bucket
func (c *Client) DeleteBucket(id string) error {
	_, err := c.request("DELETE", fmt.Sprintf("/bucket/%s", id), nil)
	return err
}

func (c *Client) request(method, path string, body interface{}) ([]byte, error) {
	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequest(method, c.url+path, bodyReader)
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

// FileAPI provides file operations for a bucket
type FileAPI struct {
	client *Client
	bucket string
}

// Upload uploads a file
func (fa *FileAPI) Upload(path string, file io.Reader, options *UploadOptions) (*FileUploadResponse, error) {
	if options == nil {
		options = &UploadOptions{}
	}

	// Read file content
	fileContent, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	// Build URL
	uploadURL := fmt.Sprintf("%s/object/%s/%s", fa.client.url, fa.bucket, path)

	req, err := http.NewRequest("POST", uploadURL, bytes.NewReader(fileContent))
	if err != nil {
		return nil, err
	}

	// Set headers
	if options.ContentType != "" {
		req.Header.Set("Content-Type", options.ContentType)
	} else {
		req.Header.Set("Content-Type", "application/octet-stream")
	}
	if options.CacheControl != "" {
		req.Header.Set("Cache-Control", options.CacheControl)
	}
	if options.Upsert {
		req.Header.Set("x-upsert", "true")
	}

	for k, v := range fa.client.headers {
		req.Header.Set(k, v)
	}

	resp, err := fa.client.httpClient.Do(req)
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

	var uploadResp FileUploadResponse
	if err := json.Unmarshal(respBody, &uploadResp); err != nil {
		return nil, err
	}

	return &uploadResp, nil
}

// Download downloads a file
func (fa *FileAPI) Download(path string) ([]byte, error) {
	downloadURL := fmt.Sprintf("%s/object/%s/%s", fa.client.url, fa.bucket, path)

	req, err := http.NewRequest("GET", downloadURL, nil)
	if err != nil {
		return nil, err
	}

	for k, v := range fa.client.headers {
		req.Header.Set(k, v)
	}

	resp, err := fa.client.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		var storageErr StorageError
		if err := json.Unmarshal(respBody, &storageErr); err != nil {
			return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBody))
		}
		storageErr.StatusCode = resp.StatusCode
		return nil, &storageErr
	}

	return io.ReadAll(resp.Body)
}

// List lists files in a path
func (fa *FileAPI) List(path string, options *ListOptions) ([]FileObject, error) {
	if options == nil {
		options = &ListOptions{}
	}

	payload := map[string]interface{}{
		"prefix": path,
	}
	if options.Limit > 0 {
		payload["limit"] = options.Limit
	}
	if options.Offset > 0 {
		payload["offset"] = options.Offset
	}
	if options.Search != "" {
		payload["search"] = options.Search
	}
	if options.SortBy != nil {
		payload["sortBy"] = map[string]string{
			"column": options.SortBy.Column,
			"order":  options.SortBy.Order,
		}
	}

	resp, err := fa.client.request("POST", fmt.Sprintf("/object/list/%s", fa.bucket), payload)
	if err != nil {
		return nil, err
	}

	var files []FileObject
	if err := json.Unmarshal(resp, &files); err != nil {
		return nil, err
	}

	return files, nil
}

// Move moves a file
func (fa *FileAPI) Move(fromPath, toPath string) error {
	payload := map[string]string{
		"bucketId":       fa.bucket,
		"sourceKey":      fromPath,
		"destinationKey": toPath,
	}

	_, err := fa.client.request("POST", fmt.Sprintf("/object/move"), payload)
	return err
}

// Copy copies a file
func (fa *FileAPI) Copy(fromPath, toPath string) error {
	payload := map[string]string{
		"bucketId":       fa.bucket,
		"sourceKey":      fromPath,
		"destinationKey": toPath,
	}

	_, err := fa.client.request("POST", fmt.Sprintf("/object/copy"), payload)
	return err
}

// Remove removes files
func (fa *FileAPI) Remove(paths []string) ([]FileObject, error) {
	payload := map[string]interface{}{
		"prefixes": paths,
	}

	resp, err := fa.client.request("DELETE", fmt.Sprintf("/object/%s", fa.bucket), payload)
	if err != nil {
		return nil, err
	}

	var files []FileObject
	if err := json.Unmarshal(resp, &files); err != nil {
		return nil, err
	}

	return files, nil
}

// CreateSignedURL creates a signed URL for a file
func (fa *FileAPI) CreateSignedURL(path string, expiresIn int, options *SignedURLOptions) (*SignedURLResponse, error) {
	if options == nil {
		options = &SignedURLOptions{}
	}

	payload := map[string]interface{}{
		"expiresIn": expiresIn,
	}

	if options.Download {
		payload["download"] = true
	}

	if options.Transform != nil {
		transform := make(map[string]interface{})
		if options.Transform.Width > 0 {
			transform["width"] = options.Transform.Width
		}
		if options.Transform.Height > 0 {
			transform["height"] = options.Transform.Height
		}
		if options.Transform.Resize != "" {
			transform["resize"] = options.Transform.Resize
		}
		if options.Transform.Format != "" {
			transform["format"] = options.Transform.Format
		}
		if options.Transform.Quality > 0 {
			transform["quality"] = options.Transform.Quality
		}
		payload["transform"] = transform
	}

	resp, err := fa.client.request("POST", fmt.Sprintf("/object/sign/%s/%s", fa.bucket, path), payload)
	if err != nil {
		return nil, err
	}

	var signedResp SignedURLResponse
	if err := json.Unmarshal(resp, &signedResp); err != nil {
		return nil, err
	}

	return &signedResp, nil
}

// GetPublicURL gets the public URL for a file
func (fa *FileAPI) GetPublicURL(path string, options *PublicURLOptions) (*PublicURLResponse, error) {
	if options == nil {
		options = &PublicURLOptions{}
	}

	publicURL := fmt.Sprintf("%s/object/public/%s/%s", fa.client.url, fa.bucket, path)

	// Add query parameters
	params := url.Values{}
	if options.Download {
		params.Add("download", "true")
	}

	if options.Transform != nil {
		if options.Transform.Width > 0 {
			params.Add("width", fmt.Sprintf("%d", options.Transform.Width))
		}
		if options.Transform.Height > 0 {
			params.Add("height", fmt.Sprintf("%d", options.Transform.Height))
		}
		if options.Transform.Resize != "" {
			params.Add("resize", options.Transform.Resize)
		}
		if options.Transform.Format != "" {
			params.Add("format", options.Transform.Format)
		}
		if options.Transform.Quality > 0 {
			params.Add("quality", fmt.Sprintf("%d", options.Transform.Quality))
		}
	}

	if len(params) > 0 {
		publicURL += "?" + params.Encode()
	}

	return &PublicURLResponse{
		PublicURL: publicURL,
		Path:      path,
	}, nil
}

// GetMetadata retrieves file metadata without downloading the file
func (fa *FileAPI) GetMetadata(path string) (*FileObject, error) {
	// Use the list endpoint with a specific path to get metadata
	files, err := fa.List(path, &ListOptions{
		Limit: 1,
	})
	if err != nil {
		return nil, err
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("file not found: %s", path)
	}

	return &files[0], nil
}

// Update updates a file
func (fa *FileAPI) Update(path string, file io.Reader, options *UpdateOptions) (*FileUploadResponse, error) {
	if options == nil {
		options = &UpdateOptions{}
	}

	// Read file content
	fileContent, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	// Build URL
	updateURL := fmt.Sprintf("%s/object/%s/%s", fa.client.url, fa.bucket, path)

	req, err := http.NewRequest("PUT", updateURL, bytes.NewReader(fileContent))
	if err != nil {
		return nil, err
	}

	// Set headers
	if options.ContentType != "" {
		req.Header.Set("Content-Type", options.ContentType)
	} else {
		req.Header.Set("Content-Type", "application/octet-stream")
	}
	if options.CacheControl != "" {
		req.Header.Set("Cache-Control", options.CacheControl)
	}
	if options.Upsert {
		req.Header.Set("x-upsert", "true")
	}

	for k, v := range fa.client.headers {
		req.Header.Set(k, v)
	}

	resp, err := fa.client.httpClient.Do(req)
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

	var uploadResp FileUploadResponse
	if err := json.Unmarshal(respBody, &uploadResp); err != nil {
		return nil, err
	}

	return &uploadResp, nil
}

// CreateSignedURLs creates signed URLs for multiple files
func (fa *FileAPI) CreateSignedURLs(paths []string, expiresIn int) ([]SignedURLResponse, error) {
	results := make([]SignedURLResponse, 0, len(paths))

	for _, path := range paths {
		signedURL, err := fa.CreateSignedURL(path, expiresIn, nil)
		if err != nil {
			results = append(results, SignedURLResponse{
				Path: path,
				Error: &StorageError{
					Message: err.Error(),
				},
			})
		} else {
			results = append(results, *signedURL)
		}
	}

	return results, nil
}
