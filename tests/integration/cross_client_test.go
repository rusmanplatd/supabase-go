package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/rusmanplatd/supabase-go/pkg/functions"
	"github.com/rusmanplatd/supabase-go/pkg/realtime"
)

func TestCrossClientAuthAndDatabase(t *testing.T) {
	t.Parallel()

	client := setupClient(t)
	defer cleanupClient(t, client)

	email := generateTestEmail()
	password := "TestPassword123!"

	// 1. Sign up
	resp, err := client.Auth.SignUp(email, password, nil)
	assertNoError(t, err, "Failed to sign up")
	assertNotNil(t, resp.Session, "Session should not be nil")

	defer cleanupTestUser(t, client, email)

	// 2. Insert data with authenticated user
	userData := map[string]interface{}{
		"email": email,
		"name":  "Test User",
	}

	var insertedUsers []TestUser
	insertResp, err := client.From("test_users").
		Insert(userData, nil).
		Execute()
	assertNoError(t, err, "Failed to insert user")

	err = json.Unmarshal(insertResp.Data.([]byte), &insertedUsers)
	assertNoError(t, err, "Failed to unmarshal insert response")

	// 3. Query data (RLS should allow)
	var users []TestUser
	selectResp, err := client.From("test_users").
		Select("*", nil).
		Eq("email", email).
		Execute()
	assertNoError(t, err, "Failed to query users")

	err = json.Unmarshal(selectResp.Data.([]byte), &users)
	assertNoError(t, err, "Failed to unmarshal select response")

	assertEqual(t, 1, len(users), "Should find one user")
	assertEqual(t, email, users[0].Email, "Email should match")
}

func TestCrossClientAuthAndStorage(t *testing.T) {
	t.Parallel()

	client := setupClient(t)
	defer cleanupClient(t, client)

	email := generateTestEmail()
	password := "TestPassword123!"

	// 1. Authenticate
	_, err := client.Auth.SignUp(email, password, nil)
	assertNoError(t, err, "Failed to sign up")

	defer cleanupTestUser(t, client, email)

	// 2. Upload file with authentication
	bucket := client.Storage.From("test-bucket")
	filename := fmt.Sprintf("test-%d.txt", time.Now().UnixNano())
	content := []byte("Authenticated upload test")

	uploadResp, err := bucket.Upload(filename, bytes.NewReader(content), nil)
	assertNoError(t, err, "Failed to upload file")
	assertNotNil(t, uploadResp, "Upload response should not be nil")

	// 3. Download file
	downloadData, err := bucket.Download(filename, nil)
	assertNoError(t, err, "Failed to download file")
	assertNotNil(t, downloadData, "Download data should not be nil")

	// 4. Cleanup
	_, _ = bucket.Remove([]string{filename})
}

func TestCrossClientDatabaseAndRealtime(t *testing.T) {
	t.Parallel()

	client := setupClient(t)
	defer cleanupClient(t, client)

	// 1. Subscribe to realtime changes
	channelName := fmt.Sprintf("test:changes:%d", time.Now().UnixNano())
	channel := client.Channel(channelName, nil)

	insertReceived := false
	channel.On(realtime.ListenTypePostgresChanges, map[string]string{
		"event":  "INSERT",
		"schema": "public",
		"table":  "test_users",
	}, func(payload interface{}) {
		insertReceived = true
	})

	channel.Subscribe(nil, 0)
	defer client.RemoveChannel(channel)

	time.Sleep(500 * time.Millisecond) // Wait for subscription

	// 2. Insert record in database
	testData := generateTestData("Realtime")
	_, err := client.From("test_users").
		Insert(testData, nil).
		Execute()
	assertNoError(t, err, "Failed to insert test data")

	// 3. Wait for realtime notification
	waitForCondition(t, func() bool {
		return insertReceived
	}, 5*time.Second, "Should receive INSERT notification")

	// 4. Cleanup
	cleanupTestUser(t, client, testData["email"].(string))
}

func TestFullStackWorkflow(t *testing.T) {
	t.Parallel()

	client := setupClient(t)
	defer cleanupClient(t, client)

	email := generateTestEmail()
	password := "TestPassword123!"

	// 1. Authentication
	_, err := client.Auth.SignUp(email, password, nil)
	assertNoError(t, err, "Sign up failed")
	defer cleanupTestUser(t, client, email)

	// 2. Create user profile in database
	userData := map[string]interface{}{
		"email": email,
		"name":  "Full Stack User",
	}
	var users []TestUser
	insertResp, err := client.From("test_users").
		Insert(userData, nil).
		Execute()
	assertNoError(t, err, "User profile creation failed")

	err = json.Unmarshal(insertResp.Data.([]byte), &users)
	assertNoError(t, err, "Failed to unmarshal insert response")

	assertEqual(t, 1, len(users), "Should create one user")
	userID := users[0].ID

	// 3. Upload avatar to storage
	bucket := client.Storage.From("test-bucket")
	avatarPath := fmt.Sprintf("%s/avatar.jpg", userID)
	avatarData := []byte("fake image data")

	_, err = bucket.Upload(avatarPath, bytes.NewReader(avatarData), nil)
	assertNoError(t, err, "Avatar upload failed")

	// 4. Subscribe to realtime updates
	channel := client.Channel(fmt.Sprintf("user:%s", userID), nil)
	updateReceived := false
	channel.On(realtime.ListenTypePostgresChanges, map[string]string{
		"event":  "UPDATE",
		"schema": "public",
		"table":  "test_users",
		"filter": fmt.Sprintf("id=eq.%s", userID),
	}, func(payload interface{}) {
		updateReceived = true
	})
	channel.Subscribe(nil, 0)
	defer client.RemoveChannel(channel)

	time.Sleep(500 * time.Millisecond)

	// 5. Update user profile
	updateData := map[string]interface{}{
		"name": "Updated Full Stack User",
	}
	_, err = client.From("test_users").
		Update(updateData, nil).
		Eq("id", userID).
		Execute()
	assertNoError(t, err, "Profile update failed")

	// 6. Verify realtime notification
	waitForCondition(t, func() bool {
		return updateReceived
	}, 5*time.Second, "Should receive UPDATE notification")

	// 7. Call edge function (if available)
	// Functions() is always available as a method
	_, _ = client.Functions().Invoke("process-user", &functions.InvokeOptions{
		Body: map[string]interface{}{
			"user_id": userID,
		},
	})

	// 8. Cleanup
	_, _ = bucket.Remove([]string{avatarPath})
}
