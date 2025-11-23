package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"
)

// generateCodeVerifier generates a cryptographically random code verifier for PKCE
// Following the JavaScript implementation which generates 56 characters
func generateCodeVerifier() (string, error) {
	// Generate 32 random bytes to match JS implementation entropy
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}

	// Convert to hex string and take first 56 characters to match JS behavior
	verifier := fmt.Sprintf("%x", bytes)
	if len(verifier) > 56 {
		verifier = verifier[:56]
	}

	return verifier, nil
}

// generateStateParameter generates a cryptographically random state parameter for CSRF protection
func generateStateParameter() (string, error) {
	// Generate 32 random bytes for state parameter
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate random bytes for state: %w", err)
	}

	// Base64URL encode without padding for URL-safe state
	state := base64.RawURLEncoding.EncodeToString(bytes)
	return state, nil
}

// generateCodeChallenge generates a code challenge from a verifier using SHA256
func generateCodeChallenge(verifier string) string {
	hash := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(hash[:])
	return challenge
}

// PKCEParams holds the PKCE code verifier and challenge
type PKCEParams struct {
	CodeVerifier  string `json:"code_verifier"`
	CodeChallenge string `json:"code_challenge"`
	Method        string `json:"code_challenge_method"` // Always "S256" for SHA256
}

// OAuthState holds OAuth state parameters for CSRF protection
type OAuthState struct {
	State         string `json:"state"`
	CodeVerifier  string `json:"code_verifier,omitempty"`
	Provider      string `json:"provider,omitempty"`
	RedirectTo    string `json:"redirect_to,omitempty"`
	CreatedAt     int64  `json:"created_at"`
}

// GeneratePKCEParams generates both verifier and challenge for PKCE flow
func GeneratePKCEParams() (*PKCEParams, error) {
	verifier, err := generateCodeVerifier()
	if err != nil {
		return nil, err
	}

	challenge := generateCodeChallenge(verifier)

	return &PKCEParams{
		CodeVerifier:  verifier,
		CodeChallenge: challenge,
		Method:        "S256",
	}, nil
}

// storeCodeVerifier stores the code verifier in storage for later retrieval
func storeCodeVerifier(storage Storage, key, verifier string) error {
	if storage == nil {
		return nil // No storage configured, skip
	}

	data, err := json.Marshal(map[string]string{
		"code_verifier": verifier,
	})
	if err != nil {
		return fmt.Errorf("failed to marshal code verifier: %w", err)
	}

	if err := storage.Set(key, data); err != nil {
		return fmt.Errorf("failed to store code verifier: %w", err)
	}

	return nil
}

// retrieveCodeVerifier retrieves the code verifier from storage
func retrieveCodeVerifier(storage Storage, key string) (string, error) {
	if storage == nil {
		return "", fmt.Errorf("no storage configured")
	}

	data, err := storage.Get(key)
	if err != nil {
		return "", fmt.Errorf("failed to retrieve code verifier: %w", err)
	}

	var result map[string]string
	if err := json.Unmarshal(data, &result); err != nil {
		return "", fmt.Errorf("failed to unmarshal code verifier: %w", err)
	}

	verifier, ok := result["code_verifier"]
	if !ok {
		return "", fmt.Errorf("code verifier not found in storage")
	}

	return verifier, nil
}

// deleteCodeVerifier removes the code verifier from storage
func deleteCodeVerifier(storage Storage, key string) error {
	if storage == nil {
		return nil // No storage configured, skip
	}

	if err := storage.Delete(key); err != nil {
		return fmt.Errorf("failed to delete code verifier: %w", err)
	}

	return nil
}

// GenerateOAuthState generates a new OAuth state for CSRF protection
func GenerateOAuthState(provider, redirectTo string) (*OAuthState, error) {
	state, err := generateStateParameter()
	if err != nil {
		return nil, err
	}

	return &OAuthState{
		State:      state,
		Provider:   provider,
		RedirectTo: redirectTo,
		CreatedAt:  time.Now().Unix(),
	}, nil
}

// storeOAuthState stores the OAuth state in storage for later verification
func storeOAuthState(storage Storage, key string, state *OAuthState) error {
	if storage == nil {
		return nil // No storage configured, skip
	}

	data, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("failed to marshal OAuth state: %w", err)
	}

	if err := storage.Set(key, data); err != nil {
		return fmt.Errorf("failed to store OAuth state: %w", err)
	}

	return nil
}

// retrieveOAuthState retrieves the OAuth state from storage
func retrieveOAuthState(storage Storage, key string) (*OAuthState, error) {
	if storage == nil {
		return nil, fmt.Errorf("no storage configured")
	}

	data, err := storage.Get(key)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve OAuth state: %w", err)
	}

	var state OAuthState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("failed to unmarshal OAuth state: %w", err)
	}

	return &state, nil
}

// deleteOAuthState removes the OAuth state from storage
func deleteOAuthState(storage Storage, key string) error {
	if storage == nil {
		return nil // No storage configured, skip
	}

	if err := storage.Delete(key); err != nil {
		return fmt.Errorf("failed to delete OAuth state: %w", err)
	}

	return nil
}

// ValidateOAuthState validates that the stored state matches the returned state
// and checks that the state hasn't expired (default 10 minutes)
func ValidateOAuthState(storedState, returnedState string, maxAgeMinutes int) bool {
	// Check if states match
	if storedState != returnedState {
		return false
	}

	// Parse the stored state to get creation time
	var stateData OAuthState
	if err := json.Unmarshal([]byte(storedState), &stateData); err != nil {
		return false
	}

	// Check if state has expired
	if maxAgeMinutes > 0 {
		expiryTime := stateData.CreatedAt + int64(maxAgeMinutes*60)
		if time.Now().Unix() > expiryTime {
			return false
		}
	}

	return true
}
