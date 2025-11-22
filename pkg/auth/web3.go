package auth

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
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
