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

	// Example 1: Sign in with password
	fmt.Println("=== Sign In ===")
	authResp, err := client.Auth.SignInWithPassword("user@example.com", "password123")
	if err != nil {
		log.Fatalf("Sign in error: %v\n", err)
	}
	fmt.Printf("Signed in: %s\n", authResp.User.Email)

	// Example 2: Enroll TOTP Factor
	fmt.Println("\n=== Enroll TOTP Factor ===")
	enrollParams := auth.MFAEnrollTOTPParams{
		FactorType:   auth.FactorTypeTOTP,
		FriendlyName: "My Authenticator App",
		Issuer:       "MyApp",
	}

	enrollResp, err := client.Auth.MFA.Enroll(enrollParams)
	if err != nil {
		log.Fatalf("Enroll error: %v\n", err)
	}

	totpResp, ok := enrollResp.(*auth.AuthMFAEnrollTOTPResponse)
	if !ok {
		log.Fatal("Unexpected enrollment response type")
	}

	fmt.Printf("Factor ID: %s\n", totpResp.ID)
	fmt.Printf("TOTP Secret: %s\n", totpResp.TOTP.Secret)
	fmt.Printf("TOTP URI: %s\n", totpResp.TOTP.URI)
	fmt.Println("Scan this QR code with your authenticator app:")
	fmt.Printf("QR Code: %s\n", totpResp.TOTP.QRCode)

	// Example 3: Verify TOTP Factor
	fmt.Println("\n=== Verify TOTP Factor ===")
	fmt.Print("Enter the 6-digit code from your authenticator app: ")
	var code string
	fmt.Scanln(&code)

	// Create a challenge
	challengeParams := auth.MFAChallengeTOTPParams{
		FactorID: totpResp.ID,
	}

	challengeResp, err := client.Auth.MFA.Challenge(challengeParams)
	if err != nil {
		log.Fatalf("Challenge error: %v\n", err)
	}

	totpChallengeResp, ok := challengeResp.(*auth.AuthMFAChallengeTOTPResponse)
	if !ok {
		log.Fatal("Unexpected challenge response type")
	}

	// Verify the code
	verifyParams := auth.MFAVerifyTOTPParams{
		FactorID:    totpResp.ID,
		ChallengeID: totpChallengeResp.ID,
		Code:        code,
	}

	verifyResp, err := client.Auth.MFA.Verify(verifyParams)
	if err != nil {
		log.Fatalf("Verify error: %v\n", err)
	}

	fmt.Printf("MFA verified! New access token: %s...\n", verifyResp.AccessToken[:20])

	// Example 4: Get Authenticator Assurance Level
	fmt.Println("\n=== Get Authenticator Assurance Level ===")
	aalResp, err := client.Auth.MFA.GetAuthenticatorAssuranceLevel()
	if err != nil {
		log.Fatalf("Get AAL error: %v\n", err)
	}

	if aalResp.CurrentLevel != nil {
		fmt.Printf("Current AAL: %s\n", *aalResp.CurrentLevel)
	}
	if aalResp.NextLevel != nil {
		fmt.Printf("Next AAL: %s\n", *aalResp.NextLevel)
	}
	fmt.Printf("Authentication methods: %d\n", len(aalResp.CurrentAuthenticationMethods))

	// Example 5: List MFA Factors
	fmt.Println("\n=== List MFA Factors ===")
	listResp, err := client.Auth.MFA.ListFactors()
	if err != nil {
		log.Fatalf("List factors error: %v\n", err)
	}

	fmt.Printf("Total factors: %d\n", len(listResp.All))
	fmt.Printf("TOTP factors: %d\n", len(listResp.TOTP))
	fmt.Printf("Phone factors: %d\n", len(listResp.Phone))
	fmt.Printf("WebAuthn factors: %d\n", len(listResp.WebAuthn))

	for _, factor := range listResp.All {
		fmt.Printf("  - %s (%s): %s\n", factor.FriendlyName, factor.FactorType, factor.Status)
	}

	// Example 6: Challenge and Verify (Combined)
	fmt.Println("\n=== Challenge and Verify (Combined) ===")
	fmt.Print("Enter a new 6-digit code: ")
	fmt.Scanln(&code)

	combinedParams := auth.MFAChallengeAndVerifyParams{
		FactorID: totpResp.ID,
		Code:     code,
	}

	combinedResp, err := client.Auth.MFA.ChallengeAndVerify(combinedParams)
	if err != nil {
		log.Fatalf("Challenge and verify error: %v\n", err)
	}

	fmt.Printf("MFA verified! Access token: %s...\n", combinedResp.AccessToken[:20])

	// Example 7: Unenroll Factor (optional - uncomment to test)
	/*
		fmt.Println("\n=== Unenroll Factor ===")
		unenrollParams := auth.MFAUnenrollParams{
			FactorID: totpResp.ID,
		}

		unenrollResp, err := client.Auth.MFA.Unenroll(unenrollParams)
		if err != nil {
			log.Fatalf("Unenroll error: %v\n", err)
		}

		fmt.Printf("Factor unenrolled: %s\n", unenrollResp.ID)
	*/

	fmt.Println("\n=== MFA Example Complete ===")
}
