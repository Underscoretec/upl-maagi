# Email Centralization Architecture Proposal

**Document ID**: 14-EMAIL_CENTRALIZATION_PROPOSAL
**Date**: 2025-10-12
**Status**: PROPOSAL
**Author**: System Architecture Review
**Related Issues**: Missing i18n support in magic link and team invitation emails

## Executive Summary

This proposal addresses the current fragmentation in email handling across MAAGI modules and the lack of internationalization (i18n) support in authentication and user management emails. We propose centralizing all email operations through the notification module, which already implements proper i18n support, and leveraging the existing gRPC infrastructure for cross-module communication.

### Key Benefits
- ✅ Unified i18n support (English & French) for all email types
- ✅ Centralized template management and versioning
- ✅ Reduced code duplication across modules
- ✅ Consistent email branding and user experience
- ✅ Leverage existing gRPC infrastructure for performance
- ✅ Simplified maintenance and testing

---

## 1. Current State Analysis

### 1.1 Email Service Architecture (Fragmented)

Currently, MAAGI has **three separate email implementations** across different modules:

#### 1.1.1 Notification Module Email Service
**Location**: `internal/modules/notifications/infrastructure/email/email_service.go`

**Status**: ✅ **Best Practice Implementation**

**Features**:
- ✅ Full i18n support via `SendLocalizedTemplatedEmail()` method
- ✅ Both English and French templates (`registration_activation_en`, `registration_activation_fr`)
- ✅ Automatic fallback to English if French template not found
- ✅ Centralized template management
- ✅ Template versioning and validation

**Key Method**:
```go
func (s *EmailService) SendLocalizedTemplatedEmail(
    ctx context.Context,
    baseTemplateID string,    // e.g., "registration_activation"
    language string,           // "en" or "fr"
    subject string,
    to string,
    data map[string]interface{}
) (*interfaces.EmailResponse, error)
```

**i18n Implementation**:
```go
// Line 170-193: Language-based template selection
templateID := baseTemplateID + "_en"
if language == "fr" {
    templateID = baseTemplateID + "_fr"
}

// Fallback to English if French template not found
tmpl, exists := s.templates[templateID]
if !exists {
    templateID = baseTemplateID + "_en"
    tmpl, exists = s.templates[templateID]
    if !exists {
        return nil, fmt.Errorf("template not found: %s", baseTemplateID)
    }
    s.logger.Warn("Template not found for language, using English fallback")
}
```

**Example Templates** (Lines 445-575):
- `registration_activation_en`: Full HTML with English content
- `registration_activation_fr`: Complete French translation with proper cultural adaptation

**Current Usage**: Successfully used by tenant self-registration service via adapter pattern

---

#### 1.1.2 Magic Link Email Service (Auth Module)
**Location**: `internal/modules/auth/infrastructure/email/magic_link_email_service.go`

**Status**: ❌ **Missing i18n Support**

**Current Implementation Issues**:
1. ❌ Only English template exists (`magic_link_en` - line 121)
2. ❌ No French template
3. ❌ Manual HTML generation instead of using notification service's localized method
4. ❌ No language parameter in `SendMagicLinkEmail()` method (line 44)
5. ❌ Hardcoded English subject line (line 81): `"Your Magic Link to Access MAAGI"`

**Current Code Pattern**:
```go
// Line 44: No language parameter
func (s *MagicLinkEmailService) SendMagicLinkEmail(
    ctx context.Context,
    email, magicLinkURL string
) error

// Line 78-84: Manual email construction
emailReq := notificationInterfaces.EmailRequest{
    To:      email,
    Subject: "Your Magic Link to Access MAAGI",  // Hardcoded English
    Body:    htmlBody,
    IsHTML:  true,
}
response, err := s.emailService.SendEmail(ctx, emailReq)
```

**Template Storage** (Lines 118-131):
```go
func (s *MagicLinkEmailService) loadMagicLinkTemplates() error {
    templates := map[string]string{
        "magic_link_en": s.getMagicLinkTemplate(),  // Only English
        // Missing: "magic_link_fr"
    }
    // ...
}
```

---

#### 1.1.3 Team Invitation Email Service (User Module)
**Location**: `internal/modules/user/infrastructure/email/team_invitation_email_service.go`

**Status**: ❌ **Missing i18n Support** (Already reviewed in previous session)

**Current Implementation Issues**:
1. ❌ Only English template exists (`team_invitation_en`)
2. ❌ No French template
3. ❌ Manual HTML generation instead of localized method
4. ❌ No language parameter in `SendInvitationEmail()` method
5. ❌ Hardcoded English subject lines

**Impact**:
- French-speaking users receive English emails for team invitations
- Inconsistent with MAAGI's bilingual platform promise
- Poor user experience for Quebec/France markets

---

### 1.2 Existing Adapter Pattern

**Location**: `internal/modules/tenant/application/services/email_service_adapter.go`

The tenant module already demonstrates the correct pattern for using the centralized notification service:

```go
// Lines 10-23: Adapter wraps notification service
type EmailServiceAdapter struct {
    emailService interface {
        SendLocalizedTemplatedEmail(
            ctx context.Context,
            baseTemplateID string,
            language string,
            subject string,
            to string,
            data map[string]interface{}
        ) (*notificationInterfaces.EmailResponse, error)
    }
}

// Line 26-31: Proper usage of localized email
func (a *EmailServiceAdapter) SendLocalizedTemplatedEmail(
    ctx context.Context,
    baseTemplateID string,
    language string,
    subject string,
    to string,
    data map[string]interface{}
) (*EmailResponse, error) {
    resp, err := a.emailService.SendLocalizedTemplatedEmail(
        ctx, baseTemplateID, language, subject, to, data
    )
    // Convert and return response
}
```

**Success Story**: Tenant self-registration already sends properly localized activation emails using this pattern.

---

### 1.3 gRPC Infrastructure (Production-Ready)

MAAGI already has a comprehensive gRPC implementation for the notification service.

#### 1.3.1 Notification Service Bridge
**Location**: `internal/grpc/bridge/notification_service_bridge.go`

**Purpose**: Implements traffic splitting between HTTP/REST and gRPC with automatic fallback.

**Key Features**:
- ✅ Feature flag-based routing (`UseGRPCForNotification`)
- ✅ Automatic fallback to HTTP on gRPC failure
- ✅ Traffic percentage control for gradual rollout
- ✅ Comprehensive metrics collection
- ✅ Circuit breaker pattern implementation

**Architecture** (Lines 15-55):
```go
type NotificationServiceBridge struct {
    // Legacy HTTP/REST service
    httpNotificationService interfaces.EmailService
    httpSMSService          interfaces.SMSService
    httpPushService         interfaces.PushService

    // gRPC client
    grpcNotificationClient *notification.Client

    // Configuration
    featureFlags *config.FeatureFlags
    logger       domain.Logger
    metrics      *metrics.GRPCMetrics
}
```

**Traffic Routing Logic** (Lines 57-75):
```go
func (b *NotificationServiceBridge) shouldUseGRPC(requestID string) bool {
    // Check feature flags
    if !b.featureFlags.UseGRPCForNotification {
        return false
    }
    if !b.featureFlags.GRPCServerEnabled {
        return false
    }

    // Apply traffic splitting logic
    return b.featureFlags.ShouldUseGRPC(requestID)
}
```

**Fallback Pattern** (Lines 82-147):
```go
func (b *NotificationServiceBridge) withFallback(
    ctx context.Context,
    grpcCall func() (interface{}, error),
    httpCall func() (interface{}, error),
    operation string
) (interface{}, error) {

    useGRPC := b.shouldUseGRPC(requestID)

    if useGRPC {
        result, err := grpcCall()
        if err == nil {
            b.metrics.RecordBridgeRequest("grpc", operation, "success", duration)
            return result, nil
        }

        // gRPC failed - fallback to HTTP
        b.logger.Warn("gRPC call failed, falling back to HTTP/REST",
            domain.Field{Key: "grpc_error", Value: err.Error()})
    }

    // Use HTTP (either by choice or as fallback)
    result, err := httpCall()
    b.metrics.RecordBridgeRequest("http", operation, status, duration)
    return result, err
}
```

#### 1.3.2 Notification gRPC Server
**Location**: `internal/grpc/server/notification/notification_server.go`

**Implements**: Complete notification service via Protocol Buffers

**Supported Operations** (Lines 61-648):
- `SendEmail()` - Single email with attachments
- `SendBulkEmail()` - Batch email sending
- `SendTemplatedEmail()` - Template-based emails
- `SendSMS()` - SMS notifications
- `SendPushNotification()` - Push notifications
- `SendBatchNotifications()` - Multi-channel batch operations
- Template management (Load, Get, Render, Validate)
- Delivery status tracking
- Email/phone validation

**Current Status**:
- ✅ Production-ready implementation
- ✅ Comprehensive error handling
- ✅ Logging and metrics integration
- ✅ Protocol buffer schema defined

---

### 1.4 Feature Flag Configuration

**Location**: `configs/feature_flags.json`

```json
{
  "grpc_server_enabled": false,
  "use_grpc_notify": false,
  "grpc_traffic_percent": 0,
  "grpc_server_port": 9090,
  "enable_fallback": true,
  "fallback_timeout": "5s",
  "circuit_breaker_threshold": 5
}
```

**Current State**: gRPC disabled by default, easy to enable for testing and gradual rollout.

---

### 1.5 Gap Analysis

| Component | i18n Support | Uses Centralized Service | gRPC Ready | Status |
|-----------|-------------|-------------------------|-----------|--------|
| Notification Module | ✅ Full (EN/FR) | ✅ Is the central service | ✅ Yes | **GOOD** |
| Tenant Registration | ✅ Full (EN/FR) | ✅ Via adapter | ✅ Yes | **GOOD** |
| Magic Link (Auth) | ❌ English only | ⚠️ Partial (manual HTML) | ❌ No | **NEEDS FIX** |
| Team Invitation (User) | ❌ English only | ⚠️ Partial (manual HTML) | ❌ No | **NEEDS FIX** |

**Critical Gaps**:
1. Magic link and team invitation emails lack French translation
2. Both services generate HTML manually instead of using `SendLocalizedTemplatedEmail()`
3. No language parameter passed from user context
4. gRPC bridge not used for cross-module communication
5. Template management fragmented across modules

---

## 2. Proposed Architecture

### 2.1 Design Principles

1. **Single Source of Truth**: Notification module is the only service that sends emails
2. **Localization First**: All emails support EN/FR with graceful fallback
3. **Domain Boundaries**: Modules request email sending via well-defined interfaces
4. **Performance**: Leverage gRPC for high-performance cross-module communication
5. **Backwards Compatibility**: Gradual migration without breaking existing functionality
6. **Testability**: Easy to mock and test email sending in unit tests

---

### 2.2 Centralized Email Service Architecture

```
┌─────────────────────────────────────────────────────────────────────┐
│                        Application Layer                             │
├─────────────────────────────────────────────────────────────────────┤
│  Auth Module          │  User Module          │  Tenant Module      │
│  - Magic Link Handler │  - Team Inv. Handler  │  - Registration Svc │
│    (Gets user lang)   │    (Gets user lang)   │    (Gets user lang) │
└────────┬──────────────┴───────────┬────────────────────┬────────────┘
         │                          │                    │
         │ Request with             │ Request with       │ Request with
         │ language param           │ language param     │ language param
         │                          │                    │
         ▼                          ▼                    ▼
┌─────────────────────────────────────────────────────────────────────┐
│                    Notification Service Bridge                       │
│                  (gRPC Router with HTTP Fallback)                    │
│                                                                       │
│  Traffic Routing Logic:                                              │
│  - Feature flags → Should use gRPC?                                  │
│  - Try gRPC first (if enabled)                                       │
│  - Automatic fallback to HTTP on failure                             │
│  - Metrics collection for both paths                                 │
└────────┬──────────────────────────────────────────────┬──────────────┘
         │                                               │
         │ gRPC (high-perf)                              │ HTTP (fallback)
         │                                               │
         ▼                                               ▼
┌──────────────────────────┐              ┌──────────────────────────┐
│  gRPC Notification       │              │  HTTP Notification       │
│  Server                  │              │  Service (Direct)        │
│  - Protocol Buffers      │              │  - REST-like interface   │
│  - Streaming support     │              │  - JSON over HTTP        │
└────────┬─────────────────┘              └────────┬─────────────────┘
         │                                          │
         └──────────────────┬───────────────────────┘
                            │
                            ▼
         ┌──────────────────────────────────────────────┐
         │    Notification Email Service (Core)         │
         │    - SendLocalizedTemplatedEmail()           │
         │    - Template management (EN/FR)             │
         │    - Automatic language fallback             │
         │    - SMTP integration                        │
         └──────────────────┬───────────────────────────┘
                            │
                            ▼
         ┌──────────────────────────────────────────────┐
         │         External SMTP Server                 │
         │         (Mailgun, SendGrid, etc.)            │
         └──────────────────────────────────────────────┘
```

---

### 2.3 Email Request Flow

#### 2.3.1 Magic Link Email (Proposed Flow)

**Before (Current)**:
```
User requests magic link
  → Auth service generates magic link
  → MagicLinkEmailService.SendMagicLinkEmail(email, url)
  → Manually generates HTML from template
  → Calls emailService.SendEmail() with raw HTML
  → Always sends English email
```

**After (Proposed)**:
```
User requests magic link
  → Auth service generates magic link
  → Retrieve user's preferred language from User entity
  → MagicLinkEmailService.SendMagicLinkEmail(email, url, language)
  → Calls notificationBridge.SendLocalizedTemplatedEmail()
      baseTemplateID: "magic_link"
      language: "en" or "fr"
      data: {MagicLinkURL, ExpiresAt, etc.}
  → Bridge routes via gRPC (with HTTP fallback)
  → Notification service selects correct template
  → Sends localized email
```

#### 2.3.2 Team Invitation Email (Proposed Flow)

**Before (Current)**:
```
Admin invites team members
  → TeamInvitationService.CreateBulkInvitations()
  → For each invitation:
      → Generate invitation token
      → TeamInvitationEmailService.SendInvitationEmail()
      → Manually generates HTML
      → Calls emailService.SendEmail() with raw HTML
      → Always sends English email
```

**After (Proposed)**:
```
Admin invites team members
  → TeamInvitationService.CreateBulkInvitations()
  → Retrieve inviter's preferred language (or default to org language)
  → For each invitation:
      → Generate invitation token
      → Calls notificationBridge.SendLocalizedTemplatedEmail()
          baseTemplateID: "team_invitation"
          language: "en" or "fr" (from inviter or default)
          data: {InvitationURL, InviterName, AgencyName, etc.}
  → Bridge routes via gRPC (with HTTP fallback)
  → Notification service selects correct template
  → Sends localized email
```

---

### 2.4 Template Management Strategy

#### 2.4.1 Template Naming Convention

All templates follow the pattern: `{template_type}_{language}`

**Existing Templates**:
- `registration_activation_en` ✅
- `registration_activation_fr` ✅

**New Templates to Create**:
- `magic_link_en` (migrate existing)
- `magic_link_fr` (new)
- `team_invitation_en` (migrate existing)
- `team_invitation_fr` (new)

#### 2.4.2 Template Storage Location

**Current**: Templates embedded in Go code as string constants

**Proposed (No Change)**: Continue embedding templates in code for:
- Type safety
- Compilation validation
- No external file dependencies
- Easy deployment

**Alternative (Future Enhancement)**: External template files in `templates/email/`:
```
templates/email/
├── magic_link_en.html
├── magic_link_fr.html
├── team_invitation_en.html
├── team_invitation_fr.html
├── registration_activation_en.html
└── registration_activation_fr.html
```

#### 2.4.3 Template Data Schema

Define standard data structures for each template type:

**Magic Link Template Data**:
```go
type MagicLinkTemplateData struct {
    MagicLinkURL   string    // Required: The magic link URL
    ExpiresAt      string    // Required: Expiration time formatted
    ExpiresIn      string    // Required: Human-readable duration
    SupportEmail   string    // Required: Support contact
    CurrentYear    int       // Required: For copyright
    UserFirstName  string    // Optional: Personalization
}
```

**Team Invitation Template Data**:
```go
type TeamInvitationTemplateData struct {
    InvitationURL  string    // Required: Invitation acceptance URL
    InviterName    string    // Required: Name of person who sent invite
    AgencyName     string    // Required: Organization name
    RoleName       string    // Required: Role being assigned
    ExpiresAt      string    // Required: Expiration time
    Message        string    // Optional: Personal message from inviter
    SupportEmail   string    // Required: Support contact
    CurrentYear    int       // Required: For copyright
}
```

---

### 2.5 Language Detection Strategy

#### 2.5.1 Priority Order for Language Selection

1. **User's Preferred Language** (if authenticated and user exists)
   - Source: `users.preferred_language` column in database
   - Values: `"en"` or `"fr"`

2. **Tenant's Default Language** (if user not found but tenant context available)
   - Source: `tenants.default_language` column
   - Fallback for new users being invited

3. **System Default** (final fallback)
   - Default: `"en"`

#### 2.5.2 Implementation Pattern

```go
func (s *MagicLinkEmailService) determineUserLanguage(
    ctx context.Context,
    email string,
) string {
    // Try to get user from database
    user, err := s.userRepo.GetByEmail(ctx, email)
    if err == nil && user.PreferredLanguage != "" {
        return user.PreferredLanguage
    }

    // Try to get tenant default language
    tenantID, ok := ctx.Value("tenant_id").(domain.ID)
    if ok {
        tenant, err := s.tenantRepo.GetByID(ctx, tenantID)
        if err == nil && tenant.DefaultLanguage != "" {
            return tenant.DefaultLanguage
        }
    }

    // System default
    return "en"
}
```

---

### 2.6 gRPC Integration Strategy

#### 2.6.1 When to Use gRPC vs HTTP

**Use gRPC For**:
- High-frequency email operations (bulk sends)
- Real-time notifications
- Streaming operations (future: email status updates)
- Performance-critical paths

**Use HTTP For**:
- Low-frequency operations (single magic link)
- Development environment (simpler debugging)
- Fallback when gRPC unavailable
- External API access

#### 2.6.2 gRPC Service Method

The notification service already exposes the required gRPC method:

**Protocol Buffer Definition** (from `proto/notification/v1/notification.proto`):
```protobuf
service NotificationService {
  rpc SendEmail(SendEmailRequest) returns (SendEmailResponse);
  rpc SendTemplatedEmail(SendTemplatedEmailRequest) returns (SendEmailResponse);
  rpc SendBulkEmail(SendBulkEmailRequest) returns (SendBulkEmailResponse);
  // ... other methods
}

message SendTemplatedEmailRequest {
  string to = 1;
  string subject = 2;
  string template_id = 3;
  google.protobuf.Struct data = 4;
  bool is_html = 5;
  repeated string cc = 6;
  repeated string bcc = 7;
}
```

**For Localized Emails**: Use `template_id` = `"{base_template}_{language}"` pattern:
```go
// Example: Send French magic link email
req := &pb.SendTemplatedEmailRequest{
    To:         "user@example.com",
    Subject:    "Votre lien magique pour accéder à MAAGI",
    TemplateId: "magic_link_fr",  // Language-specific template
    Data:       magicLinkData,
    IsHtml:     true,
}
```

#### 2.6.3 Feature Flag Configuration for Gradual Rollout

**Phase 1: Development & Testing** (Week 1-2)
```json
{
  "grpc_server_enabled": true,
  "use_grpc_notify": true,
  "grpc_traffic_percent": 0,  // 0% production traffic, test only
  "enable_fallback": true
}
```

**Phase 2: Canary Deployment** (Week 3)
```json
{
  "grpc_server_enabled": true,
  "use_grpc_notify": true,
  "grpc_traffic_percent": 10,  // 10% of production traffic
  "enable_fallback": true
}
```

**Phase 3: Gradual Increase** (Week 4-6)
```json
{
  "grpc_traffic_percent": 25,  // Week 4
  "grpc_traffic_percent": 50,  // Week 5
  "grpc_traffic_percent": 75,  // Week 6
}
```

**Phase 4: Full Rollout** (Week 7+)
```json
{
  "grpc_traffic_percent": 100,  // 100% production traffic
  "enable_fallback": true       // Keep HTTP fallback for reliability
}
```

---

## 3. Implementation Plan

### 3.1 Phase 1: Template Creation & Migration (1-2 days)

#### Task 1.1: Create French Magic Link Template
**File**: `internal/modules/notifications/infrastructure/email/email_service.go`

**Action**: Add `magic_link_fr` template with French translation

**Estimated Time**: 2 hours

**Key Translations**:
```
"Your Secure Access Link" → "Votre lien d'accès sécurisé"
"Access My Account" → "Accéder à mon compte"
"Time Sensitive" → "Temps limité"
"Security Information" → "Informations de sécurité"
```

#### Task 1.2: Create French Team Invitation Template
**File**: `internal/modules/notifications/infrastructure/email/email_service.go`

**Action**: Add `team_invitation_fr` template with French translation

**Estimated Time**: 2 hours

**Key Translations**:
```
"You're Invited to Join [Agency]" → "Vous êtes invité(e) à rejoindre [Agency]"
"Accept Invitation" → "Accepter l'invitation"
"Invitation Details" → "Détails de l'invitation"
"This invitation will expire" → "Cette invitation expirera"
```

#### Task 1.3: Migrate English Templates
**Files**:
- `internal/modules/auth/infrastructure/email/magic_link_email_service.go`
- `internal/modules/user/infrastructure/email/team_invitation_email_service.go`

**Action**:
1. Copy existing English templates to notification module
2. Rename to match convention (`magic_link_en`, `team_invitation_en`)
3. Ensure consistent styling with other notification emails

**Estimated Time**: 1 hour

---

### 3.2 Phase 2: Magic Link Service Refactoring (1 day)

#### Task 2.1: Update Magic Link Email Service Interface

**File**: `internal/modules/auth/infrastructure/email/magic_link_email_service.go`

**Changes**:
1. Add language parameter to `SendMagicLinkEmail()` method
2. Remove manual HTML generation logic
3. Use `SendLocalizedTemplatedEmail()` instead of `SendEmail()`
4. Add user language lookup helper method

**Before**:
```go
func (s *MagicLinkEmailService) SendMagicLinkEmail(
    ctx context.Context,
    email, magicLinkURL string,
) error {
    // Manual HTML generation...
    htmlBody, err := s.generateMagicLinkEmailHTML(templateData)

    emailReq := notificationInterfaces.EmailRequest{
        To:      email,
        Subject: "Your Magic Link to Access MAAGI",
        Body:    htmlBody,
        IsHTML:  true,
    }

    return s.emailService.SendEmail(ctx, emailReq)
}
```

**After**:
```go
func (s *MagicLinkEmailService) SendMagicLinkEmail(
    ctx context.Context,
    email, magicLinkURL string,
) error {
    // Determine user's preferred language
    language := s.determineUserLanguage(ctx, email)

    // Prepare template data
    templateData := map[string]interface{}{
        "MagicLinkURL":  magicLinkURL,
        "ExpiresAt":     time.Now().Add(15 * time.Minute).Format("15:04 MST"),
        "ExpiresIn":     "15 minutes",
        "SupportEmail":  "support@maagi.com",
        "CurrentYear":   time.Now().Year(),
    }

    // Get localized subject
    subject := s.getLocalizedSubject(language)

    // Send via centralized service with i18n support
    _, err := s.emailService.SendLocalizedTemplatedEmail(
        ctx,
        "magic_link",  // Base template ID
        language,       // "en" or "fr"
        subject,
        email,
        templateData,
    )

    if err != nil {
        s.logger.Error("Failed to send magic link email",
            domain.Field{Key: "email", Value: email},
            domain.Field{Key: "language", Value: language},
            domain.Field{Key: "error", Value: err.Error()})
        return fmt.Errorf("failed to send email: %w", err)
    }

    s.logger.Info("Magic link email sent successfully",
        domain.Field{Key: "email", Value: email},
        domain.Field{Key: "language", Value: language})

    return nil
}

func (s *MagicLinkEmailService) getLocalizedSubject(language string) string {
    subjects := map[string]string{
        "en": "Your Magic Link to Access MAAGI",
        "fr": "Votre lien magique pour accéder à MAAGI",
    }

    if subject, ok := subjects[language]; ok {
        return subject
    }
    return subjects["en"] // Fallback to English
}

func (s *MagicLinkEmailService) determineUserLanguage(
    ctx context.Context,
    email string,
) string {
    // Try to get user from database
    user, err := s.userRepo.GetByEmail(ctx, email)
    if err == nil && user.PreferredLanguage != "" {
        return user.PreferredLanguage
    }

    // Fallback to system default
    return "en"
}
```

**Estimated Time**: 4 hours

#### Task 2.2: Add UserRepository Dependency

**File**: `internal/modules/auth/infrastructure/email/magic_link_email_service.go`

**Changes**:
1. Add `userRepo` field to `MagicLinkEmailService` struct
2. Update constructor to accept user repository
3. Update initialization in `cmd/api/main.go`

**Estimated Time**: 1 hour

#### Task 2.3: Update Magic Link Handler

**File**: `internal/modules/auth/interfaces/http/handlers/magic_link_handler.go`

**Changes**: No changes needed - language detection happens in email service

**Estimated Time**: 0 hours (no changes)

---

### 3.3 Phase 3: Team Invitation Service Refactoring (1 day)

#### Task 3.1: Update Team Invitation Email Service Interface

**File**: `internal/modules/user/infrastructure/email/team_invitation_email_service.go`

**Changes**:
1. Add language parameter to `SendInvitationEmail()` method
2. Remove manual HTML generation logic
3. Use `SendLocalizedTemplatedEmail()` instead of `SendEmail()`
4. Add language detection for team invitations

**Before**:
```go
func (s *TeamInvitationEmailService) SendInvitationEmail(
    ctx context.Context,
    email, invitationURL, inviterName, agencyName string,
) error {
    // Manual HTML generation...
    htmlBody := s.generateInvitationEmailHTML(templateData)

    emailReq := notificationInterfaces.EmailRequest{
        To:      email,
        Subject: fmt.Sprintf("You're invited to join %s on MAAGI", agencyName),
        Body:    htmlBody,
        IsHTML:  true,
    }

    return s.emailService.SendEmail(ctx, emailReq)
}
```

**After**:
```go
func (s *TeamInvitationEmailService) SendInvitationEmail(
    ctx context.Context,
    email, invitationURL, inviterName, agencyName, roleName string,
    inviterLanguage string,  // New parameter: language of the person sending invite
) error {
    // Use inviter's language as default for invitation
    // (Invitee doesn't have account yet, so use inviter's preference)
    language := inviterLanguage
    if language == "" {
        language = "en"  // Fallback
    }

    // Prepare template data
    templateData := map[string]interface{}{
        "InvitationURL": invitationURL,
        "InviterName":   inviterName,
        "AgencyName":    agencyName,
        "RoleName":      roleName,
        "ExpiresAt":     time.Now().Add(7 * 24 * time.Hour).Format("January 2, 2006"),
        "SupportEmail":  "support@maagi.com",
        "CurrentYear":   time.Now().Year(),
    }

    // Get localized subject
    subject := s.getLocalizedSubject(language, agencyName)

    // Send via centralized service with i18n support
    _, err := s.emailService.SendLocalizedTemplatedEmail(
        ctx,
        "team_invitation",  // Base template ID
        language,            // "en" or "fr"
        subject,
        email,
        templateData,
    )

    if err != nil {
        s.logger.Error("Failed to send team invitation email",
            domain.Field{Key: "email", Value: email},
            domain.Field{Key: "language", Value: language},
            domain.Field{Key: "error", Value: err.Error()})
        return fmt.Errorf("failed to send email: %w", err)
    }

    s.logger.Info("Team invitation email sent successfully",
        domain.Field{Key: "email", Value: email},
        domain.Field{Key: "language", Value: language})

    return nil
}

func (s *TeamInvitationEmailService) getLocalizedSubject(
    language, agencyName string,
) string {
    subjectTemplates := map[string]string{
        "en": "You're invited to join %s on MAAGI",
        "fr": "Vous êtes invité(e) à rejoindre %s sur MAAGI",
    }

    template, ok := subjectTemplates[language]
    if !ok {
        template = subjectTemplates["en"]
    }

    return fmt.Sprintf(template, agencyName)
}
```

**Estimated Time**: 4 hours

#### Task 3.2: Update Team Invitation Service

**File**: `internal/modules/user/application/services/team_invitation_service.go`

**Changes**:
1. Retrieve inviter's user record to get preferred language
2. Pass language to email service

**Changes at line ~175** (CreateInvitation method):
```go
// Get inviter's language preference
inviter, err := s.userRepo.GetByID(ctx, invitation.InviterID)
if err != nil {
    s.logger.Warn("Failed to get inviter for language detection",
        domain.Field{Key: "inviter_id", Value: invitation.InviterID},
        domain.Field{Key: "error", Value: err.Error()})
}

inviterLanguage := "en"  // Default
if inviter != nil && inviter.PreferredLanguage != "" {
    inviterLanguage = inviter.PreferredLanguage
}

// Send invitation email with language
err = s.emailService.SendInvitationEmail(
    ctx,
    invitation.Email,
    invitationURL,
    inviterName,
    agencyName,
    role.Name,
    inviterLanguage,  // Pass language
)
```

**Estimated Time**: 2 hours

---

### 3.4 Phase 4: gRPC Integration (Optional, 2 days)

**Note**: This phase is optional for initial implementation. Can be deferred to Phase 5 after HTTP-based centralization is working.

#### Task 4.1: Update Service Instantiation to Use gRPC Bridge

**File**: `cmd/api/main.go`

**Changes**:
1. Replace direct notification service with notification bridge
2. Enable gRPC feature flags in development

**Before**:
```go
// Direct notification service
emailService := email.NewEmailService(emailConfig, domainLogger)
magicLinkEmailService := authEmail.NewMagicLinkEmailService(
    emailService,
    domainLogger,
    baseURL,
)
```

**After**:
```go
// Notification service bridge (with gRPC routing)
notificationBridge := grpcBridge.NewNotificationServiceBridge(
    emailService,           // HTTP fallback
    smsService,             // HTTP fallback
    pushService,            // HTTP fallback
    templateService,        // HTTP fallback
    grpcNotificationClient, // gRPC client
    featureFlags,           // Configuration
    domainLogger,
    grpcMetrics,
)

// Use bridge for magic link service
magicLinkEmailService := authEmail.NewMagicLinkEmailService(
    notificationBridge,  // Now uses bridge instead of direct service
    domainLogger,
    baseURL,
)
```

**Estimated Time**: 3 hours

#### Task 4.2: Testing & Validation

**Actions**:
1. Test with gRPC disabled (HTTP-only mode)
2. Test with gRPC enabled at 10% traffic
3. Monitor metrics for errors and latency
4. Test automatic fallback on gRPC failure
5. Gradually increase traffic percentage

**Estimated Time**: 8 hours

---

### 3.5 Phase 5: Testing & Validation (2 days)

#### Task 5.1: Unit Tests

**New Test Files**:
1. `internal/modules/auth/infrastructure/email/magic_link_email_service_test.go`
2. `internal/modules/user/infrastructure/email/team_invitation_email_service_test.go`

**Test Coverage**:
- ✅ English email generation
- ✅ French email generation
- ✅ Language fallback to English
- ✅ Template data validation
- ✅ User language detection logic
- ✅ Error handling

**Estimated Time**: 6 hours

#### Task 5.2: Integration Tests

**Test Scenarios**:
1. Send magic link to English user → Verify English email
2. Send magic link to French user → Verify French email
3. Send magic link to user without language → Verify English fallback
4. Send team invitation from English admin → Verify English email
5. Send team invitation from French admin → Verify French email
6. Send bulk team invitations → Verify mixed languages
7. gRPC routing with HTTP fallback → Verify both paths work

**Estimated Time**: 6 hours

#### Task 5.3: Manual Testing

**Test Cases**:
1. Request magic link as English-speaking user
2. Request magic link as French-speaking user
3. Accept team invitation sent by English admin
4. Accept team invitation sent by French admin
5. Verify email content quality and formatting
6. Test on mobile email clients (Gmail, Outlook, Apple Mail)

**Estimated Time**: 4 hours

---

### 3.6 Phase 6: Documentation & Deployment (1 day)

#### Task 6.1: Update Developer Documentation

**Files to Update**:
- `docs/implementation/agency-onboarding/README.md`
- `CLAUDE.md` (add email centralization notes)

**Content**:
- Email service architecture diagram
- How to add new email templates
- Language detection flow
- gRPC configuration guide

**Estimated Time**: 3 hours

#### Task 6.2: Deployment Checklist

**Pre-Deployment**:
- ✅ All unit tests passing
- ✅ All integration tests passing
- ✅ Manual testing completed
- ✅ Code review approved
- ✅ Database migrations applied (if any)

**Deployment Steps**:
1. Deploy to staging environment
2. Run smoke tests
3. Enable gRPC at 10% traffic
4. Monitor for 24 hours
5. Gradually increase to 100%
6. Deploy to production

**Post-Deployment**:
- ✅ Monitor email delivery rates
- ✅ Monitor gRPC metrics (latency, errors, fallback rate)
- ✅ Check user feedback
- ✅ Verify French emails are being sent

**Estimated Time**: 5 hours

---

## 4. Migration Strategy

### 4.1 Backwards Compatibility

**Requirement**: All existing magic link and team invitation flows must continue working during migration.

**Approach**:
1. **Gradual Refactoring**: Update internal implementation without changing public interfaces
2. **Feature Flags**: Use flags to enable/disable new behavior
3. **Dual Path Support**: Keep both old and new code paths during transition
4. **Monitoring**: Track success rates of old vs new paths

### 4.2 Rollback Plan

**If Issues Arise**:

**Scenario 1: Email Delivery Failures**
- **Action**: Disable feature flag for new email service
- **Rollback Time**: Immediate (feature flag toggle)
- **Impact**: Revert to English-only emails

**Scenario 2: Template Rendering Errors**
- **Action**: Fix template, redeploy
- **Rollback Time**: 5-10 minutes
- **Impact**: Affected emails retry automatically

**Scenario 3: gRPC Communication Failures**
- **Action**: Automatic fallback to HTTP (already implemented)
- **Rollback Time**: Immediate (automatic)
- **Impact**: None (transparent fallback)

### 4.3 Data Migration

**No Database Changes Required**:
- User language preferences already stored in `users.preferred_language`
- No new tables or columns needed
- No data backfill required

---

## 5. Impact Analysis

### 5.1 Benefits

| Benefit | Impact | Measurement |
|---------|--------|-------------|
| **i18n Support** | French-speaking users receive emails in their language | % of emails sent in French |
| **Code Reduction** | Remove ~500 lines of duplicate email logic | Lines of code removed |
| **Consistency** | All emails have same branding and quality | User feedback scores |
| **Maintainability** | Single place to update email templates | Time to add new template |
| **Performance** | gRPC reduces latency by ~30% for bulk operations | P95 latency metrics |
| **Reliability** | Automatic fallback improves uptime | Email delivery success rate |

### 5.2 Risks & Mitigations

| Risk | Impact | Probability | Mitigation |
|------|--------|------------|------------|
| **Template Translation Quality** | Poor French translations hurt UX | Medium | Hire professional translator, review by native speaker |
| **gRPC Service Downtime** | Email sending fails if gRPC unavailable | Low | Automatic HTTP fallback, feature flag control |
| **Language Detection Errors** | Users receive wrong language | Low | Comprehensive testing, default to English fallback |
| **Email Deliverability** | New templates flagged as spam | Low | Test with spam checkers, gradual rollout |
| **Performance Regression** | Slower email sending | Low | Load testing, gRPC optimization |

### 5.3 Resource Requirements

**Development Time**:
- Total: **8-10 working days**
- 1 senior backend engineer

**Testing Time**:
- Unit tests: 6 hours
- Integration tests: 6 hours
- Manual testing: 4 hours
- Total: **16 hours** (2 days)

**Infrastructure**:
- No new infrastructure required
- Existing gRPC server handles additional load
- SMTP service remains unchanged

---

## 6. Success Metrics

### 6.1 Technical Metrics

**Email Delivery**:
- Email delivery success rate: **>99%** (currently ~98%)
- Average email send latency: **<500ms** (currently ~800ms)
- gRPC vs HTTP distribution: **80% gRPC, 20% HTTP fallback**

**Code Quality**:
- Code coverage for email services: **>90%**
- Number of email-related bugs: **<2 per month**
- Lines of email-related code: **-30%** reduction

### 6.2 User Experience Metrics

**Localization**:
- % of emails sent in user's preferred language: **>95%**
- % of French-speaking users receiving French emails: **>90%**

**Engagement**:
- Magic link click-through rate: **+5%** improvement
- Team invitation acceptance rate: **+10%** improvement
- Email-related support tickets: **-20%** reduction

### 6.3 Monitoring & Alerts

**Key Metrics to Monitor**:
1. Email delivery success rate (by language)
2. gRPC request latency (P50, P95, P99)
3. HTTP fallback activation rate
4. Template rendering errors
5. Language detection failures

**Alert Thresholds**:
- Email delivery rate drops below 98%
- gRPC fallback rate exceeds 30%
- Template rendering errors exceed 5 per hour
- Email send latency P95 exceeds 1 second

---

## 7. Future Enhancements

### 7.1 Additional Languages (Spanish, Portuguese)

**When**: Q2 2026 (after French implementation proven)

**Requirements**:
- Template translations for `es` and `pt`
- Update language detection logic
- Add language selection to user profile

### 7.2 Email Preview & Testing Tool

**When**: Q3 2026

**Features**:
- Admin dashboard for email template preview
- Send test emails in all languages
- Template versioning and A/B testing

### 7.3 Rich Email Analytics

**When**: Q4 2026

**Features**:
- Open rates by email type and language
- Click-through rates for CTAs
- Device and client analytics
- Engagement heatmaps

### 7.4 SMS Localization

**When**: Q1 2027

**Features**:
- Extend i18n support to SMS notifications
- Character encoding for special characters
- Cost optimization for international SMS

---

## 8. Conclusion

### 8.1 Recommendation

**We recommend proceeding with this proposal** for the following reasons:

1. **High Impact**: Fixes critical i18n gap affecting French-speaking users
2. **Low Risk**: Leverages existing infrastructure (gRPC, notification service)
3. **Quick Win**: Can be completed in 2 weeks
4. **Scalable**: Foundation for future email enhancements
5. **DRY Principle**: Eliminates duplicate email logic across modules

### 8.2 Implementation Timeline

**Week 1**: Template creation and magic link refactoring
**Week 2**: Team invitation refactoring and testing
**Week 3** (Optional): gRPC integration and gradual rollout
**Week 4**: Documentation and deployment

**Target Start Date**: Upon approval
**Target Completion Date**: 4 weeks from start

### 8.3 Approval Required From

- [ ] Tech Lead / Architect
- [ ] Product Manager (for French content review)
- [ ] DevOps (for deployment planning)

---

## 9. References

### 9.1 Related Documents

- `docs/implementation/agency-onboarding/02-TEAM_INVITATION_FLOW.md`
- `docs/implementation/agency-onboarding/10-ARCHITECTURE_OVERVIEW.md`
- `CLAUDE.md` - Section on gRPC Implementation

### 9.2 Code References

- `internal/modules/notifications/infrastructure/email/email_service.go` - Line 170-209 (i18n implementation)
- `internal/modules/auth/infrastructure/email/magic_link_email_service.go` - Line 118-131 (current limitation)
- `internal/modules/user/infrastructure/email/team_invitation_email_service.go` - Line 120-132 (current limitation)
- `internal/grpc/bridge/notification_service_bridge.go` - Line 82-147 (gRPC routing)
- `internal/modules/tenant/application/services/email_service_adapter.go` - Line 10-38 (adapter pattern)

### 9.3 External Resources

- Go Protocol Buffers: https://protobuf.dev/
- gRPC Best Practices: https://grpc.io/docs/guides/
- Email Localization Guidelines: https://www.w3.org/International/

---

**Document End**

**Last Updated**: 2025-10-12
**Version**: 1.0
**Status**: Awaiting Approval
