# Supabase Code Generator

Generate boilerplate code, CRUD operations, and type-safe clients from your Supabase schema.

## Features

- 🎯 **Type Generation** - Generate Go types from database schema
- 📝 **CRUD Generation** - Auto-generate Create, Read, Update, Delete operations
- 🏗️ **Client Generation** - Generate typed client wrappers
- 🎨 **Repository Pattern** - Generate repository pattern implementations
- 🔧 **Customizable** - Use custom templates for code generation

## Installation

```bash
go install github.com/rusmanplatd/supabase-go/tools/codegen@latest
```

Or build from source:

```bash
cd tools/codegen
go build -o codegen
```

## Commands

### `codegen types`

Generate type definitions from schema:

```bash
codegen types \
  --url https://xyzcompany.supabase.co \
  --key your-service-role-key \
  --output ./models
```

### `codegen crud`

Generate CRUD operations for tables:

```bash
codegen crud \
  --url https://xyzcompany.supabase.co \
  --key your-service-role-key \
  --table users \
  --output ./repository
```

### `codegen client`

Generate typed client wrapper:

```bash
codegen client \
  --url https://xyzcompany.supabase.co \
  --key your-service-role-key \
  --output ./client
```

### `codegen models`

Generate complete models with types and CRUD:

```bash
codegen models \
  --url https://xyzcompany.supabase.co \
  --key your-service-role-key \
  --output ./internal/database
```

## Quick Start

### 1. Generate Types

```bash
codegen types --url $SUPABASE_URL --key $SUPABASE_KEY --output ./models
```

This creates type definitions:

```go
// models/user.go
package models

import "time"

type User struct {
    ID        string    `json:"id" db:"id"`
    Email     string    `json:"email" db:"email"`
    Name      string    `json:"name" db:"name"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
}
```

### 2. Generate CRUD Operations

```bash
codegen crud --url $SUPABASE_URL --key $SUPABASE_KEY --table users --output ./repository
```

This creates:

```go
// repository/user_repository.go
package repository

import (
    "context"
    "github.com/rusmanplatd/supabase-go"
    "yourapp/models"
)

type UserRepository struct {
    client *supabase.Client
}

func NewUserRepository(client *supabase.Client) *UserRepository {
    return &UserRepository{client: client}
}

func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
    _, err := r.client.From("users").Insert(user).ExecuteWithContext(ctx, nil)
    return err
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (*models.User, error) {
    var users []models.User
    _, err := r.client.From("users").
        Select("*").
        Eq("id", id).
        Single().
        ExecuteWithContext(ctx, &users)
    if err != nil {
        return nil, err
    }
    if len(users) == 0 {
        return nil, nil
    }
    return &users[0], nil
}

func (r *UserRepository) List(ctx context.Context, limit, offset int) ([]models.User, error) {
    var users []models.User
    _, err := r.client.From("users").
        Select("*").
        Limit(limit).
        Range(offset, offset+limit-1).
        ExecuteWithContext(ctx, &users)
    return users, err
}

func (r *UserRepository) Update(ctx context.Context, user *models.User) error {
    _, err := r.client.From("users").
        Update(user).
        Eq("id", user.ID).
        ExecuteWithContext(ctx, nil)
    return err
}

func (r *UserRepository) Delete(ctx context.Context, id string) error {
    _, err := r.client.From("users").
        Delete().
        Eq("id", id).
        ExecuteWithContext(ctx, nil)
    return err
}
```

### 3. Generate Complete Client

```bash
codegen client --url $SUPABASE_URL --key $SUPABASE_KEY --output ./client
```

This creates a typed client wrapper:

```go
// client/client.go
package client

import (
    "github.com/rusmanplatd/supabase-go"
    "yourapp/repository"
)

type Client struct {
    *supabase.Client
    Users  *repository.UserRepository
    Posts  *repository.PostRepository
    // ... other repositories
}

func NewClient(url, key string) (*Client, error) {
    base, err := supabase.NewClient(url, key, nil)
    if err != nil {
        return nil, err
    }

    return &Client{
        Client: base,
        Users:  repository.NewUserRepository(base),
        Posts:  repository.NewPostRepository(base),
    }, nil
}
```

## CLI Options

### Global Flags

| Flag | Description | Default |
|------|-------------|---------|
| `--url` | Supabase project URL | `$SUPABASE_URL` |
| `--key` | Service role key | `$SUPABASE_SERVICE_ROLE_KEY` |
| `--output` | Output directory | `./generated` |
| `--package` | Package name | `generated` |
| `--verbose` | Verbose output | `false` |

### `types` Command Flags

| Flag | Description | Default |
|------|-------------|---------|
| `--schema` | Database schema | `public` |
| `--tables` | Tables to include (comma-separated) | All |
| `--exclude` | Tables to exclude (comma-separated) | None |

### `crud` Command Flags

| Flag | Description | Default |
|------|-------------|---------|
| `--table` | Table name (required) | - |
| `--with-filters` | Generate filter methods | `true` |
| `--with-pagination` | Generate pagination helpers | `true` |

### `client` Command Flags

| Flag | Description | Default |
|------|-------------|---------|
| `--with-auth` | Include auth helpers | `true` |
| `--with-storage` | Include storage helpers | `true` |

## Generated Code Structure

```
generated/
├── models/           # Type definitions
│   ├── user.go
│   ├── post.go
│   └── comment.go
├── repository/       # CRUD operations
│   ├── user_repository.go
│   ├── post_repository.go
│   └── comment_repository.go
└── client/          # Typed client wrapper
    └── client.go
```

## Usage Examples

### Using Generated Code

```go
package main

import (
    "context"
    "log"
    "yourapp/client"
    "yourapp/models"
)

func main() {
    // Initialize client
    c, err := client.NewClient(
        "https://xxx.supabase.co",
        "your-key",
    )
    if err != nil {
        log.Fatal(err)
    }
    defer c.Close()

    ctx := context.Background()

    // Create user
    user := &models.User{
        Email: "alice@example.com",
        Name:  "Alice",
    }
    if err := c.Users.Create(ctx, user); err != nil {
        log.Fatal(err)
    }

    // Get user by ID
    found, err := c.Users.GetByID(ctx, user.ID)
    if err != nil {
        log.Fatal(err)
    }
    log.Printf("Found user: %s", found.Name)

    // List users
    users, err := c.Users.List(ctx, 10, 0)
    if err != nil {
        log.Fatal(err)
    }
    log.Printf("Found %d users", len(users))

    // Update user
    found.Name = "Alice Updated"
    if err := c.Users.Update(ctx, found); err != nil {
        log.Fatal(err)
    }

    // Delete user
    if err := c.Users.Delete(ctx, found.ID); err != nil {
        log.Fatal(err)
    }
}
```

## Custom Templates

You can provide custom templates for code generation:

```bash
codegen crud \
  --table users \
  --template ./templates/crud.tmpl \
  --output ./repository
```

**templates/crud.tmpl:**
```go
package {{.Package}}

// Custom CRUD template
type {{.TypeName}}Repository struct {
    client *supabase.Client
}

// Add your custom methods here
{{range .Methods}}
func (r *{{.TypeName}}Repository) {{.Name}}{{.Signature}} {
    {{.Body}}
}
{{end}}
```

## Advanced Features

### Filter Generation

When using `--with-filters`, additional filter methods are generated:

```go
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
    var users []models.User
    _, err := r.client.From("users").
        Select("*").
        Eq("email", email).
        Single().
        ExecuteWithContext(ctx, &users)
    if err != nil {
        return nil, err
    }
    if len(users) == 0 {
        return nil, nil
    }
    return &users[0], nil
}
```

### Pagination Helpers

With `--with-pagination`:

```go
type PaginationParams struct {
    Page     int
    PageSize int
}

func (r *UserRepository) Paginate(ctx context.Context, params PaginationParams) ([]models.User, int, error) {
    // Returns: items, total count, error
}
```

## Environment Variables

```bash
export SUPABASE_URL=https://xyzcompany.supabase.co
export SUPABASE_SERVICE_ROLE_KEY=your-key

codegen types --output ./models
```

## Integration

Add code generation to your development workflow:

**Makefile:**
```makefile
.PHONY: generate
generate:
	codegen models --output ./internal/database

.PHONY: generate-watch
generate-watch:
	# Regenerate on schema changes
	watch -n 60 make generate
```

**go:generate:**
```go
//go:generate codegen types --output ./models
//go:generate codegen crud --table users --output ./repository
```

## Best Practices

1. **Version Control**: Commit generated code for reproducibility
2. **Custom Methods**: Add custom methods in separate files
3. **Regeneration**: Regenerate when schema changes
4. **Testing**: Test generated code with integration tests
5. **Documentation**: Document custom additions to generated code

## Troubleshooting

**Generated code doesn't compile**
- Ensure Go version 1.21+
- Run `go mod tidy`
- Check for naming conflicts

**Missing relationships**
- Verify foreign keys are properly defined
- Use `--with-relationships` flag

**Custom types not recognized**
- Add custom type mappings in config
- Use custom templates for special cases

## License

MIT License - see the main project LICENSE file.
