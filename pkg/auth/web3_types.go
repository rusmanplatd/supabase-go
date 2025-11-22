package auth

import "fmt"

// Web3 authentication types for Ethereum and Solana wallet sign-in

// Web3Credentials contains credentials for Web3 authentication (Ethereum or Solana)
type Web3Credentials struct {
	Chain    string                   // "ethereum" or "solana"
	Ethereum *EthereumWeb3Credentials // Ethereum credentials (if Chain == "ethereum")
	Solana   *SolanaWeb3Credentials   // Solana credentials (if Chain == "solana")
}

// EthereumWeb3Credentials contains credentials for Ethereum wallet authentication
type EthereumWeb3Credentials struct {
	Wallet    EthereumWallet         // Wallet interface (optional, defaults to window.ethereum)
	Statement string                 // Optional statement for SIWE message
	Options   *EthereumSignInOptions // Additional options
}

// EthereumWeb3MessageCredentials contains pre-signed Ethereum message
type EthereumWeb3MessageCredentials struct {
	Message   string                 // SIWE message
	Signature string                 // Hex signature (0x...)
	Options   *EthereumSignInOptions // Additional options
}

// EthereumWallet represents an Ethereum wallet interface (EIP-1193)
type EthereumWallet interface {
	// Request makes an RPC request to the wallet
	Request(method string, params []interface{}) (interface{}, error)
	// GetAccounts returns the connected accounts
	GetAccounts() ([]string, error)
	// SignMessage signs a message with the wallet
	SignMessage(message string) (string, error)
}

// EthereumSignInOptions contains options for Ethereum sign-in
type EthereumSignInOptions struct {
	URL            string   // URL for the wallet interface
	CaptchaToken   string   // Captcha token
	Domain         string   // Domain for SIWE message
	URI            string   // URI for SIWE message
	ChainID        int      // Ethereum chain ID
	Nonce          string   // Nonce for SIWE message
	IssuedAt       string   // Issued at timestamp
	ExpirationTime string   // Expiration time
	NotBefore      string   // Not before time
	RequestID      string   // Request ID
	Resources      []string // Resources
}

// SolanaWeb3Credentials contains credentials for Solana wallet authentication
type SolanaWeb3Credentials struct {
	Chain     string               // Must be "solana"
	Wallet    SolanaWallet         // Wallet interface (optional, defaults to window.solana)
	Statement string               // Optional statement for SIWS message
	Options   *SolanaSignInOptions // Additional options
}

// SolanaWeb3MessageCredentials contains pre-signed Solana message
type SolanaWeb3MessageCredentials struct {
	Chain     string               // Must be "solana"
	Message   string               // SIWS message
	Signature []byte               // Ed25519 signature
	Options   *SolanaSignInOptions // Additional options
}

func (SolanaWeb3Credentials) isWeb3Credentials()        {}
func (SolanaWeb3MessageCredentials) isWeb3Credentials() {}

// SolanaWallet represents a Solana wallet interface
type SolanaWallet interface {
	// GetPublicKey returns the wallet's public key
	GetPublicKey() (string, error)
	// SignMessage signs a message with the wallet
	SignMessage(message []byte) ([]byte, error)
}

// SolanaSignInOptions contains options for Solana sign-in
type SolanaSignInOptions struct {
	URL          string   // URL for the wallet interface
	CaptchaToken string   // Captcha token
	Domain       string   // Domain for SIWS message
	URI          string   // URI for SIWS message
	Nonce        string   // Nonce for SIWS message
	IssuedAt     string   // Issued at timestamp
	ChainID      string   // Solana chain ID
	Statement    string   // Statement
	Resources    []string // Resources
}

// SiweMessage represents a Sign-In with Ethereum (EIP-4361) message
type SiweMessage struct {
	Domain         string   // RFC 4501 dns authority
	Address        string   // Ethereum address (0x...)
	Statement      string   // Human-readable statement
	URI            string   // RFC 3986 URI
	Version        string   // Version of the message (usually "1")
	ChainID        int      // EIP-155 Chain ID
	Nonce          string   // Randomized token
	IssuedAt       string   // ISO 8601 datetime
	ExpirationTime string   // ISO 8601 datetime (optional)
	NotBefore      string   // ISO 8601 datetime (optional)
	RequestID      string   // System-specific identifier (optional)
	Resources      []string // List of resources (optional)
}

// ToMessage converts SiweMessage to the standard EIP-4361 format
func (s *SiweMessage) ToMessage() string {
	msg := s.Domain + " wants you to sign in with your Ethereum account:\n"
	msg += s.Address + "\n\n"

	if s.Statement != "" {
		msg += s.Statement + "\n"
	}
	msg += "\n"

	msg += "URI: " + s.URI + "\n"
	msg += "Version: " + s.Version + "\n"
	msg += "Chain ID: " + fmt.Sprintf("%d", s.ChainID) + "\n"
	msg += "Nonce: " + s.Nonce + "\n"
	msg += "Issued At: " + s.IssuedAt

	if s.ExpirationTime != "" {
		msg += "\nExpiration Time: " + s.ExpirationTime
	}
	if s.NotBefore != "" {
		msg += "\nNot Before: " + s.NotBefore
	}
	if s.RequestID != "" {
		msg += "\nRequest ID: " + s.RequestID
	}
	if len(s.Resources) > 0 {
		msg += "\nResources:"
		for _, resource := range s.Resources {
			msg += "\n- " + resource
		}
	}

	return msg
}

// SiwsMessage represents a Sign-In with Solana message
type SiwsMessage struct {
	Domain    string   // Domain requesting the sign-in
	Address   string   // Solana address (base58)
	Statement string   // Human-readable statement
	URI       string   // URI of the requesting service
	Version   string   // Version of the message (usually "1")
	ChainID   string   // Solana chain ID (mainnet-beta, devnet, testnet)
	Nonce     string   // Randomized token
	IssuedAt  string   // ISO 8601 datetime
	Resources []string // List of resources (optional)
}

// ToMessage converts SiwsMessage to the standard format
func (s *SiwsMessage) ToMessage() string {
	msg := s.Domain + " wants you to sign in with your Solana account:\n"
	msg += s.Address + "\n\n"

	if s.Statement != "" {
		msg += s.Statement + "\n"
	}
	msg += "\n"

	msg += "URI: " + s.URI + "\n"
	msg += "Version: " + s.Version + "\n"
	msg += "Chain ID: " + s.ChainID + "\n"
	msg += "Nonce: " + s.Nonce + "\n"
	msg += "Issued At: " + s.IssuedAt

	if len(s.Resources) > 0 {
		msg += "\nResources:"
		for _, resource := range s.Resources {
			msg += "\n- " + resource
		}
	}

	return msg
}
