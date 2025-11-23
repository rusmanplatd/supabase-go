package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/rusmanplatd/supabase-go"
	"github.com/rusmanplatd/supabase-go/pkg/auth"
)

func main() {
	// Initialize the Supabase client with enhanced features
	client, err := supabase.NewClient(
		"https://your-project.supabase.co",
		"your-anon-key",
		&supabase.ClientOptions{
			HTTPClient: &http.Client{Timeout: 30 * time.Second},
			Headers: map[string]string{
				"X-Custom-Header": "WebAuthnExample",
			},
			AutoRefreshToken:   true,
			PersistSession:     true,
			DetectSessionInURL: true,
			StorageKey:         "supabase.auth.token",
			Debug:              true,
			FlowType:           "pkce", // Use string directly
		},
	)
	if err != nil {
		log.Fatalf("Failed to initialize Supabase client: %v", err)
	}

	// Sign in with password to get a session
	fmt.Println("Signing in with password...")
	authResp, err := client.Auth.SignInWithPassword("user@example.com", "your-password")
	if err != nil {
		log.Fatalf("Failed to sign in: %v", err)
	}

	if authResp.WeakPassword != nil {
		fmt.Printf("⚠️  Password is considered weak: %s\n", authResp.WeakPassword.Message)
		for _, reason := range authResp.WeakPassword.Reasons {
			fmt.Printf("   - Issue: %s\n", reason)
		}
	}

	fmt.Printf("✅ Successfully signed in as user %s\n", authResp.User.Email)

	// Example 1: Enroll a new passkey
	fmt.Println("\n🔐 Enrolling a new passkey...")
	enrollResp, err := client.Auth.MFA.EnrollPasskey(
		"My Laptop Passkey",
		"localhost",
		"user@example.com",
		"User Example",
	)
	if err != nil {
		log.Printf("Failed to enroll passkey: %v", err)
	} else {
		fmt.Printf("✅ Passkey enrollment started. Factor ID: %s\n", enrollResp.ID)
	}

	// Example 2: List MFA factors to see passkeys
	fmt.Println("\n📋 Listing MFA factors...")
	factorsResp, err := client.Auth.MFA.ListFactors()
	if err != nil {
		log.Printf("Failed to list factors: %v", err)
	} else {
		fmt.Printf("Found %d factors total:\n", len(factorsResp.All))
		fmt.Printf("- TOTP factors: %d\n", len(factorsResp.TOTP))
		fmt.Printf("- Phone factors: %d\n", len(factorsResp.Phone))
		fmt.Printf("- WebAuthn factors: %d\n", len(factorsResp.WebAuthn))
	}

	// Example 3: Create WebAuthn options for passkey creation
	fmt.Println("\n🛠️ Creating WebAuthn options for passkey...")
	challenge := "example-challenge-123"
	options, err := client.Auth.MFA.WebAuthn.CreateCredentialOptions(
		challenge,
		"localhost",
		"My App",
		"user123",
		"user@example.com",
		"User Display Name",
		true, // requireResidentKey (passkey)
	)
	if err != nil {
		log.Printf("Failed to create passkey options: %v", err)
	} else {
		fmt.Printf("✅ Created WebAuthn options for %s\n", options.RP.Name)
		fmt.Printf("   Challenge: %s\n", options.Challenge)
		fmt.Printf("   User: %s (%s)\n", options.User.Name, options.User.DisplayName)
		fmt.Printf("   Require Resident Key: %v\n", options.AuthenticatorSelection.RequireResidentKey)
	}

	// Example 4: Create WebAuthn options for passkey authentication
	fmt.Println("\n🔓 Creating WebAuthn options for passkey authentication...")
	allowedCreds := []string{"example-credential-id"}
	authOptions, err := client.Auth.MFA.WebAuthn.GetCredentialOptions(
		challenge,
		"localhost",
		allowedCreds,
		"required",
	)
	if err != nil {
		log.Printf("Failed to create passkey authentication options: %v", err)
	} else {
		fmt.Printf("✅ Created WebAuthn authentication options\n")
		fmt.Printf("   Challenge: %s\n", authOptions.Challenge)
		fmt.Printf("   Allowed Credentials: %d\n", len(authOptions.AllowCredentials))
		fmt.Printf("   User Verification: %s\n", authOptions.UserVerification)
	}

	// Example 5: Demonstrate WebAuthn client data parsing
	fmt.Println("\n📝 Demonstrating WebAuthn client data parsing...")
	clientDataJSON := `{
		"type": "webauthn.create",
		"challenge": "example-challenge-123",
		"origin": "https://localhost:3000",
		"crossOrigin": false
	}`

	clientData, err := client.Auth.MFA.WebAuthn.ParseClientDataJSON(auth.Base64URLString(clientDataJSON))
	if err != nil {
		log.Printf("Failed to parse client data: %v", err)
	} else {
		fmt.Printf("✅ Parsed client data: %+v\n", clientData)

		// Validate client data
		err = client.Auth.MFA.WebAuthn.ValidateClientData(
			clientData,
			"example-challenge-123",
			"https://localhost:3000",
			"localhost",
		)
		if err != nil {
			log.Printf("❌ Client data validation failed: %v", err)
		} else {
			fmt.Printf("✅ Client data validation passed\n")
		}
	}

	// Example 6: Check Authenticator Assurance Level (AAL)
	fmt.Println("\n🔒 Checking Authenticator Assurance Level...")
	aalResp, err := client.Auth.MFA.GetAuthenticatorAssuranceLevel()
	if err != nil {
		log.Printf("Failed to get AAL: %v", err)
	} else {
		if aalResp.CurrentLevel != nil {
			fmt.Printf("Current AAL: %s\n", *aalResp.CurrentLevel)
		}
		if aalResp.NextLevel != nil {
			fmt.Printf("Next AAL: %s\n", *aalResp.NextLevel)
		}
		fmt.Printf("Current authentication methods: %d\n", len(aalResp.CurrentAuthenticationMethods))
	}

	// Example 7: Demonstrate WebAuthn error handling
	fmt.Println("\n🚫 Demonstrating WebAuthn error handling...")
	invalidClientData := `{"invalid": "data"}`
	_, parseErr := client.Auth.MFA.WebAuthn.ParseClientDataJSON(auth.Base64URLString(invalidClientData))
	if parseErr != nil {
		if auth.IsWebAuthnError(parseErr) {
			fmt.Printf("✅ Successfully caught WebAuthn error: %v\n", parseErr)
		} else {
			fmt.Printf("❓ Non-WebAuthn error: %v\n", parseErr)
		}
	}

	fmt.Println("\n✅ WebAuthn passkey enhancement example completed successfully!")
}