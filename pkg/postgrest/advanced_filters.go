package postgrest

import (
	"fmt"
	"strings"
)

// Advanced filter methods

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
