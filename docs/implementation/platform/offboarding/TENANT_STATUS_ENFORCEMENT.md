# Block Access for Inactive/Suspended Tenants

## Status: Implemented

**Date:** 2026-02-21
**Branch:** `fix/agency-bugs`

---

## Problem

When a platform admin deactivates (soft-deletes) or suspends a tenant, users of that tenant could still log in and make API requests. No part of the system checked tenant status, leaving a gap in access control.

## Solution

Defense-in-depth enforcement at three layers:

1. **Login** — blocked at the auth service layer before tokens are issued
2. **Token refresh** — blocked before new tokens are generated
3. **Every authenticated request** — blocked at the middleware layer before the RLS transaction opens

### Allowed Statuses
- `active`
- `onboarding`
- `trial`

### Blocked Statuses
- `suspended` → HTTP 403, code `tenant_suspended`
- `inactive` → HTTP 403, code `tenant_inactive`

### Exempt
- System tenant (`00000000-0000-0000-0000-000000000001`)
- Platform admin roles (system_admin, platform_administrator, etc.)

---

## Architecture

### Tenant Status Cache

An in-memory cache with 30-second TTL sits between the middleware and the database. On cache miss, it runs a lightweight query (`SELECT status FROM tenant.organizations WHERE id = $1`) via SuperDB (bypasses RLS since this executes before the per-request RLS transaction opens).

```
Request → AuthMiddleware → TenantContextMiddleware
                                  │
                          ┌───────▼────────┐
                          │ Status Cache    │
                          │ (30s TTL)       │
                          │ sync.RWMutex   │
                          └───────┬────────┘
                                  │ cache miss
                          ┌───────▼────────┐
                          │ SuperDB query   │
                          │ tenant.orgs     │
                          └────────────────┘
```

### Cache Invalidation

Domain events (`tenant.suspended`, `tenant.activated`, `tenant.deleted`) trigger immediate cache eviction via event bus subscriptions. This means status changes take effect within one request, not after TTL expiry.

### Fail-Open Policy

If the cache or database query fails, the request is **allowed through** with a warning log. This prevents the status check from becoming a single point of failure.

---

## Files

### New Files

| File | Purpose |
|------|---------|
| `internal/modules/tenant/application/services/tenant_status_cache.go` | In-memory cache with TTL, implements `TenantStatusChecker` interface |
| `internal/shared/presentation/middleware/tenant_status.go` | Interface definition and package-level registration (`SetTenantStatusChecker`) |

### Modified Files

| File | Change |
|------|--------|
| `internal/shared/presentation/middleware/tenant_context.go` | Added status check before RLS transaction opens |
| `internal/modules/auth/application/services/authentication_service.go` | Added `ErrTenantSuspended`/`ErrTenantInactive` sentinel errors; checks in `Login()` and `RefreshToken()` |
| `internal/modules/auth/interfaces/http/handlers/auth_handler.go` | Maps new errors to 403 responses with structured error codes |
| `cmd/api/bootstrap/modules/tenant.go` | Initializes cache in `Startup()`, exposes `GetTenantStatusCache()` |
| `cmd/api/main.go` | Registers cache with middleware, subscribes to domain events for invalidation |
| `internal/modules/auth/application/services/authentication_service_test.go` | Updated `TestRefreshToken_Success` mock expectations |

---

## API Error Responses

### Suspended Tenant

```json
{
  "error": "Forbidden",
  "code": "tenant_suspended",
  "message": "Your organization's account has been suspended. Please contact your administrator."
}
```

### Inactive Tenant

```json
{
  "error": "Forbidden",
  "code": "tenant_inactive",
  "message": "Your organization's account has been deactivated. Please contact support."
}
```

---

## Key Design Decisions

1. **Cache uses SuperDB** — The status check runs before the per-request RLS transaction opens, so it must bypass RLS. SuperDB (the migration/superuser connection) is used for this.

2. **Mirrors `SetRLSDatabase()` pattern** — The `SetTenantStatusChecker()` registration follows the same package-level variable pattern already used for the RLS database connection.

3. **Reuses `isSystemAdmin()` from `data_access.go`** — Both files are in the same package (`middleware`), so the existing role-checking helper is reused directly.

4. **Status check before RLS transaction** — Placing the check before `sqlDB.BeginTx()` avoids opening (and then rolling back) unnecessary database transactions for blocked tenants.

5. **Event-driven cache invalidation** — Subscribing to `tenant.suspended`, `tenant.activated`, `tenant.deleted` events ensures the cache is immediately evicted when a platform admin changes tenant status, rather than waiting for the 30s TTL.

---

## Verification Steps

1. `go build ./cmd/...` — compiles successfully
2. `go test ./internal/modules/tenant/... -short` — passes
3. `go test ./internal/modules/auth/... -short` — passes
4. Manual test flow:
   - Login as agency user → success
   - As platform admin, suspend tenant via `PUT /api/v1/tenants/{id}/suspend`
   - Login as agency user again → 403 `tenant_suspended`
   - Make API call with existing token → 403 `tenant_suspended`
   - As platform admin, activate tenant → access restored
