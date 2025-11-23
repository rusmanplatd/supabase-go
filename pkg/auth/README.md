# Supabase Auth Client - JavaScript vs Golang Implementation

This document provides a comprehensive comparison between the JavaScript (`@supabase/auth-js`) and Golang (`pkg/auth`) implementations of the Supabase Auth client.

## Table of Contents

- [Architecture Overview](#architecture-overview)
- [Core Authentication Methods](#core-authentication-methods)
- [Multi-Factor Authentication (MFA)](#multi-factor-authentication-mfa)
- [Web3 Authentication](#web3-authentication)
- [OAuth Server API](#oauth-server-api)
- [Admin API](#admin-api)
- [Session Management](#session-management)
- [Type Safety & Error Handling](#type-safety--error-handling)
- [Key Differences](#key-differences)
- [Usage Examples](#usage-examples)

## Architecture Overview

### JavaScript (TypeScript)

```typescript
import { AuthClient } from "@supabase/auth-js";

export class SupabaseAuthClient extends AuthClient {
  constructor(options: SupabaseAuthClientOptions) {
    super(options);
  }
}
```

**Characteristics:**

- Class-based inheritance from `AuthClient`
- Promise-based async/await API
- Browser and Node.js compatible
- Built-in storage adapters (localStorage, sessionStorage, custom)
- Automatic token refresh using timers

### Golang

```go
type Client struct {
    url        string
    apiKey     string
    httpClient *http.Client
    headers    map[string]string

    Admin *AdminAPI
    MFA   *MFAApi
    OAuth *OAuthServerApi
    Web3  *Web3Api

    currentSession *Session
    sessionMu      sync.RWMutex
    subscriptions  map[string]*Subscription
    options        *ClientOptions
}
```

**Characteristics:**

- Struct-based composition pattern
- Synchronous API with explicit error returns
- Thread-safe session management using mutexes
- Modular API design (Admin, MFA, OAuth, Web3)
- Manual goroutine-based auto-refresh

## Core Authentication Methods

### Sign Up

#### JavaScript

```javascript
const { data, error } = await client.auth.signUp({
  email: "user@example.com",
  password: "password123",
  options: {
    data: { name: "John Doe" },
    emailRedirectTo: "https://example.com/confirm",
  },
});
```

#### Golang

```go
authResp, err := client.SignUp("user@example.com", "password123", &auth.SignUpOptions{
    Data: map[string]interface{}{
        "name": "John Doe",
    },
    EmailRedirectTo: "https://example.com/confirm",
})
```

### Sign In with Password

#### JavaScript

```javascript
const { data, error } = await client.auth.signInWithPassword({
  email: "user@example.com",
  password: "password123",
});

// Weak password detection
if (data.weak_password) {
  console.log("Weak password reasons:", data.weak_password.reasons);
}
```

#### Golang

```go
authResp, err := client.SignInWithPassword("user@example.com", "password123")
if err != nil {
    return err
}

// Weak password detection
if authResp.WeakPassword != nil {
    fmt.Println("Weak password reasons:", authResp.WeakPassword.Reasons)
}
```

### Sign In with OAuth

#### JavaScript

```javascript
const { data, error } = await client.auth.signInWithOAuth({
  provider: "google",
  options: {
    redirectTo: "https://example.com/callback",
    scopes: "email profile",
  },
});
```

#### Golang

```go
oauthResp, err := client.SignInWithOAuth("google", &auth.OAuthOptions{
    RedirectTo: "https://example.com/callback",
    Scopes:     "email profile",
})
```

### Sign In Anonymously

#### JavaScript

```javascript
const { data, error } = await client.auth.signInAnonymously({
  options: {
    data: { anonymous_id: "temp-123" },
  },
});
```

#### Golang

```go
authResp, err := client.SignInAnonymously(&auth.AnonymousOptions{
    Data: map[string]interface{}{
        "anonymous_id": "temp-123",
    },
})
```

### Sign Out

#### JavaScript

```javascript
// Global sign out (all sessions)
await client.auth.signOut();

// Local sign out (current session only)
await client.auth.signOut({ scope: "local" });

// Sign out other sessions
await client.auth.signOut({ scope: "others" });
```

#### Golang

```go
// Global sign out (all sessions)
err := client.SignOut(nil)

// Local sign out (current session only)
err := client.SignOut(&auth.SignOutOptions{
    Scope: "local",
})

// Sign out other sessions
err := client.SignOut(&auth.SignOutOptions{
    Scope: "others",
})
```

## Multi-Factor Authentication (MFA)

### Enroll TOTP

#### JavaScript

```javascript
const { data, error } = await client.auth.mfa.enroll({
  factorType: "totp",
  friendlyName: "My Authenticator",
});

console.log("QR Code:", data.totp.qr_code);
console.log("Secret:", data.totp.secret);
```

#### Golang

```go
enrollResp, err := client.MFA.Enroll(auth.MFAEnrollTOTPParams{
    FactorType:   auth.FactorTypeTOTP,
    FriendlyName: "My Authenticator",
})

totpResp := enrollResp.(*auth.AuthMFAEnrollTOTPResponse)
fmt.Println("QR Code:", totpResp.TOTP.QRCode)
fmt.Println("Secret:", totpResp.TOTP.Secret)
```

### Challenge and Verify

#### JavaScript

```javascript
// Create challenge
const { data: challenge } = await client.auth.mfa.challenge({
  factorId: "factor-id",
});

// Verify with code
const { data, error } = await client.auth.mfa.verify({
  factorId: "factor-id",
  challengeId: challenge.id,
  code: "123456",
});
```

#### Golang

```go
// Create challenge
challengeResp, err := client.MFA.Challenge(auth.MFAChallengeTOTPParams{
    FactorID: "factor-id",
})

totpChallenge := challengeResp.(*auth.AuthMFAChallengeTOTPResponse)

// Verify with code
verifyResp, err := client.MFA.Verify(auth.MFAVerifyTOTPParams{
    FactorID:    "factor-id",
    ChallengeID: totpChallenge.ID,
    Code:        "123456",
})
```

### MFA Factor Types

Both implementations support:

- **TOTP** (Time-based One-Time Password)
- **Phone** (SMS-based verification)
- **WebAuthn** (Hardware security keys, biometrics)

#### JavaScript

```javascript
// Phone MFA
await client.auth.mfa.enroll({
  factorType: "phone",
  phone: "+1234567890",
});

// WebAuthn MFA
await client.auth.mfa.enroll({
  factorType: "webauthn",
  friendlyName: "YubiKey",
});
```

#### Golang

```go
// Phone MFA
client.MFA.Enroll(auth.MFAEnrollPhoneParams{
    FactorType:   auth.FactorTypePhone,
    Phone:        "+1234567890",
    FriendlyName: "My Phone",
})

// WebAuthn MFA
client.MFA.Enroll(auth.MFAEnrollWebAuthnParams{
    FactorType:   auth.FactorTypeWebAuthn,
    FriendlyName: "YubiKey",
})
```

## Web3 Authentication

### Ethereum (SIWE - Sign-In with Ethereum)

#### JavaScript

```javascript
const { data, error } = await client.auth.signInWithEthereum({
  wallet: ethereumWallet,
  statement: "Sign in to MyApp",
  options: {
    chainId: 1,
    domain: "example.com",
    uri: "https://example.com",
  },
});
```

#### Golang

```go
authResp, err := auth.SignInWithEthereum(client, &auth.EthereumWeb3Credentials{
    Wallet:    ethereumWallet,
    Statement: "Sign in to MyApp",
    Options: &auth.EthereumSignInOptions{
        ChainID: 1,
        Domain:  "example.com",
        URI:     "https://example.com",
    },
})
```

### Solana (SIWS - Sign-In with Solana)

#### JavaScript

```javascript
const { data, error } = await client.auth.signInWithSolana({
  wallet: solanaWallet,
  statement: "Sign in to MyApp",
  options: {
    chainId: "mainnet-beta",
    domain: "example.com",
  },
});
```

#### Golang

```go
authResp, err := auth.SignInWithSolana(client, &auth.SolanaWeb3Credentials{
    Wallet:    solanaWallet,
    Statement: "Sign in to MyApp",
    Options: &auth.SolanaSignInOptions{
        ChainID: "mainnet-beta",
        Domain:  "example.com",
    },
})
```

### Web3 Message Signing

Both implementations support:

- **Automatic wallet integration** - Wallet handles signing
- **Manual message signing** - Pre-signed message verification
- **SIWE/SIWS message generation** - Standard-compliant message formats
- **Nonce generation** - Cryptographically secure random nonces

## Identity Management

### Link Identity

#### JavaScript

```javascript
const { data, error } = await client.auth.linkIdentity({
  provider: "google",
  token: "id-token-from-provider",
  nonce: "optional-nonce",
});
```

#### Golang

```go
authResp, err := client.LinkIdentity(&auth.LinkIdentityCredentials{
    Provider: "google",
    Token:    "id-token-from-provider",
    Nonce:    "optional-nonce",
})
```

### Unlink Identity

#### JavaScript

```javascript
const { data, error } = await client.auth.unlinkIdentity({
  id: "identity-id",
  provider: "google",
});
```

#### Golang

```go
authResp, err := client.UnlinkIdentity(&auth.UserIdentity{
    ID:       "identity-id",
    Provider: "google",
})
```

### Get Identities

#### JavaScript

```javascript
const {
  data: { identities },
  error,
} = await client.auth.getUserIdentities();
```

#### Golang

```go
identities, err := client.GetIdentities()
```

## User Profile Management

### Update User Attributes

#### JavaScript

```javascript
const { data, error } = await client.auth.updateUser({
  data: {
    name: "John Doe",
    avatar_url: "https://example.com/avatar.jpg",
  },
});
```

#### Golang

```go
userResp, err := client.UpdateUser(&auth.UserAttributes{
    Data: map[string]interface{}{
        "name":       "John Doe",
        "avatar_url": "https://example.com/avatar.jpg",
    },
})
```

### Update Email

#### JavaScript

```javascript
const { data, error } = await client.auth.updateUser({
  email: "newemail@example.com",
  options: {
    emailRedirectTo: "https://example.com/confirm",
  },
});
```

#### Golang

```go
userResp, err := client.UpdateEmail("newemail@example.com", &auth.UpdateEmailOptions{
    RedirectTo:   "https://example.com/confirm",
    CaptchaToken: "optional-captcha-token",
})
```

### Update Phone

#### JavaScript

```javascript
const { data, error } = await client.auth.updateUser({
  phone: "+1234567890",
  options: {
    channel: "sms",
  },
});
```

#### Golang

```go
userResp, err := client.UpdatePhone("+1234567890", &auth.UpdatePhoneOptions{
    Channel:      "sms",
    CaptchaToken: "optional-captcha-token",
})
```

## Password Reset & Recovery

### Reset Password for Email

#### JavaScript

```javascript
const { error } = await client.auth.resetPasswordForEmail("user@example.com", {
  redirectTo: "https://example.com/reset-password",
});
```

#### Golang

```go
err := client.ResetPasswordForEmail("user@example.com", &auth.ResetPasswordOptions{
    RedirectTo:   "https://example.com/reset-password",
    CaptchaToken: "optional-captcha-token",
})
```

### Reauthenticate

#### JavaScript

```javascript
const { data, error } = await client.auth.reauthenticate();
```

#### Golang

```go
authResp, err := client.Reauthenticate()
```

## OTP & Token Verification

### Verify OTP

#### JavaScript

```javascript
const { data, error } = await client.auth.verifyOtp({
  email: "user@example.com",
  token: "123456",
  type: "email",
});
```

#### Golang

```go
authResp, err := client.VerifyOTP(&auth.VerifyOTPParams{
    Email: "user@example.com",
    Token: "123456",
    Type:  "email",
})
```

### Verify Token Hash

#### JavaScript

```javascript
const { data, error } = await client.auth.verifyOtp({
  token_hash: "hash-from-email-link",
  type: "email",
});
```

#### Golang

```go
authResp, err := client.VerifyTokenHash(&auth.VerifyTokenHashParams{
    TokenHash: "hash-from-email-link",
    Type:      "email",
})
```

### Resend Confirmation

#### JavaScript

```javascript
const { error } = await client.auth.resend({
  type: "signup",
  email: "user@example.com",
});
```

#### Golang

```go
err := client.Resend(&auth.ResendParams{
    Type:  "signup",
    Email: "user@example.com",
})
```

## PKCE Flow (Proof Key for Code Exchange)

### Generate PKCE Parameters

#### JavaScript

```javascript
import { generatePKCEVerifier, generatePKCEChallenge } from "@supabase/auth-js";

const verifier = generatePKCEVerifier();
const challenge = await generatePKCEChallenge(verifier);
```

#### Golang

```go
pkceParams, err := auth.GeneratePKCEParams()
if err != nil {
    log.Fatal(err)
}

fmt.Println("Verifier:", pkceParams.CodeVerifier)
fmt.Println("Challenge:", pkceParams.CodeChallenge)
fmt.Println("Method:", pkceParams.Method) // "S256"
```

### Exchange Code for Session

#### JavaScript

```javascript
const { data, error } = await client.auth.exchangeCodeForSession(authCode);
```

#### Golang

```go
authResp, err := client.ExchangeCodeForSession("auth-code-from-callback")
```

### Set Session from Tokens

#### JavaScript

```javascript
const { data, error } = await client.auth.setSession({
  access_token: "access-token",
  refresh_token: "refresh-token",
});
```

#### Golang

```go
authResp, err := client.SetSession("access-token", "refresh-token")
```

## OAuth Server API

### Get Authorization Details

#### JavaScript

```javascript
const { data, error } = await client.auth.oauth.getAuthorizationDetails({
  challenge: "oauth-challenge",
});
```

#### Golang

```go
details, err := client.OAuth.GetAuthorizationDetails("oauth-challenge")
```

### Approve Authorization

#### JavaScript

```javascript
const { data, error } = await client.auth.oauth.approveAuthorization({
  challenge: "oauth-challenge",
  scope: ["email", "profile"],
});
```

#### Golang

```go
consentResp, err := client.OAuth.ApproveAuthorization(auth.OAuthConsentParams{
    Challenge: "oauth-challenge",
    Scope:     []string{"email", "profile"},
})
```

### Deny Authorization

#### JavaScript

```javascript
const { data, error } = await client.auth.oauth.denyAuthorization({
  challenge: "oauth-challenge",
});
```

#### Golang

```go
consentResp, err := client.OAuth.DenyAuthorization("oauth-challenge")
```

### List OAuth Grants

#### JavaScript

```javascript
const { data, error } = await client.auth.oauth.listGrants();
```

#### Golang

```go
grantsResp, err := client.OAuth.ListGrants()
```

### Revoke OAuth Grant

#### JavaScript

```javascript
const { error } = await client.auth.oauth.revokeGrant({
  grantId: "grant-id",
});
```

#### Golang

```go
revokeResp, err := client.OAuth.RevokeGrant(auth.OAuthRevokeGrantParams{
    GrantID: "grant-id",
})
```

## Admin API - Extended Features

### Generate Auth Link

#### JavaScript

```javascript
const { data, error } = await client.auth.admin.generateLink({
  type: "signup",
  email: "user@example.com",
  password: "password123",
  options: {
    redirectTo: "https://example.com/confirm",
  },
});
```

#### Golang

```go
linkResp, err := client.Admin.GenerateLink(&auth.GenerateLinkParams{
    Type:       "signup",
    Email:      "user@example.com",
    Password:   "password123",
    RedirectTo: "https://example.com/confirm",
})

fmt.Println("Action Link:", linkResp.ActionLink)
fmt.Println("Email OTP:", linkResp.EmailOTP)
```

### Invite User by Email

#### JavaScript

```javascript
const { data, error } = await client.auth.admin.inviteUserByEmail(
  "user@example.com",
  {
    redirectTo: "https://example.com/welcome",
    data: { role: "admin" },
  }
);
```

#### Golang

```go
userResp, err := client.Admin.InviteUserByEmail("user@example.com", &auth.InviteOptions{
    RedirectTo: "https://example.com/welcome",
    Data: map[string]interface{}{
        "role": "admin",
    },
})
```

### Update User by ID (Admin)

#### JavaScript

```javascript
const { data, error } = await client.auth.admin.updateUserById("user-id", {
  email: "newemail@example.com",
  user_metadata: { name: "New Name" },
  app_metadata: { role: "admin" },
});
```

#### Golang

```go
userResp, err := client.Admin.UpdateUserById("user-id", &auth.AdminUserAttributes{
    Email: "newemail@example.com",
    UserMetadata: map[string]interface{}{
        "name": "New Name",
    },
    AppMetadata: map[string]interface{}{
        "role": "admin",
    },
})
```

### Admin MFA Operations

#### List User's MFA Factors (Admin)

##### JavaScript

```javascript
const { data, error } = await client.auth.admin.mfa.listFactors({
  userId: "user-id",
});
```

##### Golang

```go
factorsResp, err := client.Admin.MFA.ListFactors(auth.AuthMFAAdminListFactorsParams{
    UserID: "user-id",
})
```

#### Delete MFA Factor (Admin)

##### JavaScript

```javascript
const { data, error } = await client.auth.admin.mfa.deleteFactor({
  userId: "user-id",
  factorId: "factor-id",
});
```

##### Golang

```go
deleteResp, err := client.Admin.MFA.DeleteFactor(auth.AuthMFAAdminDeleteFactorParams{
    UserID: "user-id",
    ID:     "factor-id",
})
```

## Advanced Features

### Retry Logic with Exponential Backoff

Both implementations support automatic retry logic for transient failures.

#### JavaScript

```javascript
// Automatic retry built into the client
const client = createClient(url, key, {
  auth: {
    retryAttempts: 3,
    retryDelay: 200, // milliseconds
  },
});
```

#### Golang

```go
// Retry logic available via requestWithRetry
// Automatically retries on network errors with exponential backoff
// Default: 3 attempts, 200ms initial delay, exponential backoff
client := auth.NewClient(url, key, &auth.ClientOptions{
    // Retry is built-in for transient failures
})
```

**Retry Strategy:**

- **Max Retries:** 3 attempts
- **Initial Delay:** 200ms
- **Backoff:** Exponential (200ms, 400ms, 800ms)
- **Retryable Errors:** Network errors, 5xx server errors, rate limits

### Debug Logging

#### JavaScript

```javascript
const client = createClient(url, key, {
  auth: {
    debug: true,
  },
});

// Logs will appear in console
```

#### Golang

```go
import "log"

type CustomLogger struct{}

func (l *CustomLogger) Printf(format string, args ...interface{}) {
    log.Printf(format, args...)
}

client := auth.NewClient(url, key, &auth.ClientOptions{
    Debug:  true,
    Logger: &CustomLogger{},
})

// Logs will be output via the custom logger
```

**Debug Output Includes:**

- Session save/load operations
- Auto-refresh events
- Retry attempts
- Storage operations

### Storage Persistence

#### JavaScript

```javascript
// Browser - localStorage (default)
const client = createClient(url, key, {
  auth: {
    storage: window.localStorage,
    storageKey: "my-app-auth",
  },
});

// Custom storage
class CustomStorage {
  async getItem(key) {
    /* ... */
  }
  async setItem(key, value) {
    /* ... */
  }
  async removeItem(key) {
    /* ... */
  }
}

const client = createClient(url, key, {
  auth: {
    storage: new CustomStorage(),
  },
});
```

#### Golang

```go
// Custom storage implementation
type CustomStorage struct{}

func (s *CustomStorage) Get(key string) ([]byte, error) {
    // Load from file, database, etc.
    return data, nil
}

func (s *CustomStorage) Set(key string, value []byte) error {
    // Save to file, database, etc.
    return nil
}

func (s *CustomStorage) Delete(key string) error {
    // Delete from storage
    return nil
}

client := auth.NewClient(url, key, &auth.ClientOptions{
    Storage:        &CustomStorage{},
    StorageKey:     "my-app-auth",
    PersistSession: true,
})
```

### Client Lifecycle Management

#### JavaScript

```javascript
// No explicit cleanup needed
// Auto-refresh stops when client is garbage collected
```

#### Golang

```go
// Proper cleanup to stop goroutines
client := auth.NewClient(url, key, nil)
defer client.Close()

// Use client...

// Close stops auto-refresh and cleans up resources
```

## OAuth Server API

### Authorization Code Exchange

#### JavaScript

```javascript
const { data, error } = await client.auth.oauth.exchangeCodeForSession({
  authCode: "auth-code-from-callback",
});
```

#### Golang

```go
authResp, err := client.OAuth.ExchangeCodeForSession(&auth.OAuthExchangeCodeParams{
    AuthCode: "auth-code-from-callback",
})
```

### Revoke Token

#### JavaScript

```javascript
await client.auth.oauth.revokeToken({
  token: "access-token",
  tokenTypeHint: "access_token",
});
```

#### Golang

```go
err := client.OAuth.RevokeToken(&auth.OAuthRevokeTokenParams{
    Token:         "access-token",
    TokenTypeHint: "access_token",
})
```

## Admin API

### Create User

#### JavaScript

```javascript
const { data, error } = await client.auth.admin.createUser({
  email: "user@example.com",
  password: "password123",
  email_confirm: true,
  user_metadata: { name: "John Doe" },
});
```

#### Golang

```go
user, err := client.Admin.CreateUser(&auth.AdminCreateUserRequest{
    Email:         "user@example.com",
    Password:      "password123",
    EmailConfirm:  true,
    UserMetadata: map[string]interface{}{
        "name": "John Doe",
    },
})
```

### Delete User

#### JavaScript

```javascript
await client.auth.admin.deleteUser("user-id");
```

#### Golang

```go
err := client.Admin.DeleteUser("user-id")
```

### List Users

#### JavaScript

```javascript
const { data, error } = await client.auth.admin.listUsers({
  page: 1,
  perPage: 50,
});
```

#### Golang

```go
users, err := client.Admin.ListUsers(&auth.AdminListUsersParams{
    Page:    1,
    PerPage: 50,
})
```

## Session Management

### Get Session

#### JavaScript

```javascript
const {
  data: { session },
  error,
} = await client.auth.getSession();
```

#### Golang

```go
session, err := client.GetSession()
```

### Refresh Session

#### JavaScript

```javascript
const { data, error } = await client.auth.refreshSession();
```

#### Golang

```go
authResp, err := client.RefreshSession(session.RefreshToken)
```

### Auto-Refresh

#### JavaScript

```javascript
// Automatic by default
const client = createClient(url, key, {
  auth: {
    autoRefreshToken: true,
    persistSession: true,
  },
});
```

#### Golang

```go
// Automatic if enabled
client := auth.NewClient(url, key, &auth.ClientOptions{
    AutoRefreshToken: true,
    PersistSession:   true,
})
```

### Auth State Change Listeners

#### JavaScript

```javascript
const {
  data: { subscription },
} = client.auth.onAuthStateChange((event, session) => {
  console.log("Auth event:", event);
  console.log("Session:", session);
});

// Unsubscribe
subscription.unsubscribe();
```

#### Golang

```go
subscription := client.OnAuthStateChange(func(event auth.AuthChangeEvent, session *auth.Session) {
    fmt.Println("Auth event:", event)
    fmt.Println("Session:", session)
})

// Unsubscribe
subscription.Unsubscribe()
```

## Type Safety & Error Handling

### JavaScript (TypeScript)

```typescript
interface AuthResponse {
  data: {
    user: User | null
    session: Session | null
  }
  error: AuthError | null
}

// Usage
const { data, error } = await client.auth.signIn(...)
if (error) {
  console.error('Auth error:', error.message)
  return
}
```

**Features:**

- Optional type safety with TypeScript
- Consistent `{ data, error }` response pattern
- Null-safe access with optional chaining
- Union types for multiple response types

### Golang

```go
type AuthResponse struct {
    User    *User      `json:"user,omitempty"`
    Session *Session   `json:"session,omitempty"`
    Error   *AuthError `json:"error,omitempty"`
}

// Usage
authResp, err := client.SignIn(...)
if err != nil {
    log.Printf("Auth error: %v", err)
    return
}
```

**Features:**

- Compile-time type safety
- Explicit error handling with `error` return values
- Pointer types for optional fields
- Struct tags for JSON marshaling

### Error Types

#### JavaScript

```javascript
class AuthError extends Error {
  status: number
  code?: string
}
```

#### Golang

```go
type AuthError struct {
    Message    string `json:"message"`
    StatusCode int    `json:"status_code,omitempty"`
    Code       string `json:"code,omitempty"`
}

func (e *AuthError) Error() string {
    return e.Message
}
```

## Key Differences

### 1. **Concurrency Model**

| Feature           | JavaScript                   | Golang                       |
| ----------------- | ---------------------------- | ---------------------------- |
| **Async Pattern** | Promises/async-await         | Synchronous with goroutines  |
| **Thread Safety** | Single-threaded (event loop) | Mutex-protected shared state |
| **Auto-refresh**  | `setTimeout`/`setInterval`   | `time.Ticker` in goroutine   |

### 2. **API Design Philosophy**

| Aspect              | JavaScript                 | Golang                                   |
| ------------------- | -------------------------- | ---------------------------------------- |
| **Error Handling**  | `{ data, error }` tuple    | Multiple return values `(result, error)` |
| **Null Safety**     | `null` / `undefined`       | Pointer types (`*Type`)                  |
| **Method Chaining** | Fluent API possible        | Not idiomatic                            |
| **Namespacing**     | `client.auth.mfa.enroll()` | `client.MFA.Enroll()`                    |

### 3. **Type System**

| Feature             | JavaScript/TypeScript | Golang              |
| ------------------- | --------------------- | ------------------- |
| **Type Safety**     | Optional (TypeScript) | Always enforced     |
| **Generics**        | Full support          | Limited (Go 1.18+)  |
| **Interface Types** | Structural typing     | Explicit interfaces |
| **Type Inference**  | Extensive             | Limited             |

### 4. **Storage & Persistence**

#### JavaScript

```javascript
// Built-in adapters
import { createClient } from "@supabase/supabase-js";

const client = createClient(url, key, {
  auth: {
    storage: window.localStorage, // or custom
    storageKey: "supabase.auth.token",
  },
});
```

#### Golang

```go
// Custom storage interface
type Storage interface {
    Get(key string) ([]byte, error)
    Set(key string, value []byte) error
    Delete(key string) error
}

client := auth.NewClient(url, key, &auth.ClientOptions{
    Storage:    customStorage,
    StorageKey: "supabase.auth.token",
})
```

### 5. **Package Structure**

#### JavaScript

```
@supabase/auth-js/
├── src/
│   ├── AuthClient.ts
│   ├── GoTrueClient.ts
│   ├── lib/
│   │   ├── types.ts
│   │   ├── errors.ts
│   │   └── helpers.ts
│   └── index.ts
```

#### Golang

```
pkg/auth/
├── client.go          # Main client
├── types.go           # Core types
├── errors.go          # Error types
├── mfa.go             # MFA API
├── mfa_types.go       # MFA types
├── web3.go            # Web3 API
├── web3_types.go      # Web3 types
├── oauth_server.go    # OAuth API
├── admin.go           # Admin API
└── pkce.go            # PKCE helpers
```

### 6. **Testing Approach**

#### JavaScript

```javascript
import { describe, it, expect } from "vitest";

describe("AuthClient", () => {
  it("should sign in with password", async () => {
    const { data, error } = await client.auth.signInWithPassword({
      email: "test@example.com",
      password: "password",
    });
    expect(error).toBeNull();
    expect(data.session).toBeDefined();
  });
});
```

#### Golang

```go
func TestSignInWithPassword(t *testing.T) {
    client := auth.NewClient(url, key, nil)

    authResp, err := client.SignInWithPassword("test@example.com", "password")
    if err != nil {
        t.Fatalf("Expected no error, got %v", err)
    }
    if authResp.Session == nil {
        t.Fatal("Expected session, got nil")
    }
}
```

## Usage Examples

### Complete Authentication Flow

#### JavaScript

```javascript
import { createClient } from "@supabase/supabase-js";

const supabase = createClient(SUPABASE_URL, SUPABASE_KEY);

// Sign up
const { data: signUpData, error: signUpError } = await supabase.auth.signUp({
  email: "user@example.com",
  password: "password123",
});

// Sign in
const { data: signInData, error: signInError } =
  await supabase.auth.signInWithPassword({
    email: "user@example.com",
    password: "password123",
  });

// Get current user
const {
  data: { user },
} = await supabase.auth.getUser();

// Update user
const { data: updateData, error: updateError } = await supabase.auth.updateUser(
  {
    data: { name: "John Doe" },
  }
);

// Sign out
await supabase.auth.signOut();
```

#### Golang

```go
package main

import (
    "log"
    "github.com/yourusername/supabase-go/pkg/auth"
)

func main() {
    client := auth.NewClient(SUPABASE_URL, SUPABASE_KEY, nil)

    // Sign up
    signUpResp, err := client.SignUp("user@example.com", "password123", nil)
    if err != nil {
        log.Fatal(err)
    }

    // Sign in
    signInResp, err := client.SignInWithPassword("user@example.com", "password123")
    if err != nil {
        log.Fatal(err)
    }

    // Get current user
    user, err := client.GetUser()
    if err != nil {
        log.Fatal(err)
    }

    // Update user
    updateResp, err := client.UpdateUser(&auth.UserAttributes{
        Data: map[string]interface{}{
            "name": "John Doe",
        },
    })
    if err != nil {
        log.Fatal(err)
    }

    // Sign out
    err = client.SignOut(nil)
    if err != nil {
        log.Fatal(err)
    }
}
```

### MFA Complete Flow

#### JavaScript

```javascript
// Enroll TOTP
const { data: enrollData } = await supabase.auth.mfa.enroll({
  factorType: "totp",
  friendlyName: "My App",
});

// Display QR code to user
showQRCode(enrollData.totp.qr_code);

// User scans and enters code
const userCode = await getUserInput();

// Create challenge
const { data: challenge } = await supabase.auth.mfa.challenge({
  factorId: enrollData.id,
});

// Verify
const { data: verifyData } = await supabase.auth.mfa.verify({
  factorId: enrollData.id,
  challengeId: challenge.id,
  code: userCode,
});
```

#### Golang

```go
// Enroll TOTP
enrollResp, err := client.MFA.Enroll(auth.MFAEnrollTOTPParams{
    FactorType:   auth.FactorTypeTOTP,
    FriendlyName: "My App",
})
if err != nil {
    log.Fatal(err)
}

totpResp := enrollResp.(*auth.AuthMFAEnrollTOTPResponse)

// Display QR code to user
showQRCode(totpResp.TOTP.QRCode)

// User scans and enters code
userCode := getUserInput()

// Create challenge
challengeResp, err := client.MFA.Challenge(auth.MFAChallengeTOTPParams{
    FactorID: totpResp.ID,
})
if err != nil {
    log.Fatal(err)
}

totpChallenge := challengeResp.(*auth.AuthMFAChallengeTOTPResponse)

// Verify
verifyResp, err := client.MFA.Verify(auth.MFAVerifyTOTPParams{
    FactorID:    totpResp.ID,
    ChallengeID: totpChallenge.ID,
    Code:        userCode,
})
if err != nil {
    log.Fatal(err)
}
```

## Feature Parity Matrix

| Feature                 | JavaScript | Golang | Notes                             |
| ----------------------- | ---------- | ------ | --------------------------------- |
| **Core Auth**           | ✅         | ✅     | Full parity                       |
| Sign Up                 | ✅         | ✅     |                                   |
| Sign In (Password)      | ✅         | ✅     | With weak password detection      |
| Sign In (OAuth)         | ✅         | ✅     |                                   |
| Sign In (Phone)         | ✅         | ✅     |                                   |
| Sign In (OTP)           | ✅         | ✅     |                                   |
| Sign In (SSO)           | ✅         | ✅     |                                   |
| Sign In (Anonymous)     | ✅         | ✅     |                                   |
| Sign In (ID Token)      | ✅         | ✅     | Third-party providers             |
| Sign Out                | ✅         | ✅     | Scope-based (global/local/others) |
| **Session Management**  | ✅         | ✅     | Full parity                       |
| Get Session             | ✅         | ✅     |                                   |
| Get User                | ✅         | ✅     |                                   |
| Refresh Session         | ✅         | ✅     |                                   |
| Set Session             | ✅         | ✅     | From tokens                       |
| Auto-refresh            | ✅         | ✅     | Background goroutine/timer        |
| Persist Session         | ✅         | ✅     | Custom storage interface          |
| State Change Events     | ✅         | ✅     | Subscription-based                |
| **User Profile**        | ✅         | ✅     | Full parity                       |
| Update User             | ✅         | ✅     | Metadata updates                  |
| Update Email            | ✅         | ✅     | With confirmation                 |
| Update Phone            | ✅         | ✅     | With SMS/WhatsApp                 |
| **Identity Management** | ✅         | ✅     | Full parity                       |
| Link Identity           | ✅         | ✅     | OAuth providers                   |
| Unlink Identity         | ✅         | ✅     |                                   |
| Get Identities          | ✅         | ✅     | List all linked                   |
| **Password & Recovery** | ✅         | ✅     | Full parity                       |
| Reset Password          | ✅         | ✅     | Email-based                       |
| Reauthenticate          | ✅         | ✅     | Force re-auth                     |
| **OTP & Verification**  | ✅         | ✅     | Full parity                       |
| Verify OTP              | ✅         | ✅     | Email/SMS/Phone                   |
| Verify Token Hash       | ✅         | ✅     | Email link verification           |
| Resend Confirmation     | ✅         | ✅     | Email/SMS                         |
| **MFA**                 | ✅         | ✅     | Full parity                       |
| TOTP Enroll             | ✅         | ✅     | QR code generation                |
| Phone Enroll            | ✅         | ✅     | SMS/WhatsApp                      |
| WebAuthn Enroll         | ✅         | ✅     | Hardware keys                     |
| Challenge               | ✅         | ✅     | All factor types                  |
| Verify                  | ✅         | ✅     | All factor types                  |
| Unenroll                | ✅         | ✅     | Remove factors                    |
| List Factors            | ✅         | ✅     | User's factors                    |
| AAL (Assurance Level)   | ✅         | ✅     | Get current AAL                   |
| **Web3**                | ✅         | ✅     | Full parity                       |
| Ethereum (SIWE)         | ✅         | ✅     | Sign-In with Ethereum             |
| Solana (SIWS)           | ✅         | ✅     | Sign-In with Solana               |
| Message Generation      | ✅         | ✅     | SIWE/SIWS format                  |
| Nonce Generation        | ✅         | ✅     | Cryptographically secure          |
| **OAuth Server API**    | ✅         | ✅     | Full parity                       |
| Get Auth Details        | ✅         | ✅     | Consent page info                 |
| Approve Authorization   | ✅         | ✅     | Grant consent                     |
| Deny Authorization      | ✅         | ✅     | Reject consent                    |
| List Grants             | ✅         | ✅     | User's OAuth grants               |
| Revoke Grant            | ✅         | ✅     | Remove app access                 |
| **Admin API**           | ✅         | ✅     | Full parity                       |
| List Users              | ✅         | ✅     | Pagination support                |
| Get User by ID          | ✅         | ✅     |                                   |
| Create User             | ✅         | ✅     |                                   |
| Update User             | ✅         | ✅     | Metadata & attributes             |
| Delete User             | ✅         | ✅     | Soft/hard delete                  |
| Invite User             | ✅         | ✅     | Email invitation                  |
| Generate Link           | ✅         | ✅     | Magic links                       |
| **Admin MFA**           | ✅         | ✅     | Full parity                       |
| List User Factors       | ✅         | ✅     | Admin view                        |
| Delete Factor           | ✅         | ✅     | Force unenroll                    |
| **PKCE**                | ✅         | ✅     | Full parity                       |
| Generate Verifier       | ✅         | ✅     | Cryptographic random              |
| Generate Challenge      | ✅         | ✅     | SHA256 hash                       |
| Exchange Code           | ✅         | ✅     | Code for session                  |
| Storage Helpers         | ✅         | ✅     | Store/retrieve verifier           |
| **Advanced Features**   | ✅         | ✅     | Full parity                       |
| Weak Password Detection | ✅         | ✅     | Reasons provided                  |
| Retry Logic             | ✅         | ✅     | Exponential backoff               |
| Debug Logging           | ✅         | ✅     | Custom logger interface           |
| Custom Storage          | ✅         | ✅     | Pluggable interface               |
| Lifecycle Management    | ✅         | ✅     | Cleanup/close                     |

## Conclusion

Both implementations provide **feature parity** with comprehensive support for:

- ✅ All authentication methods
- ✅ Multi-factor authentication (TOTP, Phone, WebAuthn)
- ✅ Web3 authentication (Ethereum, Solana)
- ✅ OAuth Server API
- ✅ Admin API
- ✅ Advanced session management

**Choose JavaScript/TypeScript when:**

- Building browser-based applications
- Need seamless integration with frontend frameworks
- Prefer promise-based async patterns
- Want built-in storage adapters

**Choose Golang when:**

- Building backend services or CLI tools
- Need high-performance concurrent operations
- Prefer compile-time type safety
- Want explicit error handling
- Building microservices or APIs

Both implementations follow Supabase Auth best practices and maintain API consistency where language idioms allow.
