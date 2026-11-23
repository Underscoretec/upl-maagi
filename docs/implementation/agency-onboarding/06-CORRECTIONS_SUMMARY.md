# Agency Onboarding Implementation - Corrections Summary

## Overview

This document summarizes all corrections made to align the implementation plan with MAAGI's existing architecture and API conventions.

---

## Key Corrections

### 1. ✅ Module Structure - Use Existing Domains

**BEFORE (Incorrect)**:
```
internal/modules/
└── onboarding/              # ❌ NEW separate domain
    ├── domain/
    │   ├── setup_preferences.go
    │   ├── onboarding_state.go
    │   └── magic_link.go
```

**AFTER (Correct)**:
```
internal/modules/
├── tenant/                  # ✅ EXISTING - Enhance
│   ├── domain/tenant.go    # Already has OnboardingState!
│   └── application/services/onboarding_service.go  # Already exists!
│
├── auth/                    # ✅ EXISTING - Extend
│   ├── domain/magic_link.go     # NEW
│   └── application/services/magic_link_service.go  # NEW
│
└── user/                    # ✅ EXISTING - Extend
    ├── domain/team_invitation.go     # NEW
    └── application/services/team_invitation_service.go  # NEW
```

---

### 2. ✅ API Response Format - Use Presentation Helpers

**BEFORE (Incorrect)**:
```go
// ❌ Custom response format
c.JSON(http.StatusOK, gin.H{
    "success": true,
    "user": user,
    "token": token,
})
```

**AFTER (Correct)**:
```go
// ✅ Use presentation helpers
presentation.SendSuccessResponse(c, http.StatusOK, "Login successful", gin.H{
    "user": user,
    "token": token,
})

// Results in:
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user": {...},
    "token": "..."
  }
}
```

---

### 3. ✅ API Endpoints - Correct Routing

**BEFORE (Incorrect)**:
```
❌ POST /api/v1/onboarding/preferences
❌ POST /api/v1/onboarding/dashboard
❌ GET  /api/v1/onboarding/state
```

**AFTER (Correct)**:
```
✅ POST /api/v1/auth/magic-link/*
✅ PUT  /api/v1/tenants/current/*
✅ POST /api/v1/teams/invitations/*
✅ POST /api/v1/import/*
```

**Complete Endpoint Mapping**:

| Feature | Endpoint | Module |
|---------|----------|--------|
| Magic Link Auth | `POST /api/v1/auth/magic-link/request` | auth |
| Magic Link Verify | `POST /api/v1/auth/magic-link/verify` | auth |
| Passkey Register | `POST /api/v1/auth/passkey/register/*` | auth |
| Passkey Login | `POST /api/v1/auth/passkey/login/*` | auth |
| Setup Preferences | `PUT /api/v1/tenants/current/setup-preferences` | tenant |
| Agency Basics | `PUT /api/v1/tenants/current/basics` | tenant |
| Subscription Plan | `PUT /api/v1/tenants/current/subscription` | tenant |
| Onboarding State | `GET /api/v1/tenants/current/onboarding-state` | tenant |
| Complete Onboarding | `POST /api/v1/tenants/current/complete-onboarding` | tenant |
| Team Invitations | `POST /api/v1/teams/invitations/bulk` | user |
| Accept Invitation | `POST /api/v1/teams/invitations/accept` | user |
| List Invitations | `GET /api/v1/teams/invitations` | user |
| Team Activity | `GET /api/v1/teams/activity` | user |
| CSV Templates | `GET /api/v1/import/templates` | import |
| Validate CSV | `POST /api/v1/import/validate` | import |
| Execute Import | `POST /api/v1/import/execute` | import |
| Import Status | `GET /api/v1/import/:id/status` | import |

---

### 4. ✅ Database Schema - Use Existing Schemas

**BEFORE (Incorrect)**:
```sql
❌ CREATE SCHEMA onboarding_management;

CREATE TABLE onboarding_management.magic_links (...);
CREATE TABLE onboarding_management.setup_preferences (...);
CREATE TABLE onboarding_management.onboarding_states (...);
```

**AFTER (Correct)**:
```sql
-- Use existing user_management schema
CREATE TABLE user_management.magic_links (...);
CREATE TABLE user_management.passkeys (...);
CREATE TABLE user_management.team_invitations (...);

-- Use existing tenant table with embedded OnboardingState (JSONB)
-- No new tenant tables needed!

-- New schema only for genuinely new functionality
CREATE SCHEMA import_management;
CREATE TABLE import_management.import_jobs (...);
```

---

## Updated File Structure

### Backend Files to Create/Modify

**Auth Module (Extend)**:
```
internal/modules/auth/
├── domain/
│   ├── magic_link.go                              # NEW
│   └── passkey.go                                 # NEW
├── application/services/
│   ├── magic_link_service.go                      # NEW
│   └── passkey_service.go                         # NEW
├── infrastructure/repositories/
│   ├── magic_link_repository.go                   # NEW
│   └── passkey_repository.go                      # NEW
└── interfaces/http/handlers/
    ├── magic_link_handler.go                      # NEW
    └── passkey_handler.go                         # NEW
```

**Tenant Module (Enhance)**:
```
internal/modules/tenant/
├── application/services/
│   └── onboarding_service.go                      # ENHANCE EXISTING
├── interfaces/http/handlers/
│   └── onboarding_handler.go                      # NEW
└── interfaces/http/routes/
    └── onboarding_routes.go                       # NEW
```

**User Module (Extend)**:
```
internal/modules/user/
├── domain/
│   └── team_invitation.go                         # NEW
├── application/services/
│   └── team_invitation_service.go                 # NEW
├── infrastructure/repositories/
│   └── team_invitation_repository.go              # NEW
└── interfaces/http/handlers/
    └── team_invitation_handler.go                 # NEW
```

**Import Module (NEW - Justified)**:
```
internal/modules/import/                           # NEW MODULE
├── domain/
│   ├── import_job.go
│   └── validators/
│       ├── owner_validator.go
│       ├── property_validator.go
│       └── lease_validator.go
├── application/services/
│   ├── import_service.go
│   └── csv_processor.go
├── infrastructure/
│   ├── repositories/
│   │   └── import_job_repository.go
│   └── workers/
│       └── import_worker.go
└── interfaces/http/handlers/
    └── import_handler.go
```

---

## Database Migrations

### Migration Files

```
internal/infrastructure/database/migrations/
├── 20251005000001_auth_enhancements.sql
│   ├── magic_links table
│   └── passkeys table
│
├── 20251005000002_team_invitations.sql
│   └── team_invitations table
│
└── 20251005000003_import_management.sql
    ├── import_management schema
    ├── import_jobs table
    ├── validation_cache table
    └── import_templates table
```

**Note**: No migration needed for tenant onboarding - it already has `OnboardingState` JSONB field!

---

## Testing File Structure

**Auth Module Tests**:
```
internal/modules/auth/
├── domain/magic_link_test.go
├── application/services/magic_link_service_test.go
├── infrastructure/repositories/magic_link_repository_test.go
└── interfaces/http/handlers/magic_link_handler_test.go
```

**Tenant Module Tests**:
```
internal/modules/tenant/
├── application/services/onboarding_service_test.go
└── interfaces/http/handlers/onboarding_handler_test.go
```

**Frontend E2E Tests**:
```
frontend/maagi-ui/tests/e2e/
├── auth/
│   ├── magic-link-auth.spec.ts
│   └── passkey-auth.spec.ts
├── onboarding/
│   ├── setup-wizard.spec.ts
│   └── team-onboarding.spec.ts
└── import/
    └── csv-import.spec.ts
```

---

## Frontend Updates

### Services

**Correct API Service Usage**:
```typescript
// ✅ CORRECT - Services return { success, message, data }
export const onboardingService = {
    async saveSetupPreferences(prefs: any) {
        const response = await api.put('/api/v1/tenants/current/setup-preferences', prefs)
        // response.data = { success: true, message: "...", data: {...} }
        return response.data
    },

    async getOnboardingState() {
        const response = await api.get('/api/v1/tenants/current/onboarding-state')
        return response.data  // { success, message, data: OnboardingState }
    }
}

// ❌ INCORRECT - Don't use /api/v1/onboarding/* endpoints
```

### Composables

**Correct Composable Pattern**:
```typescript
export function useOnboarding() {
    const preferences = ref(null)
    const onboardingState = ref(null)

    const savePreferences = async (prefs: any) => {
        const result = await onboardingService.saveSetupPreferences(prefs)
        // result.data contains the actual preferences
        preferences.value = result.data
    }

    return {
        preferences,
        onboardingState,
        savePreferences
    }
}
```

---

## Migration Path from Original Plan

### Step 1: Remove Incorrect Files
```bash
# These were in the original plan but should NOT be created
rm -rf internal/modules/onboarding/
rm -rf docs/implementation/agency-onboarding/01-IMPLEMENTATION_PLAN.md.old
```

### Step 2: Follow Correct Structure
```bash
# Create files according to REVISED plan
# See 00-IMPLEMENTATION_PLAN_REVISED.md for details
```

### Step 3: Use Correct Endpoints
- Replace all `/api/v1/onboarding/*` with `/api/v1/tenants/current/*`
- Use `/api/v1/auth/*` for authentication
- Use `/api/v1/teams/*` for team management

---

## Quick Reference: What Changed

| Aspect | Before | After |
|--------|--------|-------|
| **Module Structure** | New `onboarding` module | Extend `tenant`, `auth`, `user` |
| **API Responses** | Custom JSON format | `presentation.Send*Response()` |
| **Endpoints** | `/api/v1/onboarding/*` | `/api/v1/tenants/current/*` |
| **Database Schema** | `onboarding_management` | `user_management` (existing) |
| **Onboarding State** | New table | Use `tenant.onboarding_state` (JSONB) |
| **Setup Preferences** | New table | Store in `OnboardingState` metadata |

---

## Validation Checklist

Before implementing, verify:

- [ ] No new `onboarding` module created
- [ ] All endpoints use `/api/v1/{tenant|auth|teams|import}/*`
- [ ] All responses use `presentation.Send*Response()`
- [ ] No `onboarding_management` schema created
- [ ] Magic links in `user_management.magic_links`
- [ ] Team invitations in `user_management.team_invitations`
- [ ] Onboarding state uses existing `tenant.onboarding_state`
- [ ] Import module justified as cross-cutting functionality

---

**Document Version**: 1.0
**Last Updated**: 2025-10-04
**Purpose**: Quick reference for architectural corrections

---

## Update: Endpoint Naming Convention (2025-10-04)

### Using `/users/invitations/*` Instead of `/teams/*`

**Rationale**:
- ✅ Consistent with existing codebase (all user operations use `/users`)
- ✅ RESTful resource naming (invitations are user-related resources)
- ✅ Domain alignment (no "Team" entity in domain model)
- ✅ Clearer hierarchy (invitations are sub-resources of users)

**Updated Endpoint Table**:

| Feature | OLD (Incorrect) | NEW (Correct) |
|---------|-----------------|---------------|
| Bulk Invite | ❌ `POST /api/v1/teams/invitations/bulk` | ✅ `POST /api/v1/users/invitations/bulk` |
| List Invitations | ❌ `GET /api/v1/teams/invitations` | ✅ `GET /api/v1/users/invitations` |
| Accept Invitation | ❌ `POST /api/v1/teams/invitations/accept` | ✅ `POST /api/v1/users/invitations/accept` |
| Revoke Invitation | ❌ `DELETE /api/v1/teams/invitations/:id` | ✅ `DELETE /api/v1/users/invitations/:id` |
| Resend Invitation | ❌ `POST /api/v1/teams/invitations/:id/resend` | ✅ `POST /api/v1/users/invitations/:id/resend` |
| User Activity | ❌ `GET /api/v1/teams/activity` | ✅ `GET /api/v1/users/activity` |

### Existing `/users` Patterns in Codebase

```
✅ GET  /api/v1/users/:user_id/permissions
✅ GET  /api/v1/users/:user_id/preferences  
✅ POST /api/v1/users/:user_id/activities
✅ POST /api/v1/users/:user_id/communications
✅ POST /api/v1/users/invitations/bulk  (NEW - matches pattern)
```

---

## Security & Tenant Isolation

### Tenant Isolation Enforcement

All data access is scoped by `tenant_id` through multiple layers:

1. **Layer 1: JWT Token** - `tenant_id` claim in every authenticated request
2. **Layer 2: Auth Middleware** - Extracts `tenant_id` from JWT and sets in `gin.Context`
3. **Layer 3: Repository Pattern** - Every query includes `WHERE tenant_id = ?`
4. **Layer 4: Service Validation** - Business logic validates tenant boundaries
5. **Layer 5: Database Constraints** - Foreign keys enforce tenant relationships
6. **Layer 6: Row-Level Security** - PostgreSQL RLS as defense-in-depth

### Critical Security Patterns

**Handler Pattern**:
```go
func (h *Handler) Action(c *gin.Context) {
    // ✅ ALWAYS get tenant_id from context (JWT claim)
    tenantID, _ := c.Get("tenant_id")
    
    // ❌ NEVER accept tenant_id from request body
    // req.TenantID = tenantID.(domain.ID)
}
```

**Repository Pattern**:
```go
func (r *Repository) Find(ctx context.Context, id, tenantID domain.ID) (*Entity, error) {
    // ✅ ALWAYS include tenant_id in WHERE clause
    err := r.db.Where("id = ? AND tenant_id = ?", id, tenantID).First(&entity).Error
}
```

**Service Pattern**:
```go
func (s *Service) DoAction(ctx context.Context, req Request) error {
    // ✅ Validate user belongs to tenant
    user, _ := s.userRepo.FindByID(ctx, req.UserID)
    if user.TenantID != req.TenantID {
        return domain.NewSecurityError("tenant_mismatch", "access denied")
    }
    
    // ✅ Validate related entities belong to same tenant
    role, _ := s.roleRepo.FindByID(ctx, req.RoleID)
    if role.TenantID != req.TenantID {
        return domain.NewSecurityError("tenant_mismatch", "role not in tenant")
    }
}
```

### Security Testing Requirements

All features MUST include:
- [ ] Unit tests for tenant mismatch scenarios
- [ ] Integration tests verifying cross-tenant access denied
- [ ] Security tests for privilege escalation attempts
- [ ] Audit logging for sensitive operations

See: `docs/implementation/agency-onboarding/05-SECURITY_AND_TENANT_ISOLATION.md`

