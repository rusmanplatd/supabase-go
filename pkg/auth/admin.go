package auth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// AdminAPI provides admin-level user management operations
type AdminAPI struct {
	client *Client
	MFA    *AdminMFAApi
}

// ListUsersParams contains parameters for listing users
type ListUsersParams struct {
	Page    int `json:"page,omitempty"`
	PerPage int `json:"per_page,omitempty"`
}

// UserListResponse represents the response from listing users
type UserListResponse struct {
	Users    []User     `json:"users"`
	Aud      string     `json:"aud"`
	NextPage *int       `json:"nextPage,omitempty"`
	LastPage int        `json:"lastPage"`
	Total    int        `json:"total"`
	Error    *AuthError `json:"error,omitempty"`
}

// AdminUserAttributes contains attributes for admin user operations
type AdminUserAttributes struct {
	Email        string                 `json:"email,omitempty"`
	Phone        string                 `json:"phone,omitempty"`
	Password     string                 `json:"password,omitempty"`
	EmailConfirm bool                   `json:"email_confirm,omitempty"`
	PhoneConfirm bool                   `json:"phone_confirm,omitempty"`
	UserMetadata map[string]interface{} `json:"user_metadata,omitempty"`
	AppMetadata  map[string]interface{} `json:"app_metadata,omitempty"`
	BanDuration  string                 `json:"ban_duration,omitempty"`
}

// InviteOptions contains options for inviting a user
type InviteOptions struct {
	Data       map[string]interface{} `json:"data,omitempty"`
	RedirectTo string                 `json:"redirect_to,omitempty"`
}

// GenerateLinkParams contains parameters for generating auth links
type GenerateLinkParams struct {
	Type       string                 `json:"type"` // "signup", "magiclink", "recovery", "invite"
	Email      string                 `json:"email"`
	Password   string                 `json:"password,omitempty"`
	Data       map[string]interface{} `json:"data,omitempty"`
	RedirectTo string                 `json:"redirect_to,omitempty"`
}

// GenerateLinkResponse represents the response from generating a link
type GenerateLinkResponse struct {
	ActionLink       string     `json:"action_link"`
	EmailOTP         string     `json:"email_otp"`
	HashedToken      string     `json:"hashed_token"`
	RedirectTo       string     `json:"redirect_to"`
	VerificationType string     `json:"verification_type"`
	Error            *AuthError `json:"error,omitempty"`
}

// ListUsers retrieves a list of users (admin only)
func (a *AdminAPI) ListUsers(params *ListUsersParams) (*UserListResponse, error) {
	if params == nil {
		params = &ListUsersParams{Page: 1, PerPage: 50}
	}

	url := fmt.Sprintf("%s/admin/users?page=%d&per_page=%d", a.client.url, params.Page, params.PerPage)

	resp, err := a.client.requestWithAuth("GET", url, nil, "")
	if err != nil {
		return nil, err
	}

	var result struct {
		Users []User `json:"users"`
		Aud   string `json:"aud"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}

	return &UserListResponse{
		Users: result.Users,
		Aud:   result.Aud,
	}, nil
}

// GetUserById retrieves a user by ID (admin only)
func (a *AdminAPI) GetUserById(uid string) (*UserResponse, error) {
	url := fmt.Sprintf("%s/admin/users/%s", a.client.url, uid)

	resp, err := a.client.requestWithAuth("GET", url, nil, "")
	if err != nil {
		return nil, err
	}

	var user User
	if err := json.Unmarshal(resp, &user); err != nil {
		return nil, err
	}

	return &UserResponse{User: &user}, nil
}

// CreateUser creates a new user (admin only)
func (a *AdminAPI) CreateUser(attributes *AdminUserAttributes) (*UserResponse, error) {
	url := fmt.Sprintf("%s/admin/users", a.client.url)

	resp, err := a.client.requestWithAuth("POST", url, attributes, "")
	if err != nil {
		return nil, err
	}

	var user User
	if err := json.Unmarshal(resp, &user); err != nil {
		return nil, err
	}

	return &UserResponse{User: &user}, nil
}

// UpdateUserById updates a user by ID (admin only)
func (a *AdminAPI) UpdateUserById(uid string, attributes *AdminUserAttributes) (*UserResponse, error) {
	url := fmt.Sprintf("%s/admin/users/%s", a.client.url, uid)

	resp, err := a.client.requestWithAuth("PUT", url, attributes, "")
	if err != nil {
		return nil, err
	}

	var user User
	if err := json.Unmarshal(resp, &user); err != nil {
		return nil, err
	}

	return &UserResponse{User: &user}, nil
}

// DeleteUser deletes a user (admin only)
func (a *AdminAPI) DeleteUser(id string, shouldSoftDelete bool) (*UserResponse, error) {
	url := fmt.Sprintf("%s/admin/users/%s", a.client.url, id)

	payload := map[string]bool{
		"should_soft_delete": shouldSoftDelete,
	}

	resp, err := a.client.requestWithAuth("DELETE", url, payload, "")
	if err != nil {
		return nil, err
	}

	var user User
	if err := json.Unmarshal(resp, &user); err != nil {
		return nil, err
	}

	return &UserResponse{User: &user}, nil
}

// InviteUserByEmail sends an invite email to a user (admin only)
func (a *AdminAPI) InviteUserByEmail(email string, options *InviteOptions) (*UserResponse, error) {
	if options == nil {
		options = &InviteOptions{}
	}

	payload := map[string]interface{}{
		"email": email,
	}
	if options.Data != nil {
		payload["data"] = options.Data
	}

	url := fmt.Sprintf("%s/invite", a.client.url)
	if options.RedirectTo != "" {
		url += "?redirect_to=" + options.RedirectTo
	}

	resp, err := a.client.requestWithAuth("POST", url, payload, "")
	if err != nil {
		return nil, err
	}

	var user User
	if err := json.Unmarshal(resp, &user); err != nil {
		return nil, err
	}

	return &UserResponse{User: &user}, nil
}

// GenerateLink generates an auth link (admin only)
func (a *AdminAPI) GenerateLink(params *GenerateLinkParams) (*GenerateLinkResponse, error) {
	url := fmt.Sprintf("%s/admin/generate_link", a.client.url)

	resp, err := a.client.requestWithAuth("POST", url, params, "")
	if err != nil {
		return nil, err
	}

	var result GenerateLinkResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// requestWithAuth is a helper method that uses the client's auth token
func (a *AdminAPI) requestWithAuth(method, url string, body interface{}, token string) ([]byte, error) {
	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", a.client.apiKey)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", a.client.apiKey))

	for k, v := range a.client.headers {
		req.Header.Set(k, v)
	}

	resp, err := a.client.httpClient.Do(req)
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

// AdminMFAApi provides admin-level MFA operations
type AdminMFAApi struct {
	client *Client
}

// ListFactors lists all MFA factors associated with a user (admin only)
func (a *AdminMFAApi) ListFactors(params AuthMFAAdminListFactorsParams) (*AuthMFAAdminListFactorsResponse, error) {
	url := fmt.Sprintf("%s/admin/users/%s/factors", a.client.url, params.UserID)

	resp, err := a.client.requestWithAuth("GET", url, nil, "")
	if err != nil {
		return nil, err
	}

	var result AuthMFAAdminListFactorsResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// DeleteFactor deletes an MFA factor for a user (admin only)
// This will log the user out of all active sessions if the deleted factor was verified
func (a *AdminMFAApi) DeleteFactor(params AuthMFAAdminDeleteFactorParams) (*AuthMFAAdminDeleteFactorResponse, error) {
	url := fmt.Sprintf("%s/admin/users/%s/factors/%s", a.client.url, params.UserID, params.ID)

	resp, err := a.client.requestWithAuth("DELETE", url, nil, "")
	if err != nil {
		return nil, err
	}

	var result AuthMFAAdminDeleteFactorResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}
