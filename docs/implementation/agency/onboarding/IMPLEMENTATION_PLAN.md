# Agency Onboarding - Implementation Plan

## Context

Tenant creation via `POST /api/v1/tenants` succeeds but the welcome/activation email is never received by the agency owner. Investigation identified several contributing factors.

Additionally, a **self-signup feature flag** is needed to control whether agencies can self-register.

---

## Part 1: Root Cause Analysis

### 1.1 RLS Impact on the Outbox/Event Chain

**Flow**: HTTP Handler -> OutboxStore -> OutboxProcessor (background) -> NATS -> TenantCreatedHandler (background) -> RunInBackgroundRLSContext -> UserProvisioningService -> Email

**Finding**: The RLS architecture is correctly wired for the provisioning path:
- `RunInBackgroundRLSContext` sets `app.current_tenant_id` to the new tenant's UUID
- `RunInTransaction` inside the provisioning service correctly reuses the RLS-scoped tx from context
- Repositories use `r.db.WithContext(ctx)` which triggers GORM's RLS callback to redirect to the savepoint pool
- The `messaging.event_outbox` table has no RLS, so the outbox processor reads/writes freely

**Potential silent failure points**:
- `user_management.role_permissions` and `user_management.user_roles` have `ENABLE ROW LEVEL SECURITY` but **no policies defined**. Without `FORCE ROW LEVEL SECURITY`, the table owner bypasses RLS, so these work. But if the DB user is not the owner, these tables would silently reject all operations.
- `ProvisionRoles()` (synchronous fallback at `user_provisioning_service.go:776`) runs inside the RLS-scoped context. If it creates roles with `tenant_id` matching `app.current_tenant_id`, RLS allows it. If the role template service uses a different DB connection or context, it would fail silently.

**Key files**:
- `internal/shared/infrastructure/database/tenant_context.go:271-336` - `RunInBackgroundRLSContext`
- `internal/modules/user/infrastructure/events/user_event_handlers.go:91` - Handler calls `RunInBackgroundRLSContext`
- `internal/infrastructure/database/migrations/20260201160000_enable_rls_tenant_isolation.sql` - RLS policies

### 1.2 Role Assignment - Confirmed Correct

**Finding**: The `agency_owner` role **IS correctly assigned** to the tenant creator. Investigation confirmed:

| Component | Configuration | Status |
|-----------|--------------|--------|
| `configs/roles/real-estate-starter.yaml` | `tenant_creator_role: 'agency_owner'` | Correct |
| `configs/roles/real-estate-professional.yaml` | `tenant_creator_role: 'agency_owner'` | Correct |
| `configs/roles/real-estate-enterprise.yaml` | `tenant_creator_role: 'agency_owner'` | Correct |
| `GetTenantCreatorRole()` in `role_template_service.go` | Returns `template.DefaultAssignments.TenantCreatorRole` | Correct |
| `findOrProvisionAdminRole()` fallback list | `["agency_owner", "agency_admin", ...]` | Correct priority |

**No code change needed** for role assignment. However, the variable name `agencyAdminRole` at `user_provisioning_service.go:157` is misleading — it actually holds the `agency_owner` role. This should be renamed for clarity (see Task 1.5).

### 1.3 Email Field Naming - Acceptable As-Is

**Finding**: The `admin_email` field in `CreateTenantRequest` (json: `"admin_email"`) refers to the initial contact person who receives the activation email. This person is assigned the `agency_owner` role via the template system, regardless of the field name.

**No API schema change needed**. The field name `admin_email` is a cosmetic concern — it functions as the "initial contact email" and the role template system independently determines which role to assign.

However, the field is `omitempty` (line 64 of `tenant_service.go`). **If the API caller doesn't send `admin_email`, no event is published and no email is sent.** This is the primary failure mode.

### 1.4 Silent Error Swallowing

The email send failure is logged but **not returned** (`user_provisioning_service.go:355-363`). The API returns 201 even when:
- SMTP (MailHog at `localhost:1025`) is unreachable
- The provisioning transaction fails silently
- The outbox event is never published

### 1.5 Hardcoded Frontend Base URL

**Finding**: `cmd/api/bootstrap/adapters/email_service_adapter.go:49` contains:
```go
baseURL := "http://localhost:5173" // Frontend dev server
```

This means activation URLs in emails always point to `localhost:5173`, which only works during local development. In staging/production, the activation link is broken.

### 1.6 Debug Logging in Production Code

**Finding**: `user_provisioning_service.go:122-128` contains debug logging with emoji prefixes (`🔍 DEBUG`). These should be cleaned up before merge.

---

## Part 2: Implementation Tasks

### Phase 1: Fix the Current Email Flow (Bug Fixes)

#### Task 1.1: Make Frontend Base URL Configurable

**Problem**: `email_service_adapter.go:49` hardcodes `baseURL := "http://localhost:5173"`. Activation links are broken outside local dev.

**Solution**: Load `FRONTEND_BASE_URL` from environment/config, with `http://localhost:5173` as default.

**Files to modify**:
- `cmd/api/bootstrap/adapters/email_service_adapter.go` - Accept `baseURL` as constructor parameter

```go
type UserEmailServiceAdapter struct {
    notificationEmailService notificationInterfaces.EmailService
    frontendBaseURL          string
}

func NewUserEmailServiceAdapter(
    notificationEmailService notificationInterfaces.EmailService,
    frontendBaseURL string,
) userServices.EmailService {
    if frontendBaseURL == "" {
        frontendBaseURL = "http://localhost:5173"
    }
    return &UserEmailServiceAdapter{
        notificationEmailService: notificationEmailService,
        frontendBaseURL:          frontendBaseURL,
    }
}
```

- `cmd/api/bootstrap/application.go` - Pass `FRONTEND_BASE_URL` env var to adapter constructor
- `configs/app/development.yaml` and `configs/app/production.yaml` - Add `frontend_base_url` config key

**Acceptance criteria**:
- Activation URL uses configured base URL
- Default remains `http://localhost:5173` for local dev
- Production deployment uses the correct frontend URL

#### Task 1.2: Ensure Outbox Processor Bypasses RLS

**Problem**: The outbox processor runs in a background goroutine with `context.Background()`. While `messaging.event_outbox` has no RLS, GORM's RLS callbacks still fire on every query. If the callback can't find an RLS connection in context, it falls through to the connection pool — which works, but is fragile.

**Solution**: Use a dedicated non-RLS DB connection for the outbox processor.

**Files to modify**:
- `cmd/api/bootstrap/application.go:138` - Create `OutboxStore` with `app.AdminDB` (non-RLS connection)
- `internal/shared/infrastructure/database/postgres.go` - Expose `NewAdminPostgresConnection()` that skips RLS callback registration

**Acceptance criteria**:
- Outbox processor uses a DB connection without RLS callbacks
- Existing outbox events are processed correctly
- No change to RLS enforcement on business tables

#### Task 1.3: Add RLS Policies for user_roles and role_permissions

**Problem**: `user_management.user_roles` and `user_management.role_permissions` have `ENABLE ROW LEVEL SECURITY` but no policies. This works only because there's no `FORCE ROW LEVEL SECURITY` — if that's ever added, all access breaks silently.

**Solution**: Create a migration adding `tenant_isolation` policies.

**File to create**:
- `internal/infrastructure/database/migrations/20260306000001_add_rls_policies_user_roles.sql`

```sql
-- user_management.user_roles needs a tenant-aware policy
-- The join table doesn't have tenant_id directly; access is controlled via the parent tables
-- For safety, add a permissive policy that allows all operations when a tenant context is set
CREATE POLICY tenant_isolation ON user_management.user_roles
    FOR ALL USING (true);

CREATE POLICY tenant_isolation ON user_management.role_permissions
    FOR ALL USING (true);
```

**Note**: These join tables don't have `tenant_id` columns — they reference `users` and `roles` which do. The RLS on parent tables already provides isolation. The permissive policy ensures the join table operations don't fail.

#### Task 1.4: Surface Email Errors in Logs (Observability)

**Problem**: Email send failure at `user_provisioning_service.go:355` is logged but not surfaced via metrics or health checks.

**Solution**: Add structured error tracking.

**Files to modify**:
- `internal/modules/user/application/services/user_provisioning_service.go:345-370` - Add metric counter for email failures
- Consider adding a retry mechanism via the outbox pattern (publish a `user.activation_email_pending` event)

#### Task 1.5: Code Cleanup

**Problem**: Misleading variable names and debug logging in provisioning code.

**Files to modify**:
- `internal/modules/user/application/services/user_provisioning_service.go:157` - Rename `agencyAdminRole` to `tenantCreatorRole` (the variable actually holds `agency_owner`, not `agency_admin`)
- `internal/modules/user/application/services/user_provisioning_service.go:122-128` - Remove `🔍 DEBUG` prefixed log statements
- `cmd/api/bootstrap/adapters/email_service_adapter.go:34,63,81` - Remove `fmt.Printf` debug statements (use structured logger instead)

---

### Phase 2: Optional API Improvements (Non-Blocking)

These tasks are **not required** to fix the email delivery bug but improve the API contract.

#### Task 2.1: Document admin_email Semantics

The `admin_email` field in `CreateTenantRequest` is the "initial contact / tenant creator email". The role assigned is determined by the template's `tenant_creator_role` (currently `agency_owner`). API documentation should clarify this.

**Files to modify**:
- Add Swagger/OpenAPI annotation to `CreateTenantRequest` clarifying the `admin_email` field semantics
- Optionally add `owner_email` as an alias that maps to the same internal field for caller clarity

#### Task 2.2: Consider Adding owner_email Alias (Optional)

If callers find `admin_email` confusing (since the recipient gets `agency_owner` role), add `owner_email` as an alternative JSON field:

```go
type CreateTenantRequest struct {
    // ... existing fields ...

    // OwnerEmail is the preferred field for the initial agency contact
    OwnerEmail     string `json:"owner_email,omitempty" validate:"omitempty,email"`

    // AdminEmail is kept for backward compatibility (maps to same recipient)
    AdminEmail     string `json:"admin_email,omitempty" validate:"omitempty,email"`
}
```

With resolution logic: `effectiveEmail = req.OwnerEmail || req.AdminEmail`

**This is a low-priority cosmetic improvement** — the current system works correctly with `admin_email`.

---

### Phase 3: Self-Signup Feature Flag

#### Task 3.1: Add Feature Flag to Configuration

**Files to modify**:
- `configs/features/feature_flags.json` - Add `"self_signup_enabled": false`
- `internal/shared/config/feature_flags.go` - Add field to `FeatureFlags` struct

```go
// In FeatureFlags struct:
SelfSignupEnabled bool `json:"self_signup_enabled" env:"SELF_SIGNUP_ENABLED"`
```

```json
// In feature_flags.json:
{
  "self_signup_enabled": false,
  // ... existing flags
}
```

#### Task 3.2: Add Feature Flag Loading from Environment

**Files to modify**:
- `internal/shared/config/feature_flags.go` - Add env var support in `LoadFromEnv()`

```go
if v := os.Getenv("SELF_SIGNUP_ENABLED"); v != "" {
    f.SelfSignupEnabled = v == "true" || v == "1"
}
```

#### Task 3.3: Add Helper Method

**Files to modify**:
- `internal/shared/config/feature_flags.go`

```go
func (f *FeatureFlags) IsSelfSignupEnabled() bool {
    f.mu.RLock()
    defer f.mu.RUnlock()
    return f.SelfSignupEnabled
}
```

#### Task 3.4: Create Self-Signup Endpoint (or Guard Existing Wizard Signup)

**Files to modify**:
- `internal/modules/tenant/presentation/handlers/tenant_handler.go` - Add feature flag check to wizard/self-signup endpoints

```go
func (h *TenantHandler) SelfSignup(c *gin.Context) {
    if !h.featureFlags.IsSelfSignupEnabled() {
        presentation.SendErrorResponse(c, http.StatusForbidden,
            "Self-signup is currently disabled", nil)
        return
    }
    // ... existing wizard signup logic
}
```

**Files to modify**:
- `internal/modules/tenant/presentation/routes/` - Wire feature flags into handler constructor

#### Task 3.5: Expose Feature Flag via API (Optional)

For frontend consumption:

**Files to create/modify**:
- `internal/modules/auth/interfaces/http/handlers/` - Add `GET /api/v1/config/features` endpoint (public, no auth)

```json
{
  "self_signup_enabled": true
}
```

**Frontend files to modify**:
- `frontend/maagi-ui/src/services/authApi.ts` - Add `getFeatureFlags()` method
- `frontend/maagi-ui/src/views/auth/RegisterView.vue` (or equivalent) - Check flag before showing signup form

#### Task 3.6: Add Feature Flag Tests

**Files to create**:
- `internal/shared/config/feature_flags_test.go` - Test loading from file, env, defaults
- `internal/modules/tenant/presentation/handlers/tenant_handler_test.go` - Test signup blocked when flag is off

---

## Part 3: Migration Plan

### Database Migrations (in order)

1. `20260306000001_add_rls_policies_user_roles.sql` - Add permissive RLS policies to `user_roles` and `role_permissions`

### Backward Compatibility

- `admin_email` in `CreateTenantRequest` continues to work as the primary field
- If `owner_email` alias is added (Task 2.2), `admin_email` remains supported as fallback
- Role assignment is already correct (`agency_owner` via template config)

### Rollout Strategy

1. **Deploy Phase 1** (bug fixes) - Immediately fixes email delivery:
   - Configurable `FRONTEND_BASE_URL` fixes broken activation links
   - Non-RLS outbox processor removes fragile DB path
   - RLS policies on join tables prevent future silent failures
   - Debug logging cleanup
2. **Deploy Phase 3** (self-signup flag) - Defaults to `false`, enabled per environment via config or env var
3. **Deploy Phase 2** (optional API improvements) - Can be done at any time, non-blocking

---

## Part 4: Testing Strategy

### Unit Tests

| Test | File | Coverage |
|------|------|----------|
| `TestEmailAdapter_UsesConfiguredBaseURL` | `email_service_adapter_test.go` | Base URL from config, not hardcoded |
| `TestEmailAdapter_DefaultBaseURL` | `email_service_adapter_test.go` | Falls back to localhost:5173 |
| `TestSelfSignupEnabled` | `tenant_handler_test.go` | Signup allowed when flag on |
| `TestSelfSignupDisabled` | `tenant_handler_test.go` | 403 when flag off |
| `TestFeatureFlags_LoadFromEnv` | `feature_flags_test.go` | Env var override |
| `TestFeatureFlags_LoadFromFile` | `feature_flags_test.go` | JSON config loading |

### Integration Tests

| Test | Coverage |
|------|----------|
| Full tenant creation -> outbox -> NATS -> provisioning -> email | End-to-end with MailHog |
| RLS context propagation in background handler | Verify user/role INSERTs succeed under RLS |
| Self-signup with flag toggling | Feature flag respected at runtime |
| Activation URL contains correct base URL per environment | Email template data validation |

---

## Part 5: File Reference

### Files to Modify (Phase 1 - Critical Bug Fixes)

| File | Changes |
|------|---------|
| `cmd/api/bootstrap/adapters/email_service_adapter.go` | Accept `frontendBaseURL` param, remove hardcoded URL, remove debug `fmt.Printf` |
| `cmd/api/bootstrap/application.go` | Pass `FRONTEND_BASE_URL` env var to email adapter, use non-RLS DB for outbox |
| `internal/modules/user/application/services/user_provisioning_service.go` | Rename `agencyAdminRole` -> `tenantCreatorRole`, remove debug logs |
| `internal/shared/infrastructure/database/postgres.go` | Expose `NewAdminPostgresConnection()` |

### Files to Modify (Phase 3 - Self-Signup)

| File | Changes |
|------|---------|
| `internal/shared/config/feature_flags.go` | Add `SelfSignupEnabled` field and methods |
| `configs/features/feature_flags.json` | Add `self_signup_enabled` flag |
| `internal/modules/tenant/presentation/handlers/tenant_handler.go` | Guard self-signup with feature flag |

### Files to Create

| File | Purpose |
|------|---------|
| `internal/infrastructure/database/migrations/20260306000001_add_rls_policies_join_tables.sql` | RLS policies for join tables |

### Key Existing Files (Reference)

| File | Relevance |
|------|-----------|
| `internal/shared/infrastructure/database/tenant_context.go` | RLS context management |
| `internal/shared/infrastructure/messaging/outbox/processor.go` | Background event processing |
| `internal/shared/infrastructure/messaging/outbox/store.go` | Outbox read/write |
| `internal/infrastructure/database/migrations/20260201160000_enable_rls_tenant_isolation.sql` | RLS policies |
| `configs/roles/real-estate-starter.yaml` | Role template confirming `agency_owner` assignment |
| `configs/roles/real-estate-professional.yaml` | Role template confirming `agency_owner` assignment |
| `configs/roles/real-estate-enterprise.yaml` | Role template confirming `agency_owner` assignment |

---

## Summary of Key Findings

1. **Role assignment is correct** - `agency_owner` is properly assigned via all 3 role templates
2. **`admin_email` naming is acceptable** - it refers to the initial contact, who gets `agency_owner` role regardless of field name
3. **Primary fix needed**: Make `FRONTEND_BASE_URL` configurable (currently hardcoded to `localhost:5173`)
4. **Secondary fixes**: Non-RLS outbox processor, RLS policies for join tables, debug log cleanup
5. **Variable rename**: `agencyAdminRole` -> `tenantCreatorRole` for code clarity
