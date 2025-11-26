package auth

import (
	"encoding/json"
	"fmt"
)

// MFAApi provides Multi-Factor Authentication operations
type MFAApi struct {
	client   *Client
	WebAuthn *WebAuthn
}

// Enroll starts the enrollment process for a new MFA factor
// Returns different response types based on the factor type
func (m *MFAApi) Enroll(params interface{}) (interface{}, error) {
	session, err := m.client.GetSession()
	if err != nil {
		return nil, err
	}

	var endpoint string
	var payload map[string]interface{}

	switch p := params.(type) {
	case MFAEnrollTOTPParams:
		endpoint = "/factors"
		payload = map[string]interface{}{
			"factor_type":   string(p.FactorType),
			"friendly_name": p.FriendlyName,
			"issuer":        p.Issuer,
		}
	case MFAEnrollPhoneParams:
		endpoint = "/factors"
		payload = map[string]interface{}{
			"factor_type":   string(p.FactorType),
			"friendly_name": p.FriendlyName,
			"phone":         p.Phone,
		}
	case MFAEnrollWebAuthnParams:
		endpoint = "/factors"
		payload = map[string]interface{}{
			"factor_type":   string(p.FactorType),
			"friendly_name": p.FriendlyName,
		}
	default:
		return nil, fmt.Errorf("invalid MFA enrollment parameters type")
	}

	resp, err := m.client.requestWithAuth("POST", endpoint, payload, session.AccessToken)
	if err != nil {
		return nil, err
	}

	// Parse response based on factor type
	var factorType FactorType
	switch p := params.(type) {
	case MFAEnrollTOTPParams:
		factorType = p.FactorType
	case MFAEnrollPhoneParams:
		factorType = p.FactorType
	case MFAEnrollWebAuthnParams:
		factorType = p.FactorType
	}

	switch factorType {
	case FactorTypeTOTP:
		var totpResp AuthMFAEnrollTOTPResponse
		if err := json.Unmarshal(resp, &totpResp); err != nil {
			return nil, err
		}
		return &totpResp, nil
	case FactorTypePhone:
		var phoneResp AuthMFAEnrollPhoneResponse
		if err := json.Unmarshal(resp, &phoneResp); err != nil {
			return nil, err
		}
		return &phoneResp, nil
	case FactorTypeWebAuthn:
		var webauthnResp AuthMFAEnrollWebAuthnResponse
		if err := json.Unmarshal(resp, &webauthnResp); err != nil {
			return nil, err
		}
		return &webauthnResp, nil
	default:
		return nil, fmt.Errorf("unknown factor type: %s", factorType)
	}
}

// Challenge prepares a challenge used to verify that a user has access to an MFA factor
func (m *MFAApi) Challenge(params interface{}) (interface{}, error) {
	session, err := m.client.GetSession()
	if err != nil {
		return nil, err
	}

	var factorID string
	var payload map[string]interface{}

	switch p := params.(type) {
	case MFAChallengeTOTPParams:
		factorID = p.FactorID
		payload = map[string]interface{}{}
	case MFAChallengePhoneParams:
		factorID = p.FactorID
		payload = map[string]interface{}{
			"channel": p.Channel,
		}
	case MFAChallengeWebAuthnParams:
		factorID = p.FactorID
		payload = map[string]interface{}{
			"webauthn": p.WebAuthn,
		}
	default:
		return nil, fmt.Errorf("invalid MFA challenge parameters type")
	}

	endpoint := fmt.Sprintf("/factors/%s/challenge", factorID)
	resp, err := m.client.requestWithAuth("POST", endpoint, payload, session.AccessToken)
	if err != nil {
		return nil, err
	}

	// Parse the response to determine factor type
	var baseResp struct {
		Type FactorType `json:"type"`
	}
	if err := json.Unmarshal(resp, &baseResp); err != nil {
		return nil, err
	}

	switch baseResp.Type {
	case FactorTypeTOTP:
		var totpResp AuthMFAChallengeTOTPResponse
		if err := json.Unmarshal(resp, &totpResp); err != nil {
			return nil, err
		}
		return &totpResp, nil
	case FactorTypePhone:
		var phoneResp AuthMFAChallengePhoneResponse
		if err := json.Unmarshal(resp, &phoneResp); err != nil {
			return nil, err
		}
		return &phoneResp, nil
	case FactorTypeWebAuthn:
		var webauthnResp AuthMFAChallengeWebAuthnResponse
		if err := json.Unmarshal(resp, &webauthnResp); err != nil {
			return nil, err
		}
		return &webauthnResp, nil
	default:
		return nil, fmt.Errorf("unknown factor type in response: %s", baseResp.Type)
	}
}

// Verify verifies a code against a challenge
func (m *MFAApi) Verify(params interface{}) (*AuthMFAVerifyResponse, error) {
	session, err := m.client.GetSession()
	if err != nil {
		return nil, err
	}

	var factorID, challengeID string
	var payload map[string]interface{}

	switch p := params.(type) {
	case MFAVerifyTOTPParams:
		factorID = p.FactorID
		challengeID = p.ChallengeID
		payload = map[string]interface{}{
			"code": p.Code,
		}
	case MFAVerifyPhoneParams:
		factorID = p.FactorID
		challengeID = p.ChallengeID
		payload = map[string]interface{}{
			"code": p.Code,
		}
	case MFAVerifyWebAuthnParams:
		factorID = p.FactorID
		challengeID = p.ChallengeID
		payload = map[string]interface{}{
			"webauthn": p.WebAuthn,
		}
	default:
		return nil, fmt.Errorf("invalid MFA verify parameters type")
	}

	endpoint := fmt.Sprintf("/factors/%s/verify", factorID)
	payload["challenge_id"] = challengeID

	resp, err := m.client.requestWithAuth("POST", endpoint, payload, session.AccessToken)
	if err != nil {
		return nil, err
	}

	var verifyResp AuthMFAVerifyResponse
	if err := json.Unmarshal(resp, &verifyResp); err != nil {
		return nil, err
	}

	// Update the session with new tokens
	if verifyResp.AccessToken != "" && verifyResp.RefreshToken != "" {
		newSession := &Session{
			AccessToken:  verifyResp.AccessToken,
			TokenType:    verifyResp.TokenType,
			ExpiresIn:    verifyResp.ExpiresIn,
			RefreshToken: verifyResp.RefreshToken,
			User:         *verifyResp.User,
		}
		m.client.saveSession(newSession)
		m.client.notifyAuthChange(SignedIn, newSession)
	}

	return &verifyResp, nil
}

// Unenroll removes an MFA factor
func (m *MFAApi) Unenroll(params MFAUnenrollParams) (*AuthMFAUnenrollResponse, error) {
	session, err := m.client.GetSession()
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("/factors/%s", params.FactorID)
	resp, err := m.client.requestWithAuth("DELETE", endpoint, nil, session.AccessToken)
	if err != nil {
		return nil, err
	}

	var unenrollResp AuthMFAUnenrollResponse
	if err := json.Unmarshal(resp, &unenrollResp); err != nil {
		return nil, err
	}

	return &unenrollResp, nil
}

// ChallengeAndVerify is a helper method that creates a challenge and immediately verifies it
// This is useful for TOTP where you have the code ready
func (m *MFAApi) ChallengeAndVerify(params MFAChallengeAndVerifyParams) (*AuthMFAVerifyResponse, error) {
	// First create a challenge
	challengeParams := MFAChallengeTOTPParams{
		FactorID: params.FactorID,
	}

	challengeResp, err := m.Challenge(challengeParams)
	if err != nil {
		return nil, err
	}

	// Extract challenge ID
	var challengeID string
	switch resp := challengeResp.(type) {
	case *AuthMFAChallengeTOTPResponse:
		challengeID = resp.ID
	default:
		return nil, fmt.Errorf("unexpected challenge response type")
	}

	// Now verify with the code
	verifyParams := MFAVerifyTOTPParams{
		FactorID:    params.FactorID,
		ChallengeID: challengeID,
		Code:        params.Code,
	}

	return m.Verify(verifyParams)
}

// ListFactors returns the list of MFA factors enabled for this user
func (m *MFAApi) ListFactors() (*AuthMFAListFactorsResponse, error) {
	session, err := m.client.GetSession()
	if err != nil {
		return nil, err
	}

	resp, err := m.client.requestWithAuth("GET", "/factors", nil, session.AccessToken)
	if err != nil {
		return nil, err
	}

	var listResp AuthMFAListFactorsResponse
	if err := json.Unmarshal(resp, &listResp); err != nil {
		return nil, err
	}

	// Organize factors by type
	listResp.TOTP = []Factor{}
	listResp.Phone = []Factor{}
	listResp.WebAuthn = []Factor{}

	for _, factor := range listResp.All {
		switch factor.FactorType {
		case FactorTypeTOTP:
			listResp.TOTP = append(listResp.TOTP, factor)
		case FactorTypePhone:
			listResp.Phone = append(listResp.Phone, factor)
		case FactorTypeWebAuthn:
			listResp.WebAuthn = append(listResp.WebAuthn, factor)
		}
	}

	return &listResp, nil
}

// ListFactorsWithToken returns the list of MFA factors using a specific access token
// This is useful during signin when you have tokens but haven't saved the session yet
func (m *MFAApi) ListFactorsWithToken(accessToken string) (*AuthMFAListFactorsResponse, error) {
	if accessToken == "" {
		return nil, fmt.Errorf("access token is required")
	}

	resp, err := m.client.requestWithAuth("GET", "/factors", nil, accessToken)
	if err != nil {
		return nil, err
	}

	var listResp AuthMFAListFactorsResponse
	if err := json.Unmarshal(resp, &listResp); err != nil {
		return nil, err
	}

	// Organize factors by type
	listResp.TOTP = []Factor{}
	listResp.Phone = []Factor{}
	listResp.WebAuthn = []Factor{}

	for _, factor := range listResp.All {
		switch factor.FactorType {
		case FactorTypeTOTP:
			listResp.TOTP = append(listResp.TOTP, factor)
		case FactorTypePhone:
			listResp.Phone = append(listResp.Phone, factor)
		case FactorTypeWebAuthn:
			listResp.WebAuthn = append(listResp.WebAuthn, factor)
		}
	}

	return &listResp, nil
}

// GetAuthenticatorAssuranceLevel returns the Authenticator Assurance Level (AAL) for the active session
func (m *MFAApi) GetAuthenticatorAssuranceLevel() (*AuthMFAGetAuthenticatorAssuranceLevelResponse, error) {
	session, err := m.client.GetSession()
	if err != nil {
		return nil, err
	}

	resp, err := m.client.requestWithAuth("GET", "/aal", nil, session.AccessToken)
	if err != nil {
		return nil, err
	}

	var aalResp AuthMFAGetAuthenticatorAssuranceLevelResponse
	if err := json.Unmarshal(resp, &aalResp); err != nil {
		return nil, err
	}

	return &aalResp, nil
}

// EnrollPasskey enrolls a new passkey for the user
func (m *MFAApi) EnrollPasskey(friendlyName, rpID, userName, userDisplayName string) (*AuthMFAEnrollWebAuthnResponse, error) {
	return m.WebAuthn.EnrollPasskey(friendlyName, rpID, userName, userDisplayName)
}

// ChallengePasskey creates a passkey authentication challenge
func (m *MFAApi) ChallengePasskey(factorID, rpID string, allowedCredentials []string) (*AuthMFAChallengeWebAuthnResponse, error) {
	session, err := m.client.GetSession()
	if err != nil {
		return nil, err
	}

	// Create challenge using existing Challenge method with WebAuthn params
	challengeParams := &MFAChallengeWebAuthnParams{
		FactorID: factorID,
		WebAuthn: &struct {
			RPId      string   `json:"rpId"`
			RPOrigins []string `json:"rpOrigins,omitempty"`
		}{
			RPId: rpID,
		},
	}

	resp, err := m.client.requestWithAuth("POST", "/factors/challenge", challengeParams, session.AccessToken)
	if err != nil {
		return nil, err
	}

	var challengeResp AuthMFAChallengeWebAuthnResponse
	if err := json.Unmarshal(resp, &challengeResp); err != nil {
		return nil, err
	}

	return &challengeResp, nil
}

// VerifyPasskey verifies a passkey authentication response
func (m *MFAApi) VerifyPasskey(challengeID, factorID string, credentialResponse *AuthenticationResponseJSON) (*AuthMFAVerifyResponse, error) {
	return m.WebAuthn.VerifyPasskeyVerification(challengeID, factorID, credentialResponse)
}

// CreatePasskeyOptions creates WebAuthn options for passkey creation
func (m *MFAApi) CreatePasskeyOptions(challenge, rpID, rpName, userID, userName, userDisplayName string, requireResidentKey bool) (*PublicKeyCredentialCreationOptionsJSON, error) {
	return m.WebAuthn.CreateCredentialOptions(challenge, rpID, rpName, userID, userName, userDisplayName, requireResidentKey)
}

// GetPasskeyOptions creates WebAuthn options for passkey authentication
func (m *MFAApi) GetPasskeyOptions(challenge, rpID string, allowedCredentials []string, userVerification string) (*PublicKeyCredentialRequestOptionsJSON, error) {
	return m.WebAuthn.GetCredentialOptions(challenge, rpID, allowedCredentials, userVerification)
}

// ParseWebAuthnClientData parses WebAuthn client data JSON
func (m *MFAApi) ParseWebAuthnClientData(clientDataJSON string) (map[string]interface{}, error) {
	return m.WebAuthn.ParseClientDataJSON(Base64URLString(clientDataJSON))
}

// ValidateWebAuthnClientData validates WebAuthn client data
func (m *MFAApi) ValidateWebAuthnClientData(clientData map[string]interface{}, expectedChallenge, expectedOrigin, expectedRPID string) error {
	return m.WebAuthn.ValidateClientData(clientData, expectedChallenge, expectedOrigin, expectedRPID)
}

// IsPasskey checks if a credential is a passkey (resident key)
func (m *MFAApi) IsPasskey(clientExtensionResults *ClientExtensionResultsJSON) bool {
	return m.WebAuthn.IsPasskey(clientExtensionResults)
}

// GetAuthenticatorAttachment determines the authenticator attachment type
func (m *MFAApi) GetAuthenticatorAttachment(authenticatorData string) (string, error) {
	return m.WebAuthn.GetAuthenticatorAttachment(authenticatorData)
}
