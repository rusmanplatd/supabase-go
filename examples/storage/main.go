package main

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/rusmanplatd/supabase-go/pkg/storage"
)

func main() {
	// Get credentials from environment
	supabaseURL := os.Getenv("SUPABASE_URL")
	supabaseKey := os.Getenv("SUPABASE_KEY")

	if supabaseURL == "" || supabaseKey == "" {
		log.Fatal("SUPABASE_URL and SUPABASE_KEY must be set")
	}

	// Create storage client with 1:1 naming from supabase-js
	headers := map[string]string{
		"apikey":        supabaseKey,
		"Authorization": "Bearer " + supabaseKey,
	}

	storageURL := supabaseURL + "/storage/v1"
	client := storage.NewClient(storageURL, &storage.ClientOptions{
		HTTPClient: http.DefaultClient,
		Headers:    headers,
	})

	// Example 1: List all buckets
	fmt.Println("=== Example 1: List Buckets ===")
	buckets, err := client.ListBuckets(nil)
	if err != nil {
		log.Printf("Error listing buckets: %v\n", err)
	} else {
		fmt.Printf("Found %d buckets\n", len(buckets))
		for _, bucket := range buckets {
			fmt.Printf("  - %s (public: %v)\n", bucket.Name, bucket.Public)
		}
	}

	// Example 2: List buckets with options
	fmt.Println("\n=== Example 2: List Buckets with Options ===")
	limit := 10
	sortColumn := "created_at"
	sortOrder := "desc"
	buckets, err = client.ListBuckets(&storage.ListBucketOptions{
		Limit:      &limit,
		SortColumn: &sortColumn,
		SortOrder:  &sortOrder,
	})
	if err != nil {
		log.Printf("Error listing buckets: %v\n", err)
	} else {
		fmt.Printf("Found %d buckets (limited to 10, sorted by created_at desc)\n", len(buckets))
	}

	// Example 3: Create a bucket
	fmt.Println("\n=== Example 3: Create Bucket ===")
	bucketName := "test-bucket-go"
	fileSizeLimit := 1024 * 1024 * 10 // 10MB
	result, err := client.CreateBucket(bucketName, &storage.CreateBucketOptions{
		Public:        false,
		FileSizeLimit: &fileSizeLimit,
		AllowedMimeTypes: []string{
			"image/png",
			"image/jpeg",
			"text/plain",
		},
	})
	if err != nil {
		log.Printf("Error creating bucket: %v\n", err)
	} else {
		fmt.Printf("Created bucket: %s\n", result.Name)
	}

	// Example 4: Get bucket details
	fmt.Println("\n=== Example 4: Get Bucket ===")
	bucket, err := client.GetBucket(bucketName)
	if err != nil {
		log.Printf("Error getting bucket: %v\n", err)
	} else {
		fmt.Printf("Bucket: %s\n", bucket.Name)
		fmt.Printf("  Public: %v\n", bucket.Public)
		fmt.Printf("  Created: %s\n", bucket.CreatedAt)
		if bucket.FileSizeLimit != nil {
			fmt.Printf("  File size limit: %d bytes\n", *bucket.FileSizeLimit)
		}
	}

	// Example 5: Upload a file
	fmt.Println("\n=== Example 5: Upload File ===")
	fileApi := client.From(bucketName)

	fileContent := []byte("Hello from Supabase Go Storage!")
	cacheControl := "3600"
	contentType := "text/plain"
	upsert := false

	uploadResp, err := fileApi.Upload("test/hello.txt", bytes.NewReader(fileContent), &storage.FileOptions{
		CacheControl: &cacheControl,
		ContentType:  &contentType,
		Upsert:       &upsert,
	})
	if err != nil {
		log.Printf("Error uploading file: %v\n", err)
	} else {
		fmt.Printf("Uploaded file: %s\n", uploadResp.Path)
		fmt.Printf("  Full path: %s\n", uploadResp.FullPath)
	}

	// Example 6: Upload with metadata
	fmt.Println("\n=== Example 6: Upload with Metadata ===")
	metadata := map[string]interface{}{
		"author":      "Go Client",
		"description": "Test file with metadata",
		"version":     "1.0",
	}

	uploadResp, err = fileApi.Upload("test/metadata.txt", bytes.NewReader(fileContent), &storage.FileOptions{
		CacheControl: &cacheControl,
		ContentType:  &contentType,
		Upsert:       &upsert,
		Metadata:     metadata,
	})
	if err != nil {
		log.Printf("Error uploading file with metadata: %v\n", err)
	} else {
		fmt.Printf("Uploaded file with metadata: %s\n", uploadResp.Path)
	}

	// Example 7: Get file info
	fmt.Println("\n=== Example 7: Get File Info ===")
	fileInfo, err := fileApi.Info("test/hello.txt")
	if err != nil {
		log.Printf("Error getting file info: %v\n", err)
	} else {
		fmt.Printf("File: %s\n", fileInfo.Name)
		fmt.Printf("  ID: %s\n", fileInfo.ID)
		if fileInfo.Size != nil {
			fmt.Printf("  Size: %d bytes\n", *fileInfo.Size)
		}
		if fileInfo.ContentType != nil {
			fmt.Printf("  Content-Type: %s\n", *fileInfo.ContentType)
		}
		fmt.Printf("  Created: %s\n", fileInfo.CreatedAt)
	}

	// Example 8: Check if file exists
	fmt.Println("\n=== Example 8: Check File Exists ===")
	exists, err := fileApi.Exists("test/hello.txt")
	if err != nil {
		log.Printf("Error checking file existence: %v\n", err)
	} else {
		fmt.Printf("File exists: %v\n", exists)
	}

	exists, err = fileApi.Exists("test/nonexistent.txt")
	if err != nil {
		log.Printf("Error checking file existence: %v\n", err)
	} else {
		fmt.Printf("Nonexistent file exists: %v\n", exists)
	}

	// Example 9: List files
	fmt.Println("\n=== Example 9: List Files ===")
	path := "test"
	files, err := fileApi.List(&path, nil, nil)
	if err != nil {
		log.Printf("Error listing files: %v\n", err)
	} else {
		fmt.Printf("Found %d files in 'test' folder\n", len(files))
		for _, file := range files {
			fmt.Printf("  - %s\n", file.Name)
		}
	}

	// Example 10: List files with search
	fmt.Println("\n=== Example 10: List Files with Search ===")
	search := "hello"
	files, err = fileApi.List(&path, &storage.SearchOptions{
		Search: &search,
	}, nil)
	if err != nil {
		log.Printf("Error searching files: %v\n", err)
	} else {
		fmt.Printf("Found %d files matching 'hello'\n", len(files))
		for _, file := range files {
			fmt.Printf("  - %s\n", file.Name)
		}
	}

	// Example 11: List files V2 with pagination
	fmt.Println("\n=== Example 11: List Files V2 (Pagination) ===")
	prefix := "test"
	limit2 := 10
	result2, err := fileApi.ListV2(&storage.SearchV2Options{
		Prefix: &prefix,
		Limit:  &limit2,
	}, nil)
	if err != nil {
		log.Printf("Error listing files v2: %v\n", err)
	} else {
		fmt.Printf("Found %d objects\n", len(result2.Objects))
		fmt.Printf("Has next page: %v\n", result2.HasNext)
		if result2.NextCursor != nil {
			fmt.Printf("Next cursor: %s\n", *result2.NextCursor)
		}
	}

	// Example 12: Download file
	fmt.Println("\n=== Example 12: Download File ===")
	data, err := fileApi.Download("test/hello.txt", nil)
	if err != nil {
		log.Printf("Error downloading file: %v\n", err)
	} else {
		fmt.Printf("Downloaded %d bytes: %s\n", len(data), string(data))
	}

	// Example 13: Create signed URL
	fmt.Println("\n=== Example 13: Create Signed URL ===")
	signedURL, err := fileApi.CreateSignedUrl("test/hello.txt", 60, nil)
	if err != nil {
		log.Printf("Error creating signed URL: %v\n", err)
	} else {
		fmt.Printf("Signed URL (valid for 60 seconds): %s\n", signedURL.SignedUrl)
	}

	// Example 14: Create signed URLs for multiple files
	fmt.Println("\n=== Example 14: Create Multiple Signed URLs ===")
	signedURLs, err := fileApi.CreateSignedUrls([]string{
		"test/hello.txt",
		"test/metadata.txt",
	}, 60, nil)
	if err != nil {
		log.Printf("Error creating signed URLs: %v\n", err)
	} else {
		fmt.Printf("Created %d signed URLs\n", len(signedURLs))
		for i, url := range signedURLs {
			if url.Path != nil {
				fmt.Printf("  %d. %s -> %s\n", i+1, *url.Path, url.SignedUrl)
			}
		}
	}

	// Example 15: Get public URL (for public buckets)
	fmt.Println("\n=== Example 15: Get Public URL ===")
	publicURL := fileApi.GetPublicUrl("test/hello.txt", nil)
	fmt.Printf("Public URL: %s\n", publicURL.PublicURL)

	// Example 16: Get public URL with transformations
	fmt.Println("\n=== Example 16: Get Public URL with Transformations ===")
	width := 100
	height := 100
	quality := 80
	publicURL = fileApi.GetPublicUrl("test/image.png", &storage.PublicURLOptions{
		Transform: &storage.TransformOptions{
			Width:   &width,
			Height:  &height,
			Quality: &quality,
		},
	})
	fmt.Printf("Public URL with transformations: %s\n", publicURL.PublicURL)

	// Example 17: Create signed upload URL
	fmt.Println("\n=== Example 17: Create Signed Upload URL ===")
	signedUploadURL, err := fileApi.CreateSignedUploadUrl("test/signed-upload.txt", &storage.CreateSignedUploadUrlOptions{
		Upsert: true,
	})
	if err != nil {
		log.Printf("Error creating signed upload URL: %v\n", err)
	} else {
		fmt.Printf("Signed upload URL: %s\n", signedUploadURL.SignedURL)
		fmt.Printf("Token: %s\n", signedUploadURL.Token)

		// Example 18: Upload to signed URL
		fmt.Println("\n=== Example 18: Upload to Signed URL ===")
		uploadContent := []byte("Uploaded via signed URL!")
		uploadResp, err = fileApi.UploadToSignedUrl(
			"test/signed-upload.txt",
			signedUploadURL.Token,
			bytes.NewReader(uploadContent),
			&storage.FileOptions{
				ContentType: &contentType,
			},
		)
		if err != nil {
			log.Printf("Error uploading to signed URL: %v\n", err)
		} else {
			fmt.Printf("Uploaded via signed URL: %s\n", uploadResp.Path)
		}
	}

	// Example 19: Copy file
	fmt.Println("\n=== Example 19: Copy File ===")
	copyResp, err := fileApi.Copy("test/hello.txt", "test/hello-copy.txt", nil)
	if err != nil {
		log.Printf("Error copying file: %v\n", err)
	} else {
		fmt.Printf("Copied file to: %s\n", copyResp.Path)
	}

	// Example 20: Move file
	fmt.Println("\n=== Example 20: Move File ===")
	moveResp, err := fileApi.Move("test/hello-copy.txt", "test/moved/hello.txt", nil)
	if err != nil {
		log.Printf("Error moving file: %v\n", err)
	} else {
		fmt.Printf("Moved file: %s\n", moveResp.Message)
	}

	// Example 21: Update file
	fmt.Println("\n=== Example 21: Update File ===")
	updatedContent := []byte("Updated content!")
	upsertTrue := true
	updateResp, err := fileApi.Update("test/hello.txt", bytes.NewReader(updatedContent), &storage.FileOptions{
		ContentType: &contentType,
		Upsert:      &upsertTrue,
	})
	if err != nil {
		log.Printf("Error updating file: %v\n", err)
	} else {
		fmt.Printf("Updated file: %s\n", updateResp.Path)
	}

	// Example 22: Remove files
	fmt.Println("\n=== Example 22: Remove Files ===")
	removedFiles, err := fileApi.Remove([]string{
		"test/hello.txt",
		"test/metadata.txt",
		"test/signed-upload.txt",
		"test/moved/hello.txt",
	})
	if err != nil {
		log.Printf("Error removing files: %v\n", err)
	} else {
		fmt.Printf("Removed %d files\n", len(removedFiles))
	}

	// Example 23: Empty bucket
	fmt.Println("\n=== Example 23: Empty Bucket ===")
	emptyResp, err := client.EmptyBucket(bucketName)
	if err != nil {
		log.Printf("Error emptying bucket: %v\n", err)
	} else {
		fmt.Printf("Emptied bucket: %s\n", emptyResp.Message)
	}

	// Example 24: Delete bucket
	fmt.Println("\n=== Example 24: Delete Bucket ===")
	deleteResp, err := client.DeleteBucket(bucketName)
	if err != nil {
		log.Printf("Error deleting bucket: %v\n", err)
	} else {
		fmt.Printf("Deleted bucket: %s\n", deleteResp.Message)
	}

	// Example 25: Using throwOnError pattern
	fmt.Println("\n=== Example 25: ThrowOnError Pattern ===")
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Caught panic: %v\n", r)
		}
	}()

	// This will panic instead of returning an error
	clientWithThrow := client.ThrowOnError()
	_, _ = clientWithThrow.GetBucket("nonexistent-bucket")
	fmt.Println("This line won't be reached")
}
