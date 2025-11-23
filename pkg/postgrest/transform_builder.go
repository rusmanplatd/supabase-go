package postgrest

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// TransformBuilder provides transformation methods for PostgREST queries
// This matches PostgrestTransformBuilder.ts in the JavaScript implementation
type TransformBuilder struct {
	*Builder
}

// newTransformBuilder creates a new transform builder
func newTransformBuilder(builder *Builder) *TransformBuilder {
	return &TransformBuilder{Builder: builder}
}

// Select performs a SELECT on the query result
// By default, .insert(), .update(), .upsert(), and .delete() do not return modified rows.
// By calling this method, modified rows are returned in data.
func (tb *TransformBuilder) Select(columns string) *FilterBuilder {
	// Remove whitespaces except when quoted
	quoted := false
	cleanedColumns := ""
	if columns == "" {
		columns = "*"
	}

	for _, c := range columns {
		if c == ' ' && !quoted {
			continue
		}
		if c == '"' {
			quoted = !quoted
		}
		cleanedColumns += string(c)
	}

	tb.url.RawQuery = updateQueryParam(tb.url.RawQuery, "select", cleanedColumns)
	tb.appendHeader("Prefer", "return=representation")

	return &FilterBuilder{TransformBuilder: tb}
}

// Order orders the query result by column
// You can call this method multiple times to order by multiple columns
func (tb *TransformBuilder) Order(column string, options *OrderOptions) *TransformBuilder {
	if options == nil {
		options = &OrderOptions{Ascending: true}
	}

	// Handle deprecated ForeignTable
	referencedTable := options.ReferencedTable
	if referencedTable == "" && options.ForeignTable != "" {
		referencedTable = options.ForeignTable
	}

	key := "order"
	if referencedTable != "" {
		key = referencedTable + ".order"
	}

	existingOrder := getQueryParam(tb.url.RawQuery, key)

	orderValue := column
	if options.Ascending {
		orderValue += ".asc"
	} else {
		orderValue += ".desc"
	}

	if options.NullsFirst {
		orderValue += ".nullsfirst"
	} else {
		orderValue += ".nullslast"
	}

	if existingOrder != "" {
		orderValue = existingOrder + "," + orderValue
	}

	tb.url.RawQuery = updateQueryParam(tb.url.RawQuery, key, orderValue)
	return tb
}

// Limit limits the query result by count
func (tb *TransformBuilder) Limit(count int, options *LimitOptions) *TransformBuilder {
	if options == nil {
		options = &LimitOptions{}
	}

	// Handle deprecated ForeignTable
	referencedTable := options.ReferencedTable
	if referencedTable == "" && options.ForeignTable != "" {
		referencedTable = options.ForeignTable
	}

	key := "limit"
	if referencedTable != "" {
		key = referencedTable + ".limit"
	}

	tb.url.RawQuery = updateQueryParam(tb.url.RawQuery, key, fmt.Sprintf("%d", count))
	return tb
}

// Range limits the query result by starting at an offset from and ending at the offset to
// Only records within this range are returned
// The from and to values are 0-based and inclusive
func (tb *TransformBuilder) Range(from, to int, options *RangeOptions) *TransformBuilder {
	if options == nil {
		options = &RangeOptions{}
	}

	// Handle deprecated ForeignTable
	referencedTable := options.ReferencedTable
	if referencedTable == "" && options.ForeignTable != "" {
		referencedTable = options.ForeignTable
	}

	keyOffset := "offset"
	keyLimit := "limit"
	if referencedTable != "" {
		keyOffset = referencedTable + ".offset"
		keyLimit = referencedTable + ".limit"
	}

	tb.url.RawQuery = updateQueryParam(tb.url.RawQuery, keyOffset, fmt.Sprintf("%d", from))
	// Range is inclusive, so add 1
	tb.url.RawQuery = updateQueryParam(tb.url.RawQuery, keyLimit, fmt.Sprintf("%d", to-from+1))
	return tb
}

// AbortSignal sets the context for the fetch request (for cancellation)
func (tb *TransformBuilder) AbortSignal(ctx context.Context) *TransformBuilder {
	tb.ctx = ctx
	return tb
}

// Single returns data as a single object instead of an array of objects
// Query result must be one row (e.g. using .Limit(1)), otherwise this returns an error
func (tb *TransformBuilder) Single() *Builder {
	tb.setHeader("Accept", "application/vnd.pgrst.object+json")
	return tb.Builder
}

// MaybeSingle returns data as a single object instead of an array of objects
// Query result must be zero or one row (e.g. using .Limit(1)), otherwise this returns an error
func (tb *TransformBuilder) MaybeSingle() *Builder {
	// Temporary partial fix for https://github.com/supabase/postgrest-js/issues/361
	if tb.method == "GET" {
		tb.setHeader("Accept", "application/json")
	} else {
		tb.setHeader("Accept", "application/vnd.pgrst.object+json")
	}
	tb.isMaybeSingle = true
	return tb.Builder
}

// Csv returns data as a string in CSV format
func (tb *TransformBuilder) Csv() *Builder {
	tb.setHeader("Accept", "text/csv")
	return tb.Builder
}

// Geojson returns data as an object in GeoJSON format
func (tb *TransformBuilder) Geojson() *Builder {
	tb.setHeader("Accept", "application/geo+json")
	return tb.Builder
}

// Explain returns data as the EXPLAIN plan for the query
// You need to enable the db_plan_enabled setting before using this method
func (tb *TransformBuilder) Explain(options *ExplainOptions) *Builder {
	if options == nil {
		options = &ExplainOptions{Format: "text"}
	}

	if options.Format == "" {
		options.Format = "text"
	}

	explainOptions := []string{}
	if options.Analyze {
		explainOptions = append(explainOptions, "analyze")
	}
	if options.Verbose {
		explainOptions = append(explainOptions, "verbose")
	}
	if options.Settings {
		explainOptions = append(explainOptions, "settings")
	}
	if options.Buffers {
		explainOptions = append(explainOptions, "buffers")
	}
	if options.Wal {
		explainOptions = append(explainOptions, "wal")
	}

	optionsStr := strings.Join(explainOptions, "|")

	// An Accept header can carry multiple media types but postgrest-js always sends one
	forMediatype := tb.headers["Accept"]
	if forMediatype == "" {
		forMediatype = "application/json"
	}

	acceptValue := fmt.Sprintf("application/vnd.pgrst.plan+%s; for=\"%s\"; options=%s;",
		options.Format, forMediatype, optionsStr)
	tb.setHeader("Accept", acceptValue)

	return tb.Builder
}

// MaxAffected sets the maximum number of rows that can be affected by the query
// Only available in PostgREST v13+ and only works with PATCH and DELETE methods
func (tb *TransformBuilder) MaxAffected(value int) *TransformBuilder {
	tb.appendHeader("Prefer", "handling=strict")
	tb.appendHeader("Prefer", fmt.Sprintf("max-affected=%d", value))
	return tb
}

// SetHeader sets an HTTP header for the request
func (tb *TransformBuilder) SetHeader(name, value string) *TransformBuilder {
	tb.setHeader(name, value)
	return tb
}

// Rollback rolls back the query
// Data will still be returned, but the query is not committed
func (tb *TransformBuilder) Rollback() *TransformBuilder {
	tb.appendHeader("Prefer", "tx=rollback")
	return tb
}

// Helper functions for query parameter manipulation

func getQueryParam(rawQuery, key string) string {
	values, _ := url.ParseQuery(rawQuery)
	return values.Get(key)
}

func updateQueryParam(rawQuery, key, value string) string {
	values, _ := url.ParseQuery(rawQuery)
	values.Set(key, value)
	return values.Encode()
}
