package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/rusmanplatd/supabase-go"
	"github.com/rusmanplatd/supabase-go/pkg/storage"
)

type FileService struct {
	client *supabase.Client
	bucket string
}

func NewFileService(url, key string) (*FileService, error) {
	client, err := supabase.NewClient(url, key, nil)
	if err != nil {
		return nil, err
	}
	return &FileService{
		client: client,
		bucket: "files",
	}, nil
}

func (s *FileService) UploadFile(path string, data io.Reader, contentType string) error {
	bucket := s.client.Storage.From(s.bucket)

	upsert := true
	_, err := bucket.Upload(path, data, &storage.FileOptions{
		ContentType: &contentType,
		Upsert:      &upsert,
	})
	return err
}

func (s *FileService) DownloadFile(path string) ([]byte, error) {
	bucket := s.client.Storage.From(s.bucket)

	return bucket.Download(path, nil)
}

func (s *FileService) ShareFile(path string, expiresIn int) (string, error) {
	bucket := s.client.Storage.From(s.bucket)

	resp, err := bucket.CreateSignedUrl(path, expiresIn, nil)
	if err != nil {
		return "", err
	}
	return resp.SignedUrl, nil
}

func (s *FileService) ListFiles(prefix string) ([]storage.FileObject, error) {
	bucket := s.client.Storage.From(s.bucket)

	limit := 100
	offset := 0
	sortBy := "name"
	sortOrder := "asc"

	return bucket.List(&prefix, &storage.SearchOptions{
		Limit:  &limit,
		Offset: &offset,
		SortBy: &storage.SortBy{
			Column: sortBy,
			Order:  sortOrder,
		},
	}, nil)
}

func (s *FileService) MoveFile(fromPath, toPath string) error {
	bucket := s.client.Storage.From(s.bucket)

	_, err := bucket.Move(fromPath, toPath, nil)
	return err
}

func main() {
	url := os.Getenv("SUPABASE_URL")
	key := os.Getenv("SUPABASE_KEY")

	if url == "" || key == "" {
		log.Fatal("SUPABASE_URL and SUPABASE_KEY are required")
	}

	fs, err := NewFileService(url, key)
	if err != nil {
		log.Fatal(err)
	}

	// Example usage
	filename := "example.txt"
	content := []byte("Hello, Supabase Storage!")

	// 1. Upload
	fmt.Printf("Uploading %s...\n", filename)
	err = fs.UploadFile(filename, bytes.NewReader(content), "text/plain")
	if err != nil {
		log.Printf("Upload failed: %v", err)
	} else {
		fmt.Println("Upload successful")
	}

	// 2. List
	fmt.Println("\nListing files:")
	files, err := fs.ListFiles("")
	if err != nil {
		log.Printf("List failed: %v", err)
	} else {
		for _, f := range files {
			fmt.Printf("- %s\n", f.Name)
		}
	}

	// 3. Share
	fmt.Println("\nGenerating share link...")
	link, err := fs.ShareFile(filename, 3600)
	if err != nil {
		log.Printf("Share failed: %v", err)
	} else {
		fmt.Printf("Share link (valid for 1h): %s\n", link)
	}
}
