package auth

import (
	"encoding/json"
	"fmt"
	"time"
)

// SessionStorage handles session storage with separate user and token storage
type SessionStorage struct {
	storage        Storage // For tokens
	userStorage    Storage // For user data
	storageKey     string
	persistSession bool
}

// NewSessionStorage creates a new session storage
func NewSessionStorage(storage, userStorage Storage, storageKey string, persistSession bool) *SessionStorage {
	return &SessionStorage{
		storage:        storage,
		userStorage:    userStorage,
		storageKey:     storageKey,
		persistSession: persistSession,
	}
}

// SaveSession saves session data with separate user and token storage
func (s *SessionStorage) SaveSession(session *Session) error {
	if !s.persistSession {
		return nil
	}

	// Check if storage is configured
	if s.storage == nil {
		return nil // Silently skip if no storage configured
	}

	// Save tokens to main storage
	tokens := map[string]interface{}{
		"access_token":  session.AccessToken,
		"token_type":    session.TokenType,
		"expires_in":    session.ExpiresIn,
		"expires_at":    session.ExpiresAt,
		"refresh_token": session.RefreshToken,
	}

	tokenData, err := json.Marshal(tokens)
	if err != nil {
		return fmt.Errorf("failed to marshal tokens: %w", err)
	}

	if err := s.storage.Set(s.storageKey, tokenData); err != nil {
		return fmt.Errorf("failed to save tokens: %w", err)
	}

	// Save user data to separate user storage if available
	if s.userStorage != nil {
		userData, err := json.Marshal(session.User)
		if err != nil {
			return fmt.Errorf("failed to marshal user data: %w", err)
		}

		userKey := s.storageKey + "-user"
		if err := s.userStorage.Set(userKey, userData); err != nil {
			return fmt.Errorf("failed to save user data: %w", err)
		}
	}

	return nil
}

// GetSession retrieves session data from storage
func (s *SessionStorage) GetSession() (*Session, error) {
	if !s.persistSession {
		return nil, ErrSessionNotFound
	}

	// Check if storage is configured
	if s.storage == nil {
		return nil, ErrSessionNotFound
	}

	// Get tokens from main storage
	tokenData, err := s.storage.Get(s.storageKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get tokens: %w", err)
	}

	var tokens map[string]interface{}
	if err := json.Unmarshal(tokenData, &tokens); err != nil {
		return nil, fmt.Errorf("failed to unmarshal tokens: %w", err)
	}

	// Check if tokens are expired
	if expiresAt, ok := tokens["expires_at"].(float64); ok {
		if time.Now().Unix() > int64(expiresAt) {
			s.ClearSession() // Clear expired session
			return nil, ErrInvalidToken
		}
	}

	session := &Session{
		AccessToken:  getString(tokens, "access_token"),
		TokenType:    getString(tokens, "token_type"),
		ExpiresIn:    getInt(tokens, "expires_in"),
		ExpiresAt:    getInt64(tokens, "expires_at"),
		RefreshToken: getString(tokens, "refresh_token"),
	}

	// Get user data from separate user storage if available
	if s.userStorage != nil {
		userKey := s.storageKey + "-user"
		userData, err := s.userStorage.Get(userKey)
		if err != nil {
			return nil, fmt.Errorf("failed to get user data: %w", err)
		}

		var user User
		if err := json.Unmarshal(userData, &user); err != nil {
			return nil, fmt.Errorf("failed to unmarshal user data: %w", err)
		}

		session.User = user
	}

	return session, nil
}

// ClearSession removes session data from storage
func (s *SessionStorage) ClearSession() error {
	// Clear tokens from main storage
	if err := s.storage.Delete(s.storageKey); err != nil {
		return fmt.Errorf("failed to clear tokens: %w", err)
	}

	// Clear user data from separate user storage if available
	if s.userStorage != nil {
		userKey := s.storageKey + "-user"
		if err := s.userStorage.Delete(userKey); err != nil {
			return fmt.Errorf("failed to clear user data: %w", err)
		}
	}

	return nil
}

// UpdateUser updates only the user data in storage
func (s *SessionStorage) UpdateUser(user *User) error {
	if !s.persistSession || s.userStorage == nil {
		return nil
	}

	userData, err := json.Marshal(user)
	if err != nil {
		return fmt.Errorf("failed to marshal user data: %w", err)
	}

	userKey := s.storageKey + "-user"
	if err := s.userStorage.Set(userKey, userData); err != nil {
		return fmt.Errorf("failed to update user data: %w", err)
	}

	return nil
}

// GetTokens retrieves only token data from storage
func (s *SessionStorage) GetTokens() (map[string]interface{}, error) {
	if !s.persistSession {
		return nil, ErrSessionNotFound
	}

	tokenData, err := s.storage.Get(s.storageKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get tokens: %w", err)
	}

	var tokens map[string]interface{}
	if err := json.Unmarshal(tokenData, &tokens); err != nil {
		return nil, fmt.Errorf("failed to unmarshal tokens: %w", err)
	}

	return tokens, nil
}

// GetUser retrieves only user data from storage
func (s *SessionStorage) GetUser() (*User, error) {
	if !s.persistSession || s.userStorage == nil {
		return nil, ErrSessionNotFound
	}

	userKey := s.storageKey + "-user"
	userData, err := s.userStorage.Get(userKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get user data: %w", err)
	}

	var user User
	if err := json.Unmarshal(userData, &user); err != nil {
		return nil, fmt.Errorf("failed to unmarshal user data: %w", err)
	}

	return &user, nil
}

// Helper functions for type-safe JSON unmarshaling
func getString(m map[string]interface{}, key string) string {
	if val, ok := m[key].(string); ok {
		return val
	}
	return ""
}

func getInt(m map[string]interface{}, key string) int {
	if val, ok := m[key].(float64); ok {
		return int(val)
	}
	return 0
}

func getInt64(m map[string]interface{}, key string) int64 {
	if val, ok := m[key].(float64); ok {
		return int64(val)
	}
	return 0
}
