# Schema Type Generator

Automatically generate Go type definitions from your Supabase database schema.

## Features

- 🔍 **Automatic Schema Introspection** - Connects to your Supabase project and reads table definitions
- 🎯 **Type Mapping** - Converts PostgreSQL types to appropriate Go types
- 🔗 **Relationship Detection** - Identifies foreign keys and generates relationship fields
- 🏷️ **Smart Tags** - Generates JSON and DB tags automatically
- 🎨 **Customizable Templates** - Use custom templates for code generation
- 📦 **Package Generation** - Generates organized package structure

## Installation

```bash
go install github.com/rusmanplatd/supabase-go/tools/schema-gen@latest
```

Or build from source:

```bash
cd tools/schema-gen
go build -o schema-gen
```

## Quick Start

```bash
# Generate types from all tables in public schema
schema-gen \
  --url https://xyzcompany.supabase.co \
  --key your-service-role-key \
  --output ./models

# Generate from specific schema
schema-gen \
  --url https://xyzcompany.supabase.co \
  --key your-service-role-key \
  --schema custom_schema \
  --output ./models

# Generate with custom package name
schema-gen \
  --url https://xyzcompany.supabase.co \
  --key your-service-role-key \
  --package models \
  --output ./internal/models
```

## Usage

### Basic Generation

Generate types for all tables in the default schema:

```bash
schema-gen --url <SUPABASE_URL> --key <SERVICE_ROLE_KEY> --output ./models
```

### CLI Options

| Flag | Description | Default |
|------|-------------|---------|
| `--url` | Supabase project URL (required) | - |
| `--key` | Supabase service role key (required) | - |
| `--output` | Output directory | `./models` |
| `--schema` | Database schema to use | `public` |
| `--package` | Go package name | `models` |
| `--tables` | Comma-separated list of tables | All tables |
| `--exclude` | Comma-separated list of tables to exclude | - |
| `--with-json-tags` | Include JSON struct tags | `true` |
| `--with-db-tags` | Include DB struct tags | `true` |
| `--with-relationships` | Generate relationship fields | `true` |
| `--template` | Custom template file | Built-in |

### Examples

**Generate specific tables only:**
```bash
schema-gen \
  --url https://xyzcompany.supabase.co \
  --key your-key \
  --tables users,posts,comments \
  --output ./models
```

**Exclude system tables:**
```bash
schema-gen \
  --url https://xyzcompany.supabase.co \
  --key your-key \
  --exclude auth_users,storage_objects \
  --output ./models
```

**Disable relationship generation:**
```bash
schema-gen \
  --url https://xyzcompany.supabase.co \
  --key your-key \
  --with-relationships=false \
  --output ./models
```

## Generated Code

### Example Schema

Given a database with these tables:

```sql
CREATE TABLE users (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  email TEXT NOT NULL UNIQUE,
  name TEXT,
  created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE posts (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id),
  title TEXT NOT NULL,
  content TEXT,
  published BOOLEAN DEFAULT false,
  created_at TIMESTAMPTZ DEFAULT NOW()
);
```

### Generated Output

The tool generates:

**models/user.go:**
```go
package models

import "time"

type User struct {
    ID        string    `json:"id" db:"id"`
    Email     string    `json:"email" db:"email"`
    Name      *string   `json:"name,omitempty" db:"name"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
    
    // Relationships
    Posts []Post `json:"posts,omitempty" db:"-"`
}
```

**models/post.go:**
```go
package models

import "time"

type Post struct {
    ID        string    `json:"id" db:"id"`
    UserID    string    `json:"user_id" db:"user_id"`
    Title     string    `json:"title" db:"title"`
    Content   *string   `json:"content,omitempty" db:"content"`
    Published bool      `json:"published" db:"published"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
    
    // Relationships
    User *User `json:"user,omitempty" db:"-"`
}
```

## Type Mapping

PostgreSQL types are mapped to Go types as follows:

| PostgreSQL Type | Go Type | Notes |
|-----------------|---------|-------|
| `UUID` | `string` | UUID as string |
| `TEXT`, `VARCHAR` | `string` | Text types |
| `INTEGER`, `INT4` | `int` | 32-bit integer |
| `BIGINT`, `INT8` | `int64` | 64-bit integer |
| `SMALLINT`, `INT2` | `int16` | 16-bit integer |
| `BOOLEAN` | `bool` | Boolean |
| `REAL`, `FLOAT4` | `float32` | 32-bit float |
| `DOUBLE PRECISION`, `FLOAT8` | `float64` | 64-bit float |
| `NUMERIC`, `DECIMAL` | `float64` | Decimal numbers |
| `TIMESTAMPTZ` | `time.Time` | Timestamp with timezone |
| `TIMESTAMP` | `time.Time` | Timestamp |
| `DATE` | `time.Time` | Date |
| `TIME` | `time.Time` | Time |
| `JSON`, `JSONB` | `json.RawMessage` | JSON data |
| `ARRAY` | `[]T` | Array of type T |

Nullable columns are generated as pointers (`*T`).

## Custom Templates

You can provide custom templates for more control over the generated code:

**template.tmpl:**
```go
package {{.Package}}

{{range .Imports}}
import "{{.}}"
{{end}}

// {{.TableName}} represents a row in the {{.TableName}} table
type {{.TypeName}} struct {
{{range .Fields}}
    {{.Name}} {{.Type}} `json:"{{.JSONTag}}" db:"{{.DBTag}}"`
{{end}}
}
```

Use the template:
```bash
schema-gen --url <URL> --key <KEY> --template template.tmpl --output ./models
```

## Environment Variables

You can use environment variables instead of CLI flags:

```bash
export SUPABASE_URL=https://xyzcompany.supabase.co
export SUPABASE_SERVICE_ROLE_KEY=your-key

schema-gen --output ./models
```

## Integration with Your Project

After generating types, use them with the Supabase client:

```go
package main

import (
    "log"
    "github.com/rusmanplatd/supabase-go"
    "yourproject/models"
)

func main() {
    client, _ := supabase.NewClient("url", "key", nil)
    
    var users []models.User
    _, err := client.From("users").
        Select("*").
        Execute(&users)
    if err != nil {
        log.Fatal(err)
    }
    
    // Work with strongly-typed data
    for _, user := range users {
        log.Printf("User: %s (%s)", user.Name, user.Email)
    }
}
```

## Limitations

- **Experimental**: This tool is in experimental status and APIs may change
- **Views**: Currently only supports tables, not views or materialized views
- **Custom Types**: Enum types are mapped to strings
- **Complex Relationships**: Many-to-many relationships require manual setup

## Troubleshooting

**Error: "Failed to connect to Supabase"**
- Verify your Supabase URL and service role key
- Ensure the service role key has proper permissions

**Error: "No tables found"**
- Check that you're using the correct schema name
- Verify tables exist in your database

**Generated types don't compile**
- Ensure all imported packages are available
- Check for naming conflicts in your schema

## Contributing

Contributions are welcome! This tool is experimental and we'd love feedback on:
- Additional type mappings
- Template improvements
- Relationship detection enhancements
- Support for views and materialized views

## License

MIT License - see the main project LICENSE file.
