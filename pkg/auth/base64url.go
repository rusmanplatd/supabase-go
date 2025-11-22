package auth

import (
	"encoding/base64"
	"strings"
)

// BytesToBase64URL encodes bytes to a base64url string (RFC 4648)
// This is used for WebAuthn credential encoding and other binary data
func BytesToBase64URL(data []byte) string {
	encoded := base64.RawURLEncoding.EncodeToString(data)
	return encoded
}

// Base64URLToBytes decodes a base64url string to bytes
// Returns an error if the input is not valid base64url
func Base64URLToBytes(s string) ([]byte, error) {
	// Handle both padded and unpadded base64url
	s = strings.TrimRight(s, "=")
	decoded, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	return decoded, nil
}

// StringToBase64URL encodes a string to base64url
func StringToBase64URL(s string) string {
	return BytesToBase64URL([]byte(s))
}

// Base64URLToString decodes a base64url string to a regular string
func Base64URLToString(s string) (string, error) {
	decoded, err := Base64URLToBytes(s)
	if err != nil {
		return "", err
	}
	return string(decoded), nil
}
