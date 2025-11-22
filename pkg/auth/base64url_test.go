package auth

import (
	"testing"
)

func TestBytesToBase64URL(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected string
	}{
		{
			name:     "empty bytes",
			input:    []byte{},
			expected: "",
		},
		{
			name:     "simple bytes",
			input:    []byte("hello"),
			expected: "aGVsbG8",
		},
		{
			name:     "binary data",
			input:    []byte{0x00, 0x01, 0x02, 0x03, 0xFF},
			expected: "AAECA_8",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := BytesToBase64URL(tt.input)
			if result != tt.expected {
				t.Errorf("BytesToBase64URL() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestBase64URLToBytes(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		expected  []byte
		shouldErr bool
	}{
		{
			name:      "empty string",
			input:     "",
			expected:  []byte{},
			shouldErr: false,
		},
		{
			name:      "simple string",
			input:     "aGVsbG8",
			expected:  []byte("hello"),
			shouldErr: false,
		},
		{
			name:      "binary data",
			input:     "AAECA_8",
			expected:  []byte{0x00, 0x01, 0x02, 0x03, 0xFF},
			shouldErr: false,
		},
		{
			name:      "with padding",
			input:     "aGVsbG8=",
			expected:  []byte("hello"),
			shouldErr: false,
		},
		{
			name:      "invalid base64",
			input:     "!!!invalid!!!",
			expected:  nil,
			shouldErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Base64URLToBytes(tt.input)
			if tt.shouldErr {
				if err == nil {
					t.Errorf("Base64URLToBytes() expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("Base64URLToBytes() unexpected error: %v", err)
				return
			}
			if len(result) != len(tt.expected) {
				t.Errorf("Base64URLToBytes() length = %v, want %v", len(result), len(tt.expected))
				return
			}
			for i := range result {
				if result[i] != tt.expected[i] {
					t.Errorf("Base64URLToBytes() = %v, want %v", result, tt.expected)
					break
				}
			}
		})
	}
}

func TestStringToBase64URL(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "simple string",
			input:    "hello world",
			expected: "aGVsbG8gd29ybGQ",
		},
		{
			name:     "unicode string",
			input:    "Hello 世界",
			expected: "SGVsbG8g5LiW55WM",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := StringToBase64URL(tt.input)
			if result != tt.expected {
				t.Errorf("StringToBase64URL() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestBase64URLToString(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		expected  string
		shouldErr bool
	}{
		{
			name:      "empty string",
			input:     "",
			expected:  "",
			shouldErr: false,
		},
		{
			name:      "simple string",
			input:     "aGVsbG8gd29ybGQ",
			expected:  "hello world",
			shouldErr: false,
		},
		{
			name:      "unicode string",
			input:     "SGVsbG8g5LiW55WM",
			expected:  "Hello 世界",
			shouldErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Base64URLToString(tt.input)
			if tt.shouldErr {
				if err == nil {
					t.Errorf("Base64URLToString() expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Errorf("Base64URLToString() unexpected error: %v", err)
				return
			}
			if result != tt.expected {
				t.Errorf("Base64URLToString() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestRoundTrip(t *testing.T) {
	tests := []struct {
		name  string
		input []byte
	}{
		{
			name:  "empty",
			input: []byte{},
		},
		{
			name:  "text data",
			input: []byte("The quick brown fox jumps over the lazy dog"),
		},
		{
			name:  "binary data",
			input: []byte{0x00, 0x01, 0x02, 0x03, 0xFE, 0xFF},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded := BytesToBase64URL(tt.input)
			decoded, err := Base64URLToBytes(encoded)
			if err != nil {
				t.Errorf("Round trip failed: %v", err)
				return
			}
			if len(decoded) != len(tt.input) {
				t.Errorf("Round trip length mismatch: got %v, want %v", len(decoded), len(tt.input))
				return
			}
			for i := range decoded {
				if decoded[i] != tt.input[i] {
					t.Errorf("Round trip data mismatch at index %d: got %v, want %v", i, decoded, tt.input)
					break
				}
			}
		})
	}
}
