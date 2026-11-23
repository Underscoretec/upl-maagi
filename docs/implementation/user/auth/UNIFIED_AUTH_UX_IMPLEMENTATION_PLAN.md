# Unified Auth UX Implementation Plan

## Overview

This document provides the detailed implementation plan for the Unified Authentication UX as outlined in the proposal `docs/proposals/user/auth/UNIFIED_AUTH_UX_ASSESSMENT.md`.

**Design Document**: [docs/design/auth-ux.md](../../../design/auth-ux.md)
**Assessment Document**: [docs/proposals/user/auth/UNIFIED_AUTH_UX_ASSESSMENT.md](../../../proposals/user/auth/UNIFIED_AUTH_UX_ASSESSMENT.md)

---

## Implementation Phases

| Phase | Description | Priority | Effort |
|-------|-------------|----------|--------|
| 1 | Method Discovery Endpoint | High | 2 days |
| 2 | SMS OTP Backend | Medium | 5 days |
| 3 | Frontend Unified Login Flow | High | 5 days |
| 4 | Integration & Testing | High | 3 days |

**Total Estimated Effort**: 15 days (3 weeks)

---

## Phase 1: Method Discovery Endpoint

### Objective

Create a backend endpoint that accepts an identifier (email or phone) and returns available authentication methods. This enables the frontend to dynamically show auth options based on user configuration.

### API Specification

#### Endpoint: Discover Auth Methods

```
POST /api/v1/auth/discover
```

**Request Body**:
```json
{
  "identifier": "user@example.com"
}
```

**Success Response (200 OK)**:
```json
{
  "success": true,
  "message": "Authentication methods discovered",
  "data": {
    "identifier_type": "email",
    "display_name": "user@example.com",
    "available_methods": [
      {
        "method": "password",
        "enabled": true,
        "display_name": "Password"
      },
      {
        "method": "magic_link",
        "enabled": true,
        "display_name": "Email Magic Link"
      },
      {
        "method": "passkey",
        "enabled": true,
        "display_name": "Passkey",
        "hint": "Face ID available"
      },
      {
        "method": "sms_otp",
        "enabled": false,
        "display_name": "SMS Code"
      }
    ],
    "recommended_method": "passkey",
    "user_hint": "Welcome back"
  }
}
```

**Error Response (400 Bad Request)**:
```json
{
  "error": "Bad Request",
  "message": "Invalid identifier format",
  "details": "Identifier must be a valid email or phone number",
  "code": "INVALID_IDENTIFIER"
}
```

### Security Requirements

1. **No Account Enumeration**: Response MUST NOT reveal whether an account exists
   - Return same structure for non-existent users with generic methods
   - Never include user-specific data for unknown identifiers

2. **Rate Limiting**: Apply rate limiting to prevent enumeration attacks
   - Max 10 requests per IP per minute
   - Max 5 requests per identifier per minute

3. **Input Validation**: Validate identifier format
   - Email: RFC 5322 compliant
   - Phone: E.164 format (+1234567890)

### Backend Implementation

#### Files to Create

| File | Purpose |
|------|---------|
| `internal/modules/auth/interfaces/http/handlers/discovery_handler.go` | HTTP handler |
| `internal/modules/auth/application/services/discovery_service.go` | Business logic |
| `internal/modules/auth/application/dto/discovery_dto.go` | Request/Response DTOs |

#### Handler Implementation

```go
// internal/modules/auth/interfaces/http/handlers/discovery_handler.go
package handlers

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "maagi/internal/modules/auth/application/dto"
    "maagi/internal/modules/auth/application/services"
    "maagi/internal/shared/presentation"
)

type DiscoveryHandler struct {
    discoveryService *services.DiscoveryService
}

func NewDiscoveryHandler(ds *services.DiscoveryService) *DiscoveryHandler {
    return &DiscoveryHandler{discoveryService: ds}
}

// DiscoverAuthMethods discovers available authentication methods for an identifier
// @Summary Discover authentication methods
// @Description Returns available auth methods for email or phone identifier
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.DiscoverRequest true "Discovery request"
// @Success 200 {object} presentation.SuccessResponse{data=dto.DiscoverResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 429 {object} presentation.APIErrorResponse
// @Router /api/v1/auth/discover [post]
func (h *DiscoveryHandler) DiscoverAuthMethods(c *gin.Context) {
    var req dto.DiscoverRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        presentation.SendErrorResponse(c, http.StatusBadRequest,
            "Invalid request payload", err)
        return
    }

    // Validate identifier format
    if err := req.Validate(); err != nil {
        presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
            "INVALID_IDENTIFIER", err.Error(), nil)
        return
    }

    // Discover available methods
    response, err := h.discoveryService.DiscoverMethods(c.Request.Context(), req)
    if err != nil {
        presentation.SendErrorResponse(c, http.StatusInternalServerError,
            "Failed to discover authentication methods", err)
        return
    }

    presentation.SendSuccessResponse(c, http.StatusOK,
        "Authentication methods discovered", response)
}
```

#### DTO Definitions

```go
// internal/modules/auth/application/dto/discovery_dto.go
package dto

import (
    "errors"
    "regexp"
    "strings"
)

type DiscoverRequest struct {
    Identifier string `json:"identifier" binding:"required"`
}

func (r *DiscoverRequest) Validate() error {
    r.Identifier = strings.TrimSpace(r.Identifier)
    if r.Identifier == "" {
        return errors.New("identifier is required")
    }

    // Check if email
    if strings.Contains(r.Identifier, "@") {
        emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
        if !emailRegex.MatchString(r.Identifier) {
            return errors.New("invalid email format")
        }
        return nil
    }

    // Check if phone (E.164 format)
    phoneRegex := regexp.MustCompile(`^\+[1-9]\d{1,14}$`)
    if !phoneRegex.MatchString(r.Identifier) {
        return errors.New("identifier must be a valid email or phone number (E.164 format)")
    }

    return nil
}

func (r *DiscoverRequest) GetIdentifierType() string {
    if strings.Contains(r.Identifier, "@") {
        return "email"
    }
    return "phone"
}

type AuthMethod struct {
    Method      string `json:"method"`
    Enabled     bool   `json:"enabled"`
    DisplayName string `json:"display_name"`
    Hint        string `json:"hint,omitempty"`
}

type DiscoverResponse struct {
    IdentifierType    string       `json:"identifier_type"`
    DisplayName       string       `json:"display_name"`
    AvailableMethods  []AuthMethod `json:"available_methods"`
    RecommendedMethod string       `json:"recommended_method"`
    UserHint          string       `json:"user_hint,omitempty"`
}
```

#### Service Implementation

```go
// internal/modules/auth/application/services/discovery_service.go
package services

import (
    "context"
    "maagi/internal/modules/auth/application/dto"
    "maagi/internal/modules/auth/domain"
)

type DiscoveryService struct {
    userRepo          domain.UserRepository
    passkeyRepo       domain.PasskeyCredentialRepository
    tenantConfigRepo  domain.TenantConfigRepository
}

func NewDiscoveryService(
    userRepo domain.UserRepository,
    passkeyRepo domain.PasskeyCredentialRepository,
    tenantConfigRepo domain.TenantConfigRepository,
) *DiscoveryService {
    return &DiscoveryService{
        userRepo:         userRepo,
        passkeyRepo:      passkeyRepo,
        tenantConfigRepo: tenantConfigRepo,
    }
}

func (s *DiscoveryService) DiscoverMethods(ctx context.Context, req dto.DiscoverRequest) (*dto.DiscoverResponse, error) {
    identifierType := req.GetIdentifierType()

    // Build base response (safe for non-existent users)
    response := &dto.DiscoverResponse{
        IdentifierType:    identifierType,
        DisplayName:       maskIdentifier(req.Identifier, identifierType),
        AvailableMethods:  s.getBaseMethods(identifierType),
        RecommendedMethod: s.getDefaultRecommendation(identifierType),
    }

    // Try to find user (don't reveal if not found)
    user, err := s.findUserByIdentifier(ctx, req.Identifier, identifierType)
    if err != nil || user == nil {
        // Return generic response for unknown users
        return response, nil
    }

    // Enhance response for known users
    response.UserHint = "Welcome back"

    // Check if user has passkeys registered
    hasPasskeys, _ := s.passkeyRepo.UserHasCredentials(ctx, user.ID)
    if hasPasskeys {
        response.RecommendedMethod = "passkey"
        s.updateMethodHint(response, "passkey", "Use your saved passkey")
    }

    return response, nil
}

func (s *DiscoveryService) getBaseMethods(identifierType string) []dto.AuthMethod {
    methods := []dto.AuthMethod{
        {Method: "passkey", Enabled: true, DisplayName: "Passkey"},
    }

    if identifierType == "email" {
        methods = append(methods,
            dto.AuthMethod{Method: "password", Enabled: true, DisplayName: "Password"},
            dto.AuthMethod{Method: "magic_link", Enabled: true, DisplayName: "Email Magic Link"},
        )
    }

    if identifierType == "phone" {
        methods = append(methods,
            dto.AuthMethod{Method: "sms_otp", Enabled: true, DisplayName: "SMS Code"},
        )
    }

    return methods
}

func (s *DiscoveryService) getDefaultRecommendation(identifierType string) string {
    if identifierType == "phone" {
        return "sms_otp"
    }
    return "passkey"
}

func (s *DiscoveryService) findUserByIdentifier(ctx context.Context, identifier, identifierType string) (*domain.User, error) {
    if identifierType == "email" {
        return s.userRepo.FindByEmail(ctx, identifier)
    }
    return s.userRepo.FindByPhone(ctx, identifier)
}

func (s *DiscoveryService) updateMethodHint(response *dto.DiscoverResponse, method, hint string) {
    for i := range response.AvailableMethods {
        if response.AvailableMethods[i].Method == method {
            response.AvailableMethods[i].Hint = hint
            break
        }
    }
}

func maskIdentifier(identifier, identifierType string) string {
    if identifierType == "phone" {
        // +1415555****
        if len(identifier) > 7 {
            return identifier[:7] + strings.Repeat("*", len(identifier)-7)
        }
    }
    // For email, return as-is (user typed it)
    return identifier
}
```

#### Route Registration

```go
// Add to internal/modules/auth/interfaces/http/routes.go

// Discovery endpoint (public, rate limited)
authRoutes.POST("/discover",
    middleware.RateLimiter(10, time.Minute), // 10 requests per minute
    discoveryHandler.DiscoverAuthMethods,
)
```

### Tasks

| ID | Task | Status | Notes |
|----|------|--------|-------|
| P1-1 | Create DiscoverRequest/DiscoverResponse DTOs | Pending | |
| P1-2 | Implement DiscoveryService | Pending | |
| P1-3 | Implement DiscoveryHandler | Pending | |
| P1-4 | Add route registration | Pending | |
| P1-5 | Add rate limiting middleware | Pending | |
| P1-6 | Write unit tests | Pending | |
| P1-7 | Write integration tests | Pending | |
| P1-8 | Update OpenAPI spec | Pending | |

---

## Phase 2: SMS OTP Backend

### Objective

Implement SMS-based One-Time Password authentication for phone number login.

### API Specifications

#### Endpoint: Request OTP

```
POST /api/v1/auth/phone/request-otp
```

**Request Body**:
```json
{
  "phone_number": "+14155551234",
  "purpose": "login"
}
```

**Success Response (200 OK)**:
```json
{
  "success": true,
  "message": "OTP sent successfully",
  "data": {
    "session_id": "otp_session_abc123",
    "phone_masked": "+1415***1234",
    "expires_in": 600,
    "resend_available_in": 60,
    "attempts_remaining": 3
  }
}
```

**Error Response (429 Too Many Requests)**:
```json
{
  "error": "Too Many Requests",
  "message": "Rate limit exceeded",
  "details": "Please wait 45 seconds before requesting another code",
  "code": "RATE_LIMIT_EXCEEDED"
}
```

#### Endpoint: Verify OTP

```
POST /api/v1/auth/phone/verify-otp
```

**Request Body**:
```json
{
  "session_id": "otp_session_abc123",
  "code": "123456"
}
```

**Success Response (200 OK)**:
```json
{
  "success": true,
  "message": "Authentication successful",
  "data": {
    "access_token": "eyJ...",
    "refresh_token": "eyJ...",
    "expires_in": 3600,
    "token_type": "Bearer",
    "user": {
      "id": "user-uuid",
      "email": "user@example.com",
      "phone": "+14155551234",
      "first_name": "John",
      "last_name": "Doe"
    }
  }
}
```

**Error Response (400 Bad Request)**:
```json
{
  "error": "Bad Request",
  "message": "Invalid or expired OTP",
  "details": "2 attempts remaining",
  "code": "INVALID_OTP"
}
```

### Database Schema

#### Migration: Add OTP Codes Table

```sql
-- Migration: 20260125000001_add_otp_codes.sql
-- Purpose: Enable phone-based authentication via SMS OTP
-- Date: 2026-01-25

-- Create OTP codes table
CREATE TABLE IF NOT EXISTS user_management.otp_codes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID REFERENCES tenant.tenants(id) ON DELETE CASCADE,
    phone_number VARCHAR(20) NOT NULL,
    code VARCHAR(6) NOT NULL,
    session_id VARCHAR(64) NOT NULL UNIQUE,
    purpose VARCHAR(20) NOT NULL DEFAULT 'login',
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    used_at TIMESTAMP WITH TIME ZONE,
    attempts INT DEFAULT 0,
    max_attempts INT DEFAULT 5,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    -- Constraint: code must be 6 digits
    CONSTRAINT chk_code_format CHECK (code ~ '^\d{6}$')
);

-- Index for OTP validation lookup
CREATE INDEX IF NOT EXISTS idx_otp_session_id
ON user_management.otp_codes(session_id)
WHERE used_at IS NULL;

-- Index for phone + code lookup during verification
CREATE INDEX IF NOT EXISTS idx_otp_phone_code
ON user_management.otp_codes(phone_number, code)
WHERE used_at IS NULL;

-- Index for cleanup of expired codes
CREATE INDEX IF NOT EXISTS idx_otp_expires_at
ON user_management.otp_codes(expires_at)
WHERE used_at IS NULL;

-- Index for rate limiting queries
CREATE INDEX IF NOT EXISTS idx_otp_phone_created
ON user_management.otp_codes(phone_number, created_at);

-- Comments
COMMENT ON TABLE user_management.otp_codes IS 'SMS OTP codes for phone-based authentication';
COMMENT ON COLUMN user_management.otp_codes.session_id IS 'Unique session identifier returned to client';
COMMENT ON COLUMN user_management.otp_codes.purpose IS 'OTP purpose: login, verification, password_reset';
COMMENT ON COLUMN user_management.otp_codes.attempts IS 'Number of failed verification attempts';
```

### Domain Model

```go
// internal/modules/auth/domain/otp.go
package domain

import (
    "crypto/rand"
    "errors"
    "fmt"
    "time"

    sharedDomain "maagi/internal/shared/domain"
)

type OTPPurpose string

const (
    OTPPurposeLogin        OTPPurpose = "login"
    OTPPurposeVerification OTPPurpose = "verification"
    OTPPurposePasswordReset OTPPurpose = "password_reset"
)

const (
    OTPCodeLength     = 6
    OTPExpirationMins = 10
    OTPMaxAttempts    = 5
    OTPResendCooldown = 60 * time.Second
    OTPHourlyLimit    = 3
)

var (
    ErrOTPExpired        = errors.New("OTP has expired")
    ErrOTPAlreadyUsed    = errors.New("OTP has already been used")
    ErrOTPMaxAttempts    = errors.New("maximum verification attempts exceeded")
    ErrOTPInvalidCode    = errors.New("invalid OTP code")
    ErrOTPRateLimited    = errors.New("too many OTP requests, please wait")
    ErrOTPCooldownActive = errors.New("please wait before requesting another code")
)

type OTP struct {
    ID          sharedDomain.ID
    TenantID    *sharedDomain.ID
    PhoneNumber string
    Code        string
    SessionID   string
    Purpose     OTPPurpose
    ExpiresAt   time.Time
    UsedAt      *time.Time
    Attempts    int
    MaxAttempts int
    IPAddress   string
    UserAgent   string
    CreatedAt   time.Time
}

// NewOTP creates a new OTP entity
func NewOTP(phoneNumber string, purpose OTPPurpose, ipAddress, userAgent string) (*OTP, error) {
    code, err := generateSecureCode(OTPCodeLength)
    if err != nil {
        return nil, fmt.Errorf("failed to generate OTP code: %w", err)
    }

    sessionID, err := generateSessionID()
    if err != nil {
        return nil, fmt.Errorf("failed to generate session ID: %w", err)
    }

    return &OTP{
        ID:          sharedDomain.NewID(),
        PhoneNumber: phoneNumber,
        Code:        code,
        SessionID:   sessionID,
        Purpose:     purpose,
        ExpiresAt:   time.Now().Add(OTPExpirationMins * time.Minute),
        Attempts:    0,
        MaxAttempts: OTPMaxAttempts,
        IPAddress:   ipAddress,
        UserAgent:   userAgent,
        CreatedAt:   time.Now(),
    }, nil
}

// Validate checks if the provided code matches and OTP is still valid
func (o *OTP) Validate(code string) error {
    // Check if already used
    if o.UsedAt != nil {
        return ErrOTPAlreadyUsed
    }

    // Check expiration
    if time.Now().After(o.ExpiresAt) {
        return ErrOTPExpired
    }

    // Check max attempts
    if o.Attempts >= o.MaxAttempts {
        return ErrOTPMaxAttempts
    }

    // Increment attempts
    o.Attempts++

    // Validate code (constant-time comparison for security)
    if !secureCompare(o.Code, code) {
        return ErrOTPInvalidCode
    }

    return nil
}

// MarkUsed marks the OTP as used
func (o *OTP) MarkUsed() {
    now := time.Now()
    o.UsedAt = &now
}

// IsExpired checks if the OTP has expired
func (o *OTP) IsExpired() bool {
    return time.Now().After(o.ExpiresAt)
}

// AttemptsRemaining returns the number of remaining attempts
func (o *OTP) AttemptsRemaining() int {
    remaining := o.MaxAttempts - o.Attempts
    if remaining < 0 {
        return 0
    }
    return remaining
}

// SecondsUntilExpiry returns seconds until OTP expires
func (o *OTP) SecondsUntilExpiry() int {
    remaining := time.Until(o.ExpiresAt).Seconds()
    if remaining < 0 {
        return 0
    }
    return int(remaining)
}

// generateSecureCode generates a cryptographically secure numeric code
func generateSecureCode(length int) (string, error) {
    const digits = "0123456789"
    code := make([]byte, length)

    for i := 0; i < length; i++ {
        b := make([]byte, 1)
        if _, err := rand.Read(b); err != nil {
            return "", err
        }
        code[i] = digits[int(b[0])%len(digits)]
    }

    return string(code), nil
}

// generateSessionID generates a unique session identifier
func generateSessionID() (string, error) {
    b := make([]byte, 32)
    if _, err := rand.Read(b); err != nil {
        return "", err
    }
    return fmt.Sprintf("otp_%x", b), nil
}

// secureCompare performs constant-time string comparison
func secureCompare(a, b string) bool {
    if len(a) != len(b) {
        return false
    }
    var result byte
    for i := 0; i < len(a); i++ {
        result |= a[i] ^ b[i]
    }
    return result == 0
}
```

### Service Implementation

```go
// internal/modules/auth/application/services/otp_service.go
package services

import (
    "context"
    "fmt"
    "time"

    "maagi/internal/modules/auth/application/dto"
    "maagi/internal/modules/auth/domain"
    sharedDomain "maagi/internal/shared/domain"
)

type OTPService struct {
    otpRepo          domain.OTPRepository
    userRepo         domain.UserRepository
    authService      *AuthenticationService
    notificationSvc  NotificationService
}

type NotificationService interface {
    SendSMS(ctx context.Context, phoneNumber, message string) error
}

func NewOTPService(
    otpRepo domain.OTPRepository,
    userRepo domain.UserRepository,
    authService *AuthenticationService,
    notificationSvc NotificationService,
) *OTPService {
    return &OTPService{
        otpRepo:         otpRepo,
        userRepo:        userRepo,
        authService:     authService,
        notificationSvc: notificationSvc,
    }
}

// RequestOTP generates and sends an OTP to the given phone number
func (s *OTPService) RequestOTP(ctx context.Context, req dto.RequestOTPRequest) (*dto.RequestOTPResponse, error) {
    // Check rate limits
    if err := s.checkRateLimits(ctx, req.PhoneNumber); err != nil {
        return nil, err
    }

    // Create OTP
    otp, err := domain.NewOTP(req.PhoneNumber, domain.OTPPurpose(req.Purpose), req.IPAddress, req.UserAgent)
    if err != nil {
        return nil, fmt.Errorf("failed to create OTP: %w", err)
    }

    // Associate with tenant if user exists
    user, _ := s.userRepo.FindByPhone(ctx, req.PhoneNumber)
    if user != nil {
        otp.TenantID = &user.TenantID
    }

    // Save OTP
    if err := s.otpRepo.Create(ctx, otp); err != nil {
        return nil, fmt.Errorf("failed to save OTP: %w", err)
    }

    // Send SMS
    message := fmt.Sprintf("Your MAAGI verification code is: %s. Valid for %d minutes.",
        otp.Code, domain.OTPExpirationMins)
    if err := s.notificationSvc.SendSMS(ctx, req.PhoneNumber, message); err != nil {
        return nil, fmt.Errorf("failed to send OTP: %w", err)
    }

    return &dto.RequestOTPResponse{
        SessionID:          otp.SessionID,
        PhoneMasked:        maskPhoneNumber(req.PhoneNumber),
        ExpiresIn:          otp.SecondsUntilExpiry(),
        ResendAvailableIn:  int(domain.OTPResendCooldown.Seconds()),
        AttemptsRemaining:  otp.AttemptsRemaining(),
    }, nil
}

// VerifyOTP validates the OTP code and returns authentication tokens
func (s *OTPService) VerifyOTP(ctx context.Context, req dto.VerifyOTPRequest) (*dto.VerifyOTPResponse, error) {
    // Find OTP by session ID
    otp, err := s.otpRepo.FindBySessionID(ctx, req.SessionID)
    if err != nil {
        return nil, domain.ErrOTPInvalidCode
    }

    // Validate OTP
    if err := otp.Validate(req.Code); err != nil {
        // Update attempts in database
        _ = s.otpRepo.Update(ctx, otp)

        if err == domain.ErrOTPInvalidCode {
            return &dto.VerifyOTPResponse{
                Success:           false,
                AttemptsRemaining: otp.AttemptsRemaining(),
            }, err
        }
        return nil, err
    }

    // Mark OTP as used
    otp.MarkUsed()
    if err := s.otpRepo.Update(ctx, otp); err != nil {
        return nil, fmt.Errorf("failed to mark OTP as used: %w", err)
    }

    // Find or create user
    user, err := s.userRepo.FindByPhone(ctx, otp.PhoneNumber)
    if err != nil {
        return nil, fmt.Errorf("user not found for phone number: %w", err)
    }

    // Generate authentication tokens
    tokens, err := s.authService.GenerateTokens(ctx, user)
    if err != nil {
        return nil, fmt.Errorf("failed to generate tokens: %w", err)
    }

    return &dto.VerifyOTPResponse{
        Success:      true,
        AccessToken:  tokens.AccessToken,
        RefreshToken: tokens.RefreshToken,
        ExpiresIn:    tokens.ExpiresIn,
        TokenType:    "Bearer",
        User:         dto.UserToDTO(user),
    }, nil
}

func (s *OTPService) checkRateLimits(ctx context.Context, phoneNumber string) error {
    // Check cooldown (recent OTP sent)
    lastOTP, _ := s.otpRepo.FindLatestByPhone(ctx, phoneNumber)
    if lastOTP != nil {
        timeSinceCreation := time.Since(lastOTP.CreatedAt)
        if timeSinceCreation < domain.OTPResendCooldown {
            return domain.ErrOTPCooldownActive
        }
    }

    // Check hourly limit
    count, _ := s.otpRepo.CountByPhoneInLastHour(ctx, phoneNumber)
    if count >= domain.OTPHourlyLimit {
        return domain.ErrOTPRateLimited
    }

    return nil
}

func maskPhoneNumber(phone string) string {
    if len(phone) < 8 {
        return phone
    }
    // +1415***1234
    prefix := phone[:5]
    suffix := phone[len(phone)-4:]
    masked := prefix + "***" + suffix
    return masked
}
```

### Handler Implementation

```go
// internal/modules/auth/interfaces/http/handlers/otp_handler.go
package handlers

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "maagi/internal/modules/auth/application/dto"
    "maagi/internal/modules/auth/application/services"
    "maagi/internal/modules/auth/domain"
    "maagi/internal/shared/presentation"
)

type OTPHandler struct {
    otpService *services.OTPService
}

func NewOTPHandler(otpService *services.OTPService) *OTPHandler {
    return &OTPHandler{otpService: otpService}
}

// RequestOTP sends an OTP to the provided phone number
// @Summary Request OTP
// @Description Send a one-time password to a phone number for authentication
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.RequestOTPRequest true "OTP request"
// @Success 200 {object} presentation.SuccessResponse{data=dto.RequestOTPResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 429 {object} presentation.APIErrorResponse
// @Router /api/v1/auth/phone/request-otp [post]
func (h *OTPHandler) RequestOTP(c *gin.Context) {
    var req dto.RequestOTPRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        presentation.SendErrorResponse(c, http.StatusBadRequest,
            "Invalid request payload", err)
        return
    }

    // Add request metadata
    req.IPAddress = c.ClientIP()
    req.UserAgent = c.GetHeader("User-Agent")

    // Validate phone number format
    if err := req.Validate(); err != nil {
        presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
            "INVALID_PHONE_NUMBER", err.Error(), nil)
        return
    }

    response, err := h.otpService.RequestOTP(c.Request.Context(), req)
    if err != nil {
        switch err {
        case domain.ErrOTPRateLimited:
            presentation.SendErrorResponseWithCode(c, http.StatusTooManyRequests,
                "RATE_LIMIT_EXCEEDED", "Too many OTP requests, please wait", nil)
            return
        case domain.ErrOTPCooldownActive:
            presentation.SendErrorResponseWithCode(c, http.StatusTooManyRequests,
                "COOLDOWN_ACTIVE", "Please wait before requesting another code", nil)
            return
        default:
            presentation.SendErrorResponse(c, http.StatusInternalServerError,
                "Failed to send OTP", err)
            return
        }
    }

    presentation.SendSuccessResponse(c, http.StatusOK,
        "OTP sent successfully", response)
}

// VerifyOTP validates the OTP and returns authentication tokens
// @Summary Verify OTP
// @Description Validate OTP code and authenticate user
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.VerifyOTPRequest true "OTP verification request"
// @Success 200 {object} presentation.SuccessResponse{data=dto.VerifyOTPResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Router /api/v1/auth/phone/verify-otp [post]
func (h *OTPHandler) VerifyOTP(c *gin.Context) {
    var req dto.VerifyOTPRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        presentation.SendErrorResponse(c, http.StatusBadRequest,
            "Invalid request payload", err)
        return
    }

    response, err := h.otpService.VerifyOTP(c.Request.Context(), req)
    if err != nil {
        switch err {
        case domain.ErrOTPInvalidCode:
            msg := "Invalid OTP code"
            if response != nil && response.AttemptsRemaining > 0 {
                msg = fmt.Sprintf("Invalid OTP code. %d attempts remaining", response.AttemptsRemaining)
            }
            presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
                "INVALID_OTP", msg, nil)
            return
        case domain.ErrOTPExpired:
            presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
                "OTP_EXPIRED", "OTP has expired, please request a new code", nil)
            return
        case domain.ErrOTPAlreadyUsed:
            presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
                "OTP_ALREADY_USED", "This OTP has already been used", nil)
            return
        case domain.ErrOTPMaxAttempts:
            presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
                "MAX_ATTEMPTS_EXCEEDED", "Maximum verification attempts exceeded", nil)
            return
        default:
            presentation.SendErrorResponse(c, http.StatusInternalServerError,
                "Failed to verify OTP", err)
            return
        }
    }

    presentation.SendSuccessResponse(c, http.StatusOK,
        "Authentication successful", response)
}
```

### Tasks

| ID | Task | Status | Notes |
|----|------|--------|-------|
| P2-1 | Create database migration | Pending | |
| P2-2 | Implement OTP domain model | Pending | |
| P2-3 | Implement OTP repository | Pending | |
| P2-4 | Implement OTP service | Pending | |
| P2-5 | Implement OTP handlers | Pending | |
| P2-6 | Add route registration | Pending | |
| P2-7 | Integrate with notification service | Pending | |
| P2-8 | Write unit tests | Pending | |
| P2-9 | Write integration tests | Pending | |
| P2-10 | Update OpenAPI spec | Pending | |

---

## Phase 3: Frontend Unified Login Flow

### Objective

Rework the frontend login experience to follow the unified identifier entry pattern with dynamic method selection.

### New Views/Components

| Component | Path | Purpose |
|-----------|------|---------|
| `IdentifyUserView.vue` | `src/features/auth/views/` | Single identifier entry |
| `AuthMethodSelectionView.vue` | `src/features/auth/views/` | Method selection based on discovery |
| `OTPVerificationView.vue` | `src/features/auth/views/` | OTP entry screen |
| `authDiscovery.service.ts` | `src/services/` | Discovery API client |
| `otp.service.ts` | `src/services/` | OTP API client |

### Frontend API Services

```typescript
// src/services/authDiscovery.service.ts
import { apiClient } from './apiClient'

export interface AuthMethod {
  method: 'password' | 'magic_link' | 'passkey' | 'sms_otp'
  enabled: boolean
  display_name: string
  hint?: string
}

export interface DiscoverResponse {
  identifier_type: 'email' | 'phone'
  display_name: string
  available_methods: AuthMethod[]
  recommended_method: string
  user_hint?: string
}

export async function discoverAuthMethods(identifier: string): Promise<DiscoverResponse> {
  const response = await apiClient.post('/api/v1/auth/discover', { identifier })
  return response.data.data
}
```

```typescript
// src/services/otp.service.ts
import { apiClient } from './apiClient'

export interface RequestOTPResponse {
  session_id: string
  phone_masked: string
  expires_in: number
  resend_available_in: number
  attempts_remaining: number
}

export interface VerifyOTPResponse {
  access_token: string
  refresh_token: string
  expires_in: number
  token_type: string
  user: User
}

export async function requestOTP(phoneNumber: string, purpose = 'login'): Promise<RequestOTPResponse> {
  const response = await apiClient.post('/api/v1/auth/phone/request-otp', {
    phone_number: phoneNumber,
    purpose
  })
  return response.data.data
}

export async function verifyOTP(sessionId: string, code: string): Promise<VerifyOTPResponse> {
  const response = await apiClient.post('/api/v1/auth/phone/verify-otp', {
    session_id: sessionId,
    code
  })
  return response.data.data
}
```

### Screen Flow

```
┌─────────────────────┐
│  Identify User      │
│  ─────────────────  │
│  Email or phone:    │
│  [________________] │
│  [   Continue   ]   │
│  ───── or ─────     │
│  [ Use a passkey ]  │
└─────────┬───────────┘
          │
          ▼
    ┌─────────────┐
    │  Discovery  │ ──► POST /auth/discover
    └─────┬───────┘
          │
    ┌─────┴─────┐
    │           │
    ▼           ▼
┌───────────┐ ┌───────────┐
│   Email   │ │   Phone   │
│  Methods  │ │  Methods  │
└─────┬─────┘ └─────┬─────┘
      │             │
      ▼             ▼
┌───────────┐ ┌───────────┐
│ Password  │ │  SMS OTP  │
│Magic Link │ │           │
│ Passkey   │ │           │
└───────────┘ └───────────┘
```

### Tasks

| ID | Task | Status | Notes |
|----|------|--------|-------|
| P3-1 | Create authDiscovery.service.ts | Pending | |
| P3-2 | Create otp.service.ts | Pending | |
| P3-3 | Create IdentifyUserView.vue | Pending | |
| P3-4 | Create AuthMethodSelectionView.vue | Pending | |
| P3-5 | Create OTPVerificationView.vue | Pending | |
| P3-6 | Update router configuration | Pending | |
| P3-7 | Add i18n translations (en/fr) | Pending | |
| P3-8 | Write component unit tests | Pending | |
| P3-9 | Write E2E tests | Pending | |

---

## Phase 4: Integration & Testing

### Objective

End-to-end integration testing, security review, and documentation.

### Test Scenarios

| Scenario | Description |
|----------|-------------|
| Email + Password | Traditional email/password login |
| Email + Magic Link | Passwordless email authentication |
| Email + Passkey | WebAuthn passkey authentication |
| Phone + SMS OTP | Phone number with OTP verification |
| Method Discovery | Backend returns correct methods |
| Rate Limiting | OTP rate limits enforced |
| Error Handling | Graceful handling of failures |
| Cross-Browser | Chrome, Firefox, Safari |

### Tasks

| ID | Task | Status | Notes |
|----|------|--------|-------|
| P4-1 | Integration test: Discovery endpoint | Pending | |
| P4-2 | Integration test: OTP flow | Pending | |
| P4-3 | E2E test: Full login flow | Pending | |
| P4-4 | Security review: Rate limiting | Pending | |
| P4-5 | Security review: Account enumeration | Pending | |
| P4-6 | Update OpenAPI documentation | Pending | |
| P4-7 | Update user documentation | Pending | |
| P4-8 | Performance testing | Pending | |

---

## API Compliance Checklist

Per CLAUDE-API-GUIDELINES.md:

### Response Standards

- [x] Uses `presentation.SendSuccessResponse()` for success
- [x] Uses `presentation.SendErrorResponse()` for errors
- [x] Uses `presentation.SendErrorResponseWithCode()` for domain errors
- [ ] Does NOT use direct `c.JSON()`
- [ ] Does NOT use `gin.H` for response wrapper

### Security

- [ ] Public endpoints properly rate limited
- [ ] No account enumeration vulnerabilities
- [ ] Input validation on all parameters
- [ ] Proper error messages (no sensitive data)

### RESTful Design

- [x] Resource-oriented URLs
- [x] Correct HTTP methods
- [x] Proper status codes

### Documentation

- [x] Swagger annotations defined
- [x] Request/response schemas documented
- [x] Error responses documented

---

## Dependencies

### External Services

| Service | Purpose | Status |
|---------|---------|--------|
| SMS Gateway | OTP delivery | Requires configuration |
| NATS JetStream | Async notifications | Available |

### Internal Dependencies

| Module | Purpose |
|--------|---------|
| Auth Module | Token generation, user lookup |
| Notification Module | SMS sending via gRPC |
| User Module | User repository |

---

## Risk Assessment

| Risk | Impact | Mitigation |
|------|--------|------------|
| SMS delivery failures | High | Fallback methods, retry logic |
| Rate limit bypass | Medium | IP + identifier combined limits |
| Account enumeration | High | Consistent responses for all identifiers |
| OTP brute force | High | Max attempts, cooldowns |

---

## Timeline

| Week | Phase | Deliverables |
|------|-------|--------------|
| Week 1 | Phase 1 | Discovery endpoint live |
| Week 2 | Phase 2 | OTP backend complete |
| Week 3 | Phase 3 + 4 | Frontend + Testing |

---

*Last Updated: January 2026*
*Status: Planning Complete - Ready for Implementation*
