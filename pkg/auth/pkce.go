package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
)

// generateCodeVerifier generates a cryptographically random code verifier for PKCE
// The verifier is a random string of 43-128 characters from the unreserved character set
func generateCodeVerifier() (string, error) {
	// Generate 32 random bytes (will result in 43 characters when base64url encoded)
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}

	// Base64URL encode without padding
	verifier := base64.RawURLEncoding.EncodeToString(bytes)
	return verifier, nil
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
