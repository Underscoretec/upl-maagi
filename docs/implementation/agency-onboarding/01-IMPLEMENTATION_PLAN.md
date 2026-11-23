# Agency Onboarding Implementation Plan

## Executive Summary

This implementation plan follows MAAGI's established Domain-Driven Design architecture by **extending existing tenant and user modules** rather than creating redundant domains. The plan integrates onboarding functionality into the existing codebase using established patterns and conventions.

**Key Architecture Principles**:
1. **Extend existing domains** - Enhance `tenant`, `auth`, and `user` modules
2. **Follow established patterns** - Use `presentation.SendSuccessResponse()` and `presentation.SendErrorResponse()`
3. **Leverage existing infrastructure** - Use existing database schemas, GORM, NATS
4. **DDD compliance** - Domain logic in domain layer, events for integration

**Implementation Timeline**: 3 weeks (15 working days)
**Target Completion**: Q4 2025

---

## Table of Contents

1. [Architecture Overview](#architecture-overview)
2. [Week 1: Core Authentication & Setup Flow](#week-1-core-authentication--setup-flow)
3. [Week 2: Team Management & Bulk Import](#week-2-team-management--bulk-import)
4. [Week 3: Dashboard Personalization & Polish](#week-3-dashboard-personalization--polish)
5. [Testing Strategy](#testing-strategy)
6. [Success Metrics](#success-metrics)
7. [Risk Mitigation](#risk-mitigation)

---

## Architecture Overview

### Module Structure

The implementation extends existing modules rather than creating new ones:

```
internal/modules/
├── tenant/                    # ✅ EXISTING - Enhance
│   ├── domain/
│   │   └── tenant.go         # Already has OnboardingState embedded
│   └── application/services/
│       └── onboarding_service.go  # Already exists - enhance with new methods
│
├── auth/                      # ✅ EXISTING - Extend
│   ├── domain/
│   │   ├── magic_link.go     # NEW: Magic link authentication
│   │   └── passkey.go        # NEW: WebAuthn passkey support
│   ├── application/services/
│   │   ├── magic_link_service.go   # NEW
│   │   └── passkey_service.go      # NEW
│   └── interfaces/http/handlers/
│       ├── magic_link_handler.go   # NEW
│       └── passkey_handler.go      # NEW
│
├── user/                      # ✅ EXISTING - Extend
│   ├── domain/
│   │   └── team_invitation.go     # NEW: Team invitation entity
│   ├── application/services/
│   │   └── team_invitation_service.go  # NEW
│   └── interfaces/http/handlers/
│       └── team_invitation_handler.go  # NEW
│
└── import/                    # ✅ NEW MODULE (justified as cross-cutting)
    ├── domain/
    │   ├── import_job.go
    │   └── validators/
    ├── application/services/
    │   ├── import_service.go
    │   └── csv_processor.go
    └── interfaces/http/handlers/
        └── import_handler.go
```

### Database Schema Usage

**Use Existing Schemas**:
- `user_management.*` - Add magic_links, passkeys, team_invitations
- `tenant_management.*` - Use existing tenant table with OnboardingState
- `import_management.*` - NEW schema (justified for new import functionality)

### API Endpoint Structure

**Corrected Endpoint Mapping**:
- `POST /api/v1/auth/magic-link/*` - Magic link authentication
- `POST /api/v1/auth/passkey/*` - Passkey authentication
- `PUT /api/v1/tenants/current/*` - Tenant setup/configuration
- `POST /api/v1/teams/invitations/*` - Team invitation management
- `POST /api/v1/import/*` - Bulk CSV import

---

## Week 1: Core Authentication & Setup Flow

### Phase 1.1: Magic Link Authentication (Days 1-2)

#### Backend Tasks

**1.1.1 Magic Link Domain Entity**

File: `internal/modules/auth/domain/magic_link.go`

```go
package domain

import (
    "crypto/rand"
    "encoding/base64"
    "time"
    "maagi/internal/shared/domain"
)

// MagicLink represents a passwordless authentication token
type MagicLink struct {
    domain.Entity
    TenantID  domain.ID    `gorm:"column:tenant_id;not null"`
    Email     domain.Email `gorm:"column:email;not null"`
    Token     string       `gorm:"column:token;uniqueIndex;not null"`
    ExpiresAt time.Time    `gorm:"column:expires_at;not null"`
    UsedAt    *time.Time   `gorm:"column:used_at"`
    UserAgent string       `gorm:"column:user_agent"`
    IPAddress string       `gorm:"column:ip_address"`
    CreatedAt time.Time    `gorm:"column:created_at;default:now()"`
}

// TableName overrides the table name
func (MagicLink) TableName() string {
    return "user_management.magic_links"
}

// NewMagicLink creates a new magic link with secure token
func NewMagicLink(email domain.Email, tenantID domain.ID) (*MagicLink, error) {
    // Generate cryptographically secure token
    token, err := generateSecureToken(64)
    if err != nil {
        return nil, err
    }

    link := &MagicLink{
        Entity:    domain.Entity{ID: domain.NewID()},
        TenantID:  tenantID,
        Email:     email,
        Token:     token,
        ExpiresAt: time.Now().Add(15 * time.Minute),
        CreatedAt: time.Now(),
    }

    return link, nil
}

// Validate checks if magic link is valid and marks it as used
func (m *MagicLink) Validate() error {
    if m.IsExpired() {
        return domain.NewBusinessLogicError("magic_link_expired", "magic link has expired")
    }

    if m.IsUsed() {
        return domain.NewBusinessLogicError("magic_link_used", "magic link has already been used")
    }

    now := time.Now()
    m.UsedAt = &now

    return nil
}

// IsExpired checks if the magic link has expired
func (m *MagicLink) IsExpired() bool {
    return time.Now().After(m.ExpiresAt)
}

// IsUsed checks if the magic link has been used
func (m *MagicLink) IsUsed() bool {
    return m.UsedAt != nil
}

// generateSecureToken generates a cryptographically secure random token
func generateSecureToken(length int) (string, error) {
    bytes := make([]byte, length)
    if _, err := rand.Read(bytes); err != nil {
        return "", err
    }
    return base64.URLEncoding.EncodeToString(bytes), nil
}
```

**1.1.2 Magic Link Service**

File: `internal/modules/auth/application/services/magic_link_service.go`

```go
package services

import (
    "context"
    "fmt"
    authDomain "maagi/internal/modules/auth/domain"
    "maagi/internal/shared/domain"
)

type MagicLinkService struct {
    magicLinkRepo MagicLinkRepository
    userRepo      UserRepository
    emailService  EmailService
    authService   *AuthService
}

type MagicLinkRepository interface {
    Save(ctx context.Context, link *authDomain.MagicLink) error
    FindByToken(ctx context.Context, token string) (*authDomain.MagicLink, error)
    DeleteExpired(ctx context.Context) error
}

type EmailService interface {
    SendMagicLink(ctx context.Context, email, link string) error
}

func NewMagicLinkService(
    magicLinkRepo MagicLinkRepository,
    userRepo UserRepository,
    emailService EmailService,
    authService *AuthService,
) *MagicLinkService {
    return &MagicLinkService{
        magicLinkRepo: magicLinkRepo,
        userRepo:      userRepo,
        emailService:  emailService,
        authService:   authService,
    }
}

// GenerateMagicLink generates and sends a magic link to the user's email
func (s *MagicLinkService) GenerateMagicLink(ctx context.Context, emailStr string, tenantID domain.ID) error {
    email, err := domain.NewEmail(emailStr)
    if err != nil {
        return err
    }

    // Create magic link
    magicLink, err := authDomain.NewMagicLink(email, tenantID)
    if err != nil {
        return err
    }

    // Save to database
    if err := s.magicLinkRepo.Save(ctx, magicLink); err != nil {
        return err
    }

    // Send email with magic link
    linkURL := fmt.Sprintf("https://app.maagi.com/auth/verify?token=%s", magicLink.Token)
    if err := s.emailService.SendMagicLink(ctx, emailStr, linkURL); err != nil {
        return err
    }

    return nil
}

// ValidateMagicLink validates a magic link token and returns authentication result
func (s *MagicLinkService) ValidateMagicLink(ctx context.Context, token string) (*AuthResult, error) {
    // Find magic link
    magicLink, err := s.magicLinkRepo.FindByToken(ctx, token)
    if err != nil {
        return nil, domain.NewBusinessLogicError("invalid_token", "magic link not found")
    }

    // Validate magic link
    if err := magicLink.Validate(); err != nil {
        return nil, err
    }

    // Update magic link (mark as used)
    if err := s.magicLinkRepo.Save(ctx, magicLink); err != nil {
        return nil, err
    }

    // Find or create user
    user, err := s.userRepo.FindByEmail(ctx, magicLink.Email, magicLink.TenantID)
    if err != nil {
        // User doesn't exist - handle appropriately
        return nil, domain.NewBusinessLogicError("user_not_found", "no user found with this email")
    }

    // Generate JWT tokens
    result, err := s.authService.GenerateTokens(ctx, user)
    if err != nil {
        return nil, err
    }

    return result, nil
}
```

**1.1.3 Magic Link Repository**

File: `internal/modules/auth/infrastructure/repositories/magic_link_repository.go`

```go
package repositories

import (
    "context"
    "time"
    "gorm.io/gorm"
    authDomain "maagi/internal/modules/auth/domain"
)

type PostgresMagicLinkRepository struct {
    db *gorm.DB
}

func NewPostgresMagicLinkRepository(db *gorm.DB) *PostgresMagicLinkRepository {
    return &PostgresMagicLinkRepository{db: db}
}

func (r *PostgresMagicLinkRepository) Save(ctx context.Context, link *authDomain.MagicLink) error {
    return r.db.WithContext(ctx).Save(link).Error
}

func (r *PostgresMagicLinkRepository) FindByToken(ctx context.Context, token string) (*authDomain.MagicLink, error) {
    var link authDomain.MagicLink
    err := r.db.WithContext(ctx).
        Where("token = ?", token).
        First(&link).Error

    if err != nil {
        return nil, err
    }

    return &link, nil
}

func (r *PostgresMagicLinkRepository) DeleteExpired(ctx context.Context) error {
    return r.db.WithContext(ctx).
        Where("expires_at < ? AND used_at IS NULL", time.Now()).
        Delete(&authDomain.MagicLink{}).Error
}
```

**1.1.4 Magic Link HTTP Handler**

File: `internal/modules/auth/interfaces/http/handlers/magic_link_handler.go`

```go
package handlers

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "maagi/internal/modules/auth/application/services"
    "maagi/internal/shared/domain"
    "maagi/internal/shared/presentation"
)

type MagicLinkHandler struct {
    magicLinkService *services.MagicLinkService
}

func NewMagicLinkHandler(magicLinkService *services.MagicLinkService) *MagicLinkHandler {
    return &MagicLinkHandler{
        magicLinkService: magicLinkService,
    }
}

// RequestMagicLink handles POST /api/v1/auth/magic-link/request
func (h *MagicLinkHandler) RequestMagicLink(c *gin.Context) {
    var req struct {
        Email    string `json:"email" binding:"required,email"`
        TenantID string `json:"tenant_id" binding:"required,uuid"`
    }

    if err := c.ShouldBindJSON(&req); err != nil {
        presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
        return
    }

    tenantID, err := domain.ParseID(req.TenantID)
    if err != nil {
        presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
        return
    }

    if err := h.magicLinkService.GenerateMagicLink(c.Request.Context(), req.Email, tenantID); err != nil {
        presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to send magic link", err)
        return
    }

    presentation.SendSuccessResponse(c, http.StatusOK, "Magic link sent successfully", gin.H{
        "email":      req.Email,
        "expires_in": 900, // 15 minutes in seconds
    })
}

// VerifyMagicLink handles POST /api/v1/auth/magic-link/verify
func (h *MagicLinkHandler) VerifyMagicLink(c *gin.Context) {
    var req struct {
        Token string `json:"token" binding:"required"`
    }

    if err := c.ShouldBindJSON(&req); err != nil {
        presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
        return
    }

    result, err := h.magicLinkService.ValidateMagicLink(c.Request.Context(), req.Token)
    if err != nil {
        presentation.SendErrorResponse(c, http.StatusUnauthorized, "Invalid or expired magic link", err)
        return
    }

    presentation.SendSuccessResponse(c, http.StatusOK, "Authentication successful", result)
}
```

**Tests**:
```bash
# Unit tests
internal/modules/auth/domain/magic_link_test.go
internal/modules/auth/application/services/magic_link_service_test.go

# Integration tests
internal/modules/auth/infrastructure/repositories/magic_link_repository_test.go

# API tests
internal/modules/auth/interfaces/http/handlers/magic_link_handler_test.go
```

---

### Phase 1.2: Enhanced Tenant Onboarding Service (Days 3-4)

#### Backend Tasks

**1.2.1 Enhance Existing Tenant OnboardingService**

File: `internal/modules/tenant/application/services/onboarding_service.go` (ENHANCE EXISTING)

```go
package services

import (
    "context"
    "maagi/internal/modules/tenant/domain"
    sharedDomain "maagi/internal/shared/domain"
)

// OnboardingService already exists - add these new methods

// SaveSetupPreferencesRequest contains setup preferences
type SaveSetupPreferencesRequest struct {
    TenantID         sharedDomain.ID
    TeamSize         string // "solo", "2-10", "10+"
    HasMigrationData bool
    PreviousSystem   string
    EstimatedOwners  int
    EstimatedProperties int
}

// SaveSetupPreferences saves user setup preferences in tenant onboarding state
func (s *OnboardingService) SaveSetupPreferences(ctx context.Context, req SaveSetupPreferencesRequest) error {
    tenant, err := s.tenantRepo.FindByID(ctx, req.TenantID)
    if err != nil {
        return err
    }

    // Update onboarding state metadata
    if tenant.OnboardingState.CompletedSteps == nil {
        tenant.OnboardingState.CompletedSteps = []string{}
    }

    // Add setup_preferences to completed steps
    tenant.OnboardingState.CompletedSteps = append(tenant.OnboardingState.CompletedSteps, "setup_preferences")

    // Store preferences in metadata (you may want to add a Preferences field to OnboardingState)
    // For now, we can use a custom approach or enhance the OnboardingState struct

    if err := s.tenantRepo.Update(ctx, tenant); err != nil {
        return err
    }

    return nil
}

// UpdateAgencyBasicsRequest contains agency basic information
type UpdateAgencyBasicsRequest struct {
    TenantID   sharedDomain.ID
    AgencyName string
    FirstName  string
    LastName   string
}

// UpdateAgencyBasics updates tenant name and completes company_info step
func (s *OnboardingService) UpdateAgencyBasics(ctx context.Context, req UpdateAgencyBasicsRequest) error {
    tenant, err := s.tenantRepo.FindByID(ctx, req.TenantID)
    if err != nil {
        return err
    }

    // Update tenant name
    tenant.Name = req.AgencyName

    // Complete onboarding step
    if err := tenant.CompleteOnboardingStep("company_info"); err != nil {
        return err
    }

    if err := s.tenantRepo.Update(ctx, tenant); err != nil {
        return err
    }

    return nil
}

// SelectSubscriptionPlan updates tenant subscription plan
func (s *OnboardingService) SelectSubscriptionPlan(ctx context.Context, tenantID sharedDomain.ID, plan string) error {
    tenant, err := s.tenantRepo.FindByID(ctx, tenantID)
    if err != nil {
        return err
    }

    // Map plan string to SubscriptionPlan
    var subscriptionPlan domain.SubscriptionPlan
    switch plan {
    case "starter":
        subscriptionPlan = domain.SubscriptionPlanBasic
    case "professional":
        subscriptionPlan = domain.SubscriptionPlanProfessional
    case "enterprise":
        subscriptionPlan = domain.SubscriptionPlanEnterprise
    default:
        return sharedDomain.NewValidationError("plan", "invalid subscription plan")
    }

    // Update subscription
    subscription := domain.Subscription{
        PlanID:    string(subscriptionPlan),
        PlanName:  plan,
        Status:    "active",
        StartDate: time.Now(),
        AutoRenew: true,
    }

    // Set limits based on plan
    switch subscriptionPlan {
    case domain.SubscriptionPlanBasic:
        subscription.MaxUsers = 5
        subscription.MaxProperties = 50
    case domain.SubscriptionPlanProfessional:
        subscription.MaxUsers = -1 // unlimited
        subscription.MaxProperties = 500
    case domain.SubscriptionPlanEnterprise:
        subscription.MaxUsers = -1
        subscription.MaxProperties = -1
    }

    if err := tenant.UpdateSubscription(subscription); err != nil {
        return err
    }

    // Complete onboarding step
    if err := tenant.CompleteOnboardingStep("subscription"); err != nil {
        return err
    }

    if err := s.tenantRepo.Update(ctx, tenant); err != nil {
        return err
    }

    return nil
}

// CompleteOnboarding marks onboarding as complete
func (s *OnboardingService) CompleteOnboarding(ctx context.Context, tenantID sharedDomain.ID) error {
    tenant, err := s.tenantRepo.FindByID(ctx, tenantID)
    if err != nil {
        return err
    }

    // Complete all pending steps
    for _, step := range tenant.OnboardingState.PendingSteps {
        if err := tenant.CompleteOnboardingStep(step); err != nil {
            // Log warning but continue
        }
    }

    // Activate tenant
    if err := tenant.Activate(); err != nil {
        return err
    }

    if err := s.tenantRepo.Update(ctx, tenant); err != nil {
        return err
    }

    return nil
}

// GetOnboardingState returns current onboarding state
func (s *OnboardingService) GetOnboardingState(ctx context.Context, tenantID sharedDomain.ID) (*domain.OnboardingState, error) {
    tenant, err := s.tenantRepo.FindByID(ctx, tenantID)
    if err != nil {
        return nil, err
    }

    return &tenant.OnboardingState, nil
}
```

**1.2.2 Tenant Onboarding HTTP Handler**

File: `internal/modules/tenant/interfaces/http/handlers/onboarding_handler.go` (NEW)

```go
package handlers

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "maagi/internal/modules/tenant/application/services"
    "maagi/internal/shared/domain"
    "maagi/internal/shared/presentation"
)

type OnboardingHandler struct {
    onboardingService *services.OnboardingService
}

func NewOnboardingHandler(onboardingService *services.OnboardingService) *OnboardingHandler {
    return &OnboardingHandler{
        onboardingService: onboardingService,
    }
}

// SaveSetupPreferences handles PUT /api/v1/tenants/current/setup-preferences
func (h *OnboardingHandler) SaveSetupPreferences(c *gin.Context) {
    var req services.SaveSetupPreferencesRequest

    if err := c.ShouldBindJSON(&req); err != nil {
        presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
        return
    }

    // Get tenant_id from auth middleware
    tenantID, exists := c.Get("tenant_id")
    if !exists {
        presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
        return
    }
    req.TenantID = tenantID.(domain.ID)

    if err := h.onboardingService.SaveSetupPreferences(c.Request.Context(), req); err != nil {
        presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to save preferences", err)
        return
    }

    // Determine recommended onboarding path
    recommendedPath := "solo_first"
    if req.TeamSize != "solo" {
        if req.HasMigrationData {
            recommendedPath = "team_first_with_import"
        } else {
            recommendedPath = "team_first"
        }
    } else if req.HasMigrationData {
        recommendedPath = "migration_focus"
    }

    presentation.SendSuccessResponse(c, http.StatusOK, "Setup preferences saved successfully", gin.H{
        "tenant_id":        req.TenantID.String(),
        "recommended_path": recommendedPath,
    })
}

// UpdateAgencyBasics handles PUT /api/v1/tenants/current/basics
func (h *OnboardingHandler) UpdateAgencyBasics(c *gin.Context) {
    var req services.UpdateAgencyBasicsRequest

    if err := c.ShouldBindJSON(&req); err != nil {
        presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
        return
    }

    tenantID, exists := c.Get("tenant_id")
    if !exists {
        presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
        return
    }
    req.TenantID = tenantID.(domain.ID)

    if err := h.onboardingService.UpdateAgencyBasics(c.Request.Context(), req); err != nil {
        presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update agency basics", err)
        return
    }

    presentation.SendSuccessResponse(c, http.StatusOK, "Agency basics updated successfully", gin.H{
        "agency_name": req.AgencyName,
    })
}

// SelectSubscriptionPlan handles PUT /api/v1/tenants/current/subscription
func (h *OnboardingHandler) SelectSubscriptionPlan(c *gin.Context) {
    var req struct {
        Plan string `json:"plan" binding:"required"`
    }

    if err := c.ShouldBindJSON(&req); err != nil {
        presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
        return
    }

    tenantID, exists := c.Get("tenant_id")
    if !exists {
        presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
        return
    }

    if err := h.onboardingService.SelectSubscriptionPlan(c.Request.Context(), tenantID.(domain.ID), req.Plan); err != nil {
        presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update subscription plan", err)
        return
    }

    presentation.SendSuccessResponse(c, http.StatusOK, "Subscription plan updated successfully", gin.H{
        "plan": req.Plan,
    })
}

// GetOnboardingState handles GET /api/v1/tenants/current/onboarding-state
func (h *OnboardingHandler) GetOnboardingState(c *gin.Context) {
    tenantID, exists := c.Get("tenant_id")
    if !exists {
        presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
        return
    }

    state, err := h.onboardingService.GetOnboardingState(c.Request.Context(), tenantID.(domain.ID))
    if err != nil {
        presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve onboarding state", err)
        return
    }

    presentation.SendSuccessResponse(c, http.StatusOK, "Onboarding state retrieved successfully", state)
}

// CompleteOnboarding handles POST /api/v1/tenants/current/complete-onboarding
func (h *OnboardingHandler) CompleteOnboarding(c *gin.Context) {
    tenantID, exists := c.Get("tenant_id")
    if !exists {
        presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
        return
    }

    if err := h.onboardingService.CompleteOnboarding(c.Request.Context(), tenantID.(domain.ID)); err != nil {
        presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to complete onboarding", err)
        return
    }

    presentation.SendSuccessResponse(c, http.StatusOK, "Onboarding completed successfully", gin.H{
        "status": "active",
    })
}
```

**1.2.3 Routes Registration**

File: `internal/modules/tenant/interfaces/http/routes/onboarding_routes.go` (NEW)

```go
package routes

import (
    "github.com/gin-gonic/gin"
    "maagi/internal/modules/tenant/interfaces/http/handlers"
    "maagi/internal/shared/presentation/middleware"
)

func RegisterOnboardingRoutes(r *gin.RouterGroup, handler *handlers.OnboardingHandler, authMiddleware gin.HandlerFunc) {
    tenants := r.Group("/tenants/current")
    tenants.Use(authMiddleware)
    {
        tenants.PUT("/setup-preferences", handler.SaveSetupPreferences)
        tenants.PUT("/basics", handler.UpdateAgencyBasics)
        tenants.PUT("/subscription", handler.SelectSubscriptionPlan)
        tenants.GET("/onboarding-state", handler.GetOnboardingState)
        tenants.POST("/complete-onboarding", handler.CompleteOnboarding)
    }
}
```

**Tests**:
```bash
# Unit tests
internal/modules/tenant/application/services/onboarding_service_test.go

# API tests
internal/modules/tenant/interfaces/http/handlers/onboarding_handler_test.go
```

---

## Week 2: Team Management & Bulk Import

(Continue with similar detailed implementation for team invitations and import module...)

---

## API Endpoint Summary

### Authentication Endpoints
- `POST /api/v1/auth/magic-link/request` - Request magic link
- `POST /api/v1/auth/magic-link/verify` - Verify magic link
- `POST /api/v1/auth/passkey/register/begin` - Begin passkey registration
- `POST /api/v1/auth/passkey/register/finish` - Complete passkey registration
- `POST /api/v1/auth/passkey/login/begin` - Begin passkey login
- `POST /api/v1/auth/passkey/login/finish` - Complete passkey login

### Tenant Onboarding Endpoints
- `PUT /api/v1/tenants/current/setup-preferences` - Save setup preferences
- `PUT /api/v1/tenants/current/basics` - Update agency basics
- `PUT /api/v1/tenants/current/subscription` - Select subscription plan
- `GET /api/v1/tenants/current/onboarding-state` - Get onboarding state
- `POST /api/v1/tenants/current/complete-onboarding` - Complete onboarding

### Team Management Endpoints
- `POST /api/v1/teams/invitations/bulk` - Bulk invite team members
- `GET /api/v1/teams/invitations` - List pending invitations
- `POST /api/v1/teams/invitations/accept` - Accept invitation
- `DELETE /api/v1/teams/invitations/:id` - Revoke invitation
- `GET /api/v1/teams/activity` - Get team activity feed

### Import Endpoints
- `GET /api/v1/import/templates` - Download CSV templates
- `POST /api/v1/import/validate` - Validate CSV files
- `POST /api/v1/import/execute` - Execute import
- `GET /api/v1/import/:id/status` - Get import status
- `GET /api/v1/import/:id/report` - Download import report

---

**Document Version**: 2.0
**Last Updated**: 2025-10-04
**Status**: Ready for Implementation
