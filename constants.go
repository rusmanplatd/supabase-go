package supabase

import (
	"fmt"
	"runtime"
)

const (
	// Version of the supabase-go library
	Version = "1.0.0"

	// Library name for client identification
	LibraryName = "supabase-go"
)

// Environment represents the execution environment
type Environment string

const (
	EnvNode     Environment = "node"
	EnvDeno     Environment = "deno"
	EnvWeb      Environment = "web"
	EnvNative   Environment = "native"
	EnvUnknown  Environment = "unknown"
)

// GetEnvironment detects the current Go runtime environment
func GetEnvironment() Environment {
	// Check if running in Node.js through GOOS environment or other detection
	if runtime.GOOS == "js" {
		// Could be Node.js or browser - basic detection
		return EnvWeb
	}

	// For Go, we'll assume Node-like server environment for now
	// This could be expanded with more sophisticated detection
	return EnvNode
}

// GetClientInfo returns the X-Client-Info header value
func GetClientInfo() string {
	return fmt.Sprintf("%s/%s", LibraryName, Version)
}

// GetClientInfoWithEnvironment returns the X-Client-Info header value with environment
func GetClientInfoWithEnvironment() string {
	return fmt.Sprintf("%s-%s/%s", LibraryName, GetEnvironment(), Version)
}

// DefaultHeaders returns the default headers that should be sent with every request
func DefaultHeaders() map[string]string {
	return map[string]string{
		"X-Client-Info": GetClientInfoWithEnvironment(),
		"Content-Type":  "application/json",
	}
}