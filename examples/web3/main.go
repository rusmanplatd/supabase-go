package main

import (
	"fmt"
	"log"

	supabase "github.com/rusmanplatd/supabase-go"
	"github.com/rusmanplatd/supabase-go/pkg/auth"
)

// MockEthereumWallet is a mock implementation for demonstration
type MockEthereumWallet struct {
	address string
}

func (w *MockEthereumWallet) GetAccounts() ([]string, error) {
	return []string{w.address}, nil
}

func (w *MockEthereumWallet) SignMessage(message string) (string, error) {
	// In a real implementation, this would sign the message with the wallet's private key
	// This is just a mock signature for demonstration
	return "0x1234567890abcdef...", nil
}

func (w *MockEthereumWallet) Request(method string, params []interface{}) (interface{}, error) {
	return nil, nil
}

// MockSolanaWallet is a mock implementation for demonstration
type MockSolanaWallet struct {
	publicKey string
}

func (w *MockSolanaWallet) GetPublicKey() (string, error) {
	return w.publicKey, nil
}

func (w *MockSolanaWallet) SignMessage(message []byte) ([]byte, error) {
	// In a real implementation, this would sign the message with the wallet's private key
	// This is just a mock signature for demonstration
	return []byte{0x12, 0x34, 0x56, 0x78}, nil
}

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

	fmt.Println("=== Web3 Authentication Examples ===\n")

	// Example 1: Sign in with Ethereum (automatic signing)
	fmt.Println("=== Example 1: Ethereum Sign-In (Automatic) ===")

	ethereumWallet := &MockEthereumWallet{
		address: "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
	}

	ethCredentials := auth.EthereumWeb3Credentials{
		Chain:     "ethereum",
		Wallet:    ethereumWallet,
		Statement: "Sign in to MyApp with your Ethereum wallet",
		Options: &auth.EthereumSignInOptions{
			Domain:  "myapp.com",
			URI:     "https://myapp.com",
			ChainID: 1, // Ethereum mainnet
		},
	}

	authResp, err := client.Auth.SignInWithWeb3(ethCredentials)
	if err != nil {
		log.Printf("Ethereum sign-in error: %v\n", err)
	} else {
		fmt.Printf("✓ Signed in with Ethereum\n")
		fmt.Printf("  User ID: %s\n", authResp.User.ID)
		fmt.Printf("  Access Token: %s...\n", authResp.Session.AccessToken[:20])
	}

	// Example 2: Sign in with Ethereum (pre-signed message)
	fmt.Println("\n=== Example 2: Ethereum Sign-In (Pre-signed) ===")

	// Create SIWE message manually
	siweMsg := &auth.SiweMessage{
		Domain:    "myapp.com",
		Address:   "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
		Statement: "Sign in to MyApp",
		URI:       "https://myapp.com",
		Version:   "1",
		ChainID:   1,
		Nonce:     "abc123def456",
		IssuedAt:  "2024-01-01T00:00:00Z",
	}

	message := siweMsg.ToMessage()
	fmt.Println("SIWE Message:")
	fmt.Println(message)

	// In a real app, the user would sign this message with their wallet
	signature := "0x1234567890abcdef..." // Mock signature

	ethMessageCredentials := auth.EthereumWeb3MessageCredentials{
		Chain:     "ethereum",
		Message:   message,
		Signature: signature,
		Options: &auth.EthereumSignInOptions{
			CaptchaToken: "optional-captcha-token",
		},
	}

	authResp, err = client.Auth.SignInWithWeb3(ethMessageCredentials)
	if err != nil {
		log.Printf("Ethereum message sign-in error: %v\n", err)
	} else {
		fmt.Printf("\n✓ Signed in with pre-signed Ethereum message\n")
	}

	// Example 3: Sign in with Solana (automatic signing)
	fmt.Println("\n=== Example 3: Solana Sign-In (Automatic) ===")

	solanaWallet := &MockSolanaWallet{
		publicKey: "7EqQdEULxWcraVx3mXKFjc84LhCkMGZCkRuDpvcMwJeK",
	}

	solCredentials := auth.SolanaWeb3Credentials{
		Chain:     "solana",
		Wallet:    solanaWallet,
		Statement: "Sign in to MyApp with your Solana wallet",
		Options: &auth.SolanaSignInOptions{
			Domain:  "myapp.com",
			URI:     "https://myapp.com",
			ChainID: "mainnet-beta",
		},
	}

	authResp, err = client.Auth.SignInWithWeb3(solCredentials)
	if err != nil {
		log.Printf("Solana sign-in error: %v\n", err)
	} else {
		fmt.Printf("✓ Signed in with Solana\n")
		fmt.Printf("  User ID: %s\n", authResp.User.ID)
		fmt.Printf("  Access Token: %s...\n", authResp.Session.AccessToken[:20])
	}

	// Example 4: Sign in with Solana (pre-signed message)
	fmt.Println("\n=== Example 4: Solana Sign-In (Pre-signed) ===")

	// Create SIWS message manually
	siwsMsg := &auth.SiwsMessage{
		Domain:    "myapp.com",
		Address:   "7EqQdEULxWcraVx3mXKFjc84LhCkMGZCkRuDpvcMwJeK",
		Statement: "Sign in to MyApp",
		URI:       "https://myapp.com",
		Version:   "1",
		ChainID:   "mainnet-beta",
		Nonce:     "xyz789uvw012",
		IssuedAt:  "2024-01-01T00:00:00Z",
	}

	solanaMessage := siwsMsg.ToMessage()
	fmt.Println("SIWS Message:")
	fmt.Println(solanaMessage)

	// In a real app, the user would sign this message with their wallet
	solanaSignature := []byte{0x12, 0x34, 0x56, 0x78} // Mock signature

	solMessageCredentials := auth.SolanaWeb3MessageCredentials{
		Chain:     "solana",
		Message:   solanaMessage,
		Signature: solanaSignature,
		Options: &auth.SolanaSignInOptions{
			CaptchaToken: "optional-captcha-token",
		},
	}

	authResp, err = client.Auth.SignInWithWeb3(solMessageCredentials)
	if err != nil {
		log.Printf("Solana message sign-in error: %v\n", err)
	} else {
		fmt.Printf("\n✓ Signed in with pre-signed Solana message\n")
	}

	// Example 5: SIWE Message Format
	fmt.Println("\n=== Example 5: SIWE Message Format ===")

	exampleSiwe := &auth.SiweMessage{
		Domain:         "example.com",
		Address:        "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
		Statement:      "I accept the Terms of Service: https://example.com/tos",
		URI:            "https://example.com/login",
		Version:        "1",
		ChainID:        1,
		Nonce:          "32891756",
		IssuedAt:       "2024-01-01T00:00:00.000Z",
		ExpirationTime: "2024-01-01T01:00:00.000Z",
		Resources: []string{
			"https://example.com/my-web2-claim.json",
			"ipfs://bafybeiemxf5abjwjbikoz4mc3a3dla6ual3jsgpdr4cjr3oz3evfyavhwq/",
		},
	}

	fmt.Println(exampleSiwe.ToMessage())

	fmt.Println("\n=== Web3 Authentication Examples Complete ===")
	fmt.Println("\nNote: In a real application:")
	fmt.Println("  - Use actual wallet libraries (MetaMask, Phantom, etc.)")
	fmt.Println("  - Implement proper signature verification")
	fmt.Println("  - Handle wallet connection and user approval")
	fmt.Println("  - Store and manage nonces securely")
}
