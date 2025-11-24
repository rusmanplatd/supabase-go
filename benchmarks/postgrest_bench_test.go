package benchmarks

import (
	"fmt"
	"testing"

	"github.com/rusmanplatd/supabase-go/pkg/postgrest"
)

func BenchmarkPostgrestSelectSimple(b *testing.B) {
	// Setup: Ensure data exists
	// In a real benchmark, we'd seed data here

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = benchClient.From("users").
			Select("id,email,name", nil).
			Execute()
	}
}

func BenchmarkPostgrestSelectFilter(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = benchClient.From("users").
			Select("*", nil).
			Eq("status", "active").
			Execute()
	}
}

func BenchmarkPostgrestSelectComplex(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = benchClient.From("users").
			Select("id,email,name,posts(id,title)", nil).
			Eq("status", "active").
			Gte("created_at", "2024-01-01").
			Order("created_at", &postgrest.OrderOptions{Ascending: false}).
			Limit(10).
			Execute()
	}
}

func BenchmarkPostgrestInsert(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		data := map[string]interface{}{
			"email": fmt.Sprintf("bench_insert_%d@example.com", i),
			"name":  "Benchmark User",
		}
		_, _ = benchClient.From("users").
			Insert(data, nil).
			Execute()
	}
}

func BenchmarkPostgrestInsertBulk(b *testing.B) {
	batchSize := 100

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		data := make([]map[string]interface{}, batchSize)
		for j := 0; j < batchSize; j++ {
			data[j] = map[string]interface{}{
				"email": fmt.Sprintf("bench_bulk_%d_%d@example.com", i, j),
				"name":  "Benchmark User",
			}
		}
		_, _ = benchClient.From("users").
			Insert(data, nil).
			Execute()
	}
}

func BenchmarkPostgrestUpdate(b *testing.B) {
	// Setup: Insert a record to update
	// For benchmark stability, we might want to update the same record or different ones
	// Here we assume a record with ID 1 exists

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = benchClient.From("users").
			Update(map[string]interface{}{
				"last_seen": "2024-01-01T00:00:00Z",
			}, nil).
			Eq("id", "1").
			Execute()
	}
}

func BenchmarkPostgrestUpsert(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		data := map[string]interface{}{
			"id":    "bench_upsert_1",
			"email": "bench_upsert@example.com",
			"name":  fmt.Sprintf("Updated Name %d", i),
		}
		_, _ = benchClient.From("users").
			Upsert(data, nil).
			Execute()
	}
}

func BenchmarkPostgrestDelete(b *testing.B) {
	// Note: Deleting in a loop without inserting will fail after first run if we target specific rows
	// This benchmark assumes we're deleting something that might not exist or we don't care about rows affected count overhead

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = benchClient.From("users").
			Delete(nil).
			Eq("email", fmt.Sprintf("bench_delete_%d@example.com", i)).
			Execute()
	}
}

func BenchmarkPostgrestRPC(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = benchClient.Rpc("echo_text", map[string]interface{}{
			"text": "benchmark",
		}, nil).Execute()
	}
}

// Parallel benchmarks
func BenchmarkPostgrestSelectParallel(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = benchClient.From("users").
				Select("id,email", nil).
				Limit(1).
				Execute()
		}
	})
}

func BenchmarkPostgRESTInsertParallel(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			data := map[string]interface{}{
				"email": fmt.Sprintf("parallel%d@example.com", b.N),
				"name":  "Parallel User",
			}
			_, _ = benchClient.From("users").
				Insert(data, nil).
				Execute()
		}
	})
}
