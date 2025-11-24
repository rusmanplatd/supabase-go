package benchmarks

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/rusmanplatd/supabase-go/pkg/storage"
)

var (
	benchBucket    = "benchmark-bucket"
	smallFileData  = bytes.Repeat([]byte("a"), 1024)      // 1 KB
	mediumFileData = bytes.Repeat([]byte("b"), 1024*100)  // 100 KB
	largeFileData  = bytes.Repeat([]byte("c"), 1024*1024) // 1 MB
)

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }

func BenchmarkStorageUploadSmall(b *testing.B) {
	bucket := benchClient.Storage.From(benchBucket)

	b.ResetTimer()
	b.SetBytes(int64(len(smallFileData)))

	for i := 0; i < b.N; i++ {
		filename := fmt.Sprintf("small-%d.txt", i)
		_, _ = bucket.Upload(filename, bytes.NewReader(smallFileData), &storage.FileOptions{
			ContentType: strPtr("text/plain"),
		})
	}
}

func BenchmarkStorageUploadMedium(b *testing.B) {
	bucket := benchClient.Storage.From(benchBucket)

	b.ResetTimer()
	b.SetBytes(int64(len(mediumFileData)))

	for i := 0; i < b.N; i++ {
		filename := fmt.Sprintf("medium-%d.dat", i)
		_, _ = bucket.Upload(filename, bytes.NewReader(mediumFileData), &storage.FileOptions{
			ContentType: strPtr("application/octet-stream"),
		})
	}
}

func BenchmarkStorageUploadLarge(b *testing.B) {
	bucket := benchClient.Storage.From(benchBucket)

	b.ResetTimer()
	b.SetBytes(int64(len(largeFileData)))

	for i := 0; i < b.N; i++ {
		filename := fmt.Sprintf("large-%d.bin", i)
		_, _ = bucket.Upload(filename, bytes.NewReader(largeFileData), &storage.FileOptions{
			ContentType: strPtr("application/octet-stream"),
		})
	}
}

func BenchmarkStorageDownload(b *testing.B) {
	bucket := benchClient.Storage.From(benchBucket)

	// Setup: Upload a file
	filename := "download-test.txt"
	_, _ = bucket.Upload(filename, bytes.NewReader(mediumFileData), nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = bucket.Download(filename, nil)
	}
}

func BenchmarkStorageCreateSignedURL(b *testing.B) {
	bucket := benchClient.Storage.From(benchBucket)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = bucket.CreateSignedUrl("test-file.txt", 3600, nil)
	}
}

func BenchmarkStorageCreateSignedURLs(b *testing.B) {
	bucket := benchClient.Storage.From(benchBucket)

	paths := []string{"file1.txt", "file2.txt", "file3.txt", "file4.txt", "file5.txt"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = bucket.CreateSignedUrls(paths, 3600, nil)
	}
}

func BenchmarkStorageListFiles(b *testing.B) {
	bucket := benchClient.Storage.From(benchBucket)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = bucket.List(strPtr(""), &storage.SearchOptions{
			Limit: intPtr(100),
		}, nil)
	}
}

func BenchmarkStorageGetPublicURL(b *testing.B) {
	bucket := benchClient.Storage.From(benchBucket)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = bucket.GetPublicUrl("test-file.txt", nil)
	}
}

func BenchmarkStorageMove(b *testing.B) {
	bucket := benchClient.Storage.From(benchBucket)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fromPath := fmt.Sprintf("move-from-%d.txt", i)
		toPath := fmt.Sprintf("move-to-%d.txt", i)
		_, _ = bucket.Move(fromPath, toPath, nil)
	}
}

func BenchmarkStorageCopy(b *testing.B) {
	bucket := benchClient.Storage.From(benchBucket)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fromPath := "copy-source.txt"
		toPath := fmt.Sprintf("copy-dest-%d.txt", i)
		_, _ = bucket.Copy(fromPath, toPath, nil)
	}
}

func BenchmarkStorageRemove(b *testing.B) {
	bucket := benchClient.Storage.From(benchBucket)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		paths := []string{fmt.Sprintf("remove-%d.txt", i)}
		_, _ = bucket.Remove(paths)
	}
}

// Parallel benchmarks
func BenchmarkStorageUploadParallel(b *testing.B) {
	bucket := benchClient.Storage.From(benchBucket)

	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			filename := fmt.Sprintf("parallel-%d.txt", i)
			_, _ = bucket.Upload(filename, bytes.NewReader(smallFileData), nil)
			i++
		}
	})
}

func BenchmarkStorageDownloadParallel(b *testing.B) {
	bucket := benchClient.Storage.From(benchBucket)

	// Setup
	filename := "parallel-download.txt"
	_, _ = bucket.Upload(filename, bytes.NewReader(mediumFileData), nil)

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = bucket.Download(filename, nil)
		}
	})
}
