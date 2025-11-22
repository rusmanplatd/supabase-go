package auth

import (
	"testing"
)

func TestSiweMessageToMessage(t *testing.T) {
	msg := &SiweMessage{
		Domain:    "example.com",
		Address:   "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
		Statement: "I accept the Terms of Service",
		URI:       "https://example.com/login",
		Version:   "1",
		ChainID:   1,
		Nonce:     "32891756",
		IssuedAt:  "2024-01-01T00:00:00.000Z",
	}

	result := msg.ToMessage()

	// Check that all required fields are present
	if result == "" {
		t.Error("ToMessage() returned empty string")
	}

	// Check for key components
	expectedComponents := []string{
		"example.com wants you to sign in",
		"0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
		"I accept the Terms of Service",
		"URI: https://example.com/login",
		"Version: 1",
		"Chain ID: 1",
		"Nonce: 32891756",
		"Issued At: 2024-01-01T00:00:00.000Z",
	}

	for _, component := range expectedComponents {
		if !contains(result, component) {
			t.Errorf("ToMessage() missing component: %s", component)
		}
	}
}

func TestSiweMessageWithOptionalFields(t *testing.T) {
	msg := &SiweMessage{
		Domain:         "example.com",
		Address:        "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
		Statement:      "Sign in",
		URI:            "https://example.com",
		Version:        "1",
		ChainID:        1,
		Nonce:          "abc123",
		IssuedAt:       "2024-01-01T00:00:00Z",
		ExpirationTime: "2024-01-02T00:00:00Z",
		NotBefore:      "2024-01-01T00:00:00Z",
		RequestID:      "req-123",
		Resources:      []string{"https://example.com/resource1", "https://example.com/resource2"},
	}

	result := msg.ToMessage()

	optionalComponents := []string{
		"Expiration Time: 2024-01-02T00:00:00Z",
		"Not Before: 2024-01-01T00:00:00Z",
		"Request ID: req-123",
		"Resources:",
		"- https://example.com/resource1",
		"- https://example.com/resource2",
	}

	for _, component := range optionalComponents {
		if !contains(result, component) {
			t.Errorf("ToMessage() missing optional component: %s", component)
		}
	}
}

func TestSiwsMessageToMessage(t *testing.T) {
	msg := &SiwsMessage{
		Domain:    "example.com",
		Address:   "7EqQdEULxWcraVx3mXKFjc84LhCkMGZCkRuDpvcMwJeK",
		Statement: "Sign in to MyApp",
		URI:       "https://example.com/login",
		Version:   "1",
		ChainID:   "mainnet-beta",
		Nonce:     "xyz789",
		IssuedAt:  "2024-01-01T00:00:00.000Z",
	}

	result := msg.ToMessage()

	// Check that all required fields are present
	if result == "" {
		t.Error("ToMessage() returned empty string")
	}

	expectedComponents := []string{
		"example.com wants you to sign in",
		"7EqQdEULxWcraVx3mXKFjc84LhCkMGZCkRuDpvcMwJeK",
		"Sign in to MyApp",
		"URI: https://example.com/login",
		"Version: 1",
		"Chain ID: mainnet-beta",
		"Nonce: xyz789",
		"Issued At: 2024-01-01T00:00:00.000Z",
	}

	for _, component := range expectedComponents {
		if !contains(result, component) {
			t.Errorf("ToMessage() missing component: %s", component)
		}
	}
}

func TestSiwsMessageWithResources(t *testing.T) {
	msg := &SiwsMessage{
		Domain:    "example.com",
		Address:   "7EqQdEULxWcraVx3mXKFjc84LhCkMGZCkRuDpvcMwJeK",
		Statement: "Sign in",
		URI:       "https://example.com",
		Version:   "1",
		ChainID:   "devnet",
		Nonce:     "abc123",
		IssuedAt:  "2024-01-01T00:00:00Z",
		Resources: []string{"https://example.com/resource1", "ipfs://QmHash"},
	}

	result := msg.ToMessage()

	resourceComponents := []string{
		"Resources:",
		"- https://example.com/resource1",
		"- ipfs://QmHash",
	}

	for _, component := range resourceComponents {
		if !contains(result, component) {
			t.Errorf("ToMessage() missing resource component: %s", component)
		}
	}
}

func TestGenerateNonce(t *testing.T) {
	client := &Client{}

	nonce1 := client.generateNonce()
	nonce2 := client.generateNonce()

	// Check that nonces are not empty
	if nonce1 == "" {
		t.Error("generateNonce() returned empty string")
	}

	// Check that nonces are different (very high probability)
	if nonce1 == nonce2 {
		t.Error("generateNonce() returned same nonce twice")
	}

	// Check nonce length (should be 32 hex characters for 16 bytes)
	if len(nonce1) != 32 {
		t.Errorf("generateNonce() returned nonce of length %d, expected 32", len(nonce1))
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
