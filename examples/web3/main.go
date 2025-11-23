package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/rusmanplatd/supabase-go"
	"github.com/rusmanplatd/supabase-go/pkg/auth"
)

// MockEthereumWallet with realistic behavior
type MockEthereumWallet struct {
	address   string
	chainID   int
	connected bool
}

func (w *MockEthereumWallet) Request(method string, params []interface{}) (interface{}, error) {
	switch method {
	case "eth_requestAccounts":
		if !w.connected {
			return nil, fmt.Errorf("wallet not connected")
		}
		return []string{w.address}, nil
	case "eth_chainId":
		return fmt.Sprintf("0x%x", w.chainID), nil
	default:
		return nil, fmt.Errorf("unsupported method: %s", method)
	}
}

func (w *MockEthereumWallet) GetAccounts() ([]string, error) {
	if !w.connected {
		return nil, fmt.Errorf("wallet not connected")
	}
	return []string{w.address}, nil
}

func (w *MockEthereumWallet) SignMessage(message string) (string, error) {
	if !w.connected {
		return "", fmt.Errorf("wallet not connected")
	}
	// Mock signature - in reality this would be a cryptographic signature
	return fmt.Sprintf("0x%x%s", w.chainID, "mock_signature"), nil
}

// MockSolanaWallet with realistic behavior
type MockSolanaWallet struct {
	publicKey string
	chainID   string
	connected bool
}

func (w *MockSolanaWallet) GetPublicKey() (string, error) {
	if !w.connected {
		return "", fmt.Errorf("wallet not connected")
	}
	return w.publicKey, nil
}

func (w *MockSolanaWallet) SignMessage(message []byte) ([]byte, error) {
	if !w.connected {
		return nil, fmt.Errorf("wallet not connected")
	}
	// Mock signature - in reality this would be an Ed25519 signature
	return append([]byte(w.chainID), []byte("mock_signature")...), nil
}

func main() {
	// Create Supabase client with enhanced options
	client, err := supabase.NewClient(
		"https://your-project.supabase.co",
		"your-anon-key",
		&supabase.ClientOptions{
			HTTPClient:       &http.Client{Timeout: 30 * time.Second},
			AutoRefreshToken: true,
			PersistSession:   true,
			Debug:            true,
		},
	)
	if err != nil {
		log.Fatalf("Failed to initialize Supabase client: %v", err)
	}

	fmt.Println("===  Web3 Authentication Examples ===\n")

	// Example 1:  Ethereum Sign-In with validation
	fmt.Println("=== Example 1:  Ethereum Sign-In ===")

	enhancedEthWallet := &MockEthereumWallet{
		address:   "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
		chainID:   1, // Ethereum mainnet
		connected: true,
	}

	ethCredentials := &auth.EthereumWeb3Credentials{
		Wallet:    enhancedEthWallet,
		Statement: "Sign in to MyApp with enhanced security",
		Options: &auth.EthereumSignInOptions{
			Domain:         "myapp.com",
			URI:            "https://myapp.com",
			ChainID:        1,
			ExpirationTime: time.Now().Add(5 * time.Minute).Format(time.RFC3339),
			Resources: []string{
				"https://api.myapp.com/user-profile",
				"ipfs://QmYwAPJzv5CZsnA625s3Xf2nemtYgPpHdWEz79ojWnPbdG",
			},
		},
	}

	// Validate credentials before signing in
	if err := auth.ValidateEthereumCredentials(ethCredentials); err != nil {
		log.Printf("Ethereum credentials validation failed: %v", err)
	} else {
		fmt.Printf("✅ Ethereum credentials validated successfully\n")
	}

	// Check if wallet is connected
	if auth.IsWeb3Connected(enhancedEthWallet) {
		fmt.Printf("✅ Ethereum wallet is connected\n")

		// Try signing in with enhanced options (will fail with network error but demonstrates the API)
		options := auth.DefaultWeb3AuthOptions()
		_, err := client.Auth.Web3.SignInWithEthereum(ethCredentials, options)
		if err != nil {
			log.Printf("Ethereum enhanced sign-in error (expected): %v\n", err)
		}
	}

	// Example 2:  Solana Sign-In with validation
	fmt.Println("\n=== Example 2:  Solana Sign-In ===")

	solWallet := &MockSolanaWallet{
		publicKey: "7EqQdEULxWcraVx3mXKFjc84LhCkMGZCkRuDpvcMwJeK",
		chainID:   "mainnet-beta",
		connected: true,
	}

	solCredentials := &auth.SolanaWeb3Credentials{
		Wallet:    solWallet,
		Statement: "Sign in to MyApp with enhanced Solana security",
		Options: &auth.SolanaSignInOptions{
			Domain:  "myapp.com",
			URI:     "https://myapp.com",
			ChainID: "mainnet-beta",
			Resources: []string{
				"https://api.myapp.com/user-data",
			},
		},
	}

	// Validate credentials before signing in
	if err := auth.ValidateSolanaCredentials(solCredentials); err != nil {
		log.Printf("Solana credentials validation failed: %v", err)
	} else {
		fmt.Printf("✅ Solana credentials validated successfully\n")
	}

	// Check if wallet is connected
	if auth.IsWeb3Connected(solWallet) {
		fmt.Printf("✅ Solana wallet is connected\n")

		// Try signing in with enhanced options (will fail with network error but demonstrates the API)
		options := auth.DefaultWeb3AuthOptions()
		_, err := client.Auth.Web3.SignInWithSolana(solCredentials, options)
		if err != nil {
			log.Printf("Solana enhanced sign-in error (expected): %v\n", err)
		}
	}

	// Example 3:  Message Creation
	fmt.Println("\n=== Example 3:  SIWE Message Creation ===")

	siweMessage, err := auth.CreateSIWEMessage(
		"myapp.com",
		"0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
		"Please sign this message to authenticate with MyApp",
		"https://myapp.com/auth",
		1, // Ethereum mainnet
		&auth.EthereumSignInOptions{
			ExpirationTime: time.Now().Add(10 * time.Minute).Format(time.RFC3339),
			NotBefore:      time.Now().Add(-1 * time.Minute).Format(time.RFC3339),
			RequestID:      "req-123456",
			Resources: []string{
				"https://api.myapp.com/permissions",
				"https://myapp.com/terms-of-service",
			},
		},
	)
	if err != nil {
		log.Printf("Failed to create SIWE message: %v", err)
	} else {
		fmt.Printf("✅  SIWE Message:\n%s\n", siweMessage.ToMessage())
	}

	// Example 4:  SIWS Message Creation
	fmt.Println("\n=== Example 4:  SIWS Message Creation ===")

	siwsMessage, err := auth.CreateSIWSMessage(
		"myapp.com",
		"7EqQdEULxWcraVx3mXKFjc84LhCkMGZCkRuDpvcMwJeK",
		"Please sign this message to authenticate with MyApp using Solana",
		"https://myapp.com/auth",
		"mainnet-beta",
		&auth.SolanaSignInOptions{
			Resources: []string{
				"https://api.myapp.com/solana-permissions",
			},
		},
	)
	if err != nil {
		log.Printf("Failed to create SIWS message: %v", err)
	} else {
		fmt.Printf("✅  SIWS Message:\n%s\n", siwsMessage.ToMessage())
	}

	// Example 5: Chain Validation
	fmt.Println("\n=== Example 5: Chain Validation ===")

	// Test supported chains
	chains := auth.GetSupportedChains()
	fmt.Printf("✅ Supported Chains (%d total):\n", len(chains))
	for _, chain := range chains {
		fmt.Printf("  - %s (%s): %s (%s)\n", chain.Name, chain.ChainID, chain.Currency, chain.Type)
	}

	// Test chain validation
	testChains := []struct {
		chainType string
		chainID   string
	}{
		{"ethereum", "1"},
		{"ethereum", "137"},
		{"solana", "mainnet-beta"},
		{"ethereum", "999"}, // Invalid
		{"solana", "invalid-chain"},
	}

	for _, test := range testChains {
		valid := auth.ValidateChain(test.chainType, test.chainID)
		status := "❌"
		if valid {
			status = "✅"
		}
		fmt.Printf("  %s %s (%s): %v\n", status, test.chainID, test.chainType, valid)
	}

	// Example 6: Signature Validation (Mock)
	fmt.Println("\n=== Example 6: Signature Validation ===")

	// Mock signature validation
	message := "localhost wants you to sign in with your Ethereum account:\n0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb\n\nPlease sign this message to authenticate"
	signature := "0x1234567890abcdef..."
	address := "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb"

	// Validate Ethereum signature
	isValid := auth.ValidateEthereumSignature(signature, message, address)
	fmt.Printf("✅ Ethereum signature validation: %v\n", isValid)

	// Recover address from signature
	recoveredAddr, err := auth.RecoverAddressFromSignature(signature, message)
	if err != nil {
		log.Printf("Failed to recover address: %v", err)
	} else {
		fmt.Printf("✅ Recovered address: %s\n", recoveredAddr)
		fmt.Printf("✅ Address match: %v\n", strings.ToLower(recoveredAddr) == strings.ToLower(address))
	}

	// Example 7: Nonce Generation
	fmt.Println("\n=== Example 7:  Nonce Generation ===")

	nonce1 := auth.GenerateNonceWithTimestamp()
	time.Sleep(1 * time.Millisecond) // Ensure different timestamps
	nonce2 := auth.GenerateNonceWithTimestamp()

	fmt.Printf("✅ Generated nonce 1: %s\n", nonce1)
	fmt.Printf("✅ Generated nonce 2: %s\n", nonce2)
	fmt.Printf("✅ Nonces are unique: %v\n", nonce1 != nonce2)

	// Example 8:  Web3 API Options
	fmt.Println("\n=== Example 8:  Web3 Authentication Options ===")

	defaultOptions := auth.DefaultWeb3AuthOptions()
	fmt.Printf("✅ Default Web3 Auth Options:\n")
	fmt.Printf("  - Validate Signature: %v\n", defaultOptions.ValidateSignature)
	fmt.Printf("  - Strict Address Check: %v\n", defaultOptions.StrictAddressCheck)
	fmt.Printf("  - Require Chain ID: %v\n", defaultOptions.RequireChainID)
	fmt.Printf("  - Message TTL: %d seconds\n", defaultOptions.MessageTTL)
	fmt.Printf("  - Include Timestamp: %v\n", defaultOptions.IncludeTimestamp)
	fmt.Printf("  - Max Retries: %d\n", defaultOptions.MaxRetries)
	fmt.Printf("  - Retry Delay: %d ms\n", defaultOptions.RetryDelay)

	// Example 9: Pre-signed Message Authentication
	fmt.Println("\n=== Example 9: Pre-signed Message Authentication ===")

	// Create and sign SIWE message
	siweMsg := &auth.SiweMessage{
		Domain:         "myapp.com",
		Address:        "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
		Statement:      "Sign in with pre-signed message",
		URI:            "https://myapp.com",
		Version:        "1",
		ChainID:        1,
		Nonce:          auth.GenerateNonceWithTimestamp(),
		IssuedAt:       time.Now().UTC().Format(time.RFC3339),
		ExpirationTime: time.Now().Add(5 * time.Minute).Format(time.RFC3339),
	}

	preSignedMessage := siweMsg.ToMessage()
	mockSignature := "0xabcdef1234567890..."

	ethMessageCredentials := &auth.EthereumWeb3MessageCredentials{
		Message:   preSignedMessage,
		Signature: mockSignature,
		Options: &auth.EthereumSignInOptions{
			CaptchaToken: "mock-captcha-token",
		},
	}

	fmt.Printf("✅ Created pre-signed SIWE message:\n%s\n", preSignedMessage)
	fmt.Printf("✅ Mock signature: %s\n", mockSignature)

	// Authenticate with pre-signed message (will fail with network error but demonstrates API)
	_, err = auth.SignInWithEthereumMessage(client.Auth, ethMessageCredentials)
	if err != nil {
		log.Printf("Pre-signed message authentication error (expected): %v\n", err)
	}

	fmt.Println("\n===  Web3 Authentication Examples Complete ===")
	fmt.Println("\n🚀 Key enhancements demonstrated:")
	fmt.Println("  ✅  credential validation")
	fmt.Println("  ✅ Chain support and validation")
	fmt.Println("  ✅ Mock signature verification")
	fmt.Println("  ✅ Advanced message creation")
	fmt.Println("  ✅ Nonce generation with timestamps")
	fmt.Println("  ✅ Pre-signed message authentication")
	fmt.Println("  ✅ Wallet connection status")
	fmt.Println("  ✅  error handling")
	fmt.Println("  ✅ Configurable authentication options")
}
