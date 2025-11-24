package benchmarks

import (
	"fmt"
	"strings"
	"testing"

	"github.com/rusmanplatd/supabase-go/pkg/functions"
)

func BenchmarkFunctionsInvokeJSON(b *testing.B) {
	funcs := benchClient.Functions()

	payload := map[string]interface{}{
		"name":  "benchmark",
		"count": 100,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = funcs.Invoke("hello", &functions.InvokeOptions{
			Body: payload,
		})
	}
}

func BenchmarkFunctionsInvokeText(b *testing.B) {
	funcs := benchClient.Functions()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = funcs.Invoke("echo", &functions.InvokeOptions{
			Body: "benchmark text",
			Headers: map[string]string{
				"Content-Type": "text/plain",
			},
		})
	}
}

func BenchmarkFunctionsInvokeBinary(b *testing.B) {
	funcs := benchClient.Functions()

	data := make([]byte, 1024) // 1 KB

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = funcs.Invoke("process", &functions.InvokeOptions{
			Body: data,
			Headers: map[string]string{
				"Content-Type": "application/octet-stream",
			},
		})
	}
}

func BenchmarkFunctionsInvokeRegional(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Region handling might need specific implementation in client
		// For now, we just invoke normally as region selection is often done at client init or via options
		_, _ = benchClient.Functions().Invoke("hello-world", &functions.InvokeOptions{
			Body: map[string]string{"name": "Benchmark"},
		})
	}
}

func BenchmarkFunctionsInvokeParallel(b *testing.B) {
	funcs := benchClient.Functions()

	payload := map[string]interface{}{
		"test": "parallel",
	}

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = funcs.Invoke("concurrent", &functions.InvokeOptions{
				Body: payload,
			})
		}
	})
}

func BenchmarkFunctionsInvokeLargePayload(b *testing.B) {
	funcs := benchClient.Functions()

	// Create large JSON payload (10 KB)
	largePayload := make(map[string]interface{})
	for i := 0; i < 100; i++ {
		largePayload[fmt.Sprintf("key%d", i)] = strings.Repeat("x", 100)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = funcs.Invoke("process-large", &functions.InvokeOptions{
			Body: largePayload,
		})
	}
}
