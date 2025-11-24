package auth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

const (
	errJWKSManagerNotInitialized = "JWKS manager not initialized"
)

// Client is the authentication client
type Client struct {
	url        string
	apiKey     string
	httpClient *http.Client
	headers    map[string]string

	// Admin API
	Admin *AdminAPI

	// MFA API
	MFA *MFAApi

	// OAuth Server API
	OAuth *OAuthServerApi

	// Web3 API
	Web3 *Web3Api

	// Session management
	currentSession *Session
	sessionMu      sync.RWMutex

	// Subscriptions
	subscriptions map[string]*Subscription
	subMu         sync.RWMutex
	subIDCounter  int

	// Auto-refresh
	refreshTicker *time.Ticker
	refreshStop   chan struct{}
	refreshMu     sync.Mutex

	// Flow configuration
	flowType AuthFlowType

	// session storage
	sessionStorage *SessionStorage

	// JWKS management
	jwksManager *JWKSManager

	// Options
	options *ClientOptions
}

// NewClient creates a new auth client
func NewClient(url, apiKey string, options *ClientOptions) *Client {
	if options == nil {
		options = &ClientOptions{
			HTTPClient:         &http.Client{Timeout: 30 * time.Second},
			Headers:            make(map[string]string),
			AutoRefreshToken:   true,
			PersistSession:     true,
			DetectSessionInURL: true,
			StorageKey:         "supabase.auth.token",
			FlowType:           FlowTypeImplicit, // Default to implicit flow for backward compatibility
			Lock:               NoOpLock[any],    // Default to no locking for backward compatibility
			LockConfig:         DefaultLockConfig(),
		}
	}

	// Set default flow type if not specified
	if options.FlowType == "" {
		options.FlowType = FlowTypeImplicit
	}

	// Set default lock config if not specified
	if options.LockConfig == nil {
		options.LockConfig = DefaultLockConfig()
	}

	// Set default lock function if not specified and locking is enabled
	if options.Lock == nil && options.LockConfig.Enabled {
		options.Lock = func(name string, acquireTimeout int, fn func() (any, error)) (any, error) {
			return ExecuteWithLock[any](globalProcessLimiter, name, acquireTimeout, fn)
		}
	}

	// Set default retry config if not specified
	if options.RetryConfig == nil {
		options.RetryConfig = DefaultRetryConfig()
	}

	if options.HTTPClient == nil {
		options.HTTPClient = &http.Client{Timeout: 30 * time.Second}
	}

	// Initialize session storage
	sessionStorage := NewSessionStorage(
		options.Storage,
		options.UserStorage,
		options.StorageKey,
		options.PersistSession,
	)

	// Initialize JWKS manager for JWT verification
	jwksURL := url + "/.well-known/jwks.json"
	jwksManager := NewJWKSManager(jwksURL, options.StorageKey, options.HTTPClient)

	client := &Client{
		url:            url,
		apiKey:         apiKey,
		httpClient:     options.HTTPClient,
		headers:        options.Headers,
		subscriptions:  make(map[string]*Subscription),
		refreshStop:    make(chan struct{}),
		options:        options,
		flowType:       options.FlowType,
		sessionStorage: sessionStorage,
		jwksManager:    jwksManager,
	}

	// Initialize Admin API
	client.Admin = &AdminAPI{
		client: client,
		MFA:    &AdminMFAApi{client: client},
	}

	// Initialize MFA API
	client.MFA = &MFAApi{
		client:   client,
		WebAuthn: NewWebAuthn(client),
	}

	// Initialize OAuth Server API
	client.OAuth = &OAuthServerApi{client: client}

	// Initialize Web3 API
	client.Web3 = &Web3Api{client: client}

	// Start auto-refresh if enabled
	if options.AutoRefreshToken {
		client.startAutoRefresh()
	}

	return client
}

// GetFlowType returns the configured OAuth flow type
func (c *Client) GetFlowType() AuthFlowType {
	return c.flowType
}

// IsPKCEFlow returns true if the client is configured for PKCE flow
func (c *Client) IsPKCEFlow() bool {
	return c.flowType == FlowTypePKCE
}

// GeneratePKCEParamsIfNeeded generates PKCE parameters if the flow type is PKCE
func (c *Client) GeneratePKCEParamsIfNeeded() (*PKCEParams, error) {
	if !c.IsPKCEFlow() {
		return nil, nil
	}
	return GeneratePKCEParams()
}

// GenerateCodeChallengeAndMethod generates code challenge and method for PKCE flow
// This follows the JavaScript implementation pattern
func (c *Client) GenerateCodeChallengeAndMethod() (string, string, error) {
	if !c.IsPKCEFlow() {
		return "", "", nil
	}

	pkceParams, err := GeneratePKCEParams()
	if err != nil {
		return "", "", err
	}

	// Store the code verifier for later use during code exchange
	key := c.options.StorageKey + "-code-verifier"
	if err := storeCodeVerifier(c.options.Storage, key, pkceParams.CodeVerifier); err != nil {
		return "", "", fmt.Errorf("failed to store code verifier: %w", err)
	}

	return pkceParams.CodeChallenge, pkceParams.Method, nil
}

// SignUp creates a new user
func (c *Client) SignUp(email, password string, options *SignUpOptions) (*AuthResponse, error) {
	if options == nil {
		options = &SignUpOptions{}
	}
	options.Email = email
	options.Password = password

	resp, err := c.request("POST", "/signup", options)
	if err != nil {
		return nil, err
	}

	var authResp AuthResponse
	if err := json.Unmarshal(resp, &authResp); err != nil {
		return nil, err
	}

	if authResp.Session != nil {
		c.saveSession(authResp.Session)
		c.notifyAuthChange(SignedIn, authResp.Session)
	}

	return &authResp, nil
}

// SignInWithPassword signs in a user with email and password
// Returns weak password information if the password is considered weak
func (c *Client) SignInWithPassword(email, password string) (*AuthTokenResponsePassword, error) {
	credentials := &SignInWithPasswordCredentials{
		Email:    email,
		Password: password,
	}

	resp, err := c.request("POST", "/token?grant_type=password", credentials)
	if err != nil {
		return nil, err
	}

	// Parse response with error handling and weak password detection
	parsedResp, err := parseAPIResponse(resp, 200)
	if err != nil {
		// If we get a weak password error, we should still continue and return the session
		if IsAuthWeakPasswordError(err) {
			// Try to parse the session/user info from the response anyway
			var result struct {
				User         *User         `json:"user,omitempty"`
				Session      *Session      `json:"session,omitempty"`
				WeakPassword *WeakPassword `json:"weak_password,omitempty"`
			}
			if json.Unmarshal(resp, &result) == nil {
				// Extract weak password info if available
				weakPassword, _ := ExtractWeakPasswordFromResponse(resp)
				weakPassErr := err.(*AuthWeakPasswordError)
				return &AuthTokenResponsePassword{
					User:         result.User,
					Session:      result.Session,
					WeakPassword: weakPassword,
					Error:        &weakPassErr.AuthError,
				}, nil
			}
			return nil, err
		}
		return nil, err
	}

	// Parse response - Supabase returns tokens at top level, not wrapped in "session"
	var result struct {
		AccessToken  string        `json:"access_token,omitempty"`
		TokenType    string        `json:"token_type,omitempty"`
		ExpiresIn    int           `json:"expires_in,omitempty"`
		RefreshToken string        `json:"refresh_token,omitempty"`
		User         *User         `json:"user,omitempty"`
		WeakPassword *WeakPassword `json:"weak_password,omitempty"`
	}
	if err := json.Unmarshal(parsedResp, &result); err != nil {
		return nil, err
	}

	// Construct session from top-level fields if tokens are present
	var session *Session
	if result.AccessToken != "" && result.User != nil {
		expiresAt := time.Now().Unix() + int64(result.ExpiresIn)
		session = &Session{
			AccessToken:  result.AccessToken,
			TokenType:    result.TokenType,
			ExpiresIn:    result.ExpiresIn,
			ExpiresAt:    expiresAt,
			RefreshToken: result.RefreshToken,
			User:         *result.User,
		}
	}

	authResp := &AuthTokenResponsePassword{
		User:         result.User,
		Session:      session,
		WeakPassword: result.WeakPassword,
	}

	if authResp.Session != nil {
		c.saveSession(authResp.Session)
		c.notifyAuthChange(SignedIn, authResp.Session)
	}

	return authResp, nil
}

// SignInWithOAuth initiates OAuth sign in
func (c *Client) SignInWithOAuth(provider string, options *OAuthOptions) (*OAuthResponse, error) {
	if options == nil {
		options = &OAuthOptions{}
	}

	// Build OAuth URL
	oauthURL := fmt.Sprintf("%s/authorize?provider=%s", c.url, provider)
	if options.RedirectTo != "" {
		oauthURL += "&redirect_to=" + options.RedirectTo
	}
	if options.Scopes != "" {
		oauthURL += "&scopes=" + options.Scopes
	}

	return &OAuthResponse{
		Provider: provider,
		URL:      oauthURL,
	}, nil
}

// SignInAnonymously creates an anonymous user
func (c *Client) SignInAnonymously(options *AnonymousOptions) (*AuthResponse, error) {
	if options == nil {
		options = &AnonymousOptions{}
	}

	resp, err := c.request("POST", "/signup", map[string]interface{}{
		"data":          options.Data,
		"captcha_token": options.CaptchaToken,
	})
	if err != nil {
		return nil, err
	}

	var authResp AuthResponse
	if err := json.Unmarshal(resp, &authResp); err != nil {
		return nil, err
	}

	if authResp.Session != nil {
		c.saveSession(authResp.Session)
		c.notifyAuthChange(SignedIn, authResp.Session)
	}

	return &authResp, nil
}

// SignOut signs out the current user
// Supports scope-based sign out: "global" (all sessions), "local" (current session), "others" (all other sessions)
func (c *Client) SignOut(options *SignOutOptions) error {
	session, err := c.GetSession()
	if err != nil {
		return err
	}

	// Determine scope
	scope := "global" // default
	if options != nil && options.Scope != "" {
		scope = options.Scope
	}

	// Build endpoint based on scope
	endpoint := "/logout"
	if scope != "global" {
		endpoint = fmt.Sprintf("/logout?scope=%s", scope)
	}

	_, err = c.requestWithAuth("POST", endpoint, nil, session.AccessToken)
	if err != nil {
		return err
	}

	// Clear local session based on scope
	if scope == "global" || scope == "local" {
		c.clearSession()
		c.notifyAuthChange(SignedOut, nil)
	}

	return nil
}

// GetSession returns the current session
func (c *Client) GetSession() (*Session, error) {
	c.sessionMu.RLock()
	defer c.sessionMu.RUnlock()

	// If we have an in-memory session, check if it's valid
	if c.currentSession != nil {
		// Check if session is expired
		if time.Now().Unix() > c.currentSession.ExpiresAt {
			c.clearSession()
			return nil, ErrInvalidToken
		}
		return c.currentSession, nil
	}

	// Try to load session from storage
	if c.sessionStorage != nil {
		session, err := c.sessionStorage.GetSession()
		if err == nil {
			c.currentSession = session
			return session, nil
		}
	}

	return nil, ErrSessionNotFound
}

// GetUser returns the current user
func (c *Client) GetUser() (*User, error) {
	session, err := c.GetSession()

	// If we have a session, use its access token
	if err == nil && session != nil {
		resp, err := c.requestWithAuth("GET", "/user", nil, session.AccessToken)
		if err != nil {
			return nil, err
		}

		var user User
		if err := json.Unmarshal(resp, &user); err != nil {
			return nil, err
		}

		return &user, nil
	}

	// If no session but we have Authorization header (for API requests with Bearer token)
	// Try to make the request with the headers that were set when creating the client
	resp, err := c.request("GET", "/user", nil)
	if err != nil {
		return nil, err
	}

	var user User
	if err := json.Unmarshal(resp, &user); err != nil {
		return nil, err
	}

	return &user, nil
}

// RefreshSession refreshes the current session
func (c *Client) RefreshSession(refreshToken string) (*AuthResponse, error) {
	resp, err := c.request("POST", "/token?grant_type=refresh_token", map[string]string{
		"refresh_token": refreshToken,
	})
	if err != nil {
		return nil, err
	}

	// Parse response - Supabase returns tokens at top level, not wrapped in "session"
	var result struct {
		AccessToken  string `json:"access_token,omitempty"`
		TokenType    string `json:"token_type,omitempty"`
		ExpiresIn    int    `json:"expires_in,omitempty"`
		RefreshToken string `json:"refresh_token,omitempty"`
		User         *User  `json:"user,omitempty"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}

	// Construct session from top-level fields if tokens are present
	var session *Session
	if result.AccessToken != "" && result.User != nil {
		expiresAt := time.Now().Unix() + int64(result.ExpiresIn)
		session = &Session{
			AccessToken:  result.AccessToken,
			TokenType:    result.TokenType,
			ExpiresIn:    result.ExpiresIn,
			ExpiresAt:    expiresAt,
			RefreshToken: result.RefreshToken,
			User:         *result.User,
		}
	}

	authResp := &AuthResponse{
		User:    result.User,
		Session: session,
	}

	if authResp.Session != nil {
		c.saveSession(authResp.Session)
		c.notifyAuthChange(TokenRefreshed, authResp.Session)
	}

	return authResp, nil
}

// UpdateUser updates the current user's attributes
func (c *Client) UpdateUser(attributes *UserAttributes) (*UserResponse, error) {
	session, err := c.GetSession()
	if err != nil {
		return nil, err
	}

	resp, err := c.requestWithAuth("PUT", "/user", attributes, session.AccessToken)
	if err != nil {
		return nil, err
	}

	var userResp UserResponse
	if err := json.Unmarshal(resp, &userResp); err != nil {
		return nil, err
	}

	c.notifyAuthChange(UserUpdated, session)

	return &userResp, nil
}

// ResetPasswordForEmail sends a password reset email
func (c *Client) ResetPasswordForEmail(email string, options *ResetPasswordOptions) error {
	if options == nil {
		options = &ResetPasswordOptions{}
	}

	payload := map[string]string{
		"email": email,
	}
	if options.RedirectTo != "" {
		payload["redirect_to"] = options.RedirectTo
	}
	if options.CaptchaToken != "" {
		payload["captcha_token"] = options.CaptchaToken
	}

	_, err := c.request("POST", "/recover", payload)
	return err
}

// VerifyOTP verifies an OTP token
func (c *Client) VerifyOTP(params *VerifyOTPParams) (*AuthResponse, error) {
	resp, err := c.request("POST", "/verify", params)
	if err != nil {
		return nil, err
	}

	var authResp AuthResponse
	if err := json.Unmarshal(resp, &authResp); err != nil {
		return nil, err
	}

	if authResp.Session != nil {
		c.saveSession(authResp.Session)
		c.notifyAuthChange(SignedIn, authResp.Session)
	}

	return &authResp, nil
}

// VerifyTokenHash verifies a token hash from an email link
// This is used for email verification links that include a token hash
func (c *Client) VerifyTokenHash(params *VerifyTokenHashParams) (*AuthResponse, error) {
	payload := map[string]interface{}{
		"token_hash": params.TokenHash,
		"type":       params.Type,
	}

	resp, err := c.request("POST", "/verify", payload)
	if err != nil {
		return nil, err
	}

	var authResp AuthResponse
	if err := json.Unmarshal(resp, &authResp); err != nil {
		return nil, err
	}

	if authResp.Session != nil {
		c.saveSession(authResp.Session)
		c.notifyAuthChange(SignedIn, authResp.Session)
	}

	return &authResp, nil
}

// SignInWithPhone signs in a user with phone and password
func (c *Client) SignInWithPhone(phone, password string) (*AuthResponse, error) {
	credentials := &SignInWithPasswordCredentials{
		Phone:    phone,
		Password: password,
	}

	resp, err := c.request("POST", "/token?grant_type=password", credentials)
	if err != nil {
		return nil, err
	}

	var authResp AuthResponse
	if err := json.Unmarshal(resp, &authResp); err != nil {
		return nil, err
	}

	if authResp.Session != nil {
		c.saveSession(authResp.Session)
		c.notifyAuthChange(SignedIn, authResp.Session)
	}

	return &authResp, nil
}

// SignInWithOtp signs in a user with OTP
func (c *Client) SignInWithOtp(params *SignInWithOtpParams) (*AuthResponse, error) {
	resp, err := c.request("POST", "/otp", params)
	if err != nil {
		return nil, err
	}

	var authResp AuthResponse
	if err := json.Unmarshal(resp, &authResp); err != nil {
		return nil, err
	}

	return &authResp, nil
}

// SignInWithSSO initiates SSO sign in
func (c *Client) SignInWithSSO(params *SignInWithSSOParams) (*SSOResponse, error) {
	payload := map[string]interface{}{
		"provider_id": params.ProviderId,
	}
	if params.Domain != "" {
		payload["domain"] = params.Domain
	}
	if params.Options != nil {
		if params.Options.RedirectTo != "" {
			payload["redirect_to"] = params.Options.RedirectTo
		}
		if params.Options.Scopes != "" {
			payload["scopes"] = params.Options.Scopes
		}
		if params.Options.QueryParams != nil {
			payload["query_params"] = params.Options.QueryParams
		}
		if params.Options.SkipHTTPRedirect {
			payload["skip_http_redirect"] = true
		}
	}

	resp, err := c.request("POST", "/sso", payload)
	if err != nil {
		return nil, err
	}

	var ssoResp SSOResponse
	if err := json.Unmarshal(resp, &ssoResp); err != nil {
		return nil, err
	}

	return &ssoResp, nil
}

// SignInWithIdToken signs in with an ID token from a third-party provider
func (c *Client) SignInWithIdToken(credentials *SignInWithIdTokenCredentials) (*AuthResponse, error) {
	payload := map[string]string{
		"provider": credentials.Provider,
		"token":    credentials.Token,
	}
	if credentials.Nonce != "" {
		payload["nonce"] = credentials.Nonce
	}

	resp, err := c.request("POST", "/token?grant_type=id_token", payload)
	if err != nil {
		return nil, err
	}

	var authResp AuthResponse
	if err := json.Unmarshal(resp, &authResp); err != nil {
		return nil, err
	}

	if authResp.Session != nil {
		c.saveSession(authResp.Session)
		c.notifyAuthChange(SignedIn, authResp.Session)
	}

	return &authResp, nil
}

// Resend resends a confirmation email or SMS
func (c *Client) Resend(params *ResendParams) error {
	_, err := c.request("POST", "/resend", params)
	return err
}

// ExchangeCodeForSession exchanges an auth code for a session
func (c *Client) ExchangeCodeForSession(authCode string) (*AuthResponse, error) {
	payload := map[string]string{
		"auth_code": authCode,
	}

	resp, err := c.request("POST", "/token?grant_type=pkce", payload)
	if err != nil {
		return nil, err
	}

	var authResp AuthResponse
	if err := json.Unmarshal(resp, &authResp); err != nil {
		return nil, err
	}

	if authResp.Session != nil {
		c.saveSession(authResp.Session)
		c.notifyAuthChange(SignedIn, authResp.Session)
	}

	return &authResp, nil
}

// SetSession sets the session from access and refresh tokens
func (c *Client) SetSession(accessToken, refreshToken string) (*AuthResponse, error) {
	payload := map[string]string{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	}

	resp, err := c.request("POST", "/token?grant_type=refresh_token", payload)
	if err != nil {
		return nil, err
	}

	// Parse response - Supabase returns tokens at top level, not wrapped in "session"
	var result struct {
		AccessToken  string `json:"access_token,omitempty"`
		TokenType    string `json:"token_type,omitempty"`
		ExpiresIn    int    `json:"expires_in,omitempty"`
		RefreshToken string `json:"refresh_token,omitempty"`
		User         *User  `json:"user,omitempty"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}

	// Construct session from top-level fields if tokens are present
	var session *Session
	if result.AccessToken != "" && result.User != nil {
		expiresAt := time.Now().Unix() + int64(result.ExpiresIn)
		session = &Session{
			AccessToken:  result.AccessToken,
			TokenType:    result.TokenType,
			ExpiresIn:    result.ExpiresIn,
			ExpiresAt:    expiresAt,
			RefreshToken: result.RefreshToken,
			User:         *result.User,
		}
	}

	authResp := &AuthResponse{
		User:    result.User,
		Session: session,
	}

	if authResp.Session != nil {
		c.saveSession(authResp.Session)
		c.notifyAuthChange(SignedIn, authResp.Session)
	}

	return authResp, nil
}

// UpdateEmail updates the user's email address
func (c *Client) UpdateEmail(newEmail string, options *UpdateEmailOptions) (*UserResponse, error) {
	if options == nil {
		options = &UpdateEmailOptions{}
	}

	payload := map[string]interface{}{
		"email": newEmail,
	}
	if options.CaptchaToken != "" {
		payload["gotrue_meta_security"] = map[string]string{
			"captcha_token": options.CaptchaToken,
		}
	}

	url := "/user"
	if options.RedirectTo != "" {
		url += "?redirect_to=" + options.RedirectTo
	}

	resp, err := c.requestWithAuth("PUT", url, payload, "")
	if err != nil {
		return nil, err
	}

	var user User
	if err := json.Unmarshal(resp, &user); err != nil {
		return nil, err
	}

	return &UserResponse{User: &user}, nil
}

// UpdatePhone updates the user's phone number
func (c *Client) UpdatePhone(newPhone string, options *UpdatePhoneOptions) (*UserResponse, error) {
	if options == nil {
		options = &UpdatePhoneOptions{}
	}

	payload := map[string]interface{}{
		"phone": newPhone,
	}
	if options.Channel != "" {
		payload["channel"] = options.Channel
	}
	if options.CaptchaToken != "" {
		payload["gotrue_meta_security"] = map[string]string{
			"captcha_token": options.CaptchaToken,
		}
	}

	resp, err := c.requestWithAuth("PUT", "/user", payload, "")
	if err != nil {
		return nil, err
	}

	var user User
	if err := json.Unmarshal(resp, &user); err != nil {
		return nil, err
	}

	return &UserResponse{User: &user}, nil
}

// LinkIdentity links a new identity to the current user
func (c *Client) LinkIdentity(credentials *LinkIdentityCredentials) (*AuthResponse, error) {
	if credentials.Provider == "" {
		return nil, fmt.Errorf("provider is required")
	}

	payload := map[string]interface{}{
		"provider": credentials.Provider,
	}
	if credentials.Token != "" {
		payload["id_token"] = credentials.Token
	}
	if credentials.Nonce != "" {
		payload["nonce"] = credentials.Nonce
	}

	resp, err := c.requestWithAuth("POST", "/user/identities/authorize", payload, "")
	if err != nil {
		return nil, err
	}

	var authResp AuthResponse
	if err := json.Unmarshal(resp, &authResp); err != nil {
		return nil, err
	}

	return &authResp, nil
}

// UnlinkIdentity unlinks an identity from the current user
func (c *Client) UnlinkIdentity(identity *UserIdentity) (*AuthResponse, error) {
	if identity == nil || identity.ID == "" {
		return nil, fmt.Errorf("identity ID is required")
	}

	resp, err := c.requestWithAuth("DELETE", fmt.Sprintf("/user/identities/%s", identity.ID), nil, "")
	if err != nil {
		return nil, err
	}

	var authResp AuthResponse
	if err := json.Unmarshal(resp, &authResp); err != nil {
		return nil, err
	}

	return &authResp, nil
}

// GetIdentities retrieves all identities linked to the current user
func (c *Client) GetIdentities() ([]UserIdentity, error) {
	user, err := c.GetUser()
	if err != nil {
		return nil, err
	}

	if user == nil || user.Identities == nil {
		return []UserIdentity{}, nil
	}

	return user.Identities, nil
}

// Reauthenticate forces the user to re-authenticate
func (c *Client) Reauthenticate() (*AuthResponse, error) {
	resp, err := c.requestWithAuth("GET", "/reauthenticate", nil, "")
	if err != nil {
		return nil, err
	}

	var authResp AuthResponse
	if err := json.Unmarshal(resp, &authResp); err != nil {
		return nil, err
	}

	return &authResp, nil
}

// OnAuthStateChange subscribes to auth state changes
func (c *Client) OnAuthStateChange(callback func(event AuthChangeEvent, session *Session)) *Subscription {
	c.subMu.Lock()
	defer c.subMu.Unlock()

	c.subIDCounter++
	id := fmt.Sprintf("sub-%d", c.subIDCounter)

	sub := &Subscription{
		ID:       id,
		Callback: callback,
		Unsubscribe: func() {
			c.subMu.Lock()
			delete(c.subscriptions, id)
			c.subMu.Unlock()
		},
	}

	c.subscriptions[id] = sub
	return sub
}

// Helper methods

func (c *Client) request(method, path string, body interface{}) ([]byte, error) {
	return c.requestWithRetry(method, path, body, "")
}

func (c *Client) requestWithAuth(method, path string, body interface{}, token string) ([]byte, error) {
	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequest(method, c.url+path, bodyReader)
	if err != nil {
		return nil, err
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", c.apiKey)

	if token != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	} else {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))
	}

	for k, v := range c.headers {
		req.Header.Set(k, v)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		var authErr AuthError
		if err := json.Unmarshal(respBody, &authErr); err != nil {
			return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBody))
		}
		authErr.StatusCode = resp.StatusCode
		return nil, &authErr
	}

	return respBody, nil
}

func (c *Client) saveSession(session *Session) {
	c.WithLock("session-save", 5000, func() error {
		c.sessionMu.Lock()
		defer c.sessionMu.Unlock()

		c.currentSession = session

		// Save to session storage
		if c.sessionStorage != nil {
			if err := c.sessionStorage.SaveSession(session); err != nil {
				// Log error but don't fail the operation
				if c.options != nil && c.options.Logger != nil {
					c.options.Logger.Printf("Failed to save session to storage: %v", err)
				}
			}
		}
		return nil
	})
}

func (c *Client) clearSession() {
	c.WithLock("session-clear", 5000, func() error {
		c.sessionMu.Lock()
		defer c.sessionMu.Unlock()

		c.currentSession = nil

		// Clear from session storage
		if c.sessionStorage != nil {
			if err := c.sessionStorage.ClearSession(); err != nil {
				// Log error but don't fail the operation
				if c.options != nil && c.options.Logger != nil {
					c.options.Logger.Printf("Failed to clear session from storage: %v", err)
				}
			}
		}
		return nil
	})
}

// UpdateUserInStorage updates only the user data in storage
func (c *Client) UpdateUserInStorage(user *User) error {
	if c.sessionStorage != nil {
		return c.sessionStorage.UpdateUser(user)
	}
	return nil
}

// GetTokensFromStorage retrieves only token data from storage
func (c *Client) GetTokensFromStorage() (map[string]interface{}, error) {
	if c.sessionStorage != nil {
		return c.sessionStorage.GetTokens()
	}
	return nil, ErrSessionNotFound
}

// GetUserFromStorage retrieves only user data from storage
func (c *Client) GetUserFromStorage() (*User, error) {
	if c.sessionStorage != nil {
		return c.sessionStorage.GetUser()
	}
	return nil, ErrSessionNotFound
}

// GetJWKS retrieves the JSON Web Key Set for JWT verification
func (c *Client) GetJWKS() (*JWKS, error) {
	if c.jwksManager != nil {
		return c.jwksManager.GetJWKS()
	}
	return nil, fmt.Errorf(errJWKSManagerNotInitialized)
}

// GetJWKByKeyID retrieves a specific JSON Web Key by its key ID
func (c *Client) GetJWKByKeyID(kid string) (*JWK, error) {
	if c.jwksManager != nil {
		return c.jwksManager.GetKeyByID(kid)
	}
	return nil, fmt.Errorf(errJWKSManagerNotInitialized)
}

// RefreshJWKS forces a refresh of the JWKS cache
func (c *Client) RefreshJWKS() (*JWKS, error) {
	if c.jwksManager != nil {
		return c.jwksManager.RefreshCache()
	}
	return nil, fmt.Errorf(errJWKSManagerNotInitialized)
}

// GetJWKSCacheInfo returns information about the current JWKS cache state
func (c *Client) GetJWKSCacheInfo() (*JWKSCache, bool) {
	if c.jwksManager != nil {
		return c.jwksManager.GetCacheInfo()
	}
	return nil, false
}

// IsJWKSCacheExpired checks if the JWKS cache is expired
func (c *Client) IsJWKSCacheExpired() bool {
	if c.jwksManager != nil {
		return c.jwksManager.IsCacheExpired()
	}
	return true
}

// WithLock executes a function with the client's lock configuration
func (c *Client) WithLock(name string, acquireTimeout int, fn func() error) error {
	if c.options.Lock == nil || !c.options.LockConfig.Enabled {
		return fn()
	}

	timeout := acquireTimeout
	if timeout <= 0 && c.options.LockConfig.DefaultTimeout > 0 {
		timeout = int(c.options.LockConfig.DefaultTimeout.Milliseconds())
	}

	_, err := c.options.Lock(name, timeout, func() (any, error) {
		return nil, fn()
	})
	return err
}

// AcquireLock acquires a named lock and returns a release function
func (c *Client) AcquireLock(name string, acquireTimeout int) (func() error, error) {
	if c.options.Lock == nil || !c.options.LockConfig.Enabled {
		return func() error { return nil }, nil
	}

	timeout := acquireTimeout
	if timeout <= 0 && c.options.LockConfig.DefaultTimeout > 0 {
		timeout = int(c.options.LockConfig.DefaultTimeout.Milliseconds())
	}

	releaseFunc, err := globalProcessLimiter.AcquireLock(name, timeout)
	if err != nil {
		return nil, err
	}

	return func() error {
		if releaseFunc != nil {
			releaseFunc()
		}
		return nil
	}, nil
}

// TryLock attempts to acquire a lock without waiting
func (c *Client) TryLock(name string) (func() error, bool) {
	if c.options.Lock == nil || !c.options.LockConfig.Enabled {
		return func() error { return nil }, true
	}

	releaseFunc, acquired := globalProcessLimiter.TryLock(name)
	if !acquired {
		return nil, false
	}

	return func() error {
		if releaseFunc != nil {
			releaseFunc()
		}
		return nil
	}, true
}

// GetLockInfo returns information about current locks
func (c *Client) GetLockInfo() map[string]LockInfo {
	return globalProcessLimiter.GetLockInfo()
}

// ClearLocks clears all locks (use with caution)
func (c *Client) ClearLocks() {
	globalProcessLimiter.ClearLocks()
}

// IsLockEnabled returns true if locking is enabled
func (c *Client) IsLockEnabled() bool {
	return c.options.LockConfig != nil && c.options.LockConfig.Enabled
}

// GetLockConfig returns the current lock configuration
func (c *Client) GetLockConfig() *LockConfig {
	return c.options.LockConfig
}

func (c *Client) notifyAuthChange(event AuthChangeEvent, session *Session) {
	c.subMu.RLock()
	defer c.subMu.RUnlock()

	for _, sub := range c.subscriptions {
		go sub.Callback(event, session)
	}
}
