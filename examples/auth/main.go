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

	// Example 1: Sign up a new user
	fmt.Println("=== Sign Up ===")
	authResp, err := client.Auth.SignUp("user@example.com", "password123", nil)
	if err != nil {
		log.Printf("Sign up error: %v\n", err)
	} else {
		fmt.Printf("User created: %s\n", authResp.User.Email)
	}

	// Example 2: Sign in with password
	fmt.Println("\n=== Sign In ===")
	authPasswordResp, err := client.Auth.SignInWithPassword("user@example.com", "password123")
	if err != nil {
		log.Printf("Sign in error: %v\n", err)
	} else {
		fmt.Printf("Signed in: %s\n", authPasswordResp.User.Email)
		fmt.Printf("Access token: %s...\n", authPasswordResp.Session.AccessToken[:20])
		if authPasswordResp.WeakPassword != nil {
			fmt.Printf("⚠️  Weak password detected: %s\n", authPasswordResp.WeakPassword.Message)
		}
	}

	// Example 3: Get current session
	fmt.Println("\n=== Get Session ===")
	session, err := client.Auth.GetSession()
	if err != nil {
		log.Printf("Get session error: %v\n", err)
	} else {
		fmt.Printf("Current user: %s\n", session.User.Email)
	}

	// Example 4: Update user metadata
	fmt.Println("\n=== Update User ===")
	userResp, err := client.Auth.UpdateUser(&auth.UserAttributes{
		Data: map[string]interface{}{
			"display_name": "John Doe",
			"avatar_url":   "https://example.com/avatar.jpg",
		},
	})
	if err != nil {
		log.Printf("Update user error: %v\n", err)
	} else {
		fmt.Printf("User updated: %+v\n", userResp.User.UserMetadata)
	}

	// Example 5: OAuth sign in (returns URL to redirect to)
	fmt.Println("\n=== OAuth Sign In ===")
	oauthResp, err := client.Auth.SignInWithOAuth("google", &auth.OAuthOptions{
		RedirectTo: "https://your-app.com/auth/callback",
	})
	if err != nil {
		log.Printf("OAuth error: %v\n", err)
	} else {
		fmt.Printf("OAuth URL: %s\n", oauthResp.URL)
	}

	// Example 6: Listen to auth state changes
	fmt.Println("\n=== Auth State Changes ===")
	subscription := client.Auth.OnAuthStateChange(func(event auth.AuthChangeEvent, session *auth.Session) {
		fmt.Printf("Auth event: %s\n", event)
		if session != nil {
			fmt.Printf("User: %s\n", session.User.Email)
		}
	})
	defer subscription.Unsubscribe()

	// Example 7: Sign out
	fmt.Println("\n=== Sign Out ===")
	if err := client.Auth.SignOut(nil); err != nil {
		log.Fatalf("Sign out error: %v\n", err)
	}
	fmt.Println("Signed out successfully")
}
