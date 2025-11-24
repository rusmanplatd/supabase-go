# Supabase Go Client Benchmarks

Performance benchmarks for all Supabase client packages.

## Running Benchmarks

### Run All Benchmarks

```bash
go test -bench=. ./benchmarks/...
```

### Run With Memory Stats

```bash
go test -bench=. -benchmem ./benchmarks/...
```

### Run Specific Package

```bash
# Auth benchmarks
go test -bench=. -benchmem ./benchmarks -run=^$ -bench=BenchmarkAuth

# PostgREST benchmarks
go test -bench=. -benchmem ./benchmarks -run=^$ -bench=BenchmarkPostgREST

# Storage benchmarks
go test -bench=. -benchmem ./benchmarks -run=^$ -bench=BenchmarkStorage

# Realtime benchmarks
go test -bench=. -benchmem ./benchmarks -run=^$ -bench=BenchmarkRealtime

# Functions benchmarks
go test -bench=. -benchmem ./benchmarks -run=^$ -bench=BenchmarkFunctions
```

### Generate Benchmark Report

```bash
go test -bench=. -benchmem ./benchmarks/... | tee benchmark_results.txt
```

### Compare Benchmarks

```bash
# Run baseline
go test -bench=. -benchmem ./benchmarks/... > old.txt

# Make changes...

# Run new benchmarks
go test -bench=. -benchmem ./benchmarks/... > new.txt

# Compare with benchstat
go install golang.org/x/perf/cmd/benchstat@latest
benchstat old.txt new.txt
```

## Benchmark Categories

### Auth Benchmarks

- Sign in with password
- Sign up
- Refresh session
- Get user
- Token verification
- PKCE code generation

### PostgREST Benchmarks

- Simple SELECT queries
- Complex queries with filters
- INSERT operations (single & bulk)
- UPDATE operations
- DELETE operations
- RPC function calls

### Storage Benchmarks

- File upload (small, medium, large)
- File download
- Signed URL generation
- Image transformations
- List operations
- Bucket operations

### Realtime Benchmarks

- Channel subscription
- Broadcast messages
- Presence tracking
- Postgres changes
- Connection establishment
- Message throughput

### Functions Benchmarks

- JSON invocation
- Text invocation
- Binary invocation
- Response parsing
- Concurrent invocations

## Example Output

```
BenchmarkAuthSignIn-8                      1000      1234567 ns/op      12345 B/op      123 allocs/op
BenchmarkAuthSignUp-8                       500      2345678 ns/op      23456 B/op      234 allocs/op
BenchmarkAuthRefreshSession-8              2000       987654 ns/op       9876 B/op       98 allocs/op

BenchmarkPostgRESTSelect-8                 5000       456789 ns/op       4567 B/op       45 allocs/op
BenchmarkPostgRESTInsert-8                 3000       567890 ns/op       5678 B/op       56 allocs/op
BenchmarkPostgRESTUpdate-8                 3000       543210 ns/op       5432 B/op       54 allocs/op

BenchmarkStorageUploadSmall-8              2000       678901 ns/op       6789 B/op       67 allocs/op
BenchmarkStorageUploadMedium-8             1000      1234567 ns/op      12345 B/op      123 allocs/op
BenchmarkStorageUploadLarge-8               500      3456789 ns/op      34567 B/op      345 allocs/op

BenchmarkRealtimeSubscribe-8               1000      1111111 ns/op      11111 B/op      111 allocs/op
BenchmarkRealtimeBroadcast-8               5000       222222 ns/op       2222 B/op       22 allocs/op

BenchmarkFunctionsInvoke-8                 3000       555555 ns/op       5555 B/op       55 allocs/op
```

## Performance Tips

### General

1. **Reuse Clients**: Create client instances once and reuse them
2. **Connection Pooling**: Configure HTTP client with appropriate connection pooling
3. **Context Timeouts**: Use appropriate context timeouts for operations
4. **Batch Operations**: Use bulk operations when possible

### Auth

- Cache session tokens to avoid repeated authentication
- Use refresh tokens instead of re-authenticating
- Implement token expiry checking before API calls

### PostgREST

- Use Select with specific columns instead of `*`
- Implement pagination for large result sets
- Use indexes on frequently filtered columns
- Batch INSERT/UPDATE operations when possible

### Storage

- Use streaming for large files
- Implement chunked uploads for very large files
- Cache signed URLs when appropriate
- Use CDN for frequently accessed files

### Realtime

- Reuse channel connections
- Batch broadcast messages when possible
- Use presence for user tracking instead of polling
- Implement reconnection logic for reliability

### Functions

- Keep function payloads small
- Use appropriate regions for reduced latency
- Implement retries with exponential backoff
- Cache function responses when appropriate

## Continuous Benchmarking

Add benchmarking to your CI/CD pipeline:

**GitHub Actions example:**

```yaml
name: Benchmarks

on: [push, pull_request]

jobs:
  benchmark:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.21'
      
      - name: Run Benchmarks
        run: |
          go test -bench=. -benchmem ./benchmarks/... | tee output.txt
      
      - name: Store benchmark result
        uses: benchmark-action/github-action-benchmark@v1
        with:
          tool: 'go'
          output-file-path: output.txt
```

## License

MIT License - see the main project LICENSE file.
