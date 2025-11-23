package postgrest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Builder is the base builder for PostgREST requests
// This matches PostgrestBuilder.ts in the JavaScript implementation
type Builder struct {
	url           *url.URL
	headers       map[string]string
	schema        string
	method        string
	body          interface{}
	httpClient    *http.Client
	ctx           context.Context
	isMaybeSingle bool
	throwOnError  bool
}

// newBuilder creates a new base builder
func newBuilder(url *url.URL, headers map[string]string, schema string, httpClient *http.Client) *Builder {
	return &Builder{
		url:        url,
		headers:    headers,
		schema:     schema,
		httpClient: httpClient,
		ctx:        context.Background(),
	}
}

// ThrowOnError sets the throwOnError flag
// If true, errors will be returned directly instead of being wrapped in PostgrestResponse
func (b *Builder) ThrowOnError() *Builder {
	b.throwOnError = true
	return b
}

// execute performs the HTTP request and returns the response
func (b *Builder) execute() (*PostgrestResponse, error) {
	// Prepare request body
	var bodyReader io.Reader
	if b.body != nil {
		jsonBody, err := json.Marshal(b.body)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	// Create request with context
	req, err := http.NewRequestWithContext(b.ctx, b.method, b.url.String(), bodyReader)
	if err != nil {
		return nil, err
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	if b.schema != "" {
		req.Header.Set("Accept-Profile", b.schema)
		req.Header.Set("Content-Profile", b.schema)
	}

	for k, v := range b.headers {
		req.Header.Set(k, v)
	}

	// Execute request
	resp, err := b.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Parse response
	result := &PostgrestResponse{
		StatusCode: resp.StatusCode,
	}

	// Handle errors
	if resp.StatusCode >= 400 {
		var pgErr PostgrestError
		if err := json.Unmarshal(respBody, &pgErr); err != nil {
			pgErr = PostgrestError{
				Message:    string(respBody),
				StatusCode: resp.StatusCode,
			}
		}
		result.Error = &pgErr
		return result, &pgErr
	}

	// Parse data
	if len(respBody) > 0 {
		// Handle maybeSingle case - could be null
		if b.isMaybeSingle && string(respBody) == "null" {
			result.Data = nil
		} else {
			if err := json.Unmarshal(respBody, &result.Data); err != nil {
				return nil, err
			}
		}
	}

	// Parse count header if present
	if countHeader := resp.Header.Get("Content-Range"); countHeader != "" {
		// Parse count from header like "0-9/100"
		parts := strings.Split(countHeader, "/")
		if len(parts) == 2 {
			var count int
			fmt.Sscanf(parts[1], "%d", &count)
			result.Count = &count
		}
	}

	return result, nil
}

// setHeader sets a header value
func (b *Builder) setHeader(key, value string) {
	b.headers[key] = value
}

// appendHeader appends to a header value (for Prefer headers)
func (b *Builder) appendHeader(key, value string) {
	if existing, ok := b.headers[key]; ok {
		b.headers[key] = existing + "," + value
	} else {
		b.headers[key] = value
	}
}

// Execute executes the query and returns the response
func (b *Builder) Execute() (*PostgrestResponse, error) {
	return b.execute()
}
