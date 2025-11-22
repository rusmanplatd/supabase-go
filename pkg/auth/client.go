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
		}
	}

	if options.HTTPClient == nil {
		options.HTTPClient = &http.Client{Timeout: 30 * time.Second}
	}

	client := &Client{
		url:           url,
		apiKey:        apiKey,
		httpClient:    options.HTTPClient,
		headers:       options.Headers,
		subscriptions: make(map[string]*Subscription),
		refreshStop:   make(chan struct{}),
		options:       options,
	}

	// Initialize Admin API
	client.Admin = &AdminAPI{
		client: client,
		MFA:    &AdminMFAApi{client: client},
	}

	// Initialize MFA API
	client.MFA = &MFAApi{client: client}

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

	// Parse response which may include weak_password field
	var result struct {
		User         *User         `json:"user,omitempty"`
		Session      *Session      `json:"session,omitempty"`
		WeakPassword *WeakPassword `json:"weak_password,omitempty"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}

	authResp := &AuthTokenResponsePassword{
		User:         result.User,
		Session:      result.Session,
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

	if c.currentSession == nil {
		return nil, ErrSessionNotFound
	}

	// Check if session is expired
	if time.Now().Unix() > c.currentSession.ExpiresAt {
		return nil, ErrInvalidToken
	}

	return c.currentSession, nil
}

// GetUser returns the current user
func (c *Client) GetUser() (*User, error) {
	session, err := c.GetSession()
	if err != nil {
		return nil, err
	}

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

// RefreshSession refreshes the current session
func (c *Client) RefreshSession(refreshToken string) (*AuthResponse, error) {
	resp, err := c.request("POST", "/token?grant_type=refresh_token", map[string]string{
		"refresh_token": refreshToken,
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
		c.notifyAuthChange(TokenRefreshed, authResp.Session)
	}

	return &authResp, nil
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
	return c.requestWithAuth(method, path, body, "")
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
	c.sessionMu.Lock()
	c.currentSession = session
	c.sessionMu.Unlock()
}

func (c *Client) clearSession() {
	c.sessionMu.Lock()
	c.currentSession = nil
	c.sessionMu.Unlock()
}

func (c *Client) notifyAuthChange(event AuthChangeEvent, session *Session) {
	c.subMu.RLock()
	defer c.subMu.RUnlock()

	for _, sub := range c.subscriptions {
		go sub.Callback(event, session)
	}
}
