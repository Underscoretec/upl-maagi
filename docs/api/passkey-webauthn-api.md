# Passkey/WebAuthn API Documentation

This document describes the WebAuthn/FIDO2 passkey authentication endpoints in the MAAGI platform.

## Overview

MAAGI supports passwordless authentication via WebAuthn passkeys. Users can register passkeys (biometrics, security keys, etc.) and use them for secure, phishing-resistant authentication.

## Registration Flows

There are **two distinct passkey registration flows** with separate endpoints:

### 1. Invitation-Based Registration (Unauthenticated)
For new users accepting team invitations who don't have an account yet.

### 2. Authenticated Registration
For existing logged-in users adding additional passkeys to their account.

## Why Separate Endpoints?

A single unified endpoint was not feasible due to fundamental differences in:

| Aspect | Invitation Flow | Authenticated Flow |
|--------|-----------------|-------------------|
| **Authentication State** | Unauthenticated (no JWT) | Authenticated (requires JWT) |
| **User Identity** | Validated via invitation token | Extracted from JWT claims |
| **User Existence** | User may not exist yet | User must exist |
| **Request Body** | Requires `email`, `invitation_token` | Empty body (data from JWT) |
| **Security Model** | Trust based on valid invitation token | Trust based on valid session |
| **Use Case** | Onboarding new team members | Adding passkeys to existing account |

### Security Considerations

**Invitation Flow:**
- Requires a valid, unexpired invitation token
- Token validates user identity since they have no session
- Designed for users who haven't authenticated yet
- Must create user record during registration

**Authenticated Flow:**
- Requires valid JWT Bearer token
- User identity comes from verified JWT claims
- No request body needed - prevents spoofing attacks
- User must already exist in the system

### Why Not Make Invitation Token Optional?

Making the invitation token optional in a single endpoint would create security issues:

1. **Ambiguous Authentication**: Without clear separation, it's unclear whether to trust the JWT or the request body
2. **Request Spoofing**: An authenticated user could potentially register passkeys for a different email if we accepted email in the body
3. **Validation Complexity**: Different validation rules would need conditional logic, making the code harder to audit
4. **API Clarity**: Clear endpoint separation makes the API self-documenting

---

## Endpoints Reference

### Invitation-Based Registration

#### Begin Registration
```
POST /api/v1/auth/passkey/register/begin
```

**Authentication:** None (public endpoint)

**Request Body:**
```json
{
  "email": "user@example.com",
  "invitation_token": "abc123...",
  "first_name": "John",    // optional
  "last_name": "Doe"       // optional
}
```

**Response:**
```json
{
  "success": true,
  "message": "Passkey registration started",
  "data": {
    "options": {
      "publicKey": {
        "rp": { "name": "MAAGI", "id": "localhost" },
        "user": { "name": "user@example.com", "displayName": "John Doe", "id": "base64..." },
        "challenge": "base64url...",
        "pubKeyCredParams": [...],
        "timeout": 300000,
        "authenticatorSelection": {...},
        "attestation": "none"
      }
    },
    "session_id": "uuid..."
  }
}
```

#### Finish Registration
```
POST /api/v1/auth/passkey/register/finish
```

**Authentication:** None (public endpoint)

**Request Body:**
```json
{
  "session_id": "uuid...",
  "credential_response": "{...serialized WebAuthn response...}",
  "credential_name": "My MacBook",  // optional
  "user_id": "uuid...",
  "tenant_id": "uuid..."
}
```

---

### Authenticated Registration

#### Begin Registration
```
POST /api/v1/auth/passkey/register/authenticated/begin
```

**Authentication:** Required (JWT Bearer token)

**Request Body:** Empty `{}` or none

User identity is extracted from the JWT token - no body required.

**Response:**
```json
{
  "success": true,
  "message": "Passkey registration started",
  "data": {
    "options": {
      "publicKey": {
        "rp": { "name": "MAAGI", "id": "localhost" },
        "user": { "name": "admin@example.com", "displayName": "Admin User", "id": "base64..." },
        "challenge": "base64url...",
        "pubKeyCredParams": [...],
        "timeout": 300000,
        "authenticatorSelection": {...},
        "attestation": "none"
      }
    },
    "session_id": "uuid..."
  }
}
```

#### Finish Registration
```
POST /api/v1/auth/passkey/register/authenticated/finish
```

**Authentication:** Required (JWT Bearer token)

**Request Body:**
```json
{
  "session_id": "uuid...",
  "credential_response": "{...serialized WebAuthn response...}",
  "credential_name": "My iPhone"  // optional
}
```

**Response:**
```json
{
  "success": true,
  "message": "Passkey registered successfully",
  "data": {
    "credential_id": "base64url...",
    "name": "My iPhone",
    "created_at": "2025-01-15T10:30:00Z"
  }
}
```

---

### Login Flow

#### Begin Login
```
POST /api/v1/auth/passkey/login/begin
```

**Authentication:** None (public endpoint)

**Request Body:**
```json
{
  "email": "user@example.com"  // optional, for user-specific credentials
}
```

#### Finish Login
```
POST /api/v1/auth/passkey/login/finish
```

**Request Body:**
```json
{
  "session_id": "uuid...",
  "credential_response": "{...serialized WebAuthn assertion response...}"
}
```

**Response:**
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "access_token": "eyJ...",
    "refresh_token": "eyJ...",
    "expires_in": 3600,
    "user": {...}
  }
}
```

---

### Credential Management

#### List Credentials
```
GET /api/v1/auth/passkey/credentials
```

**Authentication:** Required

**Response:**
```json
{
  "success": true,
  "message": "Credentials retrieved",
  "data": [
    {
      "id": "base64url...",
      "name": "My MacBook",
      "created_at": "2025-01-10T08:00:00Z",
      "last_used_at": "2025-01-15T14:30:00Z",
      "is_active": true
    }
  ]
}
```

#### Rename Credential
```
PUT /api/v1/auth/passkey/credentials/{credential_id}
```

**Authentication:** Required

**Request Body:**
```json
{
  "name": "Work Laptop"
}
```

#### Delete Credential
```
DELETE /api/v1/auth/passkey/credentials/{credential_id}
```

**Authentication:** Required

---

## Frontend Integration

### Using the Passkey Service

```typescript
import { passkeyService } from '@/services/passkey.service'

// For authenticated users adding a new passkey:
async function addPasskey(credentialName: string) {
  // Step 1: Begin registration (user info from JWT)
  const { options, sessionId } = await passkeyService.beginAuthenticatedRegistration()

  // Step 2: Create credential via WebAuthn API
  const credential = await passkeyService.createCredential(options)

  // Step 3: Complete registration
  await passkeyService.finishAuthenticatedRegistration(sessionId, credential, credentialName)
}

// For new users accepting invitations:
async function registerWithInvitation(email: string, token: string, name: string) {
  const result = await passkeyService.registerPasskey(
    { email, invitationToken: token },
    name,
    userId,
    tenantId
  )
}
```

---

## Error Handling

| HTTP Status | Error Code | Description |
|-------------|------------|-------------|
| 400 | `invalid_request` | Missing or malformed request body |
| 401 | `unauthorized` | Missing or invalid JWT token |
| 404 | `user_not_found` | User does not exist |
| 404 | `session_not_found` | Invalid or expired registration session |
| 409 | `credential_exists` | Passkey already registered for this device |
| 410 | `invitation_expired` | Invitation token has expired |

---

## Security Notes

1. **Challenge Expiration**: WebAuthn challenges expire after 5 minutes
2. **Session Binding**: Registration sessions are bound to specific users and cannot be transferred
3. **Attestation**: By default, attestation is set to "none" for privacy. Can be configured for enterprise deployments
4. **Resident Keys**: Configured as "preferred" to support both platform and roaming authenticators
