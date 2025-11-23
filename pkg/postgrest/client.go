package postgrest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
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
func (c *Client) From(relation string) *QueryBuilder {
	// Validate relation name (matching JavaScript implementation)
	if relation == "" || strings.TrimSpace(relation) == "" {
		panic("Invalid relation name: relation must be a non-empty string")
	}

	tableURL := fmt.Sprintf("%s/%s", c.url, relation)
	parsedURL, _ := url.Parse(tableURL)

	return &QueryBuilder{
		client: c,
		table:  relation,
		url:    parsedURL,
	}
}

// newFilterBuilder creates a new FilterBuilder with proper initialization
func newFilterBuilder(client *Client, method string, urlStr string, body interface{}) *FilterBuilder {
	parsedURL, _ := url.Parse(urlStr)

	// Create base builder
	builder := newBuilder(parsedURL, make(map[string]string), client.schema, client.httpClient)
	builder.method = method
	builder.body = body

	// Copy client headers
	for k, v := range client.headers {
		builder.headers[k] = v
	}

	// Create transform builder
	transformBuilder := newTransformBuilder(builder)

	// Create filter builder
	return &FilterBuilder{
		TransformBuilder: transformBuilder,
		client:           client,
		params:           make(map[string]string),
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

	if options.Head || options.Get {
		if options.Head {
			method = "HEAD"
		} else {
			method = "GET"
		}

		// Convert args to query params
		u, _ := url.Parse(rpcURL)
		q := u.Query()
		for k, v := range args {
			// Handle array values with special syntax
			if arr, ok := v.([]interface{}); ok {
				vals := make([]string, len(arr))
				for i, val := range arr {
					vals[i] = fmt.Sprintf("%v", val)
				}
				q.Set(k, fmt.Sprintf("{%s}", strings.Join(vals, ",")))
			} else {
				q.Set(k, fmt.Sprintf("%v", v))
			}
		}
		u.RawQuery = q.Encode()
		rpcURL = u.String()
		body = nil
	}

	fb := newFilterBuilder(c, method, rpcURL, body)

	if options.Count != "" {
		fb.appendHeader("Prefer", fmt.Sprintf("count=%s", options.Count))
	}

	return fb
}

// QueryBuilder builds queries for a table
type QueryBuilder struct {
	client *Client
	table  string
	url    *url.URL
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

	fb := newFilterBuilder(qb.client, method, qb.url.String(), nil)

	if columns != "" && columns != "*" {
		fb.params["select"] = columns
	}

	if options.Count != "" {
		fb.appendHeader("Prefer", fmt.Sprintf("count=%s", options.Count))
	}

	return fb
}

// Insert performs an INSERT operation
func (qb *QueryBuilder) Insert(data interface{}, options *InsertOptions) *FilterBuilder {
	if options == nil {
		options = &InsertOptions{}
	}

	fb := newFilterBuilder(qb.client, "POST", qb.url.String(), data)

	prefer := []string{}
	if options.Returning != "" {
		prefer = append(prefer, fmt.Sprintf("return=%s", options.Returning))
	}
	if options.Count != "" {
		prefer = append(prefer, fmt.Sprintf("count=%s", options.Count))
	}
	if len(prefer) > 0 {
		for _, p := range prefer {
			fb.appendHeader("Prefer", p)
		}
	}

	// Handle array inserts - auto-detect columns
	if arr, ok := data.([]interface{}); ok && len(arr) > 0 {
		columns := make(map[string]bool)
		for _, item := range arr {
			if m, ok := item.(map[string]interface{}); ok {
				for k := range m {
					columns[k] = true
				}
			}
		}
		if len(columns) > 0 {
			colNames := make([]string, 0, len(columns))
			for k := range columns {
				colNames = append(colNames, fmt.Sprintf("\"%s\"", k))
			}
			fb.params["columns"] = strings.Join(colNames, ",")
		}
	}

	// Handle defaultToNull option
	if !options.DefaultToNull {
		fb.appendHeader("Prefer", "missing=default")
	}

	if options.OnConflict != "" {
		fb.params["on_conflict"] = options.OnConflict
	}

	return fb
}

// Update performs an UPDATE operation
func (qb *QueryBuilder) Update(data interface{}, options *UpdateOptions) *FilterBuilder {
	if options == nil {
		options = &UpdateOptions{}
	}

	fb := newFilterBuilder(qb.client, "PATCH", qb.url.String(), data)

	prefer := []string{}
	if options.Returning != "" {
		prefer = append(prefer, fmt.Sprintf("return=%s", options.Returning))
	}
	if options.Count != "" {
		prefer = append(prefer, fmt.Sprintf("count=%s", options.Count))
	}
	if len(prefer) > 0 {
		for _, p := range prefer {
			fb.appendHeader("Prefer", p)
		}
	}

	return fb
}

// Upsert performs an UPSERT operation
func (qb *QueryBuilder) Upsert(data interface{}, options *UpsertOptions) *FilterBuilder {
	if options == nil {
		options = &UpsertOptions{}
	}

	fb := newFilterBuilder(qb.client, "POST", qb.url.String(), data)

	resolution := "merge"
	if options.IgnoreDuplicates {
		resolution = "ignore"
	}
	fb.appendHeader("Prefer", fmt.Sprintf("resolution=%s-duplicates", resolution))

	if options.Returning != "" {
		fb.appendHeader("Prefer", fmt.Sprintf("return=%s", options.Returning))
	}
	if options.Count != "" {
		fb.appendHeader("Prefer", fmt.Sprintf("count=%s", options.Count))
	}

	// Handle array upserts - auto-detect columns
	if arr, ok := data.([]interface{}); ok && len(arr) > 0 {
		columns := make(map[string]bool)
		for _, item := range arr {
			if m, ok := item.(map[string]interface{}); ok {
				for k := range m {
					columns[k] = true
				}
			}
		}
		if len(columns) > 0 {
			colNames := make([]string, 0, len(columns))
			for k := range columns {
				colNames = append(colNames, fmt.Sprintf("\"%s\"", k))
			}
			fb.params["columns"] = strings.Join(colNames, ",")
		}
	}

	// Handle defaultToNull option
	if !options.DefaultToNull {
		fb.appendHeader("Prefer", "missing=default")
	}

	if options.OnConflict != "" {
		fb.params["on_conflict"] = options.OnConflict
	}

	return fb
}

// Delete performs a DELETE operation
func (qb *QueryBuilder) Delete(options *DeleteOptions) *FilterBuilder {
	if options == nil {
		options = &DeleteOptions{}
	}

	fb := newFilterBuilder(qb.client, "DELETE", qb.url.String(), nil)

	if options.Returning != "" {
		fb.appendHeader("Prefer", fmt.Sprintf("return=%s", options.Returning))
	}
	if options.Count != "" {
		fb.appendHeader("Prefer", fmt.Sprintf("count=%s", options.Count))
	}

	return fb
}

// FilterBuilder builds filters and executes queries
// This matches PostgrestFilterBuilder.ts which extends PostgrestTransformBuilder
type FilterBuilder struct {
	*TransformBuilder
	client *Client
	params map[string]string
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

// LikeAllOf matches only rows where column matches all of patterns case-sensitively
func (fb *FilterBuilder) LikeAllOf(column string, patterns []string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("like(all).{%s}", strings.Join(patterns, ","))
	return fb
}

// LikeAnyOf matches only rows where column matches any of patterns case-sensitively
func (fb *FilterBuilder) LikeAnyOf(column string, patterns []string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("like(any).{%s}", strings.Join(patterns, ","))
	return fb
}

// IlikeAllOf matches only rows where column matches all of patterns case-insensitively
func (fb *FilterBuilder) IlikeAllOf(column string, patterns []string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("ilike(all).{%s}", strings.Join(patterns, ","))
	return fb
}

// IlikeAnyOf matches only rows where column matches any of patterns case-insensitively
func (fb *FilterBuilder) IlikeAnyOf(column string, patterns []string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("ilike(any).{%s}", strings.Join(patterns, ","))
	return fb
}

// RegexMatch matches only rows where column matches the PostgreSQL regex pattern case-sensitively (using the ~ operator)
func (fb *FilterBuilder) RegexMatch(column, pattern string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("match.%s", pattern)
	return fb
}

// RegexIMatch matches only rows where column matches the PostgreSQL regex pattern case-insensitively (using the ~* operator)
func (fb *FilterBuilder) RegexIMatch(column, pattern string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("imatch.%s", pattern)
	return fb
}

// IsDistinct matches only rows where column IS DISTINCT FROM value
// Unlike Neq, this treats NULL as a comparable value
func (fb *FilterBuilder) IsDistinct(column string, value interface{}) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("isdistinct.%v", value)
	return fb
}

// In adds an IN filter
func (fb *FilterBuilder) In(column string, values []string) *FilterBuilder {
	// Postgrest reserved characters regexp
	postgrestReservedCharsRegexp := regexp.MustCompile(`[,()]`)

	// Clean values by escaping reserved characters
	cleanedValues := make([]string, len(values))
	for i, val := range values {
		if postgrestReservedCharsRegexp.MatchString(val) {
			cleanedValues[i] = fmt.Sprintf(`"%s"`, val)
		} else {
			cleanedValues[i] = val
		}
	}

	fb.params[column] = fmt.Sprintf("in.(%s)", strings.Join(cleanedValues, ","))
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
	// Add filter params to URL query string
	for k, v := range fb.params {
		fb.url.RawQuery = updateQueryParam(fb.url.RawQuery, k, v)
	}

	// Use the base builder's execute method
	return fb.Builder.execute()
}

// Not adds a NOT filter
func (fb *FilterBuilder) Not(column, operator, value string) *FilterBuilder {
	fb.params[column] = fmt.Sprintf("not.%s.%s", operator, value)
	return fb
}

// Or adds an OR filter
// Unlike most filters, filters is used as-is and needs to follow PostgREST syntax
func (fb *FilterBuilder) Or(filters string, options *OrOptions) *FilterBuilder {
	key := "or"
	if options != nil {
		// Handle deprecated ForeignTable
		referencedTable := options.ReferencedTable
		if referencedTable == "" && options.ForeignTable != "" {
			referencedTable = options.ForeignTable
		}
		if referencedTable != "" {
			key = referencedTable + ".or"
		}
	}
	fb.params[key] = fmt.Sprintf("(%s)", filters)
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

// Contains checks if column contains value (for arrays/ranges/jsonb)
func (fb *FilterBuilder) Contains(column string, value interface{}) *FilterBuilder {
	switch v := value.(type) {
	case string:
		// range types can be inclusive '[', ']' or exclusive '(', ')' so just
		// keep it simple and accept a string
		fb.params[column] = fmt.Sprintf("cs.%s", v)
	case []string:
		// array
		fb.params[column] = fmt.Sprintf("cs.{%s}", strings.Join(v, ","))
	case []interface{}:
		// array
		vals := make([]string, len(v))
		for i, val := range v {
			vals[i] = fmt.Sprintf("%v", val)
		}
		fb.params[column] = fmt.Sprintf("cs.{%s}", strings.Join(vals, ","))
	case map[string]interface{}:
		// json
		jsonBytes, _ := json.Marshal(v)
		fb.params[column] = fmt.Sprintf("cs.%s", string(jsonBytes))
	default:
		fb.params[column] = fmt.Sprintf("cs.%v", value)
	}
	return fb
}

// ContainedBy checks if column is contained by value (for arrays/ranges/jsonb)
func (fb *FilterBuilder) ContainedBy(column string, value interface{}) *FilterBuilder {
	switch v := value.(type) {
	case string:
		// range
		fb.params[column] = fmt.Sprintf("cd.%s", v)
	case []string:
		// array
		fb.params[column] = fmt.Sprintf("cd.{%s}", strings.Join(v, ","))
	case []interface{}:
		// array
		vals := make([]string, len(v))
		for i, val := range v {
			vals[i] = fmt.Sprintf("%v", val)
		}
		fb.params[column] = fmt.Sprintf("cd.{%s}", strings.Join(vals, ","))
	case map[string]interface{}:
		// json
		jsonBytes, _ := json.Marshal(v)
		fb.params[column] = fmt.Sprintf("cd.%s", string(jsonBytes))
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
	case string:
		// range
		fb.params[column] = fmt.Sprintf("ov.%s", v)
	case []string:
		// array
		fb.params[column] = fmt.Sprintf("ov.{%s}", strings.Join(v, ","))
	case []interface{}:
		// array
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
	typePart := ""
	configPart := ""

	if options != nil {
		if options.Type == "plain" {
			typePart = "pl"
		} else if options.Type == "phrase" {
			typePart = "ph"
		} else if options.Type == "websearch" {
			typePart = "w"
		}
		if options.Config != "" {
			configPart = fmt.Sprintf("(%s)", options.Config)
		}
	}

	fb.params[column] = fmt.Sprintf("%sfts%s.%s", typePart, configPart, query)
	return fb
}
