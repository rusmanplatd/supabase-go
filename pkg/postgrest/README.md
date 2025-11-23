# Supabase PostgREST Client - JavaScript vs Golang Implementation

This document provides a comprehensive comparison between the JavaScript (`@supabase/postgrest-js`) and Golang (`pkg/postgrest`) implementations of the Supabase PostgREST client.

## Table of Contents

- [Architecture Overview](#architecture-overview)
- [Quick Start](#quick-start)
- [Core Query Methods](#core-query-methods)
- [Filter Operations](#filter-operations)
- [Transform Operations](#transform-operations)
- [Advanced Features](#advanced-features)
- [RPC Functions](#rpc-functions)
- [Type Safety & Error Handling](#type-safety--error-handling)
- [Key Differences](#key-differences)
- [Usage Examples](#usage-examples)
- [Feature Parity Matrix](#feature-parity-matrix)

## Architecture Overview

### JavaScript (TypeScript)

```typescript
import { PostgrestClient } from "@supabase/postgrest-js";

export class SupabasePostgrestClient extends PostgrestClient {
  constructor(url: string, options?: ClientOptions) {
    super(url, options);
  }
}
```

**Characteristics:**

- Class-based inheritance pattern
- Promise-based async/await API
- Method chaining with fluent interface
- Generic type support for type-safe queries
- Automatic type inference from schema

### Golang

```go
type Client struct {
    url        string
    httpClient *http.Client
    headers    map[string]string
    schema     string
}

type QueryBuilder struct {
    client *Client
    table  string
    url    *url.URL
}

type FilterBuilder struct {
    *TransformBuilder
    client *Client
    params map[string]string
}
```

**Characteristics:**

- Struct-based composition pattern
- Synchronous API with explicit error returns
- Method chaining with builder pattern
- Interface{} for flexible data types
- Three-tier builder hierarchy (Builder → TransformBuilder → FilterBuilder)

## Quick Start

### Installation

#### JavaScript

```bash
npm install @supabase/postgrest-js
```

#### Golang

```bash
go get github.com/rusmanplatd/supabase-go/pkg/postgrest
```

### Initialize Client

#### JavaScript

```javascript
import { PostgrestClient } from '@supabase/postgrest-js'

const client = new PostgrestClient('https://your-project.supabase.co/rest/v1', {
  headers: {
    apikey: 'your-anon-key'
  }
})
```

#### Golang

```go
import "github.com/rusmanplatd/supabase-go/pkg/postgrest"

client := postgrest.NewClient("https://your-project.supabase.co/rest/v1", &postgrest.ClientOptions{
    Headers: map[string]string{
        "apikey": "your-anon-key",
    },
    Schema: "public",
})
```

### Basic Usage

#### JavaScript

```javascript
// Select
const { data, error } = await client
  .from('users')
  .select('id,name,email')
  .eq('status', 'active')

// Insert
const { data, error } = await client
  .from('users')
  .insert({ name: 'John', email: 'john@example.com' })
  .select()

// Update
const { data, error } = await client
  .from('users')
  .update({ status: 'inactive' })
  .eq('id', 123)
```

#### Golang

```go
// Select
resp, err := client.From("users").
    Select("id,name,email", nil).
    Eq("status", "active").
    Execute()

// Insert
resp, err := client.From("users").
    Insert(map[string]interface{}{
        "name":  "John",
        "email": "john@example.com",
    }, nil).
    Select("*").
    Execute()

// Update
resp, err := client.From("users").
    Update(map[string]interface{}{
        "status": "inactive",
    }, nil).
    Eq("id", "123").
    Execute()
```

## Core Query Methods

### Select

#### JavaScript

```javascript
const { data, error } = await client
  .from('posts')
  .select('*, author:users(name,email)', {
    count: 'exact',
    head: false
  })
```

#### Golang

```go
resp, err := client.From("posts").
    Select("*, author:users(name,email)", &postgrest.SelectOptions{
        Count: "exact",
        Head:  false,
    }).
    Execute()

if err != nil {
    log.Fatal(err)
}

fmt.Printf("Count: %d\n", *resp.Count)
fmt.Printf("Data: %+v\n", resp.Data)
```

### Insert

#### JavaScript

```javascript
const { data, error } = await client
  .from('posts')
  .insert([
    { title: 'Post 1', content: 'Content 1' },
    { title: 'Post 2', content: 'Content 2' }
  ], {
    returning: 'representation',
    onConflict: 'slug',
    defaultToNull: false
  })
  .select()
```

#### Golang

```go
posts := []map[string]interface{}{
    {"title": "Post 1", "content": "Content 1"},
    {"title": "Post 2", "content": "Content 2"},
}

resp, err := client.From("posts").
    Insert(posts, &postgrest.InsertOptions{
        Returning:     "representation",
        OnConflict:    "slug",
        DefaultToNull: false,
    }).
    Select("*").
    Execute()
```

### Update

#### JavaScript

```javascript
const { data, error } = await client
  .from('posts')
  .update({ status: 'published' }, {
    returning: 'representation',
    count: 'exact'
  })
  .eq('draft', true)
  .select()
```

#### Golang

```go
resp, err := client.From("posts").
    Update(map[string]interface{}{
        "status": "published",
    }, &postgrest.UpdateOptions{
        Returning: "representation",
        Count:     "exact",
    }).
    Eq("draft", "true").
    Select("*").
    Execute()
```

### Upsert

#### JavaScript

```javascript
const { data, error } = await client
  .from('posts')
  .upsert({ id: 1, title: 'Updated Title' }, {
    onConflict: 'id',
    ignoreDuplicates: false,
    defaultToNull: false
  })
  .select()
```

#### Golang

```go
resp, err := client.From("posts").
    Upsert(map[string]interface{}{
        "id":    1,
        "title": "Updated Title",
    }, &postgrest.UpsertOptions{
        OnConflict:       "id",
        IgnoreDuplicates: false,
        DefaultToNull:    false,
    }).
    Select("*").
    Execute()
```

### Delete

#### JavaScript

```javascript
const { data, error } = await client
  .from('posts')
  .delete({
    returning: 'representation',
    count: 'exact'
  })
  .eq('id', 123)
```

#### Golang

```go
resp, err := client.From("posts").
    Delete(&postgrest.DeleteOptions{
        Returning: "representation",
        Count:     "exact",
    }).
    Eq("id", "123").
    Execute()
```

## Filter Operations

### Basic Filters

#### JavaScript

```javascript
// Equality
await client.from('users').select().eq('status', 'active')

// Not equal
await client.from('users').select().neq('status', 'deleted')

// Greater than / Less than
await client.from('products').select()
  .gt('price', 100)
  .lt('price', 1000)

// Greater/Less than or equal
await client.from('products').select()
  .gte('stock', 10)
  .lte('discount', 50)
```

#### Golang

```go
// Equality
client.From("users").Select("*", nil).Eq("status", "active")

// Not equal
client.From("users").Select("*", nil).Neq("status", "deleted")

// Greater than / Less than
client.From("products").Select("*", nil).
    Gt("price", "100").
    Lt("price", "1000")

// Greater/Less than or equal
client.From("products").Select("*", nil).
    Gte("stock", "10").
    Lte("discount", "50")
```

### Pattern Matching

#### JavaScript

```javascript
// LIKE (case-sensitive)
await client.from('posts').select().like('title', '%golang%')

// ILIKE (case-insensitive)
await client.from('posts').select().ilike('title', '%GOLANG%')

// Multiple patterns
await client.from('posts').select()
  .likeAnyOf('title', ['%golang%', '%supabase%'])
  .ilikeAllOf('content', ['%tutorial%', '%beginner%'])
```

#### Golang

```go
// LIKE (case-sensitive)
client.From("posts").Select("*", nil).Like("title", "%golang%")

// ILIKE (case-insensitive)
client.From("posts").Select("*", nil).Ilike("title", "%GOLANG%")

// Multiple patterns
client.From("posts").Select("*", nil).
    LikeAnyOf("title", []string{"%golang%", "%supabase%"}).
    IlikeAllOf("content", []string{"%tutorial%", "%beginner%"})
```

### Regular Expression Filters

#### JavaScript

```javascript
// Case-sensitive regex
await client.from('posts').select()
  .match('email', '^[a-z]+@example\\.com$')

// Case-insensitive regex
await client.from('posts').select()
  .imatch('title', '^(news|update|alert)')
```

#### Golang

```go
// Case-sensitive regex (using ~ operator)
client.From("posts").Select("*", nil).
    RegexMatch("email", "^[a-z]+@example\\.com$")

// Case-insensitive regex (using ~* operator)
client.From("posts").Select("*", nil).
    RegexIMatch("title", "^(news|update|alert)")
```

### NULL Checks

#### JavaScript

```javascript
// IS NULL
await client.from('posts').select().is('deleted_at', null)

// IS NOT NULL
await client.from('posts').select().not('deleted_at', 'is', null)

// IS DISTINCT FROM (treats NULL as comparable)
await client.from('posts').select().isDistinct('status', 'draft')
```

#### Golang

```go
// IS NULL
client.From("posts").Select("*", nil).Is("deleted_at", "null")

// IS NOT NULL
client.From("posts").Select("*", nil).Not("deleted_at", "is", "null")

// IS DISTINCT FROM (treats NULL as comparable)
client.From("posts").Select("*", nil).IsDistinct("status", "draft")
```

### Array and Range Filters

#### JavaScript

```javascript
// IN filter
await client.from('posts').select()
  .in('status', ['published', 'featured'])

// Contains (array/jsonb contains value)
await client.from('posts').select()
  .contains('tags', ['golang', 'tutorial'])

// Contained by (value is contained in array/jsonb)
await client.from('posts').select()
  .containedBy('permissions', ['read', 'write', 'delete'])

// Overlaps (arrays/ranges have common elements)
await client.from('posts').select()
  .overlaps('categories', ['tech', 'programming'])
```

#### Golang

```go
// IN filter
client.From("posts").Select("*", nil).
    In("status", []string{"published", "featured"})

// Contains (array/jsonb contains value)
client.From("posts").Select("*", nil).
    Contains("tags", []string{"golang", "tutorial"})

// Contained by (value is contained in array/jsonb)
client.From("posts").Select("*", nil).
    ContainedBy("permissions", []string{"read", "write", "delete"})

// Overlaps (arrays/ranges have common elements)
client.From("posts").Select("*", nil).
    Overlaps("categories", []string{"tech", "programming"})
```

### Range Type Filters

#### JavaScript

```javascript
// Range comparisons
await client.from('events').select()
  .rangeGt('date_range', '[2024-01-01,2024-12-31]')
  .rangeLte('date_range', '[2025-01-01,2025-12-31]')

// Adjacent ranges
await client.from('events').select()
  .rangeAdjacent('date_range', '[2024-12-31,2025-01-01]')
```

#### Golang

```go
// Range comparisons
client.From("events").Select("*", nil).
    RangeGt("date_range", "[2024-01-01,2024-12-31]").
    RangeLte("date_range", "[2025-01-01,2025-12-31]")

// Adjacent ranges
client.From("events").Select("*", nil).
    RangeAdjacent("date_range", "[2024-12-31,2025-01-01]")
```

### Full-Text Search

#### JavaScript

```javascript
// Plain text search
await client.from('posts').select()
  .textSearch('content', 'golang tutorial', {
    type: 'plain',
    config: 'english'
  })

// Phrase search
await client.from('posts').select()
  .textSearch('content', '"getting started"', {
    type: 'phrase',
    config: 'english'
  })

// Websearch (Google-like syntax)
await client.from('posts').select()
  .textSearch('content', 'golang OR rust -javascript', {
    type: 'websearch',
    config: 'english'
  })
```

#### Golang

```go
// Plain text search
client.From("posts").Select("*", nil).
    TextSearch("content", "golang tutorial", &postgrest.TextSearchOptions{
        Type:   "plain",
        Config: "english",
    })

// Phrase search
client.From("posts").Select("*", nil).
    TextSearch("content", "\"getting started\"", &postgrest.TextSearchOptions{
        Type:   "phrase",
        Config: "english",
    })

// Websearch (Google-like syntax)
client.From("posts").Select("*", nil).
    TextSearch("content", "golang OR rust -javascript", &postgrest.TextSearchOptions{
        Type:   "websearch",
        Config: "english",
    })
```

### Logical Operators

#### JavaScript

```javascript
// NOT filter
await client.from('posts').select()
  .not('status', 'eq', 'draft')

// OR filter
await client.from('posts').select()
  .or('status.eq.published,featured.eq.true')

// OR with referenced tables
await client.from('posts').select()
  .or('status.eq.published,views.gt.1000', {
    referencedTable: 'posts'
  })

// Match multiple columns (AND)
await client.from('posts').select()
  .match({ 
    status: 'published', 
    featured: true,
    category: 'tech' 
  })
```

#### Golang

```go
// NOT filter
client.From("posts").Select("*", nil).
    Not("status", "eq", "draft")

// OR filter
client.From("posts").Select("*", nil).
    Or("status.eq.published,featured.eq.true", nil)

// OR with referenced tables
client.From("posts").Select("*", nil).
    Or("status.eq.published,views.gt.1000", &postgrest.OrOptions{
        ReferencedTable: "posts",
    })

// Match multiple columns (AND)
client.From("posts").Select("*", nil).
    Match(map[string]interface{}{
        "status":   "published",
        "featured": true,
        "category": "tech",
    })
```

## Transform Operations

### Ordering

#### JavaScript

```javascript
// Basic ordering
await client.from('posts').select()
  .order('created_at', { ascending: false })

// Multiple order columns
await client.from('posts').select()
  .order('status', { ascending: true })
  .order('created_at', { ascending: false })

// NULL handling
await client.from('posts').select()
  .order('published_at', { 
    ascending: false,
    nullsFirst: true 
  })

// Order referenced tables
await client.from('posts').select('*, author:users(*)')
  .order('created_at', {
    referencedTable: 'users',
    ascending: false
  })
```

#### Golang

```go
// Basic ordering
client.From("posts").Select("*", nil).
    Order("created_at", &postgrest.OrderOptions{Ascending: false})

// Multiple order columns
client.From("posts").Select("*", nil).
    Order("status", &postgrest.OrderOptions{Ascending: true}).
    Order("created_at", &postgrest.OrderOptions{Ascending: false})

// NULL handling
client.From("posts").Select("*", nil).
    Order("published_at", &postgrest.OrderOptions{
        Ascending:  false,
        NullsFirst: true,
    })

// Order referenced tables
client.From("posts").Select("*, author:users(*)", nil).
    Order("created_at", &postgrest.OrderOptions{
        ReferencedTable: "users",
        Ascending:       false,
    })
```

### Pagination

#### JavaScript

```javascript
// Limit
await client.from('posts').select().limit(10)

// Range (inclusive, 0-based)
await client.from('posts').select().range(0, 9)  // First 10 rows

// Limit referenced tables
await client.from('posts').select('*, comments(*)')
  .limit(5, { referencedTable: 'comments' })

// Range referenced tables
await client.from('posts').select('*, comments(*)')
  .range(0, 4, { referencedTable: 'comments' })
```

#### Golang

```go
// Limit
client.From("posts").Select("*", nil).Limit(10, nil)

// Range (inclusive, 0-based)
client.From("posts").Select("*", nil).Range(0, 9, nil)  // First 10 rows

// Limit referenced tables
client.From("posts").Select("*, comments(*)", nil).
    Limit(5, &postgrest.LimitOptions{
        ReferencedTable: "comments",
    })

// Range referenced tables
client.From("posts").Select("*, comments(*)", nil).
    Range(0, 4, &postgrest.RangeOptions{
        ReferencedTable: "comments",
    })
```

### Response Format

#### JavaScript

```javascript
// Single object (expects exactly 1 row)
const { data, error } = await client.from('users').select()
  .eq('id', 123)
  .single()

// Maybe single (expects 0 or 1 row)
const { data, error } = await client.from('users').select()
  .eq('email', 'user@example.com')
  .maybeSingle()

// CSV format
const { data, error } = await client.from('users').select()
  .csv()

// GeoJSON format
const { data, error } = await client.from('locations').select()
  .geojson()
```

#### Golang

```go
// Single object (expects exactly 1 row)
resp, err := client.From("users").Select("*", nil).
    Eq("id", "123").
    Single().
    Execute()

// Maybe single (expects 0 or 1 row)
resp, err := client.From("users").Select("*", nil).
    Eq("email", "user@example.com").
    MaybeSingle().
    Execute()

// CSV format
resp, err := client.From("users").Select("*", nil).
    Csv().
    Execute()

// GeoJSON format
resp, err := client.From("locations").Select("*", nil).
    Geojson().
    Execute()
```

### Query Explanation

#### JavaScript

```javascript
// Get query plan (requires db_plan_enabled setting)
const { data, error } = await client.from('posts').select()
  .eq('status', 'published')
  .explain({
    analyze: true,
    verbose: true,
    settings: true,
    buffers: true,
    format: 'json'
  })
```

#### Golang

```go
// Get query plan (requires db_plan_enabled setting)
resp, err := client.From("posts").Select("*", nil).
    Eq("status", "published").
    Explain(&postgrest.ExplainOptions{
        Analyze:  true,
        Verbose:  true,
        Settings: true,
        Buffers:  true,
        Wal:      false,
        Format:   "json",
    }).
    Execute()
```

## Advanced Features

### Schema Switching

#### JavaScript

```javascript
const client = new PostgrestClient(url)

// Switch to different schema
const data = await client.schema('private').from('users').select()
```

#### Golang

```go
client := postgrest.NewClient(url, nil)

// Switch to different schema
resp, err := client.Schema("private").From("users").Select("*", nil).Execute()
```

### Request Cancellation

#### JavaScript

```javascript
const controller = new AbortController()

// Cancel request
setTimeout(() => controller.abort(), 5000)

const { data, error } = await client.from('large_table').select()
  .abortSignal(controller.signal)
```

#### Golang

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

// Request will be cancelled after 5 seconds
resp, err := client.From("large_table").Select("*", nil).
    AbortSignal(ctx).
    Execute()
```

### Max Affected Rows

#### JavaScript

```javascript
// Limit the number of rows that can be affected (PostgREST 13+)
const { data, error } = await client.from('posts').update({ status: 'archived' })
  .eq('old', true)
  .maxAffected(100)  // Error if more than 100 rows would be affected
```

#### Golang

```go
// Limit the number of rows that can be affected (PostgREST 13+)
resp, err := client.From("posts").
    Update(map[string]interface{}{
        "status": "archived",
    }, nil).
    Eq("old", "true").
    MaxAffected(100).  // Error if more than 100 rows would be affected
    Execute()
```

### Custom Headers

#### JavaScript

```javascript
const { data, error } = await client.from('posts').select()
  .setHeader('X-Custom-Header', 'value')
```

#### Golang

```go
resp, err := client.From("posts").Select("*", nil).
    SetHeader("X-Custom-Header", "value").
    Execute()
```

### Transaction Rollback (Testing)

#### JavaScript

```javascript
// Data is returned but transaction is rolled back
const { data, error } = await client.from('users').insert({ name: 'Test' })
  .rollback()
```

#### Golang

```go
// Data is returned but transaction is rolled back
resp, err := client.From("users").
    Insert(map[string]interface{}{
        "name": "Test",
    }, nil).
    Rollback().
    Execute()
```

## RPC Functions

### Basic RPC Call

#### JavaScript

```javascript
const { data, error } = await client.rpc('get_user_stats', {
  user_id: 123,
  start_date: '2024-01-01'
})
```

#### Golang

```go
resp, err := client.Rpc("get_user_stats", map[string]interface{}{
    "user_id":    123,
    "start_date": "2024-01-01",
}, nil).Execute()
```

### RPC with Filters

#### JavaScript

```javascript
// RPC functions can be filtered like regular queries
const { data, error } = await client.rpc('get_all_users')
  .eq('status', 'active')
  .gte('age', 18)
  .order('created_at', { ascending: false })
  .limit(10)
```

#### Golang

```go
// RPC functions can be filtered like regular queries
resp, err := client.Rpc("get_all_users", nil, nil).
    Eq("status", "active").
    Gte("age", "18").
    Order("created_at", &postgrest.OrderOptions{Ascending: false}).
    Limit(10, nil).
    Execute()
```

### RPC Options

#### JavaScript

```javascript
// HEAD request (no data returned)
const { data, error } = await client.rpc('expensive_function', params, {
  head: true
})

// GET request (for read-only functions)
const { data, error } = await client.rpc('readonly_function', params, {
  get: true,
  count: 'exact'
})
```

#### Golang

```go
// HEAD request (no data returned)
resp, err := client.Rpc("expensive_function", params, &postgrest.RpcOptions{
    Head: true,
}).Execute()

// GET request (for read-only functions)
resp, err := client.Rpc("readonly_function", params, &postgrest.RpcOptions{
    Get:   true,
    Count: "exact",
}).Execute()
```

## Type Safety & Error Handling

### Error Handling

#### JavaScript

```javascript
const { data, error } = await client.from('users').select()

if (error) {
  console.error('Error:', error.message)
  console.error('Details:', error.details)
  console.error('Hint:', error.hint)
  console.error('Code:', error.code)
}
```

#### Golang

```go
resp, err := client.From("users").Select("*", nil).Execute()

if err != nil {
    if pgErr, ok := err.(*postgrest.PostgrestError); ok {
        fmt.Printf("Error: %s\n", pgErr.Message)
        fmt.Printf("Details: %s\n", pgErr.Details)
        fmt.Printf("Hint: %s\n", pgErr.Hint)
        fmt.Printf("Code: %s\n", pgErr.Code)
        fmt.Printf("Status: %d\n", pgErr.StatusCode)
    } else {
        log.Fatal(err)
    }
}
```

### Response Handling

#### JavaScript

```javascript
const { data, error, count, status } = await client.from('users').select('*', {
  count: 'exact'
})

console.log('Data:', data)
console.log('Count:', count)
console.log('Status:', status)
```

#### Golang

```go
resp, err := client.From("users").Select("*", &postgrest.SelectOptions{
    Count: "exact",
}).Execute()

if err != nil {
    log.Fatal(err)
}

fmt.Printf("Data: %+v\n", resp.Data)
if resp.Count != nil {
    fmt.Printf("Count: %d\n", *resp.Count)
}
fmt.Printf("Status: %d\n", resp.StatusCode)
```

### Type Assertions

#### JavaScript (TypeScript)

```typescript
interface User {
  id: number
  name: string
  email: string
}

const { data, error } = await client
  .from('users')
  .select<User>('id,name,email')
  
if (data) {
  data.forEach(user => {
    console.log(user.name) // Type-safe
  })
}
```

#### Golang

```go
type User struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}

resp, err := client.From("users").
    Select("id,name,email", nil).
    Execute()

if err != nil {
    log.Fatal(err)
}

// Convert interface{} to []User
var users []User
jsonData, _ := json.Marshal(resp.Data)
json.Unmarshal(jsonData, &users)

for _, user := range users {
    fmt.Println(user.Name)
}
```

## Key Differences

### 1. Builder Pattern Hierarchy

**JavaScript:**
- Single builder class with method chaining
- Methods return `PostgrestBuilder` or `PostgrestFilterBuilder`
- No explicit separation between transform and filter operations

**Golang:**
- Three-tier hierarchy: `Builder` → `TransformBuilder` → `FilterBuilder`
- Clear separation of concerns
- Type safety maintained through explicit builder types

### 2. Async vs Sync

**JavaScript:**
- All operations return Promises
- Requires `await` or `.then()` chains
- Non-blocking by default

**Golang:**
- Synchronous execution
- Explicit error handling with `error` return value
- Blocking until completion (use goroutines for concurrency)

### 3. Type System

**JavaScript (TypeScript):**
- Generic types for compile-time safety
- Automatic type inference
- Runtime type checking optional

**Golang:**
- Uses `interface{}` for flexibility
- Manual type assertions required
- Compile-time type safety with structs

### 4. Error Handling

**JavaScript:**
- Returns both `data` and `error`
- Errors don't throw by default
- Optional `throwOnError()` mode

**Golang:**
- Multiple return values: `(response, error)`
- Idiomatic Go error handling
- Errors must be explicitly checked

### 5. Context and Cancellation

**JavaScript:**
- Uses AbortController and AbortSignal
- Browser-compatible API

**Golang:**
- Uses context.Context
- Standard library pattern
- Deadline and timeout support built-in

## Usage Examples

### Complete CRUD Operations

#### JavaScript

```javascript
import { PostgrestClient } from '@supabase/postgrest-js'

const client = new PostgrestClient(POSTGREST_URL, {
  headers: { apikey: API_KEY }
})

// Create
const { data: newPost } = await client.from('posts').insert({
  title: 'Getting Started',
  content: 'This is my first post'
}).select().single()

// Read
const { data: posts } = await client.from('posts').select('*')
  .eq('published', true)
  .order('created_at', { ascending: false })
  .limit(10)

// Update
const { data: updated } = await client.from('posts').update({
  title: 'Updated Title'
}).eq('id', newPost.id).select()

// Delete
const { error } = await client.from('posts').delete()
  .eq('id', newPost.id)
```

#### Golang

```go
package main

import (
    "log"
    "github.com/rusmanplatd/supabase-go/pkg/postgrest"
)

func main() {
    client := postgrest.NewClient(POSTGREST_URL, &postgrest.ClientOptions{
        Headers: map[string]string{"apikey": API_KEY},
    })

    // Create
    newPostResp, err := client.From("posts").
        Insert(map[string]interface{}{
            "title":   "Getting Started",
            "content": "This is my first post",
        }, nil).
        Select("*").
        Single().
        Execute()
    if err != nil {
        log.Fatal(err)
    }

    // Read
    postsResp, err := client.From("posts").Select("*", nil).
        Eq("published", "true").
        Order("created_at", &postgrest.OrderOptions{Ascending: false}).
        Limit(10, nil).
        Execute()
    if err != nil {
        log.Fatal(err)
    }

    // Update
    updatedResp, err := client.From("posts").
        Update(map[string]interface{}{
            "title": "Updated Title",
        }, nil).
        Eq("id", "123").
        Select("*").
        Execute()
    if err != nil {
        log.Fatal(err)
    }

    // Delete
    _, err = client.From("posts").Delete(nil).
        Eq("id", "123").
        Execute()
    if err != nil {
        log.Fatal(err)
    }
}
```

### Complex Query with Joins

#### JavaScript

```javascript
const { data, count } = await client
  .from('posts')
  .select(`
    id,
    title,
    content,
    author:users!author_id(
      name,
      email,
      avatar_url
    ),
    comments(
      id,
      content,
      created_at,
      user:users(name)
    ),
    tags(name)
  `, { count: 'exact' })
  .eq('published', true)
  .gte('views', 100)
  .order('created_at', { ascending: false })
  .order('created_at', { 
    referencedTable: 'comments', 
    ascending: true 
  })
  .limit(10)
  .limit(5, { referencedTable: 'comments' })
```

#### Golang

```go
resp, err := client.From("posts").
    Select(`
        id,
        title,
        content,
        author:users!author_id(
            name,
            email,
            avatar_url
        ),
        comments(
            id,
            content,
            created_at,
            user:users(name)
        ),
        tags(name)
    `, &postgrest.SelectOptions{Count: "exact"}).
    Eq("published", "true").
    Gte("views", "100").
    Order("created_at", &postgrest.OrderOptions{Ascending: false}).
    Order("created_at", &postgrest.OrderOptions{
        ReferencedTable: "comments",
        Ascending:       true,
    }).
    Limit(10, nil).
    Limit(5, &postgrest.LimitOptions{
        ReferencedTable: "comments",
    }).
    Execute()

if err != nil {
    log.Fatal(err)
}

fmt.Printf("Total count: %d\n", *resp.Count)
```

### Advanced Filters

#### JavaScript

```javascript
const { data } = await client.from('posts').select()
  .or('status.eq.published,featured.eq.true')
  .not('deleted_at', 'is', null)
  .contains('tags', ['golang', 'tutorial'])
  .overlaps('categories', ['tech', 'programming'])
  .textSearch('content', 'supabase postgresql', {
    type: 'websearch',
    config: 'english'
  })
  .ilike('title', '%getting started%')
  .gte('created_at', '2024-01-01')
  .order('views', { ascending: false })
  .range(0, 19)
```

#### Golang

```go
resp, err := client.From("posts").Select("*", nil).
    Or("status.eq.published,featured.eq.true", nil).
    Not("deleted_at", "is", "null").
    Contains("tags", []string{"golang", "tutorial"}).
    Overlaps("categories", []string{"tech", "programming"}).
    TextSearch("content", "supabase postgresql", &postgrest.TextSearchOptions{
        Type:   "websearch",
        Config: "english",
    }).
    Ilike("title", "%getting started%").
    Gte("created_at", "2024-01-01").
    Order("views", &postgrest.OrderOptions{Ascending: false}).
    Range(0, 19, nil).
    Execute()
```

## Feature Parity Matrix

| Feature                    | JavaScript | Golang | Notes                          |
| -------------------------- | ---------- | ------ | ------------------------------ |
| **Core Operations**        | ✅         | ✅     | Full parity                    |
| Select                     | ✅         | ✅     | With column selection          |
| Insert                     | ✅         | ✅     | Single and bulk                |
| Update                     | ✅         | ✅     | With filters                   |
| Upsert                     | ✅         | ✅     | Conflict resolution            |
| Delete                     | ✅         | ✅     | With filters                   |
| **Basic Filters**          | ✅         | ✅     | Full parity                    |
| Eq / Neq                   | ✅         | ✅     | Equality filters               |
| Gt / Gte / Lt / Lte        | ✅         | ✅     | Comparison filters             |
| Like / Ilike               | ✅         | ✅     | Pattern matching               |
| In                         | ✅         | ✅     | Array membership               |
| Is / Not                   | ✅         | ✅     | NULL checks                    |
| **Advanced Filters**       | ✅         | ✅     | Full parity                    |
| LikeAllOf / LikeAnyOf      | ✅         | ✅     | Multiple patterns              |
| IlikeAllOf / IlikeAnyOf    | ✅         | ✅     | Case-insensitive patterns      |
| RegexMatch / RegexIMatch   | ✅         | ✅     | PostgreSQL regex               |
| IsDistinct                 | ✅         | ✅     | NULL-aware comparison          |
| Contains / ContainedBy     | ✅         | ✅     | Array/JSONB operations         |
| Overlaps                   | ✅         | ✅     | Array/range overlap            |
| RangeLt / RangeGt          | ✅         | ✅     | Range comparisons              |
| RangeLte / RangeGte        | ✅         | ✅     | Range comparisons              |
| RangeAdjacent              | ✅         | ✅     | Adjacent ranges                |
| **Text Search**            | ✅         | ✅     | Full parity                    |
| Plain search               | ✅         | ✅     | Basic full-text                |
| Phrase search              | ✅         | ✅     | Exact phrases                  |
| Websearch                  | ✅         | ✅     | Google-like syntax             |
| Custom config              | ✅         | ✅     | Language-specific              |
| **Logical Operators**      | ✅         | ✅     | Full parity                    |
| Not                        | ✅         | ✅     | Negation                       |
| Or                         | ✅         | ✅     | Disjunction                    |
| Match                      | ✅         | ✅     | Multiple column equality       |
| Filter                     | ✅         | ✅     | Generic filter                 |
| **Transform Operations**   | ✅         | ✅     | Full parity                    |
| Order                      | ✅         | ✅     | Multiple columns               |
| Limit                      | ✅         | ✅     | Row limit                      |
| Range                      | ✅         | ✅     | Offset + limit                 |
| Single                     | ✅         | ✅     | Expects 1 row                  |
| MaybeSingle                | ✅         | ✅     | Expects 0 or 1 row             |
| **Response Formats**       | ✅         | ✅     | Full parity                    |
| JSON (default)             | ✅         | ✅     | Standard format                |
| CSV                        | ✅         | ✅     | Comma-separated                |
| GeoJSON                    | ✅         | ✅     | Geographic data                |
| **Query Analysis**         | ✅         | ✅     | Full parity                    |
| Explain                    | ✅         | ✅     | Query plan                     |
| Analyze                    | ✅         | ✅     | Actual execution               |
| Verbose / Settings         | ✅         | ✅     | Detailed output                |
| Buffers / WAL              | ✅         | ✅     | Performance metrics            |
| **Advanced Features**      | ✅         | ✅     | Full parity                    |
| Schema switching           | ✅         | ✅     | Multiple schemas               |
| Custom headers             | ✅         | ✅     | Request customization          |
| Request cancellation       | ✅         | ✅     | AbortSignal / Context          |
| MaxAffected                | ✅         | ✅     | Limit affected rows            |
| Rollback                   | ✅         | ✅     | Transaction testing            |
| **RPC Functions**          | ✅         | ✅     | Full parity                    |
| Basic RPC                  | ✅         | ✅     | Function calls                 |
| RPC with filters           | ✅         | ✅     | Filter results                 |
| HEAD requests              | ✅         | ✅     | No data returned               |
| GET requests               | ✅         | ✅     | Read-only functions            |
| Count option               | ✅         | ✅     | Return count                   |
| **Referenced Tables**      | ✅         | ✅     | Full parity                    |
| Order on foreign table     | ✅         | ✅     | Sort joined data               |
| Limit on foreign table     | ✅         | ✅     | Limit joined data              |
| Range on foreign table     | ✅         | ✅     | Paginate joined data           |
| Filter on foreign table    | ✅         | ✅     | Or with referencedTable        |
| **Insert Options**         | ✅         | ✅     | Full parity                    |
| OnConflict                 | ✅         | ✅     | Upsert column                  |
| Returning                  | ✅         | ✅     | Return modified rows           |
| Count                      | ✅         | ✅     | Count affected                 |
| DefaultToNull              | ✅         | ✅     | NULL for missing               |
| **Update/Delete Options**  | ✅         | ✅     | Full parity                    |
| Returning                  | ✅         | ✅     | Return modified rows           |
| Count                      | ✅         | ✅     | Count affected                 |
| **Upsert Options**         | ✅         | ✅     | Full parity                    |
| OnConflict                 | ✅         | ✅     | Conflict column                |
| IgnoreDuplicates           | ✅         | ✅     | No error on conflict           |
| DefaultToNull              | ✅         | ✅     | NULL for missing               |
| **Error Handling**         | ✅         | ✅     | Full parity                    |
| Structured errors          | ✅         | ✅     | PostgrestError type            |
| Error details              | ✅         | ✅     | Message, hint, code            |
| Status codes               | ✅         | ✅     | HTTP status                    |
| ThrowOnError               | ✅         | ✅     | Error throw mode               |

## Conclusion

Both implementations provide **complete feature parity** with comprehensive support for:

- ✅ All CRUD operations (Select, Insert, Update, Upsert, Delete)
- ✅ Complete filter operations (basic, advanced, text search)
- ✅ Transform operations (order, limit, range, format)
- ✅ RPC function calls with filtering
- ✅ Advanced features (schema switching, cancellation, explain)
- ✅ Referenced table operations
- ✅ Comprehensive error handling

**Choose JavaScript/TypeScript when:**

- Building browser-based applications
- Need seamless integration with frontend frameworks
- Prefer promise-based async patterns
- Want automatic type inference from database schema
- Working in Node.js environments

**Choose Golang when:**

- Building backend services or CLI tools
- Need high-performance with low latency
- Prefer compile-time type safety
- Want explicit error handling
- Building microservices or APIs
- Need structured concurrency with goroutines
- Deploying to containerized environments

Both implementations follow PostgREST best practices and maintain API consistency where language idioms allow. The three-tier builder pattern in Go (Builder → TransformBuilder → FilterBuilder) provides clear separation of concerns while maintaining the fluent interface familiar to JavaScript developers.
