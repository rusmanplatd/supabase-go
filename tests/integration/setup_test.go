package integration

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/rusmanplatd/supabase-go"
)

var (
	testClient     *supabase.Client
	supabaseURL    string
	supabaseKey    string
	serviceRoleKey string
)

func TestMain(m *testing.M) {
	setup()
	code := m.Run()
	teardown()
	os.Exit(code)
}

func setup() {
	supabaseURL = os.Getenv("SUPABASE_URL")
	supabaseKey = os.Getenv("SUPABASE_KEY")
	serviceRoleKey = os.Getenv("SUPABASE_SERVICE_ROLE_KEY")

	if supabaseURL == "" || supabaseKey == "" {
		fmt.Println("Skipping integration tests: SUPABASE_URL or SUPABASE_KEY not set")
		return
	}

	var err error
	testClient, err = supabase.NewClient(supabaseURL, supabaseKey, nil)
	if err != nil {
		panic(fmt.Sprintf("Failed to create test client: %v", err))
	}
}

func teardown() {
	if testClient != nil {
		testClient.Close()
	}
}

// Helper functions

func setupClient(t *testing.T) *supabase.Client {
	if supabaseURL == "" || supabaseKey == "" {
		t.Skip("Supabase credentials not configured")
	}

	client, err := supabase.NewClient(supabaseURL, supabaseKey, nil)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	return client
}

func setupAdminClient(t *testing.T) *supabase.Client {
	if supabaseURL == "" || serviceRoleKey == "" {
		t.Skip("Supabase admin credentials not configured")
	}

	client, err := supabase.NewClient(supabaseURL, serviceRoleKey, nil)
	if err != nil {
		t.Fatalf("Failed to create admin client: %v", err)
	}

	return client
}

func cleanupClient(t *testing.T, client *supabase.Client) {
	client.Close()
}

func generateTestEmail() string {
	return fmt.Sprintf("test-%d@example.com", time.Now().UnixNano())
}

func generateTestData(prefix string) map[string]interface{} {
	return map[string]interface{}{
		"email": generateTestEmail(),
		"name":  fmt.Sprintf("%s User %d", prefix, time.Now().UnixNano()),
	}
}

func cleanupTestUser(t *testing.T, client *supabase.Client, email string) {
	// Clean up user if exists
	_, _ = client.From("test_users").
		Delete(nil).
		Eq("email", email).
		Execute()
}

func waitForCondition(t *testing.T, condition func() bool, timeout time.Duration, message string) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("Timeout waiting for condition: %s", message)
}

func assertNoError(t *testing.T, err error, message string) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", message, err)
	}
}

func assertEqual(t *testing.T, expected, actual interface{}, message string) {
	t.Helper()
	if expected != actual {
		t.Fatalf("%s: expected %v, got %v", message, expected, actual)
	}
}

func assertNotNil(t *testing.T, value interface{}, message string) {
	t.Helper()
	if value == nil {
		t.Fatalf("%s: value is nil", message)
	}
}

type TestUser struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type TestPost struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Published bool      `json:"published"`
	CreatedAt time.Time `json:"created_at"`
}

type TestComment struct {
	ID        string    `json:"id"`
	PostID    string    `json:"post_id"`
	UserID    string    `json:"user_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}
