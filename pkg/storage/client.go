package storage

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// Client is the storage client
type Client struct {
	url                string
	httpClient         *http.Client
	headers            map[string]string
	shouldThrowOnError bool
}

// NewClient creates a new storage client
func NewClient(baseURL string, options *ClientOptions) *Client {
	if options == nil {
		options = &ClientOptions{
			HTTPClient: http.DefaultClient,
			Headers:    make(map[string]string),
		}
	}

	if options.HTTPClient == nil {
		options.HTTPClient = http.DefaultClient
	}

	if options.Headers == nil {
		options.Headers = make(map[string]string)
	}

	// Handle hostname transformation if needed
	finalURL := baseURL
	if options.UseNewHostname != nil && *options.UseNewHostname {
		parsedURL, err := url.Parse(baseURL)
		if err == nil {
			// Check if it's a supabase host
			matched, _ := regexp.MatchString(`supabase\.(co|in|red)$`, parsedURL.Hostname())
			if matched && !strings.Contains(parsedURL.Hostname(), "storage.supabase.") {
				parsedURL.Host = strings.Replace(parsedURL.Host, "supabase.", "storage.supabase.", 1)
				finalURL = strings.TrimSuffix(parsedURL.String(), "/")
			}
		}
	}

	return &Client{
		url:                strings.TrimSuffix(finalURL, "/"),
		httpClient:         options.HTTPClient,
		headers:            options.Headers,
		shouldThrowOnError: false,
	}
}

// ThrowOnError enables throwing errors instead of returning them
func (c *Client) ThrowOnError() *Client {
	c.shouldThrowOnError = true
	return c
}

// From creates a file API for a specific bucket
func (c *Client) From(id string) *StorageFileApi {
	return &StorageFileApi{
		url:                c.url,
		headers:            c.headers,
		bucketId:           &id,
		fetch:              c.httpClient,
		shouldThrowOnError: c.shouldThrowOnError,
	}
}

// Analytics returns a client for analytics bucket operations using Iceberg tables.
// Analytics buckets are optimized for analytical queries and data processing.
//
// This is an alpha feature and may not be available for all account types.
//
// Example:
//
//	analytics := client.Analytics()
//	bucket, err := analytics.CreateBucket("my-analytics-bucket")
func (c *Client) Analytics() *StorageAnalyticsClient {
	return NewStorageAnalyticsClient(c.url+"/iceberg", c.headers, c.httpClient)
}

// ListBuckets retrieves the details of all Storage buckets within an existing project
func (c *Client) ListBuckets(options *ListBucketOptions) ([]Bucket, error) {
	queryString := c.listBucketOptionsToQueryString(options)
	resp, err := c.get(fmt.Sprintf("%s/bucket%s", c.url, queryString))
	if err != nil {
		if c.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	var buckets []Bucket
	if err := json.Unmarshal(resp, &buckets); err != nil {
		if c.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	return buckets, nil
}

// GetBucket retrieves the details of an existing Storage bucket
func (c *Client) GetBucket(id string) (*Bucket, error) {
	resp, err := c.get(fmt.Sprintf("%s/bucket/%s", c.url, id))
	if err != nil {
		if c.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	var bucket Bucket
	if err := json.Unmarshal(resp, &bucket); err != nil {
		if c.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	return &bucket, nil
}

// CreateBucketResponse represents the response from CreateBucket
type CreateBucketResponse struct {
	Name string `json:"name"`
}

// CreateBucket creates a new Storage bucket
func (c *Client) CreateBucket(id string, options *CreateBucketOptions) (*CreateBucketResponse, error) {
	payload := map[string]interface{}{
		"id":     id,
		"name":   id,
		"public": false,
	}

	if options != nil {
		payload["public"] = options.Public
		if options.FileSizeLimit != nil {
			payload["file_size_limit"] = *options.FileSizeLimit
		}
		if options.AllowedMimeTypes != nil {
			payload["allowed_mime_types"] = options.AllowedMimeTypes
		}
		if options.Type != nil {
			payload["type"] = *options.Type
		}
	}

	resp, err := c.post(fmt.Sprintf("%s/bucket", c.url), payload)
	if err != nil {
		if c.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	var result CreateBucketResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		if c.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	return &result, nil
}

// MessageResponse represents a simple message response
type MessageResponse struct {
	Message string `json:"message"`
}

// UpdateBucket updates a Storage bucket
func (c *Client) UpdateBucket(id string, options *UpdateBucketOptions) (*MessageResponse, error) {
	payload := map[string]interface{}{
		"id":     id,
		"name":   id,
		"public": options.Public,
	}

	if options.FileSizeLimit != nil {
		payload["file_size_limit"] = *options.FileSizeLimit
	}
	if options.AllowedMimeTypes != nil {
		payload["allowed_mime_types"] = options.AllowedMimeTypes
	}

	resp, err := c.put(fmt.Sprintf("%s/bucket/%s", c.url, id), payload)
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

// EmptyBucket removes all objects inside a single bucket
func (c *Client) EmptyBucket(id string) (*MessageResponse, error) {
	resp, err := c.post(fmt.Sprintf("%s/bucket/%s/empty", c.url, id), map[string]interface{}{})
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

// DeleteBucket deletes an existing bucket
func (c *Client) DeleteBucket(id string) (*MessageResponse, error) {
	resp, err := c.delete(fmt.Sprintf("%s/bucket/%s", c.url, id), map[string]interface{}{})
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

func (c *Client) get(url string) ([]byte, error) {
	return c.request("GET", url, nil)
}

func (c *Client) post(url string, body interface{}) ([]byte, error) {
	return c.request("POST", url, body)
}

func (c *Client) put(url string, body interface{}) ([]byte, error) {
	return c.request("PUT", url, body)
}

func (c *Client) delete(url string, body interface{}) ([]byte, error) {
	return c.request("DELETE", url, body)
}

func (c *Client) request(method, reqURL string, body interface{}) ([]byte, error) {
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

func (c *Client) listBucketOptionsToQueryString(options *ListBucketOptions) string {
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

// CreateBucketOptions contains options for creating a bucket
type CreateBucketOptions struct {
	Public           bool        `json:"public"`
	FileSizeLimit    *int        `json:"file_size_limit,omitempty"`
	AllowedMimeTypes []string    `json:"allowed_mime_types,omitempty"`
	Type             *BucketType `json:"type,omitempty"`
}

// UpdateBucketOptions contains options for updating a bucket
type UpdateBucketOptions struct {
	Public           bool     `json:"public"`
	FileSizeLimit    *int     `json:"file_size_limit,omitempty"`
	AllowedMimeTypes []string `json:"allowed_mime_types,omitempty"`
}

// StorageFileApi provides file operations for a bucket
type StorageFileApi struct {
	url                string
	headers            map[string]string
	bucketId           *string
	fetch              *http.Client
	shouldThrowOnError bool
}

// ThrowOnError enables throwing errors instead of returning them
func (fa *StorageFileApi) ThrowOnError() *StorageFileApi {
	fa.shouldThrowOnError = true
	return fa
}

// Upload uploads a file to an existing bucket
func (fa *StorageFileApi) Upload(path string, fileBody io.Reader, fileOptions *FileOptions) (*FileUploadResponse, error) {
	return fa.uploadOrUpdate("POST", path, fileBody, fileOptions)
}

// Update replaces an existing file at the specified path with a new one
func (fa *StorageFileApi) Update(path string, fileBody io.Reader, fileOptions *FileOptions) (*FileUploadResponse, error) {
	return fa.uploadOrUpdate("PUT", path, fileBody, fileOptions)
}

func (fa *StorageFileApi) uploadOrUpdate(method string, path string, fileBody io.Reader, fileOptions *FileOptions) (*FileUploadResponse, error) {
	// Read file content
	fileContent, err := io.ReadAll(fileBody)
	if err != nil {
		return nil, err
	}

	cleanPath := fa.removeEmptyFolders(path)
	finalPath := fa.getFinalPath(cleanPath)

	reqURL := fmt.Sprintf("%s/object/%s", fa.url, finalPath)
	req, err := http.NewRequest(method, reqURL, bytes.NewReader(fileContent))
	if err != nil {
		return nil, err
	}

	// Set default options
	cacheControl := "3600"
	contentType := "text/plain;charset=UTF-8"
	upsert := false

	if fileOptions != nil {
		if fileOptions.CacheControl != nil {
			cacheControl = *fileOptions.CacheControl
		}
		if fileOptions.ContentType != nil {
			contentType = *fileOptions.ContentType
		}
		if fileOptions.Upsert != nil {
			upsert = *fileOptions.Upsert
		}
	}

	// Set headers
	req.Header.Set("cache-control", fmt.Sprintf("max-age=%s", cacheControl))
	req.Header.Set("content-type", contentType)

	if method == "POST" {
		req.Header.Set("x-upsert", strconv.FormatBool(upsert))
	}

	// Add metadata if present
	if fileOptions != nil && fileOptions.Metadata != nil {
		metadataJSON, err := fa.encodeMetadata(fileOptions.Metadata)
		if err == nil {
			req.Header.Set("x-metadata", fa.toBase64(metadataJSON))
		}
	}

	// Add custom headers
	for k, v := range fa.headers {
		req.Header.Set(k, v)
	}

	if fileOptions != nil && fileOptions.Headers != nil {
		for k, v := range fileOptions.Headers {
			req.Header.Set(k, v)
		}
	}

	resp, err := fa.fetch.Do(req)
	if err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	if resp.StatusCode >= 400 {
		var storageErr StorageError
		if err := json.Unmarshal(respBody, &storageErr); err != nil {
			return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBody))
		}
		storageErr.StatusCode = resp.StatusCode
		if fa.shouldThrowOnError {
			panic(&storageErr)
		}
		return nil, &storageErr
	}

	var uploadResp FileUploadResponse
	if err := json.Unmarshal(respBody, &uploadResp); err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	uploadResp.Path = cleanPath
	uploadResp.FullPath = uploadResp.Key

	return &uploadResp, nil
}

// UploadToSignedUrl uploads a file with a token generated from createSignedUploadUrl
func (fa *StorageFileApi) UploadToSignedUrl(path string, token string, fileBody io.Reader, fileOptions *FileOptions) (*FileUploadResponse, error) {
	cleanPath := fa.removeEmptyFolders(path)
	finalPath := fa.getFinalPath(cleanPath)

	reqURL := fmt.Sprintf("%s/object/upload/sign/%s?token=%s", fa.url, finalPath, url.QueryEscape(token))

	// Read file content
	fileContent, err := io.ReadAll(fileBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("PUT", reqURL, bytes.NewReader(fileContent))
	if err != nil {
		return nil, err
	}

	// Set default options
	cacheControl := "3600"
	contentType := "text/plain;charset=UTF-8"
	upsert := false

	if fileOptions != nil {
		if fileOptions.CacheControl != nil {
			cacheControl = *fileOptions.CacheControl
		}
		if fileOptions.ContentType != nil {
			contentType = *fileOptions.ContentType
		}
		if fileOptions.Upsert != nil {
			upsert = *fileOptions.Upsert
		}
	}

	req.Header.Set("cache-control", fmt.Sprintf("max-age=%s", cacheControl))
	req.Header.Set("content-type", contentType)
	req.Header.Set("x-upsert", strconv.FormatBool(upsert))

	for k, v := range fa.headers {
		req.Header.Set(k, v)
	}

	resp, err := fa.fetch.Do(req)
	if err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	if resp.StatusCode >= 400 {
		var storageErr StorageError
		if err := json.Unmarshal(respBody, &storageErr); err != nil {
			return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBody))
		}
		storageErr.StatusCode = resp.StatusCode
		if fa.shouldThrowOnError {
			panic(&storageErr)
		}
		return nil, &storageErr
	}

	var uploadResp FileUploadResponse
	if err := json.Unmarshal(respBody, &uploadResp); err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	uploadResp.Path = cleanPath
	uploadResp.FullPath = uploadResp.Key

	return &uploadResp, nil
}

// CreateSignedUploadUrl creates a signed upload URL
func (fa *StorageFileApi) CreateSignedUploadUrl(path string, options *CreateSignedUploadUrlOptions) (*SignedUploadURLResponse, error) {
	finalPath := fa.getFinalPath(path)

	headers := make(map[string]string)
	for k, v := range fa.headers {
		headers[k] = v
	}

	if options != nil && options.Upsert {
		headers["x-upsert"] = "true"
	}

	reqURL := fmt.Sprintf("%s/object/upload/sign/%s", fa.url, finalPath)
	resp, err := fa.post(reqURL, map[string]interface{}{}, headers)
	if err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	var result struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	parsedURL, err := url.Parse(fa.url + result.URL)
	if err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	token := parsedURL.Query().Get("token")
	if token == "" {
		err := &StorageError{Message: "No token returned by API"}
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	return &SignedUploadURLResponse{
		SignedURL: parsedURL.String(),
		Path:      path,
		Token:     token,
	}, nil
}

// Download downloads a file from a private bucket
func (fa *StorageFileApi) Download(path string, options *DownloadOptions) ([]byte, error) {
	wantsTransformation := options != nil && options.Transform != nil
	renderPath := "object"
	if wantsTransformation {
		renderPath = "render/image/authenticated"
	}

	transformQuery := ""
	if wantsTransformation {
		transformQuery = fa.transformOptsToQueryString(options.Transform)
	}

	queryString := ""
	if transformQuery != "" {
		queryString = "?" + transformQuery
	}

	finalPath := fa.getFinalPath(path)
	downloadURL := fmt.Sprintf("%s/%s/%s%s", fa.url, renderPath, finalPath, queryString)

	req, err := http.NewRequest("GET", downloadURL, nil)
	if err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	for k, v := range fa.headers {
		req.Header.Set(k, v)
	}

	resp, err := fa.fetch.Do(req)
	if err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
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
		if fa.shouldThrowOnError {
			panic(&storageErr)
		}
		return nil, &storageErr
	}

	return io.ReadAll(resp.Body)
}

// Info retrieves the details of an existing file
func (fa *StorageFileApi) Info(path string) (*FileObjectV2, error) {
	finalPath := fa.getFinalPath(path)

	resp, err := fa.get(fmt.Sprintf("%s/object/info/%s", fa.url, finalPath))
	if err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	var fileInfo FileObjectV2
	if err := json.Unmarshal(resp, &fileInfo); err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	return &fileInfo, nil
}

// Exists checks the existence of a file
func (fa *StorageFileApi) Exists(path string) (bool, error) {
	finalPath := fa.getFinalPath(path)

	reqURL := fmt.Sprintf("%s/object/%s", fa.url, finalPath)
	req, err := http.NewRequest("HEAD", reqURL, nil)
	if err != nil {
		return false, err
	}

	for k, v := range fa.headers {
		req.Header.Set(k, v)
	}

	resp, err := fa.fetch.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 200 {
		return true, nil
	}

	if resp.StatusCode == 400 || resp.StatusCode == 404 {
		return false, nil
	}

	return false, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
}

// Move moves an existing file to a new path
func (fa *StorageFileApi) Move(fromPath string, toPath string, options *DestinationOptions) (*MessageResponse, error) {
	payload := map[string]interface{}{
		"bucketId":       fa.bucketId,
		"sourceKey":      fromPath,
		"destinationKey": toPath,
	}

	if options != nil && options.DestinationBucket != nil {
		payload["destinationBucket"] = *options.DestinationBucket
	}

	resp, err := fa.post(fmt.Sprintf("%s/object/move", fa.url), payload, fa.headers)
	if err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	var result MessageResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	return &result, nil
}

// Copy copies an existing file to a new path
func (fa *StorageFileApi) Copy(fromPath string, toPath string, options *DestinationOptions) (*CopyResponse, error) {
	payload := map[string]interface{}{
		"bucketId":       fa.bucketId,
		"sourceKey":      fromPath,
		"destinationKey": toPath,
	}

	if options != nil && options.DestinationBucket != nil {
		payload["destinationBucket"] = *options.DestinationBucket
	}

	resp, err := fa.post(fmt.Sprintf("%s/object/copy", fa.url), payload, fa.headers)
	if err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	var result struct {
		Key string `json:"Key"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	return &CopyResponse{Path: result.Key}, nil
}

// CreateSignedUrl creates a signed URL
func (fa *StorageFileApi) CreateSignedUrl(path string, expiresIn int, options *CreateSignedUrlOptions) (*SignedURLResponse, error) {
	finalPath := fa.getFinalPath(path)

	payload := map[string]interface{}{
		"expiresIn": expiresIn,
	}

	if options != nil && options.Transform != nil {
		payload["transform"] = options.Transform
	}

	resp, err := fa.post(fmt.Sprintf("%s/object/sign/%s", fa.url, finalPath), payload, fa.headers)
	if err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	var result struct {
		SignedURL string `json:"signedURL"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	downloadQueryParam := ""
	if options != nil && options.Download != nil {
		switch v := options.Download.(type) {
		case bool:
			if v {
				downloadQueryParam = "&download="
			}
		case string:
			downloadQueryParam = "&download=" + url.QueryEscape(v)
		}
	}

	signedUrl := fa.url + result.SignedURL + downloadQueryParam

	return &SignedURLResponse{
		SignedUrl: signedUrl,
	}, nil
}

// CreateSignedUrls creates multiple signed URLs
func (fa *StorageFileApi) CreateSignedUrls(paths []string, expiresIn int, options *CreateSignedUrlsOptions) ([]SignedURLResponse, error) {
	payload := map[string]interface{}{
		"expiresIn": expiresIn,
		"paths":     paths,
	}

	resp, err := fa.post(fmt.Sprintf("%s/object/sign/%s", fa.url, *fa.bucketId), payload, fa.headers)
	if err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	var results []SignedURLResponse
	if err := json.Unmarshal(resp, &results); err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	downloadQueryParam := ""
	if options != nil && options.Download != nil {
		switch v := options.Download.(type) {
		case bool:
			if v {
				downloadQueryParam = "&download="
			}
		case string:
			downloadQueryParam = "&download=" + url.QueryEscape(v)
		}
	}

	for i := range results {
		if results[i].SignedURL != "" {
			results[i].SignedUrl = fa.url + results[i].SignedURL + downloadQueryParam
		}
	}

	return results, nil
}

// GetPublicUrl gets the public URL for a file
func (fa *StorageFileApi) GetPublicUrl(path string, options *PublicURLOptions) *PublicURLResponse {
	finalPath := fa.getFinalPath(path)
	queryParams := []string{}

	downloadQueryParam := ""
	if options != nil && options.Download != nil {
		switch v := options.Download.(type) {
		case bool:
			if v {
				downloadQueryParam = "download="
			}
		case string:
			downloadQueryParam = "download=" + url.QueryEscape(v)
		}
	}

	if downloadQueryParam != "" {
		queryParams = append(queryParams, downloadQueryParam)
	}

	wantsTransformation := options != nil && options.Transform != nil
	renderPath := "object"
	if wantsTransformation {
		renderPath = "render/image"
	}

	transformQuery := ""
	if wantsTransformation {
		transformQuery = fa.transformOptsToQueryString(options.Transform)
	}

	if transformQuery != "" {
		queryParams = append(queryParams, transformQuery)
	}

	queryString := ""
	if len(queryParams) > 0 {
		queryString = "?" + strings.Join(queryParams, "&")
	}

	publicUrl := fmt.Sprintf("%s/%s/public/%s%s", fa.url, renderPath, finalPath, queryString)

	return &PublicURLResponse{
		PublicURL: publicUrl,
	}
}

// Remove deletes files within the same bucket
func (fa *StorageFileApi) Remove(paths []string) ([]FileObject, error) {
	payload := map[string]interface{}{
		"prefixes": paths,
	}

	resp, err := fa.delete(fmt.Sprintf("%s/object/%s", fa.url, *fa.bucketId), payload, fa.headers)
	if err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	var files []FileObject
	if err := json.Unmarshal(resp, &files); err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	return files, nil
}

// List lists all the files and folders within a path of the bucket
func (fa *StorageFileApi) List(path *string, options *SearchOptions, parameters *FetchParameters) ([]FileObject, error) {
	defaultOptions := &SearchOptions{
		Limit:  intPtr(100),
		Offset: intPtr(0),
		SortBy: &SortBy{
			Column: "name",
			Order:  "asc",
		},
	}

	// Merge options
	if options != nil {
		if options.Limit != nil {
			defaultOptions.Limit = options.Limit
		}
		if options.Offset != nil {
			defaultOptions.Offset = options.Offset
		}
		if options.SortBy != nil {
			defaultOptions.SortBy = options.SortBy
		}
		if options.Search != nil {
			defaultOptions.Search = options.Search
		}
	}

	prefix := ""
	if path != nil {
		prefix = *path
	}

	payload := map[string]interface{}{
		"limit":  *defaultOptions.Limit,
		"offset": *defaultOptions.Offset,
		"sortBy": defaultOptions.SortBy,
		"prefix": prefix,
	}

	if defaultOptions.Search != nil {
		payload["search"] = *defaultOptions.Search
	}

	var ctx context.Context
	if parameters != nil && parameters.Signal != nil {
		ctx = parameters.Signal
	} else {
		ctx = context.Background()
	}

	resp, err := fa.postWithContext(ctx, fmt.Sprintf("%s/object/list/%s", fa.url, *fa.bucketId), payload, fa.headers)
	if err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	var files []FileObject
	if err := json.Unmarshal(resp, &files); err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	return files, nil
}

// ListV2 lists files with cursor-based pagination
func (fa *StorageFileApi) ListV2(options *SearchV2Options, parameters *FetchParameters) (*SearchV2Result, error) {
	payload := map[string]interface{}{}

	if options != nil {
		if options.Limit != nil {
			payload["limit"] = *options.Limit
		}
		if options.Prefix != nil {
			payload["prefix"] = *options.Prefix
		}
		if options.Cursor != nil {
			payload["cursor"] = *options.Cursor
		}
		if options.WithDelimiter != nil {
			payload["with_delimiter"] = *options.WithDelimiter
		}
		if options.SortBy != nil {
			payload["sortBy"] = options.SortBy
		}
	}

	var ctx context.Context
	if parameters != nil && parameters.Signal != nil {
		ctx = parameters.Signal
	} else {
		ctx = context.Background()
	}

	resp, err := fa.postWithContext(ctx, fmt.Sprintf("%s/object/list-v2/%s", fa.url, *fa.bucketId), payload, fa.headers)
	if err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	var result SearchV2Result
	if err := json.Unmarshal(resp, &result); err != nil {
		if fa.shouldThrowOnError {
			panic(err)
		}
		return nil, err
	}

	return &result, nil
}

// Helper methods

func (fa *StorageFileApi) get(url string) ([]byte, error) {
	return fa.request("GET", url, nil, fa.headers)
}

func (fa *StorageFileApi) post(url string, body interface{}, headers map[string]string) ([]byte, error) {
	return fa.request("POST", url, body, headers)
}

func (fa *StorageFileApi) postWithContext(ctx context.Context, url string, body interface{}, headers map[string]string) ([]byte, error) {
	return fa.requestWithContext(ctx, "POST", url, body, headers)
}

func (fa *StorageFileApi) delete(url string, body interface{}, headers map[string]string) ([]byte, error) {
	return fa.request("DELETE", url, body, headers)
}

func (fa *StorageFileApi) request(method, reqURL string, body interface{}, headers map[string]string) ([]byte, error) {
	return fa.requestWithContext(context.Background(), method, reqURL, body, headers)
}

func (fa *StorageFileApi) requestWithContext(ctx context.Context, method, reqURL string, body interface{}, headers map[string]string) ([]byte, error) {
	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, reqURL, bodyReader)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := fa.fetch.Do(req)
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

func (fa *StorageFileApi) getFinalPath(path string) string {
	return fmt.Sprintf("%s/%s", *fa.bucketId, strings.TrimPrefix(path, "/"))
}

func (fa *StorageFileApi) removeEmptyFolders(path string) string {
	path = strings.Trim(path, "/")
	re := regexp.MustCompile(`/+`)
	return re.ReplaceAllString(path, "/")
}

func (fa *StorageFileApi) transformOptsToQueryString(transform *TransformOptions) string {
	if transform == nil {
		return ""
	}

	params := url.Values{}
	if transform.Width != nil {
		params.Add("width", strconv.Itoa(*transform.Width))
	}
	if transform.Height != nil {
		params.Add("height", strconv.Itoa(*transform.Height))
	}
	if transform.Resize != nil {
		params.Add("resize", *transform.Resize)
	}
	if transform.Format != nil {
		params.Add("format", *transform.Format)
	}
	if transform.Quality != nil {
		params.Add("quality", strconv.Itoa(*transform.Quality))
	}

	return params.Encode()
}

func (fa *StorageFileApi) encodeMetadata(metadata map[string]interface{}) (string, error) {
	if metadata == nil {
		return "", nil
	}

	data, err := json.Marshal(metadata)
	if err != nil {
		return "", err
	}

	return string(data), nil
}

func (fa *StorageFileApi) toBase64(data string) string {
	return base64.StdEncoding.EncodeToString([]byte(data))
}

// Helper function
func intPtr(i int) *int {
	return &i
}

// Additional option types

// CreateSignedUrlsOptions contains options for createSignedUrls
type CreateSignedUrlsOptions struct {
	Download interface{} `json:"download,omitempty"`
}
