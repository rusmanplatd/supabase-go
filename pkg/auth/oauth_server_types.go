package auth

// OAuth Server API types for OAuth 2.1 authorization server

// OAuthAuthorizationDetailsResponse represents authorization request details
type OAuthAuthorizationDetailsResponse struct {
	ClientID     string                 `json:"client_id"`
	RedirectURI  string                 `json:"redirect_uri"`
	Scope        string                 `json:"scope"`
	State        string                 `json:"state,omitempty"`
	ResponseType string                 `json:"response_type"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
	Error        *AuthError             `json:"error,omitempty"`
}

// OAuthConsentParams contains parameters for approving/denying authorization
type OAuthConsentParams struct {
	Challenge string   `json:"challenge"` // The authorization challenge
	Scope     []string `json:"scope,omitempty"`
}

// OAuthConsentResponse represents the response from consent operations
type OAuthConsentResponse struct {
	RedirectTo string     `json:"redirect_to"`
	Error      *AuthError `json:"error,omitempty"`
}

// OAuthGrant represents an OAuth grant
type OAuthGrant struct {
	ID          string   `json:"id"`
	ClientID    string   `json:"client_id"`
	Scope       []string `json:"scope"`
	CreatedAt   string   `json:"created_at"`
	UpdatedAt   string   `json:"updated_at"`
	Description string   `json:"description,omitempty"`
}

// OAuthGrantsResponse represents the list of OAuth grants
type OAuthGrantsResponse struct {
	Grants []OAuthGrant `json:"grants"`
	Error  *AuthError   `json:"error,omitempty"`
}

// OAuthRevokeGrantParams contains parameters for revoking a grant
type OAuthRevokeGrantParams struct {
	GrantID string `json:"grant_id"`
}

// OAuthRevokeGrantResponse represents the response from revoking a grant
type OAuthRevokeGrantResponse struct {
	Success bool       `json:"success"`
	Error   *AuthError `json:"error,omitempty"`
}
