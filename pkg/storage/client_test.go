package storage_test

import (
	"net/http"
	"testing"

	"github.com/rusmanplatd/supabase-go/pkg/storage"
)

func TestNewClient(t *testing.T) {
	headers := map[string]string{
		"apikey": "test-key",
	}

	client := storage.NewClient("https://test.supabase.co/storage/v1", &storage.ClientOptions{HTTPClient: http.DefaultClient, Headers: headers})
	if client == nil {
		t.Fatal("Expected client to be created")
	}
}

func TestClientFrom(t *testing.T) {
	headers := map[string]string{
		"apikey": "test-key",
	}

	client := storage.NewClient("https://test.supabase.co/storage/v1", &storage.ClientOptions{HTTPClient: http.DefaultClient, Headers: headers})
	fileApi := client.From("test-bucket")

	if fileApi == nil {
		t.Fatal("Expected file API to be created")
	}
}

func TestThrowOnError(t *testing.T) {
	headers := map[string]string{
		"apikey": "test-key",
	}

	client := storage.NewClient("https://test.supabase.co/storage/v1", &storage.ClientOptions{HTTPClient: http.DefaultClient, Headers: headers})
	clientWithThrow := client.ThrowOnError()

	if clientWithThrow == nil {
		t.Fatal("Expected client with throw to be created")
	}
}

func TestFileApiHelpers(t *testing.T) {
	headers := map[string]string{
		"apikey": "test-key",
	}

	client := storage.NewClient("https://test.supabase.co/storage/v1", &storage.ClientOptions{HTTPClient: http.DefaultClient, Headers: headers})
	fileApi := client.From("test-bucket")

	// Test path helpers (using reflection or creating a test-friendly version)
	// For now, we'll just verify the API is created correctly
	if fileApi == nil {
		t.Fatal("Expected file API to be created")
	}
}

func TestTransformOptions(t *testing.T) {
	width := 100
	height := 200
	quality := 80
	resize := "cover"
	format := "origin"

	transform := &storage.TransformOptions{
		Width:   &width,
		Height:  &height,
		Quality: &quality,
		Resize:  &resize,
		Format:  &format,
	}

	if *transform.Width != 100 {
		t.Errorf("Expected width 100, got %d", *transform.Width)
	}
	if *transform.Height != 200 {
		t.Errorf("Expected height 200, got %d", *transform.Height)
	}
	if *transform.Quality != 80 {
		t.Errorf("Expected quality 80, got %d", *transform.Quality)
	}
	if *transform.Resize != "cover" {
		t.Errorf("Expected resize 'cover', got %s", *transform.Resize)
	}
	if *transform.Format != "origin" {
		t.Errorf("Expected format 'origin', got %s", *transform.Format)
	}
}

func TestFileOptions(t *testing.T) {
	cacheControl := "3600"
	contentType := "text/plain"
	upsert := true

	metadata := map[string]interface{}{
		"author": "test",
		"tags":   []string{"test"},
	}

	headers := map[string]string{
		"x-custom": "value",
	}

	options := &storage.FileOptions{
		CacheControl: &cacheControl,
		ContentType:  &contentType,
		Upsert:       &upsert,
		Metadata:     metadata,
		Headers:      headers,
	}

	if *options.CacheControl != "3600" {
		t.Errorf("Expected cache control '3600', got %s", *options.CacheControl)
	}
	if *options.ContentType != "text/plain" {
		t.Errorf("Expected content type 'text/plain', got %s", *options.ContentType)
	}
	if *options.Upsert != true {
		t.Errorf("Expected upsert true, got %v", *options.Upsert)
	}
	if options.Metadata["author"] != "test" {
		t.Errorf("Expected metadata author 'test', got %v", options.Metadata["author"])
	}
	if options.Headers["x-custom"] != "value" {
		t.Errorf("Expected header x-custom 'value', got %s", options.Headers["x-custom"])
	}
}

func TestBucketOptions(t *testing.T) {
	fileSizeLimit := 1024 * 1024
	bucketType := storage.BucketTypeStandard

	options := &storage.CreateBucketOptions{
		Public:        true,
		FileSizeLimit: &fileSizeLimit,
		AllowedMimeTypes: []string{
			"image/png",
			"image/jpeg",
		},
		Type: &bucketType,
	}

	if !options.Public {
		t.Error("Expected public to be true")
	}
	if *options.FileSizeLimit != 1024*1024 {
		t.Errorf("Expected file size limit %d, got %d", 1024*1024, *options.FileSizeLimit)
	}
	if len(options.AllowedMimeTypes) != 2 {
		t.Errorf("Expected 2 allowed mime types, got %d", len(options.AllowedMimeTypes))
	}
	if *options.Type != storage.BucketTypeStandard {
		t.Errorf("Expected bucket type STANDARD, got %s", *options.Type)
	}
}

func TestSearchOptions(t *testing.T) {
	limit := 100
	offset := 10
	search := "test"

	options := &storage.SearchOptions{
		Limit:  &limit,
		Offset: &offset,
		Search: &search,
		SortBy: &storage.SortBy{
			Column: "name",
			Order:  "asc",
		},
	}

	if *options.Limit != 100 {
		t.Errorf("Expected limit 100, got %d", *options.Limit)
	}
	if *options.Offset != 10 {
		t.Errorf("Expected offset 10, got %d", *options.Offset)
	}
	if *options.Search != "test" {
		t.Errorf("Expected search 'test', got %s", *options.Search)
	}
	if options.SortBy.Column != "name" {
		t.Errorf("Expected sort column 'name', got %s", options.SortBy.Column)
	}
	if options.SortBy.Order != "asc" {
		t.Errorf("Expected sort order 'asc', got %s", options.SortBy.Order)
	}
}

func TestSearchV2Options(t *testing.T) {
	limit := 1000
	prefix := "test/"
	cursor := "abc123"
	withDelimiter := true

	options := &storage.SearchV2Options{
		Limit:         &limit,
		Prefix:        &prefix,
		Cursor:        &cursor,
		WithDelimiter: &withDelimiter,
		SortBy: &storage.SortByV2{
			Column: "created_at",
			Order:  "desc",
		},
	}

	if *options.Limit != 1000 {
		t.Errorf("Expected limit 1000, got %d", *options.Limit)
	}
	if *options.Prefix != "test/" {
		t.Errorf("Expected prefix 'test/', got %s", *options.Prefix)
	}
	if *options.Cursor != "abc123" {
		t.Errorf("Expected cursor 'abc123', got %s", *options.Cursor)
	}
	if *options.WithDelimiter != true {
		t.Errorf("Expected with_delimiter true, got %v", *options.WithDelimiter)
	}
	if options.SortBy.Column != "created_at" {
		t.Errorf("Expected sort column 'created_at', got %s", options.SortBy.Column)
	}
	if options.SortBy.Order != "desc" {
		t.Errorf("Expected sort order 'desc', got %s", options.SortBy.Order)
	}
}

func TestDestinationOptions(t *testing.T) {
	destBucket := "other-bucket"

	options := &storage.DestinationOptions{
		DestinationBucket: &destBucket,
	}

	if *options.DestinationBucket != "other-bucket" {
		t.Errorf("Expected destination bucket 'other-bucket', got %s", *options.DestinationBucket)
	}
}

func TestStorageError(t *testing.T) {
	err := &storage.StorageError{
		StatusCode: 404,
		ErrorCode:  "not_found",
		Message:    "File not found",
	}

	if err.Error() != "File not found" {
		t.Errorf("Expected error message 'File not found', got %s", err.Error())
	}

	err2 := &storage.StorageError{
		StatusCode: 400,
		ErrorCode:  "bad_request",
		Message:    "",
	}

	if err2.Error() != "bad_request" {
		t.Errorf("Expected error message 'bad_request', got %s", err2.Error())
	}
}

func TestPublicURLOptions(t *testing.T) {
	width := 100
	download := true

	options := &storage.PublicURLOptions{
		Download: download,
		Transform: &storage.TransformOptions{
			Width: &width,
		},
	}

	if options.Download != true {
		t.Error("Expected download to be true")
	}
	if *options.Transform.Width != 100 {
		t.Errorf("Expected width 100, got %d", *options.Transform.Width)
	}
}

func TestCreateSignedUrlOptions(t *testing.T) {
	download := "custom-filename.pdf"
	width := 200

	options := &storage.CreateSignedUrlOptions{
		Download: download,
		Transform: &storage.TransformOptions{
			Width: &width,
		},
	}

	if options.Download != "custom-filename.pdf" {
		t.Errorf("Expected download 'custom-filename.pdf', got %v", options.Download)
	}
	if *options.Transform.Width != 200 {
		t.Errorf("Expected width 200, got %d", *options.Transform.Width)
	}
}

// Benchmark tests
func BenchmarkNewClient(b *testing.B) {
	headers := map[string]string{
		"apikey": "test-key",
	}

	for i := 0; i < b.N; i++ {
		_ = storage.NewClient("https://test.supabase.co/storage/v1", &storage.ClientOptions{HTTPClient: http.DefaultClient, Headers: headers})
	}
}

func BenchmarkClientFrom(b *testing.B) {
	headers := map[string]string{
		"apikey": "test-key",
	}

	client := storage.NewClient("https://test.supabase.co/storage/v1", &storage.ClientOptions{HTTPClient: http.DefaultClient, Headers: headers})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = client.From("test-bucket")
	}
}
