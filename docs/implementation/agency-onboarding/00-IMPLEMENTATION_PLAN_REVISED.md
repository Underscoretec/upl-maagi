# Agency Onboarding Implementation Plan (REVISED)

## Executive Summary

This **revised** implementation plan corrects the architectural approach to align with MAAGI's existing domain structure and API conventions. The plan integrates onboarding functionality into existing **tenant** and **user** modules rather than creating a new onboarding domain.

**Key Corrections**:
1. **No separate onboarding domain** - Use existing `Tenant.OnboardingState` and `User` domain
2. **Follow established API response pattern** - Use `presentation.SendSuccessResponse()` and `presentation.SendErrorResponse()`
3. **Extend existing services** - Enhance tenant and user services rather than creating redundant modules

**Implementation Timeline**: 3 weeks (15 working days)
**Target Completion**: Q4 2025

---

## Table of Contents

1. [Architectural Corrections](#architectural-corrections)
2. [Week 1: Enhanced Authentication & Setup Flow](#week-1-enhanced-authentication--setup-flow)
3. [Week 2: Team Management & Bulk Import](#week-2-team-management--bulk-import)
4. [Week 3: Dashboard Personalization & Polish](#week-3-dashboard-personalization--polish)
5. [Testing Strategy](#testing-strategy)
6. [API Response Standards](#api-response-standards)

---

## Architectural Corrections

### What Changed from Original Plan

#### ❌ INCORRECT (Original Plan)
```
internal/modules/
├── onboarding/          # ❌ NEW separate domain (WRONG!)
│   ├── domain/
│   │   ├── setup_preferences.go
│   │   ├── onboarding_state.go
│   │   └── magic_link.go
│   └── application/
```

#### ✅ CORRECT (Revised Plan)
```
internal/modules/
├── tenant/              # ✅ EXISTING domain (extend this)
│   ├── domain/
│   │   └── tenant.go    # Already has OnboardingState!
│   └── application/
│       └── services/
│           └── onboarding_service.go  # Already exists!
│
├── auth/                # ✅ EXISTING domain (extend this)
│   ├── domain/
│   │   ├── magic_link.go      # NEW: Add magic link entity
│   │   └── passkey.go         # NEW: Add passkey entity
│   └── application/
│       └── services/
│           ├── magic_link_service.go   # NEW
│           └── passkey_service.go      # NEW
│
└── user/                # ✅ EXISTING domain (extend this)
    ├── domain/
    │   └── team_invitation.go    # NEW: Add team invitation entity
    └── application/
        └── services/
            └── team_service.go   # NEW: Team invitation service
```

### Database Schema Corrections

#### ❌ INCORRECT (Original Plan)
```sql
CREATE SCHEMA onboarding_management;  -- ❌ New schema (WRONG!)
```

#### ✅ CORRECT (Revised Plan)
```sql
-- Use existing schemas and add new tables
-- auth schema: magic_links, passkeys
-- user_management schema: team_invitations
-- import_management schema: import_jobs (OK - this is new functionality)
```

---

## Week 1: Enhanced Authentication & Setup Flow

### Phase 1.1: Magic Link Authentication (Days 1-2)

#### Backend Tasks

**1.1.1 Magic Link Domain Entity**
- [ ] **File**: `internal/modules/auth/domain/magic_link.go`
  ```go
  package domain

  type MagicLink struct {
      domain.Entity
      TenantID   domain.ID
      Email      domain.Email
      Token      string
      ExpiresAt  time.Time
      UsedAt     *time.Time
      UserAgent  string
      IPAddress  string
  }

  func NewMagicLink(email domain.Email, tenantID domain.ID) (*MagicLink, error) {
      // Generate secure token
      // Set 15-minute expiration
      // Emit MagicLinkGeneratedEvent
  }

  func (m *MagicLink) Validate() error {
      // Check expiration
      // Check if already used
      // Mark as used
  }
  ```

**1.1.2 Magic Link Service**
- [ ] **File**: `internal/modules/auth/application/services/magic_link_service.go`
  ```go
  package services

  type MagicLinkService struct {
      magicLinkRepo repositories.MagicLinkRepository
      emailService  EmailService
      authService   AuthService
  }

  func (s *MagicLinkService) GenerateMagicLink(ctx context.Context, email string) error
  func (s *MagicLinkService) ValidateMagicLink(ctx context.Context, token string) (*AuthResult, error)
  func (s *MagicLinkService) ResendMagicLink(ctx context.Context, email string) error
  ```

**1.1.3 Magic Link Repository**
- [ ] **File**: `internal/modules/auth/infrastructure/repositories/magic_link_repository.go`
  ```go
  package repositories

  type PostgresMagicLinkRepository struct {
      db *gorm.DB
  }

  func (r *PostgresMagicLinkRepository) Save(ctx context.Context, link *domain.MagicLink) error
  func (r *PostgresMagicLinkRepository) FindByToken(ctx context.Context, token string) (*domain.MagicLink, error)
  func (r *PostgresMagicLinkRepository) DeleteExpired(ctx context.Context) error
  ```

**1.1.4 Magic Link HTTP Handler**
- [ ] **File**: `internal/modules/auth/interfaces/http/handlers/magic_link_handler.go`
  ```go
  package handlers

  import (
      "maagi/internal/shared/presentation"
  )

  type MagicLinkHandler struct {
      magicLinkService *services.MagicLinkService
  }

  func (h *MagicLinkHandler) RequestMagicLink(c *gin.Context) {
      var req struct {
          Email string `json:"email" binding:"required,email"`
      }

      if err := c.ShouldBindJSON(&req); err != nil {
          presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request", err)
          return
      }

      if err := h.magicLinkService.GenerateMagicLink(c.Request.Context(), req.Email); err != nil {
          presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to send magic link", err)
          return
      }

      // ✅ CORRECT response format
      presentation.SendSuccessResponse(c, http.StatusOK, "Magic link sent successfully", gin.H{
          "email": req.Email,
          "expires_in": 900, // 15 minutes
      })
  }

  func (h *MagicLinkHandler) VerifyMagicLink(c *gin.Context) {
      var req struct {
          Token string `json:"token" binding:"required"`
      }

      if err := c.ShouldBindJSON(&req); err != nil {
          presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request", err)
          return
      }

      result, err := h.magicLinkService.ValidateMagicLink(c.Request.Context(), req.Token)
      if err != nil {
          presentation.SendErrorResponse(c, http.StatusUnauthorized, "Invalid or expired token", err)
          return
      }

      // ✅ CORRECT response format (matches auth_handler.go pattern)
      presentation.SendSuccessResponse(c, http.StatusOK, "Authentication successful", result)
  }
  ```

**Tests**:
- Unit tests for magic link domain validation
- Integration tests for magic link repository
- API tests for handler endpoints

---

### Phase 1.2: Enhanced Tenant Onboarding (Days 3-4)

#### Backend Tasks

**1.2.1 Extend Existing Tenant OnboardingService**
- [ ] **File**: `internal/modules/tenant/application/services/onboarding_service.go` (ENHANCE EXISTING)
  ```go
  package services

  // Add new methods to EXISTING OnboardingService

  func (s *OnboardingService) SaveSetupPreferences(ctx context.Context, req SaveSetupPreferencesRequest) error {
      // Update tenant.OnboardingState with preferences
      // team_size, has_migration_data, previous_system
      // Store in OnboardingState.CompletedSteps metadata
  }

  func (s *OnboardingService) GetOnboardingState(ctx context.Context, tenantID domain.ID) (*OnboardingStateResponse, error) {
      // Return tenant.OnboardingState
  }

  func (s *OnboardingService) UpdateAgencyBasics(ctx context.Context, req UpdateAgencyBasicsRequest) error {
      // Update tenant.Name (agency_name)
      // Update tenant.CompanyInfo
      // Complete onboarding step: "company_info"
  }

  func (s *OnboardingService) SelectSubscriptionPlan(ctx context.Context, tenantID domain.ID, plan string) error {
      // Update tenant.Subscription
      // Use tenant.UpdateSubscription() domain method
  }

  func (s *OnboardingService) CompleteOnboarding(ctx context.Context, tenantID domain.ID) error {
      // Call tenant.CompleteOnboardingStep("completed")
      // Set tenant.Status = TenantStatusActive
  }
  ```

**1.2.2 Onboarding HTTP Handler**
- [ ] **File**: `internal/modules/tenant/interfaces/http/handlers/onboarding_handler.go` (NEW)
  ```go
  package handlers

  import (
      "maagi/internal/shared/presentation"
  )

  type OnboardingHandler struct {
      onboardingService *services.OnboardingService
  }

  func (h *OnboardingHandler) SaveSetupPreferences(c *gin.Context) {
      var req services.SaveSetupPreferencesRequest

      if err := c.ShouldBindJSON(&req); err != nil {
          presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request", err)
          return
      }

      // Get tenant_id from auth middleware context
      tenantID, _ := c.Get("tenant_id")
      req.TenantID = tenantID.(domain.ID)

      if err := h.onboardingService.SaveSetupPreferences(c.Request.Context(), req); err != nil {
          presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to save preferences", err)
          return
      }

      // ✅ CORRECT response format
      presentation.SendSuccessResponse(c, http.StatusOK, "Preferences saved successfully", gin.H{
          "tenant_id": req.TenantID.String(),
          "recommended_path": determineOnboardingPath(req),
      })
  }

  func (h *OnboardingHandler) GetOnboardingState(c *gin.Context) {
      tenantID, _ := c.Get("tenant_id")

      state, err := h.onboardingService.GetOnboardingState(c.Request.Context(), tenantID.(domain.ID))
      if err != nil {
          presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve onboarding state", err)
          return
      }

      // ✅ CORRECT response format
      presentation.SendSuccessResponse(c, http.StatusOK, "Onboarding state retrieved", state)
  }
  ```

**1.2.3 Database Migration**
- [ ] **File**: `internal/infrastructure/database/migrations/20251005000001_auth_enhancements.sql`
  ```sql
  -- Magic links table (in existing auth schema or user_management schema)
  CREATE TABLE IF NOT EXISTS user_management.magic_links (
      id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
      tenant_id UUID NOT NULL,
      email VARCHAR(255) NOT NULL,
      token VARCHAR(512) UNIQUE NOT NULL,
      expires_at TIMESTAMP NOT NULL,
      used_at TIMESTAMP,
      user_agent TEXT,
      ip_address INET,
      created_at TIMESTAMP DEFAULT NOW(),
      updated_at TIMESTAMP DEFAULT NOW()
  );

  CREATE INDEX idx_magic_link_token ON user_management.magic_links(token);
  CREATE INDEX idx_magic_link_email ON user_management.magic_links(email);
  CREATE INDEX idx_magic_link_expires ON user_management.magic_links(expires_at) WHERE used_at IS NULL;

  -- Passkeys table (WebAuthn)
  CREATE TABLE IF NOT EXISTS user_management.passkeys (
      id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
      user_id UUID NOT NULL REFERENCES user_management.users(id) ON DELETE CASCADE,
      credential_id TEXT UNIQUE NOT NULL,
      public_key TEXT NOT NULL,
      counter BIGINT DEFAULT 0,
      device_name VARCHAR(255),
      device_type VARCHAR(100),
      created_at TIMESTAMP DEFAULT NOW(),
      last_used_at TIMESTAMP,
      revoked_at TIMESTAMP
  );

  CREATE INDEX idx_passkey_user ON user_management.passkeys(user_id);
  CREATE INDEX idx_passkey_credential ON user_management.passkeys(credential_id);
  ```

**Tests**:
- Unit tests for onboarding service methods
- Integration tests for tenant onboarding state updates
- API tests for onboarding endpoints

---

### Phase 1.3: Frontend Setup Wizard (Days 4-5)

#### Frontend Tasks

**1.3.1 Onboarding Composable**
- [ ] **File**: `frontend/maagi-ui/src/composables/useOnboarding.ts`
  ```typescript
  import { ref } from 'vue'
  import { onboardingService } from '@/services/onboarding.service'

  export function useOnboarding() {
      const currentStep = ref('welcome')
      const preferences = ref({})
      const onboardingState = ref(null)

      const savePreferences = async (prefs: any) => {
          const response = await onboardingService.saveSetupPreferences(prefs)
          // response.data contains the preferences
          preferences.value = response.data
      }

      const getOnboardingState = async () => {
          const response = await onboardingService.getOnboardingState()
          // response.data contains the onboarding state
          onboardingState.value = response.data
      }

      return {
          currentStep,
          preferences,
          onboardingState,
          savePreferences,
          getOnboardingState
      }
  }
  ```

**1.3.2 Onboarding Service**
- [ ] **File**: `frontend/maagi-ui/src/services/onboarding.service.ts`
  ```typescript
  import api from './api'

  export const onboardingService = {
      async saveSetupPreferences(preferences: any) {
          // API returns: { success: true, message: "...", data: {...} }
          const response = await api.post('/api/v1/onboarding/preferences', preferences)
          return response.data
      },

      async getOnboardingState() {
          const response = await api.get('/api/v1/onboarding/state')
          return response.data
      },

      async updateAgencyBasics(basics: any) {
          const response = await api.put('/api/v1/tenants/current/basics', basics)
          return response.data
      }
  }
  ```

---

## Week 2: Team Management & Bulk Import

### Phase 2.1: Team Invitation System (Days 6-7)

#### Backend Tasks

**2.1.1 Team Invitation Domain Entity**
- [ ] **File**: `internal/modules/user/domain/team_invitation.go` (NEW)
  ```go
  package domain

  type InvitationStatus string

  const (
      InvitationStatusPending  InvitationStatus = "pending"
      InvitationStatusAccepted InvitationStatus = "accepted"
      InvitationStatusExpired  InvitationStatus = "expired"
      InvitationStatusRevoked  InvitationStatus = "revoked"
  )

  type TeamInvitation struct {
      domain.AggregateRoot
      TenantID      domain.ID
      Email         domain.Email
      RoleID        domain.ID
      InviterID     domain.ID
      Token         string
      Status        InvitationStatus
      FirstName     string
      CustomMessage string
      ExpiresAt     time.Time
      AcceptedAt    *time.Time
  }

  func NewTeamInvitation(email domain.Email, roleID, inviterID, tenantID domain.ID) (*TeamInvitation, error)
  func (i *TeamInvitation) Accept() error
  func (i *TeamInvitation) Revoke() error
  func (i *TeamInvitation) IsExpired() bool
  ```

**2.1.2 Team Invitation Service**
- [ ] **File**: `internal/modules/user/application/services/team_invitation_service.go` (NEW)
  ```go
  package services

  type TeamInvitationService struct {
      invitationRepo repositories.TeamInvitationRepository
      userService    UserService
      roleRepo       repositories.RoleRepository
      emailService   EmailService
  }

  func (s *TeamInvitationService) BulkInviteTeamMembers(ctx context.Context, req BulkInviteRequest) (*BulkInviteResponse, error)
  func (s *TeamInvitationService) AcceptInvitation(ctx context.Context, token string, password string) (*User, error)
  func (s *TeamInvitationService) RevokeInvitation(ctx context.Context, invitationID domain.ID) error
  func (s *TeamInvitationService) ListPendingInvitations(ctx context.Context, tenantID domain.ID) ([]*TeamInvitation, error)
  ```

**2.1.3 Team Invitation Handler**
- [ ] **File**: `internal/modules/user/interfaces/http/handlers/team_invitation_handler.go` (NEW)
  ```go
  package handlers

  import (
      "maagi/internal/shared/presentation"
  )

  type TeamInvitationHandler struct {
      teamService *services.TeamInvitationService
  }

  func (h *TeamInvitationHandler) BulkInvite(c *gin.Context) {
      var req services.BulkInviteRequest

      if err := c.ShouldBindJSON(&req); err != nil {
          presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request", err)
          return
      }

      tenantID, _ := c.Get("tenant_id")
      userID, _ := c.Get("user_id")
      req.TenantID = tenantID.(domain.ID)
      req.InviterID = userID.(domain.ID)

      result, err := h.teamService.BulkInviteTeamMembers(c.Request.Context(), req)
      if err != nil {
          presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to send invitations", err)
          return
      }

      // ✅ CORRECT response format (consistent with role_handler.go)
      presentation.SendSuccessResponse(c, http.StatusOK, "Team invitations sent successfully", gin.H{
          "invitations_sent": result.InvitationsSent,
          "pending_invitations": result.Invitations,
      })
  }

  func (h *TeamInvitationHandler) AcceptInvitation(c *gin.Context) {
      var req struct {
          Token    string `json:"token" binding:"required"`
          Password string `json:"password" binding:"required"`
      }

      if err := c.ShouldBindJSON(&req); err != nil {
          presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request", err)
          return
      }

      user, err := h.teamService.AcceptInvitation(c.Request.Context(), req.Token, req.Password)
      if err != nil {
          presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to accept invitation", err)
          return
      }

      // ✅ CORRECT response format
      presentation.SendSuccessResponse(c, http.StatusOK, "Invitation accepted successfully", gin.H{
          "user_id": user.ID.String(),
          "email": user.Email.String(),
          "roles": user.GetRoleNames(),
      })
  }
  ```

**2.1.4 Database Migration**
- [ ] **File**: `internal/infrastructure/database/migrations/20251005000002_team_invitations.sql`
  ```sql
  CREATE TABLE user_management.team_invitations (
      id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
      tenant_id UUID NOT NULL,
      email VARCHAR(255) NOT NULL,
      role_id UUID REFERENCES user_management.roles(id) ON DELETE SET NULL,
      inviter_id UUID NOT NULL REFERENCES user_management.users(id) ON DELETE CASCADE,
      token VARCHAR(512) UNIQUE NOT NULL,
      status VARCHAR(50) NOT NULL DEFAULT 'pending',
      first_name VARCHAR(100),
      custom_message TEXT,
      expires_at TIMESTAMP NOT NULL,
      accepted_at TIMESTAMP,
      created_at TIMESTAMP DEFAULT NOW(),
      updated_at TIMESTAMP DEFAULT NOW(),

      CHECK (status IN ('pending', 'accepted', 'expired', 'revoked'))
  );

  CREATE INDEX idx_team_invitation_token ON user_management.team_invitations(token);
  CREATE INDEX idx_team_invitation_email ON user_management.team_invitations(email);
  CREATE INDEX idx_team_invitation_tenant ON user_management.team_invitations(tenant_id);
  CREATE INDEX idx_team_invitation_status ON user_management.team_invitations(status);
  ```

---

### Phase 2.2: Bulk CSV Import (Days 8-10)

#### Backend Tasks

**2.2.1 Import Module (NEW - This is genuinely new functionality)**
- [ ] **Directory**: `internal/modules/import/` (NEW MODULE - justified as it's cross-cutting)
  ```
  internal/modules/import/
  ├── domain/
  │   ├── import_job.go
  │   ├── validators/
  │   │   ├── owner_validator.go
  │   │   ├── property_validator.go
  │   │   └── lease_validator.go
  │   └── events.go
  ├── application/
  │   └── services/
  │       ├── import_service.go
  │       └── csv_processor.go
  ├── infrastructure/
  │   ├── repositories/
  │   │   └── import_job_repository.go
  │   └── workers/
  │       └── import_worker.go
  └── interfaces/
      └── http/
          └── handlers/
              └── import_handler.go
  ```

**Note**: Import module is acceptable as NEW because:
- It's genuinely new cross-cutting functionality
- It doesn't duplicate tenant/user concerns
- It operates on multiple aggregates (owners, properties, leases, tenants)

**2.2.2 Import Handler with Correct Response Format**
- [ ] **File**: `internal/modules/import/interfaces/http/handlers/import_handler.go`
  ```go
  package handlers

  import (
      "maagi/internal/shared/presentation"
  )

  type ImportHandler struct {
      importService *services.ImportService
  }

  func (h *ImportHandler) ValidateCSV(c *gin.Context) {
      // ... file upload logic ...

      result, err := h.importService.ValidateCSVFiles(c.Request.Context(), files)
      if err != nil {
          presentation.SendErrorResponse(c, http.StatusBadRequest, "Validation failed", err)
          return
      }

      // ✅ CORRECT response format
      presentation.SendSuccessResponse(c, http.StatusOK, "CSV validation completed", gin.H{
          "validation_id": result.ValidationID,
          "summary": result.Summary,
          "issues": result.Issues,
          "can_import": result.CanImport,
      })
  }

  func (h *ImportHandler) ExecuteImport(c *gin.Context) {
      var req struct {
          ValidationID string `json:"validation_id" binding:"required"`
      }

      if err := c.ShouldBindJSON(&req); err != nil {
          presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request", err)
          return
      }

      result, err := h.importService.ExecuteImport(c.Request.Context(), req.ValidationID)
      if err != nil {
          presentation.SendErrorResponse(c, http.StatusInternalServerError, "Import failed", err)
          return
      }

      // ✅ CORRECT response format
      presentation.SendSuccessResponse(c, http.StatusAccepted, "Import started successfully", gin.H{
          "import_id": result.ImportID,
          "status": "processing",
      })
  }
  ```

---

## API Response Standards

### Established Pattern (from codebase)

#### Success Response Format
```go
// ✅ ALWAYS use this pattern
presentation.SendSuccessResponse(c, statusCode, message, data)

// Example
presentation.SendSuccessResponse(c, http.StatusOK, "Login successful", result)
```

**Resulting JSON**:
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user_id": "...",
    "token": "..."
  }
}
```

#### Error Response Format
```go
// ✅ ALWAYS use this pattern
presentation.SendErrorResponse(c, statusCode, message, err)

// Example
presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid email format", err)
```

**Resulting JSON**:
```json
{
  "error": "Bad Request",
  "message": "Invalid email format",
  "details": "detailed error message"
}
```

#### ❌ NEVER Use These Patterns
```go
// ❌ WRONG - Don't create custom response structs
c.JSON(http.StatusOK, gin.H{
    "success": true,
    "user": user,
    "token": token,
})

// ❌ WRONG - Don't bypass presentation helpers
c.JSON(http.StatusOK, CustomResponse{...})
```

---

## Testing Strategy

### Unit Testing (80% of tests)

**Backend**:
```go
// Test domain methods
func TestMagicLink_Validate(t *testing.T) {
    link := domain.NewMagicLink(email, tenantID)
    err := link.Validate()
    assert.NoError(t, err)
    assert.True(t, link.IsUsed())
}

// Test service methods with mocks
func TestTeamInvitationService_BulkInvite(t *testing.T) {
    mockRepo := new(mocks.TeamInvitationRepository)
    service := services.NewTeamInvitationService(mockRepo, ...)

    result, err := service.BulkInviteTeamMembers(ctx, req)
    assert.NoError(t, err)
    assert.Equal(t, 3, result.InvitationsSent)
}
```

**Frontend**:
```typescript
// Test composables
it('should save preferences', async () => {
    const { savePreferences } = useOnboarding()
    await savePreferences({ teamSize: '2-10' })
    expect(preferences.value.teamSize).toBe('2-10')
})
```

### Integration Testing (15% of tests)

```go
func TestMagicLinkAPI_Integration(t *testing.T) {
    server := setupTestServer(t)

    // Request magic link
    resp := server.Post("/api/v1/auth/magic-link/request", payload)
    assert.Equal(t, http.StatusOK, resp.StatusCode)

    var result presentation.SuccessResponse
    json.Unmarshal(resp.Body, &result)
    assert.True(t, result.Success)
    assert.Equal(t, "Magic link sent successfully", result.Message)
}
```

### End-to-End Testing (5% of tests)

```typescript
test('complete team-first onboarding', async ({ page }) => {
    await page.goto('/signup')
    await page.click('text=I run a property agency')

    // Magic link flow
    await page.fill('input[type="email"]', 'test@acme.com')
    await page.click('text=Continue with Email')

    // ... complete flow ...

    await expect(page).toHaveURL('/dashboard')
    await expect(page.locator('.onboarding-card')).toContainText('Build your team')
})
```

---

## Summary of Key Changes

### What We're NOT Creating
- ❌ Separate `onboarding` module
- ❌ New `onboarding_management` database schema
- ❌ Duplicate onboarding state tracking
- ❌ Custom API response formats

### What We ARE Creating
- ✅ Magic link & passkey entities in `auth` module
- ✅ Team invitation entity in `user` module
- ✅ Import module (justified as cross-cutting functionality)
- ✅ Enhanced methods on existing `OnboardingService`
- ✅ Standardized API responses using `presentation` helpers

### Architecture Principles Followed
1. **Extend existing domains** rather than create new ones
2. **Use established patterns** from auth and user modules
3. **Follow DDD principles** - domain logic in domain layer
4. **Consistent API responses** using presentation helpers
5. **Leverage existing infrastructure** - GORM, NATS, etc.

---

**Document Version**: 2.0 (REVISED)
**Last Updated**: 2025-10-04
**Status**: Ready for Review
**Changes**: Corrected domain structure and API response patterns
