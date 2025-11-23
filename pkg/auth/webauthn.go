package auth

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
)

// WebAuthn provides WebAuthn functionality with passkey support
type WebAuthn struct {
	client *Client
}

// NewWebAuthn creates a new WebAuthn instance
func NewWebAuthn(client *Client) *WebAuthn {
	return &WebAuthn{client: client}
}

// Base64URLString represents a base64url-encoded string
type Base64URLString string

// PublicKeyCredentialRpEntity represents the relying party entity
type PublicKeyCredentialRpEntity struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// PublicKeyCredentialUserEntityJSON represents the user entity for JSON
type PublicKeyCredentialUserEntityJSON struct {
	ID          Base64URLString `json:"id"`
	Name        string          `json:"name"`
	DisplayName string          `json:"displayName"`
}

// PublicKeyCredentialParameters represents cryptographic algorithm parameters
type PublicKeyCredentialParameters struct {
	Type      string `json:"type"`
	Alg        int64  `json:"alg"`
	Transports string `json:"transports,omitempty"`
}

// PublicKeyCredentialDescriptorJSON represents a credential descriptor for JSON
type PublicKeyCredentialDescriptorJSON struct {
	Type       string                `json:"type"`
	ID         Base64URLString        `json:"id"`
	Transports []string              `json:"transports,omitempty"`
}

// AuthenticatorSelectionCriteria defines authenticator selection preferences
type AuthenticatorSelectionCriteria struct {
	AuthenticatorAttachment string `json:"authenticatorAttachment,omitempty"`
	RequireResidentKey       bool   `json:"requireResidentKey,omitempty"`
	ResidentKey              string `json:"residentKey,omitempty"`
	UserVerification          string `json:"userVerification,omitempty"`
}

// PublicKeyCredentialCreationOptionsJSON represents WebAuthn creation options
type PublicKeyCredentialCreationOptionsJSON struct {
	RP                    PublicKeyCredentialRpEntity          `json:"rp"`
	User                  PublicKeyCredentialUserEntityJSON    `json:"user"`
	Challenge             Base64URLString                    `json:"challenge"`
	PubKeyCredParams      []PublicKeyCredentialParameters      `json:"pubKeyCredParams"`
	Timeout               int64                              `json:"timeout,omitempty"`
	ExcludeCredentials   []PublicKeyCredentialDescriptorJSON  `json:"excludeCredentials,omitempty"`
	AuthenticatorSelection AuthenticatorSelectionCriteria      `json:"authenticatorSelection,omitempty"`
	Hints                 []string                           `json:"hints,omitempty"`
	Attestation           string                             `json:"attestation,omitempty"`
	AttestationFormats    []string                           `json:"attestationFormats,omitempty"`
	Extensions            map[string]interface{}            `json:"extensions,omitempty"`
}

// PublicKeyCredentialRequestOptionsJSON represents WebAuthn request options
type PublicKeyCredentialRequestOptionsJSON struct {
	Challenge           Base64URLString                    `json:"challenge"`
	Timeout             int64                              `json:"timeout,omitempty"`
	RpID                string                             `json:"rpId,omitempty"`
	AllowCredentials   []PublicKeyCredentialDescriptorJSON  `json:"allowCredentials,omitempty"`
	UserVerification     string                             `json:"userVerification,omitempty"`
	Hints               []string                           `json:"hints,omitempty"`
	Extensions          map[string]interface{}            `json:"extensions,omitempty"`
}

// RegistrationResponseJSON represents a WebAuthn registration response
type RegistrationResponseJSON struct {
	ID                string                   `json:"id"`
	RawID             Base64URLString           `json:"rawId"`
	Type              string                   `json:"type"`
	Response          AttestationResponseJSON   `json:"response"`
	ClientExtensionResults *ClientExtensionResultsJSON `json:"clientExtensionResults,omitempty"`
}

// AuthenticationResponseJSON represents a WebAuthn authentication response
type AuthenticationResponseJSON struct {
	ID                string                       `json:"id"`
	RawID             Base64URLString              `json:"rawId"`
	Type              string                       `json:"type"`
	Response          AuthenticatorResponseJSON     `json:"response"`
	ClientExtensionResults *ClientExtensionResultsJSON `json:"clientExtensionResults,omitempty"`
}

// AttestationResponseJSON represents the attestation response
type AttestationResponseJSON struct {
	ClientDataJSON    Base64URLString `json:"clientDataJSON"`
	AttestationObject Base64URLString `json:"attestationObject"`
}

// AuthenticatorResponseJSON represents the authenticator response
type AuthenticatorResponseJSON struct {
	ClientDataJSON    Base64URLString `json:"clientDataJSON"`
	AuthenticatorData Base64URLString `json:"authenticatorData"`
	Signature         Base64URLString `json:"signature"`
	UserHandle        Base64URLString `json:"userHandle,omitempty"`
}

// ClientExtensionResultsJSON represents client extension results
type ClientExtensionResultsJSON struct {
	CredProps  *CredPropsJSON   `json:"credProps,omitempty"`
	AppID      *bool            `json:"appid,omitempty"`
	// Add other extensions as needed
}

// CredPropsJSON represents credential properties extension output
type CredPropsJSON struct {
	RK bool `json:"rk"`
}

// WebAuthnError represents WebAuthn-specific errors
type WebAuthnError struct {
	Message    string `json:"message"`
	Name       string `json:"name"`
	StatusCode int    `json:"statusCode,omitempty"`
}

func (e *WebAuthnError) Error() string {
	return fmt.Sprintf("WebAuthnError: %s", e.Message)
}

// IsWebAuthnError checks if an error is a WebAuthn error
func IsWebAuthnError(err error) bool {
	_, ok := err.(*WebAuthnError)
	return ok
}

// EnrollPasskey starts the passkey enrollment process
func (w *WebAuthn) EnrollPasskey(friendlyName string, rpID string, userName string, userDisplayName string) (*AuthMFAEnrollWebAuthnResponse, error) {
	session, err := w.client.GetSession()
	if err != nil {
		return nil, err
	}

	// Create WebAuthn enrollment parameters
	params := &MFAEnrollWebAuthnParams{
		FactorType:   FactorTypeWebAuthn,
		FriendlyName: friendlyName,
	}

	resp, err := w.client.requestWithAuth("POST", "/factors", map[string]interface{}{
		"factor_type":   string(params.FactorType),
		"friendly_name": params.FriendlyName,
		"webauthn": map[string]interface{}{
			"rp_id":     rpID,
			"rp_name":   friendlyName,
			"user_name": userName,
			"user_display_name": userDisplayName,
		},
	}, session.AccessToken)
	if err != nil {
		return nil, err
	}

	var enrollResp AuthMFAEnrollWebAuthnResponse
	if err := json.Unmarshal(resp, &enrollResp); err != nil {
		return nil, err
	}

	return &enrollResp, nil
}

// VerifyPasskeyVerification verifies a passkey authentication response
func (w *WebAuthn) VerifyPasskeyVerification(challengeID, factorID string, credentialResponse *AuthenticationResponseJSON) (*AuthMFAVerifyResponse, error) {
	session, err := w.client.GetSession()
	if err != nil {
		return nil, err
	}

	params := &MFAVerifyWebAuthnParams{
		FactorID:    factorID,
		ChallengeID: challengeID,
		WebAuthn: &struct {
			RPId               string                 `json:"rpId"`
			RPOrigins          []string               `json:"rpOrigins,omitempty"`
			Type               string                 `json:"type"`
			CredentialResponse map[string]interface{} `json:"credential_response"`
		}{
			Type: "request",
			CredentialResponse: map[string]interface{}{
				"id":              credentialResponse.ID,
				"rawId":           credentialResponse.RawID,
				"type":            credentialResponse.Type,
				"response":        credentialResponse.Response,
				"clientExtensionResults": credentialResponse.ClientExtensionResults,
			},
		},
	}

	resp, err := w.client.requestWithAuth("POST", "/factors/verify", params, session.AccessToken)
	if err != nil {
		return nil, err
	}

	var verifyResp AuthMFAVerifyResponse
	if err := json.Unmarshal(resp, &verifyResp); err != nil {
		return nil, err
	}

	return &verifyResp, nil
}

// CreateCredentialOptions creates WebAuthn credential creation options
func (w *WebAuthn) CreateCredentialOptions(challenge string, rpID, rpName, userID, userName, userDisplayName string, requireResidentKey bool) (*PublicKeyCredentialCreationOptionsJSON, error) {
	// Convert userID to base64url
	userIDBase64 := Base64URLString(base64.RawURLEncoding.EncodeToString([]byte(userID)))

	options := &PublicKeyCredentialCreationOptionsJSON{
		RP: PublicKeyCredentialRpEntity{
			ID:   rpID,
			Name: rpName,
		},
		User: PublicKeyCredentialUserEntityJSON{
			ID:          userIDBase64,
			Name:        userName,
			DisplayName: userDisplayName,
		},
		Challenge: Base64URLString(challenge),
		PubKeyCredParams: []PublicKeyCredentialParameters{
			{Type: "public-key", Alg: -7, Transports: "internal"},
			{Type: "public-key", Alg: -257, Transports: "internal"},
		},
		Timeout: 60000, // 60 seconds
		AuthenticatorSelection: AuthenticatorSelectionCriteria{
			AuthenticatorAttachment: "platform",
			RequireResidentKey:      requireResidentKey,
			ResidentKey:            "required",
			UserVerification:        "required",
		},
		Attestation: "none", // For privacy
		Hints: []string{"client-device"},
	}

	return options, nil
}

// GetCredentialOptions creates WebAuthn credential request options
func (w *WebAuthn) GetCredentialOptions(challenge string, rpID string, allowedCredentials []string, userVerification string) (*PublicKeyCredentialRequestOptionsJSON, error) {
	// Convert allowed credentials to descriptor format
	var allowCredentials []PublicKeyCredentialDescriptorJSON
	for _, credID := range allowedCredentials {
		allowCredentials = append(allowCredentials, PublicKeyCredentialDescriptorJSON{
			Type: "public-key",
			ID:   Base64URLString(credID),
			Transports: []string{"internal", "hybrid", "usb", "nfc", "ble"},
		})
	}

	options := &PublicKeyCredentialRequestOptionsJSON{
		Challenge:         Base64URLString(challenge),
		RpID:              rpID,
		AllowCredentials:  allowCredentials,
		UserVerification:  userVerification,
		Timeout:           60000, // 60 seconds
		Hints:             []string{"client-device"},
	}

	return options, nil
}

// ParseClientDataJSON parses WebAuthn client data JSON
func (w *WebAuthn) ParseClientDataJSON(clientDataJSON Base64URLString) (map[string]interface{}, error) {
	data, err := base64.RawURLEncoding.DecodeString(string(clientDataJSON))
	if err != nil {
		return nil, fmt.Errorf("failed to decode clientDataJSON: %w", err)
	}

	var clientData map[string]interface{}
	if err := json.Unmarshal(data, &clientData); err != nil {
		return nil, fmt.Errorf("failed to parse clientDataJSON: %w", err)
	}

	return clientData, nil
}

// ValidateClientData validates WebAuthn client data
func (w *WebAuthn) ValidateClientData(clientData map[string]interface{}, expectedChallenge, expectedOrigin, expectedRPID string) error {
	challenge, ok := clientData["challenge"].(string)
	if !ok || challenge != expectedChallenge {
		return &WebAuthnError{
			Message:    "invalid challenge",
			Name:       "InvalidChallengeError",
			StatusCode: 400,
		}
	}

	origin, ok := clientData["origin"].(string)
	if !ok || origin != expectedOrigin {
		return &WebAuthnError{
			Message:    "invalid origin",
			Name:       "InvalidOriginError",
			StatusCode: 400,
		}
	}

	// Validate type
	authType, ok := clientData["type"].(string)
	if !ok || (authType != "webauthn.create" && authType != "webauthn.get") {
		return &WebAuthnError{
			Message:    "invalid type",
			Name:       "InvalidTypeError",
			StatusCode: 400,
		}
	}

	return nil
}

// ExtractCredentialID extracts credential ID from WebAuthn response
func (w *WebAuthn) ExtractCredentialID(credentialResponse interface{}) (string, error) {
	cred, ok := credentialResponse.(map[string]interface{})
	if !ok {
		return "", &WebAuthnError{
			Message:    "invalid credential response format",
			Name:       "InvalidCredentialResponseError",
			StatusCode: 400,
		}
	}

	id, ok := cred["id"].(string)
	if !ok {
		return "", &WebAuthnError{
			Message:    "missing credential ID",
			Name:       "MissingCredentialIDError",
			StatusCode: 400,
		}
	}

	return id, nil
}

// IsPasskey checks if a credential is a passkey (resident key)
func (w *WebAuthn) IsPasskey(clientExtensionResults *ClientExtensionResultsJSON) bool {
	return clientExtensionResults != nil && clientExtensionResults.CredProps != nil && clientExtensionResults.CredProps.RK
}

// GetAuthenticatorAttachment determines the authenticator attachment
func (w *WebAuthn) GetAuthenticatorAttachment(authenticatorData string) (string, error) {
	// Decode authenticator data
	data, err := base64.RawURLEncoding.DecodeString(authenticatorData)
	if err != nil {
		return "", fmt.Errorf("failed to decode authenticator data: %w", err)
	}

	if len(data) < 37 {
		return "", fmt.Errorf("authenticator data too short")
	}

	// Byte 2: Flags (bit 0 is User Present, bit 2 is User Verified, bit 6 is Attested Credential Data)
	flags := data[32]

	// Byte 4-5: Signature counter (little-endian)
	// Byte 6+: AAGUID (Authenticator Attestation Globally Unique Identifier)
	if len(data) < 6+16 {
		return "", fmt.Errorf("authenticator data too short for AAGUID")
	}

	// AAGUID bytes 6-21
	aaguid := data[6:22]

	// Check if AAGUID indicates platform authenticator
	// This is a simplified check - in practice, you'd want to maintain a registry
	if len(aaguid) == 16 {
		// Check if it's a known platform authenticator AAGUID
		// This is where you'd check against known authenticator AAGUIDs
		// For this implementation, we'll make a basic assumption
		allZeros := true
		for _, b := range aaguid {
			if b != 0 {
				allZeros = false
				break
			}
		}

		if allZeros {
			return "platform", nil
		}
	}

	// Check flags to infer attachment
	if flags&0x40 != 0 { // Attested Credential Data flag
		// Presence of Attested Credential Data might indicate platform authenticator
		return "platform", nil
	}

	return "cross-platform", nil
}