package functions

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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
func (c *Client) Invoke(functionName string, options *InvokeOptions) (*FunctionResponse, error) {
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
		default:
			jsonBody, err := json.Marshal(options.Body)
			if err != nil {
				return nil, err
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
		return nil, err
	}

	// Set headers
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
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

	// Set default headers
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}

	// Override with custom headers
	if options.Headers != nil {
		for k, v := range options.Headers {
			req.Header.Set(k, v)
		}
	}

	// Execute request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return &FunctionResponse{
			Error: &FunctionsError{
				Message: fmt.Sprintf("fetch error: %v", err),
			},
		}, err
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return &FunctionResponse{
			StatusCode: resp.StatusCode,
			Error: &FunctionsError{
				Message: fmt.Sprintf("failed to read response: %v", err),
			},
		}, err
	}

	// Check for relay error
	if resp.Header.Get("x-relay-error") == "true" {
		return &FunctionResponse{
			StatusCode: resp.StatusCode,
			Error: &FunctionsError{
				Message: "relay error",
				Context: string(respBody),
			},
		}, &FunctionsError{Message: "relay error"}
	}

	// Check for HTTP errors
	if resp.StatusCode >= 400 {
		return &FunctionResponse{
				StatusCode: resp.StatusCode,
				Error: &FunctionsError{
					Message: fmt.Sprintf("HTTP %d: %s", resp.StatusCode, string(respBody)),
				},
			}, &FunctionsError{
				Message: fmt.Sprintf("HTTP %d", resp.StatusCode),
			}
	}

	// Parse response based on content type
	contentType = resp.Header.Get("Content-Type")
	var data interface{}

	if len(respBody) > 0 {
		if contentType == "application/json" {
			if err := json.Unmarshal(respBody, &data); err != nil {
				// If JSON parsing fails, return as string
				data = string(respBody)
			}
		} else {
			// For non-JSON responses, return as string
			data = string(respBody)
		}
	}

	return &FunctionResponse{
		Data:       data,
		StatusCode: resp.StatusCode,
	}, nil
}
