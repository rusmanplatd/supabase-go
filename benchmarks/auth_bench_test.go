package benchmarks

import (
	"fmt"
	"testing"

	"github.com/rusmanplatd/supabase-go"
	"github.com/rusmanplatd/supabase-go/pkg/auth"
)

var (
	benchClient  *supabase.Client
	testEmail    = "benchmark@example.com"
	testPassword = "BenchmarkPassword123!"
)

func init() {
	// Initialize client for benchmarks
	// In real usage, set SUPABASE_URL and SUPABASE_KEY env vars
	client, _ := supabase.NewClient(
		"https://example.supabase.co",
		"test-key",
		nil,
	)
	benchClient = client
}

func BenchmarkAuthSignInWithPassword(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = benchClient.Auth.SignInWithPassword(testEmail, testPassword)
	}
}

func BenchmarkAuthSignUp(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		email := fmt.Sprintf("bench%d@example.com", i)
		_, _ = benchClient.Auth.SignUp(email, testPassword, nil)
	}
}

func BenchmarkAuthRefreshSession(b *testing.B) {
	// Setup: Create a session
	resp, err := benchClient.Auth.SignInWithPassword(testEmail, testPassword)
	if err != nil {
		b.Skip("Failed to create test session")
	}
	if resp.Session == nil {
		b.Skip("No session returned")
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = benchClient.Auth.RefreshSession(resp.Session.RefreshToken)
	}
}

func BenchmarkAuthGetUser(b *testing.B) {
	// Setup: Sign in to get token
	// Note: GetUser uses the session token stored in the client if not passed explicitly?
	// The previous code passed session.AccessToken.
	// Let's check GetUser signature. It usually takes no args if using client session,
	// or we might need to set it.
	// But wait, the client.Auth.GetUser() in pkg/auth/client.go takes no arguments
	// and uses the current session.

	_, err := benchClient.Auth.SignInWithPassword(testEmail, testPassword)
	if err != nil {
		b.Skip("Failed to sign in")
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = benchClient.Auth.GetUser()
	}
}

func BenchmarkAuthGeneratePKCEChallenge(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = benchClient.Auth.GenerateCodeChallengeAndMethod()
	}
}

func BenchmarkAuthVerifyOTP(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = benchClient.Auth.VerifyOTP(&auth.VerifyOTPParams{
			Email: testEmail,
			Token: "123456",
			Type:  "email",
		})
	}
}

// Parallel benchmarks
func BenchmarkAuthSignInWithPasswordParallel(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = benchClient.Auth.SignInWithPassword(testEmail, testPassword)
		}
	})
}

func BenchmarkAuthGetUserParallel(b *testing.B) {
	_, err := benchClient.Auth.SignInWithPassword(testEmail, testPassword)
	if err != nil {
		b.Skip("Failed to sign in")
	}

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, _ = benchClient.Auth.GetUser()
		}
	})
}
