package functions

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client is the functions client
type Client struct {
	url        string
	httpClient *http.Client
	headers    map[string]string
	region     FunctionRegion
}

// NewClient creates a new functions client
func NewClient(baseURL string, options *ClientOptions) *Client {
	if options == nil {
		options = &ClientOptions{
			HTTPClient: &http.Client{Timeout: 60 * time.Second},
			Headers:    make(map[string]string),
			Region:     string(FunctionRegionAny),
		}
	}

	if options.HTTPClient == nil {
		options.HTTPClient = &http.Client{Timeout: 60 * time.Second}
	}

	region := FunctionRegion(options.Region)
	if region == "" {
		region = FunctionRegionAny
	}

	return &Client{
		url:        baseURL,
		httpClient: options.HTTPClient,
		headers:    options.Headers,
		region:     region,
	}
}

// SetAuth sets the authorization token
func (c *Client) SetAuth(token string) {
	c.headers["Authorization"] = fmt.Sprintf("Bearer %s", token)
}

// Invoke invokes a function
func (c *Client) Invoke(functionName string, options *InvokeOptions) (*FunctionsResponse, error) {
	if options == nil {
		options = &InvokeOptions{
			Method: "POST",
		}
	}

	if options.Method == "" {
		options.Method = "POST"
	}

	// Build URL
	invokeURL := fmt.Sprintf("%s/%s", c.url, functionName)

	// Prepare request body
	var bodyReader io.Reader
	var contentType string

	if options.Body != nil {
		switch v := options.Body.(type) {
		case string:
			bodyReader = bytes.NewReader([]byte(v))
			contentType = "text/plain"
		case []byte:
			bodyReader = bytes.NewReader(v)
			contentType = "application/octet-stream"
		case io.Reader:
			bodyReader = v
			// Don't set content type for io.Reader, let user specify via headers
		default:
			jsonBody, err := json.Marshal(options.Body)
			if err != nil {
				return &FunctionsResponse{
					Data:  nil,
					Error: NewFunctionsFetchError(err),
				}, err
			}
			bodyReader = bytes.NewReader(jsonBody)
			contentType = "application/json"
		}
	}

	// Create request with timeout context if specified
	var req *http.Request
	var err error

	if options.Timeout > 0 {
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(options.Timeout)*time.Millisecond)
		defer cancel()
		req, err = http.NewRequestWithContext(ctx, options.Method, invokeURL, bodyReader)
	} else {
		req, err = http.NewRequest(options.Method, invokeURL, bodyReader)
	}

	if err != nil {
		fetchErr := NewFunctionsFetchError(err)
		return &FunctionsResponse{
			Data:  nil,
			Error: fetchErr,
		}, fetchErr
	}

	// Set content-type header if we determined one and user hasn't overridden
	if contentType != "" {
		// Only set if not already present in options.Headers
		hasContentType := false
		if options.Headers != nil {
			for k := range options.Headers {
				if strings.EqualFold(k, "Content-Type") {
					hasContentType = true
					break
				}
			}
		}
		if !hasContentType {
			req.Header.Set("Content-Type", contentType)
		}
	}

	// Set region header if specified
	region := options.Region
	if region == "" {
		region = string(c.region)
	}
	if region != "" && region != string(FunctionRegionAny) {
		req.Header.Set("x-region", region)
		// Also add as query parameter for compatibility
		q := req.URL.Query()
		q.Set("forceFunctionRegion", region)
		req.URL.RawQuery = q.Encode()
	}

	// Set default headers from client
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}

	// Override with custom headers from options (higher priority)
	if options.Headers != nil {
		for k, v := range options.Headers {
			req.Header.Set(k, v)
		}
	}

	// Execute request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		fetchErr := NewFunctionsFetchError(err)
		return &FunctionsResponse{
			Data:  nil,
			Error: fetchErr,
		}, fetchErr
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		fetchErr := NewFunctionsFetchError(fmt.Errorf("failed to read response: %v", err))
		return &FunctionsResponse{
			Data:     nil,
			Error:    fetchErr,
			Response: resp,
		}, fetchErr
	}

	// Check for relay error
	if resp.Header.Get("x-relay-error") == "true" {
		relayErr := NewFunctionsRelayError(resp)
		return &FunctionsResponse{
			Data:     nil,
			Error:    relayErr,
			Response: resp,
		}, relayErr
	}

	// Check for HTTP errors (non-2xx status)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		httpErr := NewFunctionsHttpError(resp)
		return &FunctionsResponse{
			Data:     nil,
			Error:    httpErr,
			Response: resp,
		}, httpErr
	}

	// Parse response based on content type
	responseContentType := resp.Header.Get("Content-Type")
	var data interface{}

	if len(respBody) > 0 {
		// Extract the main content type (before semicolon)
		mainContentType := strings.Split(responseContentType, ";")[0]
		mainContentType = strings.TrimSpace(mainContentType)

		switch mainContentType {
		case "application/json":
			// Try to parse as JSON
			if err := json.Unmarshal(respBody, &data); err != nil {
				// If JSON parsing fails, return as string
				data = string(respBody)
			}
		case "application/octet-stream", "application/pdf":
			// Return as bytes for binary content
			data = respBody
		case "text/event-stream":
			// For event streams, return the response body as string
			// Note: In real streaming scenarios, users should handle the response themselves
			data = string(respBody)
		case "multipart/form-data":
			// Return raw bytes for form data
			data = respBody
		default:
			// Default to text for all other content types
			data = string(respBody)
		}
	}

	return &FunctionsResponse{
		Data:     data,
		Error:    nil,
		Response: resp,
	}, nil
}
