# Forgot Password Implementation Plan

## Overview

This document outlines the implementation plan for the complete forgot password flow in MAAGI. The implementation follows existing architectural patterns including domain-driven design, async event publishing via NATS, and the inbox pattern for idempotent email delivery.

## Current State

| Component | Status |
|-----------|--------|
| Change Password (domain) | ✅ Implemented |
| Change Password (service) | ✅ Implemented |
| Change Password (gRPC) | ✅ Implemented |
| Change Password (HTTP) | ❌ Missing |
| Forgot Password Request | ❌ Not implemented |
| Password Reset Token | ❌ Not implemented |
| Confirm Password Reset | ❌ Not implemented |
| Password Reset Email | ❌ Not implemented |

## Architecture

### Flow Diagram

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         FORGOT PASSWORD FLOW                                 │
└─────────────────────────────────────────────────────────────────────────────┘

1. REQUEST RESET
   ┌──────────┐     ┌──────────────┐     ┌─────────────────┐
   │  Client  │────▶│ HTTP Handler │────▶│ PasswordReset   │
   │          │     │ POST /forgot │     │ Service         │
   └──────────┘     └──────────────┘     └────────┬────────┘
                                                   │
                    ┌──────────────────────────────┼──────────────────────────┐
                    │                              ▼                          │
                    │  ┌─────────────────┐    ┌─────────────────┐            │
                    │  │ PasswordReset   │    │ User            │            │
                    │  │ TokenRepository │◀───│ Repository      │            │
                    │  └────────┬────────┘    └─────────────────┘            │
                    │           │                                             │
                    │           ▼                                             │
                    │  ┌─────────────────────────────────────┐               │
                    │  │ PasswordResetRequestedEvent         │               │
                    │  │ Published to NATS "user-events"     │               │
                    │  └─────────────────────────────────────┘               │
                    │                              DATABASE                   │
                    └─────────────────────────────────────────────────────────┘

2. ASYNC EMAIL DELIVERY
   ┌─────────────────────────────────────────────────────────────────────────┐
   │                           NATS JetStream                                │
   │  ┌─────────────────────────────────────────────────────────────────┐   │
   │  │ Subject: user.password_reset_requested                          │   │
   │  └──────────────────────────────┬──────────────────────────────────┘   │
   └─────────────────────────────────┼─────────────────────────────────────┘
                                     │
                                     ▼
   ┌─────────────────────────────────────────────────────────────────────────┐
   │  PasswordResetEmailHandler                                              │
   │  ┌─────────────────┐    ┌──────────────────┐    ┌──────────────────┐  │
   │  │ Inbox Store     │───▶│ Email Service    │───▶│ SMTP Server      │  │
   │  │ (Idempotency)   │    │ (Template)       │    │                  │  │
   │  └─────────────────┘    └──────────────────┘    └──────────────────┘  │
   └─────────────────────────────────────────────────────────────────────────┘

3. CONFIRM RESET
   ┌──────────┐     ┌──────────────┐     ┌─────────────────┐
   │  Client  │────▶│ HTTP Handler │────▶│ PasswordReset   │
   │          │     │ POST /reset  │     │ Service         │
   └──────────┘     └──────────────┘     └────────┬────────┘
                                                   │
                    ┌──────────────────────────────┼──────────────────────────┐
                    │                              ▼                          │
                    │  ┌─────────────────┐    ┌─────────────────┐            │
                    │  │ Validate Token  │───▶│ Update Password │            │
                    │  │ Mark as Used    │    │ (bcrypt hash)   │            │
                    │  └─────────────────┘    └─────────────────┘            │
                    │                              DATABASE                   │
                    └─────────────────────────────────────────────────────────┘
```

## Implementation Tasks

### Phase 1: Domain Layer

#### 1.1 Password Reset Token Domain Model
**File**: `internal/modules/auth/domain/password_reset_token.go`

```go
type PasswordResetToken struct {
    domain.BaseAggregate
    UserID    domain.ID
    TenantID  domain.ID
    Token     string      // Secure random token (32 bytes, base64url encoded)
    TokenHash string      // bcrypt hash of token (stored in DB)
    Email     string      // User's email at time of request
    ExpiresAt time.Time   // 1 hour expiration
    UsedAt    *time.Time  // When token was consumed
    CreatedAt time.Time
}

// Methods:
// - NewPasswordResetToken(userID, tenantID, email) (*PasswordResetToken, plainToken, error)
// - Validate(plainToken) error
// - MarkUsed() error
// - IsExpired() bool
// - IsUsed() bool
```

#### 1.2 Password Reset Events
**File**: `internal/modules/auth/domain/password_reset_events.go`

```go
// PasswordResetRequestedEvent - Published when reset is requested
type PasswordResetRequestedEvent struct {
    domain.BaseDomainEvent
    UserID    domain.ID
    TenantID  domain.ID
    Email     string
    ResetURL  string    // Full URL with token
    ExpiresAt time.Time
    Language  string    // User's preferred language
}

// PasswordResetCompletedEvent - Published when password is successfully reset
type PasswordResetCompletedEvent struct {
    domain.BaseDomainEvent
    UserID   domain.ID
    TenantID domain.ID
}
```

#### 1.3 Repository Interface
**File**: `internal/modules/auth/domain/password_reset_repository.go`

```go
type PasswordResetTokenRepository interface {
    Create(ctx context.Context, token *PasswordResetToken) error
    FindByTokenHash(ctx context.Context, tokenHash string) (*PasswordResetToken, error)
    FindActiveByUserID(ctx context.Context, userID domain.ID) (*PasswordResetToken, error)
    MarkUsed(ctx context.Context, id domain.ID) error
    DeleteExpired(ctx context.Context) (int64, error)
    InvalidateAllForUser(ctx context.Context, userID domain.ID) error
}
```

### Phase 2: Infrastructure Layer

#### 2.1 Database Migration
**File**: `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_add_password_reset_tokens.sql`

```sql
-- Password Reset Tokens table
CREATE TABLE IF NOT EXISTS user_management.password_reset_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.tenants(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES user_management.users(id) ON DELETE CASCADE,
    token_hash VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    used_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),

    CONSTRAINT unique_active_token_per_user
        UNIQUE (user_id, token_hash)
);

CREATE INDEX idx_password_reset_tokens_token_hash
    ON user_management.password_reset_tokens(token_hash);
CREATE INDEX idx_password_reset_tokens_user_id
    ON user_management.password_reset_tokens(user_id);
CREATE INDEX idx_password_reset_tokens_expires_at
    ON user_management.password_reset_tokens(expires_at);

COMMENT ON TABLE user_management.password_reset_tokens IS
    'Stores password reset tokens with secure hashed storage';
```

#### 2.2 Repository Implementation
**File**: `internal/modules/auth/infrastructure/repositories/password_reset_token_repository.go`

Implements `PasswordResetTokenRepository` interface using PostgreSQL.

#### 2.3 Email Service
**File**: `internal/modules/auth/infrastructure/email/password_reset_email_service.go`

```go
type PasswordResetEmailService struct {
    emailService *email.EmailService
    baseURL      string
    logger       domain.Logger
}

func (s *PasswordResetEmailService) SendPasswordResetEmail(
    ctx context.Context,
    toEmail string,
    resetURL string,
    expiresAt time.Time,
    language string,
) error
```

#### 2.4 Email Templates
**Files**:
- `internal/modules/notifications/templates/password_reset_en.html`
- `internal/modules/notifications/templates/password_reset_fr.html`

### Phase 3: Application Layer

#### 3.1 Password Reset Service
**File**: `internal/modules/auth/application/services/password_reset_service.go`

```go
type PasswordResetService struct {
    userRepo       user.UserRepository
    tokenRepo      domain.PasswordResetTokenRepository
    eventPublisher events.EventPublisher
    logger         domain.Logger
    baseURL        string
}

// RequestPasswordReset - Initiates the forgot password flow
func (s *PasswordResetService) RequestPasswordReset(
    ctx context.Context,
    email string,
) error

// ConfirmPasswordReset - Validates token and sets new password
func (s *PasswordResetService) ConfirmPasswordReset(
    ctx context.Context,
    token string,
    newPassword string,
) error

// ValidateResetToken - Checks if token is valid (for frontend validation)
func (s *PasswordResetService) ValidateResetToken(
    ctx context.Context,
    token string,
) (*TokenValidationResult, error)
```

### Phase 4: Event Handler

#### 4.1 Password Reset Email Handler
**File**: `internal/modules/auth/application/handlers/password_reset_email_handler.go`

```go
type PasswordResetEmailHandler struct {
    emailService *email.PasswordResetEmailService
    inboxStore   *inbox.InboxStore
    logger       domain.Logger
}

// Listens to: "user.password_reset_requested"
// Uses inbox pattern for idempotent delivery
```

#### 4.2 Handler Registration
**File**: `internal/modules/auth/application/handlers/register_handlers.go`

Register the handler in the auth module's `RegisterEventHandlers()` method.

### Phase 5: HTTP Interface

#### 5.1 HTTP Handler
**File**: `internal/modules/auth/interfaces/http/handlers/password_reset_handler.go`

```go
type PasswordResetHandler struct {
    service *services.PasswordResetService
    logger  domain.Logger
}

// POST /api/v1/auth/forgot-password
func (h *PasswordResetHandler) RequestPasswordReset(c *gin.Context)

// POST /api/v1/auth/reset-password
func (h *PasswordResetHandler) ConfirmPasswordReset(c *gin.Context)

// GET /api/v1/auth/reset-password/validate?token=xxx
func (h *PasswordResetHandler) ValidateResetToken(c *gin.Context)
```

#### 5.2 Route Registration
**File**: `internal/modules/auth/interfaces/http/routes.go`

```go
// Password Reset Routes (public, no auth required)
authGroup.POST("/forgot-password", passwordResetHandler.RequestPasswordReset)
authGroup.POST("/reset-password", passwordResetHandler.ConfirmPasswordReset)
authGroup.GET("/reset-password/validate", passwordResetHandler.ValidateResetToken)
```

### Phase 6: Change Password HTTP Endpoint

#### 6.1 Add to User Handler
**File**: `internal/modules/user/interfaces/http/handlers/user_handler.go`

```go
// PUT /api/v1/users/:id/password (authenticated)
func (h *UserHandler) ChangePassword(c *gin.Context)
```

## API Specifications

### POST /api/v1/auth/forgot-password

**Request:**
```json
{
  "email": "user@example.com"
}
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "If an account exists with this email, a password reset link has been sent."
}
```

**Security Notes:**
- Always returns success (prevents email enumeration)
- Rate limited (5 requests per email per hour)
- Invalidates any existing reset tokens for the user

### POST /api/v1/auth/reset-password

**Request:**
```json
{
  "token": "base64url-encoded-token",
  "new_password": "newSecurePassword123"
}
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Password has been reset successfully."
}
```

**Error Responses:**
- `400`: Invalid or expired token
- `400`: Password doesn't meet requirements
- `429`: Too many attempts

### GET /api/v1/auth/reset-password/validate

**Query Parameters:**
- `token`: The reset token to validate

**Response (200 OK):**
```json
{
  "success": true,
  "data": {
    "valid": true,
    "email": "u***@example.com",
    "expires_in_seconds": 3542
  }
}
```

### PUT /api/v1/users/:id/password

**Request:**
```json
{
  "current_password": "oldPassword123",
  "new_password": "newSecurePassword456"
}
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Password changed successfully."
}
```

## Security Considerations

1. **Token Security**
   - Generate 32 bytes of cryptographically secure random data
   - Store bcrypt hash of token in database (not plaintext)
   - Use constant-time comparison for validation
   - 1-hour expiration window

2. **Rate Limiting**
   - Max 5 reset requests per email per hour
   - Max 10 token validation attempts per token
   - Exponential backoff on failed attempts

3. **Email Enumeration Prevention**
   - Always return success message regardless of email existence
   - Use consistent response times

4. **Token Invalidation**
   - Invalidate all existing tokens when new one is requested
   - Invalidate token after successful password reset
   - Invalidate all tokens when password is changed via other means

5. **Password Requirements**
   - Minimum 8 characters (upgrade from current 6)
   - At least one uppercase letter
   - At least one lowercase letter
   - At least one number

## Email Templates

### English Template
**Subject**: Reset Your MAAGI Password

**Content**:
- Greeting with user's name
- Explanation that a password reset was requested
- Reset button/link
- Expiration notice (1 hour)
- Security notice (ignore if not requested)
- Support contact information

### French Template
**Subject**: Réinitialisez Votre Mot de Passe MAAGI

**Content**: French translation of above

## Testing Strategy

### Unit Tests
- Domain model validation
- Token generation and hashing
- Expiration logic
- Event creation

### Integration Tests
- Repository CRUD operations
- Event publishing and handling
- Email service integration

### E2E Tests
- Complete forgot password flow
- Invalid token handling
- Expired token handling
- Rate limiting behavior

## Dependencies

- Existing: `golang.org/x/crypto/bcrypt`
- Existing: `crypto/rand` for secure token generation
- Existing: NATS JetStream event bus
- Existing: Email service infrastructure
- Existing: Inbox pattern for idempotency

## Estimated Effort

| Phase | Tasks | Estimate |
|-------|-------|----------|
| Phase 1 | Domain Layer | 2-3 hours |
| Phase 2 | Infrastructure | 3-4 hours |
| Phase 3 | Application Layer | 2-3 hours |
| Phase 4 | Event Handler | 1-2 hours |
| Phase 5 | HTTP Interface | 2-3 hours |
| Phase 6 | Change Password HTTP | 1 hour |
| Testing | All phases | 3-4 hours |
| **Total** | | **14-20 hours** |

## References

- [OWASP Forgot Password Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Forgot_Password_Cheat_Sheet.html)
- Existing Magic Link implementation: `internal/modules/auth/domain/magic_link.go`
- Existing OTP implementation: `internal/modules/auth/domain/otp.go`
- Existing activation email: `internal/modules/user/infrastructure/email/activation_email_service.go`
