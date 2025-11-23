# PostgREST Go Client

A comprehensive Go client for PostgREST, providing full feature parity with [`@supabase/postgrest-js`](https://github.com/supabase/postgrest-js).

## Features

### Core Operations

- ✅ **CRUD Operations**: Select, Insert, Update, Upsert, Delete
- ✅ **RPC Calls**: Execute PostgreSQL functions with HEAD/GET/POST support
- ✅ **Schema Switching**: Query different PostgreSQL schemas

### Filtering

- ✅ **Basic Filters**: `Eq`, `Neq`, `Gt`, `Gte`, `Lt`, `Lte`
- ✅ **Pattern Matching**: `Like`, `Ilike`, `LikeAllOf`, `LikeAnyOf`, `IlikeAllOf`, `IlikeAnyOf`
- ✅ **Regex Matching**: `RegexMatch`, `RegexIMatch`
- ✅ **NULL Handling**: `Is`, `IsDistinct`
- ✅ **Array/Range Operations**: `In`, `Contains`, `ContainedBy`, `Overlaps`
- ✅ **Range Comparisons**: `RangeLt`, `RangeGt`, `RangeLte`, `RangeGte`, `RangeAdjacent`
- ✅ **Full-Text Search**: `TextSearch` with plain/phrase/websearch modes
- ✅ **Logical Operators**: `Not`, `Or`, `Filter`, `Match`

### Transformations

- ✅ **Ordering**: Multi-column ordering with nulls first/last, referenced table support
- ✅ **Pagination**: `Limit`, `Range` with referenced table support
- ✅ **Result Shaping**: `Single`, `MaybeSingle`
- ✅ **Format Conversion**: `Csv`, `Geojson`
- ✅ **Query Analysis**: `Explain` with analyze/verbose/buffers options
- ✅ **Transactions**: `Rollback` for testing

### Advanced Features

- ✅ **Context Support**: Request cancellation via `AbortSignal`
- ✅ **Count Options**: Exact, planned, and estimated row counts
- ✅ **Referenced Tables**: Filter and order on related tables
- ✅ **Array Parameters**: Proper handling in RPC calls

## Installation

```bash
go get github.com/rusmanplatd/supabase-go/pkg/postgrest
```

## Quick Start

```go
package main

import (
    "fmt"
    "github.com/rusmanplatd/supabase-go/pkg/postgrest"
)

func main() {
    // Create client
    client := postgrest.NewClient("https://your-project.supabase.co/rest/v1", &postgrest.ClientOptions{
        Headers: map[string]string{
            "apikey": "your-anon-key",
        },
        Schema: "public",
    })

    // Simple query
    resp, err := client.From("users").
        Select("*", nil).
        Eq("status", "active").
        Execute()

    if err != nil {
        panic(err)
    }

    fmt.Printf("Users: %+v\n", resp.Data)
}
```

## Usage Examples

### Basic Queries

```go
// SELECT with specific columns
resp, _ := client.From("users").
    Select("id,name,email", nil).
    Execute()

// SELECT with filters
resp, _ := client.From("users").
    Select("*", nil).
    Eq("status", "active").
    Gte("age", "18").
    Execute()

// SELECT with ordering and pagination
resp, _ := client.From("posts").
    Select("*", nil).
    Order("created_at", &postgrest.OrderOptions{Ascending: false}).
    Limit(10).
    Execute()
```

### Insert Operations

```go
// Insert single row
newUser := map[string]interface{}{
    "name": "John Doe",
    "email": "john@example.com",
}

resp, _ := client.From("users").
    Insert(newUser, nil).
    Select("*").  // Return inserted data
    ExecuteSingle()

// Insert multiple rows
users := []map[string]interface{}{
    {"name": "Alice", "email": "alice@example.com"},
    {"name": "Bob", "email": "bob@example.com"},
}

resp, _ := client.From("users").
    Insert(users, nil).
    Execute()
```

### Update Operations

```go
// Update with filters
updates := map[string]interface{}{
    "status": "verified",
}

resp, _ := client.From("users").
    Update(updates, nil).
    Eq("email", "john@example.com").
    Select("*").
    Execute()
```

### Upsert Operations

```go
// Upsert (insert or update)
user := map[string]interface{}{
    "id": 123,
    "name": "John Doe",
    "email": "john@example.com",
}

resp, _ := client.From("users").
    Upsert(user, &postgrest.UpsertOptions{
        OnConflict: "email",
    }).
    Execute()
```

### Delete Operations

```go
// Delete with filters
resp, _ := client.From("users").
    Delete(nil).
    Eq("status", "inactive").
    Execute()
```

### Advanced Filters

```go
// Pattern matching
resp, _ := client.From("products").
    Select("*", nil).
    LikeAnyOf("name", []string{"%phone%", "%tablet%"}).
    Execute()

// Regex matching
resp, _ := client.From("posts").
    Select("*", nil).
    RegexIMatch("title", "^(news|update)").
    Execute()

// Array operations
resp, _ := client.From("users").
    Select("*", nil).
    In("role", []string{"admin", "moderator"}).
    Execute()

// Full-text search
resp, _ := client.From("articles").
    Select("*", nil).
    TextSearch("content", "postgresql", &postgrest.TextSearchOptions{
        Type: "websearch",
        Config: "english",
    }).
    Execute()
```

### RPC Calls

```go
// Call PostgreSQL function
resp, _ := client.Rpc("get_user_stats", map[string]interface{}{
    "user_id": 123,
}, nil).Execute()

// RPC with GET method
resp, _ := client.Rpc("public_function", map[string]interface{}{
    "param": "value",
}, &postgrest.RpcOptions{
    Get: true,
}).Execute()
```

### Context and Cancellation

```go
import "context"

ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

resp, _ := client.From("large_table").
    Select("*", nil).
    AbortSignal(ctx).
    Execute()
```

### Format Conversions

```go
// CSV export
csvResp, _ := client.From("users").
    Select("name,email", nil).
    Csv().
    Execute()

// GeoJSON
geoResp, _ := client.From("locations").
    Select("*", nil).
    Geojson().
    Execute()
```

### Query Analysis

```go
// EXPLAIN query
explainResp, _ := client.From("users").
    Select("*", nil).
    Explain(&postgrest.ExplainOptions{
        Analyze: true,
        Verbose: true,
        Format: "json",
    }).
    Execute()
```

## Comparison with JavaScript

This Go implementation maintains 1:1 naming parity with `@supabase/postgrest-js`:

| JavaScript       | Go               | Notes                        |
| ---------------- | ---------------- | ---------------------------- |
| `.select()`      | `.Select()`      | Capitalized for Go export    |
| `.eq()`          | `.Eq()`          | Same pattern for all filters |
| `.order()`       | `.Order()`       | Supports referenced tables   |
| `.limit()`       | `.Limit()`       | Supports referenced tables   |
| `.single()`      | `.Single()`      | Returns single object        |
| `.maybeSingle()` | `.MaybeSingle()` | Returns single or null       |
| `.csv()`         | `.Csv()`         | CSV format                   |
| `.geojson()`     | `.Geojson()`     | GeoJSON format               |
| `.explain()`     | `.Explain()`     | Query analysis               |
| `.abortSignal()` | `.AbortSignal()` | Uses Go context              |

## Migration from Old Implementation

If you're upgrading from the previous version:

1. **Builder Pattern**: The new implementation uses a proper builder pattern with inheritance (Builder → TransformBuilder → FilterBuilder)

2. **Context Support**: Use `AbortSignal(ctx)` instead of manual cancellation

3. **Referenced Tables**: Order and limit now support `ReferencedTable` option:

   ```go
   .Order("created_at", &postgrest.OrderOptions{
       ReferencedTable: "posts",
       Ascending: false,
   })
   ```

4. **New Filter Methods**: Take advantage of new filters like `LikeAllOf`, `RegexMatch`, `IsDistinct`

5. **Transform Methods**: Use `Csv()`, `Geojson()`, `Explain()` for advanced use cases

## API Reference

See the [examples](../../examples/postgrest/) directory for comprehensive usage examples.

## License

MIT
