package main

import (
	"fmt"
	"log"

	supabase "github.com/rusmanplatd/supabase-go"
	"github.com/rusmanplatd/supabase-go/pkg/auth"
)

func main() {
	// Create a new Supabase client
	client, err := supabase.NewClient(
		"https://your-project.supabase.co",
		"your-anon-key",
		nil,
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("=== Enhanced Session Management Examples ===\n")

	// Example 1: Sign in
	fmt.Println("=== Example 1: Sign In ===")
	authResp, err := client.Auth.SignInWithPassword("user@example.com", "password123")
	if err != nil {
		log.Fatalf("Sign in error: %v\n", err)
	}
	fmt.Printf("✓ Signed in: %s\n", authResp.User.Email)

	// Example 2: Sign out with different scopes
	fmt.Println("\n=== Example 2: Sign Out (Local Scope) ===")
	// Sign out only from this session
	err = client.Auth.SignOut(&auth.SignOutOptions{
		Scope: "local",
	})
	if err != nil {
		log.Printf("Sign out error: %v\n", err)
	} else {
		fmt.Println("✓ Signed out from local session")
	}

	// Sign in again for next examples
	authResp, _ = client.Auth.SignInWithPassword("user@example.com", "password123")

	fmt.Println("\n=== Example 3: Sign Out (Global Scope) ===")
	// Sign out from all sessions
	err = client.Auth.SignOut(&auth.SignOutOptions{
		Scope: "global",
	})
	if err != nil {
		log.Printf("Sign out error: %v\n", err)
	} else {
		fmt.Println("✓ Signed out from all sessions globally")
	}

	// Sign in again
	authResp, _ = client.Auth.SignInWithPassword("user@example.com", "password123")

	fmt.Println("\n=== Example 4: Sign Out (Others Scope) ===")
	// Sign out from all other sessions except this one
	err = client.Auth.SignOut(&auth.SignOutOptions{
		Scope: "others",
	})
	if err != nil {
		log.Printf("Sign out error: %v\n", err)
	} else {
		fmt.Println("✓ Signed out from all other sessions")
		fmt.Println("  (Current session still active)")
	}

	// Example 5: Default sign out (global)
	fmt.Println("\n=== Example 5: Default Sign Out ===")
	err = client.Auth.SignOut(nil) // nil defaults to global scope
	if err != nil {
		log.Printf("Sign out error: %v\n", err)
	} else {
		fmt.Println("✓ Signed out (default global scope)")
	}

	// Example 6: Verify token hash from email link
	fmt.Println("\n=== Example 6: Verify Token Hash ===")
	// This would typically come from an email verification link
	tokenHashParams := &auth.VerifyTokenHashParams{
		TokenHash: "abc123def456", // From email link
		Type:      "signup",       // or "invite", "magiclink", "recovery", "email_change", "email"
	}

	verifyResp, err := client.Auth.VerifyTokenHash(tokenHashParams)
	if err != nil {
		log.Printf("Token hash verification error: %v\n", err)
	} else {
		fmt.Println("✓ Token hash verified")
		if verifyResp.User != nil {
			fmt.Printf("  User: %s\n", verifyResp.User.Email)
		}
	}

	// Example 7: Weak password detection
	fmt.Println("\n=== Example 7: Weak Password Detection ===")
	fmt.Println("Note: Weak password detection is automatically included in sign-up responses")
	fmt.Println("when the password doesn't meet security requirements.")
	fmt.Println()
	fmt.Println("Example response structure:")
	fmt.Println("  {")
	fmt.Println("    \"weak_password\": {")
	fmt.Println("      \"reasons\": [\"length\", \"characters\"],")
	fmt.Println("      \"message\": \"Password is too weak\"")
	fmt.Println("    }")
	fmt.Println("  }")

	fmt.Println("\n=== Enhanced Session Management Examples Complete ===")
}
