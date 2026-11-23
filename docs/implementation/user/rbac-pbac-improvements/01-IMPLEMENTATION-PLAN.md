# Implementation Plan: Alternative 4 - Enhanced Custom Solution

**Version:** 1.0
**Date:** November 2025
**Status:** In Progress
**Proposal Reference:** `docs/proposals/user/RBAC_PBAC_ALTERNATIVES_PROPOSAL.md` (v1.5)

---

## Executive Summary

This plan implements Alternative 4 (Enhanced Custom Solution) from the RBAC/PBAC proposal. The implementation addresses immediate pain points without introducing external policy engines, using PostgreSQL for caching and standardizing the authorization flow.

---

## Phase 1: Database Migration (Day 1)

### Task 1.1: Create Enhanced Authorization Migration

**File:** `internal/infrastructure/database/migrations/YYYYMMDDHHMMSS_enhanced_authorization.sql`

Creates the following schema objects:

#### Permission Cache (UNLOGGED table)
```sql
user_management.permission_cache
- user_id UUID PRIMARY KEY
- tenant_id UUID NOT NULL
- permissions JSONB NOT NULL
- ui_profile VARCHAR(50) NOT NULL
- role_slugs TEXT[] NOT NULL
- is_platform_admin BOOLEAN DEFAULT false
- expires_at TIMESTAMP NOT NULL
- created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
```

#### Authorization Audit Log
```sql
audit_management.authorization_decisions
- id UUID PRIMARY KEY
- user_id UUID NOT NULL
- tenant_id UUID NOT NULL
- resource VARCHAR(100) NOT NULL
- action VARCHAR(50) NOT NULL
- resource_id UUID
- decision VARCHAR(10) NOT NULL ('allow', 'deny')
- reason VARCHAR(100)
- request_path VARCHAR(255)
- request_method VARCHAR(10)
- duration_ms INT
- created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
```

#### Tenant Policy Overrides
```sql
user_management.tenant_policy_overrides
- id UUID PRIMARY KEY
- tenant_id UUID NOT NULL
- resource VARCHAR(100) NOT NULL
- action VARCHAR(50) NOT NULL
- effect VARCHAR(10) NOT NULL ('allow', 'deny')
- conditions JSONB
- priority INT DEFAULT 10
- is_active BOOLEAN DEFAULT true
- created_by UUID
- created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
- updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
```

#### Cache Invalidation Trigger
- Function: `user_management.queue_cache_invalidation()`
- Triggers on: `user_management.user_roles`, `user_management.role_permissions`
- Action: Insert invalidation event into `messaging.event_outbox`

### Acceptance Criteria
- [ ] Migration runs successfully via Goose
- [ ] All tables created with correct indexes
- [ ] Triggers fire on role/permission changes
- [ ] Events appear in `messaging.event_outbox` on changes

---

## Phase 2: Backend Authorization Service (Days 2-3)

### Task 2.1: Implement UnifiedAuthorizationService

**File:** `internal/modules/auth/application/services/unified_authorization.go`

```go
type UnifiedAuthorizationService struct {
    roleRepo       RoleRepository
    permissionRepo PermissionRepository
    cache          PermissionCache
    tenantPolicies TenantPolicyStore
    auditLog       AuditLogger
}

func (s *UnifiedAuthorizationService) Authorize(ctx context.Context, req AuthorizationRequest) (*AuthorizationResult, error)
```

**Key methods:**
- `Authorize(ctx, req)` - Main authorization entry point
- `isPlatformAdmin(userID)` - Check system tenant admin
- `evaluateRBAC(ctx, req)` - Standard role-based check
- `evaluateOverride(ctx, req, override)` - Tenant policy override

### Task 2.2: Implement PostgreSQL Permission Cache

**File:** `internal/modules/auth/infrastructure/cache/postgres_permission_cache.go`

```go
type PostgresPermissionCache struct {
    db  *sql.DB
    ttl time.Duration
}

func (c *PostgresPermissionCache) Get(ctx context.Context, userID string) (*CachedPermissions, error)
func (c *PostgresPermissionCache) Set(ctx context.Context, userID, tenantID string, perms *CachedPermissions) error
func (c *PostgresPermissionCache) InvalidateUser(ctx context.Context, userID string) error
func (c *PostgresPermissionCache) InvalidateAll(ctx context.Context) error
```

### Task 2.3: Implement Cache Invalidation Handler

**File:** `internal/modules/auth/infrastructure/events/cache_invalidation_handler.go`

```go
type CacheInvalidationHandler struct {
    cache      PermissionCache
    userRepo   UserRepository
    logger     *slog.Logger
}

func (h *CacheInvalidationHandler) HandleCacheInvalidation(ctx context.Context, msg *nats.Msg) error
func (h *CacheInvalidationHandler) Register(consumer *inbox.Consumer)
```

**Event processing:**
- Direct user invalidation (user_id present)
- Role change expansion (role_id present - find all users with role)
- Full cache clear (neither present)

### Task 2.4: Create Authorization Middleware

**File:** `internal/shared/middleware/authorization.go`

```go
func UnifiedAuthorizationMiddleware(authService *UnifiedAuthorizationService) gin.HandlerFunc
```

**Features:**
- Extract user_id, tenant_id from JWT context
- Build AuthorizationRequest from HTTP request
- Call UnifiedAuthorizationService.Authorize()
- Return 403 with proper error response on deny
- Log authorization decisions

### Task 2.5: Add Batch Permission Check API

**File:** `internal/modules/auth/interfaces/http/handlers/permission_handler.go`

**Endpoint:** `POST /api/v1/permissions/batch`

```go
type BatchPermissionRequest struct {
    Checks []PermissionCheck `json:"checks"`
}

type PermissionCheck struct {
    Resource   string `json:"resource"`
    Action     string `json:"action"`
    ResourceID string `json:"resource_id,omitempty"`
}

type BatchPermissionResponse struct {
    Results map[string]bool `json:"results"`
}
```

### Acceptance Criteria
- [ ] UnifiedAuthorizationService correctly evaluates permissions
- [ ] Platform admin check works for system tenant users
- [ ] Permission cache hits reduce database queries
- [ ] Cache invalidation propagates via NATS
- [ ] Audit logs record authorization decisions
- [ ] Batch permission API returns correct results
- [ ] All unit tests pass

---

## Phase 3: Frontend Fixes (Days 4-5)

### Task 3.1: Fix Auth Store

**File:** `frontend/maagi-ui/src/stores/auth.ts`

**Changes:**
1. Store user profile from login response (not JWT)
2. `uiProfile` getter reads from stored profile
3. `hasPermission` uses stored profile data
4. `restoreSession` loads profile from localStorage
5. `clearSession` removes all stored data

```typescript
export const useAuthStore = defineStore('auth', {
  state: () => ({
    accessToken: null as string | null,
    refreshToken: null as string | null,
    user: null as UserProfile | null,
  }),

  getters: {
    uiProfile: (state) => state.user?.ui_profile,
    hasPermission: (state) => (resource: string, action: string): boolean => {
      // Check against stored profile, NOT JWT claims
    },
  },
})
```

### Task 3.2: Fix Auth API Service

**File:** `frontend/maagi-ui/src/services/authApi.ts`

**Changes:**
1. Extract `ui_profile` from `response.data.data.user.ui_profile`
2. Store profile in localStorage for session restoration
3. `getUIProfile()` returns from stored profile
4. `hasPermission()` uses profile-based checks

### Task 3.3: Fix Route Guards

**File:** `frontend/maagi-ui/src/router/guards.ts`

**Changes:**
1. Ensure session restoration before permission check
2. Use `authStore.hasPermission()` which reads profile
3. Log permission denials with uiProfile context

### Task 3.4: Fix Permission Guard Component

**File:** `frontend/maagi-ui/src/components/PermissionGuard.vue`

**Changes:**
1. Use composable that reads from auth store
2. Ensure reactive updates when profile changes

### Acceptance Criteria
- [ ] Login correctly stores `ui_profile` from response
- [ ] `hasPermission` works for all 7 UI profiles
- [ ] Route guards properly restrict access
- [ ] Session restoration works after page refresh
- [ ] Frontend unit tests pass

---

## Phase 4: Testing (Day 5)

### Task 4.1: Backend Unit Tests

**Files:**
- `internal/modules/auth/application/services/unified_authorization_test.go`
- `internal/modules/auth/infrastructure/cache/postgres_permission_cache_test.go`
- `internal/modules/auth/infrastructure/events/cache_invalidation_handler_test.go`

**Test cases:**
1. Platform admin authorization (always allow)
2. Tenant admin authorization (allow within tenant)
3. Role-based permission checks
4. Permission scope evaluation (tenant, own, global)
5. Cache hit/miss scenarios
6. Cache invalidation on role changes
7. Batch permission checks

### Task 4.2: Frontend Unit Tests

**Files:**
- `frontend/maagi-ui/src/stores/__tests__/auth.spec.ts`
- `frontend/maagi-ui/src/services/__tests__/authApi.spec.ts`

**Test cases:**
1. Login stores correct profile data
2. `uiProfile` getter returns correct value
3. `hasPermission` returns correct results for each UI profile
4. Session restoration works correctly
5. Logout clears all stored data

### Task 4.3: Integration Tests

**File:** `internal/modules/auth/test/authorization_integration_test.go`

**Test cases:**
1. End-to-end login and authorization flow
2. Permission caching with database queries counted
3. Cache invalidation propagation (multi-instance simulation)
4. Tenant policy override application

### Task 4.4: E2E Tests

**File:** `frontend/maagi-ui/tests/e2e/auth/permissions.spec.ts`

**Test cases:**
1. Login as each UI profile type
2. Verify correct dashboard routing
3. Verify permission-gated UI elements
4. Verify route guard behavior

### Acceptance Criteria
- [ ] All backend unit tests pass
- [ ] All frontend unit tests pass
- [ ] Integration tests pass
- [ ] E2E tests pass for all 7 UI profiles
- [ ] Code coverage meets project standards

---

## Deliverables Checklist

### Database
- [ ] Migration file: `YYYYMMDDHHMMSS_enhanced_authorization.sql`
- [ ] Migration applied successfully
- [ ] Rollback tested

### Backend
- [ ] `unified_authorization.go` - Authorization service
- [ ] `postgres_permission_cache.go` - Cache implementation
- [ ] `cache_invalidation_handler.go` - Event handler
- [ ] `authorization.go` - Middleware
- [ ] `permission_handler.go` - Batch API handler
- [ ] Unit tests for all new code
- [ ] Integration tests

### Frontend
- [ ] Updated `auth.ts` store
- [ ] Updated `authApi.ts` service
- [ ] Updated route guards
- [ ] Unit tests for stores/services

### Documentation
- [ ] Implementation plan (this document)
- [ ] Progress report
- [ ] API documentation updates

---

## Risk Mitigation

| Risk | Mitigation |
|------|------------|
| Cache inconsistency | Outbox pattern ensures at-least-once delivery |
| Performance degradation | UNLOGGED table eliminates WAL overhead |
| Breaking existing auth | Feature flag for gradual rollout |
| Frontend regression | Comprehensive E2E tests before deployment |

---

## Dependencies

- PostgreSQL with `messaging.event_outbox` table (existing)
- NATS JetStream (existing)
- OutboxPublisher (existing at `internal/shared/infrastructure/events/outbox_publisher.go`)
- Goose migrations (existing)

---

## Timeline Summary

| Phase | Days | Tasks |
|-------|------|-------|
| Phase 1: Database | 1 | Migration creation and validation |
| Phase 2: Backend | 2 | Authorization service, cache, handlers |
| Phase 3: Frontend | 1 | Auth store, API service, guards |
| Phase 4: Testing | 1 | Unit, integration, E2E tests |
| **Total** | **5** | |
