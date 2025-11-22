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
		return w.SignInWithEthereum(credentials.Ethereum)
	case "solana":
		if credentials.Solana == nil {
			return nil, NewAuthInvalidCredentialsError("solana credentials required")
		}
		return w.SignInWithSolana(credentials.Solana)
	default:
		return nil, NewAuthInvalidCredentialsError("unsupported chain: " + credentials.Chain)
	}
}

// SignInWithEthereum signs in using Ethereum wallet
func (w *Web3Api) SignInWithEthereum(credentials *EthereumWeb3Credentials) (*AuthResponse, error) {
	return SignInWithEthereum(w.client, credentials)
}

// SignInWithSolana signs in using Solana wallet
func (w *Web3Api) SignInWithSolana(credentials *SolanaWeb3Credentials) (*AuthResponse, error) {
	return SignInWithSolana(w.client, credentials)
}
