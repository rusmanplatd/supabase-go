package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Constants
const (
	JWKS_TTL = 10 * 60 * 1000 // 10 minutes in milliseconds
)

// JWK represents a JSON Web Key
type JWK struct {
	Kty string `json:"kty"`
	Use string `json:"use,omitempty"`
	Kid string `json:"kid"`
	Alg string `json:"alg,omitempty"`
	N   string `json:"n,omitempty"`
	E   string `json:"e,omitempty"`
	X   string `json:"x,omitempty"`
	Y   string `json:"y,omitempty"`
	Crv string `json:"crv,omitempty"`
}

// JWKS represents a JSON Web Key Set
type JWKS struct {
	Keys []JWK `json:"keys"`
}

// JWKSCache represents a cached JWKS with timestamp
type JWKSCache struct {
	CachedAt time.Time `json:"cached_at"`
	JWKS     JWKS      `json:"jwks"`
}

// Global JWKS cache shared across all client instances
// This provides significant performance benefits in shared-memory environments
var (
	globalJWKSCache = make(map[string]*JWKSCache)
	jwksCacheMutex  sync.RWMutex
)

// JWKSManager handles JWKS operations with caching
type JWKSManager struct {
	url        string
	httpClient *http.Client
	cacheKey   string
}

// NewJWKSManager creates a new JWKS manager
func NewJWKSManager(url, cacheKey string, httpClient *http.Client) *JWKSManager {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}

	return &JWKSManager{
		url:        url,
		httpClient: httpClient,
		cacheKey:   cacheKey,
	}
}

// GetJWKS retrieves the JWKS, using cache if available and not expired
func (j *JWKSManager) GetJWKS() (*JWKS, error) {
	jwksCacheMutex.RLock()
	cached, exists := globalJWKSCache[j.cacheKey]
	jwksCacheMutex.RUnlock()

	// Check if cache is valid
	if exists && time.Since(cached.CachedAt) < time.Duration(JWKS_TTL)*time.Millisecond {
		return &cached.JWKS, nil
	}

	// Fetch fresh JWKS
	jwks, err := j.fetchJWKS()
	if err != nil {
		return nil, err
	}

	// Update cache
	jwksCacheMutex.Lock()
	globalJWKSCache[j.cacheKey] = &JWKSCache{
		CachedAt: time.Now(),
		JWKS:     *jwks,
	}
	jwksCacheMutex.Unlock()

	return jwks, nil
}

// fetchJWKS fetches fresh JWKS from the URL
func (j *JWKSManager) fetchJWKS() (*JWKS, error) {
	resp, err := j.httpClient.Get(j.url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch JWKS: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch JWKS: received status %d", resp.StatusCode)
	}

	var jwks JWKS
	if err := json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
		return nil, fmt.Errorf("failed to decode JWKS: %w", err)
	}

	return &jwks, nil
}

// GetKeyByID retrieves a specific key by ID from JWKS
func (j *JWKSManager) GetKeyByID(kid string) (*JWK, error) {
	jwks, err := j.GetJWKS()
	if err != nil {
		return nil, err
	}

	for _, key := range jwks.Keys {
		if key.Kid == kid {
			return &key, nil
		}
	}

	return nil, fmt.Errorf("key with kid %s not found", kid)
}

// ClearCache clears the JWKS cache for this cache key
func (j *JWKSManager) ClearCache() {
	jwksCacheMutex.Lock()
	delete(globalJWKSCache, j.cacheKey)
	jwksCacheMutex.Unlock()
}

// ClearAllCaches clears all global JWKS caches
func ClearAllJWKSCaches() {
	jwksCacheMutex.Lock()
	globalJWKSCache = make(map[string]*JWKSCache)
	jwksCacheMutex.Unlock()
}

// GetCacheInfo returns information about the current cache state
func (j *JWKSManager) GetCacheInfo() (*JWKSCache, bool) {
	jwksCacheMutex.RLock()
	defer jwksCacheMutex.RUnlock()

	cached, exists := globalJWKSCache[j.cacheKey]
	return cached, exists
}

// IsCacheExpired checks if the current cache is expired
func (j *JWKSManager) IsCacheExpired() bool {
	cached, exists := j.GetCacheInfo()
	if !exists {
		return true
	}

	return time.Since(cached.CachedAt) >= time.Duration(JWKS_TTL)*time.Millisecond
}

// GetGlobalCacheStats returns statistics about the global cache
func GetGlobalJWKSCacheStats() map[string]interface{} {
	jwksCacheMutex.RLock()
	defer jwksCacheMutex.RUnlock()

	stats := make(map[string]interface{})
	stats["total_entries"] = len(globalJWKSCache)

	entries := make(map[string]interface{})
	for key, cache := range globalJWKSCache {
		entries[key] = map[string]interface{}{
			"cached_at":   cache.CachedAt,
			"age_seconds": time.Since(cache.CachedAt).Seconds(),
			"keys_count":  len(cache.JWKS.Keys),
			"is_expired":  time.Since(cache.CachedAt) >= time.Duration(JWKS_TTL)*time.Millisecond,
		}
	}
	stats["entries"] = entries

	return stats
}

// CleanupExpiredCaches removes expired entries from the global cache
func CleanupExpiredJWKSCaches() int {
	jwksCacheMutex.Lock()
	defer jwksCacheMutex.Unlock()

	removed := 0
	expiryTime := time.Duration(JWKS_TTL) * time.Millisecond

	for key, cache := range globalJWKSCache {
		if time.Since(cache.CachedAt) >= expiryTime {
			delete(globalJWKSCache, key)
			removed++
		}
	}

	return removed
}

// RefreshCache forces a refresh of the JWKS cache
func (j *JWKSManager) RefreshCache() (*JWKS, error) {
	j.ClearCache()
	return j.GetJWKS()
}
