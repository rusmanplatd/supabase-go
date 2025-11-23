package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// SignInWithEthereum signs in a user using Ethereum wallet authentication
// This is a standalone function that can be called directly or via client.Web3.SignInWithEthereum()
func SignInWithEthereum(client *Client, credentials *EthereumWeb3Credentials) (*AuthResponse, error) {
	// Get wallet address
	var address string
	var err error

	if credentials.Wallet != nil {
		accounts, err := credentials.Wallet.GetAccounts()
		if err != nil {
			return nil, fmt.Errorf("failed to get wallet accounts: %w", err)
		}
		if len(accounts) == 0 {
			return nil, fmt.Errorf("no accounts found in wallet")
		}
		address = accounts[0]
	} else {
		return nil, fmt.Errorf("wallet is required for automatic signing")
	}

	// Create SIWE message
	siweMsg := client.createSiweMessage(address, credentials.Statement, credentials.Options)
	message := siweMsg.ToMessage()

	// Sign the message
	var signature string
	if credentials.Wallet != nil {
		signature, err = credentials.Wallet.SignMessage(message)
		if err != nil {
			return nil, fmt.Errorf("failed to sign message: %w", err)
		}
	}

	// Send to Supabase
	return client.signInWithEthereumMessage(EthereumWeb3MessageCredentials{
		Message:   message,
		Signature: signature,
		Options:   credentials.Options,
	})
}

// SignInWithEthereumMessage handles Ethereum sign-in with pre-signed message
func SignInWithEthereumMessage(client *Client, credentials *EthereumWeb3MessageCredentials) (*AuthResponse, error) {
	payload := map[string]interface{}{
		"chain":     "ethereum",
		"message":   credentials.Message,
		"signature": credentials.Signature,
	}

	if credentials.Options != nil && credentials.Options.CaptchaToken != "" {
		payload["gotrue_meta_security"] = map[string]string{
			"captcha_token": credentials.Options.CaptchaToken,
		}
	}

	resp, err := client.request("POST", "/token?grant_type=web3", payload)
	if err != nil {
		return nil, err
	}

	var authResp AuthResponse
	if err := json.Unmarshal(resp, &authResp); err != nil {
		return nil, err
	}

	if authResp.Session != nil {
		client.saveSession(authResp.Session)
		client.notifyAuthChange(SignedIn, authResp.Session)
	}

	return &authResp, nil
}

// signInWithEthereumMessage handles Ethereum sign-in with pre-signed message
func (c *Client) signInWithEthereumMessage(credentials EthereumWeb3MessageCredentials) (*AuthResponse, error) {
	payload := map[string]interface{}{
		"chain":     "ethereum",
		"message":   credentials.Message,
		"signature": credentials.Signature,
	}

	if credentials.Options != nil && credentials.Options.CaptchaToken != "" {
		payload["gotrue_meta_security"] = map[string]string{
			"captcha_token": credentials.Options.CaptchaToken,
		}
	}

	resp, err := c.request("POST", "/token?grant_type=web3", payload)
	if err != nil {
		return nil, err
	}

	var authResp AuthResponse
	if err := json.Unmarshal(resp, &authResp); err != nil {
		return nil, err
	}

	if authResp.Session != nil {
		c.saveSession(authResp.Session)
		c.notifyAuthChange(SignedIn, authResp.Session)
	}

	return &authResp, nil
}

// SignInWithSolana signs in a user using Solana wallet authentication
// This is a standalone function that can be called directly or via client.Web3.SignInWithSolana()
func SignInWithSolana(client *Client, credentials *SolanaWeb3Credentials) (*AuthResponse, error) {
	// Get wallet public key
	var publicKey string
	var err error

	if credentials.Wallet != nil {
		publicKey, err = credentials.Wallet.GetPublicKey()
		if err != nil {
			return nil, fmt.Errorf("failed to get wallet public key: %w", err)
		}
	} else {
		return nil, fmt.Errorf("wallet is required for automatic signing")
	}

	// Create SIWS message
	siwsMsg := client.createSiwsMessage(publicKey, credentials.Statement, credentials.Options)
	message := siwsMsg.ToMessage()

	// Sign the message
	var signature []byte
	if credentials.Wallet != nil {
		signature, err = credentials.Wallet.SignMessage([]byte(message))
		if err != nil {
			return nil, fmt.Errorf("failed to sign message: %w", err)
		}
	}

	// Send to Supabase
	return client.signInWithSolanaMessage(SolanaWeb3MessageCredentials{
		Message:   message,
		Signature: signature,
		Options:   credentials.Options,
	})
}

// SignInWithSolanaMessage handles Solana sign-in with pre-signed message
func SignInWithSolanaMessage(client *Client, credentials *SolanaWeb3MessageCredentials) (*AuthResponse, error) {
	payload := map[string]interface{}{
		"chain":     "solana",
		"message":   credentials.Message,
		"signature": hex.EncodeToString(credentials.Signature),
	}

	if credentials.Options != nil && credentials.Options.CaptchaToken != "" {
		payload["gotrue_meta_security"] = map[string]string{
			"captcha_token": credentials.Options.CaptchaToken,
		}
	}

	resp, err := client.request("POST", "/token?grant_type=web3", payload)
	if err != nil {
		return nil, err
	}

	var authResp AuthResponse
	if err := json.Unmarshal(resp, &authResp); err != nil {
		return nil, err
	}

	if authResp.Session != nil {
		client.saveSession(authResp.Session)
		client.notifyAuthChange(SignedIn, authResp.Session)
	}

	return &authResp, nil
}

// signInWithSolanaMessage handles Solana sign-in with pre-signed message
func (c *Client) signInWithSolanaMessage(credentials SolanaWeb3MessageCredentials) (*AuthResponse, error) {
	payload := map[string]interface{}{
		"chain":     "solana",
		"message":   credentials.Message,
		"signature": hex.EncodeToString(credentials.Signature),
	}

	if credentials.Options != nil && credentials.Options.CaptchaToken != "" {
		payload["gotrue_meta_security"] = map[string]string{
			"captcha_token": credentials.Options.CaptchaToken,
		}
	}

	resp, err := c.request("POST", "/token?grant_type=web3", payload)
	if err != nil {
		return nil, err
	}

	var authResp AuthResponse
	if err := json.Unmarshal(resp, &authResp); err != nil {
		return nil, err
	}

	if authResp.Session != nil {
		c.saveSession(authResp.Session)
		c.notifyAuthChange(SignedIn, authResp.Session)
	}

	return &authResp, nil
}

// Helper functions

// createSiweMessage creates a Sign-In with Ethereum message
func (c *Client) createSiweMessage(address, statement string, options *EthereumSignInOptions) *SiweMessage {
	msg := &SiweMessage{
		Domain:    c.getDomain(options),
		Address:   address,
		Statement: statement,
		URI:       c.getURI(options),
		Version:   "1",
		ChainID:   c.getChainID(options),
		Nonce:     c.generateNonce(),
		IssuedAt:  time.Now().UTC().Format(time.RFC3339),
	}

	if options != nil {
		if options.ExpirationTime != "" {
			msg.ExpirationTime = options.ExpirationTime
		}
		if options.NotBefore != "" {
			msg.NotBefore = options.NotBefore
		}
		if options.RequestID != "" {
			msg.RequestID = options.RequestID
		}
		if len(options.Resources) > 0 {
			msg.Resources = options.Resources
		}
		if options.Nonce != "" {
			msg.Nonce = options.Nonce
		}
	}

	return msg
}

// createSiwsMessage creates a Sign-In with Solana message
func (c *Client) createSiwsMessage(address, statement string, options *SolanaSignInOptions) *SiwsMessage {
	msg := &SiwsMessage{
		Domain:    c.getDomainSolana(options),
		Address:   address,
		Statement: statement,
		URI:       c.getURISolana(options),
		Version:   "1",
		ChainID:   c.getChainIDSolana(options),
		Nonce:     c.generateNonce(),
		IssuedAt:  time.Now().UTC().Format(time.RFC3339),
	}

	if options != nil {
		if len(options.Resources) > 0 {
			msg.Resources = options.Resources
		}
		if options.Nonce != "" {
			msg.Nonce = options.Nonce
		}
		if options.Statement != "" {
			msg.Statement = options.Statement
		}
	}

	return msg
}

// getDomain returns the domain for SIWE message
func (c *Client) getDomain(options *EthereumSignInOptions) string {
	if options != nil && options.Domain != "" {
		return options.Domain
	}
	// Extract domain from URL
	return "localhost" // Default, should be overridden
}

// getURI returns the URI for SIWE message
func (c *Client) getURI(options *EthereumSignInOptions) string {
	if options != nil && options.URI != "" {
		return options.URI
	}
	if options != nil && options.URL != "" {
		return options.URL
	}
	return c.url
}

// getChainID returns the chain ID for Ethereum
func (c *Client) getChainID(options *EthereumSignInOptions) int {
	if options != nil && options.ChainID != 0 {
		return options.ChainID
	}
	return 1 // Mainnet default
}

// getDomainSolana returns the domain for SIWS message
func (c *Client) getDomainSolana(options *SolanaSignInOptions) string {
	if options != nil && options.Domain != "" {
		return options.Domain
	}
	return "localhost" // Default, should be overridden
}

// getURISolana returns the URI for SIWS message
func (c *Client) getURISolana(options *SolanaSignInOptions) string {
	if options != nil && options.URI != "" {
		return options.URI
	}
	if options != nil && options.URL != "" {
		return options.URL
	}
	return c.url
}

// getChainIDSolana returns the chain ID for Solana
func (c *Client) getChainIDSolana(options *SolanaSignInOptions) string {
	if options != nil && options.ChainID != "" {
		return options.ChainID
	}
	return "mainnet-beta" // Default
}

// generateNonce generates a random nonce for Web3 messages
func (c *Client) generateNonce() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// Constants for Web3
const (
	Web3TokenEndpoint = "/token?grant_type=web3"
)

// Web3 utilities and helpers

// RecoverAddressFromSignature recovers an Ethereum address from a signature and message
func RecoverAddressFromSignature(signature, message string) (string, error) {
	// This is a placeholder - in a real implementation you would:
	// 1. Hash the message with eth_signMessage format
	// 2. Recover the public key from the signature
	// 3. Derive the address from the public key

	// For demonstration, we'll return a mock address
	if strings.HasPrefix(signature, "0x") {
		return "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb", nil
	}

	return "", fmt.Errorf("invalid signature format")
}

// ValidateEthereumSignature validates an Ethereum signature against a message and address
func ValidateEthereumSignature(signature, message, address string) bool {
	recoveredAddr, err := RecoverAddressFromSignature(signature, message)
	if err != nil {
		return false
	}

	// Normalize addresses to lowercase for comparison
	return strings.ToLower(recoveredAddr) == strings.ToLower(address)
}

// ValidateSolanaSignature validates a Solana signature against a message and public key
func ValidateSolanaSignature(signature []byte, message []byte, publicKey string) bool {
	// This is a placeholder - in a real implementation you would:
	// 1. Verify the Ed25519 signature with the public key
	// 2. For demonstration, we'll return true for mock signatures

	return len(signature) == 64 // Basic length check for Ed25519 signatures
}

// GenerateNonceWithTimestamp generates a nonce with timestamp for additional security
func GenerateNonceWithTimestamp() string {
	timestamp := time.Now().UnixNano()
	hash := sha256.Sum256([]byte(fmt.Sprintf("%d", timestamp)))
	return hex.EncodeToString(hash[:])[:16]
}

// Web3 credential validation

// ValidateEthereumCredentials validates Ethereum Web3 credentials
func ValidateEthereumCredentials(credentials *EthereumWeb3Credentials) error {
	if credentials == nil {
		return NewAuthInvalidCredentialsError("credentials cannot be nil")
	}

	// Check if wallet is provided for automatic signing
	if credentials.Wallet == nil {
		return NewAuthInvalidCredentialsError("wallet interface is required for automatic signing")
	}

	// Validate chain ID if provided
	if credentials.Options != nil && credentials.Options.ChainID != 0 {
		if credentials.Options.ChainID < 0 {
			return NewAuthInvalidCredentialsError("invalid chain ID")
		}
	}

	return nil
}

// ValidateSolanaCredentials validates Solana Web3 credentials
func ValidateSolanaCredentials(credentials *SolanaWeb3Credentials) error {
	if credentials == nil {
		return NewAuthInvalidCredentialsError("credentials cannot be nil")
	}

	// Check if wallet is provided for automatic signing
	if credentials.Wallet == nil {
		return NewAuthInvalidCredentialsError("wallet interface is required for automatic signing")
	}

	// Validate chain ID if provided
	if credentials.Options != nil && credentials.Options.ChainID != "" {
		validChains := []string{"mainnet-beta", "devnet", "testnet"}
		valid := false
		for _, chain := range validChains {
			if credentials.Options.ChainID == chain {
				valid = true
				break
			}
		}
		if !valid {
			return NewAuthInvalidCredentialsError("invalid Solana chain ID")
		}
	}

	return nil
}

// Web3 API methods

// Web3AuthOptions provides options for Web3 authentication
type Web3AuthOptions struct {
	// Security options
	ValidateSignature  bool // Validate signatures locally before sending
	StrictAddressCheck bool // Strict address format validation
	RequireChainID     bool // Require chain ID in options

	// Message options
	MessageTTL       int64  // Message time-to-live in seconds (default: 300)
	IncludeTimestamp bool   // Include timestamp in nonce
	CustomNonce      string // Custom nonce instead of generated

	// Retry options
	MaxRetries int   // Maximum retry attempts for Web3 operations
	RetryDelay int64 // Delay between retries in milliseconds
}

// DefaultWeb3AuthOptions returns sensible defaults for Web3 authentication
func DefaultWeb3AuthOptions() *Web3AuthOptions {
	return &Web3AuthOptions{
		ValidateSignature:  true,
		StrictAddressCheck: true,
		RequireChainID:     true,
		MessageTTL:         300, // 5 minutes
		IncludeTimestamp:   true,
		MaxRetries:         3,
		RetryDelay:         1000, // 1 second
	}
}

// CreateSIWEMessage creates a SIWE message with additional validation
func CreateSIWEMessage(domain, address, statement, uri string, chainID int, options *EthereumSignInOptions) (*SiweMessage, error) {
	// Validate address format (more flexible validation)
	if len(address) < 20 || !strings.HasPrefix(strings.ToLower(address), "0x") {
		return nil, NewAuthInvalidCredentialsError("invalid Ethereum address format")
	}

	// Create message
	msg := &SiweMessage{
		Domain:    domain,
		Address:   address,
		Statement: statement,
		URI:       uri,
		Version:   "1",
		ChainID:   chainID,
		Nonce:     GenerateNonceWithTimestamp(),
		IssuedAt:  time.Now().UTC().Format(time.RFC3339),
	}

	// Apply options if provided
	if options != nil {
		if options.ExpirationTime != "" {
			msg.ExpirationTime = options.ExpirationTime
		}
		if options.NotBefore != "" {
			msg.NotBefore = options.NotBefore
		}
		if options.RequestID != "" {
			msg.RequestID = options.RequestID
		}
		if len(options.Resources) > 0 {
			msg.Resources = options.Resources
		}
		if options.Nonce != "" {
			msg.Nonce = options.Nonce
		}
	}

	return msg, nil
}

// CreateSIWSMessage creates a SIWS message with additional validation
func CreateSIWSMessage(domain, address, statement, uri, chainID string, options *SolanaSignInOptions) (*SiwsMessage, error) {
	// Basic validation for Solana address (base58 encoded)
	if len(address) < 32 || len(address) > 44 {
		return nil, NewAuthInvalidCredentialsError("invalid Solana address format")
	}

	// Create message
	msg := &SiwsMessage{
		Domain:    domain,
		Address:   address,
		Statement: statement,
		URI:       uri,
		Version:   "1",
		ChainID:   chainID,
		Nonce:     GenerateNonceWithTimestamp(),
		IssuedAt:  time.Now().UTC().Format(time.RFC3339),
	}

	// Apply options if provided
	if options != nil {
		if len(options.Resources) > 0 {
			msg.Resources = options.Resources
		}
		if options.Nonce != "" {
			msg.Nonce = options.Nonce
		}
		if options.Statement != "" {
			msg.Statement = options.Statement
		}
	}

	return msg, nil
}

// Web3ChainInfo provides information about supported blockchain networks
type Web3ChainInfo struct {
	Name     string `json:"name"`
	ChainID  string `json:"chain_id"`
	Currency string `json:"currency"`
	Type     string `json:"type"` // "ethereum" or "solana"
}

// GetSupportedChains returns a list of supported blockchain networks
func GetSupportedChains() []Web3ChainInfo {
	return []Web3ChainInfo{
		// Ethereum chains
		{Name: "Ethereum Mainnet", ChainID: "1", Currency: "ETH", Type: "ethereum"},
		{Name: "Goerli Testnet", ChainID: "5", Currency: "ETH", Type: "ethereum"},
		{Name: "Sepolia Testnet", ChainID: "11155111", Currency: "ETH", Type: "ethereum"},
		{Name: "Polygon Mainnet", ChainID: "137", Currency: "MATIC", Type: "ethereum"},
		{Name: "Arbitrum One", ChainID: "42161", Currency: "ETH", Type: "ethereum"},

		// Solana chains
		{Name: "Solana Mainnet", ChainID: "mainnet-beta", Currency: "SOL", Type: "solana"},
		{Name: "Solana Devnet", ChainID: "devnet", Currency: "SOL", Type: "solana"},
		{Name: "Solana Testnet", ChainID: "testnet", Currency: "SOL", Type: "solana"},
	}
}

// ValidateChain validates if a chain ID is supported
func ValidateChain(chainType, chainID string) bool {
	chains := GetSupportedChains()
	for _, chain := range chains {
		if chain.Type == chainType && chain.ChainID == chainID {
			return true
		}
	}
	return false
}

// IsWeb3Connected checks if Web3 wallet is connected
func IsWeb3Connected(wallet interface{}) bool {
	switch w := wallet.(type) {
	case EthereumWallet:
		accounts, err := w.GetAccounts()
		return err == nil && len(accounts) > 0
	case SolanaWallet:
		pubKey, err := w.GetPublicKey()
		return err == nil && pubKey != ""
	default:
		return false
	}
}
