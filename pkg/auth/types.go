package auth

import (
	"net/http"
	"time"
)

// Constants
const (
	// ExpiryMargin is the time before expiry when we consider a session expired
	// This allows for proactive token refresh
	ExpiryMargin = 60 // seconds
)

// Storage interface for persisting session data
type Storage interface {
	Get(key string) ([]byte, error)
	Set(key string, value []byte) error
	Delete(key string) error
}

// Logger interface for debug logging
type Logger interface {
	Printf(format string, args ...interface{})
}

// User represents a Supabase user
type User struct {
	ID               string                 `json:"id"`
	Aud              string                 `json:"aud"`
	Role             string                 `json:"role"`
	Email            string                 `json:"email"`
	EmailConfirmedAt *time.Time             `json:"email_confirmed_at,omitempty"`
	Phone            string                 `json:"phone"`
	PhoneConfirmedAt *time.Time             `json:"phone_confirmed_at,omitempty"`
	ConfirmedAt      *time.Time             `json:"confirmed_at,omitempty"`
	LastSignInAt     *time.Time             `json:"last_sign_in_at,omitempty"`
	AppMetadata      map[string]interface{} `json:"app_metadata"`
	UserMetadata     map[string]interface{} `json:"user_metadata"`
	Identities       []UserIdentity         `json:"identities,omitempty"`
	CreatedAt        time.Time              `json:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at"`
	IsAnonymous      bool                   `json:"is_anonymous,omitempty"`
}

// UserIdentity represents a user identity from an auth provider
type UserIdentity struct {
	ID           string                 `json:"id"`
	UserID       string                 `json:"user_id"`
	IdentityData map[string]interface{} `json:"identity_data"`
	Provider     string                 `json:"provider"`
	LastSignInAt *time.Time             `json:"last_sign_in_at,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
}

// Session represents an authentication session
type Session struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	ExpiresAt    int64  `json:"expires_at"`
	RefreshToken string `json:"refresh_token"`
	User         User   `json:"user"`
}

// AuthResponse represents the response from auth operations
type AuthResponse struct {
	User    *User      `json:"user,omitempty"`
	Session *Session   `json:"session,omitempty"`
	Error   *AuthError `json:"error,omitempty"`
}

// WeakPasswordReason represents the reasons why a password is considered weak
type WeakPasswordReason string

const (
	WeakPasswordReasonLength     WeakPasswordReason = "length"
	WeakPasswordReasonCharacters WeakPasswordReason = "characters"
	WeakPasswordReasonPwned      WeakPasswordReason = "pwned"
)


// UserResponse represents a user response
type UserResponse struct {
	User  *User      `json:"user,omitempty"`
	Error *AuthError `json:"error,omitempty"`
}

// SignUpOptions contains options for signing up
type SignUpOptions struct {
	Email           string                 `json:"email,omitempty"`
	Password        string                 `json:"password,omitempty"`
	Phone           string                 `json:"phone,omitempty"`
	Data            map[string]interface{} `json:"data,omitempty"`
	EmailRedirectTo string                 `json:"email_redirect_to,omitempty"`
	CaptchaToken    string                 `json:"captcha_token,omitempty"`
}

// SignInWithPasswordCredentials contains credentials for password sign in
type SignInWithPasswordCredentials struct {
	Email        string `json:"email,omitempty"`
	Phone        string `json:"phone,omitempty"`
	Password     string `json:"password"`
	CaptchaToken string `json:"captcha_token,omitempty"`
}

// OAuthOptions contains options for OAuth sign in
type OAuthOptions struct {
	RedirectTo          string            `json:"redirect_to,omitempty"`
	Scopes              string            `json:"scopes,omitempty"`
	QueryParams         map[string]string `json:"query_params,omitempty"`
	SkipBrowserRedirect bool              `json:"skip_browser_redirect,omitempty"`
}

// OAuthResponse represents the OAuth response
type OAuthResponse struct {
	Provider string     `json:"provider"`
	URL      string     `json:"url"`
	Error    *AuthError `json:"error,omitempty"`
}

// AnonymousOptions contains options for anonymous sign in
type AnonymousOptions struct {
	Data         map[string]interface{} `json:"data,omitempty"`
	CaptchaToken string                 `json:"captcha_token,omitempty"`
}

// UserAttributes contains user attributes for updates
type UserAttributes struct {
	Email           string                 `json:"email,omitempty"`
	Password        string                 `json:"password,omitempty"`
	Phone           string                 `json:"phone,omitempty"`
	Data            map[string]interface{} `json:"data,omitempty"`
	EmailRedirectTo string                 `json:"email_redirect_to,omitempty"`
}

// ResetPasswordOptions contains options for password reset
type ResetPasswordOptions struct {
	RedirectTo   string `json:"redirect_to,omitempty"`
	CaptchaToken string `json:"captcha_token,omitempty"`
}

// VerifyOTPParams contains parameters for OTP verification
type VerifyOTPParams struct {
	Email        string `json:"email,omitempty"`
	Phone        string `json:"phone,omitempty"`
	Token        string `json:"token"`
	Type         string `json:"type"` // "sms", "email", "magiclink"
	CaptchaToken string `json:"captcha_token,omitempty"`
}

// AuthFlowType represents the OAuth flow type
type AuthFlowType string

const (
	FlowTypeImplicit AuthFlowType = "implicit"
	FlowTypePKCE     AuthFlowType = "pkce"
)

// AuthChangeEvent represents an auth state change event
type AuthChangeEvent string

const (
	SignedIn         AuthChangeEvent = "SIGNED_IN"
	SignedOut        AuthChangeEvent = "SIGNED_OUT"
	TokenRefreshed   AuthChangeEvent = "TOKEN_REFRESHED"
	UserUpdated      AuthChangeEvent = "USER_UPDATED"
	PasswordRecovery AuthChangeEvent = "PASSWORD_RECOVERY"
)

// Subscription represents an auth state change subscription
type Subscription struct {
	ID          string
	Callback    func(event AuthChangeEvent, session *Session)
	Unsubscribe func()
}

// ClientOptions holds configuration for the auth client
type ClientOptions struct {
	HTTPClient         *http.Client
	Headers            map[string]string
	AutoRefreshToken   bool
	PersistSession     bool
	DetectSessionInURL bool
	StorageKey         string
	Storage            Storage      // Optional storage for session persistence
	UserStorage        Storage      // Optional separate storage for user data
	Logger             Logger       // Optional logger for debug output
	Debug              bool         // Enable debug logging
	FlowType           AuthFlowType // OAuth flow type: "implicit" or "pkce"
	Lock               LockFunc[any] // Optional custom lock function
	LockConfig         *LockConfig  // Lock configuration
	RetryConfig        *RetryConfig // Retry configuration for transient failures
}

// SignInWithOtpParams contains parameters for OTP sign in
type SignInWithOtpParams struct {
	Email        string                 `json:"email,omitempty"`
	Phone        string                 `json:"phone,omitempty"`
	CreateUser   bool                   `json:"create_user,omitempty"`
	Data         map[string]interface{} `json:"data,omitempty"`
	CaptchaToken string                 `json:"captcha_token,omitempty"`
}

// SignInWithSSOParams contains parameters for SSO sign in
type SignInWithSSOParams struct {
	ProviderId string      `json:"provider_id"`
	Domain     string      `json:"domain,omitempty"`
	Options    *SSOOptions `json:"options,omitempty"`
}

// SSOOptions contains options for SSO
type SSOOptions struct {
	RedirectTo       string            `json:"redirect_to,omitempty"`
	Scopes           string            `json:"scopes,omitempty"`
	QueryParams      map[string]string `json:"query_params,omitempty"`
	SkipHTTPRedirect bool              `json:"skip_http_redirect,omitempty"`
}

// SSOResponse represents the SSO response
type SSOResponse struct {
	URL   string     `json:"url"`
	Error *AuthError `json:"error,omitempty"`
}

// SignInWithIdTokenCredentials contains credentials for ID token sign in
type SignInWithIdTokenCredentials struct {
	Provider string `json:"provider"` // "google", "apple", etc.
	Token    string `json:"token"`
	Nonce    string `json:"nonce,omitempty"`
}

// ResendParams contains parameters for resending confirmation
type ResendParams struct {
	Type         string `json:"type"` // "signup", "email_change", "sms", "phone_change"
	Email        string `json:"email,omitempty"`
	Phone        string `json:"phone,omitempty"`
	CaptchaToken string `json:"captcha_token,omitempty"`
}

// UpdateEmailOptions contains options for updating email
type UpdateEmailOptions struct {
	RedirectTo   string `json:"redirect_to,omitempty"`
	CaptchaToken string `json:"captcha_token,omitempty"`
}

// UpdatePhoneOptions contains options for updating phone
type UpdatePhoneOptions struct {
	Channel      string `json:"channel,omitempty"` // "sms" or "whatsapp"
	CaptchaToken string `json:"captcha_token,omitempty"`
}

// LinkIdentityCredentials contains credentials for linking an identity
type LinkIdentityCredentials struct {
	Provider string `json:"provider"`
	Token    string `json:"token,omitempty"`
	Nonce    string `json:"nonce,omitempty"`
}

// SignOutOptions contains options for signing out
type SignOutOptions struct {
	Scope string `json:"scope,omitempty"` // "global", "local", "others"
}

// WeakPassword contains information about password weakness
type WeakPassword struct {
	Reasons []WeakPasswordReason `json:"reasons"` // "length", "characters", "pwned"
	Message string              `json:"message"`
}

// AuthTokenResponsePassword represents auth response with weak password detection
type AuthTokenResponsePassword struct {
	User         *User         `json:"user,omitempty"`
	Session      *Session      `json:"session,omitempty"`
	WeakPassword *WeakPassword `json:"weak_password,omitempty"`
	Error        *AuthError    `json:"error,omitempty"`
}

// Provider represents an OAuth provider
type Provider string

const (
	ProviderApple        Provider = "apple"
	ProviderAzure        Provider = "azure"
	ProviderBitbucket    Provider = "bitbucket"
	ProviderDiscord      Provider = "discord"
	ProviderFacebook     Provider = "facebook"
	ProviderFigma        Provider = "figma"
	ProviderGithub       Provider = "github"
	ProviderGitlab       Provider = "gitlab"
	ProviderGoogle       Provider = "google"
	ProviderKakao        Provider = "kakao"
	ProviderKeycloak     Provider = "keycloak"
	ProviderLinkedin     Provider = "linkedin"
	ProviderLinkedinOIDC Provider = "linkedin_oidc"
	ProviderNotion       Provider = "notion"
	ProviderSlack        Provider = "slack"
	ProviderSlackOIDC    Provider = "slack_oidc"
	ProviderSpotify      Provider = "spotify"
	ProviderTwitch       Provider = "twitch"
	ProviderTwitter      Provider = "twitter"
	ProviderWorkOS       Provider = "workos"
	ProviderZoom         Provider = "zoom"
	ProviderFly          Provider = "fly"
)

// VerifyTokenHashParams contains parameters for token hash verification
type VerifyTokenHashParams struct {
	TokenHash string `json:"token_hash"` // The token hash used in an email link
	Type      string `json:"type"`       // EmailOtpType: "signup", "invite", "magiclink", "recovery", "email_change", "email"
}

// AMRMethod represents an authentication method
type AMRMethod string

const (
	AMRMethodPassword    AMRMethod = "password"
	AMRMethodOTP         AMRMethod = "otp"
	AMRMethodOAuth       AMRMethod = "oauth"
	AMRMethodTOTP        AMRMethod = "totp"
	AMRMethodMFATOTP     AMRMethod = "mfa/totp"
	AMRMethodMFAPhone    AMRMethod = "mfa/phone"
	AMRMethodMFAWebAuthn AMRMethod = "mfa/webauthn"
	AMRMethodAnonymous   AMRMethod = "anonymous"
	AMRMethodSSOSAML     AMRMethod = "sso/saml"
	AMRMethodMagicLink   AMRMethod = "magiclink"
	AMRMethodWeb3        AMRMethod = "web3"
)

// AMREntry represents an authentication method reference entry
type AMREntry struct {
	Method    AMRMethod `json:"method"`    // Authentication method name
	Timestamp int64     `json:"timestamp"` // UNIX timestamp when the method was successfully used
}
