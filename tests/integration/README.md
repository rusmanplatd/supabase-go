# Integration Tests

End-to-end integration tests for the Supabase Go client.

## Setup

### Prerequisites

1. **Supabase Project**: You need an active Supabase project
2. **Environment Variables**: Set the following:
   ```bash
   export SUPABASE_URL=https://your-project.supabase.co
   export SUPABASE_KEY=your-anon-or-service-role-key
   export SUPABASE_SERVICE_ROLE_KEY=your-service-role-key
   ```

3. **Test Database Schema**: Run the setup SQL to create test tables

### Database Setup

```sql
-- Users table
CREATE TABLE IF NOT EXISTS test_users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT UNIQUE NOT NULL,
    name TEXT,
    status TEXT DEFAULT 'active',
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Posts table
CREATE TABLE IF NOT EXISTS test_posts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES test_users(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
   content TEXT,
    published BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Comments table
CREATE TABLE IF NOT EXISTS test_comments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    post_id UUID REFERENCES test_posts(id) ON DELETE CASCADE,
    user_id UUID REFERENCES test_users(id),
    content TEXT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Storage bucket
INSERT INTO storage.buckets (id, name, public)
VALUES ('test-bucket', 'test-bucket', true)
ON CONFLICT DO NOTHING;

-- Enable RLS
ALTER TABLE test_users ENABLE ROW LEVEL SECURITY;
ALTER TABLE test_posts ENABLE ROW LEVEL SECURITY;
ALTER TABLE test_comments ENABLE ROW LEVEL SECURITY;

-- Policies (for testing)
CREATE POLICY "Public read access" ON test_users FOR SELECT USING (true);
CREATE POLICY "Public read access" ON test_posts FOR SELECT USING (true);
CREATE POLICY "Public read access" ON test_comments FOR SELECT USING (true);
```

## Running Tests

### Run All Integration Tests

```bash
go test -v ./tests/integration/...
```

### Run Specific Test Suite

```bash
# Auth workflows
go test -v ./tests/integration -run TestAuthWorkflows

# Database workflows
go test -v ./tests/integration -run TestDatabaseWorkflows

# Storage workflows
go test -v ./tests/integration -run TestStorageWorkflows

# Realtime workflows
go test -v ./tests/integration -run TestRealtimeWorkflows

# Cross-client integration
go test -v ./tests/integration -run TestCrossClient
```

### Run With Race Detector

```bash
go test -v -race ./tests/integration/...
```

### Run With Coverage

```bash
go test -v -cover -coverprofile=coverage.out ./tests/integration/...
go tool cover -html=coverage.out
```

## Test Categories

### Auth Workflows

Complete authentication flows:
- Sign up → Email verification → Sign in
- Password reset workflow
- Email change workflow  
- MFA enrollment and verification
- OAuth flow simulation

### Database Workflows

Database operation flows:
- CRUD with Row Level Security
- Complex queries with joins and filters
- Transaction-like operations
- Schema switching
- Error handling scenarios

### Storage Workflows

File storage flows:
- Upload → Download → Delete cycle
- Signed URL generation and access
- Image transformation pipeline
- Cross-bucket operations
- Permission scenarios

### Realtime Workflows

Real-time communication flows:
- Multi-client broadcast
- Presence synchronization
- Database change notifications
- Reconnection scenarios
- Error recovery

### Cross-Client Integration

Integration between multiple clients:
- Auth + Database (RLS enforcement)
- Auth + Storage (authenticated uploads)
- Auth + Realtime (token synchronization)
- Database + Realtime (change notifications)
- Full-stack workflows

## Test Structure

```
tests/integration/
├── README.md                    # This file
├── setup_test.go                # Test setup and fixtures
├── auth_workflows_test.go       # Auth integration tests
├── database_workflows_test.go   # Database integration tests
├── storage_workflows_test.go    # Storage integration  tests
├── realtime_workflows_test.go   # Realtime integration tests
└── cross_client_test.go         # Cross-client tests
```

## Best Practices

### 1. Test Isolation

Each test should be independent:

```go
func TestExample(t *testing.T) {
    client := setupClient(t)
    defer cleanupClient(t, client)
    
    // Test code
}
```

### 2. Cleanup

Always clean up test data:

```go
func cleanup(t *testing.T, client *supabase.Client) {
    // Delete test records
    _, _ = client.From("test_users").
        Delete().
        Eq("email", "test@example.com").
        Execute(nil)
}
```

### 3. Use Subtests

Organize related tests:

```go
func TestAuthWorkflows(t *testing.T) {
    t.Run("SignUpAndVerify", func(t *testing.T) {
        // Test sign up and verification
    })
    
    t.Run("PasswordReset", func(t *testing.T) {
        // Test password reset
    })
}
```

### 4. Parallel Execution

Use parallel execution when possible:

```go
func TestParallel(t *testing.T) {
    t.Parallel()
    // Test code
}
```

### 5. Timeouts

Use contexts with timeouts:

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()
```

## Troubleshooting

### "Connection refused" errors

- Verify `SUPABASE_URL` is correct
- Check network connectivity
- Ensure Supabase project is active

### "Authentication required" errors

- Verify `SUPABASE_KEY` is set correctly
- Use service role key for admin operations
- Check RLS policies

### "Table not found" errors

- Run the database setup SQL
- Verify schema name is correct
- Check table permissions

### Flaky tests

- Add appropriate waits for async operations
- Use retries for network-dependent tests
- Check for race conditions

## Continuous Integration

### GitHub Actions Example

```yaml
name: Integration Tests

on: [push, pull_request]

jobs:
  integration:
    runs-on: ubuntu-latest
    
    steps:
      - uses: actions/checkout@v3
      
      - uses: actions/setup-go@v4
        with:
          go-version: '1.21'
      
      - name: Run Integration Tests
        env:
          SUPABASE_URL: ${{ secrets.SUPABASE_URL }}
          SUPABASE_KEY: ${{ secrets.SUPABASE_KEY }}
          SUPABASE_SERVICE_ROLE_KEY: ${{ secrets.SUPABASE_SERVICE_ROLE_KEY }}
        run: |
          go test -v -race ./tests/integration/...
```

## Contributing

When adding new integration tests:

1. Follow existing test structure
2. Add cleanup logic
3. Document required setup
4. Test both success and failure cases
5. Update this README if needed

## License

MIT License - see the main project LICENSE file.
