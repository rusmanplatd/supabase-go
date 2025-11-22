package auth

import (
	"encoding/json"
	"fmt"
)

// OAuthServerApi provides OAuth 2.1 authorization server operations
// Only relevant when the OAuth 2.1 server is enabled in Supabase Auth
type OAuthServerApi struct {
	client *Client
}

// GetAuthorizationDetails retrieves details about an authorization request
// Used on the consent page to display information about the authorization request
func (o *OAuthServerApi) GetAuthorizationDetails(challenge string) (*OAuthAuthorizationDetailsResponse, error) {
	session, err := o.client.GetSession()
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("/oauth/authorize?challenge=%s", challenge)
	resp, err := o.client.requestWithAuth("GET", endpoint, nil, session.AccessToken)
	if err != nil {
		return nil, err
	}

	var details OAuthAuthorizationDetailsResponse
	if err := json.Unmarshal(resp, &details); err != nil {
		return nil, err
	}

	return &details, nil
}

// ApproveAuthorization approves an authorization request
// Called when the user approves the consent on the consent page
func (o *OAuthServerApi) ApproveAuthorization(params OAuthConsentParams) (*OAuthConsentResponse, error) {
	session, err := o.client.GetSession()
	if err != nil {
		return nil, err
	}

	payload := map[string]interface{}{
		"challenge": params.Challenge,
	}
	if len(params.Scope) > 0 {
		payload["scope"] = params.Scope
	}

	resp, err := o.client.requestWithAuth("POST", "/oauth/authorize/approve", payload, session.AccessToken)
	if err != nil {
		return nil, err
	}

	var consentResp OAuthConsentResponse
	if err := json.Unmarshal(resp, &consentResp); err != nil {
		return nil, err
	}

	return &consentResp, nil
}

// DenyAuthorization denies an authorization request
// Called when the user denies the consent on the consent page
func (o *OAuthServerApi) DenyAuthorization(challenge string) (*OAuthConsentResponse, error) {
	session, err := o.client.GetSession()
	if err != nil {
		return nil, err
	}

	payload := map[string]interface{}{
		"challenge": challenge,
	}

	resp, err := o.client.requestWithAuth("POST", "/oauth/authorize/deny", payload, session.AccessToken)
	if err != nil {
		return nil, err
	}

	var consentResp OAuthConsentResponse
	if err := json.Unmarshal(resp, &consentResp); err != nil {
		return nil, err
	}

	return &consentResp, nil
}

// ListGrants retrieves the list of OAuth grants for the current user
// Shows all applications that have been granted access
func (o *OAuthServerApi) ListGrants() (*OAuthGrantsResponse, error) {
	session, err := o.client.GetSession()
	if err != nil {
		return nil, err
	}

	resp, err := o.client.requestWithAuth("GET", "/oauth/grants", nil, session.AccessToken)
	if err != nil {
		return nil, err
	}

	var grantsResp OAuthGrantsResponse
	if err := json.Unmarshal(resp, &grantsResp); err != nil {
		return nil, err
	}

	return &grantsResp, nil
}

// RevokeGrant revokes an OAuth grant
// Removes access for a specific application
func (o *OAuthServerApi) RevokeGrant(params OAuthRevokeGrantParams) (*OAuthRevokeGrantResponse, error) {
	session, err := o.client.GetSession()
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("/oauth/grants/%s", params.GrantID)
	resp, err := o.client.requestWithAuth("DELETE", endpoint, nil, session.AccessToken)
	if err != nil {
		return nil, err
	}

	var revokeResp OAuthRevokeGrantResponse
	if err := json.Unmarshal(resp, &revokeResp); err != nil {
		return nil, err
	}

	return &revokeResp, nil
}
