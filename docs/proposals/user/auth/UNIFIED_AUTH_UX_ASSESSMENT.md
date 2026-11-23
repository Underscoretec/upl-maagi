# Unified Auth UX Assessment

## Overview

This document provides an assessment of the proposed authentication UX improvements outlined in `docs/design/auth-ux.md`. The proposal describes a **unified identifier authentication UX** with a single entry point (email or phone) followed by backend-driven method selection.

**Related Design Document**: [docs/design/auth-ux.md](../../../design/auth-ux.md)

---

## Proposal Summary

The auth-ux.md proposal introduces:

1. **Single Identifier Entry Point** - One input field accepting email or phone
2. **Backend-Driven Method Selection** - Server determines available auth methods
3. **Four Auth Methods**:
   - Email + Password
   - Email Magic Links
   - Phone SMS OTP
   - Passkeys (WebAuthn)
4. **Consistent UX Patterns** - Clear error recovery, no dead ends, passkeys encouraged

---

## Current State vs. Proposal

| Feature | Proposal | Current Implementation | Status |
|---------|----------|------------------------|--------|
| Email + Password | Yes | `POST /api/v1/auth/login` | ✅ Fully implemented |
| Magic Links | Yes | `POST /api/v1/auth/magic-link/*` | ✅ Fully implemented |
| Passkeys (WebAuthn) | Yes | `POST /api/v1/auth/passkey/*` | ✅ Fully implemented |
| SMS OTP | Yes | Not available | ❌ Not implemented |
| Single Identifier Entry | Yes | Separate flows per method | ❌ Not implemented |
| Backend-Driven Method Discovery | Yes | Frontend hardcodes methods | ❌ Not implemented |

### Existing Implementation Details

**Password Authentication**:
- Standard email + password login
- JWT access + refresh tokens
- Password reset via activation codes

**Magic Links**:
- 512-bit cryptographically secure tokens
- 15-minute expiration
- Rate limiting (max 3 unused links/hour)
- Supports both existing users and new agency signups
- Async provisioning with SSE real-time updates

**Passkeys (WebAuthn/FIDO2)**:
- Full FIDO2 implementation
- Registration flows (public invitation-based and authenticated)
- Clone detection via signature counter
- Backup eligibility flags per WebAuthn Level 2
- Credential management (list, rename, delete)

---

## Assessment: Should This Be Implemented?

### Recommendation: **Yes, with phased approach**

The proposal is well-designed and aligns with modern authentication UX patterns. However, 75% of the proposed functionality already exists in production-ready state.

### Value Analysis

| Component | Value | Rationale |
|-----------|-------|-----------|
| Unified Entry Point | **High** | Significantly improves UX, reduces user confusion |
| Backend-Driven Discovery | **High** | Enables future extensibility (SSO, OAuth, etc.) |
| SMS OTP | **Medium** | Adds phone auth but less secure than passkeys |
| Password/Magic Link/Passkey | **Low** | Already implemented and production-ready |

### Risk Considerations

**SMS OTP Security**: SMS-based authentication is vulnerable to:
- SIM swapping attacks
- SS7 network vulnerabilities
- Social engineering at carrier level

Passkeys and magic links provide stronger security guarantees. SMS OTP should be positioned as a fallback, not a primary method.

---

## Implementation Plan

### Phase 1: Method Discovery Endpoint (Low Effort)

New endpoint to enable backend-driven method selection.

**Endpoint**: `POST /api/v1/auth/discover`

**Request**:
```json
{
  "identifier": "user@example.com"
}
```

**Response**:
```json
{
  "identifier_type": "email",
  "available_methods": [
    {"method": "password", "enabled": true},
    {"method": "magic_link", "enabled": true},
    {"method": "passkey", "enabled": true, "hint": "Face ID available"},
    {"method": "sms_otp", "enabled": false}
  ],
  "recommended_method": "passkey"
}
```

**Security Requirement**: Response must not reveal whether an account exists. Return consistent structure for non-existent users with generic methods available.

**Files to Create/Modify**:
- `internal/modules/auth/interfaces/http/handlers/discovery_handler.go`
- `internal/modules/auth/application/services/discovery_service.go`
- `internal/modules/auth/interfaces/http/routes.go`

---

### Phase 2: SMS OTP Implementation (Medium Effort)

#### Domain Model

**File**: `internal/modules/auth/domain/otp.go`

```go
type OTPPurpose string

const (
    OTPPurposeLogin        OTPPurpose = "login"
    OTPPurposeVerification OTPPurpose = "verification"
)

type OTP struct {
    ID          domain.ID
    TenantID    *domain.ID
    PhoneNumber string
    Code        string      // 6-digit numeric
    ExpiresAt   time.Time   // 10 minutes default
    UsedAt      *time.Time
    Purpose     OTPPurpose
    Attempts    int         // Track failed validation attempts
    IPAddress   string
    UserAgent   string
    CreatedAt   time.Time
}

func NewOTP(phoneNumber string, purpose OTPPurpose) (*OTP, error) {
    // Generate 6-digit code
    // Set 10-minute expiration
    // Return new OTP entity
}

func (o *OTP) Validate(code string) error {
    // Check expiration
    // Check if already used
    // Check max attempts (5)
    // Verify code match
}
```

#### Database Migration

**File**: `internal/infrastructure/database/migrations/YYYYMMDD000001_add_otp_codes.sql`

```sql
-- Migration: Add OTP codes table for SMS authentication
-- Purpose: Enable phone-based authentication via SMS OTP
-- Date: YYYY-MM-DD

CREATE TABLE IF NOT EXISTS user_management.otp_codes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID REFERENCES tenant.tenants(id) ON DELETE CASCADE,
    phone_number VARCHAR(20) NOT NULL,
    code VARCHAR(6) NOT NULL,
    purpose VARCHAR(20) NOT NULL DEFAULT 'login',
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    used_at TIMESTAMP WITH TIME ZONE,
    attempts INT DEFAULT 0,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Index for lookup during validation
CREATE INDEX IF NOT EXISTS idx_otp_phone_code
ON user_management.otp_codes(phone_number, code)
WHERE used_at IS NULL;

-- Index for cleanup of expired codes
CREATE INDEX IF NOT EXISTS idx_otp_expires_at
ON user_management.otp_codes(expires_at)
WHERE used_at IS NULL;

-- Rate limiting index
CREATE INDEX IF NOT EXISTS idx_otp_phone_created
ON user_management.otp_codes(phone_number, created_at);

COMMENT ON TABLE user_management.otp_codes IS 'SMS OTP codes for phone-based authentication';
```

#### OTP Service

**File**: `internal/modules/auth/application/services/otp_service.go`

Key methods:
- `RequestOTP(phoneNumber string) (*OTPSession, error)` - Generate and send OTP
- `ValidateOTP(phoneNumber, code string) (*AuthResult, error)` - Verify and authenticate
- `GetRateLimitStatus(phoneNumber string) (*RateLimitInfo, error)` - Check rate limits

Configuration:
- Code length: 6 digits (numeric only)
- Expiration: 10 minutes
- Max attempts per code: 5
- Rate limit: 3 OTPs per phone per hour
- Cooldown between requests: 60 seconds

#### HTTP Endpoints

**File**: `internal/modules/auth/interfaces/http/handlers/otp_handler.go`

```
POST /api/v1/auth/phone/request-otp
POST /api/v1/auth/phone/verify-otp
```

#### SMS Delivery

Leverage existing gRPC notification service:
- `internal/grpc/generated/proto/notification/v1/notification.proto` has SMS capability
- Implement `SendOTPSMS` method in notification client

---

### Phase 3: Frontend Unification (Medium Effort)

#### Screen 1 - Identifier Entry

**File**: `frontend/maagi-ui/src/views/auth/IdentifyUser.vue`

- Single input accepting email or phone
- Auto-detect identifier type (email regex vs phone pattern)
- Call `/auth/discover` on submit
- Show passkey option prominently below input

#### Screen 2 - Method Selection

**File**: `frontend/maagi-ui/src/views/auth/AuthMethodSelection.vue`

- Display available methods from discovery response
- Primary method (password for email, OTP for phone)
- Fallback options (magic link, passkey always visible)
- "Welcome back, {name}" greeting when user recognized

#### Screen 3+ - Method-Specific Screens

Reuse existing components:
- `frontend/maagi-ui/src/views/auth/PasswordLogin.vue`
- `frontend/maagi-ui/src/views/auth/MagicLinkSent.vue`
- `frontend/maagi-ui/src/views/auth/PasskeyPrompt.vue`
- **New**: `frontend/maagi-ui/src/views/auth/OTPVerification.vue`

#### Frontend Service

**File**: `frontend/maagi-ui/src/services/authDiscovery.service.ts`

```typescript
interface DiscoveryResponse {
  identifier_type: 'email' | 'phone';
  available_methods: AuthMethod[];
  recommended_method: string;
}

interface AuthMethod {
  method: 'password' | 'magic_link' | 'passkey' | 'sms_otp';
  enabled: boolean;
  hint?: string;
}

export async function discoverAuthMethods(identifier: string): Promise<DiscoveryResponse>;
```

---

## Effort Estimates

| Phase | Component | Effort | Dependencies |
|-------|-----------|--------|--------------|
| 1 | Method Discovery Endpoint | 1-2 days | None |
| 1 | Frontend Discovery Integration | 1 day | Discovery endpoint |
| 2 | OTP Domain Model & Repository | 1-2 days | None |
| 2 | OTP Service Implementation | 2-3 days | Domain model |
| 2 | SMS Integration (gRPC) | 1 day | OTP service |
| 2 | OTP HTTP Handlers | 1 day | OTP service |
| 3 | Frontend Unified Login Flow | 3-5 days | All backend work |
| 3 | OTP Verification Screen | 1-2 days | OTP backend |

**Total Estimate**: 2-3 weeks for full implementation

---

## Recommended Approach

### Minimum Viable Implementation

**Implement Phases 1 & 3 first** (discovery endpoint + unified frontend flow):
- Delivers the core UX improvement
- Leverages existing password, magic link, and passkey implementations
- Can mark SMS OTP as "coming soon" in the UI

### Full Implementation

Add Phase 2 when there's a clear business need for phone-based authentication:
- Consider regulatory requirements (some regions prefer SMS)
- Evaluate user base preferences
- Assess SMS delivery costs

### Security Recommendations

1. **Position passkeys as primary** - Most secure, best UX
2. **Magic links as secondary** - Secure, good for infrequent users
3. **Password as fallback** - Traditional, familiar to users
4. **SMS OTP as last resort** - Available but not promoted

---

## Related Files

### Backend
| Component | Path |
|-----------|------|
| Auth Routes | `internal/modules/auth/interfaces/http/routes.go` |
| Auth Handler | `internal/modules/auth/interfaces/http/handlers/auth_handler.go` |
| Magic Link Handler | `internal/modules/auth/interfaces/http/handlers/magic_link_handler.go` |
| Passkey Handler | `internal/modules/auth/interfaces/http/handlers/passkey_handler.go` |
| Magic Link Service | `internal/modules/auth/application/services/magic_link_service.go` |
| Passkey Service | `internal/modules/auth/application/services/passkey_service.go` |
| Magic Link Domain | `internal/modules/auth/domain/magic_link.go` |
| Passkey Domain | `internal/modules/auth/domain/passkey_credential.go` |

### Frontend
| Component | Path |
|-----------|------|
| Auth API | `frontend/maagi-ui/src/services/authApi.ts` |
| Magic Link Service | `frontend/maagi-ui/src/services/magicLink.service.ts` |
| Passkey Service | `frontend/maagi-ui/src/services/passkey.service.ts` |

### Documentation
| Document | Path |
|----------|------|
| Auth UX Design | `docs/design/auth-ux.md` |
| Passwordless Architecture | `docs/proposals/agency-onboarding/15-PASSWORDLESS_AUTH_ARCHITECTURE.md` |

---

*Last Updated: January 2026*
*Status: Assessment Complete - Awaiting Implementation Decision*
