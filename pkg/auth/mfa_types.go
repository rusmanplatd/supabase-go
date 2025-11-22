package auth

// MFA-related types will be defined here
// This file contains all types related to Multi-Factor Authentication

// FactorType represents the type of MFA factor
type FactorType string

const (
	FactorTypeTOTP     FactorType = "totp"
	FactorTypePhone    FactorType = "phone"
	FactorTypeWebAuthn FactorType = "webauthn"
)

// FactorVerificationStatus represents the verification status of a factor
type FactorVerificationStatus string

const (
	FactorStatusVerified   FactorVerificationStatus = "verified"
	FactorStatusUnverified FactorVerificationStatus = "unverified"
)

// Factor represents an MFA factor
type Factor struct {
	ID           string                   `json:"id"`
	FriendlyName string                   `json:"friendly_name,omitempty"`
	FactorType   FactorType               `json:"factor_type"`
	Status       FactorVerificationStatus `json:"status"`
	CreatedAt    string                   `json:"created_at"`
	UpdatedAt    string                   `json:"updated_at"`
}

// AuthenticatorAssuranceLevel represents the AAL level
type AuthenticatorAssuranceLevel string

const (
	AAL1 AuthenticatorAssuranceLevel = "aal1"
	AAL2 AuthenticatorAssuranceLevel = "aal2"
)

// MFAEnrollTOTPParams contains parameters for TOTP enrollment
type MFAEnrollTOTPParams struct {
	FactorType   FactorType `json:"factorType"` // Must be "totp"
	FriendlyName string     `json:"friendlyName,omitempty"`
	Issuer       string     `json:"issuer,omitempty"` // Domain which the user is enrolled with
}

// MFAEnrollPhoneParams contains parameters for phone MFA enrollment
type MFAEnrollPhoneParams struct {
	FactorType   FactorType `json:"factorType"` // Must be "phone"
	FriendlyName string     `json:"friendlyName,omitempty"`
	Phone        string     `json:"phone"` // Phone number in E.164 format
}

// MFAEnrollWebAuthnParams contains parameters for WebAuthn enrollment
type MFAEnrollWebAuthnParams struct {
	FactorType   FactorType `json:"factorType"` // Must be "webauthn"
	FriendlyName string     `json:"friendlyName,omitempty"`
}

// MFAEnrollParams is a union type for MFA enrollment parameters
type MFAEnrollParams interface {
	isMFAEnrollParams()
}

func (MFAEnrollTOTPParams) isMFAEnrollParams()     {}
func (MFAEnrollPhoneParams) isMFAEnrollParams()    {}
func (MFAEnrollWebAuthnParams) isMFAEnrollParams() {}

// AuthMFAEnrollTOTPResponse represents the response from TOTP enrollment
type AuthMFAEnrollTOTPResponse struct {
	ID           string     `json:"id"`
	Type         FactorType `json:"type"`
	FriendlyName string     `json:"friendly_name,omitempty"`
	TOTP         *struct {
		QRCode string `json:"qr_code"` // Base64 encoded QR code image
		Secret string `json:"secret"`  // TOTP secret
		URI    string `json:"uri"`     // otpauth:// URI
	} `json:"totp,omitempty"`
	Error *AuthError `json:"error,omitempty"`
}

// AuthMFAEnrollPhoneResponse represents the response from phone enrollment
type AuthMFAEnrollPhoneResponse struct {
	ID           string     `json:"id"`
	Type         FactorType `json:"type"`
	FriendlyName string     `json:"friendly_name,omitempty"`
	Phone        string     `json:"phone,omitempty"`
	Error        *AuthError `json:"error,omitempty"`
}

// AuthMFAEnrollWebAuthnResponse represents the response from WebAuthn enrollment
type AuthMFAEnrollWebAuthnResponse struct {
	ID           string     `json:"id"`
	Type         FactorType `json:"type"`
	FriendlyName string     `json:"friendly_name,omitempty"`
	Error        *AuthError `json:"error,omitempty"`
}

// AuthMFAEnrollResponse is a union type for MFA enrollment responses
type AuthMFAEnrollResponse interface {
	isMFAEnrollResponse()
}

func (*AuthMFAEnrollTOTPResponse) isMFAEnrollResponse()     {}
func (*AuthMFAEnrollPhoneResponse) isMFAEnrollResponse()    {}
func (*AuthMFAEnrollWebAuthnResponse) isMFAEnrollResponse() {}

// MFAChallengeTOTPParams contains parameters for TOTP challenge
type MFAChallengeTOTPParams struct {
	FactorID string `json:"factorId"`
}

// MFAChallengePhoneParams contains parameters for phone MFA challenge
type MFAChallengePhoneParams struct {
	FactorID string `json:"factorId"`
	Channel  string `json:"channel"` // "sms" or "whatsapp"
}

// MFAChallengeWebAuthnParams contains parameters for WebAuthn challenge
type MFAChallengeWebAuthnParams struct {
	FactorID string `json:"factorId"`
	WebAuthn *struct {
		RPId      string   `json:"rpId"`
		RPOrigins []string `json:"rpOrigins,omitempty"`
	} `json:"webauthn"`
}

// MFAChallengeParams is a union type for MFA challenge parameters
type MFAChallengeParams interface {
	isMFAChallengeParams()
}

func (MFAChallengeTOTPParams) isMFAChallengeParams()     {}
func (MFAChallengePhoneParams) isMFAChallengeParams()    {}
func (MFAChallengeWebAuthnParams) isMFAChallengeParams() {}

// AuthMFAChallengeTOTPResponse represents the response from TOTP challenge
type AuthMFAChallengeTOTPResponse struct {
	ID        string     `json:"id"`
	Type      FactorType `json:"type"`
	ExpiresAt int64      `json:"expires_at"`
	Error     *AuthError `json:"error,omitempty"`
}

// AuthMFAChallengePhoneResponse represents the response from phone challenge
type AuthMFAChallengePhoneResponse struct {
	ID        string     `json:"id"`
	Type      FactorType `json:"type"`
	ExpiresAt int64      `json:"expires_at"`
	Error     *AuthError `json:"error,omitempty"`
}

// AuthMFAChallengeWebAuthnResponse represents the response from WebAuthn challenge
type AuthMFAChallengeWebAuthnResponse struct {
	ID        string     `json:"id"`
	Type      FactorType `json:"type"`
	ExpiresAt int64      `json:"expires_at"`
	WebAuthn  *struct {
		Type              string                 `json:"type"` // "create" or "request"
		CredentialOptions map[string]interface{} `json:"credential_options"`
	} `json:"webauthn,omitempty"`
	Error *AuthError `json:"error,omitempty"`
}

// AuthMFAChallengeResponse is a union type for MFA challenge responses
type AuthMFAChallengeResponse interface {
	isMFAChallengeResponse()
}

func (*AuthMFAChallengeTOTPResponse) isMFAChallengeResponse()     {}
func (*AuthMFAChallengePhoneResponse) isMFAChallengeResponse()    {}
func (*AuthMFAChallengeWebAuthnResponse) isMFAChallengeResponse() {}

// MFAVerifyTOTPParams contains parameters for TOTP verification
type MFAVerifyTOTPParams struct {
	FactorID    string `json:"factorId"`
	ChallengeID string `json:"challengeId"`
	Code        string `json:"code"`
}

// MFAVerifyPhoneParams contains parameters for phone MFA verification
type MFAVerifyPhoneParams struct {
	FactorID    string `json:"factorId"`
	ChallengeID string `json:"challengeId"`
	Code        string `json:"code"`
}

// MFAVerifyWebAuthnParams contains parameters for WebAuthn verification
type MFAVerifyWebAuthnParams struct {
	FactorID    string `json:"factorId"`
	ChallengeID string `json:"challengeId"`
	WebAuthn    *struct {
		RPId               string                 `json:"rpId"`
		RPOrigins          []string               `json:"rpOrigins,omitempty"`
		Type               string                 `json:"type"` // "create" or "request"
		CredentialResponse map[string]interface{} `json:"credential_response"`
	} `json:"webauthn"`
}

// MFAVerifyParams is a union type for MFA verification parameters
type MFAVerifyParams interface {
	isMFAVerifyParams()
}

func (MFAVerifyTOTPParams) isMFAVerifyParams()     {}
func (MFAVerifyPhoneParams) isMFAVerifyParams()    {}
func (MFAVerifyWebAuthnParams) isMFAVerifyParams() {}

// AuthMFAVerifyResponse represents the response from MFA verification
type AuthMFAVerifyResponse struct {
	AccessToken  string     `json:"access_token"`
	TokenType    string     `json:"token_type"`
	ExpiresIn    int        `json:"expires_in"`
	RefreshToken string     `json:"refresh_token"`
	User         *User      `json:"user,omitempty"`
	Error        *AuthError `json:"error,omitempty"`
}

// MFAUnenrollParams contains parameters for unenrolling an MFA factor
type MFAUnenrollParams struct {
	FactorID string `json:"factorId"`
}

// AuthMFAUnenrollResponse represents the response from unenrolling
type AuthMFAUnenrollResponse struct {
	ID    string     `json:"id"`
	Error *AuthError `json:"error,omitempty"`
}

// MFAChallengeAndVerifyParams contains parameters for combined challenge and verify
type MFAChallengeAndVerifyParams struct {
	FactorID string `json:"factorId"`
	Code     string `json:"code"`
}

// AuthMFAListFactorsResponse represents the response from listing factors
type AuthMFAListFactorsResponse struct {
	All      []Factor   `json:"all"`
	TOTP     []Factor   `json:"totp"`
	Phone    []Factor   `json:"phone"`
	WebAuthn []Factor   `json:"webauthn"`
	Error    *AuthError `json:"error,omitempty"`
}

// AuthMFAGetAuthenticatorAssuranceLevelResponse represents the AAL response
type AuthMFAGetAuthenticatorAssuranceLevelResponse struct {
	CurrentLevel                 *AuthenticatorAssuranceLevel `json:"currentLevel"`
	NextLevel                    *AuthenticatorAssuranceLevel `json:"nextLevel"`
	CurrentAuthenticationMethods []AMREntry                   `json:"currentAuthenticationMethods"`
	Error                        *AuthError                   `json:"error,omitempty"`
}

// Admin MFA types

// AuthMFAAdminListFactorsParams contains parameters for admin listing factors
type AuthMFAAdminListFactorsParams struct {
	UserID string `json:"userId"`
}

// AuthMFAAdminListFactorsResponse represents the admin list factors response
type AuthMFAAdminListFactorsResponse struct {
	Factors []Factor   `json:"factors"`
	Error   *AuthError `json:"error,omitempty"`
}

// AuthMFAAdminDeleteFactorParams contains parameters for admin deleting a factor
type AuthMFAAdminDeleteFactorParams struct {
	ID     string `json:"id"`
	UserID string `json:"userId"`
}

// AuthMFAAdminDeleteFactorResponse represents the admin delete factor response
type AuthMFAAdminDeleteFactorResponse struct {
	ID    string     `json:"id"`
	Error *AuthError `json:"error,omitempty"`
}
