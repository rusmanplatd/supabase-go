package auth

// Web3Api provides Web3 authentication methods
type Web3Api struct {
	client *Client
}

// SignInWithWeb3 signs in a user using Web3 credentials (Ethereum or Solana)
func (w *Web3Api) SignInWithWeb3(credentials *Web3Credentials) (*AuthResponse, error) {
	switch credentials.Chain {
	case "ethereum":
		if credentials.Ethereum == nil {
			return nil, NewAuthInvalidCredentialsError("ethereum credentials required")
		}
		return w.SignInWithEthereum(credentials.Ethereum, nil)
	case "solana":
		if credentials.Solana == nil {
			return nil, NewAuthInvalidCredentialsError("solana credentials required")
		}
		return w.SignInWithSolana(credentials.Solana, nil)
	default:
		return nil, NewAuthInvalidCredentialsError("unsupported chain: " + credentials.Chain)
	}
}

// SignInWithEthereum signs in using Ethereum wallet
func (w *Web3Api) SignInWithEthereum(credentials *EthereumWeb3Credentials, options *Web3AuthOptions) (*AuthResponse, error) {
	if options == nil {
		options = DefaultWeb3AuthOptions()
	}

	// Validate credentials
	if err := ValidateEthereumCredentials(credentials); err != nil {
		return nil, err
	}

	// Chain ID validation
	if options.RequireChainID && (credentials.Options == nil || credentials.Options.ChainID == 0) {
		return nil, NewAuthInvalidCredentialsError("chain ID is required")
	}

	return SignInWithEthereum(w.client, credentials)
}

// SignInWithSolana signs in using Solana wallet
func (w *Web3Api) SignInWithSolana(credentials *SolanaWeb3Credentials, options *Web3AuthOptions) (*AuthResponse, error) {
	if options == nil {
		options = DefaultWeb3AuthOptions()
	}

	// Validate credentials
	if err := ValidateSolanaCredentials(credentials); err != nil {
		return nil, err
	}

	// Chain ID validation
	if options.RequireChainID && (credentials.Options == nil || credentials.Options.ChainID == "") {
		return nil, NewAuthInvalidCredentialsError("chain ID is required")
	}

	return SignInWithSolana(w.client, credentials)
}

