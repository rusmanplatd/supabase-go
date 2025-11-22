package postgrest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client is the PostgREST client
type Client struct {
	url        string
	httpClient *http.Client
	headers    map[string]string
	schema     string
}

// NewClient creates a new PostgREST client
func NewClient(baseURL string, options *ClientOptions) *Client {
	if options == nil {
		options = &ClientOptions{
			HTTPClient: &http.Client{Timeout: 30 * time.Second},
			Headers:    make(map[string]string),
			Schema:     "public",
		}
	}

	if options.HTTPClient == nil {
		options.HTTPClient = &http.Client{Timeout: 30 * time.Second}
	}

	return &Client{
		url:        baseURL,
		httpClient: options.HTTPClient,
		headers:    options.Headers,
		schema:     options.Schema,
	}
}

// From creates a query builder for a table or view
func (c *Client) From(table string) *QueryBuilder {
	return &QueryBuilder{
		client: c,
		table:  table,
		url:    fmt.Sprintf("%s/%s", c.url, table),
	}
}

// Schema switches to a different schema
func (c *Client) Schema(schema string) *Client {
	newClient := *c
	newClient.schema = schema
	return &newClient
}

// Rpc calls a PostgreSQL function
func (c *Client) Rpc(fn string, args map[string]interface{}, options *RpcOptions) *FilterBuilder {
	if options == nil {
		options = &RpcOptions{}
	}

	method := "POST"
	var body interface{} = args
	rpcURL := fmt.Sprintf("%s/rpc/%s", c.url, fn)

	if options.Head {
		method = "HEAD"
		// Convert args to query params
		u, _ := url.Parse(rpcURL)
		q := u.Query()
		for k, v := range args {
			q.Set(k, fmt.Sprintf("%v", v))
		}
		u.RawQuery = q.Encode()
		rpcURL = u.String()
		body = nil
	} else if options.Get {
		method = "GET"
		// Convert args to query params
		u, _ := url.Parse(rpcURL)
		q := u.Query()
		for k, v := range args {
			q.Set(k, fmt.Sprintf("%v", v))
		}
		u.RawQuery = q.Encode()
		rpcURL = u.String()
		body = nil
	}

	fb := &FilterBuilder{
		client:  c,
		method:  method,
		url:     rpcURL,
		body:    body,
		headers: make(map[string]string),
		params:  make(map[string]string),
	}

	if options.Count != "" {
		fb.headers["Prefer"] = fmt.Sprintf("count=%s", options.Count)
	}

	return fb
}

// QueryBuilder builds queries for a table
type QueryBuilder struct {
	client *Client
	table  string
	url    string
}

// Select performs a SELECT query
func (qb *QueryBuilder) Select(columns string, options *SelectOptions) *FilterBuilder {
	if options == nil {
		options = &SelectOptions{}
	}

	method := "GET"
	if options.Head {
		method = "HEAD"
	}

	fb := &FilterBuilder{
		client:  qb.client,
		method:  method,
		url:     qb.url,
		headers: make(map[string]string),
		params:  make(map[string]string),
	}

	if columns != "" && columns != "*" {
		fb.params["select"] = columns
	}

	if options.Count != "" {
		fb.headers["Prefer"] = fmt.Sprintf("count=%s", options.Count)
	}

	return fb
}

// Insert performs an INSERT operation
func (qb *QueryBuilder) Insert(data interface{}, options *InsertOptions) *FilterBuilder {
	if options == nil {
		options = &InsertOptions{Returning: "representation"}
	}

	fb := &FilterBuilder{
		client:  qb.client,
		method:  "POST",
		url:     qb.url,
		body:    data,
		headers: make(map[string]string),
		params:  make(map[string]string),
	}

	prefer := []string{}
	if options.Returning != "" {
		prefer = append(prefer, fmt.Sprintf("return=%s", options.Returning))
	}
	if options.Count != "" {
		prefer = append(prefer, fmt.Sprintf("count=%s", options.Count))
	}
	if len(prefer) > 0 {
		fb.headers["Prefer"] = strings.Join(prefer, ",")
	}

	if options.OnConflict != "" {
		fb.params["on_conflict"] = options.OnConflict
	}

	return fb
}

// Update performs an UPDATE operation
func (qb *QueryBuilder) Update(data interface{}, options *UpdateOptions) *FilterBuilder {
	if options == nil {
		options = &UpdateOptions{Returning: "representation"}
	}

	fb := &FilterBuilder{
		client:  qb.client,
		method:  "PATCH",
		url:     qb.url,
		body:    data,
		headers: make(map[string]string),
		params:  make(map[string]string),
	}

	prefer := []string{}
	if options.Returning != "" {
		prefer = append(prefer, fmt.Sprintf("return=%s", options.Returning))
	}
	if options.Count != "" {
		prefer = append(prefer, fmt.Sprintf("count=%s", options.Count))
	}
	if len(prefer) > 0 {
		fb.headers["Prefer"] = strings.Join(prefer, ",")
	}

	return fb
}

// Upsert performs an UPSERT operation
func (qb *QueryBuilder) Upsert(data interface{}, options *UpsertOptions) *FilterBuilder {
	if options == nil {
		options = &UpsertOptions{Returning: "representation"}
	}

	fb := &FilterBuilder{
		client:  qb.client,
		method:  "POST",
		url:     qb.url,
		body:    data,
		headers: make(map[string]string),
		params:  make(map[string]string),
	}

	prefer := []string{"resolution=merge-duplicates"}
	if options.Returning != "" {
		prefer = append(prefer, fmt.Sprintf("return=%s", options.Returning))
	}
	if options.Count != "" {
		prefer = append(prefer, fmt.Sprintf("count=%s", options.Count))
	}
	if options.IgnoreDuplicates {
		prefer[0] = "resolution=ignore-duplicates"
	}
	fb.headers["Prefer"] = strings.Join(prefer, ",")

	if options.OnConflict != "" {
		fb.params["on_conflict"] = options.OnConflict
	}

	return fb
}

// Delete performs a DELETE operation
func (qb *QueryBuilder) Delete(options *DeleteOptions) *FilterBuilder {
	if options == nil {
		options = &DeleteOptions{Returning: "representation"}
	}

	fb := &FilterBuilder{
		client:  qb.client,
		method:  "DELETE",
		url:     qb.url,
		headers: make(map[string]string),
		params:  make(map[string]string),
	}

	prefer := []string{}
	if options.Returning != "" {
		prefer = append(prefer, fmt.Sprintf("return=%s", options.Returning))
	}
	if options.Count != "" {
		prefer = append(prefer, fmt.Sprintf("count=%s", options.Count))
	}
	if len(prefer) > 0 {
		fb.headers["Prefer"] = strings.Join(prefer, ",")
	}

	return fb
}

// FilterBuilder builds filters and executes queries
type FilterBuilder struct {
	client  *Client
	method  string
	url     string
	body    interface{}
	headers map[string]string
	params  map[string]string
}

// Eq adds an equality filter
func (fb *FilterBuilder) Eq(column, value string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("eq.%s", value)
	return fb
}

// Neq adds a not equal filter
func (fb *FilterBuilder) Neq(column, value string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("neq.%s", value)
	return fb
}

// Gt adds a greater than filter
func (fb *FilterBuilder) Gt(column, value string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("gt.%s", value)
	return fb
}

// Gte adds a greater than or equal filter
func (fb *FilterBuilder) Gte(column, value string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("gte.%s", value)
	return fb
}

// Lt adds a less than filter
func (fb *FilterBuilder) Lt(column, value string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("lt.%s", value)
	return fb
}

// Lte adds a less than or equal filter
func (fb *FilterBuilder) Lte(column, value string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("lte.%s", value)
	return fb
}

// Like adds a LIKE filter
func (fb *FilterBuilder) Like(column, pattern string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("like.%s", pattern)
	return fb
}

// Ilike adds a case-insensitive LIKE filter
func (fb *FilterBuilder) Ilike(column, pattern string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("ilike.%s", pattern)
	return fb
}

// In adds an IN filter
func (fb *FilterBuilder) In(column string, values []string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("in.(%s)", strings.Join(values, ","))
	return fb
}

// Is adds an IS filter (for NULL checks)
func (fb *FilterBuilder) Is(column, value string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("is.%s", value)
	return fb
}

// Order adds ordering
func (fb *FilterBuilder) Order(column string, options *OrderOptions) *FilterBuilder {
	if options == nil {
		options = &OrderOptions{Ascending: true}
	}

	order := column
	if !options.Ascending {
		order += ".desc"
	}
	if options.NullsFirst {
		order += ".nullsfirst"
	} else {
		order += ".nullslast"
	}

	fb.params["order"] = order
	return fb
}

// Limit adds a limit
func (fb *FilterBuilder) Limit(count int) *FilterBuilder {
	fb.params["limit"] = fmt.Sprintf("%d", count)
	return fb
}

// Range adds a range
func (fb *FilterBuilder) Range(from, to int) *FilterBuilder {
	fb.headers["Range"] = fmt.Sprintf("%d-%d", from, to)
	return fb
}

// Single expects a single row response
func (fb *FilterBuilder) Single() *FilterBuilder {
	fb.headers["Accept"] = "application/vnd.pgrst.object+json"
	return fb
}

// MaybeSingle expects zero or one row
func (fb *FilterBuilder) MaybeSingle() *FilterBuilder {
	fb.headers["Accept"] = "application/vnd.pgrst.object+json"
	fb.headers["Prefer"] = "return=representation,count=exact"
	return fb
}

// Execute executes the query
func (fb *FilterBuilder) Execute() (*PostgrestResponse, error) {
	return fb.executeRequest(false)
}

// ExecuteSingle executes the query expecting a single result
func (fb *FilterBuilder) ExecuteSingle() (*PostgrestSingleResponse, error) {
	resp, err := fb.executeRequest(true)
	if err != nil {
		return nil, err
	}

	return &PostgrestSingleResponse{
		Data:       resp.Data,
		Error:      resp.Error,
		StatusCode: resp.StatusCode,
	}, nil
}

func (fb *FilterBuilder) executeRequest(single bool) (*PostgrestResponse, error) {
	// Build URL with query params
	u, err := url.Parse(fb.url)
	if err != nil {
		return nil, err
	}

	q := u.Query()
	for k, v := range fb.params {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()

	// Prepare request body
	var bodyReader io.Reader
	if fb.body != nil {
		jsonBody, err := json.Marshal(fb.body)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	// Create request
	req, err := http.NewRequest(fb.method, u.String(), bodyReader)
	if err != nil {
		return nil, err
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if fb.client.schema != "" {
		req.Header.Set("Accept-Profile", fb.client.schema)
		req.Header.Set("Content-Profile", fb.client.schema)
	}

	for k, v := range fb.client.headers {
		req.Header.Set(k, v)
	}
	for k, v := range fb.headers {
		req.Header.Set(k, v)
	}

	// Execute request
	resp, err := fb.client.httpClient.Do(req)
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
		if err := json.Unmarshal(respBody, &result.Data); err != nil {
			return nil, err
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

// Not adds a NOT filter
func (fb *FilterBuilder) Not(column, operator, value string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("not.%s.%s", operator, value)
	return fb
}

// Or adds an OR filter
func (fb *FilterBuilder) Or(filters string) *FilterBuilder {
	fb.params["or"] = fmt.Sprintf("(%s)", filters)
	return fb
}

// Filter adds a generic filter
func (fb *FilterBuilder) Filter(column, operator, value string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("%s.%s", operator, value)
	return fb
}

// Match adds filters to match multiple columns
func (fb *FilterBuilder) Match(query map[string]interface{}) *FilterBuilder {
	for column, value := range query {
		fb.params[column] = fmt.Sprintf("eq.%v", value)
	}
	return fb
}

// Contains checks if column contains value (for arrays/ranges)
func (fb *FilterBuilder) Contains(column string, value interface{}) *FilterBuilder {
	switch v := value.(type) {
	case []string:
		fb.params[column] = fmt.Sprintf("cs.{%s}", strings.Join(v, ","))
	case []interface{}:
		vals := make([]string, len(v))
		for i, val := range v {
			vals[i] = fmt.Sprintf("%v", val)
		}
		fb.params[column] = fmt.Sprintf("cs.{%s}", strings.Join(vals, ","))
	default:
		fb.params[column] = fmt.Sprintf("cs.%v", value)
	}
	return fb
}

// ContainedBy checks if column is contained by value (for arrays/ranges)
func (fb *FilterBuilder) ContainedBy(column string, value interface{}) *FilterBuilder {
	switch v := value.(type) {
	case []string:
		fb.params[column] = fmt.Sprintf("cd.{%s}", strings.Join(v, ","))
	case []interface{}:
		vals := make([]string, len(v))
		for i, val := range v {
			vals[i] = fmt.Sprintf("%v", val)
		}
		fb.params[column] = fmt.Sprintf("cd.{%s}", strings.Join(vals, ","))
	default:
		fb.params[column] = fmt.Sprintf("cd.%v", value)
	}
	return fb
}

// RangeLt checks if range is less than
func (fb *FilterBuilder) RangeLt(column, rangeVal string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("sl.%s", rangeVal)
	return fb
}

// RangeGt checks if range is greater than
func (fb *FilterBuilder) RangeGt(column, rangeVal string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("sr.%s", rangeVal)
	return fb
}

// RangeGte checks if range is greater than or equal
func (fb *FilterBuilder) RangeGte(column, rangeVal string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("nxl.%s", rangeVal)
	return fb
}

// RangeLte checks if range is less than or equal
func (fb *FilterBuilder) RangeLte(column, rangeVal string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("nxr.%s", rangeVal)
	return fb
}

// RangeAdjacent checks if ranges are adjacent
func (fb *FilterBuilder) RangeAdjacent(column, rangeVal string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("adj.%s", rangeVal)
	return fb
}

// Overlaps checks if values overlap (for arrays/ranges)
func (fb *FilterBuilder) Overlaps(column string, value interface{}) *FilterBuilder {
	switch v := value.(type) {
	case []string:
		fb.params[column] = fmt.Sprintf("ov.{%s}", strings.Join(v, ","))
	case []interface{}:
		vals := make([]string, len(v))
		for i, val := range v {
			vals[i] = fmt.Sprintf("%v", val)
		}
		fb.params[column] = fmt.Sprintf("ov.{%s}", strings.Join(vals, ","))
	default:
		fb.params[column] = fmt.Sprintf("ov.%v", value)
	}
	return fb
}

// TextSearch performs full-text search
func (fb *FilterBuilder) TextSearch(column, query string, options *TextSearchOptions) *FilterBuilder {
	searchType := "plain"
	config := ""

	if options != nil {
		if options.Type != "" {
			searchType = options.Type
		}
		if options.Config != "" {
			config = fmt.Sprintf("(%s)", options.Config)
		}
	}

	fb.params[column] = fmt.Sprintf("%s%sfts%s.%s", searchType, config, config, query)
	return fb
}
