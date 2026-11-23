# WebAuthn/Passkey Implementation Design Document

**Date:** 2025-11-27
**Author:** Claude
**Status:** Draft
**Phase:** 6 (Backend) + 7 (Frontend)

---

## 1. Executive Summary

This document outlines the design for implementing WebAuthn/Passkey authentication support in MAAGI, specifically for the team invitation acceptance flow. The implementation follows the existing DDD architecture and integrates with the established passwordless authentication patterns (magic links).

### Goals

1. **Primary:** Enable users to accept team invitations using biometric authentication (fingerprint, Face ID, Windows Hello)
2. **Secondary:** Provide a foundation for passkey login across the platform
3. **Tertiary:** Improve security by eliminating password-based vulnerabilities

### Non-Goals (Out of Scope for Phase 6-7)

- Passkey-only accounts (all users will still have password fallback option)
- Cross-device passkey sync (platform authenticators only for MVP)
- Passkey management UI (add/remove credentials)

---

## 2. Architecture Overview

### 2.1 Component Diagram

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              Frontend (Vue.js)                               │
├─────────────────────────────────────────────────────────────────────────────┤
│  InvitationAcceptanceView.vue                                               │
│  ├── Password Tab (existing)                                                │
│  ├── Magic Link Tab (existing)                                              │
│  └── Passkey Tab (NEW)                                                      │
│       ├── PasskeyRegistration.vue (Component)                               │
│       └── usePasskey.ts (Composable)                                        │
│                                                                             │
│  WebAuthn Browser API                                                       │
│  └── navigator.credentials.create() / .get()                                │
└─────────────────────────────────────────────────────────────────────────────┘
                                    │
                                    │ HTTPS
                                    ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                              Backend (Go)                                    │
├─────────────────────────────────────────────────────────────────────────────┤
│  HTTP Layer (interfaces/http/handlers/)                                     │
│  ├── passkey_handler.go                                                     │
│  │   ├── POST /auth/passkey/register/begin                                  │
│  │   ├── POST /auth/passkey/register/finish                                 │
│  │   ├── POST /auth/passkey/login/begin                                     │
│  │   └── POST /auth/passkey/login/finish                                    │
│  └── team_invitation_handler.go (modified)                                  │
│       └── POST /invitations/accept (extended with passkey support)          │
├─────────────────────────────────────────────────────────────────────────────┤
│  Application Layer (application/services/)                                  │
│  ├── passkey_service.go                                                     │
│  │   ├── BeginRegistration()                                                │
│  │   ├── FinishRegistration()                                               │
│  │   ├── BeginLogin()                                                       │
│  │   └── FinishLogin()                                                      │
│  └── team_invitation_service.go (modified)                                  │
│       └── AcceptInvitation() with passkey auth method                       │
├─────────────────────────────────────────────────────────────────────────────┤
│  Domain Layer (domain/)                                                     │
│  ├── passkey_credential.go                                                  │
│  │   ├── PasskeyCredential entity                                           │
│  │   └── WebAuthnUser interface implementation                              │
│  └── passkey_session.go                                                     │
│       └── PasskeySession (temporary challenge storage)                      │
├─────────────────────────────────────────────────────────────────────────────┤
│  Infrastructure Layer (infrastructure/repositories/)                        │
│  ├── passkey_credential_repository.go                                       │
│  └── passkey_session_repository.go (in-memory or Redis)                     │
└─────────────────────────────────────────────────────────────────────────────┘
                                    │
                                    │
                                    ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                              Database                                        │
├─────────────────────────────────────────────────────────────────────────────┤
│  auth.passkey_credentials                                                   │
│  ├── id (UUID)                                                              │
│  ├── user_id (UUID, FK)                                                     │
│  ├── tenant_id (UUID, FK)                                                   │
│  ├── credential_id (BYTEA, UNIQUE)                                          │
│  ├── public_key (BYTEA)                                                     │
│  ├── attestation_type (VARCHAR)                                             │
│  ├── transport (JSONB)                                                      │
│  ├── sign_count (INTEGER)                                                   │
│  ├── aaguid (BYTEA)                                                         │
│  ├── clone_warning (BOOLEAN)                                                │
│  ├── name (VARCHAR) - user-friendly name                                    │
│  ├── created_at, updated_at, last_used_at                                   │
│  └── is_active (BOOLEAN)                                                    │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 2.2 Authentication Flow Comparison

| Step | Password | Magic Link | Passkey (NEW) |
|------|----------|------------|---------------|
| 1 | Enter password | Click "Send Magic Link" | Click "Register Passkey" |
| 2 | Submit form | Check email | Browser shows biometric prompt |
| 3 | Server validates hash | Click link in email | Authenticator creates credential |
| 4 | JWT issued | Server validates token | Server validates attestation |
| 5 | Redirect to dashboard | JWT issued | JWT issued |
| 6 | - | Redirect to dashboard | Redirect to dashboard |

---

## 3. Database Schema Design Rationale

### 3.1 Schema Placement Decision: `auth` vs `user_management`

The passkey tables are placed in the **`auth`** schema, not `user_management`. This decision follows the existing architectural patterns:

#### `auth` Schema (Authentication Mechanisms)
Contains tables for **how users prove their identity**:
- `auth.sessions` - Active user sessions
- `auth.refresh_tokens` - JWT refresh tokens
- `auth.password_reset_tokens` - Password reset flow
- `auth.email_verification_tokens` - Email verification
- `auth.two_factor_auth` - 2FA settings
- `auth.login_attempts` - Login tracking/rate limiting
- `auth.api_keys` - API authentication
- `auth.oauth_providers` / `auth.oauth_accounts` - OAuth integration
- **`auth.passkey_credentials`** - WebAuthn/Passkey credentials ← NEW
- **`auth.passkey_sessions`** - WebAuthn challenge storage ← NEW

#### `user_management` Schema (User Identity & Workflows)
Contains tables for **user records and user-related workflows**:
- `user_management.users` - User records
- `user_management.magic_links` - One-time use links (tightly coupled to invitation workflow)
- `user_management.team_invitations` - Team invitation records
- `user_management.roles`, `permissions`, etc.

#### Why `auth` is Correct for Passkeys

1. **Passkeys are authentication credentials** - They're a method to prove identity (like sessions, refresh tokens, OAuth), not a one-time workflow artifact like magic links.

2. **Long-term persistence** - Unlike magic links (one-time use, deleted after use), passkey credentials are permanent and persist across sessions. They're stored like OAuth accounts or 2FA settings.

3. **Used for regular login** - Passkeys will be used not just for invitation acceptance, but for regular user login. This aligns with the auth schema's purpose.

4. **Follows existing patterns** - OAuth accounts, 2FA, and API keys are all in `auth` because they're authentication mechanisms.

#### Why Magic Links are in `user_management`

Magic links are the exception because:
- They're **one-time use** tokens (deleted immediately after use)
- They're tightly coupled to specific **user workflows** (invitation acceptance, password reset)
- They don't persist as credentials - they're ephemeral

#### Summary Table

| Artifact | Schema | Reason |
|----------|--------|--------|
| Passkey Credentials | `auth` | Permanent authentication credential |
| Passkey Sessions | `auth` | Challenge storage for auth flow |
| Magic Links | `user_management` | One-time workflow artifact |
| OAuth Accounts | `auth` | Permanent authentication credential |
| Sessions | `auth` | Authentication state |
| Users | `user_management` | User identity records |

---

## 4. Database Schema

### 4.1 New Tables

```sql
-- Migration: 20251127000001_webauthn_passkey_support.sql

-- Passkey credentials table
CREATE TABLE IF NOT EXISTS auth.passkey_credentials (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES user_management.users(id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,

    -- WebAuthn credential data
    credential_id BYTEA NOT NULL,
    public_key BYTEA NOT NULL,
    attestation_type VARCHAR(50) NOT NULL DEFAULT 'none',
    transport JSONB DEFAULT '[]'::jsonb,

    -- Counter for detecting cloned authenticators
    sign_count INTEGER NOT NULL DEFAULT 0,

    -- Authenticator metadata
    aaguid BYTEA,
    clone_warning BOOLEAN NOT NULL DEFAULT FALSE,

    -- User-friendly identification
    name VARCHAR(255),

    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_used_at TIMESTAMP WITH TIME ZONE,

    -- Soft delete
    is_active BOOLEAN NOT NULL DEFAULT TRUE,

    -- Constraints
    CONSTRAINT uq_passkey_credential_id UNIQUE (credential_id)
);

-- Indexes for performance
CREATE INDEX IF NOT EXISTS idx_passkey_credentials_user_id
    ON auth.passkey_credentials(user_id);
CREATE INDEX IF NOT EXISTS idx_passkey_credentials_tenant_id
    ON auth.passkey_credentials(tenant_id);
CREATE INDEX IF NOT EXISTS idx_passkey_credentials_credential_id
    ON auth.passkey_credentials(credential_id);
CREATE INDEX IF NOT EXISTS idx_passkey_credentials_active
    ON auth.passkey_credentials(user_id, is_active) WHERE is_active = TRUE;

-- Comments for documentation
COMMENT ON TABLE auth.passkey_credentials IS 'Stores WebAuthn/Passkey credentials for passwordless authentication';
COMMENT ON COLUMN auth.passkey_credentials.credential_id IS 'Raw credential ID from WebAuthn registration';
COMMENT ON COLUMN auth.passkey_credentials.public_key IS 'COSE-encoded public key for signature verification';
COMMENT ON COLUMN auth.passkey_credentials.sign_count IS 'Counter value for clone detection';
COMMENT ON COLUMN auth.passkey_credentials.aaguid IS 'Authenticator Attestation GUID for device identification';

-- Passkey sessions (temporary challenge storage)
-- Note: Could use Redis for production, but PostgreSQL works for MVP
CREATE TABLE IF NOT EXISTS auth.passkey_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES user_management.users(id) ON DELETE CASCADE,
    email VARCHAR(255),  -- For registration during invitation acceptance
    tenant_id UUID REFERENCES tenant.organizations(id) ON DELETE CASCADE,

    -- Challenge data
    challenge BYTEA NOT NULL,
    session_data JSONB NOT NULL,  -- Stores WebAuthn session for verification

    -- Operation type
    operation VARCHAR(20) NOT NULL CHECK (operation IN ('registration', 'login')),

    -- Context for invitation acceptance
    invitation_token VARCHAR(255),
    first_name VARCHAR(100),
    last_name VARCHAR(100),

    -- Expiration
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,

    -- Constraints
    CONSTRAINT uq_passkey_session_challenge UNIQUE (challenge)
);

-- Index for cleanup and lookup
CREATE INDEX IF NOT EXISTS idx_passkey_sessions_expires_at
    ON auth.passkey_sessions(expires_at);
CREATE INDEX IF NOT EXISTS idx_passkey_sessions_email
    ON auth.passkey_sessions(email) WHERE email IS NOT NULL;

-- Cleanup function for expired sessions
CREATE OR REPLACE FUNCTION auth.cleanup_expired_passkey_sessions()
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    DELETE FROM auth.passkey_sessions
    WHERE expires_at < CURRENT_TIMESTAMP;
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

COMMENT ON TABLE auth.passkey_sessions IS 'Temporary storage for WebAuthn registration/login challenges';
COMMENT ON COLUMN auth.passkey_sessions.session_data IS 'Serialized WebAuthn session state for verification';
```

### 4.2 Schema Relationships

```
┌─────────────────────────┐       ┌─────────────────────────┐
│   tenant.organizations  │       │ user_management.users   │
│   (id)                  │◄──────│ (id, tenant_id)         │
└─────────────────────────┘       └─────────────────────────┘
           │                                  │
           │                                  │
           │     ┌────────────────────────────┴────────────────────────────┐
           │     │                                                         │
           ▼     ▼                                                         ▼
┌─────────────────────────┐                               ┌─────────────────────────┐
│ auth.passkey_credentials│                               │ auth.passkey_sessions   │
│ (user_id, tenant_id)    │                               │ (user_id, tenant_id)    │
│ - credential_id         │                               │ - challenge             │
│ - public_key            │                               │ - session_data          │
│ - sign_count            │                               │ - invitation_token      │
└─────────────────────────┘                               └─────────────────────────┘
```

---

## 4. API Design

### 4.1 Passkey Registration (During Invitation Acceptance)

#### Step 1: Begin Registration

```
POST /api/v1/auth/passkey/register/begin

Request:
{
  "invitation_token": "abc123...",
  "first_name": "John",
  "last_name": "Doe"
}

Response (200):
{
  "success": true,
  "data": {
    "session_id": "uuid",
    "options": {
      "publicKey": {
        "challenge": "base64url-encoded-challenge",
        "rp": {
          "name": "MAAGI",
          "id": "maagi.io"
        },
        "user": {
          "id": "base64url-encoded-user-id",
          "name": "john.doe@example.com",
          "displayName": "John Doe"
        },
        "pubKeyCredParams": [
          { "alg": -7, "type": "public-key" },
          { "alg": -257, "type": "public-key" }
        ],
        "timeout": 60000,
        "attestation": "none",
        "authenticatorSelection": {
          "authenticatorAttachment": "platform",
          "residentKey": "preferred",
          "userVerification": "required"
        }
      }
    }
  }
}

Response (400):
{
  "success": false,
  "error": "Invalid or expired invitation token"
}
```

#### Step 2: Finish Registration

```
POST /api/v1/auth/passkey/register/finish

Request:
{
  "session_id": "uuid",
  "credential": {
    "id": "base64url-credential-id",
    "rawId": "base64url-raw-id",
    "type": "public-key",
    "response": {
      "clientDataJSON": "base64url-encoded",
      "attestationObject": "base64url-encoded"
    },
    "authenticatorAttachment": "platform"
  }
}

Response (200):
{
  "success": true,
  "message": "Invitation accepted successfully",
  "data": {
    "user": {
      "id": "user-uuid",
      "email": "john.doe@example.com",
      "first_name": "John",
      "last_name": "Doe",
      "tenant_id": "tenant-uuid",
      "roles": ["property_manager"]
    },
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
    "expires_in": 3600
  }
}

Response (400):
{
  "success": false,
  "error": "Passkey registration failed: invalid attestation"
}
```

### 4.2 Passkey Login (Future Use)

#### Step 1: Begin Login

```
POST /api/v1/auth/passkey/login/begin

Request:
{
  "email": "john.doe@example.com"
}

Response (200):
{
  "success": true,
  "data": {
    "session_id": "uuid",
    "options": {
      "publicKey": {
        "challenge": "base64url-encoded-challenge",
        "timeout": 60000,
        "rpId": "maagi.io",
        "allowCredentials": [
          {
            "type": "public-key",
            "id": "base64url-credential-id",
            "transports": ["internal"]
          }
        ],
        "userVerification": "required"
      }
    }
  }
}
```

#### Step 2: Finish Login

```
POST /api/v1/auth/passkey/login/finish

Request:
{
  "session_id": "uuid",
  "credential": {
    "id": "base64url-credential-id",
    "rawId": "base64url-raw-id",
    "type": "public-key",
    "response": {
      "clientDataJSON": "base64url-encoded",
      "authenticatorData": "base64url-encoded",
      "signature": "base64url-encoded",
      "userHandle": "base64url-encoded"
    }
  }
}

Response (200):
{
  "success": true,
  "data": {
    "user": { ... },
    "access_token": "...",
    "refresh_token": "...",
    "expires_in": 3600
  }
}
```

### 4.3 Extended Invitation Accept Endpoint

The existing `/api/v1/invitations/accept` endpoint will be extended:

```
POST /api/v1/invitations/accept

// Option 1: Password (existing)
{
  "token": "invitation-token",
  "first_name": "John",
  "last_name": "Doe",
  "password": "securePassword123"
}

// Option 2: Magic Link (existing)
{
  "token": "invitation-token",
  "first_name": "John",
  "last_name": "Doe",
  "magic_link_token": "magic-link-token"
}

// Option 3: Passkey (NEW)
{
  "token": "invitation-token",
  "first_name": "John",
  "last_name": "Doe",
  "passkey_session_id": "uuid",
  "passkey_credential": {
    "id": "base64url-credential-id",
    "rawId": "base64url-raw-id",
    "type": "public-key",
    "response": {
      "clientDataJSON": "base64url-encoded",
      "attestationObject": "base64url-encoded"
    }
  }
}
```

---

## 5. Domain Model

### 5.1 PasskeyCredential Entity

```go
// internal/modules/auth/domain/passkey_credential.go

package domain

import (
    "time"

    "github.com/go-webauthn/webauthn/webauthn"
    "github.com/google/uuid"
)

// PasskeyCredential represents a WebAuthn credential stored for a user
type PasskeyCredential struct {
    ID              uuid.UUID
    UserID          uuid.UUID
    TenantID        uuid.UUID

    // WebAuthn credential data
    CredentialID    []byte
    PublicKey       []byte
    AttestationType string
    Transport       []string

    // Security
    SignCount       uint32
    AAGUID          []byte
    CloneWarning    bool

    // Metadata
    Name            string

    // Timestamps
    CreatedAt       time.Time
    UpdatedAt       time.Time
    LastUsedAt      *time.Time

    // Status
    IsActive        bool
}

// ToWebAuthnCredential converts to go-webauthn library format
func (p *PasskeyCredential) ToWebAuthnCredential() webauthn.Credential {
    transports := make([]protocol.AuthenticatorTransport, len(p.Transport))
    for i, t := range p.Transport {
        transports[i] = protocol.AuthenticatorTransport(t)
    }

    return webauthn.Credential{
        ID:              p.CredentialID,
        PublicKey:       p.PublicKey,
        AttestationType: p.AttestationType,
        Transport:       transports,
        Authenticator: webauthn.Authenticator{
            AAGUID:       p.AAGUID,
            SignCount:    p.SignCount,
            CloneWarning: p.CloneWarning,
        },
    }
}

// UpdateSignCount updates the sign count after successful authentication
func (p *PasskeyCredential) UpdateSignCount(newCount uint32) error {
    if newCount <= p.SignCount {
        p.CloneWarning = true
        return ErrPossibleClonedAuthenticator
    }
    p.SignCount = newCount
    now := time.Now()
    p.LastUsedAt = &now
    p.UpdatedAt = now
    return nil
}

// Errors
var (
    ErrPossibleClonedAuthenticator = errors.New("possible cloned authenticator detected")
    ErrCredentialNotFound          = errors.New("passkey credential not found")
    ErrInvalidCredential           = errors.New("invalid passkey credential")
)
```

### 5.2 PasskeySession Entity

```go
// internal/modules/auth/domain/passkey_session.go

package domain

import (
    "encoding/json"
    "time"

    "github.com/go-webauthn/webauthn/webauthn"
    "github.com/google/uuid"
)

// PasskeyOperation defines the type of passkey operation
type PasskeyOperation string

const (
    PasskeyOperationRegistration PasskeyOperation = "registration"
    PasskeyOperationLogin        PasskeyOperation = "login"
)

// PasskeySession stores temporary WebAuthn session data
type PasskeySession struct {
    ID              uuid.UUID
    UserID          *uuid.UUID  // nil during registration
    Email           string      // Used during invitation registration
    TenantID        *uuid.UUID  // nil during invitation registration

    // Challenge
    Challenge       []byte
    SessionData     []byte      // Serialized webauthn.SessionData

    // Operation context
    Operation       PasskeyOperation
    InvitationToken string      // For invitation acceptance flow
    FirstName       string
    LastName        string

    // Expiration
    ExpiresAt       time.Time
    CreatedAt       time.Time
}

// NewPasskeySession creates a new session for registration or login
func NewPasskeySession(
    operation PasskeyOperation,
    sessionData *webauthn.SessionData,
    email string,
    invitationToken string,
    firstName string,
    lastName string,
) (*PasskeySession, error) {
    serialized, err := json.Marshal(sessionData)
    if err != nil {
        return nil, err
    }

    return &PasskeySession{
        ID:              uuid.New(),
        Email:           email,
        Challenge:       sessionData.Challenge,
        SessionData:     serialized,
        Operation:       operation,
        InvitationToken: invitationToken,
        FirstName:       firstName,
        LastName:        lastName,
        ExpiresAt:       time.Now().Add(5 * time.Minute), // 5 minute expiry
        CreatedAt:       time.Now(),
    }, nil
}

// GetSessionData deserializes the WebAuthn session data
func (s *PasskeySession) GetSessionData() (*webauthn.SessionData, error) {
    var sessionData webauthn.SessionData
    if err := json.Unmarshal(s.SessionData, &sessionData); err != nil {
        return nil, err
    }
    return &sessionData, nil
}

// IsExpired checks if the session has expired
func (s *PasskeySession) IsExpired() bool {
    return time.Now().After(s.ExpiresAt)
}
```

### 5.3 WebAuthnUser Interface Implementation

```go
// internal/modules/auth/domain/webauthn_user.go

package domain

import (
    "github.com/go-webauthn/webauthn/webauthn"
    "github.com/google/uuid"
)

// WebAuthnUser implements the webauthn.User interface
type WebAuthnUser struct {
    ID          uuid.UUID
    Email       string
    DisplayName string
    Credentials []PasskeyCredential
}

// WebAuthnID returns the user's ID as bytes (required by webauthn.User)
func (u *WebAuthnUser) WebAuthnID() []byte {
    return u.ID[:]
}

// WebAuthnName returns the user's email (required by webauthn.User)
func (u *WebAuthnUser) WebAuthnName() string {
    return u.Email
}

// WebAuthnDisplayName returns the user's display name (required by webauthn.User)
func (u *WebAuthnUser) WebAuthnDisplayName() string {
    return u.DisplayName
}

// WebAuthnCredentials returns all credentials for the user (required by webauthn.User)
func (u *WebAuthnUser) WebAuthnCredentials() []webauthn.Credential {
    creds := make([]webauthn.Credential, len(u.Credentials))
    for i, c := range u.Credentials {
        creds[i] = c.ToWebAuthnCredential()
    }
    return creds
}

// WebAuthnIcon returns an icon URL (optional, we return empty)
func (u *WebAuthnUser) WebAuthnIcon() string {
    return ""
}
```

---

## 6. Service Layer

### 6.1 PasskeyService Interface

```go
// internal/modules/auth/application/interfaces/passkey_service.go

package interfaces

import (
    "context"

    "github.com/go-webauthn/webauthn/protocol"
    "github.com/google/uuid"
)

type PasskeyService interface {
    // Registration flow
    BeginRegistration(ctx context.Context, req *BeginRegistrationRequest) (*BeginRegistrationResponse, error)
    FinishRegistration(ctx context.Context, req *FinishRegistrationRequest) (*FinishRegistrationResponse, error)

    // Login flow (for future use)
    BeginLogin(ctx context.Context, email string) (*BeginLoginResponse, error)
    FinishLogin(ctx context.Context, req *FinishLoginRequest) (*FinishLoginResponse, error)

    // Validation for invitation acceptance
    ValidateAndCreateCredential(ctx context.Context, sessionID uuid.UUID, credential *protocol.ParsedCredentialCreationData) (*domain.PasskeyCredential, error)
}

type BeginRegistrationRequest struct {
    InvitationToken string
    FirstName       string
    LastName        string
}

type BeginRegistrationResponse struct {
    SessionID uuid.UUID
    Options   *protocol.CredentialCreation
}

type FinishRegistrationRequest struct {
    SessionID  uuid.UUID
    Credential *protocol.ParsedCredentialCreationData
}

type FinishRegistrationResponse struct {
    User         *UserResponse
    AccessToken  string
    RefreshToken string
    ExpiresIn    int
}
```

### 6.2 PasskeyService Implementation

```go
// internal/modules/auth/application/services/passkey_service.go

package services

import (
    "context"
    "fmt"

    "github.com/go-webauthn/webauthn/protocol"
    "github.com/go-webauthn/webauthn/webauthn"
    "github.com/google/uuid"

    "maagi/internal/modules/auth/domain"
)

type PasskeyService struct {
    webAuthn           *webauthn.WebAuthn
    sessionRepo        domain.PasskeySessionRepository
    credentialRepo     domain.PasskeyCredentialRepository
    invitationService  InvitationValidator
    userService        UserCreator
    authService        TokenGenerator
    logger             Logger
}

type PasskeyConfig struct {
    RPDisplayName string // "MAAGI"
    RPID          string // "localhost" or "maagi.io"
    RPOrigins     []string // ["http://localhost:5173", "https://maagi.io"]
}

func NewPasskeyService(
    config PasskeyConfig,
    sessionRepo domain.PasskeySessionRepository,
    credentialRepo domain.PasskeyCredentialRepository,
    invitationService InvitationValidator,
    userService UserCreator,
    authService TokenGenerator,
    logger Logger,
) (*PasskeyService, error) {
    wconfig := &webauthn.Config{
        RPDisplayName: config.RPDisplayName,
        RPID:          config.RPID,
        RPOrigins:     config.RPOrigins,
        AttestationPreference: protocol.PreferNoAttestation,
        AuthenticatorSelection: protocol.AuthenticatorSelection{
            AuthenticatorAttachment: protocol.Platform,
            ResidentKey:             protocol.ResidentKeyPreferred,
            UserVerification:        protocol.VerificationRequired,
        },
    }

    webAuthn, err := webauthn.New(wconfig)
    if err != nil {
        return nil, fmt.Errorf("failed to create webauthn: %w", err)
    }

    return &PasskeyService{
        webAuthn:          webAuthn,
        sessionRepo:       sessionRepo,
        credentialRepo:    credentialRepo,
        invitationService: invitationService,
        userService:       userService,
        authService:       authService,
        logger:            logger,
    }, nil
}

// BeginRegistration starts passkey registration for invitation acceptance
func (s *PasskeyService) BeginRegistration(
    ctx context.Context,
    req *BeginRegistrationRequest,
) (*BeginRegistrationResponse, error) {
    // 1. Validate invitation token
    invitation, err := s.invitationService.ValidateInvitationToken(ctx, req.InvitationToken)
    if err != nil {
        return nil, fmt.Errorf("invalid invitation: %w", err)
    }

    // 2. Create WebAuthn user for registration
    displayName := fmt.Sprintf("%s %s", req.FirstName, req.LastName)
    if displayName == " " {
        displayName = invitation.Email
    }

    webAuthnUser := &domain.WebAuthnUser{
        ID:          uuid.New(), // Temporary ID for registration
        Email:       invitation.Email,
        DisplayName: displayName,
        Credentials: []domain.PasskeyCredential{}, // No existing credentials
    }

    // 3. Generate registration options
    options, sessionData, err := s.webAuthn.BeginRegistration(webAuthnUser)
    if err != nil {
        return nil, fmt.Errorf("failed to begin registration: %w", err)
    }

    // 4. Store session
    session, err := domain.NewPasskeySession(
        domain.PasskeyOperationRegistration,
        sessionData,
        invitation.Email,
        req.InvitationToken,
        req.FirstName,
        req.LastName,
    )
    if err != nil {
        return nil, fmt.Errorf("failed to create session: %w", err)
    }

    if err := s.sessionRepo.Create(ctx, session); err != nil {
        return nil, fmt.Errorf("failed to store session: %w", err)
    }

    return &BeginRegistrationResponse{
        SessionID: session.ID,
        Options:   options,
    }, nil
}

// FinishRegistration completes passkey registration and accepts invitation
func (s *PasskeyService) FinishRegistration(
    ctx context.Context,
    req *FinishRegistrationRequest,
) (*FinishRegistrationResponse, error) {
    // 1. Get session
    session, err := s.sessionRepo.GetByID(ctx, req.SessionID)
    if err != nil {
        return nil, fmt.Errorf("session not found: %w", err)
    }

    if session.IsExpired() {
        return nil, domain.ErrSessionExpired
    }

    // 2. Validate invitation is still valid
    invitation, err := s.invitationService.ValidateInvitationToken(ctx, session.InvitationToken)
    if err != nil {
        return nil, fmt.Errorf("invitation no longer valid: %w", err)
    }

    // 3. Recreate WebAuthn user
    displayName := fmt.Sprintf("%s %s", session.FirstName, session.LastName)
    webAuthnUser := &domain.WebAuthnUser{
        ID:          uuid.New(),
        Email:       session.Email,
        DisplayName: displayName,
        Credentials: []domain.PasskeyCredential{},
    }

    // 4. Get session data
    sessionData, err := session.GetSessionData()
    if err != nil {
        return nil, fmt.Errorf("failed to get session data: %w", err)
    }

    // 5. Verify credential
    credential, err := s.webAuthn.FinishRegistration(webAuthnUser, *sessionData, req.Credential)
    if err != nil {
        return nil, fmt.Errorf("failed to verify credential: %w", err)
    }

    // 6. Create user via invitation acceptance
    user, err := s.userService.CreateUserFromInvitation(ctx, &CreateUserFromInvitationRequest{
        InvitationToken: session.InvitationToken,
        FirstName:       session.FirstName,
        LastName:        session.LastName,
        Passwordless:    true,
    })
    if err != nil {
        return nil, fmt.Errorf("failed to create user: %w", err)
    }

    // 7. Store passkey credential
    passkeyCredential := &domain.PasskeyCredential{
        ID:              uuid.New(),
        UserID:          user.ID,
        TenantID:        user.TenantID,
        CredentialID:    credential.ID,
        PublicKey:       credential.PublicKey,
        AttestationType: credential.AttestationType,
        Transport:       toStringSlice(credential.Transport),
        SignCount:       credential.Authenticator.SignCount,
        AAGUID:          credential.Authenticator.AAGUID,
        CloneWarning:    credential.Authenticator.CloneWarning,
        Name:            "Primary Passkey",
        IsActive:        true,
    }

    if err := s.credentialRepo.Create(ctx, passkeyCredential); err != nil {
        return nil, fmt.Errorf("failed to store credential: %w", err)
    }

    // 8. Generate JWT tokens
    tokens, err := s.authService.GenerateTokens(ctx, user)
    if err != nil {
        return nil, fmt.Errorf("failed to generate tokens: %w", err)
    }

    // 9. Clean up session
    _ = s.sessionRepo.Delete(ctx, session.ID)

    return &FinishRegistrationResponse{
        User:         toUserResponse(user),
        AccessToken:  tokens.AccessToken,
        RefreshToken: tokens.RefreshToken,
        ExpiresIn:    tokens.ExpiresIn,
    }, nil
}
```

---

## 7. Test Strategy

### 7.1 Unit Tests

```go
// internal/modules/auth/application/services/passkey_service_test.go

package services

import (
    "context"
    "testing"

    "github.com/stretchr/testify/suite"
    "github.com/stretchr/testify/mock"
)

type PasskeyServiceTestSuite struct {
    suite.Suite
    service              *PasskeyService
    mockSessionRepo      *MockPasskeySessionRepository
    mockCredentialRepo   *MockPasskeyCredentialRepository
    mockInvitationService *MockInvitationValidator
    mockUserService      *MockUserCreator
    mockAuthService      *MockTokenGenerator
    mockLogger           *MockLogger
    ctx                  context.Context
}

func TestPasskeyServiceTestSuite(t *testing.T) {
    suite.Run(t, new(PasskeyServiceTestSuite))
}

func (suite *PasskeyServiceTestSuite) SetupTest() {
    suite.mockSessionRepo = new(MockPasskeySessionRepository)
    suite.mockCredentialRepo = new(MockPasskeyCredentialRepository)
    suite.mockInvitationService = new(MockInvitationValidator)
    suite.mockUserService = new(MockUserCreator)
    suite.mockAuthService = new(MockTokenGenerator)
    suite.mockLogger = new(MockLogger)
    suite.ctx = context.Background()

    // Create service with test config
    var err error
    suite.service, err = NewPasskeyService(
        PasskeyConfig{
            RPDisplayName: "Test MAAGI",
            RPID:          "localhost",
            RPOrigins:     []string{"http://localhost:5173"},
        },
        suite.mockSessionRepo,
        suite.mockCredentialRepo,
        suite.mockInvitationService,
        suite.mockUserService,
        suite.mockAuthService,
        suite.mockLogger,
    )
    suite.Require().NoError(err)
}

func (suite *PasskeyServiceTestSuite) TestBeginRegistration_Success() {
    // Arrange
    invitation := &Invitation{
        Email:  "test@example.com",
        Role:   "property_manager",
        Status: "pending",
    }
    suite.mockInvitationService.On("ValidateInvitationToken", suite.ctx, "valid-token").
        Return(invitation, nil)
    suite.mockSessionRepo.On("Create", suite.ctx, mock.AnythingOfType("*domain.PasskeySession")).
        Return(nil)

    // Act
    resp, err := suite.service.BeginRegistration(suite.ctx, &BeginRegistrationRequest{
        InvitationToken: "valid-token",
        FirstName:       "John",
        LastName:        "Doe",
    })

    // Assert
    suite.NoError(err)
    suite.NotNil(resp)
    suite.NotEmpty(resp.SessionID)
    suite.NotNil(resp.Options)
    suite.Equal("localhost", resp.Options.Response.RelyingParty.ID)
    suite.mockInvitationService.AssertExpectations(suite.T())
    suite.mockSessionRepo.AssertExpectations(suite.T())
}

func (suite *PasskeyServiceTestSuite) TestBeginRegistration_InvalidInvitation() {
    // Arrange
    suite.mockInvitationService.On("ValidateInvitationToken", suite.ctx, "invalid-token").
        Return(nil, domain.ErrInvalidInvitationToken)

    // Act
    resp, err := suite.service.BeginRegistration(suite.ctx, &BeginRegistrationRequest{
        InvitationToken: "invalid-token",
        FirstName:       "John",
        LastName:        "Doe",
    })

    // Assert
    suite.Error(err)
    suite.Nil(resp)
    suite.Contains(err.Error(), "invalid invitation")
}

func (suite *PasskeyServiceTestSuite) TestFinishRegistration_SessionExpired() {
    // Arrange
    expiredSession := &domain.PasskeySession{
        ID:        uuid.New(),
        ExpiresAt: time.Now().Add(-1 * time.Hour), // Expired
    }
    suite.mockSessionRepo.On("GetByID", suite.ctx, mock.AnythingOfType("uuid.UUID")).
        Return(expiredSession, nil)

    // Act
    resp, err := suite.service.FinishRegistration(suite.ctx, &FinishRegistrationRequest{
        SessionID: expiredSession.ID,
    })

    // Assert
    suite.Error(err)
    suite.Nil(resp)
    suite.ErrorIs(err, domain.ErrSessionExpired)
}

// Additional test cases...
func (suite *PasskeyServiceTestSuite) TestFinishRegistration_Success() { /* ... */ }
func (suite *PasskeyServiceTestSuite) TestBeginLogin_NoCredentials() { /* ... */ }
func (suite *PasskeyServiceTestSuite) TestFinishLogin_InvalidSignature() { /* ... */ }
func (suite *PasskeyServiceTestSuite) TestFinishLogin_ClonedAuthenticator() { /* ... */ }
```

### 7.2 Integration Tests

```go
// internal/modules/auth/infrastructure/repositories/passkey_repository_integration_test.go

package repositories

import (
    "context"
    "testing"
    "time"

    "github.com/google/uuid"
    "github.com/stretchr/testify/suite"
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"

    "maagi/internal/modules/auth/domain"
)

type PasskeyRepositoryIntegrationTestSuite struct {
    suite.Suite
    db         *gorm.DB
    repo       *PasskeyCredentialRepository
    sessionRepo *PasskeySessionRepository
    ctx        context.Context
    testUserID uuid.UUID
    testTenantID uuid.UUID
}

func TestPasskeyRepositoryIntegrationTestSuite(t *testing.T) {
    suite.Run(t, new(PasskeyRepositoryIntegrationTestSuite))
}

func (suite *PasskeyRepositoryIntegrationTestSuite) SetupTest() {
    // Use SQLite for fast in-memory testing
    db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
    suite.Require().NoError(err)

    // Auto-migrate test schema
    err = db.AutoMigrate(
        &PasskeyCredentialModel{},
        &PasskeySessionModel{},
    )
    suite.Require().NoError(err)

    suite.db = db
    suite.repo = NewPasskeyCredentialRepository(db)
    suite.sessionRepo = NewPasskeySessionRepository(db)
    suite.ctx = context.Background()
    suite.testUserID = uuid.New()
    suite.testTenantID = uuid.New()
}

func (suite *PasskeyRepositoryIntegrationTestSuite) TearDownTest() {
    sqlDB, _ := suite.db.DB()
    sqlDB.Close()
}

func (suite *PasskeyRepositoryIntegrationTestSuite) TestCreate_Success() {
    credential := &domain.PasskeyCredential{
        ID:              uuid.New(),
        UserID:          suite.testUserID,
        TenantID:        suite.testTenantID,
        CredentialID:    []byte("test-credential-id"),
        PublicKey:       []byte("test-public-key"),
        AttestationType: "none",
        Transport:       []string{"internal"},
        SignCount:       0,
        Name:            "Test Passkey",
        IsActive:        true,
    }

    err := suite.repo.Create(suite.ctx, credential)
    suite.NoError(err)

    // Verify persistence
    retrieved, err := suite.repo.GetByCredentialID(suite.ctx, credential.CredentialID)
    suite.NoError(err)
    suite.Equal(credential.UserID, retrieved.UserID)
    suite.Equal(credential.PublicKey, retrieved.PublicKey)
}

func (suite *PasskeyRepositoryIntegrationTestSuite) TestGetByUserID_MultipleCredentials() {
    // Create multiple credentials for same user
    for i := 0; i < 3; i++ {
        credential := &domain.PasskeyCredential{
            ID:           uuid.New(),
            UserID:       suite.testUserID,
            TenantID:     suite.testTenantID,
            CredentialID: []byte(fmt.Sprintf("credential-%d", i)),
            PublicKey:    []byte(fmt.Sprintf("public-key-%d", i)),
            Name:         fmt.Sprintf("Passkey %d", i),
            IsActive:     true,
        }
        err := suite.repo.Create(suite.ctx, credential)
        suite.Require().NoError(err)
    }

    // Retrieve all
    credentials, err := suite.repo.GetByUserID(suite.ctx, suite.testUserID)
    suite.NoError(err)
    suite.Len(credentials, 3)
}

func (suite *PasskeyRepositoryIntegrationTestSuite) TestUpdateSignCount() {
    credential := &domain.PasskeyCredential{
        ID:           uuid.New(),
        UserID:       suite.testUserID,
        TenantID:     suite.testTenantID,
        CredentialID: []byte("test-credential"),
        PublicKey:    []byte("test-key"),
        SignCount:    5,
        IsActive:     true,
    }
    err := suite.repo.Create(suite.ctx, credential)
    suite.Require().NoError(err)

    // Update sign count
    err = suite.repo.UpdateSignCount(suite.ctx, credential.ID, 10)
    suite.NoError(err)

    // Verify
    retrieved, err := suite.repo.GetByCredentialID(suite.ctx, credential.CredentialID)
    suite.NoError(err)
    suite.Equal(uint32(10), retrieved.SignCount)
}

func (suite *PasskeyRepositoryIntegrationTestSuite) TestSession_CreateAndRetrieve() {
    session := &domain.PasskeySession{
        ID:              uuid.New(),
        Email:           "test@example.com",
        Challenge:       []byte("test-challenge"),
        SessionData:     []byte(`{"test": "data"}`),
        Operation:       domain.PasskeyOperationRegistration,
        InvitationToken: "test-invitation-token",
        FirstName:       "John",
        LastName:        "Doe",
        ExpiresAt:       time.Now().Add(5 * time.Minute),
    }

    err := suite.sessionRepo.Create(suite.ctx, session)
    suite.NoError(err)

    retrieved, err := suite.sessionRepo.GetByID(suite.ctx, session.ID)
    suite.NoError(err)
    suite.Equal(session.Email, retrieved.Email)
    suite.Equal(session.InvitationToken, retrieved.InvitationToken)
}

func (suite *PasskeyRepositoryIntegrationTestSuite) TestSession_Delete() {
    session := &domain.PasskeySession{
        ID:        uuid.New(),
        Challenge: []byte("test-challenge"),
        ExpiresAt: time.Now().Add(5 * time.Minute),
    }

    err := suite.sessionRepo.Create(suite.ctx, session)
    suite.Require().NoError(err)

    err = suite.sessionRepo.Delete(suite.ctx, session.ID)
    suite.NoError(err)

    _, err = suite.sessionRepo.GetByID(suite.ctx, session.ID)
    suite.Error(err)
}
```

### 7.3 Handler Tests

```go
// internal/modules/auth/interfaces/http/handlers/passkey_handler_test.go

package handlers

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

func TestPasskeyHandler_BeginRegistration_Success(t *testing.T) {
    // Setup
    gin.SetMode(gin.TestMode)
    mockService := new(MockPasskeyService)
    handler := NewPasskeyHandler(mockService, nil)

    router := gin.New()
    router.POST("/auth/passkey/register/begin", handler.BeginRegistration)

    // Mock expectations
    mockService.On("BeginRegistration", mock.Anything, mock.AnythingOfType("*BeginRegistrationRequest")).
        Return(&BeginRegistrationResponse{
            SessionID: uuid.New(),
            Options:   &protocol.CredentialCreation{},
        }, nil)

    // Request
    reqBody := `{"invitation_token": "test-token", "first_name": "John", "last_name": "Doe"}`
    req := httptest.NewRequest(http.MethodPost, "/auth/passkey/register/begin", bytes.NewBufferString(reqBody))
    req.Header.Set("Content-Type", "application/json")

    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    // Assert
    assert.Equal(t, http.StatusOK, w.Code)

    var response map[string]interface{}
    err := json.Unmarshal(w.Body.Bytes(), &response)
    assert.NoError(t, err)
    assert.True(t, response["success"].(bool))
    mockService.AssertExpectations(t)
}

func TestPasskeyHandler_BeginRegistration_InvalidRequest(t *testing.T) {
    gin.SetMode(gin.TestMode)
    mockService := new(MockPasskeyService)
    handler := NewPasskeyHandler(mockService, nil)

    router := gin.New()
    router.POST("/auth/passkey/register/begin", handler.BeginRegistration)

    // Request without invitation_token
    reqBody := `{"first_name": "John"}`
    req := httptest.NewRequest(http.MethodPost, "/auth/passkey/register/begin", bytes.NewBufferString(reqBody))
    req.Header.Set("Content-Type", "application/json")

    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestPasskeyHandler_FinishRegistration_Success(t *testing.T) {
    // Similar pattern...
}

func TestPasskeyHandler_FinishRegistration_ExpiredSession(t *testing.T) {
    // Test expired session handling...
}
```

### 7.4 E2E API Tests

```go
// tests/api/passkey_api_test.go

package api

import (
    "testing"

    "github.com/stretchr/testify/suite"
)

type PasskeyAPITestSuite struct {
    suite.Suite
    baseURL string
    client  *http.Client
}

func TestPasskeyAPITestSuite(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping API tests in short mode")
    }
    suite.Run(t, new(PasskeyAPITestSuite))
}

func (suite *PasskeyAPITestSuite) SetupSuite() {
    suite.baseURL = "http://localhost:8080/api/v1"
    suite.client = &http.Client{Timeout: 10 * time.Second}
}

func (suite *PasskeyAPITestSuite) TestPasskeyRegistrationFlow() {
    // 1. Create invitation
    invitationToken := suite.createTestInvitation("passkey-test@example.com")

    // 2. Begin registration
    beginResp := suite.beginPasskeyRegistration(invitationToken, "Test", "User")
    suite.NotEmpty(beginResp.SessionID)
    suite.NotNil(beginResp.Options)

    // Note: Actual WebAuthn credential creation requires browser
    // In API tests, we mock the credential response

    // 3. Finish registration with mock credential
    // This tests the server-side validation logic
}
```

---

## 8. Security Considerations

### 8.1 Threat Model

| Threat | Mitigation |
|--------|------------|
| Replay attacks | Challenge is single-use and expires in 5 minutes |
| Credential cloning | Sign count validation with clone warning |
| Man-in-the-middle | TLS required, origin validation in WebAuthn |
| Session hijacking | Session bound to challenge, short expiry |
| Brute force | No secrets to brute force (asymmetric crypto) |

### 8.2 Data Protection

- **Public keys**: Stored in plaintext (not sensitive)
- **Credential IDs**: Stored in plaintext (public by design)
- **AAGUID**: Stored for audit/device identification
- **Session data**: Encrypted at rest, short TTL

### 8.3 Configuration Security

```go
// Production configuration
PasskeyConfig{
    RPDisplayName: "MAAGI Property Management",
    RPID:          "maagi.io",                    // Must match domain
    RPOrigins:     []string{"https://maagi.io"}, // HTTPS only
}

// Development configuration
PasskeyConfig{
    RPDisplayName: "MAAGI (Development)",
    RPID:          "localhost",
    RPOrigins:     []string{"http://localhost:5173"},
}
```

---

## 9. Implementation Checklist

### Phase 6: Backend (Current)

- [ ] Add `go-webauthn/webauthn` to go.mod
- [ ] Create database migration `20251127000001_webauthn_passkey_support.sql`
- [ ] Implement domain entities:
  - [ ] `passkey_credential.go`
  - [ ] `passkey_session.go`
  - [ ] `webauthn_user.go`
- [ ] Implement repositories:
  - [ ] `passkey_credential_repository.go`
  - [ ] `passkey_session_repository.go`
- [ ] Implement PasskeyService:
  - [ ] `BeginRegistration()`
  - [ ] `FinishRegistration()`
  - [ ] `BeginLogin()` (for future)
  - [ ] `FinishLogin()` (for future)
- [ ] Implement HTTP handler:
  - [ ] `passkey_handler.go`
  - [ ] Route registration
- [ ] Extend team invitation service for passkey auth
- [ ] Write tests:
  - [ ] Unit tests for service
  - [ ] Integration tests for repositories
  - [ ] Handler tests
- [ ] Update bootstrap/dependency injection
- [ ] Update progress report

### Phase 7: Frontend (Next)

- [ ] Add `@simplewebauthn/browser` to package.json
- [ ] Create `usePasskey.ts` composable
- [ ] Create `PasskeyRegistration.vue` component
- [ ] Update `InvitationAcceptanceView.vue` with Passkey tab
- [ ] Add passkey service methods to `teamInvitation.service.ts`
- [ ] Add translations (EN/FR)
- [ ] Write tests:
  - [ ] Composable unit tests
  - [ ] E2E tests with Playwright

---

## 10. References

- [WebAuthn Specification](https://www.w3.org/TR/webauthn-2/)
- [go-webauthn Library](https://github.com/go-webauthn/webauthn)
- [SimpleWebAuthn (Frontend)](https://simplewebauthn.dev/)
- [FIDO Alliance](https://fidoalliance.org/)
- [Passkeys.dev](https://passkeys.dev/)
